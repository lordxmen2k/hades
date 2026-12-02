// Package proxy implements the HADES sidecar: a TLS terminator that upgrades
// the connections of applications that cannot be changed.
//
// The sidecar terminates TLS 1.3 with a post-quantum hybrid group, proxies
// the request to the upstream application, and records the group that was
// actually negotiated for every connection. No application code, build or
// configuration change is required, which is what makes the transition cheap
// for the long tail of servers that will never adopt post-quantum TLS inside
// their own runtime.
package proxy

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lordxmen2k/hades/internal/policy"
	"github.com/lordxmen2k/hades/internal/telemetry"
)

type connInfoKey struct{}

type connInfo struct {
	curve    atomic.Int64
	version  atomic.Int64
	recorded atomic.Bool
}

// Options configures the sidecar.
type Options struct {
	// Listen is the address the sidecar terminates TLS on.
	Listen string
	// AdminListen is the address for the health and metrics endpoints.
	AdminListen string
	// Upstream is the application the sidecar forwards to.
	Upstream string
	// CertFile and KeyFile point at the serving certificate. When both are
	// empty and SelfSigned is true an ephemeral certificate is generated.
	CertFile string
	KeyFile  string
	// SelfSigned generates an ephemeral serving certificate.
	SelfSigned bool
	// Listener, when set, is used instead of binding Listen. It exists so
	// the sidecar can be embedded or tested with a known address.
	Listener net.Listener
	// Policy is the algorithm policy applied to inbound connections.
	Policy policy.Policy
	// Metrics collects negotiation telemetry.
	Metrics *telemetry.Metrics
	// Logger receives structured events.
	Logger *slog.Logger
}

// Server is the running sidecar.
type Server struct {
	opts   Options
	proxy  *Proxy
	http   *http.Server
	admin  *http.Server
	logger *slog.Logger
	metric *telemetry.Metrics
	conns  sync.Map
	addr   string
}

// New builds a sidecar from the supplied options.
func New(opts Options) (*Server, error) {
	if err := opts.Policy.Validate(); err != nil {
		return nil, err
	}
	if opts.Upstream == "" {
		return nil, fmt.Errorf("proxy: upstream is required")
	}
	if opts.Metrics == nil {
		opts.Metrics = telemetry.New()
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}

	p, err := newProxy(opts)
	if err != nil {
		return nil, err
	}

	tlsConfig, err := serverTLSConfig(opts)
	if err != nil {
		return nil, err
	}

	s := &Server{
		opts:   opts,
		proxy:  p,
		logger: opts.Logger,
		metric: opts.Metrics,
	}

	s.http = &http.Server{
		Addr:      opts.Listen,
		Handler:   s,
		TLSConfig: tlsConfig,
		// The sidecar wraps the listener itself so that the connection state
		// carries the negotiated group all the way into the handler.
		ConnContext: s.connContext,
		ConnState:   s.connState,
		ErrorLog:    slog.NewLogLogger(opts.Logger.Handler(), slog.LevelWarn),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/hades/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/hades/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write([]byte(opts.Metrics.Prometheus()))
	})
	s.admin = &http.Server{
		Addr:              opts.AdminListen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return s, nil
}

// Metrics exposes the telemetry counters.
func (s *Server) Metrics() *telemetry.Metrics { return s.metric }

// Addr returns the bound address once the server is listening.
func (s *Server) Addr() string { return s.addr }

// RunAdmin starts the administrative listener.
func (s *Server) RunAdmin(ctx context.Context) error {
	if s.opts.AdminListen == "" {
		return nil
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.admin.Shutdown(shutdownCtx)
	}()
	if err := s.admin.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Run serves until the context is cancelled.
func (s *Server) Run(ctx context.Context) error {
	ln := s.opts.Listener
	if ln == nil {
		var err error
		ln, err = net.Listen("tcp", s.opts.Listen)
		if err != nil {
			return fmt.Errorf("proxy: listen on %s: %w", s.opts.Listen, err)
		}
	}
	s.addr = ln.Addr().String()
	tlsLn := tls.NewListener(ln, s.http.TLSConfig)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = s.http.Shutdown(shutdownCtx)
	}()

	s.logger.Info("hades sidecar listening",
		"address", ln.Addr().String(),
		"upstream", s.opts.Upstream,
		"policy", s.opts.Policy.String())

	if err := s.http.Serve(tlsLn); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// ServeHTTP proxies the request and logs the negotiated group.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	group := "unknown"
	if info, ok := r.Context().Value(connInfoKey{}).(*connInfo); ok {
		if g, ok := policy.GroupFromCurveID(tls.CurveID(info.curve.Load())); ok {
			group = string(g)
		}
	}
	s.logger.Debug("request", "method", r.Method, "path", r.URL.Path, "group", group)
	s.proxy.reverse.ServeHTTP(w, r)
}

