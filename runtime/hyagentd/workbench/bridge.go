package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Bridge deliberately binds only three narrow operations to the WebView:
// select workspace, read or focus accepted Runtime projections, start packaged daemon.
// It never exposes bearer credentials, arbitrary paths, shell, or write APIs.
type Bridge struct {
	mu         sync.RWMutex
	window     context.Context
	root       string
	focus      string
	launching  bool
	launchDone chan struct{}
	closing    bool
	viewer     *desktopipc.ViewerLease
}

func (b *Bridge) startup(ctx context.Context) {
	b.mu.Lock()
	b.window = ctx
	b.mu.Unlock()
}

// ensureViewerLease is also used by bridge-level tests which provide a
// workspace directly instead of driving the native directory dialog.
func (b *Bridge) ensureViewerLease(root string) error {
	b.mu.RLock()
	// A closing window cannot renew a viewer lease. Without this fence,
	// a stale Snapshot or FocusWork RPC can attach a viewer after shutdown
	// has taken its last-viewer decision.
	if b.closing {
		b.mu.RUnlock()
		return errors.New("workbench window is closing")
	}
	if b.root != root {
		b.mu.RUnlock()
		return errors.New("workspace changed while joining its viewer lease")
	}
	if b.viewer != nil {
		b.mu.RUnlock()
		return nil
	}
	b.mu.RUnlock()

	lease, err := desktopipc.AcquireViewerLease(root)
	if err != nil {
		return err
	}
	b.mu.Lock()
	// Closing or switching the workspace can complete while the OS lease
	// acquisition is in progress. Refuse without retaining the new handle.
	if b.closing {
		b.mu.Unlock()
		_ = lease.Close()
		return errors.New("workbench window is closing")
	}
	if b.root != root {
		b.mu.Unlock()
		_ = lease.Close()
		return errors.New("workspace changed while joining its viewer lease")
	}
	if b.viewer != nil {
		b.mu.Unlock()
		_ = lease.Close()
		return nil
	}
	b.viewer = lease
	b.mu.Unlock()
	return nil
}

// stopWhenLastViewer never interprets window ownership as Work ownership.
// The OS lease only establishes whether another UI remains attached. When
// the final viewer leaves, Runtime still decides whether an idle shutdown is
// safe; running/uncertain Work remains under the daemon's supervision.
func stopWhenLastViewer(root string, lease *desktopipc.ViewerLease) {
	if root == "" || lease == nil {
		return // without a proven viewer lease, shutdown must fail closed
	}
	last, err := lease.ReleaseAndClaimLast()
	if err != nil {
		stage("viewer.release_error", err.Error())
		return
	}
	if !last {
		stage("viewer.other_window_remains", "not asking Runtime to stop")
		return
	}
	defer func() { _ = lease.Close() }() // hold exclusive lease through the stop decision
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	client, err := desktopipc.DialWorkspace(ctx, root)
	if err != nil {
		return // absent/incompatible endpoints are never displaced
	}
	defer func() { _ = client.Close() }()
	// The daemon's declared launch policy is authoritative for its lifecycle.
	// It is read from the authenticated endpoint record (the same file that
	// carries the session token), not inferred from localhost or from this
	// window's intent. Observing an independently started Runtime is not
	// ownership, even when this is the final viewer and the handshake succeeds.
	if client.Endpoint().LaunchMode != desktopipc.LaunchModeWorkbench {
		stage("viewer.external_runtime_retained", "runtime did not opt into Workbench lifecycle")
		return
	}
	response, err := client.GraceStop(ctx, "last managed workbench viewer closed")
	if err != nil {
		stage("viewer.grace_stop_error", err.Error())
		return
	}
	// A refusal is not a failure of this window: it means the Runtime still has
	// work it must supervise and will exit when that work is settled. Record the
	// answer instead of discarding it, so a refused stop is visible in the
	// diagnostic evidence rather than disappearing with the closed window.
	stage("viewer.grace_stop", fmt.Sprintf("accepted=%t state=%s detail=%s",
		response.GetAccepted(), response.GetState(), response.GetErrorDetail()))
}

