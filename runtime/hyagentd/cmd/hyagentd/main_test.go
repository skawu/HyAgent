package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/provider"
	"github.com/skawu/HyAgent/runtime/hyagentd/internal/resourcegov"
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
	governor := resourcegov.New(resourcegov.Options{GlobalLimit: 1, PerProjectLimit: 1,
		QueueLimit: 0, StopGrace: 100 * time.Millisecond},
		func(workID string) error { return errors.New("UNCERTAIN: " + workID) })
	spec := resourcegov.Spec{ResourceID: "resource.signal.child", Kind: resourcegov.KindProcess,
		Purpose: "real uncertain subprocess", WorkID: "work.uncertain", ProjectID: "project.signal",
		Principal: "hyagentd-test", Executable: binary, Args: args,
		Ownership: resourcegov.Ownership{State: provider.OwnerKnown, Party: provider.PartyHyAgent,
			Basis: provider.BasisManagedResourceContract, Source: "test contract", ManagedResourceContractID: "mrc.signal"}}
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
	if _, err := governor.Start(context.Background(), resourcegov.Spec{
		ResourceID: "resource.signal.second", Kind: resourcegov.KindProcess,
		Purpose: "must not overbook retained child", WorkID: "work.second", ProjectID: "project.signal",
		Principal: "hyagentd-test", Executable: binary, Args: args, Ownership: spec.Ownership,
	}); !errors.Is(err, resourcegov.ErrBudgetRejected) {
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
	_ = fmt.Sprint(reaped.PID)
}
