// HYDRA-UMC-TELEMETRY-COLLECTOR - anomaly/stats_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package anomaly

import "testing"

func TestStatsOfAPublisherThatHasDoneNothing(t *testing.T) {
	p := New(Options{})
	answer, ok := p.Stats()["anomaly"].(map[string]any)
	if !ok {
		t.Fatalf("Stats has no anomaly section: %v", p.Stats())
	}
	if answer["queued"] != 0 || answer["series"] != 0 {
		t.Fatalf("a new publisher has nothing queued or followed: %v", answer)
	}
	if counters, ok := answer["counters"].(Counters); !ok || counters != (Counters{}) {
		t.Fatalf("the counters of a new publisher must be zero: %v", answer["counters"])
	}
}

func TestNewAppliesTheDefaultsOfTheLimits(t *testing.T) {
	p := New(Options{URL: "http://127.0.0.1:1///"})
	if cap(p.queue) != 64 || p.opts.MaxSeries != 64 || p.opts.Timeout.Seconds() != 5 || p.opts.Client == nil {
		t.Fatalf("defaults = queue %d, series %d, timeout %v", cap(p.queue), p.opts.MaxSeries, p.opts.Timeout)
	}
	if p.opts.URL != "http://127.0.0.1:1" {
		t.Fatalf("the trailing slashes of the URL must go: %q", p.opts.URL)
	}
}
