package resourcegov

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// newTestRegistry binds an actual Factstore-backed #93 responsibility registry.
// No fake always-allow verifier is installed: launches require current accepted facts.
func newTestRegistry(t *testing.T, options Options, canStop func(string) error) *Registry {
	t.Helper()
	facts, err := responsibility.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatalf("opening current #93 responsibility facts: %v", err)
	}
	t.Cleanup(func() { _ = facts.Close() })
	options.Responsibility = facts
	return New(options, canStop)
}

func groundTestSpec(t *testing.T, registry *Registry, spec Spec) Spec {
	t.Helper()
	facts := registry.options.Responsibility
	if facts == nil {
		t.Fatal("test cannot create ownership without an accepted #93 reader")
	}
	ctx := context.Background()
	spec.Ownership = groundedOwnership()
	spec.Ownership.ManagedResourceContractID = "mrc." + spec.ResourceID
	spec.Ownership.Source = "test/managed/" + spec.ResourceID
	if _, err := facts.RegisterResource(ctx, responsibility.Resource{ResourceID: spec.ResourceID,
		Kind: "helper_process", DisplayName: spec.Purpose}); err != nil {
		t.Fatalf("registering managed resource identity: %v", err)
	}
	contract, err := facts.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID:        spec.Ownership.ManagedResourceContractID,
		Kind:              responsibility.EvidenceManagedResourceContract,
		ManagedResourceID: spec.ResourceID,
		Locator:           spec.Ownership.Source,
		Basis:             "accepted test managed-process responsibility contract",
		CoveredDimensions: []responsibility.Dimension{
			responsibility.DimensionLifecycle, responsibility.DimensionResource},
	})
	if err != nil {
		t.Fatalf("registering accepted managed resource contract: %v", err)
	}
	for _, dimension := range contract.CoveredDimensions {
		if _, err := facts.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
			ClaimID:    "claim." + spec.ResourceID + "." + string(dimension),
			ResourceID: spec.ResourceID, Dimension: dimension, Party: responsibility.PartyHyAgent,
			EvidenceID: contract.EvidenceID, Basis: contract.Basis}); err != nil {
			t.Fatalf("writing accepted %s responsibility: %v", dimension, err)
		}
	}
	authority, err := facts.RegisterResponsibilityEvidence(ctx, responsibility.ResponsibilityEvidence{
		EvidenceID: "ev." + spec.ResourceID + ".authority",
		Kind:       responsibility.EvidenceProductAuthority,
		Locator:    "TPR-FORM-005#managed-test-resource",
		Basis:      "accepted test authority to manage this exact child",
	})
	if err != nil {
		t.Fatalf("registering separate authority evidence: %v", err)
	}
	if _, err := facts.WriteResponsibilityClaim(ctx, responsibility.WriteClaimInput{
		ClaimID:    "claim." + spec.ResourceID + ".AUTHORITY",
		ResourceID: spec.ResourceID, Dimension: responsibility.DimensionAuthority,
		Party: responsibility.PartyHyAgent, EvidenceID: authority.EvidenceID,
		Basis: authority.Basis}); err != nil {
		t.Fatalf("writing independent authority responsibility: %v", err)
	}
	return spec
}

// managedProcess returns a real, long-lived OS process the governor can own. An OS utility is used rather than
// the test binary, so the test image stays unlocked and the Go tool can clean up after the run.
func managedProcess(t *testing.T, seconds int) (string, []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		executable, err := exec.LookPath("cmd.exe")
		if err != nil {
			t.Skipf("TOOL_NOT_FOUND: cmd.exe is required for the managed-process fixture: %v", err)
		}
		return executable, []string{"/c", fmt.Sprintf("ping -n %d 127.0.0.1 >nul", seconds)}
	}
	executable, err := exec.LookPath("sleep")
	if err != nil {
		t.Skipf("TOOL_NOT_FOUND: sleep is required for the managed-process fixture: %v", err)
	}
	return executable, []string{fmt.Sprint(seconds)}
}

// idleProcess returns a real process that consumes no measurable CPU, used to prove the idle policy from two
// genuine samples rather than from a guess.
func idleProcess(t *testing.T, seconds int) (string, []string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		executable, err := exec.LookPath("powershell.exe")
		if err != nil {
			t.Skipf("TOOL_NOT_FOUND: powershell.exe is required for the idle fixture: %v", err)
		}
		return executable, []string{"-NoProfile", "-NonInteractive", "-Command",
			fmt.Sprintf("Start-Sleep -Seconds %d", seconds)}
	}
	return managedProcess(t, seconds)
}

