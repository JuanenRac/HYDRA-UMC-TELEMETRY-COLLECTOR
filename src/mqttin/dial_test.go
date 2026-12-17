// HYDRA-UMC-TELEMETRY-COLLECTOR - mqttin/dial_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
package mqttin

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// silentListener accepts connections and keeps them open (a TCP peer that never speaks TLS).
func silentListener(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				time.Sleep(200 * time.Millisecond)
				_ = conn.Close()
			}()
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return ln.Addr().String()
}

func newDialClient(t *testing.T, url, caFile string) *Client {
	t.Helper()
	c, err := New(Options{URL: url, Topics: []string{"hydra/#"}, CAFile: caFile}, func(Message) {})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestDial_APlainBrokerGivesTheRawConnection(t *testing.T) {
	address := silentListener(t)
	conn, err := newDialClient(t, "tcp://"+address, "").dial(context.Background())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	_ = conn.Close()
}

func TestDial_ABrokerThatIsNotThereIsAnError(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := ln.Addr().String()
	_ = ln.Close()
	if conn, err := newDialClient(t, "tcp://"+address, "").dial(context.Background()); err == nil {
		_ = conn.Close()
		t.Fatal("a port nobody listens on was reached")
	}
}

func TestDial_ACAFileThatCannotBeReadOrHoldsNoCertificateIsRefused(t *testing.T) {
	address := silentListener(t)
	missing := filepath.Join(t.TempDir(), "no-such-ca.pem")
	if _, err := newDialClient(t, "tls://"+address, missing).dial(context.Background()); err == nil || !strings.Contains(err.Error(), "cannot read the CA file") {
		t.Fatalf("a missing CA file = %v", err)
	}
	empty := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(empty, []byte("this holds no certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := newDialClient(t, "tls://"+address, empty).dial(context.Background()); err == nil || !strings.Contains(err.Error(), "holds no certificate") {
		t.Fatalf("a CA file without a certificate = %v", err)
	}
}

func TestDial_APeerThatDoesNotSpeakTLSFailsTheHandshake(t *testing.T) {
	address := silentListener(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if conn, err := newDialClient(t, "tls://"+address, "").dial(ctx); err == nil {
		_ = conn.Close()
		t.Fatal("a handshake with a peer that never answers succeeded")
	}
}
