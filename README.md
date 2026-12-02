# HADES

**H**ybrid **A**gile **D**rop-in **E**phemeral **S**overeign.

Drop-in post-quantum security for web servers and applications.

HADES is a small set of Go components that move a server estate onto
post-quantum key exchange without rewriting the applications behind it. It
terminates TLS 1.3 in front of software that cannot be changed, prefers the
post-quantum hybrid group `X25519MLKEM768`, refuses downgrades on request,
measures the group that was actually negotiated on every connection, and
carries an ML-DSA-65 identity channel for the case where the public web PKI
cannot supply a quantum-safe certificate.

This repository accompanies the book:

> *Welcome to HADES: Drop-In Post-Quantum Security for Web Servers and
> Applications: Hybrid Key Exchange, Quantum-Safe Identity, and Cryptographic
> Agility in Practice*
> DOI: [10.5281/zenodo.24758826](https://doi.org/10.5281/zenodo.24758826)

The book is built from source in [book/manuscript](book/manuscript): 26 chapters
in five parts, 43,312 words, with a glossary, a standards dossier, an algorithm
parameter reference, a command reference, an annotated bibliography and an
index. The built PDF is at [book/welcome-to-hades.pdf](book/welcome-to-hades.pdf),
175 pages. Every code listing in the book is expanded from this repository at
build time, so the book and the code cannot drift apart.

## Why this exists

Three facts shape the design.

1. **The edge is solved; the origin leg is not.** Major browsers negotiate
   `X25519MLKEM768` by default, and content delivery networks terminate that
   handshake for a large share of Internet traffic. What is left is the
   connection between the edge and the application, where the origin server
   still negotiates a classical group. That is the leg HADES sits on.

2. **There is no quantum-safe certificate yet.** As of September 2026 no
   certificate authority issues a post-quantum certificate that a major browser
   root programme trusts. Key exchange can be upgraded today; identity cannot,
   unless the operator issues and pins one out of band.

3. **The algorithm you deploy may not be the algorithm you keep.** On
   30 November 2026 Anthropic released four papers, with a Lean 4
   formalisation, showing a quantum algorithm asymptotically faster than known
   attacks on the problems behind ML-KEM and ML-DSA. It is not practical
   against the deployed parameter sets, but it lowers long-term confidence in
   structured lattices. The Cryptography Incident Review Group responded by
   asking for hybrids across different mathematical foundations and for
   systems in which a scheme can be replaced quickly.

A product that hard-codes one algorithm will have to be rewritten when the
next result arrives. A product that treats the algorithm as policy will only
need a configuration change.

## The three commands

### `hades` - the sidecar

Terminates TLS 1.3 in front of an application and proxies to it.

```console
$ hades --listen 127.0.0.1:8443 --upstream http://127.0.0.1:8080 --self-signed
```

Useful flags:

| Flag | Meaning |
|---|---|
| `--groups` | Key exchange groups in server preference order, comma separated |
| `--require-pq` | Refuse connections that cannot negotiate a post-quantum group |
| `--cert` / `--key` | Serving certificate and key |
| `--admin` | Address for `/hades/healthz` and `/hades/metrics` |
| `--log-format` | `text` or `json` |

With `--require-pq`, a client that offers only classical groups cannot
complete the handshake at all:

```console
$ hades-scan --groups X25519 127.0.0.1:8444
TARGET          VERSION      NEGOTIATED  PQ     HYBRID  CLASSICAL  EXPIRES
127.0.0.1:8444  unreachable  -           false  false   false      -
  error: remote error: tls: handshake failure
```

### `hades-scan` - the measurement

Answers one question about an endpoint: is the connection post-quantum today.
The probe dials with a client restricted to a single group and reads the
negotiated group back from the TLS connection state, so the answer is measured
rather than inferred from configuration.

```console
$ hades-scan example.com:443
TARGET          VERSION  NEGOTIATED      PQ    HYBRID  CLASSICAL  EXPIRES
example.com:443 TLS 1.3  X25519MLKEM768  true  true    true       2027-01-14T09:21:44Z
```

Exit status is 1 when a target is unreachable or, with `--require-pq`, when a
target does not negotiate a post-quantum group. That makes it usable as a
deployment gate in CI.

### `hades-id` - the identity channel

Issues an ML-DSA-65 identity, signs documents with it and verifies signatures
against a pinned fingerprint. The private key never leaves the operator.

```console
$ hades-id keygen --private hades.key.json --public hades.pub.json
identity sha256:aeef3caea299775bf52f71b8815d924af59004e302902da8e5f39d4e53ab9d18

$ hades-id sign --private hades.key.json --document release.bin --out release.sig.json
$ hades-id verify --public hades.pub.json --document release.bin --signature release.sig.json
valid: sha256:aeef3caea299775bf52f71b8815d924af59004e302902da8e5f39d4e53ab9d18 signed release.bin
```

## Design commitments

**Hybrid.** Classical and post-quantum components run together, so a
connection survives the failure of either assumption. `X25519MLKEM768`
pairs X25519 with ML-KEM-768 and is the group IETF standardised in RFC 10024.

**Agile.** The algorithm lives in policy, not in compiled code. The group
list, the requirement for post-quantum negotiation and the refusal of
downgrades are all runtime configuration, so a new standard is a new group
name rather than a new release. The same policy layer already names the NIST
code-based alternative, HQC, whose FIPS 207 is still in development, so a
second mathematical family can be switched in when it exists.

**Drop-in.** The sidecar needs no application change, no rebuild and no
library upgrade. The most common reason an upgraded server still negotiates a
classical group is a hardened group list in the server configuration, so the
scanner measures the negotiated group instead of trusting the configuration.

**Ephemeral.** Every connection uses fresh key material, so traffic captured
today is not decryptable later by an adversary who later breaks the classical
key exchange. This is the harvest-now, decrypt-later problem, and it is the
reason key exchange is the first thing to move.

**Sovereign.** Keys and trust stay with the operator. HADES does not ask a
third party to add a root to a list, and it does not require a certificate
authority to act first.

## Standards this implements

| Area | Reference |
|---|---|
| ML-KEM-768, ML-DSA-65, SLH-DSA | NIST FIPS 203, FIPS 204, FIPS 205 |
| Transition deadlines and deprecation dates | NIST IR 8547 (October 2026) |
| TLS 1.3 hybrid key exchange groups | RFC 10024, RFC 9954, RFC 9794 |
| Hybrid construction terminology | RFC 9794 |
| US federal migration deadlines | Executive Order 14412, OMB Memorandum M-26-15 |
| Post-quantum cryptography in OpenPGP | RFC 9980 |

## Requirements

- Go 1.27 or later. The `SecP256r1MLKEM768`, `SecP384r1MLKEM1024` and
  `MLKEM1024` groups are available from Go 1.26 and 1.27 respectively.
- No CGO. The only third-party dependency is CIRCL, for ML-DSA-65.

## Build and test

```console
$ make test
$ make build
$ ./bin/hades-scan --require-pq example.com:443
```

## What this does not cover

HADES is a transport and identity layer. It does not implement post-quantum
signatures for SSH host keys, S/MIME or CMS, IKEv2, or artifact and package
signing. Those protocols have no deployed post-quantum path yet, and their
standardisation work is tracked in the book.

## License

Apache License 2.0. See [LICENSE](LICENSE).
