package desktopipc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/agentloop"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc/gen/hyagentv1"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/factstore"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/goalguard"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/resourcegov"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// harness wires the accepted runtimes into a real local gRPC server exactly as cmd/hyagentd does.
type harness struct {
	t         *testing.T
	workspace string
	guard     *goalguard.Guard
	store     *factstore.Store
	// responsibilities is the accepted #93 reader the governor verifies ownership against, exactly as the
	// production runtime binds it.
	responsibilities *responsibility.Registry
	governor         *resourcegov.Registry
	server           *Server
	grpcServer       *grpc.Server
	listener         net.Listener
	endpoint         Endpoint
	client           *Client
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	workspace := t.TempDir()
	guard, err := goalguard.Open(context.Background(), workspace)
	if err != nil {
		t.Fatalf("opening the accepted goal guard: %v", err)
	}
	if _, err := guard.BootstrapGoal(context.Background(), "goal.p0a08", testContract()); err != nil {
		t.Fatalf("bootstrapping the goal: %v", err)
	}
	store, err := factstore.Open(context.Background(), workspace)
	if err != nil {
		t.Fatalf("opening the accepted factstore: %v", err)
	}
	schemaVersion, err := store.SchemaVersion(context.Background())
	if err != nil {
		t.Fatalf("reading the accepted schema version: %v", err)
	}
	facts := NewFactProjection(store)
	// The accepted #93 responsibility reader is bound exactly as cmd/hyagentd binds it. Without it the governor
	// fails every Start closed ("no accepted #93 responsibility reader is bound"), so a harness that omitted it
	// could not exercise the real grounding rule at all.
	responsibilities, err := responsibility.Open(context.Background(), workspace)
	if err != nil {
		t.Fatalf("opening the accepted responsibility reader: %v", err)
	}
	governor := resourcegov.New(resourcegov.Options{Responsibility: responsibilities, GlobalLimit: 2,
		StopGrace: 300 * time.Millisecond},
		func(workID string) error { return facts.ActiveWorkReportsUncertain(context.Background(), workID) })
	workspaceID, err := WorkspaceIdentity(workspace)
	if err != nil {
		t.Fatalf("deriving the workspace identity: %v", err)
	}
	instanceID, token, err := NewInstanceIdentity()
	if err != nil {
		t.Fatalf("creating the runtime identity: %v", err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("binding the loopback endpoint: %v", err)
	}
	stopCh := make(chan struct{}, 1)
	server, err := NewServer(Sources{WorkspaceRoot: workspace, WorkspaceID: workspaceID,
		InstanceID: instanceID, SessionToken: token, Guard: guard, Facts: facts, Governor: governor,
		SchemaVersion: uint64(schemaVersion),
		RequestStop: func(ctx context.Context, reason string) StopDecision {
			select {
			case stopCh <- struct{}{}:
			default:
			}
			return StopDecision{Accepted: true, State: "STOPPING", WillExit: true, Detail: reason}
		},
		// The harness binds a real executor so RequestWork can be exercised end-to-end; it only runs after the
		// Goal Guard has admitted the request, so the desktop never reaches execution authority.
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

	endpoint := Endpoint{ProtocolVersion: ProtocolVersion, AppVersion: ApplicationVersion,
		RuntimeInstanceID: instanceID, PID: os.Getpid(), Port: listener.Addr().(*net.TCPAddr).Port,
		WorkspaceID: workspaceID, SessionToken: token, FactsSchemaVersion: uint64(schemaVersion),
		StartedUnixMS: time.Now().UTC().UnixMilli()}
	if _, err := WriteEndpoint(workspace, endpoint); err != nil {
		t.Fatalf("writing the endpoint record: %v", err)
	}
	client, err := Dial(context.Background(), endpoint)
	if err != nil {
		t.Fatalf("dialling the runtime: %v", err)
	}
	h := &harness{t: t, workspace: workspace, guard: guard, store: store, responsibilities: responsibilities,
		governor: governor, server: server, grpcServer: grpcServer, listener: listener, endpoint: endpoint,
		client: client}
	t.Cleanup(func() {
		_ = client.Close()
		grpcServer.Stop()
		_ = RemoveEndpoint(workspace, instanceID)
		_ = responsibilities.Close()
		_ = store.Close()
		_ = guard.Close()
	})
	return h
}

func testContract() goalguard.GoalContract {
	return goalguard.GoalContract{
		Why:              "ship a governed desktop runtime",
		StateChange:      "the desktop workbench reflects accepted runtime truth",
		ExpectedOutcome:  "a two-core-process vertical slice with truthful status",
		Scope:            []string{"work.desktop"},
		OutOfScope:       []string{"work.unrelated"},
		Invariants:       []string{"localhost is not ownership"},
		RequiredEvidence: []string{"ev.desktop"},
		Acceptance:       []string{"owner review"},
		StopConditions:   []string{"STOP_IF_CANCELLED"},
		BlockingBoundary: "blocked only when the runtime cannot be reached",
		HumanDecisions:   []string{"scope change"},
	}
}

// TestLocalSecurityGate proves TP02-02: the loopback endpoint accepts only the caller that presents the
// workspace session identity, refuses a foreign or mismatched caller categorically, and mutates no fact while
// doing so.
func TestLocalSecurityGate(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	before, err := h.guard.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("reading the accepted goal: %v", err)
	}

	// a caller without the session identity is refused outright
	raw, err := grpc.NewClient(h.endpoint.Address(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("creating the unidentified client: %v", err)
	}
	defer func() { _ = raw.Close() }()
	unidentified := hyagentv1.NewRuntimeClient(raw)
	if _, err := unidentified.GetStatus(ctx, &hyagentv1.StatusRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("a caller without the session identity must be refused, got %v", err)
	}
	if _, err := unidentified.Handshake(ctx, &hyagentv1.HandshakeRequest{}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("the handshake must be refused without the session identity, got %v", err)
	}
	stream, err := unidentified.WatchStatus(ctx, &hyagentv1.WatchStatusRequest{})
	if err == nil {
		_, err = stream.Recv()
	}
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("the stream must be refused without the session identity, got %v", err)
	}

	// a caller with the session identity but the wrong workspace is refused, and the mismatch is named
	wrongWorkspace := h.endpoint
	wrongWorkspace.WorkspaceID = "ws-0000000000000000"
	foreign, err := Dial(ctx, wrongWorkspace)
	if err != nil {
		t.Fatalf("dialling with a foreign workspace claim: %v", err)
	}
	defer func() { _ = foreign.Close() }()
	if _, err := foreign.Status(ctx, ""); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("a foreign workspace claim must be refused, got %v", err)
	}
	if _, err := foreign.Handshake(ctx, &hyagentv1.HandshakeRequest{ProtocolVersion: ProtocolVersion,
		WorkspaceId: "ws-0000000000000000"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("the transport gate must refuse a foreign workspace before the handshake runs, got %v", err)
	}

	// a payload-level mismatch (the metadata is correct, the question is not) answers categorically without a
	// transport fault, so the desktop can tell "wrong workspace" from "cannot talk to the runtime at all"
	handshake, err := h.client.Handshake(ctx, &hyagentv1.HandshakeRequest{ProtocolVersion: ProtocolVersion,
		WorkspaceId: "ws-0000000000000000"})
	if err != nil {
		t.Fatalf("the handshake answers categorically instead of faulting: %v", err)
	}
	if handshake.GetCompatible() || handshake.GetErrorCategory() !=
		hyagentv1.ErrorCategory_ERROR_CATEGORY_WORKSPACE_MISMATCH {
		t.Fatalf("the handshake must name the workspace mismatch categorically: %+v", handshake)
	}
	incompatibleVersion, err := h.client.Handshake(ctx, &hyagentv1.HandshakeRequest{
		ProtocolVersion: ProtocolVersion + 7, WorkspaceId: h.endpoint.WorkspaceID})
	if err != nil {
		t.Fatalf("an incompatible revision answers categorically instead of faulting: %v", err)
	}
	if incompatibleVersion.GetCompatible() || incompatibleVersion.GetErrorCategory() !=
		hyagentv1.ErrorCategory_ERROR_CATEGORY_PROTOCOL_VERSION {
		t.Fatalf("the handshake must name the revision mismatch categorically: %+v", incompatibleVersion)
	}

	// the same workspace still reuses the runtime safely
	reused, err := DialWorkspace(ctx, h.workspace)
	if err != nil {
		t.Fatalf("the matching workspace must still reuse the runtime: %v", err)
	}
	defer func() { _ = reused.Close() }()

	// and the projection itself refuses an incompatible protocol revision, categorically
	incompatible, err := Dial(ctx, h.endpoint, grpc.WithUnaryInterceptor(func(ctx context.Context, method string,
		req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx = withProtocolOverride(ctx, ProtocolVersion+7)
		return invoker(ctx, method, req, reply, cc, opts...)
	}))
	if err != nil {
		t.Fatalf("dialling with an incompatible protocol claim: %v", err)
	}
	defer func() { _ = incompatible.Close() }()
	_, err = incompatible.Status(ctx, "")
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("an incompatible protocol revision must be refused, got %v", err)
	}

	// no refusal may have changed any accepted fact
	after, err := h.guard.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("reading the accepted goal after the refusals: %v", err)
	}
	if before.GoalID != after.GoalID || before.Revision != after.Revision || before.FactID != after.FactID {
		t.Fatalf("a refused caller must not change the accepted goal: before=%+v after=%+v", before, after)
	}
}

