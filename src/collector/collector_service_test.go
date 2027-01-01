// HYDRA-UMC-TELEMETRY-COLLECTOR - collector/collector_service_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package collector

// One producer, a stop or a restart must not take the service away from the others: what is tested here is the
// delivery loop around a sample the sink refuses, a shutdown with more than one batch waiting, a producer that
// restarts early, what the log and the counters say when the sink is down, and a late sample of a closed bucket.

import (
	"bytes"
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/downsample"
	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/sink"
	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/telemetry"
)

// pickyLake refuses every sample of one source, writes in order and remembers what it took.
type pickyLake struct {
	mu   sync.Mutex
	got  []telemetry.Sample
	down error
}

func (l *pickyLake) Write(batch []telemetry.Sample) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.down != nil {
		return l.down
	}
	for i, s := range batch {
		if s.SourceID == "bad" {
			return &sink.InvalidDataError{Sample: s, Index: i, Status: 400, Body: "no"}
		}
		l.got = append(l.got, s)
	}
	return nil
}

func (l *pickyLake) count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.got)
}

func sample(source string, sequence uint64, stamp int64) telemetry.Sample {
	return telemetry.Sample{SourceID: source, Kind: "k", Timestamp: stamp, Fields: map[string]float64{"v": 1}, Sequence: sequence}
}

func TestOneRejectedProducerDoesNotFillTheBuffer(t *testing.T) {
	lake := &pickyLake{}
	c := New(100, lake)
	now := time.Now().UnixMilli()
	// every other sample is refused: one discarded per turn would leave the good ones waiting for fifty turns
	for i := 0; i < 50; i++ {
		if err := c.IngestSample(sample("bad", 0, now)); err != nil {
			t.Fatal(err)
		}
		if err := c.IngestSample(sample("good", 0, now)); err != nil {
			t.Fatal(err)
		}
	}
	if sent := c.FlushOnce(100); sent != 50 {
		t.Errorf("one turn delivered %d good samples, want all 50", sent)
	}
	if c.BufferLen() != 0 {
		t.Errorf("%d samples still wait after one turn", c.BufferLen())
	}
	if c.Stats().DeliveryFailing {
		t.Error("a refused sample must not mark the sink as down")
	}
}

func TestStoppingDeliversEverythingAccepted(t *testing.T) {
	lake := &pickyLake{}
	c := New(3000, lake)
	now := time.Now().UnixMilli()
	for i := 0; i < 2000; i++ {
		if err := c.IngestSample(sample("robot", 0, now)); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c.Run(ctx, time.Hour, 500)
	if lake.count() != 2000 {
		t.Errorf("delivered %d of the 2000 accepted samples before stopping", lake.count())
	}
}

func TestAProducerThatRestartsEarlyIsNotTakenForARepeat(t *testing.T) {
	c := New(1000, &pickyLake{})
	first := time.Now().UnixMilli() - 10_000
	for i := uint64(1); i <= 100; i++ {
		if err := c.IngestSample(sample("server", i, first+int64(i))); err != nil {
			t.Fatalf("first run, sequence %d: %v", i, err)
		}
	}
	// an exact resend is still a duplicate
	if err := c.IngestSample(sample("server", 7, first+7)); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("a resend must stay a duplicate, got %v", err)
	}
	for i := uint64(1); i <= 100; i++ {
		if err := c.IngestSample(sample("server", i, first+5_000+int64(i))); err != nil {
			t.Fatalf("second run, sequence %d: %v", i, err)
		}
	}
}

func TestAFailingSinkIsWrittenToTheLogOnceAndShownInTheCounters(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	lake := &pickyLake{down: errors.New("datalake returned HTTP 401: no token")}
	c := New(10, lake)
	if err := c.IngestSample(sample("robot", 0, time.Now().UnixMilli())); err != nil {
		t.Fatal(err)
	}
	c.FlushOnce(10)
	c.FlushOnce(10)
	c.FlushOnce(10)
	if n := strings.Count(out.String(), "HTTP 401"); n != 1 {
		t.Errorf("the failure was written %d times, want once:\n%s", n, out.String())
	}
	stats := c.Stats()
	if !stats.DeliveryFailing || !strings.Contains(stats.LastFlushError, "401") || stats.LastFlushErrorAtMs == 0 {
		t.Errorf("stats do not say what failed: %+v", stats)
	}
	lake.mu.Lock()
	lake.down = nil
	lake.mu.Unlock()
	c.FlushOnce(10)
	if c.Stats().DeliveryFailing || !strings.Contains(out.String(), "works again") {
		t.Errorf("the recovery was not reported:\n%s", out.String())
	}
}

func TestALateSampleNeverReplacesAStoredAverage(t *testing.T) {
	lake := &pickyLake{}
	c := New(100, lake)
	c.SetDownsample(map[string]downsample.Rule{"k": {IntervalMs: 1000, Function: downsample.Mean}})
	base := time.Now().UnixMilli()/1000*1000 - 10_000
	for _, stamp := range []int64{base, base + 100, base + 1000, base + 200} {
		if err := c.IngestSample(sample("m", 0, stamp)); err != nil {
			t.Fatal(err)
		}
	}
	c.FlushOnce(100)
	identities := map[[2]uint64]bool{}
	for _, s := range lake.got {
		id := [2]uint64{uint64(s.Timestamp), s.Sequence}
		if identities[id] {
			t.Fatalf("two buckets with the same identity (%d, %d): the later one would replace the first", s.Timestamp, s.Sequence)
		}
		identities[id] = true
		if s.Sequence == 0 || s.Sequence > telemetry.MaxSequence {
			t.Fatalf("sequence %d of a bucket cannot identify it in the datalake", s.Sequence)
		}
	}
	if len(lake.got) != 2 {
		t.Fatalf("delivered %d buckets, want the closed one and the late one", len(lake.got))
	}
}
