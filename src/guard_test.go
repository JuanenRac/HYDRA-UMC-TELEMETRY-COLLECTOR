// =============================================================================
// HYDRA-UMC-TELEMETRY-COLLECTOR - src/guard_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
// =============================================================================
package main

import (
	"strings"
	"testing"
	"time"
)

func TestIsLoopbackAddr(t *testing.T) {
	cases := map[string]bool{
		"127.0.0.1:8092": true,
		"127.0.0.1":      true,
		"[::1]:8092":     true,
		"localhost:8092": true,
		"LOCALHOST:8092": true,
		"0.0.0.0:8092":   false,
		":8092":          false,
		"[::]:8092":      false,
		"192.168.0.5:80": false,
		"example.com:80": false,
		"":               false,
	}
	for addr, want := range cases {
		if got := isLoopbackAddr(addr); got != want {
			t.Errorf("isLoopbackAddr(%q) = %v, want %v", addr, got, want)
		}
	}
}

func TestStartupProblem(t *testing.T) {
	long := strings.Repeat("a", 16)
	cases := []struct {
		name           string
		addr, token    string
		allowAnonymous bool
		wantProblem    bool
	}{
		{"loopback without token is the default", "127.0.0.1:8092", "", false, false},
		{"network without token is refused", "0.0.0.0:8092", "", false, true},
		{"network with a token is fine", "0.0.0.0:8092", long, false, false},
		{"network anonymous only when asked", "0.0.0.0:8092", "", true, false},
		{"a short token is refused even on loopback", "127.0.0.1:8092", "short", false, true},
		{"a bare port listens everywhere", ":8092", "", false, true},
	}
	for _, c := range cases {
		got := startupProblem(c.addr, c.token, c.allowAnonymous)
		if (got != "") != c.wantProblem {
			t.Errorf("%s: startupProblem = %q, wantProblem %v", c.name, got, c.wantProblem)
		}
	}
}

func TestFlagProblem(t *testing.T) {
	if p := flagProblem(10000, 500, 2*time.Second); p != "" {
		t.Fatalf("the defaults are fine, got %q", p)
	}
	for _, c := range []struct {
		name          string
		buf, batch    int
		interval      time.Duration
		wantSubstring string
	}{
		{"zero buffer", 0, 500, time.Second, "-buffer"},
		{"negative batch", 10, -1, time.Second, "-batch-size"},
		{"zero batch", 10, 0, time.Second, "-batch-size"},
		{"zero interval", 10, 10, 0, "-flush-interval"},
		{"negative interval", 10, 10, -time.Second, "-flush-interval"},
	} {
		if p := flagProblem(c.buf, c.batch, c.interval); !strings.Contains(p, c.wantSubstring) {
			t.Errorf("%s: got %q, want it to name %s", c.name, p, c.wantSubstring)
		}
	}
}