// TestPublicInstanceIdentityCannotAuthorize verifies a real local gRPC call cannot recover the
// session bearer from the runtime instance ID displayed in status and diagnostics.
func TestPublicInstanceIdentityCannotAuthorize(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	before, err := h.guard.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("reading accepted goal before attack: %v", err)
	}
	published := h.server.InstanceID()
	if !strings.HasPrefix(published, "rt-") {
		t.Fatalf("unexpected public runtime instance format: %q", published)
	}
	guessedToken := strings.TrimPrefix(published, "rt-")
	if guessedToken == h.endpoint.SessionToken {
		t.Fatal("public instance ID deterministically discloses the session bearer")
	}
	if len(h.endpoint.SessionToken) != 64 {
		t.Fatalf("session bearer must have 256 bits of random material, got %d hex digits",
			len(h.endpoint.SessionToken))
	}

	for _, guess := range []string{guessedToken, published} {
		spoof := h.endpoint
		spoof.SessionToken = guess
		attacker, err := Dial(ctx, spoof)
		if err != nil {
			t.Fatalf("connecting guessed bearer to actual gRPC endpoint: %v", err)
		}
		_, callErr := attacker.Status(ctx, "")
		_ = attacker.Close()
		if status.Code(callErr) != codes.Unauthenticated {
			t.Fatalf("public instance ID must not authenticate to runtime, guessed=%q: %v", guess, callErr)
		}
	}
	if _, err := h.client.Status(ctx, ""); err != nil {
		t.Fatalf("private endpoint bearer must still authenticate: %v", err)
	}
	after, err := h.guard.CurrentGoal(ctx)
	if err != nil {
		t.Fatalf("reading accepted goal after attack: %v", err)
	}
	if before.GoalID != after.GoalID || before.Revision != after.Revision || before.FactID != after.FactID {
		t.Fatalf("guessed bearer calls changed accepted goal: before=%+v after=%+v", before, after)
	}
}

