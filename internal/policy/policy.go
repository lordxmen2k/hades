// Package policy implements the HADES algorithm policy: which key exchange
// groups are offered, which are accepted, and how quickly a different
// algorithm can replace the one in use today.
//
// Policy is the "Agile" letter of HADES. The Anthropic lattice result of
// 30 November 2026 lowered long-term confidence in structured lattices, and the
// Cryptography Incident Review Group responded by asking for hybrids across
// different mathematical foundations and for systems where a scheme can be
// replaced quickly. That request is only satisfiable if the algorithm choice
// lives in policy rather than in compiled code.
package policy

import (
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
)

// Group is the name of a TLS 1.3 key exchange group.
type Group string

// Supported groups.
const (
	// GroupX25519MLKEM768 is the hybrid of X25519 and ML-KEM-768 (RFC 10024).
	GroupX25519MLKEM768 Group = "X25519MLKEM768"
	// GroupSecP256r1MLKEM768 is the hybrid of NIST P-256 and ML-KEM-768.
	GroupSecP256r1MLKEM768 Group = "SecP256r1MLKEM768"
	// GroupSecP384r1MLKEM1024 is the hybrid of NIST P-384 and ML-KEM-1024.
	GroupSecP384r1MLKEM1024 Group = "SecP384r1MLKEM1024"
	// GroupMLKEM1024 is the pure post-quantum ML-KEM-1024 group.
	GroupMLKEM1024 Group = "MLKEM1024"
	// GroupX25519 is the classical X25519 group.
	GroupX25519 Group = "X25519"
	// GroupP256 is the classical NIST P-256 group.
	GroupP256 Group = "P-256"
	// GroupP384 is the classical NIST P-384 group.
	GroupP384 Group = "SecP384r1"
)

var groupCurves = map[Group]tls.CurveID{
	GroupX25519MLKEM768:     tls.X25519MLKEM768,
	GroupSecP256r1MLKEM768:  tls.SecP256r1MLKEM768,
	GroupSecP384r1MLKEM1024: tls.SecP384r1MLKEM1024,
	GroupMLKEM1024:          tls.MLKEM1024,
	GroupX25519:             tls.X25519,
	GroupP256:               tls.CurveP256,
	GroupP384:               tls.CurveP384,
}

// PostQuantum reports whether the group contains a post-quantum component.
func (g Group) PostQuantum() bool {
	switch g {
	case GroupX25519MLKEM768, GroupSecP256r1MLKEM768, GroupSecP384r1MLKEM1024, GroupMLKEM1024:
		return true
	}
	return false
}

// Hybrid reports whether the group combines a post-quantum and a classical
// algorithm, so the connection survives the failure of either one.
func (g Group) Hybrid() bool {
	switch g {
	case GroupX25519MLKEM768, GroupSecP256r1MLKEM768, GroupSecP384r1MLKEM1024:
		return true
	}
	return false
}

// Family names the mathematical family the group is built on.
func (g Group) Family() string {
	switch g {
	case GroupX25519MLKEM768, GroupSecP256r1MLKEM768, GroupSecP384r1MLKEM1024, GroupMLKEM1024:
		return "lattice"
	case GroupX25519:
		return "x25519"
	case GroupP256, GroupP384:
		return "nist-p"
	}
	return "unknown"
}

// CurveID maps the group to its TLS curve identifier.
func (g Group) CurveID() (tls.CurveID, error) {
	id, ok := groupCurves[g]
	if !ok {
		return 0, fmt.Errorf("policy: unknown key exchange group %q", g)
	}
	return id, nil
}

// GroupFromCurveID maps a TLS curve identifier back to a group name.
func GroupFromCurveID(id tls.CurveID) (Group, bool) {
	for g, cid := range groupCurves {
		if cid == id {
			return g, true
		}
	}
	return "", false
}

