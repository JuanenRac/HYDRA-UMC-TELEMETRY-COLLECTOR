// HYDRA-UMC-TELEMETRY-COLLECTOR - collector/buffercap_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package collector

import (
	"testing"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/downsample"
)

func TestBufferCapIsWhatTheCollectorWasBuiltWith(t *testing.T) {
	c := New(25, &memorySink{})
	if c.BufferCap() != 25 || c.BufferLen() != 0 {
		t.Fatalf("BufferCap %d, BufferLen %d", c.BufferCap(), c.BufferLen())
	}
}

func TestSetDownsampleWithNoRulesSwitchesItOff(t *testing.T) {
	c := New(10, &memorySink{})
	c.SetDownsample(map[string]downsample.Rule{"motor_temp": {IntervalMs: 1000}})
	if !c.agg.Handles("motor_temp") {
		t.Fatal("a kind with a rule must be downsampled")
	}
	c.SetDownsample(nil)
	if c.agg.Handles("motor_temp") {
		t.Fatal("no rules must switch the downsampling off")
	}
	c.SetDownsample(map[string]downsample.Rule{"motor_temp": {IntervalMs: 1000}})
	c.SetDownsample(map[string]downsample.Rule{})
	if c.agg != nil {
		t.Fatal("an empty list of rules must switch the downsampling off")
	}
}
