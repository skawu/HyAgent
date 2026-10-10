// Package resourcegov implements the P0A-08 host resource governor (#91, TP-24 subset).
//
// Scope, stated precisely:
//
//   - the governor governs **only the managed processes HyAgent itself starts**. A resource enters this registry
//     exclusively through Start, which resolves an executable, launches a real child process and records the
//     owning contract. There is deliberately no Adopt(pid) entry point: an external Ollama/vLLM/llama.cpp
//     runtime, a model Provider, an external MCP server, an IDE, a compiler, a browser or any other localhost
//     endpoint can never be claimed, throttled, restarted or killed by this package. "It listens on localhost"
//     is not ownership (`localhost != ownership`, `.agents/README.md` responsibility boundary), and a relation
//     is not a responsibility;
//   - ownership must be **grounded** (#93): a launch is admissible only with a KNOWN/HYAGENT owner on a
//     MANAGED_RESOURCE_CONTRACT basis carrying a real contract id. UNKNOWN or CONFLICT attribution fails closed
//     instead of being upgraded by inference;
//   - control is by **resource handle, never by pid**: every operation addresses a registry entry that holds the
//     launched process handle, so a recycled Windows pid cannot redirect a stop, and an orphan is detected from
//     the handle we own rather than from a pid lookup;
//   - budgets are enforced with explicit queue/reject/throttle accounting, and every accepted request records
//     the budget it was admitted under.
package resourcegov

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/responsibility"
)

// Errors.
var (
	// ErrOwnershipNotGrounded: the requested resource has no accepted responsibility grounding.
	ErrOwnershipNotGrounded = errors.New("resourcegov: resource ownership is not grounded in an accepted contract")
	// ErrExecutableUnresolved: the declared executable does not resolve; nothing is started.
	ErrExecutableUnresolved = errors.New("resourcegov: managed executable does not resolve")
	// ErrBudgetRejected: the request was rejected because the configured budget is exhausted.
	ErrBudgetRejected = errors.New("resourcegov: concurrency budget rejected the request")
	// ErrQueueFull: the bounded queue is full, so the request is refused rather than accumulating.
	ErrQueueFull = errors.New("resourcegov: the admission queue is full")
	// ErrNotFound: no managed resource carries that id (an external process is therefore never controllable).
	ErrNotFound = errors.New("resourcegov: managed resource not found")
	// ErrNotRunning: the resource is already terminated.
	ErrNotRunning = errors.New("resourcegov: managed resource is not running")
	// ErrUncertainWork: the resource serves a Work whose effect is uncertain; it must not be killed blindly.
	ErrUncertainWork = errors.New("resourcegov: refusing to stop a resource whose work effect is uncertain")
	// ErrInvalidSpec: the declaration is incomplete or inconsistent.
	ErrInvalidSpec = errors.New("resourcegov: invalid managed resource declaration")
)

// Kind is the kind of managed resource. Only real child processes are supported today.
type Kind string

// KindProcess is a child process launched and owned by the runtime.
const KindProcess Kind = "process"

// State is the lifecycle state of a managed resource.
type State string

const (
	// StateQueued: admitted, waiting for budget.
	StateQueued State = "QUEUED"
	// StateRunning: the process is started and owned.
	StateRunning State = "RUNNING"
	// StateExited: the process terminated on its own.
	StateExited State = "EXITED"
	// StateCancelled: the runtime stopped the process through an admitted control operation.
	StateCancelled State = "CANCELLED"
	// StateRetained: the process was deliberately retained because stopping it was not provably safe.
	StateRetained State = "RETAINED"
)

// Ownership is the grounded attribution of one managed resource.
type Ownership struct {
	State                     provider.OwnerState
	Party                     provider.OwnerParty
	Basis                     provider.OwnerBasis
	Source                    string
	ManagedResourceContractID string
}

