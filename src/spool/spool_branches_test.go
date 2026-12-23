// HYDRA-UMC-TELEMETRY-COLLECTOR - spool/spool_branches_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
//
// Failure paths of saveOffset and compactLocked, driven on a hand-built File so each branch is hit exactly.
package spool

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveOffset_WritesAndReplacesWhole(t *testing.T) {
	f := &File{path: filepath.Join(t.TempDir(), "s.ndjson")}
	if err := f.saveOffset(12); err != nil {
		t.Fatal(err)
	}
	if err := f.saveOffset(34); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(f.path + ".offset")
	if err != nil || string(raw) != "34\n" {
		t.Fatalf("offset file = %q, %v", raw, err)
	}
	if _, err := os.Stat(f.path + ".offset.tmp"); !os.IsNotExist(err) {
		t.Fatalf("the temporary offset file must not survive: %v", err)
	}
}

func TestSaveOffset_FailsWhenTheDirectoryIsMissing(t *testing.T) {
	f := &File{path: filepath.Join(t.TempDir(), "missing", "s.ndjson")}
	if err := f.saveOffset(1); err == nil {
		t.Fatal("writing into a missing directory must fail")
	}
}

func TestSaveOffset_FailsWhenTheTargetIsADirectory(t *testing.T) {
	f := &File{path: filepath.Join(t.TempDir(), "s.ndjson")}
	if err := os.Mkdir(f.path+".offset", 0o750); err != nil {
		t.Fatal(err)
	}
	if err := f.saveOffset(1); err == nil {
		t.Fatal("renaming over a directory must fail")
	}
}

func TestCompactLocked_KeepsOnlyTheUnreadTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.ndjson")
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	f := &File{path: path, maxBytes: 1 << 20, size: 6, read: 2, pending: 2}
	if !f.compactLocked() {
		t.Fatal("compaction must succeed")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "b\nc\n" {
		t.Fatalf("file = %q, %v", data, err)
	}
	if f.size != 4 || f.read != 0 || f.base != 2 {
		t.Fatalf("size=%d read=%d base=%d, want 4 0 2", f.size, f.read, f.base)
	}
	raw, err := os.ReadFile(path + ".offset")
	if err != nil || string(raw) != "0\n" {
		t.Fatalf("offset file = %q, %v", raw, err)
	}
}

func TestCompactLocked_FalseWhenTheFileIsGone(t *testing.T) {
	f := &File{path: filepath.Join(t.TempDir(), "gone.ndjson"), size: 6, read: 2}
	if f.compactLocked() {
		t.Fatal("a missing file cannot be compacted")
	}
	if f.size != 6 || f.read != 2 {
		t.Fatalf("state changed on failure: size=%d read=%d", f.size, f.read)
	}
}

func TestCompactLocked_FalseWhenTheFileIsShorterThanTheBookkeeping(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.ndjson")
	if err := os.WriteFile(path, []byte("a\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	f := &File{path: path, size: 6, read: 2}
	if f.compactLocked() {
		t.Fatal("a file shorter than size must not be rewritten")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "a\n" {
		t.Fatalf("file changed: %q", data)
	}
}

func TestCompactLocked_FalseAndUntouchedWhenTheTempCannotBeWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.ndjson")
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path+".compact", 0o750); err != nil {
		t.Fatal(err)
	}
	f := &File{path: path, size: 6, read: 2, pending: 2}
	if f.compactLocked() {
		t.Fatal("a blocked temporary file must make compaction fail")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "a\nb\nc\n" || f.size != 6 || f.read != 2 || f.base != 0 {
		t.Fatalf("state changed on failure: %q size=%d read=%d base=%d", data, f.size, f.read, f.base)
	}
}

func TestCompactLocked_FalseWhenTheOffsetCannotBeSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.ndjson")
	if err := os.WriteFile(path, []byte("a\nb\nc\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path+".offset", 0o750); err != nil {
		t.Fatal(err)
	}
	f := &File{path: path, size: 6, read: 2, pending: 2}
	if f.compactLocked() {
		t.Fatal("a blocked offset file must make compaction fail")
	}
	if _, err := os.Stat(path + ".compact"); !os.IsNotExist(err) {
		t.Fatalf("the temporary compact file must be removed: %v", err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "a\nb\nc\n" {
		t.Fatalf("file changed: %q", data)
	}
}
