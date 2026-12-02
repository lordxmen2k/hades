// Command hades-scan reports whether a TLS endpoint is protected by
// post-quantum key exchange.
//
// The probe dials the endpoint with a client restricted to a single key
// exchange group and reads the negotiated group back from the TLS connection
// state, so the result is measured rather than inferred.
//
// Example:
//
//	hades-scan --require-pq example.com:443
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/lordxmen2k/hades/internal/policy"
	"github.com/lordxmen2k/hades/internal/scanner"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "hades-scan:", err)
		os.Exit(2)
	}
}

func run() error {
	var (
		asJSON     bool
		requirePQ  bool
		timeout    time.Duration
		serverName string
		groups     string
	)
	flag.BoolVar(&asJSON, "json", false, "emit JSON instead of a table")
	flag.BoolVar(&requirePQ, "require-pq", false, "exit non-zero unless every target negotiates a post-quantum group")
	flag.DurationVar(&timeout, "timeout", 10*time.Second, "per-target timeout")
	flag.StringVar(&serverName, "server-name", "", "override the SNI and certificate name")
	flag.StringVar(&groups, "groups", "X25519MLKEM768,X25519", "client key exchange groups in preference order")
	flag.Parse()

	parsedGroups, err := policy.ParseGroups(groups)
	if err != nil {
		return err
	}

	targets := flag.Args()
	if len(targets) == 0 {
		flag.Usage()
		return fmt.Errorf("no targets given")
	}

	opts := scanner.DefaultOptions()
	opts.Timeout = timeout
	opts.ServerName = serverName
	opts.Groups = parsedGroups

	reports := make([]scanner.Report, 0, len(targets))
	failures := 0
	for _, target := range targets {
		report := scanner.Probe(context.Background(), target, opts)
		reports = append(reports, report)
		switch {
		case !report.Reachable:
			failures++
		case requirePQ && !report.PostQuantum:
			failures++
		}
	}

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(reports); err != nil {
			return err
		}
	} else {
		printTable(reports)
	}

	if failures > 0 {
		os.Exit(1)
	}
	return nil
}

func printTable(reports []scanner.Report) {
	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "TARGET\tVERSION\tNEGOTIATED\tPQ\tHYBRID\tCLASSICAL\tEXPIRES")
	for _, r := range reports {
		version := r.TLSVersion
		if version == "" {
			version = "unreachable"
		}
		group := r.NegotiatedGroup
		if group == "" {
			group = "-"
		}
		expires := r.NotAfter
		if expires == "" {
			expires = "-"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%t\t%t\t%t\t%s\n",
			r.Target, version, group, r.PostQuantum, r.SupportsHybrid, r.SupportsClassical, expires)
		if r.Error != "" {
			fmt.Fprintf(w, "  error: %s\n", r.Error)
		}
	}
	_ = w.Flush()
}
