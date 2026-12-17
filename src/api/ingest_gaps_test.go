// HYDRA-UMC-TELEMETRY-COLLECTOR - api/ingest_gaps_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package api

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/collector"
	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/telemetry"
)

func gapRequest(s *Server, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestIngestCAN_RefusesWhatIsNotAValidFrame(t *testing.T) {
	s := New(collector.New(10, &memorySink{}))
	if rec := gapRequest(s, http.MethodGet, "/ingest/can", ""); rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "POST" {
		t.Errorf("GET /ingest/can = %d, Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
	if rec := gapRequest(s, http.MethodPost, "/ingest/can", "{not json"); rec.Code != http.StatusBadRequest {
		t.Errorf("a body that is not JSON = %d, want 400", rec.Code)
	}
	if rec := gapRequest(s, http.MethodPost, "/ingest/can", `{"arbitrationId":1,"data":""}`); rec.Code != http.StatusBadRequest {
		t.Errorf("a frame with no data = %d, want 400", rec.Code)
	}
}

func TestIngestCAN_NeedsTheTokenAndHonoursTheBodyCap(t *testing.T) {
	s := NewWithOptions(collector.New(10, &memorySink{}), Options{Token: "a-token-of-more-than-sixteen-characters", MaxBodyBytes: 32})
	rec := gapRequest(s, http.MethodPost, "/ingest/can", `{"arbitrationId":1}`)
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Errorf("no token = %d, WWW-Authenticate %q", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
	req := httptest.NewRequest(http.MethodPost, "/ingest/can", strings.NewReader(`{"arbitrationId":1,"data":"`+strings.Repeat("A", 200)+`"}`))
	req.Header.Set("Authorization", "Bearer a-token-of-more-than-sixteen-characters")
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("a body over the cap = %d, want 413", rec.Code)
	}
}

func TestStats_OnlyGETAndTheMetricsToken(t *testing.T) {
	s := NewWithOptions(collector.New(10, &memorySink{}), Options{MetricsToken: "a-metrics-token-of-enough-length"})
	if rec := gapRequest(s, http.MethodPost, "/stats", ""); rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET" {
		t.Errorf("POST /stats = %d, Allow %q", rec.Code, rec.Header().Get("Allow"))
	}
	if rec := gapRequest(s, http.MethodGet, "/stats", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /stats without the token = %d, want 401", rec.Code)
	}
}

func TestIsLoopbackReadsEveryShapeOfAddress(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1:5000": true,
		"127.0.0.1":      true,
		"[::1]:5000":     true,
		"::1":            true,
		"[fe80::1%lo]:1": false,
		"10.0.0.7:5000":  false,
		"example.org:80": false,
		"":               false,
	}
	for address, want := range cases {
		if got := isLoopback(address); got != want {
			t.Errorf("isLoopback(%q) = %v, want %v", address, got, want)
		}
	}
}

func TestIngestCAN_AFullBufferIsA503AndAFrameThatFitsIsBuffered(t *testing.T) {
	s := New(collector.New(1, &memorySink{}))
	frame, err := telemetry.EncodeCANFrame("motor_temp", 20)
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"arbitrationId":7,"data":"%s"}`, base64.StdEncoding.EncodeToString(frame[:]))
	if rec := gapRequest(s, http.MethodPost, "/ingest/can", body); rec.Code != http.StatusAccepted {
		t.Fatalf("the first frame = %d %s, want 202", rec.Code, rec.Body.String())
	}
	if rec := gapRequest(s, http.MethodPost, "/ingest/can", body); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("a frame for a full buffer = %d %s, want 503", rec.Code, rec.Body.String())
	}
}
