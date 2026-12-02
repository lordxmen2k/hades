---
part: "Part III - The Market"
number: 12
title: "The Measured State"
subtitle: "What the numbers say, from the instruments that produced them"
---

# Chapter 12: The Measured State

## 12.1 The only kind of number that matters

Deployment facts are measured, not surveyed. A survey tells you what a
population believes or intends. A measurement tells you what a population does.
In this field the gap between the two is not a nuance; it is the whole problem,
because the dominant failure mode of a post-quantum migration is an estate that
believes it has migrated.

The instruments that measure deployment are of three kinds: the content delivery
networks that see the traffic, the scanners that probe endpoints, and the
telemetry that servers export. This chapter works through what each of them
actually says, and where each of them is wrong.

## 12.2 The edge, measured

Cloudflare has tracked aggregate client support for post-quantum encryption on
its Radar since April 2024, chronicling its growth from under three percent at
the start of 2024 to over sixty percent by February 2026. [19]

By September 2026 the same instrument reported about seventy percent of
browser-generated traffic hitting Cloudflare's network as protected with hybrid
ML-KEM, and separately reported that the percentage of origins supporting
post-quantum key exchange algorithms had grown from half a percent to 12.8
percent. The same post reported that just about fifteen percent of the origins
that Cloudflare connects to use hybrid ML-KEM. [18]

Those three numbers are usually quoted as if they were the same measurement. They
are not, and the difference is the most important number in this chapter.

**Seventy percent** is the share of *browser traffic* that is protected. The
denominator is requests, and every major browser contributes a post-quantum
group by default, so this number rises automatically as browser versions roll
out and says nothing about the servers.

**12.8 percent** is the share of *scanned origins* that support a post-quantum
group. The denominator is servers probed by Cloudflare's automated TLS scanner,
which probes TLS 1.3-compatible origins and aggregates the results daily. The
post is careful about the distinction: the scanner tests for support rather than
for the origin's specific preference, so an origin that supports the group but
does not prefer it counts as supporting it. [18]

**Fifteen percent** is the share of origins Cloudflare actually connects to
using hybrid ML-KEM. The denominator is the origins the network reaches in
production, which is a different and smaller population than the scanned set.

The correct reading is that the edge is done and the origin leg is not, and that
the gap between the two is not a rounding difference but a structural one.

## 12.3 The origin gap, and why the numbers disagree

Two further observations from the same reporting explain why origin figures vary
so much between sources and dates.

Cloudflare describes the default behaviour of upgrading to a post-quantum key
exchange by retrying the handshake against origins that do not support it as
safe but as adding unnecessary latency, for reasons that are specific: the
client waits for the first handshake to fail before retrying, and the second
attempt carries the larger ClientHello. [18]

This retry behaviour has a consequence for measurement that is easy to miss. An
origin that does not support post-quantum is not unreachable and is not broken.
It is served, by a retry, with added latency and doubled handshakes. A scanner
that checks only reachability will report it as healthy. A scanner that reads
the negotiated group will report it as classical, which is the truth that
matters.

And because the retry is invisible in aggregate traffic statistics, the
proportion of connections protected by a given network is systematically
optimistic relative to the proportion of *servers* that could be protected. Any
dashboard that reports the first number is, whether or not it says so, a
measurement of client behaviour rather than of server readiness.

## 12.4 The browser side, from the specification

The browser default is not a survey and can be checked against implementation
records.

Chrome enabled the pre-standard hybrid group on the desktop in version 124 in
April 2024 and switched to the standardised X25519MLKEM768 group in version 131
in November 2024. The two use different TLS code points and are not
wire-compatible, which matters when reading coverage data from before 2025.
Firefox added the standardised group in version 132 in October 2024. The Apple 26
releases offered it by default in September 2025. [17]

The IANA registry now marks the pre-standard codepoint obsolete, retained only
for historical parsing, which is why it should never be deployed on new
systems. [36]

## 12.5 The library and runtime layer, from the documentation