// grounded reports whether this attribution actually grounds lifecycle control.
func (o Ownership) grounded() error {
	if o.State != provider.OwnerKnown {
		return fmt.Errorf("%w: state %q is not KNOWN (UNKNOWN and CONFLICT fail closed)", ErrOwnershipNotGrounded,
			o.State)
	}
	if o.Party != provider.PartyHyAgent {
		return fmt.Errorf("%w: party %q is not the HyAgent core", ErrOwnershipNotGrounded, o.Party)
	}
	if o.Basis != provider.BasisManagedResourceContract {
		return fmt.Errorf("%w: basis %q is not a managed resource contract", ErrOwnershipNotGrounded, o.Basis)
	}
	if strings.TrimSpace(o.ManagedResourceContractID) == "" {
		return fmt.Errorf("%w: a managed resource contract id is required", ErrOwnershipNotGrounded)
	}
	if strings.TrimSpace(o.Source) == "" {
		return fmt.Errorf("%w: the grounding needs a recorded source", ErrOwnershipNotGrounded)
	}
	return nil
}

// Spec declares one managed resource HyAgent intends to own.
type Spec struct {
	ResourceID string
	Kind       Kind
	Purpose    string
	WorkID     string
	Principal  string
	Executable string
	Args       []string
	// Env adds environment entries on top of the runtime's own environment, so an owned process can be given a
	// bounded, explicit configuration without inheriting anything the runtime does not choose.
	Env         []string
	ProjectID   string
	IdleTimeout time.Duration
	Ownership   Ownership
}

func (s Spec) validate() error {
	switch {
	case strings.TrimSpace(s.ResourceID) == "":
		return fmt.Errorf("%w: resource id is required", ErrInvalidSpec)
	case s.Kind != KindProcess:
		return fmt.Errorf("%w: unsupported managed kind %q (only %s is governable)", ErrInvalidSpec, s.Kind,
			KindProcess)
	case strings.TrimSpace(s.Executable) == "":
		return fmt.Errorf("%w: executable is required", ErrInvalidSpec)
	case strings.TrimSpace(s.Purpose) == "":
		return fmt.Errorf("%w: a managed resource needs a declared purpose", ErrInvalidSpec)
	}
	return s.Ownership.grounded()
}

// Resource is the observable state of one managed resource.
type Resource struct {
	ResourceID                string
	Kind                      Kind
	Purpose                   string
	WorkID                    string
	Principal                 string
	Executable                string
	ProjectID                 string
	State                     State
	Ownership                 Ownership
	PID                       int
	CPUMillis                 int64
	RSSBytes                  uint64
	Sampled                   bool
	StartedAt                 time.Time
	FinishedAt                time.Time
	ExitCode                  int
	Attempts                  int
	AdmittedUnderGlobalBudget uint32
	AdmittedUnderProjectLimit uint32
}

// Controls lists the admitted control operations of a resource.
func (r Resource) Controls() []string {
	if r.State == StateRunning {
		return []string{"cancel"}
	}
	return nil
}

// Budget reports the configured and observed concurrency state.
type Budget struct {
	GlobalLimit      uint32
	GlobalInUse      uint32
	GlobalQueued     uint32
	PerProjectLimit  uint32
	PerProjectInUse  uint32
	Policy           string
	ThrottleEvents   uint64
	RejectedRequests uint64
	AdmittedRequests uint64
}

// Options configures the governor.
type Options struct {
	// Responsibility is the real accepted #93 Factstore-backed current responsibility reader.
	// Without it every managed process admission fails closed, even if a caller
	// provides a syntactically valid KNOWN/HYAGENT ownership struct.
	Responsibility *responsibility.Registry
	// GlobalLimit bounds concurrently running managed processes across the whole runtime.
	GlobalLimit uint32
	// PerProjectLimit bounds concurrently running managed processes of one project.
	PerProjectLimit uint32
	// QueueLimit bounds how many admitted-but-waiting requests may accumulate. Zero means reject instead of
	// queue (the admission is refused rather than silently delayed).
	QueueLimit uint32
	// Policy names the admission policy for reports, e.g. "bounded-queue-then-reject".
	Policy string
	// StopGrace is how long a graceful stop waits before the process is terminated.
	StopGrace time.Duration
	// DefaultIdleTimeout is applied to a managed resource that does not declare its own idle timeout. Zero
	// disables the idle policy.
	DefaultIdleTimeout time.Duration
}