func ctx() context.Context { return context.Background() }

// groundedOwnership is the attribution shape a HyAgent-owned managed process must carry (#93 grounding).
func groundedOwnership() Ownership {
	return Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
		Basis: provider.BasisManagedResourceContract, Source: "owner decision: managed runtime process",
		ManagedResourceContractID: "mrc.p0a08.managed-process"}
}

// childSpec declares a real managed child process.
func childSpec(t *testing.T, id string) Spec {
	t.Helper()
	executable, args := managedProcess(t, 30)
	return Spec{ResourceID: id, Kind: KindProcess, Purpose: "test managed process", WorkID: "work.tp24",
		Principal: "hyagentd-test", Executable: executable, Args: args, ProjectID: "project.alpha",
		Ownership: groundedOwnership()}
}

func startChild(t *testing.T, registry *Registry, id string) Resource {
	t.Helper()
	spec := groundTestSpec(t, registry, childSpec(t, id))
	resource, err := registry.Start(ctx(), spec)
	if err != nil {
		t.Fatalf("starting managed resource %s: %v", id, err)
	}
	if resource.PID <= 0 {
		t.Fatalf("a managed resource must report the real pid it started: %+v", resource)
	}
	return resource
}

// TestOwnershipMustBeGrounded proves TP24-01's negative half: an ungrounded, external or conflicting attribution
// is refused before any process exists.
func TestOwnershipMustBeGrounded(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 2, StopGrace: 300 * time.Millisecond}, nil)
	cases := []struct {
		name      string
		ownership Ownership
	}{
		{name: "UNKNOWN state", ownership: Ownership{State: provider.OwnerUnknown,
			Basis: provider.BasisManagedResourceContract, Source: "s", ManagedResourceContractID: "m"}},
		{name: "CONFLICT state", ownership: Ownership{State: provider.OwnerConflict,
			Basis: provider.BasisManagedResourceContract, Source: "s", ManagedResourceContractID: "m"}},
		{name: "external party", ownership: Ownership{State: provider.OwnerKnown, Party: provider.PartyExternal,
			Basis: provider.BasisManagedResourceContract, Source: "s", ManagedResourceContractID: "m"}},
		{name: "declaration basis only", ownership: Ownership{State: provider.OwnerKnown,
			Party: provider.PartyHyAgent, Basis: provider.BasisDeclaration, Source: "s",
			ManagedResourceContractID: "m"}},
		{name: "no contract id", ownership: Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, Source: "s"}},
		{name: "no source", ownership: Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, ManagedResourceContractID: "m"}},
	}
	for _, testCase := range cases {
		tc := testCase
		t.Run(tc.name, func(t *testing.T) {
			spec := childSpec(t, "resource."+tc.name)
			spec.Ownership = tc.ownership
			if err := registry.Admit(spec); !errors.Is(err, ErrOwnershipNotGrounded) {
				t.Fatalf("an ungrounded attribution must be refused, got %v", err)
			}
			if _, err := registry.Start(ctx(), spec); !errors.Is(err, ErrOwnershipNotGrounded) {
				t.Fatalf("Start must refuse the same declaration, got %v", err)
			}
		})
	}
	if _, err := registry.Start(ctx(), Spec{ResourceID: "resource.adopted", Kind: "endpoint",
		Purpose: "an external model runtime", Executable: "cmd.exe", Ownership: groundedOwnership()}); !errors.Is(err,
		ErrInvalidSpec) {
		t.Fatalf("only real child processes are governable, got %v", err)
	}
}

