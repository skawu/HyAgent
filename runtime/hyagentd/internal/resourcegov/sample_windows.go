//go:build windows

package resourcegov

import (
	"fmt"
	"os/exec"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Windows process sampling uses kernel32/psapi directly through the standard library, so the measured CPU and
// working set are the real OS counters of the owned child process and no new dependency is introduced.
var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	psapi                    = syscall.NewLazyDLL("psapi.dll")
	procGetProcessTimes      = kernel32.NewProc("GetProcessTimes")
	procGetProcessMemoryInfo = psapi.NewProc("GetProcessMemoryInfo")
)

type processMemoryCounters struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

// processSample holds the OS handle of the process this registry launched. Every later control operation uses
// this handle, so a recycled pid can never be targeted by mistake.
type processSample struct {
	mu     sync.Mutex // guards native handle across sampling, termination and reaping
	handle syscall.Handle
	pid    int
}

// startSampled starts the command and opens a handle to the process it created.
func startSampled(command *exec.Cmd) (*processSample, error) {
	if err := command.Start(); err != nil {
		return nil, err
	}
	access := uint32(syscall.PROCESS_QUERY_INFORMATION | syscall.PROCESS_TERMINATE | syscall.SYNCHRONIZE)
	handle, err := syscall.OpenProcess(access, false, uint32(command.Process.Pid))
	if err != nil {
		// the process is running but not controllable: terminate it through the os package rather than leaving
		// an ungoverned child behind
		killErr := command.Process.Kill()
		// This branch does not start the registry's normal wait goroutine.
		// Reap it here instead of leaving an unowned child or zombie behind.
		_, waitErr := command.Process.Wait()
		return nil, fmt.Errorf("opening the process handle failed: %w (kill: %v, reap: %v)",
			err, killErr, waitErr)
	}
	return &processSample{handle: handle, pid: command.Process.Pid}, nil
}

// sample reads the real CPU time and working set of the owned process.
func (p *processSample) sample() (int64, uint64, bool) {
	if p == nil {
		return 0, 0, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle == 0 {
		return 0, 0, false
	}
	var creation, exit, kernel, user syscall.Filetime
	result, _, _ := procGetProcessTimes.Call(uintptr(p.handle), uintptr(unsafe.Pointer(&creation)),
		uintptr(unsafe.Pointer(&exit)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if result == 0 {
		return 0, 0, false
	}
	kernelMillis := int64(kernel.HighDateTime)*4294967296 + int64(kernel.LowDateTime)
	userMillis := int64(user.HighDateTime)*4294967296 + int64(user.LowDateTime)
	cpuMillis := (kernelMillis + userMillis) / 10000

	counters := processMemoryCounters{}
	counters.cb = uint32(unsafe.Sizeof(counters))
	result, _, _ = procGetProcessMemoryInfo.Call(uintptr(p.handle), uintptr(unsafe.Pointer(&counters)),
		uintptr(counters.cb))
	if result == 0 {
		return cpuMillis, 0, true
	}
	return cpuMillis, uint64(counters.workingSetSize), true
}

// terminate offers the owned process a bounded window to exit on its own, then terminates it through its own
// handle (never through a pid lookup).
func (p *processSample) terminate(grace time.Duration, done <-chan struct{}) {
	if p == nil {
		return
	}
	// command.Wait is the sole OS reaper. It may finish during the grace
	// period; no parallel WaitForSingleObject/Wait or early handle close.
	if grace > 0 {
		select {
		case <-done:
			return
		case <-time.After(grace):
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != 0 {
		// Never close the native handle here: r.wait owns final release,
		// and capacity remains occupied until the OS confirms exit.
		_ = syscall.TerminateProcess(p.handle, 1)
	}
}

// close releases the handle without terminating anything.
func (p *processSample) close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle != 0 {
		_ = syscall.CloseHandle(p.handle)
		p.handle = 0
	}
}
