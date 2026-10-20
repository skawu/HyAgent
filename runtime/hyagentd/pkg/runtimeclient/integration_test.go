package runtimeclient

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/resourcegov"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// startRuntime boots a real, in-process hyagentd-equivalent runtime over the exact local IPC contract the
// Workbench talks to: the accepted Goal Guard, Factstore projection, #93 responsibility reader and resource
// governor, published through a loopback gRPC server and a workspace endpoint record. This is the genuine
// "backend" the desktop is bound to — not a stub — so the test proves the projection/control contract works
// over the wire, not merely that structs map.
func startRuntime(t *testing.T) (workspace string, stop func()) {
	t.Helper()
	ws := t.TempDir()
	ctx := context.Background()

	guard, err := goalguard.Open(ctx, ws)
	if err != nil {
		t.Fatalf("opening the accepted goal guard: %v", err)
	}
	if _, err := guard.BootstrapGoal(ctx, "goal.p0a08", goalguard.GoalContract{
		Why:              "end-to-end contract proof",
		ExpectedOutcome:  "the desktop workbench reflects accepted runtime truth",
		Scope:            []string{"work.desktop"},
		RequiredEvidence: []string{"ev.desktop"},
		Acceptance:       []string{"owner review"},
	}); err != nil {
		t.Fatalf("bootstrapping the accepted goal: %v", err)
	}

	store, err := factstore.Open(ctx, ws)
	if err != nil {
		t.Fatalf("opening the accepted factstore: %v", err)
	}
	schemaVersion, err := store.SchemaVersion(ctx)
	if err != nil {
		t.Fatalf("reading the accepted schema version: %v", err)
	}
	facts := desktopipc.NewFactProjection(store)

	// The accepted #93 responsibility reader is bound exactly as cmd/hyagentd binds it: without it the governor
	// fails every Start closed, so the runtime would be unable to project any owned resource.
	responsibilities, err := responsibility.Open(ctx, ws)
	if err != nil {
		t.Fatalf("opening the accepted responsibility reader: %v", err)
	}
	governor := resourcegov.New(resourcegov.Options{Responsibility: responsibilities, GlobalLimit: 2,
		StopGrace: 300 * time.Millisecond},
		func(workID string) error { return facts.ActiveWorkReportsUncertain(ctx, workID) })

	workspaceID, err := desktopipc.WorkspaceIdentity(ws)
	if err != nil {
		t.Fatalf("deriving the workspace identity: %v", err)
	}
	instanceID, token, err := desktopipc.NewInstanceIdentity()
	if err != nil {
		t.Fatalf("creating the runtime identity: %v", err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("binding the loopback endpoint: %v", err)
	}
	server, err := desktopipc.NewServer(desktopipc.Sources{WorkspaceRoot: ws, WorkspaceID: workspaceID,
		InstanceID: instanceID, SessionToken: token, Guard: guard, Facts: facts, Governor: governor,
		SchemaVersion: uint64(schemaVersion),
		RequestStop: func(_ context.Context, _ string) desktopipc.StopDecision {
			return desktopipc.StopDecision{Accepted: true, State: "STOPPING", WillExit: true}
		},
		ExecuteWork: func(_ context.Context, workID, actionID string) (string, error) {
			return "exec-" + actionID, nil
		}})
	if err != nil {
		t.Fatalf("creating the ipc server: %v", err)
	}
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(server.UnaryInterceptor),
		grpc.StreamInterceptor(server.StreamInterceptor))
	server.Register(grpcServer)
	go func() { _ = grpcServer.Serve(listener) }()

	endpoint := desktopipc.Endpoint{ProtocolVersion: desktopipc.ProtocolVersion,
		AppVersion: desktopipc.ApplicationVersion, RuntimeInstanceID: instanceID, PID: os.Getpid(),
		Port: listener.Addr().(*net.TCPAddr).Port, WorkspaceID: workspaceID, SessionToken: token,
		FactsSchemaVersion: uint64(schemaVersion), StartedUnixMS: time.Now().UTC().UnixMilli()}
	if _, err := desktopipc.WriteEndpoint(ws, endpoint); err != nil {
		t.Fatalf("writing the endpoint record: %v", err)
	}

	stop = func() {
		grpcServer.Stop()
		_ = desktopipc.RemoveEndpoint(ws, instanceID)
		_ = responsibilities.Close()
		_ = store.Close()
		_ = guard.Close()
	}
	return ws, stop
}

