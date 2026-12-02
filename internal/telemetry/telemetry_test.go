package telemetry

import (
	"crypto/tls"
	"strings"
	"testing"
)

func TestRecordHandshakeCountsGroups(t *testing.T) {
	m := New()
	m.RecordHandshake(tls.X25519MLKEM768)
	m.RecordHandshake(tls.X25519MLKEM768)
	m.RecordHandshake(tls.X25519)

	s := m.Snapshot()
	if s.Handshakes != 3 {
		t.Fatalf("got %d handshakes, want 3", s.Handshakes)
	}
	if s.PostQuantum != 2 || s.Classical != 1 {
		t.Fatalf("got pq=%d classical=%d, want pq=2 classical=1", s.PostQuantum, s.Classical)
	}
	if s.ByGroup["X25519MLKEM768"] != 2 || s.ByGroup["X25519"] != 1 {
		t.Fatalf("unexpected group counts %v", s.ByGroup)
	}
	if s.PostQuantumRatio < 0.66 || s.PostQuantumRatio > 0.67 {
		t.Fatalf("unexpected ratio %f", s.PostQuantumRatio)
	}
}

func TestPrometheusOutput(t *testing.T) {
	m := New()
	m.RecordHandshake(tls.X25519MLKEM768)
	m.RecordRejected()
	out := m.Prometheus()
	for _, want := range []string{
		"hades_handshakes_total 1",
		"hades_handshakes_post_quantum_total 1",
		"hades_handshakes_rejected_total 1",
		`hades_handshakes_by_group_total{group="X25519MLKEM768"} 1`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("prometheus output missing %q:\n%s", want, out)
		}
	}
}
