// HYDRA-UMC-TELEMETRY-COLLECTOR - spool/spool_durability_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package spool

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/telemetry"
)

func kept(stamp int64) telemetry.Sample {
	return telemetry.Sample{SourceID: "r", Kind: "k", Timestamp: stamp, Fields: map[string]float64{"v": 1}}
}

func TestSamplesOnDiskSurviveAClockThatStartsBehind(t *testing.T) {
	f, err := Open(filepath.Join(t.TempDir(), "spool"), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	// what was kept looks an hour ahead of a machine that has not got the time yet
	ahead := time.Now().Add(time.Hour).UnixMilli()
	if err := f.Append([]telemetry.Sample{kept(ahead), kept(ahead + 1), kept(ahead + 2)}); err != nil {
		t.Fatal(err)
	}
	entries, err := f.Next(10)
	if err != nil || len(entries) != 3 {
		t.Fatalf("got %d of 3 samples (%v)", len(entries), err)
	}
	if f.Damaged() != 0 {
		t.Errorf("%d lines counted as damaged", f.Damaged())
	}
}

func TestADamagedLineIsCountedOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spool")
	if err := os.WriteFile(path, []byte("not a sample\n"+`{"sourceId":"r","kind":"k","timestamp":1700000000000}`+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	f, err := Open(path, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if entries, err := f.Next(10); err != nil || len(entries) != 1 {
			t.Fatalf("read %d: %d entries, %v", i, len(entries), err)
		}
	}
	if f.Damaged() != 1 {
		t.Errorf("Damaged() = %d, want 1", f.Damaged())
	}
}

func TestAnAppendIsOnTheDiskBeforeItIsCounted(t *testing.T) {
	real := syncFile
	defer func() { syncFile = real }()
	synced := 0
	f, err := Open(filepath.Join(t.TempDir(), "spool"), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	syncFile = func(file *os.File) error {
		if f.pending != 0 {
			t.Errorf("counted %d samples before they were on the disk", f.pending)
		}
		synced++
		return real(file)
	}
	if err := f.Append([]telemetry.Sample{kept(time.Now().UnixMilli())}); err != nil {
		t.Fatal(err)
	}
	if synced != 1 {
		t.Errorf("synced %d times, want once", synced)
	}
}

func TestASpoolThatCannotBeWrittenIsRefusedAtTheStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "spool")
	if err := os.WriteFile(path, nil, 0o440); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o440); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(path, 0o640) }()
	if probe, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0o440); err == nil {
		probe.Close()
		t.Skip("this user writes whatever the permissions say")
	}
	if _, err := Open(path, 1<<20); err == nil {
		t.Fatal("a read-only spool was accepted; every outage would then be lost in silence")
	}
}