// TestProtocolMetadataMustBePresent proves missing, blank and ambiguous versions fail closed before
// any gRPC method handler; repeated compatible versions are still accepted.
func TestProtocolMetadataMustBePresent(t *testing.T) {
	h := newHarness(t)
	base := metadata.Pairs(MetadataSessionKey, h.endpoint.SessionToken,
		MetadataWorkspaceKey, h.endpoint.WorkspaceID)
	testCases := []struct {
		name      string
		versions  []string
		wantError codes.Code
	}{
		{name: "missing", wantError: codes.FailedPrecondition},
		{name: "empty", versions: []string{""}, wantError: codes.FailedPrecondition},
		{name: "compatible", versions: []string{fmt.Sprint(ProtocolVersion)}, wantError: codes.OK},
		{name: "compatible repeated", versions: []string{fmt.Sprint(ProtocolVersion), fmt.Sprint(ProtocolVersion)}, wantError: codes.OK},
		{name: "compatible then blank", versions: []string{fmt.Sprint(ProtocolVersion), ""}, wantError: codes.FailedPrecondition},
		{name: "compatible then incompatible", versions: []string{fmt.Sprint(ProtocolVersion), fmt.Sprint(ProtocolVersion + 1)}, wantError: codes.FailedPrecondition},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			md := base.Copy()
			for _, version := range tc.versions {
				md.Append(MetadataProtocolKey, version)
			}
			ctx := metadata.NewIncomingContext(context.Background(), md)
			if got := status.Code(h.server.authenticate(ctx)); got != tc.wantError {
				t.Fatalf("protocol metadata %q should yield %s, got %s",
					tc.versions, tc.wantError, got)
			}
		})
	}
}

// withProtocolOverride replaces the protocol metadata of a call, so a test can present an incompatible revision.
func withProtocolOverride(ctx context.Context, version uint32) context.Context {
	return metadata.AppendToOutgoingContext(ctx, MetadataProtocolKey, fmt.Sprint(version))
}

