// =============================================================================
// HYDRA-UMC-TELEMETRY-COLLECTOR - src/sink/sink_edges_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0-or-later - see LICENSE
// =============================================================================

package sink

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/telemetry"
)

type failingWriter struct{ after int }

func (f *failingWriter) Write(p []byte) (int, error) {
	if f.after <= 0 {
		return 0, errors.New("disk full")
	}
	f.after--
	return len(p), nil
}

func samples(n int) []telemetry.Sample {
	out := make([]telemetry.Sample, n)
	for i := range out {
		out[i] = telemetry.Sample{SourceID: fmt.Sprintf("robot-%d", i), Kind: "motor_temp", Timestamp: int64(1000 + i), Fields: map[string]float64{"c": 40.5}}
	}
	return out
}

func TestTheConsoleSinkWritesOneJSONLinePerSample(t *testing.T) {
	var out bytes.Buffer
	if err := (ConsoleSink{W: &out}).Write(samples(3)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 || !strings.Contains(lines[1], `"sourceId":"robot-1"`) || !strings.Contains(lines[2], `"timestamp":1002`) {
		t.Fatalf("lines = %q", lines)
	}
}

func TestTheConsoleSinkWritesNothingForAnEmptyBatch(t *testing.T) {
	var out bytes.Buffer
	if err := (ConsoleSink{W: &out}).Write(nil); err != nil || out.Len() != 0 {
		t.Fatalf("out %q err %v", out.String(), err)
	}
}

func TestTheConsoleSinkReportsAWriterThatFailsAndStopsThere(t *testing.T) {
	w := &failingWriter{after: 1}
	err := (ConsoleSink{W: w}).Write(samples(3))
	if err == nil || !strings.Contains(err.Error(), "sink: write") || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("err = %v", err)
	}
}

func TestTheConsoleSinkRefusesASampleThatCannotBeWrittenAsJSON(t *testing.T) {
	// a NaN field cannot be encoded as JSON
	bad := []telemetry.Sample{{SourceID: "r", Kind: "k", Timestamp: 1, Fields: map[string]float64{"x": nanValue()}}}
	var out bytes.Buffer
	err := (ConsoleSink{W: &out}).Write(bad)
	if err == nil || !strings.Contains(err.Error(), "marshal sample") || out.Len() != 0 {
		t.Fatalf("err %v out %q", err, out.String())
	}
}

func nanValue() float64 {
	zero := 0.0
	return zero / zero
}

func TestAPartialWriteErrorSaysWhatWentWrongAndHowMuchWasWritten(t *testing.T) {
	cause := errors.New("the lake is down")
	err := fmt.Errorf("flush: %w", &PartialWriteError{Err: cause, Succeeded: 4})
	partial, ok := AsPartialWrite(err)
	if !ok || partial.Succeeded != 4 || partial.Error() != "the lake is down" || !errors.Is(err, cause) {
		t.Fatalf("partial %+v ok %v", partial, ok)
	}
}

func TestAPlainErrorIsNotAPartialWrite(t *testing.T) {
	for _, err := range []error{nil, errors.New("plain"), fmt.Errorf("wrapped: %w", io.EOF)} {
		if partial, ok := AsPartialWrite(err); ok || partial != nil {
			t.Fatalf("%v is not a partial write", err)
		}
	}
}

func TestGzipBytesRoundTripsWhateverIsGivenIncludingNothing(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("x"), bytes.Repeat([]byte("telemetry "), 5000)} {
		packed, err := gzipBytes(data)
		if err != nil {
			t.Fatal(err)
		}
		zr, err := gzip.NewReader(bytes.NewReader(packed))
		if err != nil {
			t.Fatal(err)
		}
		back, err := io.ReadAll(zr)
		if err != nil || !bytes.Equal(back, data) {
			t.Fatalf("round trip of %d bytes: got %d, err %v", len(data), len(back), err)
		}
	}
}