// TestForgedKnownOwnershipWithoutCurrentFactsFailsClosed proves that a syntactically
// valid caller-supplied KNOWN/HYAGENT claim cannot authorize a real child without
// current #93 accepted responsibility facts for that exact identity.
func TestForgedKnownOwnershipWithoutCurrentFactsFailsClosed(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 1}, nil)
	forged := childSpec(t, "resource.forged.owner")
	if err := registry.Admit(forged); !errors.Is(err, ErrOwnershipNotGrounded) {
		t.Fatalf("admission with forged positive ownership needs #93 facts: %v", err)
	}
	if _, err := registry.Start(ctx(), forged); !errors.Is(err, ErrOwnershipNotGrounded) {
		t.Fatalf("forged positive ownership must launch zero children: %v", err)
	}
	if len(registry.Snapshot(ctx())) != 0 || registry.Budget().AdmittedRequests != 0 {
		t.Fatal("forged owner declaration created a managed OS process")
	}
	// Accept lifecycle/resource facts only: missing independent AUTHORITY must
	// still fail closed even after the resource and contract exist.
	facts := registry.options.Responsibility
	if _, err := facts.RegisterResource(ctx(), responsibility.Resource{
		ResourceID: forged.ResourceID, Kind: "helper_process"}); err != nil {
		t.Fatalf("register declared identity: %v", err)
	}
	evidence, err := facts.RegisterResponsibilityEvidence(ctx(), responsibility.ResponsibilityEvidence{
		EvidenceID:        "mrc." + forged.ResourceID,
		Kind:              responsibility.EvidenceManagedResourceContract,
		ManagedResourceID: forged.ResourceID, Locator: "test/managed/" + forged.ResourceID,
		Basis: "accepted managed process contract",
		CoveredDimensions: []responsibility.Dimension{
			responsibility.DimensionLifecycle, responsibility.DimensionResource},
	})
	if err != nil {
		t.Fatalf("register partial real contract: %v", err)
	}
	for _, dim := range evidence.CoveredDimensions {
		if _, err := facts.WriteResponsibilityClaim(ctx(), responsibility.WriteClaimInput{
			ClaimID: "claim.forged." + string(dim), ResourceID: forged.ResourceID,
			Dimension: dim, Party: responsibility.PartyHyAgent,
			EvidenceID: evidence.EvidenceID, Basis: evidence.Basis}); err != nil {
			t.Fatalf("write partial %s claim: %v", dim, err)
		}
	}
	forged.Ownership.ManagedResourceContractID = evidence.EvidenceID
	forged.Ownership.Source = evidence.Locator
	if _, err := registry.Start(ctx(), forged); !errors.Is(err, ErrOwnershipNotGrounded) {
		t.Fatalf("lifecycle/resource ownership without independent authority must fail: %v", err)
	}
	if len(registry.Snapshot(ctx())) != 0 {
		t.Fatal("partial ownership created an OS child without accepted authority")
	}
}

// TestExternalProcessIsNeverGoverned proves that an external process the runtime did not start can neither be
// observed nor controlled: there is no adoption path, and control is by resource identity, never by pid.
func TestExternalProcessIsNotGovernable(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 2, StopGrace: 300 * time.Millisecond}, nil)
	foreignExecutable, foreignArgs := managedProcess(t, 30)
	foreign := exec.Command(foreignExecutable, foreignArgs...)
	if err := foreign.Start(); err != nil {
		t.Fatalf("starting the foreign process: %v", err)
	}
	defer func() {
		_ = foreign.Process.Kill()
		_, _ = foreign.Process.Wait()
	}()
	if !processRunning(foreign.Process.Pid) {
		t.Fatal("the foreign fixture process must be running")
	}

	if _, err := registry.Cancel(ctx(), "external.ollama"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an external runtime must not be controllable, got %v", err)
	}
	for _, resource := range registry.Snapshot(ctx()) {
		if resource.PID == foreign.Process.Pid {
			t.Fatal("the registry must never list a process it did not start")
		}
	}
	if !processRunning(foreign.Process.Pid) {
		t.Fatal("a refused control operation must not have touched the external process")
	}

	managed := startChild(t, registry, "resource.managed")
	if managed.PID == foreign.Process.Pid {
		t.Fatal("the managed resource must be the process the registry started")
	}
	snapshot := registry.Snapshot(ctx())
	if len(snapshot) != 1 || snapshot[0].PID != managed.PID {
		t.Fatalf("exactly the owned resource must be listed: %+v", snapshot)
	}
}