// TestProjectionReflectsAcceptedFacts proves TP02-01: the projection is derived from accepted durable state, so
// a Work that the accepted loop registers and completes is visible through the typed contract.
func TestProjectionReflectsAcceptedFacts(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	handshake, err := h.client.Handshake(ctx, &hyagentv1.HandshakeRequest{ClientId: "hyagent-desktop",
		ProtocolVersion: ProtocolVersion, WorkspaceId: h.endpoint.WorkspaceID})
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	if !handshake.GetCompatible() || handshake.GetProtocolVersion() != ProtocolVersion {
		t.Fatalf("the handshake must negotiate this contract: %+v", handshake)
	}
	if got := handshake.GetAllowedControls(); len(got) != 2 || got[0] != "grace_stop" || got[1] != "request_work" {
		t.Fatalf("the admitted control surface must be the graceful stop and the guarded work request: %v", got)
	}

	status, err := h.client.Status(ctx, "")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.GetGoal().GetGoalId() != "goal.p0a08" || status.GetGoal().GetGuardState() == "" {
		t.Fatalf("the projection must carry the accepted goal: %+v", status.GetGoal())
	}
	if status.GetFactsSchemaVersion() != 11 {
		t.Fatalf("the projection must report the accepted schema version, got %d",
			status.GetFactsSchemaVersion())
	}

	// the accepted loop registers and completes a Work: the projection follows the durable change
	registry, err := agentloop.NewToolRegistry(declaredTool{})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	scripted := agentloop.NewScriptedProvider()
	loop, err := agentloop.Open(ctx, h.workspace, agentloop.Options{Provider: scripted, Tools: registry})
	if err != nil {
		t.Fatalf("opening the accepted loop: %v", err)
	}
	defer func() { _ = loop.Close() }()
	work, err := loop.RegisterWork(ctx, agentloop.Work{WorkID: "work.desktop.status", Title: "projected work",
		WorkClass: "work.desktop", ActionClass: "work.desktop",
		ServesOutcome: testContract().ExpectedOutcome, AdvancesEvidence: []string{"ev.desktop"}})
	if err != nil {
		t.Fatalf("registering the work: %v", err)
	}
	pending, err := h.client.Status(ctx, work.WorkID)
	if err != nil {
		t.Fatalf("status of the pending work: %v", err)
	}
	if pending.GetWork().GetState() != string(agentloop.WorkPending) {
		t.Fatalf("the projection must show the pending accepted work: %+v", pending.GetWork())
	}

	watchCtx, cancelWatch := context.WithCancel(ctx)
	defer cancelWatch()
	stream, err := h.client.Watch(ctx, work.WorkID, 100)
	if err != nil {
		t.Fatalf("watch: %v", err)
	}
	first, err := stream.Recv()
	if err != nil {
		t.Fatalf("first watch projection: %v", err)
	}
	if first.GetWork().GetState() != string(agentloop.WorkPending) {
		t.Fatalf("the watch must start from the accepted state: %+v", first.GetWork())
	}

	scripted.Script(work.WorkID, agentloop.ProviderResponse{Proposals: []agentloop.ToolProposal{
		{ActionID: "act.desktop", ToolID: "tool.desktop.probe"}}},
		agentloop.ProviderResponse{Final: true, Summary: "probed"})
	outcome, err := loop.RunWork(watchCtx, work.WorkID, agentloop.Budget{MaxTurns: 3, MaxToolInvocations: 3})
	if err != nil {
		t.Fatalf("running the accepted work: %v", err)
	}
	if outcome.WorkState != agentloop.WorkSucceeded {
		t.Fatalf("the accepted work must succeed: %+v", outcome)
	}

	changed := waitForProjection(t, stream, func(response *hyagentv1.StatusResponse) bool {
		return response.GetWork().GetState() == string(agentloop.WorkSucceeded)
	})
	if changed.GetWork().GetResultId() == "" || !changed.GetWork().GetProcessStarted() {
		t.Fatalf("the projection must carry the accepted execution truth: %+v", changed.GetWork())
	}
	if changed.GetWork().GetResultState() != string(agentloop.ResultPass) {
		t.Fatalf("the projection must carry the accepted result state: %+v", changed.GetWork())
	}
}

// openAcceptedLoopWithWork opens the accepted Native Agent Loop on the harness workspace and registers one real
// Work, so a managed resource or projection can reference genuine accepted Work instead of a bare label.
func openAcceptedLoopWithWork(t *testing.T, h *harness, workID string) *agentloop.Loop {
	t.Helper()
	registry, err := agentloop.NewToolRegistry(declaredTool{})
	if err != nil {
		t.Fatalf("registry: %v", err)
	}
	loop, err := agentloop.Open(context.Background(), h.workspace, agentloop.Options{
		Provider: agentloop.NewScriptedProvider(), Tools: registry})
	if err != nil {
		t.Fatalf("opening the accepted loop: %v", err)
	}
	if _, err := loop.RegisterWork(context.Background(), agentloop.Work{WorkID: workID,
		Title: "serve the managed desktop resource", WorkClass: "work.desktop", ActionClass: "work.desktop",
		ServesOutcome: testContract().ExpectedOutcome}); err != nil {
		_ = loop.Close()
		t.Fatalf("registering the served work: %v", err)
	}
	return loop
}

