//go:build windows

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/skawu/HyAgent/runtime/hyagentd/internal/desktopipc"
)

var allocateConsole = windows.NewLazySystemDLL("kernel32.dll").NewProc("AllocConsole")

// TestConsoleBreakIsHandledAsARequestedShutdown is the R3-A3 proof for CTRL_BREAK. It sends a real console break
// event to a real runtime process and requires the graceful path: the delivered event must produce a clean exit
// and remove the endpoint record.
//
// Why no dedicated handler is needed on Windows: this toolchain's runtime maps CTRL_C_EVENT and CTRL_BREAK_EVENT
// both onto os.Interrupt, and CTRL_CLOSE_EVENT/CTRL_LOGOFF_EVENT/CTRL_SHUTDOWN_EVENT onto SIGTERM
// (runtime/os_windows.go ctrlHandler). There is no separate SIGBREAK signal to register, so the accepted
// os.Interrupt + SIGTERM pair already covers every real console control event; this test pins that fact so the
// signal set cannot silently lose it.
//
// Delivery failure is a test failure, never a pass: an undelivered event proves nothing about the runtime.
func TestConsoleBreakIsHandledAsARequestedShutdown(t *testing.T) {
	binary := buildRealDaemon(t)
	workspace := t.TempDir()
	// GenerateConsoleCtrlEvent needs the caller to share the target's console; if this process has none, one is
	// allocated. When a console already exists the call fails harmlessly.
	_, _, _ = allocateConsole.Call()

	command := exec.Command(binary, "--workspace", workspace)
	command.Dir = workspace
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	stderr := &bytes.Buffer{}
	command.Stderr = stderr
	if err := command.Start(); err != nil {
		t.Fatalf("starting the runtime: %v", err)
	}
	runtime := &daemonProcess{command: command, stderr: stderr, stdout: &bytes.Buffer{},
		done: make(chan error, 1), pid: command.Process.Pid}
	go func() { runtime.done <- command.Wait() }()
	defer func() {
		if exited, _ := runtime.exited(); !exited {
			_ = command.Process.Kill()
			settle := time.Now().Add(10 * time.Second)
			for time.Now().Before(settle) {
				if exited, _ := runtime.exited(); exited {
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()

	serving := time.Now().Add(25 * time.Second)
	for time.Now().Before(serving) {
		if _, err := desktopipc.ReadEndpoint(workspace); err == nil {
			break
		}
		if exited, waitErr := runtime.exited(); exited {
			t.Fatalf("the runtime exited before serving: %v (%q)", waitErr, stderr.String())
		}
		time.Sleep(200 * time.Millisecond)
	}
	if _, err := desktopipc.ReadEndpoint(workspace); err != nil {
		t.Fatalf("the runtime never published an endpoint: %v (%q)", err, stderr.String())
	}

	if err := windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(runtime.pid)); err != nil {
		t.Fatalf("the console break event could not be delivered, which proves nothing about the runtime: %v", err)
	}

	deadline := time.Now().Add(20 * time.Second)
	exited := false
	for time.Now().Before(deadline) {
		if exited, _ = runtime.exited(); exited {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !exited {
		t.Fatalf("the runtime did not react to a real console break event (%q)", stderr.String())
	}
	_, waitErr := runtime.exited()
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			t.Fatalf("a console break must be handled as a shutdown request, exit code was %d (%q)",
				exitErr.ExitCode(), stderr.String())
		}
		t.Fatalf("the runtime exited with an error after a console break: %v (%q)", waitErr, stderr.String())
	}

	removed := time.Now().Add(5 * time.Second)
	for time.Now().Before(removed) {
		if _, err := os.Stat(desktopipc.EndpointPath(workspace)); errors.Is(err, os.ErrNotExist) {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("a handled console break must remove the endpoint record, %s still exists",
		desktopipc.EndpointPath(workspace))
}
