package main

import (
	"context"
	"fmt"
	"sync"

	"github.com/skawu/HyAgent/runtime/hyagentd/pkg/runtimeclient"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the Wails application struct. It is a thin, typed bridge between the Vue frontend and the
// hyagentd runtime's local gRPC projection contract, exposed via the public runtimeclient SDK. It
// intentionally exposes only what the contract allows: connect, read status/resources, request a graceful
// stop, watch for changes, and request a Goal-Guard-gated Work execution (RequestWork). It does NOT accept
// goals or mint authority — Work execution is admitted entirely by the runtime's Goal Guard.
type App struct {
	ctx context.Context

	mu          sync.Mutex
	client      *runtimeclient.Client
	workspace   string
	watchCancel context.CancelFunc
}

// NewApp creates a new App application struct.
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts; the context is saved so runtime events can be emitted.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// shutdown releases the runtime connection and stops any watch.
func (a *App) shutdown(ctx context.Context) {
	_ = ctx
	_ = a.StopWatch()
	_ = a.disconnect()
}

// Connect binds to the hyagentd runtime of one workspace root. It fails closed when no runtime is running,
// the workspace identity does not match, or the protocol revision is incompatible.
func (a *App) Connect(workspaceRoot string) (*runtimeclient.StatusView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client != nil {
		_ = a.client.Close()
		a.client = nil
	}
	client, err := runtimeclient.DialWorkspace(a.ctx, workspaceRoot)
	if err != nil {
		return nil, fmt.Errorf("connect to workspace %q: %w", workspaceRoot, err)
	}
	a.client = client
	a.workspace = workspaceRoot
	return a.statusLocked()
}

// Disconnect closes the runtime connection.
func (a *App) Disconnect() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.disconnect()
}

func (a *App) disconnect() error {
	a.stopWatchLocked()
	if a.client == nil {
		return nil
	}
	err := a.client.Close()
	a.client = nil
	a.workspace = ""
	return err
}

// Status returns the current accepted projection for the connected workspace.
func (a *App) Status() (*runtimeclient.StatusView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil {
		return nil, fmt.Errorf("not connected: call Connect first")
	}
	return a.statusLocked()
}

func (a *App) statusLocked() (*runtimeclient.StatusView, error) {
	resp, err := a.client.Status(a.ctx, "")
	if err != nil {
		return nil, fmt.Errorf("reading status: %w", err)
	}
	return resp, nil
}

// Resources returns the owned managed-resource snapshot and budget for the connected workspace.
func (a *App) Resources() (*runtimeclient.ResourcesView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil {
		return nil, fmt.Errorf("not connected: call Connect first")
	}
	return a.client.Resources(a.ctx)
}

// GraceStop requests a controlled stop of the runtime; it never force-kills an uncertain mutation.
func (a *App) GraceStop(reason string) (*runtimeclient.GraceStopView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil {
		return nil, fmt.Errorf("not connected: call Connect first")
	}
	return a.client.GraceStop(a.ctx, reason)
}

// RequestWork asks the hyagentd runtime to execute one governed Work. The runtime decides admission through
// the Goal Guard; this bridge never mints authority. A non-admitted request returns Admitted=false with the
// decision and reasons; an admitted request reports the execution id from the runtime's owned executor.
func (a *App) RequestWork(req *runtimeclient.WorkRequestView) (*runtimeclient.WorkResponseView, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.client == nil {
		return nil, fmt.Errorf("not connected: call Connect first")
	}
	return a.client.RequestWork(a.ctx, req)
}

// StartWatch opens the change stream and forwards each projection to the frontend as a "hyagent:status"
// event. A second call replaces the previous watch.
func (a *App) StartWatch(pollMillis uint32) error {
	a.mu.Lock()
	if a.client == nil {
		a.mu.Unlock()
		return fmt.Errorf("not connected: call Connect first")
	}
	a.stopWatchLocked()
	ctx, cancel := context.WithCancel(a.ctx)
	a.watchCancel = cancel
	client := a.client
	a.mu.Unlock()

	if pollMillis == 0 {
		pollMillis = 1000
	}
	stream, err := client.Watch(ctx, "", pollMillis)
	if err != nil {
		cancel()
		return fmt.Errorf("opening watch stream: %w", err)
	}
	go func() {
		for {
			resp, recvErr := stream.Recv()
			if recvErr != nil {
				runtime.EventsEmit(a.ctx, "hyagent:status-error", recvErr.Error())
				return
			}
			runtime.EventsEmit(a.ctx, "hyagent:status", resp)
		}
	}()
	return nil
}

// StopWatch ends any active watch.
func (a *App) StopWatch() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopWatchLocked()
	return nil
}

func (a *App) stopWatchLocked() {
	if a.watchCancel != nil {
		a.watchCancel()
		a.watchCancel = nil
	}
}