// TestUnattributedResourceIsRetainedNotKilled proves the accepted safety rule at the governor boundary: a real
// owned process whose work effect cannot be proven settled is never blind-killed. The refusal is reported, the
// process keeps running under supervision until it exits on its own, and the projection never claims a stop that
// did not happen.
func TestUnattributedResourceIsRetainedNotKilled(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	executable, args := managedShortFixture(t)
	spec := resourcegov.Spec{ResourceID: "resource.desktop.unattributed", Kind: resourcegov.KindProcess,
		Purpose: "helper without accepted work attribution", Principal: "hyagentd",
		Executable: executable, Args: args, ProjectID: "project.desktop",
		Ownership: resourcegov.Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, Source: "owner decision: managed runtime process",
			ManagedResourceContractID: "mrc.p0a08.unattributed"}}
	registerGroundedOwnership(t, h.responsibilities, spec)
	resource, err := h.governor.Start(ctx, spec)
	if err != nil {
		t.Fatalf("starting the managed resource: %v", err)
	}

	if _, err := h.governor.Cancel(ctx, resource.ResourceID); !errors.Is(err, resourcegov.ErrUncertainWork) {
		t.Fatalf("a resource with no accepted Work attribution must not be stopped: %v", err)
	}
	live, err := h.governor.Get(resource.ResourceID)
	if err != nil {
		t.Fatalf("reading the retained resource: %v", err)
	}
	if live.State == resourcegov.StateExited || live.State == resourcegov.StateCancelled {
		t.Fatalf("a refused stop must not have terminated the real process: %+v", live)
	}
	resources, err := h.client.Resources(ctx)
	if err != nil {
		t.Fatalf("listing owned resources: %v", err)
	}
	if len(resources.GetResources()) != 1 || resources.GetResources()[0].GetState() == "CANCELLED" {
		t.Fatalf("the projection must still show the supervised resource, not a stop that never happened: %+v",
			resources.GetResources())
	}

	// supervision continues: the refused process is still accounted when it exits on its own
	waitForCondition(t, 20*time.Second, func() bool {
		current, err := h.governor.Get(resource.ResourceID)
		return err == nil && current.State == resourcegov.StateExited
	}, "the retained process must stay supervised until it really exits")
}

// registerGroundedOwnership writes the accepted #93 facts the governor verifies, through the real
// responsibility API rather than a fake ownership callback. The governor still reads them back through the
// accepted reader, so a resource whose managed contract or independent authority evidence is missing continues
// to fail closed.
func registerGroundedOwnership(t *testing.T, responsibilities *responsibility.Registry, spec resourcegov.Spec) {
	t.Helper()
	ctx := context.Background()
	if _, err := responsibilities.RegisterResource(ctx, responsibility.Resource{
		ResourceID: spec.ResourceID, Kind: "helper_process", DisplayName: spec.Purpose}); err != nil {
		t.Fatalf("register accepted resource: %v", err)
	}
	contract, err := responsibilities.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID:        spec.Ownership.ManagedResourceContractID,
		Kind:              responsibility.EvidenceManagedResourceContract,
		ManagedResourceID: spec.ResourceID,
		Locator:           spec.Ownership.Source,
		Basis:             "accepted managed runtime process contract",
		CoveredDimensions: []responsibility.Dimension{
			responsibility.DimensionLifecycle, responsibility.DimensionResource},
	})
	if err != nil {
		t.Fatalf("register managed resource contract evidence: %v", err)
	}
	for _, dimension := range contract.CoveredDimensions {
		if _, err := responsibilities.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
			ClaimID: "claim." + spec.ResourceID + "." + string(dimension), ResourceID: spec.ResourceID,
			Dimension: dimension, Party: responsibility.PartyHyAgent, EvidenceID: contract.EvidenceID,
			Basis: contract.Basis}); err != nil {
			t.Fatalf("write accepted %s claim: %v", dimension, err)
		}
	}
	authority, err := responsibilities.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID: "ev." + spec.ResourceID + ".authority",
		Kind:       responsibility.EvidenceProductAuthority,
		Locator:    "TPR-FORM-005#test-owned-resource",
		Basis:      "independent product authority for the test owned process",
	})
	if err != nil {
		t.Fatalf("register authority evidence: %v", err)
	}
	if _, err := responsibilities.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
		ClaimID: "claim." + spec.ResourceID + ".AUTHORITY", ResourceID: spec.ResourceID,
		Dimension: responsibility.DimensionAuthority, Party: responsibility.PartyHyAgent,
		EvidenceID: authority.EvidenceID, Basis: authority.Basis}); err != nil {
		t.Fatalf("write accepted authority claim: %v", err)
	}
}