// ParseGroups parses a comma-separated list of group names.
func ParseGroups(s string) ([]Group, error) {
	var out []Group
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		g := Group(part)
		if _, ok := groupCurves[g]; !ok {
			return nil, fmt.Errorf("policy: unknown key exchange group %q", part)
		}
		out = append(out, g)
	}
	if len(out) == 0 {
		return nil, errors.New("policy: no key exchange groups given")
	}
	return out, nil
}

// Policy is the algorithm policy applied to HADES listeners.
type Policy struct {
	// MinTLSVersion is the minimum accepted TLS version. Only 1.3 is
	// supported: TLS 1.2 has no post-quantum key exchange path.
	MinTLSVersion string `json:"min_tls_version"`
	// RequirePostQuantum drops classical groups from the effective
	// preference list, so a client that offers no post-quantum group cannot
	// complete the handshake.
	RequirePostQuantum bool `json:"require_post_quantum"`
	// PreferredGroups is the server preference order.
	PreferredGroups []Group `json:"preferred_groups"`
}

// Default returns the policy HADES uses when nothing else is configured:
// TLS 1.3, hybrid post-quantum first, classical fallback retained.
func Default() Policy {
	return Policy{
		MinTLSVersion:      "1.3",
		RequirePostQuantum: false,
		PreferredGroups:    []Group{GroupX25519MLKEM768, GroupX25519, GroupP256},
	}
}

// Validate checks the policy for internal consistency.
func (p Policy) Validate() error {
	if p.MinTLSVersion != "1.3" {
		return fmt.Errorf("policy: min_tls_version must be 1.3, got %q", p.MinTLSVersion)
	}
	if len(p.PreferredGroups) == 0 {
		return errors.New("policy: preferred_groups is empty")
	}
	seen := make(map[Group]bool, len(p.PreferredGroups))
	for _, g := range p.PreferredGroups {
		if _, ok := groupCurves[g]; !ok {
			return fmt.Errorf("policy: unknown key exchange group %q", g)
		}
		if seen[g] {
			return fmt.Errorf("policy: duplicate key exchange group %q", g)
		}
		seen[g] = true
	}
	if p.RequirePostQuantum {
		pq := false
		for _, g := range p.PreferredGroups {
			if g.PostQuantum() {
				pq = true
				break
			}
		}
		if !pq {
			return errors.New("policy: require_post_quantum is set but no preferred group is post-quantum")
		}
	}
	return nil
}

// EffectiveGroups returns the groups actually offered after policy filters.
func (p Policy) EffectiveGroups() []Group {
	out := make([]Group, 0, len(p.PreferredGroups))
	for _, g := range p.PreferredGroups {
		if p.RequirePostQuantum && !g.PostQuantum() {
			continue
		}
		out = append(out, g)
	}
	return out
}

// CurvePreferences returns the effective TLS curve preference list.
func (p Policy) CurvePreferences() []tls.CurveID {
	groups := p.EffectiveGroups()
	out := make([]tls.CurveID, 0, len(groups))
	for _, g := range groups {
		id, err := g.CurveID()
		if err != nil {
			continue
		}
		out = append(out, id)
	}
	return out
}

// SelectGroup mirrors the selection crypto/tls performs on the server side:
// the first group in the server preference order that the peer also supports.
func (p Policy) SelectGroup(offered []tls.CurveID) (Group, bool) {
	for _, g := range p.EffectiveGroups() {
		id, err := g.CurveID()
		if err != nil {
			continue
		}
		for _, o := range offered {
			if o == id {
				return g, true
			}
		}
	}
	return "", false
}

// String renders the policy for logs.
func (p Policy) String() string {
	groups := make([]string, 0, len(p.EffectiveGroups()))
	for _, g := range p.EffectiveGroups() {
		groups = append(groups, string(g))
	}
	return fmt.Sprintf("tls>=%s require_pq=%t groups=[%s]", p.MinTLSVersion, p.RequirePostQuantum, strings.Join(groups, ","))
}
