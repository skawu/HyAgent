//go:build !windows

package resourcegov

import (
	"os/exec"
	"time"
)

// processSample on a non-Windows host keeps the same control model (control by handle, never by pid) but does
// not claim CPU/working-set sampling: an unsampled resource is reported as Sampled=false rather than estimated.
type processSample struct {
	process *exec.Process
	pid     int
}

func startSampled(command *exec.Cmd) (*processSample, error) {
	if err := command.Start(); err != nil {
		return nil, err
	}
	return &processSample{process: command.Process, pid: command.Process.Pid}, nil
}

func (p *processSample) sample() (int64, uint64, bool) { return 0, 0, false }

func (p *processSample) terminate(grace time.Duration) {
	if p == nil || p.process == nil {
		return
	}
	if grace > 0 {
		done := make(chan struct{})
		go func() {
			_, _ = p.process.Wait()
			close(done)
		}()
		select {
		case <-done:
			return
		case <-time.After(grace):
		}
	}
	_ = p.process.Kill()
}

func (p *processSample) close() {}