// TestOwnedResourceProjection proves TP24-01/TP24-03 at the contract boundary: the runtime projects the real
// owned process with grounded attribution and measured counters, and never an external process.
func TestOwnedResourceProjection(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()

	executable, args := managedFixture(t)
	// A managed resource is only provably safe to stop when the accepted loop can read the Work it serves, so
	// this fixture serves a real accepted Work rather than an empty attribution (which the runtime must treat as
	// unprovable and retain).
	loop := openAcceptedLoopWithWork(t, h, "work.desktop.helper")
	defer func() { _ = loop.Close() }()
	spec := resourcegov.Spec{ResourceID: "resource.desktop.helper", Kind: resourcegov.KindProcess,
		Purpose: "desktop helper owned by the runtime", WorkID: "work.desktop.helper", Principal: "hyagentd",
		Executable: executable, Args: args, ProjectID: "project.desktop",
		Ownership: resourcegov.Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, Source: "owner decision: managed runtime process",
			ManagedResourceContractID: "mrc.p0a08.managed-process"}}
	registerGroundedOwnership(t, h.responsibilities, spec)
	resource, err := h.governor.Start(ctx, spec)
	if err != nil {
		t.Fatalf("starting the managed resource: %v", err)
	}
	defer func() { _, _ = h.governor.Cancel(ctx, resource.ResourceID) }()
	if resource.PID <= 0 {
		t.Fatal("the managed resource must report its real pid")
	}

	resources, err := h.client.Resources(ctx)
	if err != nil {
		t.Fatalf("listing owned resources: %v", err)
	}
	if len(resources.GetResources()) != 1 {
		t.Fatalf("exactly the owned resource must be projected: %+v", resources.GetResources())
	}
	projected := resources.GetResources()[0]
	if projected.GetPid() != int32(resource.PID) || projected.GetOwnerState() != "KNOWN" ||
		projected.GetOwnerParty() != "HYAGENT" || projected.GetManagedResourceContractId() == "" {
		t.Fatalf("the projection must carry the grounded attribution of the real process: %+v", projected)
	}
	if len(projected.GetControls()) != 1 || projected.GetControls()[0] != "cancel" {
		t.Fatalf("the projection must advertise the admitted controls: %+v", projected.GetControls())
	}
	if runtime.GOOS == "windows" {
		waitForCondition(t, 3*time.Second, func() bool {
			snapshot, err := h.client.Resources(ctx)
			return err == nil && len(snapshot.GetResources()) == 1 && snapshot.GetResources()[0].GetRssBytes() > 0
		}, "the runtime must measure the real working set of the owned process")
	}

	status, err := h.client.Status(ctx, "")
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if len(status.GetResources()) != 1 || status.GetBudget().GetGlobalLimit() != 2 {
		t.Fatalf("the status must carry the owned resources and the budget: %+v %+v", status.GetResources(),
			status.GetBudget())
	}

	if _, err := h.governor.Cancel(ctx, resource.ResourceID); err != nil {
		t.Fatalf("cancelling the managed resource: %v", err)
	}
	after, err := h.client.Resources(ctx)
	if err != nil {
		t.Fatalf("listing owned resources after the cancel: %v", err)
	}
	if len(after.GetResources()) != 1 || after.GetResources()[0].GetState() != "CANCELLED" {
		t.Fatalf("the projection must follow the managed lifecycle: %+v", after.GetResources())
	}
}

// TestUnsupportedOperationsAreRefused proves the negative half of TP02-02: the contract has no shell, no
// mutation and no arbitrary operation, and an attempt at one is refused as unimplemented.
func TestUnsupportedOperationsAreRefused(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	for _, method := range []string{"/hyagent.v1.Runtime/Shell", "/hyagent.v1.Runtime/MutateFact",
		"/hyagent.v1.Runtime/WriteAcceptance"} {
		request := &hyagentv1.StatusRequest{}
		response := &hyagentv1.StatusResponse{}
		err := h.client.conn.Invoke(ctx, method, request, response)
		if status.Code(err) != codes.Unimplemented {
			t.Fatalf("%s must be refused as unimplemented, got %v", method, err)
		}
	}
}