// TestBudgetsQueueAndReject proves TP24-02: configured concurrency is enforced, excess work is refused or queued
// deterministically, and pressure is accounted rather than silently throttled.
func TestBudgetsQueueAndReject(t *testing.T) {
	t.Run("limit 1 rejects the second request with no queue", func(t *testing.T) {
		registry := newTestRegistry(t, Options{GlobalLimit: 1, QueueLimit: 0, StopGrace: 300 * time.Millisecond}, nil)
		first := startChild(t, registry, "resource.one")
		defer func() { _, _ = registry.Cancel(ctx(), first.ResourceID) }()
		spec := groundTestSpec(t, registry, childSpec(t, "resource.two"))
		if _, err := registry.Start(ctx(), spec); !errors.Is(err, ErrBudgetRejected) {
			t.Fatalf("the second request must be refused at the budget, got %v", err)
		}
		budget := registry.Budget()
		if budget.RejectedRequests != 1 || budget.GlobalInUse != 1 {
			t.Fatalf("the rejection must be accounted: %+v", budget)
		}
	})

	t.Run("limit 2 with a queue starts the third after a slot frees", func(t *testing.T) {
		registry := newTestRegistry(t, Options{GlobalLimit: 2, PerProjectLimit: 2, QueueLimit: 4, StopGrace: 300 * time.Millisecond},
			func(string) error { return nil })
		first := startChild(t, registry, "resource.a")
		second := startChild(t, registry, "resource.b")
		if registry.Budget().GlobalInUse != 2 {
			t.Fatalf("two resources must be in use: %+v", registry.Budget())
		}

		type result struct {
			resource Resource
			err      error
		}
		third := make(chan result, 1)
		// Register accepted #93 facts on the test goroutine, before launching the waiter.
		specC := groundTestSpec(t, registry, childSpec(t, "resource.c"))
		go func() {
			resource, err := registry.Start(ctx(), specC)
			third <- result{resource: resource, err: err}
		}()
		// the third request waits for a slot and is counted as throttling, not as a failure
		waitFor(t, 2*time.Second, func() bool {
			return registry.Budget().GlobalQueued == 1 && func() bool {
				resource, err := registry.Get("resource.c")
				return err == nil && resource.State == StateQueued
			}()
		}, "the third request must queue while both slots are busy")

		if _, err := registry.Cancel(ctx(), second.ResourceID); err != nil {
			t.Fatalf("cancelling the second resource: %v", err)
		}
		select {
		case outcome := <-third:
			if outcome.err != nil {
				t.Fatalf("the queued request must start once a slot frees: %v", outcome.err)
			}
			if outcome.resource.PID <= 0 || outcome.resource.State != StateRunning {
				t.Fatalf("the queued request must become a running managed process: %+v", outcome.resource)
			}
		case <-time.After(managedProcessLatencyBound):
			t.Fatal("the queued request never started after a slot was freed")
		}
		if registry.Budget().ThrottleEvents == 0 {
			t.Fatal("waiting for a slot must be accounted as a throttle event")
		}
		_, _ = registry.Cancel(ctx(), first.ResourceID)
		_, _ = registry.Cancel(ctx(), "resource.c")
	})

	t.Run("per-project limit bounds one project", func(t *testing.T) {
		registry := newTestRegistry(t, Options{GlobalLimit: 4, PerProjectLimit: 1, QueueLimit: 0, StopGrace: 300 * time.Millisecond}, nil)
		first := startChild(t, registry, "resource.p1")
		defer func() { _, _ = registry.Cancel(ctx(), first.ResourceID) }()
		other := groundTestSpec(t, registry, childSpec(t, "resource.p2"))
		if _, err := registry.Start(ctx(), other); !errors.Is(err, ErrBudgetRejected) {
			t.Fatalf("the per-project budget must bound one project, got %v", err)
		}
	})
}

// TestCanceledButUnreapedChildStillOccupiesCapacity holds the in-flight
// termination boundary open deterministically. State CANCELLED is NOT a
// physical exit signal; only command.Wait may release its capacity.
func TestCanceledButUnreapedChildStillOccupiesCapacity(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 1, PerProjectLimit: 1,
		QueueLimit: 0}, nil)
	spec := groundTestSpec(t, registry, childSpec(t, "resource.exit.pending"))
	registry.mu.Lock()
	registry.entries[spec.ResourceID] = &entry{
		resource: Resource{ResourceID: spec.ResourceID, ProjectID: spec.ProjectID,
			State: StateCancelled}, cmd: &exec.Cmd{}, reaped: false,
	}
	registry.mu.Unlock()

	if budget := registry.Budget(); budget.GlobalInUse != 1 {
		t.Fatalf("not-yet-reaped OS child must retain the occupied capacity: %+v", budget)
	}
	if actual := registry.Reap(ctx()); len(actual) != 0 {
		t.Fatalf("Reap must never delete a child until command.Wait completes: %+v", actual)
	}
	if _, err := registry.Start(ctx(), spec); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("same resource identity may not restart before physical exit: %v", err)
	}
	stopped, pending := registry.StopAll(ctx())
	if len(stopped) != 0 || len(pending) != 1 ||
		pending[0].ResourceID != spec.ResourceID {
		t.Fatalf("runtime shutdown must wait for actual child exit: stopped=%+v pending=%+v",
			stopped, pending)
	}
	registry.mu.Lock()
	registry.entries[spec.ResourceID].reaped = true // deterministic equivalent of command.Wait completion
	registry.mu.Unlock()
	if budget := registry.Budget(); budget.GlobalInUse != 0 {
		t.Fatalf("confirmed child exit must release its concurrency capacity: %+v", budget)
	}
	if stopped, pending := registry.StopAll(ctx()); len(stopped) != 0 || len(pending) != 0 {
		t.Fatalf("fully reaped child must not block shutdown: stopped=%+v pending=%+v",
			stopped, pending)
	}
	if actual := registry.Reap(ctx()); len(actual) != 1 || actual[0].ResourceID != spec.ResourceID {
		t.Fatalf("a confirmed child exit may now be collected: %+v", actual)
	}
}

