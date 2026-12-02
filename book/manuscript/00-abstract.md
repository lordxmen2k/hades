---
title: "Abstract"
---

# Abstract

The cryptographic transition to post-quantum algorithms is not a standards problem
anymore. The algorithms are fixed, the transport-layer hybrids are standardised, and
the browsers have shipped. What remains is an execution problem with three very
different frontiers. Key exchange at the public edge of the network is largely
finished. Server identity is blocked, because no certificate authority yet issues a
post-quantum certificate that a major browser root programme trusts. Long-lived
signing, covering code, documents, firmware and mail, has barely begun. On 30
November 2026 the industry received a live demonstration of why the third problem
matters more than the first: an algorithm developed with machine assistance lowered
long-term confidence in the mathematical family that the current standards depend on,
without breaking anything in production.

This book is about building the transition for the long tail: the web servers,
internal services and applications that will never adopt post-quantum cryptography
inside their own runtime, and whose operators will not rewrite them to do so. It
presents HADES, a small system of three components that attacks that problem
directly. A sidecar terminates TLS 1.3 in front of an application that cannot be
changed, prefers the hybrid group X25519MLKEM768, and can refuse clients that
cannot negotiate a post-quantum group at all. A scanner measures, rather than
assumes, whether an arbitrary endpoint is protected, which is the only way to find
the servers whose configuration silently overrides their own upgraded library. An
identity channel issues and verifies ML-DSA-65 identity documents that a peer can
pin out of band, which is the only available answer to a certificate ecosystem that
cannot yet issue one.

Throughout, the argument is that cryptographic agility, not any particular algorithm,
is the durable engineering requirement, and that agility is a property of policy and
measurement rather than of code. The book derives the design from the standards and
the measurements, presents the implementation in full, and ends with the operating
material required to run the transition on a real estate: runbooks, failure modes, a
calendar to 2035, and policy templates.
