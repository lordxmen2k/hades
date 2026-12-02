# Changelog

## 0.1.0 - 2026-12-02

Initial release.

- `hades`: TLS 1.3 sidecar with a post-quantum hybrid group preference,
  optional refusal of non-post-quantum clients, and per-connection
  negotiation telemetry.
- `hades-scan`: behavioural probe that measures whether an endpoint
  negotiates a post-quantum group, with a CI-friendly exit status.
- `hades-id`: ML-DSA-65 identity channel with detached signatures and
  fingerprint pinning, independent of the public web PKI.
- `internal/hybrid`: standalone X25519 plus ML-KEM-768 hybrid key
  encapsulation.
