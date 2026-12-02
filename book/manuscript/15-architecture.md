---
part: "Part IV - Building HADES"
number: 15
title: "Architecture"
subtitle: "The sidecar model, and the reasoning behind it"
---

# Chapter 15: Architecture


{{figure fig-05-architecture.svg|The HADES sidecar}}


## 15.1 The problem the architecture solves

The constraint identified in Part I is that the systems needing protection are
the ones that cannot be rebuilt. An application written in a language whose
runtime has no post-quantum support, or an appliance whose firmware is fixed, or
a service whose owner will not schedule a rewrite before the compliance date,
will still be there in 2030. If the migration requires a change inside those
systems, the migration does not happen.

So the architecture has one non-negotiable property: **the protected boundary
must be somewhere other than inside the application**. Everything else follows.

## 15.2 The sidecar

The design is a sidecar. A process runs alongside the application, terminates
the TLS connection on the application's behalf, forwards the decrypted request
over the local network, and forwards the response back. The application is
unaware of the migration. It sees an ordinary HTTP client on the loopback
interface, exactly as it did before.

§§§
                    internet
                       |
        +--------------+--------------+
        |  hades sidecar              |   TLS 1.3
        |  terminates, proxies,       |   X25519MLKEM768 preferred
        |  measures                   |   records negotiated group
        +--------------+--------------+
                       |  loopback, plaintext or TLS
        +--------------+--------------+
        |  application (unchanged)     |
        +-----------------------------+
§§§

Three consequences follow from putting the boundary there, and they are the
reason the design is what it is.

**The application needs no cryptography at all.** It does not need to link a
library, upgrade a runtime, understand a key exchange, or change a
configuration. It receives bytes on a socket. This is what makes the drop-in
property real rather than aspirational.

**The policy lives in one place.** Every connection the sidecar terminates is
governed by the same policy, and changing the policy changes the estate's
behaviour without a deployment of anything except the sidecar. This is the
agility property, and it is a direct consequence of where the boundary sits.

**The measurement is complete.** Because every protected connection passes
through the sidecar, every protected connection is measured. There is no
sampling, no inference from configuration, and no gap between the policy and
the enforcement point.

## 15.3 Components

The implementation is five packages, and the dependency graph runs strictly
downward.

**@@internal/policy@@** owns the group registry and the algorithm policy. It
knows the name of every supported key exchange group, its TLS curve identifier,
whether it is post-quantum, whether it is hybrid, and which mathematical family
it belongs to. It validates a policy and resolves it into a curve preference
list. It knows nothing about TLS connections, proxies or metrics, and it is the
only package that names an algorithm.

**@@internal/proxy@@** owns termination, forwarding and accounting. It builds
the TLS configuration from a policy, wraps the listener so that the negotiated
group is observable, proxies to the upstream, and records the group for every
completed handshake.

**@@internal/telemetry@@** owns the counters. It counts handshakes by group,
separates post-quantum from classical, counts refusals, and renders both a JSON
snapshot and a Prometheus exposition.

**@@internal/scanner@@** owns measurement of *other* endpoints. It dials with a
client restricted to a single group, reads the negotiated group from the
connection state, and reports what the endpoint actually does.

**@@internal/identity@@** owns the quantum-safe identity channel. It generates
ML-DSA-65 key pairs, signs documents, verifies signatures, and computes the
fingerprint that a peer pins.

**@@internal/hybrid@@** owns a standalone hybrid key encapsulation mechanism
that is not used by the transport path, and exists so that the combination rule
is available, testable and documented in one place for the cases where a
protocol needs a hybrid that the TLS stack does not provide.

The dependency graph is acyclic and one-directional: policy sits at the bottom,
telemetry and identity sit beside it, proxy and scanner sit above, and the
command line sits at the top. Nothing in the lower layers imports anything from
the upper ones, which is what allows the policy and telemetry packages to be
tested in isolation and the scanner to be reused by the sidecar's own
operations tooling.

## 15.4 The three commands

**@@hades@@** is the sidecar. It terminates TLS, proxies to the upstream,
enforces the policy, and exports metrics.

**@@hades-scan@@** is the measurement instrument. It probes one or more
endpoints and reports, per endpoint, the TLS version, the negotiated group,
whether that group is post-quantum, whether the endpoint supports the hybrid
group at all, whether it supports a classical group, and the certificate's
subject, issuer, expiry and public key algorithm. It exits non-zero when a
target is unreachable, or when a target is not post-quantum and the caller
asked for that to be a failure.

**@@hades-id@@** manages identity. It generates key pairs, signs documents,
verifies signatures and prints fingerprints.

The split matters. A migration is not a deployment task, it is a measurement
task that ends in a deployment task, and the two need different tools with
different privileges. The scanner needs nothing but network access. The
identity tool needs the private key and should be run in a controlled
environment. The sidecar needs neither.

## 15.5 What the design deliberately does not do

Four omissions are design decisions, not gaps.

**It does not terminate for the client.** The sidecar protects inbound
connections. Outbound connections from the application are the application's
business, and upgrading them requires either a library the application can
link, an intercepting proxy that the application's trust store must accept,
which is a worse problem than the one it solves, or an agent on the client
side, which is a different product with a different trust model.

**It does not issue certificates.** Chapter 9 sets out why, and the short
version is that the certificate ecosystem cannot serve anyone yet and that
pretending otherwise would produce a product that fails on contact with a
browser.

**It does not implement ML-DSA in the TLS stack.** The Go runtime does not
integrate ML-DSA into its TLS package, and this book's sidecar does not attempt
to. The identity channel provides post-quantum authentication on its own terms,
as a pinned document, rather than as a certificate.

**It does not hide the migration.** There is no attempt to make a post-quantum
connection look like a classical one. The handshake is larger and it is
identifiable, and pretending otherwise would defeat the purpose of the
measurement, which is to make the state of the estate legible.

## 15.6 The threat model

The sidecar assumes that the network between it and the application is trusted,
because it has to be: the sidecar decrypts traffic on that link. The trusted
computing base is therefore the host.

This assumption has consequences that should be stated rather than assumed away.
The sidecar holds the serving private key in memory, so the host is in the
trusted base. The sidecar's plaintext traffic to the upstream is plaintext, so
any local observer with access to the loopback or the host network is in the
trusted base. A compromise of the host compromises the confidentiality of the
traffic the sidecar protects, exactly as a compromise of a TLS-terminating load
balancer compromises the traffic it terminates.

The mitigation is the ordinary one, and it is not novel: run the sidecar with
minimal privilege, on a host that is already hardened, with the loopback
connection restricted to the application, and with the metrics endpoint bound to
a management interface.

What the sidecar does protect against is the adversary who records traffic on
the network and waits. The hybrid key exchange makes that traffic
unrecoverable even after a quantum computer exists, and the ephemeral key
material means there is no session key sitting on disk for the adversary to
collect in the meantime.

## 15.7 The property that makes the rest work

One property distinguishes a migration programme that completes from one that
stalls, and it is not the cryptography.

**The programme can see itself.**

An estate that measures its own protection continuously can answer the question
that every migration is eventually asked, which is how far along it is. An
estate that does not measure it answers that question by surveying its
intentions, and the answer is wrong.

Every component in this design exists to produce that measurement: the
telemetry counts what was negotiated, the scanner probes what is offered, the
identity channel pins what is trusted, and the policy governs what is
acceptable. The cryptography is the easy part, and it was solved by other
people in 2024. The measurement is the part that has to be built, and it is the
part this book is about.