// Registry is the bounded HyAgent-owned managed resource registry.
type Registry struct {
	mu       sync.Mutex
	options  Options
	entries  map[string]*entry
	sequence uint64

	budget Budget

	// canStop reports whether stopping a resource that serves this work is provably safe. It is supplied by the
	// runtime (it answers from the accepted loop's execution state) so the governor never guesses whether a
	// mutation is uncertain.
	canStop func(workID string) error
	// now is injectable for deterministic idle-policy tests.
	now func() time.Time
}

type entry struct {
	resource    Resource
	// queueSequence binds a waiter to exactly one queue admission. A canceled
	// resource ID may be reused only after the old waiter has been invalidated.
	queueSequence uint64
	// reaped becomes true only after cmd.Wait observes the actual OS process exit.
	// CANCELLED is a requested termination, not proof that the child is gone.
	reaped      bool
	cmd         *exec.Cmd
	// done is closed by the single command.Wait owner after OS exit is recorded.
	done        chan struct{}
	process     *processSample
	idleTimeout time.Duration
	// lastCPUMillis and lastCPUChangeAt track the last observed cpu progress, so the idle policy is decided from
	// two real samples instead of from a single guess.
	lastCPUMillis   int64
	lastCPUChangeAt time.Time
}

// New creates a governor. A zero global limit means "unbounded", which the runtime never uses in production.
func New(options Options, canStop func(workID string) error) *Registry {
	if options.StopGrace <= 0 {
		options.StopGrace = 5 * time.Second
	}
	if strings.TrimSpace(options.Policy) == "" {
		options.Policy = "bounded-queue-then-reject"
	}
	return &Registry{options: options, entries: map[string]*entry{}, canStop: canStop,
		now: func() time.Time { return time.Now().UTC() },
		budget: Budget{GlobalLimit: options.GlobalLimit, PerProjectLimit: options.PerProjectLimit,
			Policy: options.Policy}}
}

// Budget returns the current budget accounting.
func (r *Registry) Budget() Budget {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.budget.GlobalInUse = r.countsLocked().global
	r.budget.GlobalQueued = r.countsLocked().queued
	return r.budget
}

type counts struct{ global, queued uint32 }

func (r *Registry) countsLocked() counts {
	var result counts
	for _, item := range r.entries {
		switch item.resource.State {
		case StateRunning, StateRetained:
			result.global++
		case StateCancelled:
			// A termination request alone does not free physical capacity.
			if !item.reaped && item.cmd != nil {
				result.global++
			}
		case StateQueued:
			result.queued++
		}
	}
	return result
}

func (r *Registry) projectInUseLocked(projectID string) uint32 {
	var result uint32
	for _, item := range r.entries {
		if (item.resource.State == StateRunning || item.resource.State == StateRetained ||
			(item.resource.State == StateCancelled && !item.reaped && item.cmd != nil)) &&
			item.resource.ProjectID == projectID {
			result++
		}
	}
	return result
}

