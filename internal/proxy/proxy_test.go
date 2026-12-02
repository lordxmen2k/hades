package proxy

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lordxmen2k/hades/internal/policy"
	"github.com/lordxmen2k/hades/internal/telemetry"
)

func startProxy(t *testing.T) (*Server, string) {
	t.Helper()

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, "upstream ok\n")
	}))
	t.Cleanup(upstream.Close)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	srv, err := New(Options{
		Listener:   ln,
		Upstream:   upstream.URL,
		SelfSigned: true,
		Policy: policy.Policy{
			MinTLSVersion:   "1.3",
			PreferredGroups: []policy.Group{policy.GroupX25519MLKEM768, policy.GroupX25519},
		},
		Metrics: telemetry.New(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Run(ctx) }()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && srv.Addr() == "" {
		time.Sleep(10 * time.Millisecond)
	}
	if srv.Addr() == "" {
		t.Fatal("proxy did not start")
	}
	return srv, srv.Addr()
}

func TestNegotiatedGroupIsMeasured(t *testing.T) {
	srv, addr := startProxy(t)

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				MinVersion:         tls.VersionTLS13,
				CurvePreferences:   []tls.CurveID{tls.X25519MLKEM768},
			},
		},
	}
	resp, err := client.Get("https://" + addr + "/")
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "upstream ok\n" {
		t.Fatalf("unexpected body %q", body)
	}

	snapshot := srv.Metrics().Snapshot()
	if snapshot.Handshakes != 1 {
		t.Fatalf("got %d handshakes, want 1", snapshot.Handshakes)
	}
	if snapshot.ByGroup["X25519MLKEM768"] != 1 {
		t.Fatalf("expected one X25519MLKEM768 handshake, got %v", snapshot.ByGroup)
	}
	if snapshot.PostQuantum != 1 {
		t.Fatalf("expected one post-quantum handshake, got %d", snapshot.PostQuantum)
	}
}

func TestHandshakeWithoutRequestIsCounted(t *testing.T) {
	srv, addr := startProxy(t)

	conn, err := tls.Dial("tcp", addr, &tls.Config{
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS13,
		CurvePreferences:   []tls.CurveID{tls.X25519MLKEM768},
	})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	// Close without sending a request, the way a scanner probe behaves.
	_ = conn.Close()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if srv.Metrics().Snapshot().Handshakes == 1 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("handshake was not counted: %+v", srv.Metrics().Snapshot())
}

func TestRequirePostQuantumRefusesClassicalClient(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(upstream.Close)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv, err := New(Options{
		Listener:   ln,
		Upstream:   upstream.URL,
		SelfSigned: true,
		Policy: policy.Policy{
			MinTLSVersion:      "1.3",
			RequirePostQuantum: true,
			PreferredGroups:    []policy.Group{policy.GroupX25519MLKEM768, policy.GroupX25519},
		},
		Metrics: telemetry.New(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Run(ctx) }()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && srv.Addr() == "" {
		time.Sleep(10 * time.Millisecond)
	}

	_, err = tls.Dial("tcp", srv.Addr(), &tls.Config{
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS13,
		CurvePreferences:   []tls.CurveID{tls.X25519},
	})
	if err == nil {
		t.Fatal("expected the classical client to be refused")
	}
}
