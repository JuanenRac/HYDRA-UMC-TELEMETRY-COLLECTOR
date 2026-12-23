// HYDRA-UMC-TELEMETRY-COLLECTOR - dedup/persist_branches_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
//
// Failure paths of Save and the branches of AllowThen that the happy-path tests leave out.
package dedup

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSave_FailsWhenTheDirectoryDoesNotExist(t *testing.T) {
	tr := New(8)
	tr.Allow("a", 1)
	if err := tr.Save(filepath.Join(t.TempDir(), "missing", "dedup.json")); err == nil {
		t.Fatal("Save into a missing directory must fail")
	}
}

func TestSave_FailsWhenThePathIsADirectoryAndLeavesNoTempFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "state.json")
	if err := os.Mkdir(target, 0o750); err != nil {
		t.Fatal(err)
	}
	tr := New(8)
	tr.Allow("a", 1)
	if err := tr.Save(target); err == nil {
		t.Fatal("renaming over a directory must fail")
	}
	left, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("temporary files left behind: %v", left)
	}
}

func TestSave_ReplacesAnEarlierFileWhole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	first := New(8)
	first.Allow("a", 1)
	if err := first.Save(path); err != nil {
		t.Fatal(err)
	}
	second := New(8)
	for seq := uint64(1); seq <= 5; seq++ {
		second.Allow("b", seq)
	}
	if err := second.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded := New(8)
	if n, err := loaded.Load(path); err != nil || n != 1 {
		t.Fatalf("Load = %d, %v, want 1 producer", n, err)
	}
	if loaded.Allow("b", 3) {
		t.Fatal("a sequence saved in the second file must be a duplicate after Load")
	}
	if !loaded.Allow("a", 1) {
		t.Fatal("the first file's producer must be gone: the second Save replaced it whole")
	}
}

func TestAllowThen_DuplicateDoesNotCallAccept(t *testing.T) {
	tr := New(8)
	calls := 0
	accept := func() error { calls++; return nil }
	if ok, err := tr.AllowThen("a", 1, accept); !ok || err != nil {
		t.Fatalf("first: allowed=%v err=%v", ok, err)
	}
	if ok, err := tr.AllowThen("a", 1, accept); ok || err != nil {
		t.Fatalf("repeat: allowed=%v err=%v, want false,nil", ok, err)
	}
	if calls != 1 {
		t.Fatalf("accept ran %d times, want 1", calls)
	}
}

func TestAllowThen_StaleSequenceBehindTheWindowIsRejected(t *testing.T) {
	tr := New(4)
	if ok, _ := tr.AllowThen("a", 100, func() error { return nil }); !ok {
		t.Fatal("100 must be accepted")
	}
	called := false
	ok, err := tr.AllowThen("a", 50, func() error { called = true; return nil })
	if ok || err != nil || called {
		t.Fatalf("stale replay: allowed=%v err=%v accept called=%v", ok, err, called)
	}
}

func TestAllowThen_AcceptErrorCommitsNothingSoARetrySucceeds(t *testing.T) {
	tr := New(8)
	boom := errors.New("buffer full")
	ok, err := tr.AllowThen("a", 7, func() error { return boom })
	if !ok || !errors.Is(err, boom) {
		t.Fatalf("allowed=%v err=%v, want true and the accept error", ok, err)
	}
	ok, err = tr.AllowThen("a", 7, func() error { return nil })
	if !ok || err != nil {
		t.Fatalf("retry: allowed=%v err=%v, want true,nil", ok, err)
	}
	if ok, _ := tr.AllowThen("a", 7, func() error { return nil }); ok {
		t.Fatal("after the retry committed, the same sequence is a duplicate")
	}
}