// TestPreCancelledStartNeverSpawns verifies the native detached-child launch
// only escapes caller cancellation AFTER an actual admitted process is started.
func TestPreCancelledStartNeverSpawns(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 1, QueueLimit: 0,
		StopGrace: 300 * time.Millisecond}, nil)
	spec := groundTestSpec(t, registry, childSpec(t, "resource.cancel.pre-start"))
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := registry.Start(canceled, spec); !errors.Is(err, context.Canceled) {
		t.Fatalf("a canceled request must never spawn a detached child: %v", err)
	}
	if resources := registry.Snapshot(ctx()); len(resources) != 0 {
		t.Fatalf("canceled pre-start request created managed resources: %+v", resources)
	}
	if budget := registry.Budget(); budget.AdmittedRequests != 0 ||
		budget.GlobalInUse != 0 || budget.GlobalQueued != 0 {
		t.Fatalf("canceled pre-start request mutated admission accounting: %+v", budget)
	}
}

// TestDuplicateQueueIDCannotStealAdmission exercises a competing caller
// targeting a currently queued ResourceID and explicit queue cancellation.
// Neither the old waiter nor a duplicate may overwrite the active registry entry.
func TestDuplicateQueueIDCannotStealAdmission(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 1, QueueLimit: 1,
		StopGrace: 300 * time.Millisecond}, nil)
	first := startChild(t, registry, "resource.queue.occupied")
	defer func() { _, _ = registry.Cancel(ctx(), first.ResourceID) }()
	spec := groundTestSpec(t, registry, childSpec(t, "resource.queue.same-id"))
	waitCtx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := registry.Start(waitCtx, spec)
		done <- err
	}()
	waitFor(t, 2*time.Second, func() bool {
		return registry.Budget().GlobalQueued == 1
	}, "a single admitted waiter must be present")
	if _, err := registry.Start(ctx(), spec); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("a second launch must not displace the original queued identity: %v", err)
	}
	if budget := registry.Budget(); budget.GlobalQueued != 1 || budget.GlobalInUse != 1 {
		t.Fatalf("duplicate request must not change admitted capacity: %+v", budget)
	}
	removed, err := registry.Cancel(ctx(), spec.ResourceID)
	if err != nil || removed.State != StateCancelled {
		t.Fatalf("canceling unstarted queued Work must be safe: %+v / %v", removed, err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrNotRunning) {
			t.Fatalf("canceled waiter cannot start after losing reservation: %v", err)
		}
	case <-time.After(managedProcessLatencyBound):
		t.Fatal("canceling a queued resource did not release its waiting goroutine")
	}
	if _, err := registry.Cancel(ctx(), first.ResourceID); err != nil {
		t.Fatalf("release initial actual child: %v", err)
	}
	waitFor(t, 3*time.Second, func() bool { return registry.Budget().GlobalInUse == 0 },
		"an owned child termination must be reaped before capacity can be reused")
	started, err := registry.Start(ctx(), spec)
	if err != nil || started.State != StateRunning || started.PID <= 0 {
		t.Fatalf("resource ID must become reusable only after old admission invalidation: %+v / %v", started, err)
	}
	defer func() { _, _ = registry.Cancel(ctx(), spec.ResourceID) }()
	if budget := registry.Budget(); budget.GlobalInUse != 1 || budget.GlobalQueued != 0 {
		t.Fatalf("exactly one new child may own reused identity: %+v", budget)
	}
}