The Cloudflare third-party support matrix, which tracks the algorithms Cloudflare
has deployed across software categories, is the most useful single artefact for
this purpose. [36]

| Component | Key agreement | Signatures |
|---|---|---|
| OpenSSL | Default from 3.5.0; SecP256r1MLKEM768 and curveSM2MLKEM768 added in 3.6.0 | ML-DSA-44, ML-DSA-65, ML-DSA-87 from 3.5.0 |
| Go | Default from 1.24 | Internal implementation in 1.26; public crypto/mldsa proposed for 1.27 |
| OpenJDK | Default from Java 27 under JEP 527 | ML-DSA APIs from Java 24 under JEP 497, not yet integrated into javax.net.ssl |
| Node.js | Via bundled OpenSSL 3.5 | Via bundled OpenSSL 3.5 |
| aws-lc-rs | ML-KEM via aws_lc-rs::kem | ML-DSA-44, ML-DSA-65, ML-DSA-87 via unstable::signature |
| CIRCL | ML-KEM-512, ML-KEM-768, ML-KEM-1024 | ML-DSA-44, ML-DSA-65, ML-DSA-87 |
| RustCrypto | ml-kem crate | ml-dsa crate |

Two rows in that table deserve comment.

Java's position is the interesting one, because it is the most widely deployed
runtime in enterprise estates and because it illustrates a failure mode that is
not about cryptography. Java 24 provides ML-DSA APIs but does not integrate them
into the TLS stack, so a Java service that wants post-quantum signatures cannot
get them from the standard library. Java 27 fixes key agreement. Signatures
remain a matter of a different library.

The Go row shows the same pattern in a different form. Key agreement is enabled
by default in Go 1.24, while the ML-DSA package remains a proposal for a
future release. The consequence for an operator is that a Go service gets
post-quantum confidentiality from a version upgrade and gets nothing for
signatures.

## 12.6 The configuration drift, measured

The single most useful measurement in this book is also the cheapest to make,
and it is the one this book's scanner exists to take.

After a library upgrade, the most common reason a server still negotiates a
classical group is a hardened group list in the server configuration that
overrides the new library default. The canonical example is an nginx
directive naming only X25519 and the NIST curves, which silently selects
classical X25519 even though the client offered the hybrid group. Apache
httpd, HAProxy and Java have their equivalents, and the failure is invisible in
most monitoring because the connection still succeeds. [37]

The practical consequence is that a migration measured by library version is
measuring the wrong thing. A migration measured by negotiated group is
measuring the right thing, and the difference between the two is the difference
between an estate that has been upgraded and an estate that is protected.

## 12.7 What the numbers support

Pulling the measurements together, four statements are supported by evidence and
five are not.

**Supported.** The edge is largely protected by default. The origin leg is
largely not. The libraries support the required algorithms. The dominant
residual failure is configuration, not capability. And the measurement
instruments exist and are public.

**Not supported.** That a given estate is protected, absent a measurement of
that estate. That a certificate ecosystem exists. That post-quantum readiness is
increasing, absent a longitudinal study of the same population; the one
longitudinal signal available points the other way, as Chapter 14 discusses. That
the cost of post-quantum is significant, which is the opposite of what the
measurements show. And that any of this can be inferred from a configuration
review.

## 12.8 The measurement plan

The chapter ends with the shortest useful summary of the whole book: the
transition's progress is a measurement problem, and the measurement is cheap.

Three instruments, in order of cost.

**A probe.** One TLS connection per endpoint, with the client restricted to a
single group, reading the negotiated group back from the connection state. This
costs one handshake per endpoint and produces a definitive answer about that
endpoint.

**A server-side counter.** The sidecar's own metric, incremented once per
completed handshake with the group that was negotiated. This costs nothing and
produces a continuous answer about the traffic that actually arrives.

**A pinned identity.** One ML-DSA-65 key pair per service, published and pinned.
This costs a key generation and produces a durable answer about identity.

An estate that has all three has a defensible statement about its own state, and
that statement is the one an auditor, a regulator or an adversary will ask for.