// verifyAcceptedOwnership uses CURRENT accepted #93 responsibility facts for the
// exact resource. A declaration is merely provenance, never a permission grant.
// A managed-resource contract covers Lifecycle and Resource, while Authority
// must have an independent accepted claim. Relation/localhost/PID cannot grant it.
func (r *Registry) verifyAcceptedOwnership(ctx context.Context, spec Spec) error {
	reader := r.options.Responsibility
	if reader == nil {
		return fmt.Errorf("%w: no accepted #93 responsibility reader is bound", ErrOwnershipNotGrounded)
	}
	for _, dimension := range []responsibility.Dimension{
		responsibility.DimensionLifecycle,
		responsibility.DimensionResource,
		responsibility.DimensionAuthority,
	} {
		attribution, err := reader.WhoIsResponsible(ctx, spec.ResourceID, dimension)
		if err != nil {
			return fmt.Errorf("%w: cannot read current %s responsibility for %s: %v",
				ErrOwnershipNotGrounded, dimension, spec.ResourceID, err)
		}
		if attribution.State != responsibility.StateKnown ||
			attribution.Party != responsibility.PartyHyAgent ||
			attribution.ClaimID == "" || attribution.EvidenceID == "" {
			return fmt.Errorf("%w: current %s for %s is %s/%s (no accepted HYAGENT claim)",
				ErrOwnershipNotGrounded, dimension, spec.ResourceID, attribution.State, attribution.Party)
		}
		evidence, err := reader.CurrentResponsibilityEvidence(ctx, attribution.EvidenceID)
		if err != nil || evidence.Superseded {
			return fmt.Errorf("%w: current evidence %s for %s is invalid: %v",
				ErrOwnershipNotGrounded, attribution.EvidenceID, dimension, err)
		}
		switch dimension {
		case responsibility.DimensionLifecycle, responsibility.DimensionResource:
			if evidence.Kind != responsibility.EvidenceManagedResourceContract ||
				evidence.ManagedResourceID != spec.ResourceID ||
				evidence.EvidenceID != spec.Ownership.ManagedResourceContractID ||
				evidence.Locator != spec.Ownership.Source {
				return fmt.Errorf("%w: %s for %s is not grounded in the exact managed contract",
					ErrOwnershipNotGrounded, dimension, spec.ResourceID)
			}
		case responsibility.DimensionAuthority:
			// A managed-resource contract is structurally forbidden by #93 from
			// minting AUTHORITY; independent Human/Product/Architecture evidence is required.
			if evidence.Kind != responsibility.EvidenceProductAuthority &&
				evidence.Kind != responsibility.EvidenceArchitectureAuthority &&
				evidence.Kind != responsibility.EvidenceHumanDecision {
				return fmt.Errorf("%w: %s for %s lacks independent authority evidence",
					ErrOwnershipNotGrounded, dimension, spec.ResourceID)
			}
		}
	}
	return nil
}

// Admit validates ownership grounding and resolves the executable without starting anything, so a rejected
// declaration is observable before any process exists.
func (r *Registry) Admit(spec Spec) error {
	if err := spec.validate(); err != nil {
		return err
	}
	if err := r.verifyAcceptedOwnership(context.Background(), spec); err != nil {
		return err
	}
	if _, err := exec.LookPath(spec.Executable); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrExecutableUnresolved, spec.Executable, err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.entries[spec.ResourceID]; ok {
		switch existing.resource.State {
		case StateRunning, StateRetained, StateQueued:
			return fmt.Errorf("%w: managed resource %s is already %s",
				ErrInvalidSpec, spec.ResourceID, existing.resource.State)
		case StateCancelled:
			if !existing.reaped {
				return fmt.Errorf("%w: resource %s is still terminating",
					ErrInvalidSpec, spec.ResourceID)
			}
		}
	}
	return nil
}

