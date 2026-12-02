# HADES architecture

## The problem in one paragraph

A server estate cannot be upgraded by changing every application at once.
Key exchange can be upgraded in front of the applications; identity cannot,
because the public web PKI has no post-quantum root to issue from. HADES
therefore splits the work into a transport layer that can be deployed today
and an identity layer that is independent of the public root programmes, and
makes the algorithm choice a runtime policy decision in both.

## Components

```
            internet
               |
   +-----------+-----------+
   |  hades (sidecar)      |   TLS 1.3, X25519MLKEM768 preferred
   |  internal/proxy       |   records the negotiated group
   +-----------+-----------+
               |
   +-----------+-----------+
   |  upstream application  |   unchanged, unaware of post-quantum
   +------------------------+
```

| Package | Responsibility |
|---|---|
| `internal/policy` | Group registry, policy validation, server-preference selection |
| `internal/proxy` | TLS termination, upstream proxying, handshake accounting |
| `internal/telemetry` | Negotiation counters and Prometheus exposition |
| `internal/scanner` | Behavioural post-quantum probe for arbitrary endpoints |
| `internal/identity` | ML-DSA-65 identity documents, detached signatures, pinning |
| `internal/hybrid` | Standalone X25519 plus ML-KEM-768 hybrid KEM |

## Negotiation accounting

The counter is fed from `tls.ConnectionState.CurveID`, which Go exposes on
both the client and the server side of a completed handshake. The value is
measured, not inferred from the configured preference list.

A connection that completes a handshake but never carries an HTTP request,
which is exactly what a scanner probe is, is counted when the connection
closes. Both paths are covered by tests in `internal/proxy`.

## Identity without a root programme

`hades-id keygen` produces an ML-DSA-65 key pair. The published half is a
small JSON document containing the algorithm, the validity window, the
encoded public key and the SHA-256 fingerprint. `hades-id sign` produces a
detached signature over the SHA-256 digest of a document. `hades-id verify`
checks the digest, the signature and the fingerprint before returning success.

Trust is established by pinning the fingerprint out of band, the same model
TUF and Sigstore use for key rotation. The operator publishes the identity
document wherever the peer already trusts the host key distribution, and the
peer verifies it before trusting the endpoint.

This is deliberately not a certificate. It does not replace the transport
certificate and it does not claim to. It covers the part that certificates
cannot cover yet.

## The hybrid KEM library

`internal/hybrid` implements a standalone hybrid key encapsulation:
X25519 ECDH combined with ML-KEM-768, with the shared secret derived by
HKDF-SHA256 over the concatenation of the two component secrets. The
post-quantum secret comes first, matching the ordering RFC 10024 uses for the
TLS 1.3 `X25519MLKEM768` group.

One behaviour deserves attention. ML-KEM follows the implicit rejection rule
of FIPS 203: a ciphertext that fails its integrity check produces a *different*
shared secret rather than an error. A tampered ciphertext is therefore
detected by the caller comparing the two shared secrets, exactly as TLS
detects a modified handshake by comparing the Finished message. The tests
assert that behaviour rather than expecting an error.

## Algorithm agility

The group registry maps names to TLS curve identifiers, and the policy layer
resolves a configuration into a curve preference list. Adding an algorithm is
adding a name to the registry. The NIST code-based alternative to ML-KEM,
HQC, is named ahead of its standard so that the switch is a configuration
change when FIPS 207 is published, and the registry is the only place that
needs to know about it.

The hybrid group list is the safety net: a connection protected by ML-KEM
alongside a classical algorithm survives the failure of either one. When a
second mathematical family is available, the same mechanism protects against a
break in lattices themselves.

## Standards basis

- NIST IR 8547, *Transition to Post-Quantum Cryptography Standards*,
  October 2026. Fixes the deprecation of quantum-vulnerable public-key
  algorithms after 2030 and their disallowance after 2035, and recommends
  ML-KEM-768 as the default parameter set.
- RFC 10024, *Post-Quantum Traditional (PQ/T) Hybrid Key Agreement Mechanisms
  for TLS 1.3*, August 2026. Standardises `X25519MLKEM768`,
  `SecP256r1MLKEM768` and `SecP384r1MLKEM1024`.
- RFC 9954, *Hybrid Key Exchange in TLS 1.3*, July 2026.
- RFC 9794, *Terminology for Post-Quantum Traditional Hybrid Schemes*.
- Executive Order 14412 of 22 June 2026 and OMB Memorandum M-26-15 of
  24 June 2026, which set the federal migration deadlines.
- Cryptography Incident Review Group, *Initial Assessment of Anthropic's
  Findings on Lattice Cryptography*, 30 November 2026, which asks for
  hybrids across different mathematical foundations, the highest security
  level each application can support, and agile systems in which a scheme can
  be replaced quickly.

## Measured behaviour

A local run of the sidecar with a hybrid-capable client and a classical
client produces:

```
TARGET          VERSION  NEGOTIATED      PQ    HYBRID  CLASSICAL  EXPIRES
127.0.0.1:8443  TLS 1.3  X25519MLKEM768  true  true    true       2027-12-02T18:59:27Z
127.0.0.1:8443  TLS 1.3  X25519          false true    true       2027-12-02T18:59:27Z
```

The first line is the Go client, which prefers the hybrid group. The second
is a client restricted to X25519, which shows the classical fallback still
working for legacy peers. With `--require-pq` the same classical client is
refused at the handshake.

The cost of the hybrid group is in bytes, not cycles. ML-KEM-768 uses a
1,184-byte encapsulation key and a 1,088-byte ciphertext, so the TLS 1.3
ClientHello grows from 288 bytes to 1,466 bytes and the handshake from 4,345
bytes to 6,646 bytes. Measured handshake latency moves from a median of
5.547 ms to 6.495 ms, an effect size below the run-to-run variance of the
measurement itself.
