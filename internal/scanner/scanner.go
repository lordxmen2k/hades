// Package scanner answers one question about a TLS endpoint: is the connection
// post-quantum today.
//
// The probe is behavioural. HADES dials the endpoint with a client restricted
// to a single key exchange group and reads the negotiated group back from the
// TLS connection state, so the answer is measured rather than guessed from
// configuration or from a vendor claim.
package scanner

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/lordxmen2k/hades/internal/policy"
)

// Options configures a probe.
type Options struct {
	// Timeout bounds the whole probe set.
	Timeout time.Duration
	// ServerName overrides the SNI and certificate check name.
	ServerName string
	// Groups is the client preference order for the primary probe.
	Groups []policy.Group
}

// Report is the result of probing one endpoint.
type Report struct {
	Target             string  `json:"target"`
	Reachable          bool    `json:"reachable"`
	TLSVersion         string  `json:"tls_version,omitempty"`
	NegotiatedGroup    string  `json:"negotiated_group,omitempty"`
	PostQuantum        bool    `json:"post_quantum"`
	SupportsHybrid     bool    `json:"supports_hybrid"`
	SupportsClassical  bool    `json:"supports_classical"`
	CipherSuite        string  `json:"cipher_suite,omitempty"`
	Subject            string  `json:"subject,omitempty"`
	Issuer             string  `json:"issuer,omitempty"`
	NotAfter           string  `json:"not_after,omitempty"`
	PublicKeyAlgorithm string  `json:"public_key_algorithm,omitempty"`
	DurationMS         float64 `json:"duration_ms"`
	Error              string  `json:"error,omitempty"`
}

// DefaultOptions returns the default probe options.
func DefaultOptions() Options {
	return Options{
		Timeout: 10 * time.Second,
		Groups:  []policy.Group{policy.GroupX25519MLKEM768, policy.GroupX25519},
	}
}

// Probe inspects a target given as host, host:port or a URL.
func Probe(ctx context.Context, target string, opts Options) Report {
	host, port, err := splitTarget(target)
	if err != nil {
		return Report{Target: target, Error: err.Error()}
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 10 * time.Second
	}
	if len(opts.Groups) == 0 {
		opts.Groups = DefaultOptions().Groups
	}
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout*3)
	defer cancel()

	report := Report{Target: target}

	start := time.Now()
	state, err := dial(ctx, host, port, opts.ServerName, opts.Groups)
	report.DurationMS = float64(time.Since(start).Microseconds()) / 1000
	if err != nil {
		report.Error = err.Error()
		return report
	}

	report.Reachable = true
	report.TLSVersion = versionName(state.Version)
	if g, ok := policy.GroupFromCurveID(state.CurveID); ok {
		report.NegotiatedGroup = string(g)
		report.PostQuantum = g.PostQuantum()
	}
	report.CipherSuite = tls.CipherSuiteName(state.CipherSuite)
	if len(state.PeerCertificates) > 0 {
		leaf := state.PeerCertificates[0]
		report.Subject = leaf.Subject.String()
		report.Issuer = leaf.Issuer.String()
		report.NotAfter = leaf.NotAfter.Format(time.RFC3339)
		report.PublicKeyAlgorithm = leaf.PublicKeyAlgorithm.String()
	}

	// A single-group probe answers whether the endpoint supports that group
	// at all, independent of what the endpoint prefers.
	if state, err := dial(ctx, host, port, opts.ServerName, []policy.Group{policy.GroupX25519MLKEM768}); err == nil {
		report.SupportsHybrid = true
		_ = state
	}
	if state, err := dial(ctx, host, port, opts.ServerName, []policy.Group{policy.GroupX25519}); err == nil {
		report.SupportsClassical = true
		_ = state
	}

	return report
}

func dial(ctx context.Context, host, port, serverName string, groups []policy.Group) (tls.ConnectionState, error) {
	prefs := make([]tls.CurveID, 0, len(groups))
	for _, g := range groups {
		id, err := g.CurveID()
		if err != nil {
			return tls.ConnectionState{}, err
		}
		prefs = append(prefs, id)
	}
	if serverName == "" {
		serverName = host
	}
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{},
		Config: &tls.Config{
			MinVersion:       tls.VersionTLS12,
			CurvePreferences: prefs,
			ServerName:       serverName,
			// The probe measures key exchange capability, not trust. Trust is
			// a separate question answered by the certificate chain.
			InsecureSkipVerify: true,
		},
	}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return tls.ConnectionState{}, err
	}
	defer conn.Close()
	tc, ok := conn.(*tls.Conn)
	if !ok {
		return tls.ConnectionState{}, fmt.Errorf("scanner: connection is not TLS")
	}
	if err := tc.HandshakeContext(ctx); err != nil {
		return tls.ConnectionState{}, err
	}
	return tc.ConnectionState(), nil
}

func versionName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLS 1.3"
	case tls.VersionTLS12:
		return "TLS 1.2"
	default:
		return fmt.Sprintf("0x%04x", v)
	}
}

func splitTarget(target string) (host, port string, err error) {
	t := strings.TrimSpace(target)
	t = strings.TrimPrefix(t, "https://")
	t = strings.TrimPrefix(t, "http://")
	t = strings.TrimSuffix(t, "/")
	if t == "" {
		return "", "", fmt.Errorf("scanner: empty target")
	}
	if h, p, splitErr := net.SplitHostPort(t); splitErr == nil {
		return h, p, nil
	}
	return t, "443", nil
}

// CertificateChainSummary renders a short human summary of a leaf certificate.
func CertificateChainSummary(certs []*x509.Certificate) string {
	if len(certs) == 0 {
		return ""
	}
	return fmt.Sprintf("%s (issuer %s, expires %s)", certs[0].Subject, certs[0].Issuer, certs[0].NotAfter.Format(time.RFC3339))
}
