// HYDRA-UMC-TELEMETRY-COLLECTOR - api/ingest_limits_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/collector"
	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/telemetry"
)

type downSink struct{}

func (downSink) Write([]telemetry.Sample) error { return errors.New("connection refused") }

func TestAnOversizedOrUnstorableSampleIsRefusedAtTheDoor(t *testing.T) {
	s := New(collector.New(10, downSink{}))
	now := time.Now().UnixMilli()
	many := make([]string, 65)
	for i := range many {
		many[i] = fmt.Sprintf(`"f%d":1`, i)
	}
	bodies := map[string]string{
		"65 fields":          fmt.Sprintf(`{"sourceId":"r","kind":"k","timestamp":%d,"fields":{%s}}`, now, strings.Join(many, ",")),
		"a long kind":        fmt.Sprintf(`{"sourceId":"r","kind":"%s","timestamp":%d}`, strings.Repeat("k", 10000), now),
		"a long field name":  fmt.Sprintf(`{"sourceId":"r","kind":"k","timestamp":%d,"fields":{"%s":1}}`, now, strings.Repeat("f", 200)),
		"a sequence of 2^53": fmt.Sprintf(`{"sourceId":"r","kind":"k","timestamp":%d,"sequence":9007199254740992}`, now),
	}
	for name, body := range bodies {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/ingest/ws", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", name, w.Code)
		}
	}
}

func TestHealthSaysDegradedWhileTheSinkIsDown(t *testing.T) {
	c := collector.New(10, downSink{})
	s := NewWithOptions(c, Options{HealthOpen: true})
	health := func() string {
		r := httptest.NewRequest(http.MethodGet, "/health", nil)
		r.RemoteAddr = "127.0.0.1:1"
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("health: %d", w.Code)
		}
		return w.Body.String()
	}
	if !strings.Contains(health(), `"ok"`) {
		t.Fatal("not ok before any delivery")
	}
	if err := c.IngestSample(telemetry.Sample{SourceID: "r", Kind: "k", Timestamp: time.Now().UnixMilli()}); err != nil {
		t.Fatal(err)
	}
	c.FlushOnce(10)
	if !strings.Contains(health(), `"degraded"`) {
		t.Errorf("health still says ok with the sink down: %s", health())
	}
}
