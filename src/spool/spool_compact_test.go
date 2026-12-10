// HYDRA-UMC-TELEMETRY-COLLECTOR - spool/spool_compact_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
//
// A spool under constant traffic stays small, and a restart does not send again what was delivered.
package spool

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/telemetry"
)

// a time the validation of a sample finds plausible, in milliseconds
const firstStamp = int64(1_700_000_000_000)

func numbered(i int) telemetry.Sample {
	return telemetry.Sample{SourceID: "s", Kind: "k", Timestamp: firstStamp + int64(i), Fields: map[string]float64{"v": float64(i)}}
}

func TestSpool_ConstantTrafficDoesNotGrowTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spool.jsonl")
	f, err := Open(path, 8*1024)
	if err != nil {
		t.Fatal(err)
	}
	next, expected := 0, 0
	// two samples come in for every one that is first delivered, then they leave one by one: the spool is never empty
	if err := f.Append([]telemetry.Sample{numbered(next), numbered(next + 1)}); err != nil {
		t.Fatal(err)
	}
	next += 2
	for round := 0; round < 2000; round++ {
		if err := f.Append([]telemetry.Sample{numbered(next)}); err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
		next++
		entries, err := f.Next(1)
		if err != nil || len(entries) != 1 {
			t.Fatalf("round %d: %v %v", round, entries, err)
		}
		if entries[0].Sample.Timestamp != firstStamp+int64(expected) {
			t.Fatalf("round %d: got sample %d, wanted %d", round, entries[0].Sample.Timestamp-firstStamp, expected)
		}
		expected++
		f.Ack(entries[0].End)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() > 8*1024 {
		t.Errorf("the file holds %d bytes after 2000 rounds with 2 samples waiting", info.Size())
	}
	if f.Pending() != 2 {
		t.Errorf("pending %d, wanted 2", f.Pending())
	}
}

func TestSpool_ARestartDoesNotSendAgainWhatWasDelivered(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spool.jsonl")
	f, err := Open(path, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Append([]telemetry.Sample{numbered(0), numbered(1), numbered(2)}); err != nil {
		t.Fatal(err)
	}
	entries, err := f.Next(1)
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	f.Ack(entries[0].End)

	again, err := Open(path, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if again.Pending() != 2 {
		t.Fatalf("pending %d after the restart, wanted 2", again.Pending())
	}
	left, err := again.Next(10)
	if err != nil || len(left) != 2 || left[0].Sample.Timestamp != firstStamp+1 {
		t.Fatal(left, err)
	}
}

func TestSpool_AnOffsetThatDoesNotFitTheFileReplaysEverything(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spool.jsonl")
	f, err := Open(path, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Append([]telemetry.Sample{numbered(0), numbered(1)}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"7", "-3", "999999", "nonsense", ""} {
		if err := os.WriteFile(path+".offset", []byte(bad), 0o640); err != nil {
			t.Fatal(err)
		}
		again, err := Open(path, 1<<20)
		if err != nil {
			t.Fatal(err)
		}
		if again.Pending() != 2 {
			t.Errorf("offset %q: pending %d, wanted 2", bad, again.Pending())
		}
	}
}