func (s *Server) connContext(ctx context.Context, c net.Conn) context.Context {
	info := &connInfo{}
	s.conns.Store(c, info)
	return context.WithValue(ctx, connInfoKey{}, info)
}

func (s *Server) connState(c net.Conn, state http.ConnState) {
	switch state {
	case http.StateActive, http.StateClosed:
		tc, ok := c.(*tls.Conn)
		if !ok {
			return
		}
		cs := tc.ConnectionState()
		if !cs.HandshakeComplete {
			if state == http.StateClosed {
				s.conns.Delete(c)
			}
			return
		}
		if v, ok := s.conns.Load(c); ok {
			info := v.(*connInfo)
			info.curve.Store(int64(cs.CurveID))
			info.version.Store(int64(cs.Version))
			// Count the handshake once. A connection that never carries an
			// HTTP request, such as a scanner probe, is only counted when
			// the connection closes.
			if info.recorded.CompareAndSwap(false, true) {
				s.metric.RecordHandshake(cs.CurveID)
			}
		}
		if state == http.StateClosed {
			s.conns.Delete(c)
		}
	case http.StateHijacked:
		s.conns.Delete(c)
	}
}

// Proxy holds the upstream routing.
type Proxy struct {
	reverse *httputil.ReverseProxy
}

func newProxy(opts Options) (*Proxy, error) {
	u, err := url.Parse(opts.Upstream)
	if err != nil {
		return nil, fmt.Errorf("proxy: parse upstream %q: %w", opts.Upstream, err)
	}
	if u.Scheme == "" {
		u.Scheme = "http"
	}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	if u.Scheme == "https" {
		// The upstream leg is protected by the same policy: TLS 1.3 with
		// the hybrid group preferred.
		transport.TLSClientConfig = &tls.Config{
			MinVersion: tls.VersionTLS13,
		}
	}
	rp := httputil.NewSingleHostReverseProxy(u)
	rp.Transport = transport
	rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		opts.Logger.Error("upstream error", "error", err, "path", r.URL.Path)
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("hades: upstream error\n"))
	}
	return &Proxy{reverse: rp}, nil
}

func serverTLSConfig(opts Options) (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: opts.Policy.CurvePreferences(),
		NextProtos:       []string{"http/1.1"},
	}
	switch {
	case opts.CertFile != "" && opts.KeyFile != "":
		cert, err := tls.LoadX509KeyPair(opts.CertFile, opts.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("proxy: load certificate: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	case opts.SelfSigned:
		cert, err := selfSignedCertificate(opts.Listen)
		if err != nil {
			return nil, err
		}
		cfg.Certificates = []tls.Certificate{cert}
		opts.Logger.Warn("serving an ephemeral self-signed certificate; use hades-id for a quantum-safe identity")
	default:
		return nil, fmt.Errorf("proxy: either certificate files or self_signed must be set")
	}
	return cfg, nil
}

func selfSignedCertificate(listen string) (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("proxy: generate serving key: %w", err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("proxy: generate serial: %w", err)
	}
	host, _, splitErr := net.SplitHostPort(listen)
	if splitErr != nil {
		host = listen
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{Organization: []string{"HADES"}, CommonName: "hades sidecar"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              []string{"localhost", "hades.local"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	if ip := net.ParseIP(host); ip != nil {
		tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("proxy: create certificate: %w", err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// CertificatePEM renders a certificate as PEM for operators who need to
// distribute the ephemeral certificate.
func CertificatePEM(cert tls.Certificate) []byte {
	if len(cert.Certificate) == 0 {
		return nil
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Certificate[0]})
}
