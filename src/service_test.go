// HYDRA-UMC-TELEMETRY-COLLECTOR - src/service_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE

package main

// The program itself: the test binary starts main() again with the arguments of the test, so what is checked is
// what a service unit would run. The stop test needs SIGTERM and is skipped where there is none (Windows).

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

const runAsProgram = "HYDRA_UMC_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if args := os.Getenv(runAsProgram); args != "" {
		os.Args = append([]string{"telemetry-collector"}, strings.Split(args, "\n")...)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func program(env []string, args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(append(os.Environ(), runAsProgram+"="+strings.Join(args, "\n")), env...)
	return cmd
}

func TestTheHelpAndAWrongOptionNeverPrintATokenOfTheEnvironment(t *testing.T) {
	env := []string{
		tokenEnv + "=ingest-secret-0123456789", datalakeTokenEnv + "=datalake-secret-0123456789",
		metricsTokenEnv + "=metrics-secret-0123456789", anomalyTokenEnv + "=anomaly-secret-0123456789",
	}
	for _, arg := range []string{"-h", "-no-such-option"} {
		out, _ := program(env, arg).CombinedOutput()
		if !strings.Contains(string(out), "-datalake-token") {
			t.Fatalf("%s did not print the help:\n%s", arg, out)
		}
		if strings.Contains(string(out), "secret-0123456789") {
			t.Errorf("%s printed a token:\n%s", arg, out)
		}
	}
}

func TestALooseArgumentStopsTheStartInsteadOfDroppingTheRestOfTheOptions(t *testing.T) {
	cmd := program(nil, "-can-sequence", "false", "-token", "0123456789abcdef0123", "-addr", "127.0.0.1:0")
	done := make(chan struct{})
	var out []byte
	var err error
	go func() {
		out, err = cmd.CombinedOutput()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("the program started anyway:\n%s", out)
	}
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 2 || !strings.Contains(string(out), "unexpected argument") {
		t.Fatalf("want exit 2 and a reason, got %v:\n%s", err, out)
	}
}

func TestStoppingTheServiceDeliversWhatItAccepted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no SIGTERM here")
	}
	var stored atomic.Int64
	lake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		time.Sleep(200 * time.Millisecond)
		stored.Add(int64(strings.Count(string(body), `"sourceId"`)))
		w.WriteHeader(http.StatusAccepted)
	}))
	defer lake.Close()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := probe.Addr().String()
	probe.Close()
	cmd := program(nil, "-addr", addr, "-datalake-url", lake.URL, "-flush-interval", "1h", "-batch-size", "100")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill() }()
	const total = 600
	client := &http.Client{Timeout: 5 * time.Second}
	accepted := 0
	for deadline := time.Now().Add(20 * time.Second); accepted < total && time.Now().Before(deadline); {
		body := fmt.Sprintf(`{"sourceId":"r","kind":"k","timestamp":%d,"fields":{"v":1}}`, time.Now().UnixMilli())
		resp, err := client.Post("http://"+addr+"/ingest/ws", "application/json", strings.NewReader(body))
		if err != nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusAccepted {
			accepted++
		}
	}
	if accepted != total {
		t.Fatalf("only %d samples were accepted", accepted)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("the service did not stop cleanly: %v", err)
	}
	if got := stored.Load(); got != total {
		t.Errorf("the datalake received %d of the %d accepted samples", got, total)
	}
}

func TestEveryRouteWithoutItsOwnTokenIsKeptFromAForeignPage(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	cases := []struct {
		token, metrics, path string
		want                 int
	}{
		{"a-token-of-sixteen!", "", "/stats", http.StatusMisdirectedRequest},
		{"a-token-of-sixteen!", "", "/metrics", http.StatusMisdirectedRequest},
		{"a-token-of-sixteen!", "", "/ingest/ws", http.StatusOK},
		{"", "a-token-of-sixteen!", "/ingest/ws", http.StatusMisdirectedRequest},
		{"", "a-token-of-sixteen!", "/ingest/can", http.StatusMisdirectedRequest},
		{"", "a-token-of-sixteen!", "/stats", http.StatusOK},
	}
	for _, c := range cases {
		h := guardRoutes(next, "127.0.0.1:8092", c.token, c.metrics, false)
		r := httptest.NewRequest(http.MethodGet, "http://evil.example"+c.path, nil)
		r.Header.Set("Origin", "http://evil.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("token=%q metrics=%q %s: %d, want %d", c.token, c.metrics, c.path, w.Code, c.want)
		}
	}
}

func TestTheInstalledUnitCanKeepSamplesOnDisk(t *testing.T) {
	raw, err := os.ReadFile("../systemd/hydra-umc-telemetry-collector.service")
	if err != nil {
		t.Fatal(err)
	}
	unit := string(raw)
	for _, want := range []string{"StateDirectory=hydra-umc-telemetry-collector", "EnvironmentFile=-", "--spool /var/lib/hydra-umc-telemetry-collector/"} {
		if !strings.Contains(unit, want) {
			t.Errorf("the unit lacks %q", want)
		}
	}
}
