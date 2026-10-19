package main

import (
	"context"
	"testing"
	"time"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
)

// TestARefusedGraceStopIsDeferredNotForgotten pins the lifecycle rule: the answer
// to a caller stays truthful (BACKGROUND_CONTINUATION), but the request must
// reach the supervisor so the runtime can exit once stopping is safe. Without
// this, the last viewer closes, the answer is "continue in background", and no
// one ever asks again.
func TestARefusedGraceStopIsDeferredNotForgotten(t *testing.T) {
	requests := make(chan struct{}, 1)
	stop := requestStop(func(context.Context, string) desktopipc.StopDecision {
		return desktopipc.StopDecision{Accepted: false, State: "BACKGROUND_CONTINUATION", WillExit: false}
	}, requests)

	decision := stop(context.Background(), "last managed workbench viewer closed")
	if decision.Accepted || decision.State != "BACKGROUND_CONTINUATION" {
		t.Fatalf("a deferred stop must keep the truthful answer: %+v", decision)
	}
	select {
	case <-requests:
	case <-time.After(time.Second):
		t.Fatal("a refused stop was not handed to the supervisor; the runtime would outlive its reason")
	}
}

// TestAnAcceptedGraceStopSignalsOnlyThroughItsExitCallback keeps the accepted
// path single-sourced: decideStop already calls requestExit when it accepts, so
// the wrapper must not add a second signal for the same request.
func TestAnAcceptedGraceStopSignalsOnlyThroughItsExitCallback(t *testing.T) {
	requests := make(chan struct{}, 1)
	stop := requestStop(func(context.Context, string) desktopipc.StopDecision {
		return desktopipc.StopDecision{Accepted: true, State: "STOPPING", WillExit: true}
	}, requests)

	decision := stop(context.Background(), "signal")
	if !decision.Accepted {
		t.Fatalf("an accepted stop must stay accepted: %+v", decision)
	}
	select {
	case <-requests:
		t.Fatal("the accepted path must signal exactly once, through its own exit callback")
	default:
	}
}
