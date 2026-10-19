// Command hyagentd is the HyAgent runtime core of P0A-08 (#91): a real executable that owns one workspace,
// projects the accepted Goal Guard / Native Agent Loop truth over the typed local IPC contract of
// internal/desktopipc, and governs the managed processes HyAgent itself starts.
//
// It composes the accepted runtimes; it does not re-implement or bypass them:
//
//	#87 Factstore V11      - the durable facts, opened read/write exactly as the accepted runtimes do
//	#100 Goal Guard        - Goal, guard state, allowed work, blockers, human attention
//	#88 Native Agent Loop  - Work / Execution / Result records, read as durable projection
//	#93 Responsibility     - grounded owner attribution for managed resources
//	#91 resourcegov        - bounded concurrency, cancellation, orphan cleanup, CPU/RAM sampling
//
// It is not a shell runner, not a model host and not a fact store of its own; the Goal truth it reports is read
// from accepted facts, never derived from the desktop.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/resourcegov"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "hyagentd: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		workspace        = flag.String("workspace", ".", "workspace root this runtime owns")
		port             = flag.Int("port", 0, "loopback port to bind (0 selects an ephemeral port)")
		globalLimit      = flag.Uint("global-limit", 4, "maximum concurrently running managed processes")
		projectLimit     = flag.Uint("project-limit", 2, "maximum concurrently running managed processes per project")
		queueLimit       = flag.Uint("queue-limit", 4, "bounded admission queue before requests are refused")
		stopGrace        = flag.Duration("stop-grace", 5*time.Second, "grace period before an owned process is terminated")
		idleTimeout      = flag.Duration("idle-timeout", 0, "cancel a managed process that stays idle this long (0 disables)")
		workbenchManaged = flag.Bool("workbench-managed", false, "opt in to Workbench-managed last-viewer idle shutdown")
		printEndpoint    = flag.Bool("print-endpoint", false, "print public endpoint metadata without bearer credentials")
		reportPath       = flag.String("report", "", "write a machine-readable runtime report to this path")
	)
	flag.Parse()

	root, err := desktopipc.NormalizeWorkspaceRoot(*workspace)
	if err != nil {
		return err
	}
	absolute, err := desktopipc.AbsoluteWorkspace(root)
	if err != nil {
		return err
	}

	// The workspace is owned exclusively for the whole lifetime of this process, taken before any accepted fact
	// is read, before an endpoint is judged stale and before anything is published. Deciding "the previous pid
	// is dead, so I may remove its record and create mine" is a check-then-act sequence that two starting
	// runtimes can interleave, which lets the loser delete the winner's endpoint. The OS releases this lock when
	// the process ends, including a crash or a kill, so recovery never has to trust a pid from a file.
	ownership, err := desktopipc.AcquireWorkspaceLock(absolute)
	if err != nil {
		return fmt.Errorf("this workspace already has a live runtime: %w", err)
	}
	defer func() { _ = ownership.Release() }()

	guard, err := goalguard.Open(context.Background(), absolute)
	if err != nil {
		return fmt.Errorf("opening the accepted goal guard failed: %w", err)
	}
	defer func() { _ = guard.Close() }()

	store, err := factstore.Open(context.Background(), absolute)
	if err != nil {
		return fmt.Errorf("opening the accepted factstore failed: %w", err)
	}
	defer func() { _ = store.Close() }()

	schemaVersion, err := store.SchemaVersion(context.Background())
	if err != nil {
		return fmt.Errorf("reading the accepted schema version failed: %w", err)
	}
	facts := desktopipc.NewFactProjection(store)

	// Only CURRENT #93 accepted responsibility facts may authorize a managed process.
	// An empty registry fails closed; no caller can mint lifecycle ownership by declaring it.
	responsibilities, err := responsibility.Open(context.Background(), absolute)
	if err != nil {
		return fmt.Errorf("opening the accepted responsibility reader failed: %w", err)
	}
	defer func() { _ = responsibilities.Close() }()

	governor := resourcegov.New(resourcegov.Options{Responsibility: responsibilities, GlobalLimit: uint32(*globalLimit),
		PerProjectLimit: uint32(*projectLimit), QueueLimit: uint32(*queueLimit), StopGrace: *stopGrace,
		DefaultIdleTimeout: *idleTimeout, Policy: "bounded-queue-then-reject"},
		func(workID string) error { return facts.ActiveWorkReportsUncertain(context.Background(), workID) })

	workspaceID, err := desktopipc.WorkspaceIdentity(absolute)
	if err != nil {
		return err
	}
	instanceID, token, err := desktopipc.NewInstanceIdentity()
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		return fmt.Errorf("binding the loopback endpoint failed: %w", err)
	}
	boundPort := listener.Addr().(*net.TCPAddr).Port

	stopRequested := make(chan struct{}, 1)
	server, err := desktopipc.NewServer(desktopipc.Sources{
		WorkspaceRoot: absolute, WorkspaceID: workspaceID, InstanceID: instanceID, SessionToken: token,
		AppVersion: desktopipc.ApplicationVersion, Guard: guard, Facts: facts, Governor: governor,
		SchemaVersion: uint64(schemaVersion),
		RequestStop: requestStop(func(ctx context.Context, reason string) desktopipc.StopDecision {
			return decideStop(ctx, governor, facts, reason, func() {
				select {
				case stopRequested <- struct{}{}:
				default:
				}
			})
		}, stopRequested),
	})
	if err != nil {
		return err
	}

	// Lifecycle responsibility is declared by the launched daemon itself.
	// Without this explicit opt-in, a Workbench may view the Runtime but may
	// not treat a viewer relationship as permission to stop a CLI daemon.
	launchMode := ""
	if *workbenchManaged {
		launchMode = desktopipc.LaunchModeWorkbench
	}
	endpoint := desktopipc.Endpoint{ProtocolVersion: desktopipc.ProtocolVersion,
		AppVersion: desktopipc.ApplicationVersion, RuntimeInstanceID: instanceID, LaunchMode: launchMode, PID: os.Getpid(),
		Port: boundPort, WorkspaceID: workspaceID, SessionToken: token,
		FactsSchemaVersion: uint64(schemaVersion), StartedUnixMS: time.Now().UTC().UnixMilli()}
	path, err := desktopipc.WriteEndpoint(absolute, endpoint)
	if err != nil {
		return err
	}
	defer func() { _ = desktopipc.RemoveEndpoint(absolute, instanceID) }()

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(server.UnaryInterceptor),
		grpc.StreamInterceptor(server.StreamInterceptor))
	server.Register(grpcServer)

	if *printEndpoint {
		payload, err := json.Marshal(publicEndpointReport(endpoint, path, schemaVersion))
		if err != nil {
			return err
		}
		fmt.Println(string(payload))
	}
	if *reportPath != "" {
		if err := writeReport(*reportPath, endpoint, path, schemaVersion); err != nil {
			return err
		}
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- grpcServer.Serve(listener) }()

	// The accepted signal set is exactly os.Interrupt and SIGTERM, and it is already sufficient for the real
	// Windows console events: the Go runtime maps CTRL_C_EVENT and CTRL_BREAK_EVENT both onto os.Interrupt and
	// CTRL_CLOSE_EVENT/CTRL_LOGOFF_EVENT/CTRL_SHUTDOWN_EVENT onto SIGTERM (runtime/os_windows.go ctrlHandler).
	// There is no separate SIGBREAK signal on Windows in this toolchain, so nothing had to be added here; the
	// behaviour is pinned by TestConsoleBreakIsHandledAsARequestedShutdown instead.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	// Bounded idle reclamation for the lifetime of the runtime. It is wired here because the accepted
	// --idle-timeout only reached the governor's options: without a caller, an idle owned process was never
	// reclaimed. The sweeper is stopped deterministically when supervision returns, so no timer or process
	// handle outlives the runtime.
	lifecycleCtx, cancelLifecycle := context.WithCancel(context.Background())
	reclamationStopped := make(chan struct{})
	go func() {
		defer close(reclamationStopped)
		superviseIdleReclamation(lifecycleCtx, governor, *idleTimeout)
	}()
	defer func() {
		cancelLifecycle()
		<-reclamationStopped
	}()

	return superviseShutdown(governor, grpcServer, signals, stopRequested, serveErr)
}

