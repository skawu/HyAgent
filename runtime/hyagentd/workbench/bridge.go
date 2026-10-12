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
    mu sync.RWMutex
    window context.Context
    root string
    focus string
    launching bool
}

func (b *Bridge) startup(ctx context.Context) {
    b.mu.Lock()
    b.window = ctx
    b.mu.Unlock()
}
func (b *Bridge) shutdown(context.Context) {
    // Closing the last UI does not own or kill running Work. Ask the Runtime
    // to make its own fact-based stop decision; uncertain Work must remain
    // supervised if the daemon refuses an idle shutdown.
    b.mu.Lock()
    root := b.root
    b.window = nil
    b.mu.Unlock()
    if root == "" {
        return
    }
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()
    client, err := desktopipc.DialWorkspace(ctx, root)
    if err != nil {
        return // absent/incompatible endpoints are never displaced
    }
    defer func() { _ = client.Close() }()
    _, _ = client.GraceStop(ctx, "workbench window closed")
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
    b.mu.Lock()
    b.root = absolute
    b.focus = "" // Work focus is scoped to a single accepted workspace.
    b.mu.Unlock()
    stage("choose_workspace.accepted", fmt.Sprintf("workspace=%s", absolute))
    return b.Snapshot()
}

func (b *Bridge) Snapshot() Snapshot {
    b.mu.RLock()
    root := b.root
    focus := b.focus
    b.mu.RUnlock()
    if root == "" {
        return Snapshot{Connection: "NO_WORKSPACE", Detail: "请先选择本地工作区"}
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
    if !allowed {
        b.mu.Lock()
        if b.root == root && b.focus == focus {
            b.focus = ""
        }
        b.mu.Unlock()
    }
    return snapshot
}

// FocusWork reads details of a Work that the accepted Goal Guard has
// exposed as allowed. It does NOT admit, start or accept a Work. The renderer
// cannot use this method to enumerate arbitrary Factstore subjects.
func (b *Bridge) FocusWork(workID string) Snapshot {
    b.mu.RLock()
    root := b.root
    b.mu.RUnlock()
    if root == "" {
        return Snapshot{Connection: "NO_WORKSPACE", Detail: "请先选择工作区"}
    }
    if workID == "" {
        b.mu.Lock()
        if b.root == root { b.focus = "" }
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
    if b.root == root { b.focus = workID }
    b.mu.Unlock()
    return b.Snapshot()
}

// StartRuntime can ONLY launch the packaged sibling binary, not a
// user-supplied command or renderer-controlled executable. A foreign live or
// insecure endpoint is never replaced automatically.
func (b *Bridge) StartRuntime() Snapshot {
    b.mu.Lock()
    if b.launching {
        b.mu.Unlock()
        return Snapshot{Connection: "STARTING", Detail: "Runtime 已在启动"}
    }
    b.launching = true
    root := b.root
    b.mu.Unlock()
    defer func() { b.mu.Lock(); b.launching = false; b.mu.Unlock() }()
    if root == "" {
        return Snapshot{Connection: "NO_WORKSPACE", Detail: "请先选择本地工作区"}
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
    command := exec.Command(daemon, "--workspace", root)
    command.Dir = root
    command.Stderr = os.Stderr
    if err := command.Start(); err != nil {
        return Snapshot{Workspace: root, Connection: "ERROR",
            Detail: fmt.Sprintf("启动受控 Runtime 失败：%v", err)}
    }
    // Reap this child without converting closing the UI into a forced stop.
    go func() { _ = command.Wait() }()
    deadline := time.Now().Add(6 * time.Second)
    for time.Now().Before(deadline) {
        result := b.Snapshot()
        if result.Connection == "CONNECTED" {
            return result
        }
        time.Sleep(150 * time.Millisecond)
    }
    return Snapshot{Workspace: root, Connection: "DISCONNECTED",
        Detail: "Runtime 启动后未通过身份握手；请查看本地 Runtime 日志"}
}