func (b *Bridge) shutdown(context.Context) {
	b.mu.Lock()
	b.closing = true
	b.window = nil // reject a chooser finishing while shutdown is in progress
	launchDone := b.launchDone
	b.mu.Unlock()
	// A daemon launch may be in flight when the window closes. Do not release
	// the last viewer before the launching bridge has completed its bounded
	// identity handshake, or the runtime could start AFTER the stop attempt
	// and remain orphaned without a viewer.
	if launchDone != nil {
		<-launchDone
	}
	b.mu.Lock()
	root, viewer := b.root, b.viewer
	b.root, b.viewer, b.focus = "", nil, ""
	b.mu.Unlock()
	stopWhenLastViewer(root, viewer)
}

func (b *Bridge) ChooseWorkspace() Snapshot {
	b.mu.RLock()
	ctx := b.window
	b.mu.RUnlock()
	stage("choose_workspace.entered", fmt.Sprintf("window_context_initialized=%t", ctx != nil))
	if ctx == nil {
		stage("choose_workspace.refused", "the desktop window context is not initialized")
		return Snapshot{Connection: "UNAVAILABLE", Detail: "桌面窗口未初始化"}
	}
	stage("choose_workspace.dialog_opening", "calling runtime.OpenDirectoryDialog")
	root, err := runtime.OpenDirectoryDialog(ctx, runtime.OpenDialogOptions{
		Title: "选择 HyAgent 工作区",
	})
	if err != nil {
		stage("choose_workspace.dialog_error", err.Error())
		return Snapshot{Connection: "ERROR", Detail: fmt.Sprintf("选择工作区失败：%v", err)}
	}
	stage("choose_workspace.dialog_returned", fmt.Sprintf("cancelled_or_empty=%t chosen=%s", root == "",
		root))
	if root == "" {
		return b.Snapshot() // native cancel is not a state mutation
	}
	absolute, err := desktopipc.AbsoluteWorkspace(root)
	if err != nil {
		stage("choose_workspace.path_rejected", fmt.Sprintf("chosen=%s error=%v", root, err))
		return Snapshot{Connection: "ERROR", Detail: fmt.Sprintf("工作区路径无效：%v", err)}
	}
	return b.attachWorkspace(absolute)
}

// attachWorkspace is the single ownership transition for a native picker
// selection. It can be verified without a mocked DOM or window picker.
func (b *Bridge) attachWorkspace(absolute string) Snapshot {
	// Register this window as a viewer BEFORE leaving its previous workspace.
	// Shared locks permit multiple windows but refuse a last-viewer stop handoff.
	viewer, err := desktopipc.AcquireViewerLease(absolute)
	if err != nil {
		stage("choose_workspace.viewer_error", err.Error())
		return Snapshot{Connection: "ERROR", Detail: fmt.Sprintf("工作区正在切换或无法安全加入：%v", err)}
	}
	b.mu.Lock()
	if b.closing {
		b.mu.Unlock()
		_ = viewer.Close()
		return Snapshot{Connection: "UNAVAILABLE", Detail: "桌面窗口已关闭"}
	}
	// Switching the Workspace during an in-flight daemon launch can orphan
	// that daemon: the old last-viewer stop could happen before its endpoint
	// existed. Refuse the switch without touching the current viewer lease.
	if b.launching {
		b.mu.Unlock()
		_ = viewer.Close()
		return Snapshot{Connection: "STARTING", Detail: "Runtime 正在启动，暂不能切换工作区"}
	}
	oldRoot, oldViewer := b.root, b.viewer
	b.root, b.viewer = absolute, viewer
	b.focus = "" // Work focus is scoped to a single accepted workspace.
	b.mu.Unlock()
	// The new view is active before the old one can be stopped. If it was the
	// final viewer of the old root, Runtime may stop it after its own guard.
	stopWhenLastViewer(oldRoot, oldViewer)
	stage("choose_workspace.accepted", fmt.Sprintf("workspace=%s", absolute))
	return b.Snapshot()
}