// superviseIdleReclamation runs the bounded idle sweeper for as long as the runtime lives. With reclamation
// disabled it returns immediately and schedules nothing, so a runtime started without an idle timeout gains no
// extra polling. Each sweep only asks the governor to re-sample real CPU usage: a resource whose CPU advanced,
// a resource with an uncertain work effect and a retained resource are all left alone by the governor itself.
func superviseIdleReclamation(ctx context.Context, governor *resourcegov.Registry, idleTimeout time.Duration) {
	if governor == nil || idleTimeout <= 0 {
		return
	}
	interval := idleTimeout / 4
	if interval < time.Second {
		interval = time.Second
	}
	if interval > 30*time.Second {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = governor.ApplyIdlePolicy(ctx)
		}
	}
}

// superviseShutdown is the single shutdown coordinator for both a local RPC grace stop
// and OS termination signals. An unsettled child remains supervised in the running
// daemon; a signal never turns an uncertain Work into an orphaned unmanaged process.
// A failed IPC server also keeps supervising retained resources until they exit.
func superviseShutdown(governor *resourcegov.Registry, grpcServer *grpc.Server,
	signals <-chan os.Signal, stopRequested <-chan struct{}, serveErr <-chan error) error {
	var serverFailure error
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	stopping := false
	logged := map[string]bool{}
	for {
		select {
		case err := <-serveErr:
			if err != nil {
				serverFailure = fmt.Errorf("the local IPC server stopped: %w", err)
			} else {
				serverFailure = fmt.Errorf("the local IPC server exited unexpectedly")
			}
			// A server failure is not evidence that children are safe to abandon.
			serveErr = nil
			stopping = true
		case <-signals:
			fmt.Fprintln(os.Stderr, "hyagentd: stop signal received; checking owned resources")
			stopping = true
		case <-stopRequested:
			fmt.Fprintln(os.Stderr, "hyagentd: admitted grace stop; checking owned resources")
			stopping = true
		case <-ticker.C:
			if !stopping {
				continue
			}
		}
		if !stopping {
			continue
		}
		stopped, retained := governor.StopAll(context.Background())
		for _, resource := range stopped {
			if !logged[resource.ResourceID] {
				fmt.Fprintf(os.Stderr, "hyagentd: stopped managed resource %s (pid %d)\n",
					resource.ResourceID, resource.PID)
				logged[resource.ResourceID] = true
			}
		}
		if len(retained) != 0 {
			for _, resource := range retained {
				if !logged[resource.ResourceID] {
					fmt.Fprintf(os.Stderr, "hyagentd: BACKGROUND_CONTINUATION: retained resource %s "+
						"(pid %d) remains supervised until safe termination\n", resource.ResourceID, resource.PID)
					logged[resource.ResourceID] = true
				}
			}
			// Keep the daemon and its process handles alive. The reaper updates
			// terminal child state; the next tick retries only when it is safe.
			continue
		}
		if serverFailure == nil {
			stopServing(grpcServer, 5*time.Second)
		}
		return serverFailure
	}
}

