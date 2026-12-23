// HYDRA-UMC-TELEMETRY-COLLECTOR - api/stats_branches_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
//
// Branches of GET /stats and of the token segment decoder that the happy-path tests leave out.
package api

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/JuanenRac/HYDRA-UMC-TELEMETRY-COLLECTOR/collector"
)

func TestHandleStats_RejectsNonGet(t *testing.T) {
	s := New(collector.New(4, &memorySink{}))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/stats", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "GET" {
		t.Fatalf("Allow = %q, want GET", got)
	}
}

func TestHandleStats_MetricsTokenGuardsTheRoute(t *testing.T) {
	s := NewWithOptions(collector.New(4, &memorySink{}), Options{MetricsToken: "scrape-secret"})

	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stats", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("without a token: status = %d, want 401", rec.Code)
	}
	if rec.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("WWW-Authenticate = %q, want Bearer", rec.Header().Get("WWW-Authenticate"))
	}

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	req.Header.Set("Authorization", "Bearer scrape-secret")
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("with the token: status = %d, want 200", rec.Code)
	}
}

func TestHandleStats_ExtraStatsAddsKeysButNeverOverridesOwn(t *testing.T) {
	opts := Options{ExtraStats: func() map[string]any {
		return map[string]any{"mqtt": "connected", "ingested": 999}
	}}
	s := NewWithOptions(collector.New(4, &memorySink{}), opts)
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stats", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var answer map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if answer["mqtt"] != "connected" {
		t.Fatalf("mqtt = %v, want the extra key", answer["mqtt"])
	}
	if answer["ingested"].(float64) != 0 {
		t.Fatalf("ingested = %v, an extra key must not replace a real counter", answer["ingested"])
	}
	for _, key := range []string{"bufferCap", "aggregateBacklog", "producers", "inFlight"} {
		if _, ok := answer[key]; !ok {
			t.Fatalf("missing key %q in /stats", key)
		}
	}
}

func TestDecodeTokenPart_Table(t *testing.T) {
	enc := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	cases := []struct {
		name    string
		segment string
		wantErr bool
	}{
		{"object", enc(`{"sub":"ana"}`), false},
		{"object with stripped padding", enc(`{"sub":"ana"}`) + "==", false},
		{"not base64", "!!not*base64!!", true},
		{"not json", enc(`plain text`), true},
		{"json null", enc(`null`), true},
		{"json array", enc(`[1,2]`), true},
		{"empty", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeTokenPart(tc.segment)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("got %v, want an error", got)
				}
				if err != errMalformedToken {
					t.Fatalf("err = %v, want errMalformedToken", err)
				}
				return
			}
			if err != nil || got["sub"] != "ana" {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}