// Start admits and launches one managed process. It blocks while the budget is full only up to the queue limit;
// beyond that the request is refused with ErrBudgetRejected/ErrQueueFull instead of fanning out.
func (r *Registry) Start(ctx context.Context, spec Spec) (Resource, error) {
	if err := r.Admit(spec); err != nil {
		return Resource{}, err
	}
	resolved, err := exec.LookPath(spec.Executable)
	if err != nil {
		return Resource{}, fmt.Errorf("%w: %s: %v", ErrExecutableUnresolved, spec.Executable, err)
	}

	r.mu.Lock()
	if existing, ok := r.entries[spec.ResourceID]; ok {
		switch existing.resource.State {
		case StateRunning, StateRetained, StateQueued:
			r.mu.Unlock()
			return Resource{}, fmt.Errorf("%w: resource %s is already %s",
				ErrInvalidSpec, spec.ResourceID, existing.resource.State)
		case StateCancelled:
			if !existing.reaped {
				r.mu.Unlock()
				return Resource{}, fmt.Errorf("%w: resource %s has not exited",
					ErrInvalidSpec, spec.ResourceID)
			}
		}
	}
	observed := r.countsLocked()
	limitReached := r.options.GlobalLimit > 0 && observed.global >= r.options.GlobalLimit
	projectLimitReached := r.options.PerProjectLimit > 0 &&
		r.projectInUseLocked(spec.ProjectID) >= r.options.PerProjectLimit
	if limitReached || projectLimitReached {
		if r.options.QueueLimit == 0 || observed.queued >= r.options.QueueLimit {
			r.budget.RejectedRequests++
			r.mu.Unlock()
			return Resource{}, fmt.Errorf(
				"%w: global %d/%d, project %d limit %d, queue %d/%d (policy %s)", ErrBudgetRejected,
				observed.global, r.options.GlobalLimit, r.projectInUseLocked(spec.ProjectID),
				r.options.PerProjectLimit, observed.queued, r.options.QueueLimit, r.options.Policy)
		}
		// bounded wait for a slot: this is the throttle path, and it is accounted
		r.budget.ThrottleEvents++
		r.sequence++
		sequence := r.sequence
		queued := Resource{ResourceID: spec.ResourceID, Kind: spec.Kind, Purpose: spec.Purpose,
			WorkID: spec.WorkID, Principal: spec.Principal, Executable: resolved, ProjectID: spec.ProjectID,
			State: StateQueued, Ownership: spec.Ownership, AdmittedUnderGlobalBudget: r.options.GlobalLimit,
			AdmittedUnderProjectLimit: r.options.PerProjectLimit}
		r.entries[spec.ResourceID] = &entry{resource: queued, queueSequence: sequence}
		r.mu.Unlock()

		// Waking only observes a free slot; it does NOT reserve one. More than one queued
		// request can wake for the same slot, so recheck capacity after reacquiring the mutex
		// and retry without starting a child until admission is atomic.
		for {
			waitErr := r.waitForSlot(ctx, spec.ResourceID, spec.ProjectID, sequence)
			if waitErr != nil {
				r.mu.Lock()
				if item, ok := r.entries[spec.ResourceID]; ok &&
					item.resource.State == StateQueued && item.queueSequence == sequence {
					delete(r.entries, spec.ResourceID)
				}
				r.mu.Unlock()
				return Resource{}, waitErr
			}
			r.mu.Lock()
			item, queued := r.entries[spec.ResourceID]
			if !queued || item.resource.State != StateQueued || item.queueSequence != sequence {
				r.mu.Unlock()
				return Resource{}, fmt.Errorf("%w: queued resource %s was cancelled or replaced",
					ErrNotRunning, spec.ResourceID)
			}
			if err := ctx.Err(); err != nil {
				delete(r.entries, spec.ResourceID)
				r.mu.Unlock()
				return Resource{}, err
			}
			observed = r.countsLocked()
			globalFree := r.options.GlobalLimit == 0 || observed.global < r.options.GlobalLimit
			projectFree := r.options.PerProjectLimit == 0 ||
				r.projectInUseLocked(spec.ProjectID) < r.options.PerProjectLimit
			if globalFree && projectFree {
				// Hold r.mu through startSampled and StateRunning insertion below. The single
				// freed capacity slot cannot be claimed by another waking waiter.
				break
			}
			r.mu.Unlock()
		}
	}

	// WithoutCancel below intentionally keeps an already-started child alive
	// beyond the caller RPC. It must NEVER turn a canceled pre-spawn request
	// into a new process. Honor cancellation while the reserved slot is locked.
	if err := ctx.Err(); err != nil {
		if item, ok := r.entries[spec.ResourceID]; ok &&
			item.resource.State == StateQueued {
			delete(r.entries, spec.ResourceID)
		}
		r.mu.Unlock()
		return Resource{}, err
	}
	// Reverify CURRENT #93 responsibility immediately before spawning, under
	// the same mutex that reserves budget. Preflight evidence may have changed
	// while a request waited for a slot; no stale ownership grant is cached.
	if err := r.verifyAcceptedOwnership(ctx, spec); err != nil {
		if item, ok := r.entries[spec.ResourceID]; ok && item.resource.State == StateQueued {
			delete(r.entries, spec.ResourceID)
		}
		r.mu.Unlock()
		return Resource{}, err
	}

	// Responsibility fact reads may block; re-check the caller cancellation
	// once more immediately before invoking the actual OS process creation.
	if err := ctx.Err(); err != nil {
		if item, ok := r.entries[spec.ResourceID]; ok &&
			item.resource.State == StateQueued {
			delete(r.entries, spec.ResourceID)
		}
		r.mu.Unlock()
		return Resource{}, err
	}
	resource := Resource{ResourceID: spec.ResourceID, Kind: spec.Kind, Purpose: spec.Purpose, WorkID: spec.WorkID,
		Principal: spec.Principal, Executable: resolved, ProjectID: spec.ProjectID, State: StateRunning,
		Ownership: spec.Ownership, Attempts: 1, AdmittedUnderGlobalBudget: r.options.GlobalLimit,
		AdmittedUnderProjectLimit: r.options.PerProjectLimit, StartedAt: r.now()}
	command := exec.CommandContext(context.WithoutCancel(ctx), resolved, spec.Args...)
	if len(spec.Env) > 0 {
		command.Env = append(os.Environ(), spec.Env...)
	}
	sample, err := startSampled(command)
	if err != nil {
		// Failed process starts must not leave a permanent queued admission behind.
		if item, ok := r.entries[spec.ResourceID]; ok && item.resource.State == StateQueued {
			delete(r.entries, spec.ResourceID)
		}
		r.mu.Unlock()
		return Resource{}, fmt.Errorf("resourcegov: starting managed process %s failed: %w", spec.ResourceID, err)
	}
	resource.PID = sample.pid
	r.budget.AdmittedRequests++
	idleTimeout := spec.IdleTimeout
	if idleTimeout == 0 {
		idleTimeout = r.options.DefaultIdleTimeout
	}
	done := make(chan struct{})
	r.entries[spec.ResourceID] = &entry{resource: resource, cmd: command, done: done, process: sample,
		idleTimeout: idleTimeout}
	r.mu.Unlock()

	go r.wait(resource.ResourceID, command, done)
	return resource, nil
}

