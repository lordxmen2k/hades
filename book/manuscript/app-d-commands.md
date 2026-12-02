---
part: "Appendices"
number: "D"
title: "Command Reference"
---

# Appendix D: Command Reference

## D.1 hades

The sidecar. Terminates TLS 1.3, proxies to the upstream, enforces the policy
and exports metrics.

| Flag | Default | Meaning |
|---|---|---|
| --listen | 127.0.0.1:8443 | Address on which TLS is terminated |
| --admin | 127.0.0.1:9090 | Address for the health and metrics endpoints |
| --upstream | required | URL of the application the sidecar protects |
| --cert | none | Serving certificate file |
| --key | none | Serving private key file |
| --self-signed | false | Generate an ephemeral serving certificate |
| --groups | X25519MLKEM768,X25519,P-256 | Key exchange groups in server preference order |
| --require-pq | false | Refuse connections that cannot negotiate a post-quantum group |
| --log-format | text | Log format, text or json |

The environment variable @@HADES_DEBUG@@ raises the log level to debug.

Admin endpoints: @@/hades/healthz@@ returns a fixed string, and
@@/hades/metrics@@ returns the Prometheus exposition.

Exit status is zero on a clean shutdown following an interrupt, and one on a
configuration error.

## D.2 hades-scan

The measurement instrument.

| Flag | Default | Meaning |
|---|---|---|
| --json | false | Emit JSON instead of a table |
| --require-pq | false | Exit non-zero unless every target negotiates a post-quantum group |
| --timeout | 10s | Per-target timeout |
| --server-name | empty | Override the SNI and certificate name |
| --groups | X25519MLKEM768,X25519 | Client key exchange groups in preference order |

Exit status is zero when every target was reachable and met the
post-quantum requirement, and one otherwise.

## D.3 hades-id

The identity channel.

| Subcommand | Flags | Meaning |
|---|---|---|
| keygen | --private, --public, --valid-for | Create an ML-DSA-65 key pair and publish the public half |
| sign | --private, --document, --out | Produce a detached signature over a document's digest |
| verify | --public, --document, --signature | Verify a detached signature against a pinned identity |
| fingerprint | --public | Print the fingerprint of a published identity |

The private identity file is written with owner-only permissions and must never
be published.

## D.4 Environment and exit codes

| Situation | hades | hades-scan | hades-id |
|---|---|---|---|
| Success | 0 | 0 | 0 |
| Configuration error | 1 | 2 | 2 |
| Target unreachable or failing the requirement | n/a | 1 | n/a |
| Verification failure | n/a | n/a | 1 |

## D.5 Building from source

§§§bash
git clone https://github.com/lordxmen2k/hades.git
cd hades
make test
make build
./bin/hades-scan --require-pq example.com:443
§§§

The build requires Go 1.27 or later, and no CGO. The only third-party
dependency is CIRCL, for ML-DSA-65.