// stopServing gives in-flight calls a bounded chance to finish. A client that
// holds a streaming WatchStatus call must not keep the runtime alive forever:
// after the grace period the transport is closed hard. Returns true when the
// graceful stop completed on its own.
func stopServing(server interface {
	GracefulStop()
	Stop()
}, grace time.Duration) bool {
	done := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(grace):
		server.Stop()
		return false
	}
}

// requestStop answers a grace stop and guarantees that a refused decision is not
// forgotten with its caller. The answer stays truthful (Accepted=false for
// BACKGROUND_CONTINUATION), but the supervisor receives a retry signal, so the
// runtime exits as soon as the blocking condition clears instead of outliving
// the last viewer that asked it to stop.
func requestStop(decide func(context.Context, string) desktopipc.StopDecision,
	stopRequested chan<- struct{}) func(context.Context, string) desktopipc.StopDecision {
	return func(ctx context.Context, reason string) desktopipc.StopDecision {
		decision := decide(ctx, reason)
		if !decision.Accepted {
			select {
			case stopRequested <- struct{}{}:
			default:
			}
		}
		return decision
	}
}

// decideStop answers a grace-stop request from accepted durable state: an owned resource that serves a work whose
// effect is not provably settled is retained, and the runtime keeps running (explicit background continuation)
// rather than blind-killing an uncertain mutation.
func decideStop(ctx context.Context, governor *resourcegov.Registry, facts *desktopipc.FactProjection,
	reason string, requestExit func()) desktopipc.StopDecision {
	resources := governor.Snapshot(ctx)
	for _, resource := range resources {
		if resource.State == resourcegov.StateRetained || resource.State == resourcegov.StateQueued {
			return desktopipc.StopDecision{Accepted: false, State: "BACKGROUND_CONTINUATION", WillExit: false,
				Detail: fmt.Sprintf("%s: managed resource %s is %s; the runtime remains its supervisor",
					reason, resource.ResourceID, resource.State)}
		}
		if resource.State != resourcegov.StateRunning {
			continue
		}
		if resource.WorkID == "" {
			// A running managed child without accepted Work cannot be proven safe to terminate
			// by the fact-based stop decision; refuse the optimistic shutdown request.
			return desktopipc.StopDecision{Accepted: false, State: "BACKGROUND_CONTINUATION", WillExit: false,
				Detail: fmt.Sprintf("%s: managed resource %s has no accepted Work attribution",
					reason, resource.ResourceID)}
		}
		if err := facts.ActiveWorkReportsUncertain(ctx, resource.WorkID); err != nil {
			return desktopipc.StopDecision{Accepted: false, State: "BACKGROUND_CONTINUATION", WillExit: false,
				Detail: fmt.Sprintf("%s: managed resource %s serves work %s (%v); the runtime continues in the "+
					"background instead of blind-killing it", reason, resource.ResourceID, resource.WorkID, err)}
		}
	}
	requestExit()
	return desktopipc.StopDecision{Accepted: true, State: "STOPPING", WillExit: true,
		Detail: fmt.Sprintf("%s: no owned resource serves an unsettled work", reason)}
}

// publicEndpointReport is the ONLY diagnostic projection of the local IPC
// endpoint. The session bearer must never appear in stdout, a report file or
// any UI-visible metadata; it lives exclusively in the private endpoint file.
func publicEndpointReport(endpoint desktopipc.Endpoint, endpointPath string, schemaVersion int) map[string]any {
	return map[string]any{
		"runtime_instance_id":  endpoint.RuntimeInstanceID,
		"pid":                  endpoint.PID,
		"port":                 endpoint.Port,
		"workspace_id":         endpoint.WorkspaceID,
		"protocol_version":     endpoint.ProtocolVersion,
		"app_version":          endpoint.AppVersion,
		"facts_schema_version": schemaVersion,
		"endpoint_path":        endpointPath,
		"loopback_only":        true,
	}
}

func writeReport(path string, endpoint desktopipc.Endpoint, endpointPath string, schemaVersion int) error {
	payload, err := json.MarshalIndent(publicEndpointReport(endpoint, endpointPath, schemaVersion), "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dirOf(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, payload, 0o644)
}

func dirOf(path string) string {
	for i := len(path) - 1; i > 0; i-- {
		if path[i] == os.PathSeparator || path[i] == '/' {
			return path[:i]
		}
	}
	return "."
}
