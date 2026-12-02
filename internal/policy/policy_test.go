package policy

import (
	"crypto/tls"
	"testing"
)

func TestDefaultPolicyIsValid(t *testing.T) {
	p := Default()
	if err := p.Validate(); err != nil {
		t.Fatalf("default policy invalid: %v", err)
	}
	if got := p.CurvePreferences(); len(got) == 0 || got[0] != tls.X25519MLKEM768 {
		t.Fatalf("expected the hybrid group first, got %v", got)
	}
}

func TestRequirePostQuantumDropsClassical(t *testing.T) {
	p := Default()
	p.RequirePostQuantum = true
	if err := p.Validate(); err != nil {
		t.Fatalf("policy invalid: %v", err)
	}
	for _, g := range p.EffectiveGroups() {
		if !g.PostQuantum() {
			t.Fatalf("classical group %q survived require_post_quantum", g)
		}
	}
}

func TestRequirePostQuantumWithoutPQGroupIsRejected(t *testing.T) {
	p := Policy{
		MinTLSVersion:      "1.3",
		RequirePostQuantum: true,
		PreferredGroups:    []Group{GroupX25519, GroupP256},
	}
	if err := p.Validate(); err == nil {
		t.Fatal("expected validation to fail")
	}
}

func TestTLS12IsRejected(t *testing.T) {
	p := Default()
	p.MinTLSVersion = "1.2"
	if err := p.Validate(); err == nil {
		t.Fatal("expected validation to fail")
	}
}

func TestSelectGroupUsesServerPreference(t *testing.T) {
	p := Default()
	g, ok := p.SelectGroup([]tls.CurveID{tls.X25519, tls.X25519MLKEM768})
	if !ok || g != GroupX25519MLKEM768 {
		t.Fatalf("got %q ok=%v, want %q", g, ok, GroupX25519MLKEM768)
	}

	g, ok = p.SelectGroup([]tls.CurveID{tls.CurveP256})
	if !ok || g != GroupP256 {
		t.Fatalf("got %q ok=%v, want %q", g, ok, GroupP256)
	}

	if _, ok := p.SelectGroup([]tls.CurveID{tls.CurveP384}); ok {
		t.Fatal("expected no selection for an unsupported group")
	}
}

func TestParseGroups(t *testing.T) {
	groups, err := ParseGroups("X25519MLKEM768, X25519")
	if err != nil {
		t.Fatalf("ParseGroups: %v", err)
	}
	if len(groups) != 2 || groups[0] != GroupX25519MLKEM768 || groups[1] != GroupX25519 {
		t.Fatalf("unexpected groups %v", groups)
	}
	if _, err := ParseGroups("X25519MLKEM768,not-a-group"); err == nil {
		t.Fatal("expected an error for an unknown group")
	}
}

func TestGroupFamilies(t *testing.T) {
	if got := GroupX25519MLKEM768.Family(); got != "lattice" {
		t.Fatalf("got family %q, want lattice", got)
	}
	if got := GroupX25519.Family(); got != "x25519" {
		t.Fatalf("got family %q, want x25519", got)
	}
	if GroupX25519.PostQuantum() {
		t.Fatal("X25519 must not be classified as post-quantum")
	}
	if !GroupX25519MLKEM768.Hybrid() {
		t.Fatal("X25519MLKEM768 must be classified as hybrid")
	}
}
