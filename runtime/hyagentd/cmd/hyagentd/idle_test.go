package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/resourcegov"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// seedManagedOwnership writes the accepted #93 facts a managed resource needs, through the real responsibility
// API, so the governor's fail-closed verification is genuinely satisfied rather than bypassed.
func seedManagedOwnership(t *testing.T, facts *responsibility.Registry, spec resourcegov.Spec) {
	t.Helper()
	ctx := context.Background()
	if _, err := facts.RegisterResource(ctx, responsibility.Resource{ResourceID: spec.ResourceID,
		Kind: "helper_process", DisplayName: spec.Purpose}); err != nil {
		t.Fatalf("registering the resource identity: %v", err)
	}
	contract, err := facts.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID:        spec.Ownership.ManagedResourceContractID,
		Kind:              responsibility.EvidenceManagedResourceContract,
		ManagedResourceID: spec.ResourceID,
		Locator:           spec.Ownership.Source,
		Basis:             "accepted managed runtime process contract",
		CoveredDimensions: []responsibility.Dimension{responsibility.DimensionLifecycle,
			responsibility.DimensionResource}})
	if err != nil {
		t.Fatalf("registering the managed contract: %v", err)
	}
	for _, dimension := range contract.CoveredDimensions {
		if _, err := facts.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
			ClaimID: "claim." + spec.ResourceID + "." + string(dimension), ResourceID: spec.ResourceID,
			Dimension: dimension, Party: responsibility.PartyHyAgent, EvidenceID: contract.EvidenceID,
			Basis: contract.Basis}); err != nil {
			t.Fatalf("writing the %s claim: %v", dimension, err)
		}
	}
	authority, err := facts.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID: "ev." + spec.ResourceID + ".authority", Kind: responsibility.EvidenceProductAuthority,
		Locator: "TPR-FORM-005#r3-idle-test", Basis: "independent product authority for the test process"})
	if err != nil {
		t.Fatalf("registering the authority evidence: %v", err)
	}
	if _, err := facts.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
		ClaimID: "claim." + spec.ResourceID + ".AUTHORITY", ResourceID: spec.ResourceID,
		Dimension: responsibility.DimensionAuthority, Party: responsibility.PartyHyAgent,
		EvidenceID: authority.EvidenceID, Basis: authority.Basis}); err != nil {
		t.Fatalf("writing the authority claim: %v", err)
	}
}

// pingChild is a real managed child that stays essentially idle while it waits.
func pingChild(t *testing.T) (string, []string) {
	t.Helper()
	binary, err := exec.LookPath("cmd.exe")
	if err != nil {
		t.Skipf("TOOL_NOT_FOUND: cmd.exe is required for the managed child fixture: %v", err)
	}
	return binary, []string{"/c", "ping -n 30 127.0.0.1 >nul"}
}

// busyChild is a real managed child that keeps consuming CPU, which is what the sweeper must detect.
func busyChild(t *testing.T) (string, []string) {
	t.Helper()
	binary, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skipf("TOOL_NOT_FOUND: powershell.exe is required for the busy child fixture: %v", err)
	}
	return binary, []string{"-NoProfile", "-Command",
		"$until=(Get-Date).AddSeconds(60); while((Get-Date) -lt $until){$null=(1+1)}"}
}

func managedSpec(t *testing.T, resourceID, workID, executable string, args []string) resourcegov.Spec {
	t.Helper()
	return resourcegov.Spec{ResourceID: resourceID, Kind: resourcegov.KindProcess,
		Purpose: "managed child for the idle reclamation proof", WorkID: workID, Principal: "hyagentd",
		Executable: executable, Args: args, ProjectID: "project.r3.idle",
		Ownership: resourcegov.Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, Source: "owner decision: managed runtime process",
			ManagedResourceContractID: "mrc." + resourceID}}
}

