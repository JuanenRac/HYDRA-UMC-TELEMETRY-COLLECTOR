// HYDRA-UMC-TELEMETRY-COLLECTOR - sink/gzip_bytes_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package sink

import (
	"bytes"
	"compress/gzip"
	"io"
	"math/rand"
	"testing"
)

func gunzip(t *testing.T, data []byte) []byte {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("not a gzip container: %v", err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestGzipBytes_RoundTripsFixedSeedPayloads(t *testing.T) {
	rng := rand.New(rand.NewSource(20261222))
	for _, size := range []int{0, 1, 7, 1024, 70000} {
		payload := make([]byte, size)
		for i := range payload {
			payload[i] = byte(rng.Intn(256))
		}
		packed, err := gzipBytes(payload)
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		if len(packed) < 2 || packed[0] != 0x1f || packed[1] != 0x8b {
			t.Fatalf("size %d: missing gzip magic", size)
		}
		if got := gunzip(t, packed); !bytes.Equal(got, payload) {
			t.Fatalf("size %d: round trip differs", size)
		}
	}
}

func TestGzipBytes_ShrinksRepetitiveText(t *testing.T) {
	payload := bytes.Repeat([]byte(`{"sourceId":"robot-1","kind":"motor_temp"}`), 200)
	packed, err := gzipBytes(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(packed) >= len(payload)/4 {
		t.Fatalf("packed %d of %d bytes: repetitive text should shrink well", len(packed), len(payload))
	}
}
