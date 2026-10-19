package main

import (
	"testing"
	"time"
)

type controlledServer struct {
	gracefulEntered chan struct{}
	stopped         chan struct{}
	release         chan struct{}
}

func (s *controlledServer) GracefulStop() {
	close(s.gracefulEntered)
	<-s.release
}

func (s *controlledServer) Stop() { close(s.stopped) }

// TestStopServingDoesNotWaitForeverForAStreamingClient pins the shutdown bound:
// GracefulStop waits for every open call, and a WatchStatus stream can hold it
// indefinitely, which would keep the runtime alive after its last viewer left.
func TestStopServingDoesNotWaitForeverForAStreamingClient(t *testing.T) {
	server := &controlledServer{
		gracefulEntered: make(chan struct{}),
		stopped:         make(chan struct{}),
		release:         make(chan struct{}),
	}
	started := time.Now()
	graceful := stopServing(server, 50*time.Millisecond)
	elapsed := time.Since(started)
	if graceful {
		t.Fatal("a blocked GracefulStop cannot be reported as graceful")
	}
	select {
	case <-server.stopped:
	case <-time.After(time.Second):
		t.Fatal("the transport must be closed after the grace period")
	}
	if elapsed < 50*time.Millisecond {
		t.Fatalf("the grace period must be honoured before a hard close, took %s", elapsed)
	}
	close(server.release)
}

// TestStopServingReturnsWhenCallsFinish keeps the ordinary path single-sourced:
// a graceful stop that completes must not also hard-close the transport.
func TestStopServingReturnsWhenCallsFinish(t *testing.T) {
	server := &controlledServer{
		gracefulEntered: make(chan struct{}),
		stopped:         make(chan struct{}),
		release:         make(chan struct{}),
	}
	close(server.release)
	if !stopServing(server, time.Second) {
		t.Fatal("a graceful stop that completed must be reported as graceful")
	}
	<-server.gracefulEntered
	select {
	case <-server.stopped:
		t.Fatal("a completed graceful stop must not hard-close the transport")
	default:
	}
}
