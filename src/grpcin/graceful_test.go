// HYDRA-UMC-TELEMETRY-COLLECTOR - grpcin/graceful_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package grpcin

import (
	"net"
	"testing"
	"time"
)

func TestGracefulStopEndsAServerThatHasNoCallsInFlight(t *testing.T) {
	srv, addr, _ := start(t, Options{})
	// Serve runs in its own goroutine. A stop that arrives before it has taken the listener returns at once and Serve closes the
	// listener later, so one finished call comes first: its answer shows that the server is serving, and nothing is left in flight.
	if _, err := dial(t, addr, nil).Push(ctx(t), good(0)); err != nil {
		t.Fatalf("Push before the stop: %v", err)
	}
	done := make(chan struct{})
	go func() {
		srv.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("GracefulStop did not return")
	}
	if conn, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
		_ = conn.Close()
		t.Fatal("the listener is still open after GracefulStop")
	}
}
