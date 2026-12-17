// HYDRA-UMC-TELEMETRY-COLLECTOR - buffer/capacity_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package buffer

import "testing"

func TestNewNeverMakesABufferThatCannotHoldOneSample(t *testing.T) {
	for _, capacity := range []int{-10, -1, 0} {
		if got := New(capacity).Cap(); got != 1 {
			t.Errorf("New(%d).Cap() = %d, want 1", capacity, got)
		}
	}
	if got := New(5).Cap(); got != 5 {
		t.Errorf("New(5).Cap() = %d, want 5", got)
	}
}