// waitForSlot blocks until a running slot frees or the context ends.
func (r *Registry) waitForSlot(ctx context.Context, resourceID, projectID string, sequence uint64) error {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			r.mu.Lock()
			item, exists := r.entries[resourceID]
			if !exists || item.resource.State != StateQueued || item.queueSequence != sequence {
				r.mu.Unlock()
				return fmt.Errorf("%w: queue admission for %s was cancelled or replaced",
					ErrNotRunning, resourceID)
			}
			observed := r.countsLocked()
			globalFree := r.options.GlobalLimit == 0 || observed.global < r.options.GlobalLimit
			projectFree := r.options.PerProjectLimit == 0 ||
				r.projectInUseLocked(projectID) < r.options.PerProjectLimit
			r.mu.Unlock()
			if globalFree && projectFree {
				return nil
			}
		}
	}
}

// wait reaps the process and records its terminal state. It is the only place a terminal state is written, so a
// state is never inferred from a pid.
func (r *Registry) wait(resourceID string, command *exec.Cmd, done chan struct{}) {
	err := command.Wait()
	r.mu.Lock()
	defer close(done)
	defer r.mu.Unlock()
	item, ok := r.entries[resourceID]
	if !ok {
		return
	}
	if item.cmd != command {
		// A new admitted process may reuse a fully reaped resource identity;
		// an old waiter must never publish its exit into the new child entry.
		return
	}
	// Release the native Windows process handle on both normal exit and
	// cancellation, never while the child is still running. The platform
	// helper is idempotent; this also prevents long-running Agent sessions
	// from leaking one OpenProcess handle per completed Work.
	if item.process != nil {
		item.process.close()
	}
	item.reaped = true
	item.resource.FinishedAt = r.now()
	if command.ProcessState != nil {
		item.resource.ExitCode = command.ProcessState.ExitCode()
	}
	if item.resource.State == StateCancelled {
		// Preserve the cancellation outcome but record the real OS exit
		// timestamp and exit code only after command.Wait confirms exit.
		return
	}
	item.resource.State = StateExited
	_ = err
}