// TestRetainedChildCanBeReclaimedAfterWorkSettles verifies that an UNCERTAIN
// child consumes capacity while unsettled and is safely reclaimed after a fresh
// accepted Work check changes its state.
func TestRetainedChildCanBeReclaimedAfterWorkSettles(t *testing.T) {
	settled := false
	var settlementMu sync.Mutex
	registry := newTestRegistry(t, Options{GlobalLimit: 1, QueueLimit: 0,
		StopGrace: 300 * time.Millisecond}, func(workID string) error {
		settlementMu.Lock()
		defer settlementMu.Unlock()
		if !settled {
			return errors.New("active Work effect remains UNCERTAIN")
		}
		return nil
	})
	spec := groundTestSpec(t, registry, childSpec(t, "resource.recover.retained"))
	spec.Executable, spec.Args = managedProcess(t, 7)
	child, err := registry.Start(ctx(), spec)
	if err != nil {
		t.Fatalf("start real managed subprocess: %v", err)
	}
	retained, err := registry.Cancel(ctx(), child.ResourceID)
	if !errors.Is(err, ErrUncertainWork) || retained.State != StateRetained {
		t.Fatalf("uncertain child must not be force-killed: %+v / %v", retained, err)
	}
	if budget := registry.Budget(); budget.GlobalInUse != 1 {
		t.Fatalf("retained child continues to occupy a real resource slot: %+v", budget)
	}
	settlementMu.Lock()
	settled = true
	settlementMu.Unlock()
	stopped, stillRetained := registry.StopAll(ctx())
	if len(stopped)+len(stillRetained) != 1 ||
		(len(stopped) == 1 && stopped[0].State != StateCancelled) ||
		(len(stillRetained) == 1 && stillRetained[0].State != StateCancelled) {
		t.Fatalf("settled Work must request safe termination, with pending OS exit still supervised: stopped=%+v retained=%+v",
			stopped, stillRetained)
	}
	waitFor(t, 3*time.Second, func() bool {
		return !processRunning(child.PID) && registry.Budget().GlobalInUse == 0
	}, "safe cancellation must reach command.Wait before the capacity slot is released")
}

// TestQueuedContendersNeverShareOneSlot exercises multiple genuine waiting OS-process
// launches at the exact global/project capacity boundary. One released slot must
// admit exactly one contender; a second admission requires the next release.
func TestQueuedContendersNeverShareOneSlot(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 1, PerProjectLimit: 1, QueueLimit: 3,
		StopGrace: 300 * time.Millisecond}, func(string) error { return nil })
	first := startChild(t, registry, "resource.queue.initial")
	defer func() { _, _ = registry.Cancel(ctx(), first.ResourceID) }()

	type outcome struct {
		resource Resource
		err      error
	}
	results := make(chan outcome, 3)
	waitCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for index := 0; index < 3; index++ {
		spec := groundTestSpec(t, registry, childSpec(t, fmt.Sprintf("resource.queue.waiter.%d", index)))
		defer func(id string) { _, _ = registry.Cancel(ctx(), id) }(spec.ResourceID)
		go func(candidate Spec) {
			resource, err := registry.Start(waitCtx, candidate)
			results <- outcome{resource: resource, err: err}
		}(spec)
	}
	waitFor(t, 3*time.Second, func() bool {
		budget := registry.Budget()
		return budget.GlobalInUse == 1 && budget.GlobalQueued == 3
	}, "all three contenders must queue behind one running child")
	if _, err := registry.Cancel(ctx(), first.ResourceID); err != nil {
		t.Fatalf("releasing initial slot: %v", err)
	}

	for remaining := 2; remaining >= 0; remaining-- {
		var admitted outcome
		select {
		case admitted = <-results:
		case <-time.After(managedProcessLatencyBound):
			t.Fatal("queued candidate did not start after a slot became available")
		}
		if admitted.err != nil || admitted.resource.PID <= 0 || admitted.resource.State != StateRunning {
			t.Fatalf("admission must launch exactly one actual child: %+v", admitted)
		}
		if budget := registry.Budget(); budget.GlobalInUse != 1 || budget.GlobalQueued != uint32(remaining) {
			t.Fatalf("only one queued worker may own the freed slot: %+v", budget)
		}
		// A competing waiter must not silently consume the same slot during an additional poll tick.
		select {
		case extra := <-results:
			t.Fatalf("another process started before the running slot was released: %+v", extra)
		case <-time.After(75 * time.Millisecond):
		}
		if _, err := registry.Cancel(ctx(), admitted.resource.ResourceID); err != nil {
			t.Fatalf("releasing next capacity slot: %v", err)
		}
	}
	waitFor(t, 3*time.Second, func() bool {
		budget := registry.Budget()
		return budget.GlobalInUse == 0 && budget.GlobalQueued == 0
	}, "the final child must be reaped before all capacity is released")
}

