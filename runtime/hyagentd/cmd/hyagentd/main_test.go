package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/resourcegov"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

func testManagedChild(t *testing.T) (string, []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		binary, err := exec.LookPath("cmd.exe")
		if err != nil {
			t.Skipf("TOOL_NOT_FOUND: cmd.exe: %v", err)
		}
		return binary, []string{"/c", "ping -n 6 127.0.0.1 >nul"}
	}
	binary, err := exec.LookPath("sleep")
	if err != nil {
		t.Skipf("TOOL_NOT_FOUND: sleep: %v", err)
	}
	return binary, []string{"5"}
}

// TestSignalShutdownKeepsUncertainChildSupervised exercises the *same* signal channel
// branch as run(), with a real managed operating-system subprocess. It is not a
// substitute for Windows console control-event delivery testing.
func TestSignalShutdownKeepsUncertainChildSupervised(t *testing.T) {
	binary, args := testManagedChild(t)
	facts, err := responsibility.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("opening accepted #93 responsibility facts: %v", err)
	}
	defer func() { _ = facts.Close() }()
	governor := resourcegov.New(resourcegov.Options{Responsibility: facts,
		GlobalLimit: 1, PerProjectLimit: 1,
		QueueLimit: 0, StopGrace: 100 * time.Millisecond},
		func(workID string) error { return errors.New("UNCERTAIN: " + workID) })
	spec := resourcegov.Spec{ResourceID: "resource.signal.child", Kind: resourcegov.KindProcess,
		Purpose: "real uncertain subprocess", WorkID: "work.uncertain", ProjectID: "project.signal",
		Principal: "hyagentd-test", Executable: binary, Args: args,
		Ownership: resourcegov.Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, Source: "test contract", ManagedResourceContractID: "mrc.signal"}}
	registerAcceptedManagedChild(t, facts, spec)
	child, err := governor.Start(context.Background(), spec)
	if err != nil {
		t.Fatalf("starting actual OS process: %v", err)
	}
	if child.PID <= 0 {
		t.Fatal("missing physical subprocess PID")
	}

	signals := make(chan os.Signal, 1)
	complete := make(chan error, 1)
	grpcServer := grpc.NewServer()
	go func() {
		complete <- superviseShutdown(governor, grpcServer, signals, nil, nil)
	}()
	signals <- os.Interrupt

	deadline := time.Now().Add(2 * time.Second)
	var retained resourcegov.Resource
	for time.Now().Before(deadline) {
		retained, err = governor.Get(child.ResourceID)
		if err == nil && retained.State == resourcegov.StateRetained {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if retained.State != resourcegov.StateRetained {
		t.Fatalf("uncertain child must become RETAINED after signal: %+v err=%v", retained, err)
	}
	if retained.PID != child.PID {
		t.Fatalf("retained child must keep its original PID, got %d instead of %d",
			retained.PID, child.PID)
	}
	if budget := governor.Budget(); budget.GlobalInUse != 1 {
		t.Fatalf("retained physical child must still occupy global capacity: %+v", budget)
	}
	second := resourcegov.Spec{
		ResourceID: "resource.signal.second", Kind: resourcegov.KindProcess,
		Purpose: "must not overbook retained child", WorkID: "work.second", ProjectID: "project.signal",
		Principal: "hyagentd-test", Executable: binary, Args: args,
		Ownership: resourcegov.Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, Source: "test second contract",
			ManagedResourceContractID: "mrc.signal.second"},
	}
	registerAcceptedManagedChild(t, facts, second)
	if _, err := governor.Start(context.Background(), second); !errors.Is(err, resourcegov.ErrBudgetRejected) {
		t.Fatalf("no child may start while a retained child occupies capacity: %v", err)
	}
	stop := decideStop(context.Background(), governor, nil, "retry", func() {
		t.Fatal("a retained child must not enqueue a false accepted grace stop")
	})
	if stop.Accepted || stop.WillExit || stop.State != "BACKGROUND_CONTINUATION" {
		t.Fatalf("grace stop must truthfully report continuing supervision: %+v", stop)
	}
	select {
	case err := <-complete:
		t.Fatalf("runtime exited and orphaned an unsettled child: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	// A second signal is also not authority to force-stop an uncertain child.
	signals <- os.Interrupt
	select {
	case err := <-complete:
		t.Fatalf("second signal bypassed supervision: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	select {
	case err := <-complete:
		if err != nil {
			t.Fatalf("shutdown after natural child exit: %v", err)
		}
	case <-time.After(9 * time.Second):
		t.Fatal("runtime never completed shutdown after the real child exited naturally")
	}
	reaped, err := governor.Get(child.ResourceID)
	if err != nil || reaped.State != resourcegov.StateExited {
		t.Fatalf("the retained subprocess must exit naturally and be accounted: %+v: %v", reaped, err)
	}
}

// registerAcceptedManagedChild uses the actual #93 Factstore API, not a fake
// ownership callback, so the subprocess/signal test exercises the production guard.
func registerAcceptedManagedChild(t *testing.T, facts *responsibility.Registry, spec resourcegov.Spec) {
	t.Helper()
	ctx := context.Background()
	if _, err := facts.RegisterResource(ctx, responsibility.Resource{
		ResourceID: spec.ResourceID, Kind: "helper_process", DisplayName: spec.Purpose}); err != nil {
		t.Fatalf("register accepted resource: %v", err)
	}
	contract, err := facts.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID:        spec.Ownership.ManagedResourceContractID,
		Kind:              responsibility.EvidenceManagedResourceContract,
		ManagedResourceID: spec.ResourceID, Locator: spec.Ownership.Source,
		Basis: "accepted managed child subprocess contract",
		CoveredDimensions: []responsibility.Dimension{
			responsibility.DimensionLifecycle, responsibility.DimensionResource},
	})
	if err != nil {
		t.Fatalf("register contract evidence: %v", err)
	}
	for _, dim := range contract.CoveredDimensions {
		if _, err := facts.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
			ClaimID:    "claim." + spec.ResourceID + "." + string(dim),
			ResourceID: spec.ResourceID, Dimension: dim, Party: responsibility.PartyHyAgent,
			EvidenceID: contract.EvidenceID, Basis: contract.Basis}); err != nil {
			t.Fatalf("write accepted %s claim: %v", dim, err)
		}
	}
	authority, err := facts.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID: "ev." + spec.ResourceID + ".authority",
		Kind:       responsibility.EvidenceProductAuthority, Locator: "TPR-FORM-005#test-managed-child",
		Basis: "independent product authority for the test child",
	})
	if err != nil {
		t.Fatalf("register authority evidence: %v", err)
	}
	if _, err := facts.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
		ClaimID: "claim." + spec.ResourceID + ".AUTHORITY", ResourceID: spec.ResourceID,
		Dimension: responsibility.DimensionAuthority, Party: responsibility.PartyHyAgent,
		EvidenceID: authority.EvidenceID, Basis: authority.Basis}); err != nil {
		t.Fatalf("write accepted authority claim: %v", err)
	}
}