// TestIdleReclamationUsesRealManagedProcesses is the R3-A2 proof. It drives the production sweeper
// (superviseIdleReclamation) against real operating-system children: an idle child must be reclaimed, a child
// that keeps consuming CPU must be left alone, and a child whose work effect cannot be proven settled must be
// retained rather than blind-killed. It also proves that disabled reclamation schedules nothing at all.
func TestIdleReclamationUsesRealManagedProcesses(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("the managed-child proof targets the shipped Windows runtime")
	}
	workspace := t.TempDir()
	facts, err := responsibility.Open(context.Background(), workspace)
	if err != nil {
		t.Fatalf("opening the accepted responsibility reader: %v", err)
	}
	defer func() { _ = facts.Close() }()

	const idleWork, busyWork, uncertainWork = "work.r3.idle", "work.r3.busy", "work.r3.uncertain"
	governor := resourcegov.New(resourcegov.Options{Responsibility: facts, GlobalLimit: 4,
		DefaultIdleTimeout: 250 * time.Millisecond, StopGrace: 2 * time.Second},
		func(workID string) error {
			if workID == uncertainWork {
				return errors.New("the work effect is uncertain, so it must not be stopped")
			}
			return nil
		})

	idleExecutable, idleArgs := pingChild(t)
	busyExecutable, busyArgs := busyChild(t)
	idleSpec := managedSpec(t, "resource.r3.idle", idleWork, idleExecutable, idleArgs)
	busySpec := managedSpec(t, "resource.r3.busy", busyWork, busyExecutable, busyArgs)
	uncertainSpec := managedSpec(t, "resource.r3.uncertain", uncertainWork, idleExecutable, idleArgs)
	for _, spec := range []resourcegov.Spec{idleSpec, busySpec, uncertainSpec} {
		seedManagedOwnership(t, facts, spec)
	}
	// These children are the test's own fixtures. If an assertion fails early the governor may legitimately refuse
	// to stop one of them (an uncertain work must never be blind-killed), so the test reaps its own pids instead of
	// leaving real processes behind on the host.
	fixturePIDs := []int{}
	t.Cleanup(func() {
		for _, pid := range fixturePIDs {
			if process, err := os.FindProcess(pid); err == nil {
				_ = process.Kill()
			}
		}
	})
	ctx := context.Background()
	startedIdle, err := governor.Start(ctx, idleSpec)
	if err != nil {
		t.Fatalf("starting the idle child: %v", err)
	}
	fixturePIDs = append(fixturePIDs, startedIdle.PID)
	startedBusy, err := governor.Start(ctx, busySpec)
	if err != nil {
		t.Fatalf("starting the busy child: %v", err)
	}
	fixturePIDs = append(fixturePIDs, startedBusy.PID)
	startedUncertain, err := governor.Start(ctx, uncertainSpec)
	if err != nil {
		t.Fatalf("starting the uncertain child: %v", err)
	}
	fixturePIDs = append(fixturePIDs, startedUncertain.PID)

	// Disabled reclamation must return immediately and schedule nothing.
	disabledStart := time.Now()
	superviseIdleReclamation(context.Background(), governor, 0)
	if elapsed := time.Since(disabledStart); elapsed > time.Second {
		t.Fatalf("disabled idle reclamation must not poll, it took %s", elapsed)
	}

	lifecycleCtx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() { defer close(stopped); superviseIdleReclamation(lifecycleCtx, governor, 300*time.Millisecond) }()

	// Wait for the idle child to be reclaimed by the production sweeper.
	deadline := time.Now().Add(20 * time.Second)
	var reclaimed bool
	for time.Now().Before(deadline) {
		resource, err := governor.Get("resource.r3.idle")
		if err == nil && resource.State != resourcegov.StateRunning {
			reclaimed = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !reclaimed {
		current, _ := governor.Get("resource.r3.idle")
		t.Fatalf("an idle managed child must be reclaimed by the production sweeper: %+v", current)
	}
	idleFinal, err := governor.Get("resource.r3.idle")
	if err != nil {
		t.Fatalf("reading the reclaimed resource: %v", err)
	}
	if idleFinal.State != resourcegov.StateCancelled {
		t.Fatalf("the reclamation must be an admitted cancel, got %s", idleFinal.State)
	}

	// The busy child must still be running: its CPU advanced past the idle threshold, so the sweeper must not
	// have touched it.
	busy, err := governor.Get("resource.r3.busy")
	if err != nil {
		t.Fatalf("reading the busy resource: %v", err)
	}
	if busy.State != resourcegov.StateRunning {
		t.Fatalf("a child that keeps consuming CPU must not be reclaimed: %+v", busy)
	}
	if !busy.Sampled || busy.CPUMillis <= 0 {
		t.Fatalf("the busy child must show real sampled CPU use: %+v", busy)
	}

	// The uncertain child must not be blind-killed. Two supervised outcomes are
	// legitimate: RUNNING (the sweep has not sampled it as idle yet) and
	// RETAINED (the sweep attempted a cancel and the fact-based gate refused,
	// which is exactly the contract's "retain, do not kill"). CANCELLED or
	// EXITED would mean an unverified kill, and that is the failure this test
	// exists to catch. Asserting RUNNING only made the test depend on map
	// iteration order inside ApplyIdlePolicy, not on the behaviour.
	uncertain, err := governor.Get("resource.r3.uncertain")
	if err != nil {
		t.Fatalf("reading the uncertain resource: %v", err)
	}
	if uncertain.State != resourcegov.StateRunning && uncertain.State != resourcegov.StateRetained {
		t.Fatalf("a resource with an uncertain work effect must stay supervised (RUNNING or RETAINED): %+v",
			uncertain)
	}

	// Shutting the sweeper down must be deterministic: no timer or goroutine outlives the runtime.
	cancel()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("the idle sweeper must stop when the runtime lifecycle ends")
	}

	_, _ = governor.Cancel(ctx, "resource.r3.busy")
	_, _ = governor.Cancel(ctx, "resource.r3.uncertain")
}