// TestRuntimeClientRoundTrip proves the Workbench's public SDK actually drives the real runtime contract: the
// desktop connects to the workspace endpoint, reads the accepted Goal projection and the resource budget,
// receives a live Watch projection, and requests a graceful stop — all over real gRPC.
func TestRuntimeClientRoundTrip(t *testing.T) {
	ws, stop := startRuntime(t)
	defer stop()
	ctx := context.Background()

	client, err := DialWorkspace(ctx, ws)
	if err != nil {
		t.Fatalf("DialWorkspace: %v", err)
	}
	defer client.Close()

	status, err := client.Status(ctx, "")
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.WorkspaceID == "" {
		t.Fatal("the projection must carry the workspace identity")
	}
	if status.Goal == nil || status.Goal.GoalID != "goal.p0a08" {
		t.Fatalf("the projection must carry the accepted goal: %+v", status.Goal)
	}
	if status.Goal.GuardState == "" {
		t.Fatal("the projection must carry the guard state")
	}

	resources, err := client.Resources(ctx)
	if err != nil {
		t.Fatalf("Resources: %v", err)
	}
	if resources.Budget == nil || resources.Budget.GlobalLimit != 2 {
		t.Fatalf("the projection must carry the resource budget: %+v", resources.Budget)
	}

	stream, err := client.Watch(ctx, "", 100)
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	first, err := stream.Recv()
	if err != nil {
		t.Fatalf("first watch projection: %v", err)
	}
	if first.WorkspaceID != status.WorkspaceID {
		t.Fatalf("the watch must start from the accepted workspace identity: %+v", first)
	}

	grace, err := client.GraceStop(ctx, "end-to-end integration test")
	if err != nil {
		t.Fatalf("GraceStop: %v", err)
	}
	if !grace.Accepted || !grace.RuntimeWillExit {
		t.Fatalf("the admitted graceful stop must be accepted and exit: %+v", grace)
	}
	if grace.State != "STOPPING" {
		t.Fatalf("the stop decision state must be reported: %+v", grace)
	}
}

// TestRuntimeClientRequestWork proves the Workbench's public SDK drives the new managed-Work-execution surface
// through the real Goal Guard over gRPC: an in-scope request is admitted and dispatched, and an undeclared one
// is refused closed and never dispatched.
func TestRuntimeClientRequestWork(t *testing.T) {
	ws, stop := startRuntime(t)
	defer stop()
	ctx := context.Background()
	client, err := DialWorkspace(ctx, ws)
	if err != nil {
		t.Fatalf("DialWorkspace: %v", err)
	}
	defer client.Close()

	goal, err := client.Status(ctx, "")
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if goal.Goal == nil {
		t.Fatal("the projection must carry the accepted goal")
	}
	rev := goal.Goal.Revision

	allowed, err := client.RequestWork(ctx, &WorkRequestView{WorkID: "work.desktop.req", ActionID: "act.allow",
		ActionClass: "work.desktop", ServesOutcome: "the desktop workbench reflects accepted runtime truth",
		AdvancesEvidence: []string{"ev.desktop"}, ExpectedRevision: rev})
	if err != nil {
		t.Fatalf("RequestWork (allowed): %v", err)
	}
	if !allowed.Admitted || allowed.Outcome != "WORK_OUTCOME_ALLOW" || !allowed.Executed || allowed.ExecutionID == "" {
		t.Fatalf("an in-scope request must be admitted and dispatched: %+v", allowed)
	}

	refused, err := client.RequestWork(ctx, &WorkRequestView{WorkID: "work.desktop.req2", ActionID: "act.drift",
		ActionClass: "work.random", ExpectedRevision: rev})
	if err != nil {
		t.Fatalf("RequestWork (refused): %v", err)
	}
	if refused.Admitted || refused.Executed {
		t.Fatalf("an undeclared request must be refused closed and never dispatched: %+v", refused)
	}
}