// TestQueuedLaunchRevokedResponsibilityCannotStart verifies admission never
// caches a #93 claim. If accepted contract evidence is withdrawn while a real
// process request waits for capacity, the eventual spawn must be refused.
func TestQueuedLaunchRevokedResponsibilityCannotStart(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 1, PerProjectLimit: 1,
		QueueLimit: 1, StopGrace: 300 * time.Millisecond}, func(string) error { return nil })
	first := startChild(t, registry, "resource.revoke.first")
	defer func() { _, _ = registry.Cancel(ctx(), first.ResourceID) }()
	candidate := groundTestSpec(t, registry, childSpec(t, "resource.revoke.waiter"))
	result := make(chan error, 1)
	go func() {
		_, err := registry.Start(ctx(), candidate)
		result <- err
	}()
	waitFor(t, 3*time.Second, func() bool {
		return registry.Budget().GlobalQueued == 1
	}, "second managed process must wait behind the global and project budget")

	if _, err := registry.options.Responsibility.SupersedeResponsibilityEvidence(ctx(),
		candidate.Ownership.ManagedResourceContractID, "accepted managed contract withdrawn"); err != nil {
		t.Fatalf("supersede accepted contract while request waits: %v", err)
	}
	if _, err := registry.Cancel(ctx(), first.ResourceID); err != nil {
		t.Fatalf("free initial slot: %v", err)
	}
	select {
	case err := <-result:
		if !errors.Is(err, ErrOwnershipNotGrounded) {
			t.Fatalf("withdrawn responsibility must refuse the queued spawn: %v", err)
		}
	case <-time.After(managedProcessLatencyBound):
		t.Fatal("queued request did not revalidate the revoked responsibility")
	}
	waitFor(t, 3*time.Second, func() bool {
		budget := registry.Budget()
		return budget.GlobalInUse == 0 && budget.GlobalQueued == 0
	}, "the initial child must be reaped and revoked waiter must not spawn")
	if budget := registry.Budget(); budget.AdmittedRequests != 1 {
		t.Fatalf("revoked queued launch must not create a second child: %+v", budget)
	}
}

// TestLifecycleSamplingAndOrphanCleanup proves TP24-01/TP24-04: real pid, real OS sampling, deterministic
// termination and orphan cleanup, and that sampling is never invented.
func TestLifecycleSamplingAndOrphanCleanup(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 2, StopGrace: 3 * time.Second}, func(string) error { return nil })
	resource := startChild(t, registry, "resource.sampled")
	if !processRunning(resource.PID) {
		t.Fatalf("the managed pid %d must be a running OS process", resource.PID)
	}

	// let the child accumulate a measurable working set, then read the real counters
	waitFor(t, 3*time.Second, func() bool {
		snapshot := registry.Snapshot(ctx())
		return len(snapshot) == 1 && snapshot[0].Sampled && snapshot[0].RSSBytes > 0
	}, "the runtime must measure the real OS counters of an owned process")

	if _, err := registry.Get("resource.missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("an unknown resource must be reported as not found, got %v", err)
	}

	cancelled, err := registry.Cancel(ctx(), resource.ResourceID)
	if err != nil {
		t.Fatalf("cancelling the managed resource: %v", err)
	}
	if cancelled.State != StateCancelled {
		t.Fatalf("the resource must be recorded as cancelled: %+v", cancelled)
	}
	waitFor(t, 5*time.Second, func() bool {
		return !processRunning(resource.PID) && registry.Budget().GlobalInUse == 0
	}, "the owned process must actually terminate and be reaped before capacity release")
	if _, err := registry.Cancel(ctx(), resource.ResourceID); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("a cancelled resource must not be cancellable again, got %v", err)
	}

	reaped := registry.Reap(ctx())
	if len(reaped) != 1 || reaped[0].ResourceID != resource.ResourceID {
		t.Fatalf("the orphan cleanup must report exactly the terminated resource: %+v", reaped)
	}
	if len(registry.Snapshot(ctx())) != 0 {
		t.Fatal("the reaped resource must leave the registry")
	}
}