// Status subscriptions must surface every accepted fact change relevant to
// the renderer, not only changes to top-level state labels.
func TestProjectionFingerprintCoversChangesWithoutClockNoise(t *testing.T) {
	original := &hyagentv1.StatusResponse{
		ObservedUnixMs: 100, Sequence: 1,
		Goal: &hyagentv1.GoalProjection{
			GoalId: "goal.one", Revision: 3, GuardState: "READY", Why: "initial",
		},
		Work: &hyagentv1.WorkProjection{
			Present: true, WorkId: "work.one", State: "RUNNING",
			ProducedEvidenceIds: []string{"evidence.a"},
		},
		Attention: &hyagentv1.HumanAttentionProjection{
			Reasons: []string{"initial reason"},
		},
		Resources: []*hyagentv1.OwnedResource{
			{ResourceId: "resource.b", State: "RUNNING", RssBytes: 512},
			{ResourceId: "resource.a", State: "RUNNING", RssBytes: 1024},
		},
		Budget: &hyagentv1.ResourceBudgetProjection{GlobalLimit: 4, GlobalInUse: 1},
	}
	fingerprint, err := projectionFingerprint(original)
	if err != nil {
		t.Fatal(err)
	}
	clockOnly := proto.Clone(original).(*hyagentv1.StatusResponse)
	clockOnly.ObservedUnixMs = 500
	clockOnly.Sequence = 42
	clockOnly.Resources[0], clockOnly.Resources[1] = clockOnly.Resources[1], clockOnly.Resources[0]
	unchanged, err := projectionFingerprint(clockOnly)
	if err != nil || fingerprint != unchanged {
		t.Fatalf("clock, sequence or unordered registry must not force a status event: %v", err)
	}
	if original.ObservedUnixMs != 100 || original.Sequence != 1 ||
		original.Resources[0].ResourceId != "resource.b" {
		t.Fatal("fingerprinting must not mutate the source projection")
	}
	cases := map[string]func(*hyagentv1.StatusResponse){
		"goal description": func(s *hyagentv1.StatusResponse) { s.Goal.Why = "changed" },
		"work evidence": func(s *hyagentv1.StatusResponse) {
			s.Work.ProducedEvidenceIds = append(s.Work.ProducedEvidenceIds, "evidence.b")
		},
		"attention reason": func(s *hyagentv1.StatusResponse) {
			s.Attention.Reasons = append(s.Attention.Reasons, "human choice required")
		},
		"resource sample": func(s *hyagentv1.StatusResponse) { s.Resources[0].RssBytes += 4096 },
		"budget counter":  func(s *hyagentv1.StatusResponse) { s.Budget.GlobalInUse = 2 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			updated := proto.Clone(original).(*hyagentv1.StatusResponse)
			mutate(updated)
			changed, err := projectionFingerprint(updated)
			if err != nil || changed == fingerprint {
				t.Fatalf("semantic status change not observed: %s, %v", name, err)
			}
		})
	}
}

// --- test fixtures ---------------------------------------------------------------------------------------

// declaredTool is a real read-only tool the accepted loop can invoke in this test.
type declaredTool struct{}

func (declaredTool) Spec() agentloop.ToolSpec {
	return agentloop.ToolSpec{ToolID: "tool.desktop.probe", Capability: agentloop.CapabilityReadOnly,
		Summary: "read-only probe used by the desktop projection test"}
}

func (declaredTool) Invoke(_ context.Context, _ agentloop.ToolRequest) agentloop.ToolOutcome {
	return agentloop.ToolOutcome{Resolution: agentloop.ResolutionResolved, Started: true,
		ResolvedExecutable: "in-process fixture", Transport: "in-process", ExitStatus: 0,
		Assertion: "the probe ran", AssertionSatisfied: true, SideEffect: agentloop.SideEffectNotStarted,
		// the probe reports the evidence the work declares, so the accepted loop can map the result to the
		// work's obligations without inventing anything
		ProducedEvidence: []string{"ev.desktop"},
		Summary:          "probe ran"}
}

// managedShortFixture returns a real owned process that ends on its own quickly, so a test that must NOT kill it
// can still observe natural completion and leave no stray process behind.
func managedShortFixture(t *testing.T) (string, []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		executable, err := exec.LookPath("cmd.exe")
		if err != nil {
			t.Skipf("TOOL_NOT_FOUND: cmd.exe is required for the managed fixture: %v", err)
		}
		return executable, []string{"/c", "ping -n 3 127.0.0.1 >nul"}
	}
	executable, err := exec.LookPath("sleep")
	if err != nil {
		t.Skipf("TOOL_NOT_FOUND: sleep is required for the managed fixture: %v", err)
	}
	return executable, []string{"2"}
}

// managedFixture returns a real long-lived OS process for the resource projection test.
func managedFixture(t *testing.T) (string, []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		executable, err := exec.LookPath("cmd.exe")
		if err != nil {
			t.Skipf("TOOL_NOT_FOUND: cmd.exe is required for the managed fixture: %v", err)
		}
		return executable, []string{"/c", "ping -n 30 127.0.0.1 >nul"}
	}
	executable, err := exec.LookPath("sleep")
	if err != nil {
		t.Skipf("TOOL_NOT_FOUND: sleep is required for the managed fixture: %v", err)
	}
	return executable, []string{"30"}
}

func waitForProjection(t *testing.T, stream grpc.ServerStreamingClient[hyagentv1.StatusResponse],
	condition func(*hyagentv1.StatusResponse) bool) *hyagentv1.StatusResponse {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		response, err := stream.Recv()
		if err != nil {
			t.Fatalf("watch stream failed: %v", err)
		}
		if condition(response) {
			return response
		}
	}
	t.Fatal("the watch stream never reported the expected accepted state")
	return nil
}