// TestPublicEndpointDiagnosticsNeverPrintBearer proves stdout and the machine
// report use one intentionally redacted projection.
func TestPublicEndpointDiagnosticsNeverPrintBearer(t *testing.T) {
	endpoint := desktopipc.Endpoint{
		RuntimeInstanceID: "rt-public-test", SessionToken: "SENSITIVE-BEARER-MUST-NOT-APPEAR",
		PID: os.Getpid(), Port: 12345, WorkspaceID: "ws-test", ProtocolVersion: desktopipc.ProtocolVersion,
	}
	public, err := json.Marshal(publicEndpointReport(endpoint, "private-endpoint.json", 11))
	if err != nil {
		t.Fatalf("encode stdout projection: %v", err)
	}
	if strings.Contains(string(public), endpoint.SessionToken) || strings.Contains(string(public), "session_token") {
		t.Fatalf("stdout projection exposed bearer metadata: %s", public)
	}
	if !strings.Contains(string(public), endpoint.RuntimeInstanceID) {
		t.Fatal("public diagnostics must retain instance identity without bearer")
	}
	path := filepath.Join(t.TempDir(), "runtime-report.json")
	if err := writeReport(path, endpoint, "private-endpoint.json", 11); err != nil {
		t.Fatalf("write redacted diagnostics: %v", err)
	}
	report, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read diagnostics: %v", err)
	}
	if strings.Contains(string(report), endpoint.SessionToken) || strings.Contains(string(report), "session_token") {
		t.Fatalf("machine-readable diagnostic report exposed bearer: %s", report)
	}
}
