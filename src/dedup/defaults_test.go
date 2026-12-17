// HYDRA-UMC-TELEMETRY-COLLECTOR - dedup/defaults_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package dedup

import (
	"path/filepath"
	"testing"
)

func TestNewUsesTheDefaultWindowForAWindowThatIsNotPositive(t *testing.T) {
	for _, window := range []int{-5, 0} {
		if got := New(window).window; got != defaultWindow {
			t.Errorf("New(%d) window = %d, want %d", window, got, defaultWindow)
		}
	}
	if got := New(8).window; got != 8 {
		t.Errorf("New(8) window = %d", got)
	}
}

func TestSetMaxSourcesKeepsAtLeastOneProducer(t *testing.T) {
	tracker := New(8)
	tracker.SetMaxSources(0)
	if tracker.maxSources != 1 {
		t.Fatalf("maxSources after SetMaxSources(0) = %d, want 1", tracker.maxSources)
	}
	tracker.SetMaxSources(40)
	if tracker.maxSources != 40 {
		t.Fatalf("maxSources = %d, want 40", tracker.maxSources)
	}
}

func TestSaveInAFolderThatDoesNotExistFails(t *testing.T) {
	tracker := New(8)
	if err := tracker.Save(filepath.Join(t.TempDir(), "no", "such", "folder", "state.json")); err == nil {
		t.Fatal("saving into a folder that does not exist must fail")
	}
}
