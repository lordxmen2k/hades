// Package telemetry records which key exchange group HADES actually negotiated.
//
// The counter is fed from the TLS connection state, so the group is measured
// rather than inferred. That distinction matters: a server can advertise a
// post-quantum group and still negotiate a classical one, and only the
// negotiated value tells you whether a connection was protected.
package telemetry

import (
	"crypto/tls"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/lordxmen2k/hades/internal/policy"
)

// Metrics is a concurrency-safe counter set.
type Metrics struct {
	mu          sync.Mutex
	startedAt   time.Time
	handshakes  uint64
	postQuantum uint64
	classical   uint64
	rejected    uint64
	byGroup     map[string]uint64
}

// New returns an empty counter set.
func New() *Metrics {
	return &Metrics{startedAt: time.Now().UTC(), byGroup: map[string]uint64{}}
}

// RecordHandshake records one completed handshake and the group it used.
func (m *Metrics) RecordHandshake(id tls.CurveID) {
	name := "unknown"
	pq := false
	if g, ok := policy.GroupFromCurveID(id); ok {
		name = string(g)
		pq = g.PostQuantum()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handshakes++
	m.byGroup[name]++
	if pq {
		m.postQuantum++
	} else {
		m.classical++
	}
}

// RecordRejected records a handshake that was refused by policy.
func (m *Metrics) RecordRejected() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rejected++
}

// Snapshot is a point-in-time view of the counters.
type Snapshot struct {
	StartedAt        string            `json:"started_at"`
	Handshakes       uint64            `json:"handshakes"`
	PostQuantum      uint64            `json:"post_quantum"`
	Classical        uint64            `json:"classical"`
	Rejected         uint64            `json:"rejected"`
	PostQuantumRatio float64           `json:"post_quantum_ratio"`
	ByGroup          map[string]uint64 `json:"by_group"`
}

// Snapshot returns the current counters.
func (m *Metrics) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	s := Snapshot{
		StartedAt:   m.startedAt.Format(time.RFC3339),
		Handshakes:  m.handshakes,
		PostQuantum: m.postQuantum,
		Classical:   m.classical,
		Rejected:    m.rejected,
		ByGroup:     make(map[string]uint64, len(m.byGroup)),
	}
	for k, v := range m.byGroup {
		s.ByGroup[k] = v
	}
	if m.handshakes > 0 {
		s.PostQuantumRatio = float64(m.postQuantum) / float64(m.handshakes)
	}
	return s
}

// Prometheus renders the counters in the Prometheus text exposition format.
func (m *Metrics) Prometheus() string {
	s := m.Snapshot()
	var b strings.Builder
	b.WriteString("# HELP hades_handshakes_total Completed TLS handshakes handled by HADES.\n")
	b.WriteString("# TYPE hades_handshakes_total counter\n")
	fmt.Fprintf(&b, "hades_handshakes_total %d\n", s.Handshakes)
	b.WriteString("# HELP hades_handshakes_post_quantum_total Completed handshakes that negotiated a post-quantum group.\n")
	b.WriteString("# TYPE hades_handshakes_post_quantum_total counter\n")
	fmt.Fprintf(&b, "hades_handshakes_post_quantum_total %d\n", s.PostQuantum)
	b.WriteString("# HELP hades_handshakes_classical_total Completed handshakes that negotiated a classical-only group.\n")
	b.WriteString("# TYPE hades_handshakes_classical_total counter\n")
	fmt.Fprintf(&b, "hades_handshakes_classical_total %d\n", s.Classical)
	b.WriteString("# HELP hades_handshakes_rejected_total Handshakes refused by policy.\n")
	b.WriteString("# TYPE hades_handshakes_rejected_total counter\n")
	fmt.Fprintf(&b, "hades_handshakes_rejected_total %d\n", s.Rejected)
	b.WriteString("# HELP hades_handshakes_by_group_total Completed handshakes by negotiated key exchange group.\n")
	b.WriteString("# TYPE hades_handshakes_by_group_total counter\n")
	groups := make([]string, 0, len(s.ByGroup))
	for g := range s.ByGroup {
		groups = append(groups, g)
	}
	sort.Strings(groups)
	for _, g := range groups {
		fmt.Fprintf(&b, "hades_handshakes_by_group_total{group=%q} %d\n", g, s.ByGroup[g])
	}
	return b.String()
}
