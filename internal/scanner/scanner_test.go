package scanner

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"

	"github.com/lordxmen2k/hades/internal/policy"
)

func startServer(t *testing.T, curvePreferences []tls.CurveID) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "hades-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates:     []tls.Certificate{cert},
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: curvePreferences,
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				tc := c.(*tls.Conn)
				_ = tc.Handshake()
				_ = tc.Close()
			}()
		}
	}()
	return ln.Addr().String()
}

func TestProbeDetectsHybridSupport(t *testing.T) {
	addr := startServer(t, nil) // nil means the Go default, which prefers the hybrid group
	report := Probe(context.Background(), addr, DefaultOptions())
	if !report.Reachable {
		t.Fatalf("probe failed: %s", report.Error)
	}
	if !report.SupportsHybrid {
		t.Fatal("expected the endpoint to support the hybrid group")
	}
	if report.NegotiatedGroup != string(policy.GroupX25519MLKEM768) {
		t.Fatalf("negotiated %q, want X25519MLKEM768", report.NegotiatedGroup)
	}
	if !report.PostQuantum {
		t.Fatal("expected the negotiated group to be classified post-quantum")
	}
}

func TestProbeDetectsClassicalOnlyEndpoint(t *testing.T) {
	addr := startServer(t, []tls.CurveID{tls.X25519})
	report := Probe(context.Background(), addr, DefaultOptions())
	if !report.Reachable {
		t.Fatalf("probe failed: %s", report.Error)
	}
	if report.SupportsHybrid {
		t.Fatal("endpoint restricted to X25519 must not report hybrid support")
	}
	if !report.SupportsClassical {
		t.Fatal("expected classical support")
	}
	if report.PostQuantum {
		t.Fatal("a classical-only endpoint must not be reported post-quantum")
	}
}

func TestProbeUnreachable(t *testing.T) {
	report := Probe(context.Background(), "127.0.0.1:1", DefaultOptions())
	if report.Reachable {
		t.Fatal("expected the endpoint to be unreachable")
	}
	if report.Error == "" {
		t.Fatal("expected an error message")
	}
}
