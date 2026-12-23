// HYDRA-UMC-TELEMETRY-COLLECTOR - collector/collector_run_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package collector

import (
	"context"
	"testing"
	"time"
)

func writtenCount(m *memorySink) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, b := range m.written {
		n += len(b)
	}
	return n
}

func TestRun_TickerFlushesWhileRunning(t *testing.T) {
	s := &memorySink{}
	c := New(10, s)
	if err := c.IngestWS(wsMessage("robot-1")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		c.Run(ctx, 5*time.Millisecond, 10)
		close(done)
	}()
	deadline := time.Now().Add(5 * time.Second)
	for writtenCount(s) == 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	if writtenCount(s) != 1 {
		t.Fatalf("the ticker did not flush: written=%d", writtenCount(s))
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func TestRun_CancelFlushesWhatIsLeftBeforeReturning(t *testing.T) {
	s := &memorySink{}
	c := New(10, s)
	for _, id := range []string{"robot-1", "robot-2", "robot-3"} {
		if err := c.IngestWS(wsMessage(id)); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// an interval far longer than the test: only the shutdown path can flush
	c.Run(ctx, time.Hour, 10)
	if writtenCount(s) != 3 {
		t.Fatalf("shutdown flush wrote %d samples, want 3", writtenCount(s))
	}
	if c.BufferLen() != 0 {
		t.Fatalf("BufferLen() = %d, want 0", c.BufferLen())
	}
}