// TestUncertainWorkIsRetainedNotKilled proves the uncertain-mutation boundary: a resource that serves a work
// whose effect is uncertain is retained and reported instead of being blind-killed.
func TestUncertainWorkIsRetainedNotKilled(t *testing.T) {
	uncertain := errors.New("work.tp24.uncertain: execution is UNCERTAIN")
	registry := newTestRegistry(t, Options{GlobalLimit: 2, StopGrace: time.Second},
		func(workID string) error {
			if workID == "work.tp24" {
				return uncertain
			}
			return nil
		})
	uncertainSpec := groundTestSpec(t, registry, childSpec(t, "resource.uncertain"))
	// a short-lived child, so the deliberately retained process exits on its own and the test leaks nothing
	uncertainSpec.Executable, uncertainSpec.Args = managedProcess(t, 3)
	resource, err := registry.Start(ctx(), uncertainSpec)
	if err != nil {
		t.Fatalf("starting the uncertain resource: %v", err)
	}
	outcome, err := registry.Cancel(ctx(), resource.ResourceID)
	if !errors.Is(err, ErrUncertainWork) {
		t.Fatalf("an uncertain work must refuse a blind stop, got %v", err)
	}
	if outcome.State != StateRetained {
		t.Fatalf("the resource must be reported as retained: %+v", outcome)
	}
	if !processRunning(resource.PID) {
		t.Fatal("a retained resource must still be running")
	}
	stopped, retained := registry.StopAll(ctx())
	if len(stopped) != 0 || len(retained) != 1 {
		t.Fatalf("a grace stop must retain the uncertain resource: stopped=%v retained=%v", stopped, retained)
	}
	if !processRunning(resource.PID) {
		t.Fatal("the retained process must survive the grace stop")
	}
	// and a resource whose work is provably settled is stopped
	settledSpec := groundTestSpec(t, registry, childSpec(t, "resource.settled"))
	settledSpec.WorkID = "work.tp24.settled"
	settled, err := registry.Start(ctx(), settledSpec)
	if err != nil {
		t.Fatalf("starting the settled resource: %v", err)
	}
	if _, err := registry.Cancel(ctx(), settled.ResourceID); err != nil {
		t.Fatalf("a settled work must be stoppable: %v", err)
	}
	waitFor(t, 5*time.Second, func() bool { return !processRunning(settled.PID) },
		"the settled resource must terminate")
	_, _ = registry.Cancel(ctx(), resource.ResourceID)
}

// TestIdlePolicyStopsIdleResources proves the idle policy is applied and reported.
func TestIdlePolicyStopsIdleResources(t *testing.T) {
	registry := newTestRegistry(t, Options{GlobalLimit: 2, DefaultIdleTimeout: 50 * time.Millisecond,
		StopGrace: 2 * time.Second}, func(string) error { return nil })
	idleSpec := groundTestSpec(t, registry, childSpec(t, "resource.idle"))
	idleSpec.Executable, idleSpec.Args = idleProcess(t, 30)
	resource, err := registry.Start(ctx(), idleSpec)
	if err != nil {
		t.Fatalf("starting the idle resource: %v", err)
	}
	stopped := []Resource{}
	waitFor(t, 5*time.Second, func() bool {
		stopped = registry.ApplyIdlePolicy(ctx())
		return len(stopped) == 1
	}, "the idle policy must stop a resource that consumed no measurable cpu")
	if stopped[0].ResourceID != resource.ResourceID || stopped[0].State != StateCancelled {
		t.Fatalf("the idle stop must be reported: %+v", stopped)
	}
	waitFor(t, 5*time.Second, func() bool { return !processRunning(resource.PID) },
		"the idle resource must actually terminate")
}

// processRunning is a test-side liveness probe (the governor itself never looks a process up by pid).
func processRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return processAliveForTest(process)
}

// managedProcessLatencyBound is the tolerance for every assertion that waits on real managed-process progress.
//
// Each of those waits observes a real step: accepted #93 ownership verification over SQLite, a real OS process
// spawn, or a real command.Wait reaping. The governor contract promises none of them a latency, and the race
// detector on a saturated machine stretches them far beyond an idle one: TestBudgetsQueueAndReject's queueing
// subtest takes ~3.6 s on an idle machine but took 12.2 s during a full `go test -race ./...` run, which is how it
// lost its 2 s window and flaked once.
//
// These windows therefore exist only to turn a hang into a failure; they must not turn machine load into a
// failure. Negative assertions ("this must NOT have happened yet") use time.After directly and stay tight.
const managedProcessLatencyBound = 30 * time.Second

// waitFor polls until the condition holds. The caller's timeout is treated as a MINIMUM tolerance for real
// managed-process work, so idle-machine intuition at a call site can never become a load-dependent failure.
func waitFor(t *testing.T, timeout time.Duration, condition func() bool, message string) {
	t.Helper()
	if timeout < managedProcessLatencyBound {
		timeout = managedProcessLatencyBound
	}
	deadline := time.Now().Add(timeout)
	started := time.Now()
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s (still false after %s)", message, time.Since(started).Round(time.Millisecond))
}