func (b *Bridge) Snapshot() Snapshot {
	b.mu.RLock()
	root := b.root
	focus := b.focus
	closing := b.closing
	b.mu.RUnlock()
	if closing {
		return Snapshot{Connection: "UNAVAILABLE", Detail: "桌面窗口已关闭"}
	}
	if root == "" {
		return Snapshot{Connection: "NO_WORKSPACE", Detail: "请先选择本地工作区"}
	}
	if err := b.ensureViewerLease(root); err != nil {
		return Snapshot{Workspace: root, Connection: "ERROR",
			Detail: fmt.Sprintf("工作区查看权限无法安全建立：%v", err)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client, err := desktopipc.DialWorkspace(ctx, root)
	if err != nil {
		return Snapshot{Workspace: root, Connection: "DISCONNECTED",
			Detail: fmt.Sprintf("尚未连接到真实 hyagentd：%v", err)}
	}
	defer func() { _ = client.Close() }()
	status, err := client.Status(ctx, focus)
	if err != nil {
		return Snapshot{Workspace: root, Connection: "ERROR",
			Detail: fmt.Sprintf("Runtime 已连接，但事实投影无法读取：%v", err)}
	}
	snapshot, allowed := projectAuthorizedSnapshot(root, focus, status)
	return b.acceptCurrentProjection(root, focus, snapshot, allowed)
}

// acceptCurrentProjection is the final post-RPC check. The network response
// is valid for the view that requested it, but it must not be published after
// a workspace switch, focus revocation, or native-window close.
func (b *Bridge) acceptCurrentProjection(root, focus string, snapshot Snapshot, allowed bool) Snapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closing || b.root != root || b.focus != focus {
		return Snapshot{Connection: "UNAVAILABLE", Detail: "查看范围已变化，请刷新当前工作区"}
	}
	if !allowed {
		b.focus = ""
	}
	return snapshot
}

// FocusWork reads details of a Work that the accepted Goal Guard has
// exposed as allowed. It does NOT admit, start or accept a Work. The renderer
// cannot use this method to enumerate arbitrary Factstore subjects.
func (b *Bridge) FocusWork(workID string) Snapshot {
	b.mu.RLock()
	root := b.root
	closing := b.closing
	b.mu.RUnlock()
	if closing {
		return Snapshot{Connection: "UNAVAILABLE", Detail: "桌面窗口已关闭"}
	}
	if root == "" {
		return Snapshot{Connection: "NO_WORKSPACE", Detail: "请先选择工作区"}
	}
	if err := b.ensureViewerLease(root); err != nil {
		return Snapshot{Workspace: root, Connection: "ERROR", Detail: fmt.Sprintf("无法加入工作区查看者：%v", err)}
	}
	if workID == "" {
		b.mu.Lock()
		if b.root == root {
			b.focus = ""
		}
		b.mu.Unlock()
		return b.Snapshot()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client, err := desktopipc.DialWorkspace(ctx, root)
	if err != nil {
		return Snapshot{Workspace: root, Connection: "DISCONNECTED",
			Detail: fmt.Sprintf("Work 选择前无法核验 Goal Guard：%v", err)}
	}
	defer func() { _ = client.Close() }()
	current, err := client.Status(ctx, "")
	if err != nil {
		return Snapshot{Workspace: root, Connection: "DISCONNECTED",
			Detail: fmt.Sprintf("无法核验当前允许的 Work：%v", err)}
	}
	allowed := false
	for _, candidate := range current.GetAllowedWork() {
		if candidate == workID {
			allowed = true
			break
		}
	}
	if !allowed || len(workID) > 256 {
		return Snapshot{Workspace: root, Connection: "ERROR",
			Detail: "该 Work 不在当前 Goal Guard 允许查看的聚焦列表中"}
	}
	b.mu.Lock()
	if b.root == root {
		b.focus = workID
	}
	b.mu.Unlock()
	return b.Snapshot()
}

// StartRuntime can ONLY launch the packaged sibling binary, not a
// user-supplied command or renderer-controlled executable. A foreign live or
// insecure endpoint is never replaced automatically.
func (b *Bridge) StartRuntime() Snapshot {
	b.mu.Lock()
	if b.closing {
		b.mu.Unlock()
		return Snapshot{Connection: "UNAVAILABLE", Detail: "桌面窗口已关闭"}
	}
	if b.launching {
		b.mu.Unlock()
		return Snapshot{Connection: "STARTING", Detail: "Runtime 已在启动"}
	}
	b.launching = true
	b.launchDone = make(chan struct{})
	completed := b.launchDone
	root := b.root
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		b.launching = false
		b.launchDone = nil
		close(completed)
		b.mu.Unlock()
	}()
	if root == "" {
		return Snapshot{Connection: "NO_WORKSPACE", Detail: "请先选择本地工作区"}
	}
	if err := b.ensureViewerLease(root); err != nil {
		return Snapshot{Workspace: root, Connection: "ERROR", Detail: fmt.Sprintf("无法加入工作区查看者：%v", err)}
	}
	// Never spawn an additional daemon on an insecure/mismatched endpoint.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	client, err := desktopipc.DialWorkspace(ctx, root)
	cancel()
	if err == nil {
		_ = client.Close()
		return b.Snapshot()
	}
	if !errors.Is(err, desktopipc.ErrNoEndpoint) {
		return Snapshot{Workspace: root, Connection: "ERROR",
			Detail: fmt.Sprintf("已有端点需要人工处理，已拒绝覆盖：%v", err)}
	}
	self, err := os.Executable()
	if err != nil {
		return Snapshot{Workspace: root, Connection: "ERROR", Detail: err.Error()}
	}
	name := "hyagentd"
	if goruntime.GOOS == "windows" {
		name = "hyagentd.exe"
	}
	daemon := filepath.Join(filepath.Dir(self), name)
	info, err := os.Lstat(daemon)
	if err != nil || !info.Mode().IsRegular() {
		return Snapshot{Workspace: root, Connection: "ERROR",
			Detail: "安装目录缺少 hyagentd，不能启动未验证的替代程序"}
	}
	command := exec.Command(daemon, "--workspace", root, "--workbench-managed")
	command.Dir = root
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		return Snapshot{Workspace: root, Connection: "ERROR",
			Detail: fmt.Sprintf("启动受控 Runtime 失败：%v", err)}
	}
	// Reap this child without converting closing the UI into a forced stop. The
	// closed channel is what lets the failure path prove the reap, instead of
	// reporting "reaped" because a Kill call did not return an error.
	exited := make(chan struct{})
	go func() { _ = command.Wait(); close(exited) }()
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		result := b.Snapshot()
		if result.Connection == "CONNECTED" {
			return result
		}
		time.Sleep(150 * time.Millisecond)
	}
	// A daemon this window started must not be left behind without an endpoint
	// or a viewer. Re-check once (a slow start may have just published); if it
	// still has no endpoint, reap the child we created - nothing is lost, since
	// it never served a caller. An endpoint that exists but fails identity is
	// deliberately NOT killed: that is a foreign or insecure instance to report.
	probeCtx, probeCancel := context.WithTimeout(context.Background(), 2*time.Second)
	probe, probeErr := desktopipc.DialWorkspace(probeCtx, root)
	probeCancel()
	if probeErr == nil {
		_ = probe.Close()
		return b.Snapshot()
	}
	if errors.Is(probeErr, desktopipc.ErrNoEndpoint) {
		if killErr := command.Process.Kill(); killErr != nil {
			stage("runtime.launch_reap_kill", killErr.Error())
		}
		// "Kill returned no error" is not proof that the child is gone. Only the
		// reaper's closed channel is, so a failed or slow reap is reported as
		// unconfirmed rather than as a successful cleanup.
		select {
		case <-exited:
			// A child can publish its endpoint in the narrow window between the
			// probe and the kill. Remove that now-dead record, but only when it is
			// provably this child's, so a live replacement is never touched.
			if endpoint, readErr := desktopipc.ReadEndpoint(root); readErr == nil &&
				endpoint.PID == command.Process.Pid {
				_ = desktopipc.RemoveEndpoint(root, endpoint.RuntimeInstanceID)
			}
			stage("runtime.launch_reaped", "no reachable endpoint remains")
			return Snapshot{Workspace: root, Connection: "ERROR",
				Detail: "Runtime 未在限定时间内发布端点，已回收为它启动的进程"}
		case <-time.After(2 * time.Second):
			stage("runtime.launch_reap_unconfirmed", "the child has not exited after the kill request")
			return Snapshot{Workspace: root, Connection: "ERROR",
				Detail: "Runtime 未发布端点；回收已请求但未能确认退出"}
		}
	}
	return Snapshot{Workspace: root, Connection: "DISCONNECTED",
		Detail: fmt.Sprintf("Runtime 启动后未通过身份握手：%v", probeErr)}
}