func waitForCondition(t *testing.T, timeout time.Duration, condition func() bool, message string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal(message)
}

// TestDialWorkspaceRejectsAnEndpointWithTheWrongRuntimeInstance prevents
// a stale or incorrectly edited launch policy from being paired with an
// authenticated but different live runtime. Workspace, port, token and
// protocol are all still valid: only the instance identifier is false.
func TestDialWorkspaceRejectsAnEndpointWithTheWrongRuntimeInstance(t *testing.T) {
	h := newHarness(t)
	if err := RemoveEndpoint(h.workspace, h.endpoint.RuntimeInstanceID); err != nil {
		t.Fatal(err)
	}
	wrong := h.endpoint
	wrong.RuntimeInstanceID = "rt-endpoint-from-another-instance"
	wrong.LaunchMode = LaunchModeWorkbench
	if _, err := WriteEndpoint(h.workspace, wrong); err != nil {
		t.Fatal(err)
	}
	client, err := DialWorkspace(context.Background(), h.workspace)
	if client != nil {
		_ = client.Close()
		t.Fatal("an endpoint with a false live runtime identity must not connect")
	}
	if !errors.Is(err, ErrWorkspaceMismatch) {
		t.Fatalf("an endpoint with a false runtime identity must fail closed: %v", err)
	}
	if err := RemoveEndpoint(h.workspace, wrong.RuntimeInstanceID); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteEndpoint(h.workspace, h.endpoint); err != nil {
		t.Fatal(err)
	}
}

// TestRequestWorkAdmissionGate proves the new managed-Work-execution surface is governed by the real Goal
// Guard, not by the caller: an in-scope request is admitted and dispatched, an out-of-scope but valuable one
// is deferred, an undeclared one is treated as drift (require replan), and a human-authority-required one is
// refused — in every non-admitted case the work is never dispatched, so the desktop never reaches execution
// authority. Each case uses its own runtime so a guard freeze (drift) cannot contaminate the others.
func TestRequestWorkAdmissionGate(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name        string
		req         *hyagentv1.WorkRequest
		wantAllow   bool
		wantOutcome hyagentv1.WorkOutcome
	}{
		{name: "in-scope admitted",
			req: &hyagentv1.WorkRequest{ActionId: "act.allow", ActionClass: "work.desktop",
				ServesOutcome: testContract().ExpectedOutcome, AdvancesEvidence: []string{"ev.desktop"}},
			wantAllow: true, wantOutcome: hyagentv1.WorkOutcome_WORK_OUTCOME_ALLOW},
		{name: "out-of-scope but valuable deferred",
			req: &hyagentv1.WorkRequest{ActionId: "act.defer", ActionClass: "work.outside",
				ServesOutcome: "a valuable but out-of-goal outcome"},
			wantAllow: false, wantOutcome: hyagentv1.WorkOutcome_WORK_OUTCOME_DEFER},
		{name: "undeclared drift requires replan",
			req:       &hyagentv1.WorkRequest{ActionId: "act.drift", ActionClass: "work.random"},
			wantAllow: false, wantOutcome: hyagentv1.WorkOutcome_WORK_OUTCOME_REQUIRE_REPLAN},
		{name: "human authority required",
			req: &hyagentv1.WorkRequest{ActionId: "act.human", ActionClass: "work.desktop",
				ServesOutcome: testContract().ExpectedOutcome, AdvancesEvidence: []string{"ev.desktop"},
				RequiresHuman: true},
			wantAllow: false, wantOutcome: hyagentv1.WorkOutcome_WORK_OUTCOME_HUMAN_AUTHORITY_REQUIRED},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t)
			goal, err := h.guard.CurrentGoal(ctx)
			if err != nil {
				t.Fatalf("reading the accepted goal: %v", err)
			}
			tc.req.ExpectedRevision = goal.Revision
			resp, err := h.client.RequestWork(ctx, tc.req)
			if err != nil {
				t.Fatalf("RequestWork: %v", err)
			}
			if resp.GetAdmitted() != tc.wantAllow {
				t.Fatalf("admitted=%v want %v (outcome=%s reasons=%v)", resp.GetAdmitted(), tc.wantAllow,
					resp.GetOutcome(), resp.GetReasons())
			}
			if resp.GetOutcome() != tc.wantOutcome {
				t.Fatalf("outcome=%s want %s (reasons=%v)", resp.GetOutcome(), tc.wantOutcome, resp.GetReasons())
			}
			if tc.wantAllow {
				if !resp.GetExecuted() || resp.GetExecutionId() == "" {
					t.Fatalf("an admitted work must be dispatched: %+v", resp)
				}
			} else if resp.GetExecuted() {
				t.Fatalf("a refused work must never be dispatched: %+v", resp)
			}
		})
	}
}
