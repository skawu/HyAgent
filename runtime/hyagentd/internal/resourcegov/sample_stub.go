//go:build !windows

package resourcegov

import (
	"os"
	"os/exec"
	"time"
)

// processSample on a non-Windows host keeps the same control model (control by handle, never by pid) but does
// not claim CPU/working-set sampling: an unsampled resource is reported as Sampled=false rather than estimated.
type processSample struct {
	process *os.Process
	pid     int
}

func startSampled(command *exec.Cmd) (*processSample, error) {
	if err := command.Start(); err != nil {
		return nil, err
	}
	return &processSample{process: command.Process, pid: command.Process.Pid}, nil
}

func (p *processSample) sample() (int64, uint64, bool) { return 0, 0, false }

func (p *processSample) terminate(grace time.Duration, done <-chan struct{}) {
	if p == nil || p.process == nil {
		return
	}
	// command.Wait in the registry is the ONLY OS reaper. Calling os.Process.Wait
	// from this helper creates two competing waiters and can lose the true exit
	// status or falsely report a child as reaped.
	if grace > 0 {
		select {
		case <-done:
			return
		case <-time.After(grace):
		}
	}
	_ = p.process.Kill()
}

func (p *processSample) close() {}