// Snapshot returns the managed resources with freshly sampled resource usage. It never lists a process the
// registry did not start.
func (r *Registry) Snapshot(ctx context.Context) []Resource {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Resource, 0, len(r.entries))
	for _, item := range r.entries {
		resource := item.resource
		if (resource.State == StateRunning || resource.State == StateRetained) && item.process != nil {
			if millis, rss, ok := item.process.sample(); ok {
				resource.CPUMillis = millis
				resource.RSSBytes = rss
				resource.Sampled = true
			}
		}
		out = append(out, resource)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ResourceID < out[j].ResourceID })
	return out
}

// Get returns one managed resource.
func (r *Registry) Get(resourceID string) (Resource, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.entries[resourceID]
	if !ok {
		return Resource{}, fmt.Errorf("%w: %s", ErrNotFound, resourceID)
	}
	return item.resource, nil
}

// Cancel stops one managed resource that this registry started. The operation addresses the registry entry and
// its process handle, never a pid, so a recycled pid cannot be affected.
func (r *Registry) Cancel(ctx context.Context, resourceID string) (Resource, error) {
	r.mu.Lock()
	item, ok := r.entries[resourceID]
	if !ok {
		r.mu.Unlock()
		return Resource{}, fmt.Errorf("%w: %s (external processes are not governable)", ErrNotFound, resourceID)
	}
	switch item.resource.State {
	case StateQueued:
		// A waiting request has never started a subprocess. Canceling its
		// reservation needs no Work-effect inference and frees queue capacity.
		item.resource.State = StateCancelled
		item.reaped = true // Queue admission never created an OS child.
		item.resource.FinishedAt = r.now()
		resource := item.resource
		r.mu.Unlock()
		return resource, nil
	case StateRunning, StateRetained:
		// A retained child is still alive. It can be reclaimed only after a
		// fresh fact-based check proves its Work has become settled.
	default:
		resource := item.resource
		r.mu.Unlock()
		return resource, fmt.Errorf("%w: %s is %s", ErrNotRunning, resourceID, resource.State)
	}
	if r.canStop != nil {
		if item.resource.WorkID == "" {
			// A real running child with no accepted Work cannot be assumed
			// safe to kill merely because it is in the managed registry.
			item.resource.State = StateRetained
			resource := item.resource
			r.mu.Unlock()
			return resource, fmt.Errorf("%w: %s has no accepted Work attribution",
				ErrUncertainWork, resourceID)
		}
		if err := r.canStop(item.resource.WorkID); err != nil {
			item.resource.State = StateRetained
			resource := item.resource
			r.mu.Unlock()
			return resource, fmt.Errorf("%w: %s serves work %s: %v", ErrUncertainWork, resourceID,
				item.resource.WorkID, err)
		}
	} else if item.resource.State == StateRetained {
		// Without a fact reader, even an earlier retained child may not
		// transition to STOPPING on an optimistic retry.
		resource := item.resource
		r.mu.Unlock()
		return resource, fmt.Errorf("%w: %s has no accepted Work settlement verifier",
			ErrUncertainWork, resourceID)
	}
	item.resource.State = StateCancelled
	// Return the admitted cancellation decision, not a racy lookup after
	// termination: Reap may collect the record as soon as command.Wait exits.
	// FinishedAt is intentionally empty until the OS child is truly reaped.
	decision := item.resource
	process := item.process
	done := item.done
	r.mu.Unlock()

	if process != nil {
		process.terminate(r.options.StopGrace, done)
	}
	_ = ctx
	return decision, nil
}

