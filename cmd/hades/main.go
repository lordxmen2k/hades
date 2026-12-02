// Command hades runs the HADES sidecar.
//
// The sidecar terminates TLS 1.3 in front of an application that cannot be
// changed, prefers the post-quantum hybrid group X25519MLKEM768, refuses
// downgrades when asked to, and records the group that was negotiated for
// every connection.
//
// Example:
//
//	hades --listen 127.0.0.1:8443 --upstream http://127.0.0.1:8080 --self-signed
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lordxmen2k/hades/internal/policy"
	"github.com/lordxmen2k/hades/internal/proxy"
	"github.com/lordxmen2k/hades/internal/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "hades:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		opts      proxy.Options
		groups    string
		requirePQ bool
		logFormat string
	)
	flag.StringVar(&opts.Listen, "listen", "127.0.0.1:8443", "address to terminate TLS on")
	flag.StringVar(&opts.AdminListen, "admin", "127.0.0.1:9090", "address for health and metrics endpoints")
	flag.StringVar(&opts.Upstream, "upstream", "", "upstream application URL")
	flag.StringVar(&opts.CertFile, "cert", "", "serving certificate file")
	flag.StringVar(&opts.KeyFile, "key", "", "serving private key file")
	flag.BoolVar(&opts.SelfSigned, "self-signed", false, "generate an ephemeral self-signed serving certificate")
	flag.StringVar(&groups, "groups", "X25519MLKEM768,X25519,P-256", "key exchange groups in preference order")
	flag.BoolVar(&requirePQ, "require-pq", false, "refuse connections that cannot negotiate a post-quantum group")
	flag.StringVar(&logFormat, "log-format", "text", "log format: text or json")
	flag.Parse()

	parsed, err := policy.ParseGroups(groups)
	if err != nil {
		return err
	}
	opts.Policy = policy.Policy{
		MinTLSVersion:      "1.3",
		RequirePostQuantum: requirePQ,
		PreferredGroups:    parsed,
	}
	opts.Metrics = telemetry.New()
	opts.Logger = newLogger(logFormat)

	if opts.Upstream == "" {
		return fmt.Errorf("--upstream is required")
	}
	if opts.CertFile == "" && opts.KeyFile == "" && !opts.SelfSigned {
		return fmt.Errorf("provide --cert and --key, or --self-signed for a local test certificate")
	}

	srv, err := proxy.New(opts)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.RunAdmin(ctx); err != nil {
			opts.Logger.Error("admin listener stopped", "error", err)
		}
	}()

	opts.Logger.Info("hades starting",
		"policy", opts.Policy.String(),
		"upstream", opts.Upstream,
		"metrics", "http://"+opts.AdminListen+"/hades/metrics")

	if err := srv.Run(ctx); err != nil {
		return err
	}
	time.Sleep(50 * time.Millisecond)
	return nil
}

func newLogger(format string) *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("HADES_DEBUG") != "" {
		level = slog.LevelDebug
	}
	if format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