func TestParseStatusesAcceptsOnlyClientErrors(t *testing.T) {
	got, problem := parseStatuses("401, 403,404")
	if problem != "" || len(got) != 3 || !got[401] || !got[403] || !got[404] {
		t.Fatalf("parseStatuses = %v %q", got, problem)
	}
	if got, problem := parseStatuses(""); got != nil || problem != "" {
		t.Fatalf("an empty list keeps the default: %v %q", got, problem)
	}
	for _, bad := range []string{"200", "503", "abc", "401,,404", "399"} {
		if _, problem := parseStatuses(bad); problem == "" {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestParsePriorityReadsKindLevelPairs(t *testing.T) {
	got, problem := parsePriority("fault=9, motor_temp=5")
	if problem != "" || got["fault"] != 9 || got["motor_temp"] != 5 {
		t.Fatalf("parsePriority = %v %q", got, problem)
	}
	for _, bad := range []string{"fault", "=3", "fault=x"} {
		if _, problem := parsePriority(bad); problem == "" {
			t.Errorf("%q must be refused", bad)
		}
	}
}

func TestMetricsTokenNeedsTheSameMinimumLengthAsTheIngestToken(t *testing.T) {
	if metricsTokenProblem("short") == "" || metricsTokenProblem("") != "" || metricsTokenProblem("0123456789abcdef") != "" {
		t.Fatal("metricsTokenProblem does not follow the minimum length")
	}
}

func TestMqttProblemRefusesPlaintextCredentialsToAnotherMachine(t *testing.T) {
	cases := []struct {
		url   string
		plain bool
		bad   bool
	}{
		{"", false, false},
		{"tcp://127.0.0.1:1883", false, false},
		{"tcp://localhost:1883", false, false},
		{"tcp://[::1]:1883", false, false},
		{"tls://broker.example:8883", false, false},
		{"tcp://192.168.0.180:1883", false, true},
		{"tcp://192.168.0.180:1883", true, false},
		{"http://127.0.0.1", false, true},
		{"127.0.0.1:1883", false, true},
	}
	for _, c := range cases {
		if got := mqttProblem(c.url, "user", c.plain) != ""; got != c.bad {
			t.Errorf("mqttProblem(%q, plain=%v) refused = %v, want %v", c.url, c.plain, got, c.bad)
		}
	}
}

func TestDatalakeProblemRefusesAPlainTokenToAnotherMachine(t *testing.T) {
	cases := []struct {
		name         string
		url, token   string
		plain, wants bool
	}{
		{"no datalake", "", "a-token-of-16-chars", false, false},
		{"no token", "http://10.0.0.5:8095", "", false, false},
		{"loopback", "http://127.0.0.1:8095", "a-token-of-16-chars", false, false},
		{"localhost", "http://localhost:8095", "a-token-of-16-chars", false, false},
		{"ipv6 loopback", "http://[::1]:8095", "a-token-of-16-chars", false, false},
		{"https", "https://10.0.0.5:8095", "a-token-of-16-chars", false, false},
		{"another machine over http", "http://10.0.0.5:8095", "a-token-of-16-chars", false, true},
		{"a name that only starts with 127.", "http://127.cell.example.com:8095", "a-token-of-16-chars", false, true},
		{"allowed on purpose", "http://10.0.0.5:8095", "a-token-of-16-chars", true, false},
	}
	for _, c := range cases {
		if got := datalakeProblem(c.url, c.token, c.plain) != ""; got != c.wants {
			t.Errorf("%s: refused = %v, want %v", c.name, got, c.wants)
		}
	}
}

func TestAnomalyProblem(t *testing.T) {
	cases := []struct {
		name          string
		url, token    string
		rules, q, max int
		plain         bool
		wantProblem   bool
	}{
		{"off", "", "", 0, 64, 64, false, false},
		{"loopback with token", "http://127.0.0.1:8097", "a-token-of-16-chars", 1, 64, 64, false, false},
		{"url without rules", "http://127.0.0.1:8097", "", 0, 64, 64, false, true},
		{"rules without url", "", "", 1, 64, 64, false, true},
		{"not an http address", "ftp://x:1", "", 1, 64, 64, false, true},
		{"zero queue", "http://127.0.0.1:8097", "", 1, 0, 64, false, true},
		{"token in the clear to another host", "http://10.0.0.5:8097", "a-token-of-16-chars", 1, 64, 64, false, true},
		{"token in the clear allowed", "http://10.0.0.5:8097", "a-token-of-16-chars", 1, 64, 64, true, false},
		{"token over https", "https://10.0.0.5:8097", "a-token-of-16-chars", 1, 64, 64, false, false},
	}
	for _, c := range cases {
		got := anomalyProblem(c.url, c.token, c.rules, c.q, c.max, c.plain)
		if (got != "") != c.wantProblem {
			t.Errorf("%s: got %q", c.name, got)
		}
	}
}

func TestHealthOpenFromEnvOnlyOpensOnATrueWord(t *testing.T) {
	for value, want := range map[string]bool{
		"1": true, "true": true, "TRUE": true, " yes ": true, "On": true,
		"0": false, "false": false, "": false, "2": false, "open": false,
	} {
		t.Setenv(healthOpenEnv, value)
		if got := healthOpenFromEnv(); got != want {
			t.Errorf("%s=%q gives %v, want %v", healthOpenEnv, value, got, want)
		}
	}
}