// Reap performs deterministic orphan cleanup: it reports the resources that terminated on their own and clears
// their handles. It never searches the OS by name or pid, so an external process can never be mistaken for a
// managed one.
func (r *Registry) Reap(ctx context.Context) []Resource {
	_ = ctx
	r.mu.Lock()
	defer r.mu.Unlock()
	reaped := []Resource{}
	for id, item := range r.entries {
		if item.resource.State == StateExited ||
			(item.resource.State == StateCancelled && item.reaped) {
			reaped = append(reaped, item.resource)
			delete(r.entries, id)
		}
	}
	sort.Slice(reaped, func(i, j int) bool { return reaped[i].ResourceID < reaped[j].ResourceID })
	return reaped
}

// ApplyIdlePolicy cancels running resources that consumed no measurable CPU for longer than their idle timeout.
// The decision compares two real OS samples: while cpu time keeps advancing the resource is working, and only
// after the timeout elapses with no progress is it stopped. It is reported, never silent.
func (r *Registry) ApplyIdlePolicy(ctx context.Context) []Resource {
	now := r.now()
	idle := []string{}
	r.mu.Lock()
	for id, item := range r.entries {
		if item.resource.State != StateRunning || item.idleTimeout <= 0 || item.process == nil {
			continue
		}
		millis, rss, ok := item.process.sample()
		if !ok {
			continue
		}
		item.resource.CPUMillis = millis
		item.resource.RSSBytes = rss
		item.resource.Sampled = true
		if item.lastCPUChangeAt.IsZero() {
			item.lastCPUMillis = millis
			item.lastCPUChangeAt = now
			continue
		}
		if millis > item.lastCPUMillis {
			item.lastCPUMillis = millis
			item.lastCPUChangeAt = now
			continue
		}
		if now.Sub(item.lastCPUChangeAt) > item.idleTimeout {
			idle = append(idle, id)
		}
	}
	r.mu.Unlock()

	stopped := []Resource{}
	for _, id := range idle {
		if resource, err := r.Cancel(ctx, id); err == nil {
			stopped = append(stopped, resource)
		}
	}
	return stopped
}

// childExitPending is about OS process completion, not state labels or PID
// probing. The only completion signal is command.Wait on the owned child.
func (r *Registry) childExitPending(resourceID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, exists := r.entries[resourceID]
	return exists && item.cmd != nil && !item.reaped
}

// StopAll stops every managed resource, honouring the uncertain-work refusal. Resources that cannot be stopped
// safely are retained and reported, never killed blindly, and a resource that was already retained by an earlier
// refusal is reported again rather than disappearing from the accounting.
func (r *Registry) StopAll(ctx context.Context) (stopped []Resource, retained []Resource) {
	for _, resource := range r.Snapshot(ctx) {
		switch resource.State {
		case StateRunning, StateRetained, StateQueued:
			result, err := r.Cancel(ctx, resource.ResourceID)
			if err != nil {
				if result.State == StateRetained || result.State == StateQueued {
					retained = append(retained, result)
				}
				continue
			}
			if r.childExitPending(result.ResourceID) {
				retained = append(retained, result)
			} else {
				stopped = append(stopped, result)
			}
		case StateCancelled:
			// A previously canceled process may still be terminating. The
			// supervisor cannot exit until command.Wait has actually reaped it.
			if r.childExitPending(resource.ResourceID) {
				retained = append(retained, resource)
			}
		}
	}
	return stopped, retained
}

// ExternalNotice documents, in code, what this package refuses to govern. It exists so a reviewer can see the
// boundary without reading the tests.
var ExternalNotice = []string{
	"external Ollama / vLLM / llama.cpp runtimes",
	"model Provider endpoints (cloud or local)",
	"external MCP servers reached over stdio or HTTP",
	"IDE, compiler, build, browser and other host tooling",
	"any localhost endpoint that HyAgent did not start itself",
}
