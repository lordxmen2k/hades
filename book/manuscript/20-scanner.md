---
part: "Part IV - Building HADES"
number: 20
title: "The Scanner"
subtitle: "Probing an estate for quantum exposure, and believing the answer"
---

# Chapter 20: The Scanner


{{figure fig-07-scanner.svg|Three probes, three different questions}}


## 20.1 The question

One question, asked of one endpoint: is a connection to this endpoint protected
against a quantum adversary today?

The scanner answers it by connecting and observing.

## 20.2 Why the probe is behavioural

The tempting approach is to ask the server what it supports, by reading its
configuration or its documentation or its vendor's roadmap. All three are
reliable descriptions of intention and unreliable descriptions of behaviour.

The alternative is to connect and see what happens, which is what the scanner
does, in two parts.

**The primary probe** connects with the client's own preference order, hybrid
first, and reads the negotiated group from the TLS connection state. This answers
the question as the estate experiences it: with a modern client, what is
negotiated?

**The single-group probes** connect with the client restricted to exactly one
group, first the hybrid group and then a classical one. These answer the
question the primary probe cannot: whether the endpoint *supports* the hybrid
group at all, independent of what it prefers.

The distinction matters because they can disagree, and when they do, the
disagreement is informative. An endpoint that supports the hybrid group but
negotiates X25519 with a hybrid-preferring client has a preference problem, and
the fix is configuration. An endpoint that does not support the hybrid group has
a capability problem, and the fix is a software upgrade. Both are worth
knowing, and they lead to different work.

## 20.3 What the scanner reports

Per target, the report contains the target as given, whether it was reachable,
the TLS version, the negotiated group, whether that group is post-quantum,
whether the endpoint supports the hybrid group, whether it supports a classical
group, the negotiated cipher suite, the certificate's subject, issuer, expiry
and public key algorithm, the probe duration, and the error if the target could
not be reached.

The certificate fields are included because the key exchange and the identity
are different problems, and a report that shows only the key exchange will be
read as a claim about the endpoint's overall quantum readiness. It is not. A
server that negotiates X25519MLKEM768 with a classical certificate is protected
against a quantum attacker recording today's traffic and is not protected
against a quantum attacker forging a certificate in 2045.

## 20.4 The listing

{{listing internal/scanner/scanner.go}}

## 20.5 The tests

{{listing internal/scanner/scanner_test.go}}

The test suite stands up two real TLS servers on loopback and probes them. The
first uses the Go default preferences, which prefer the hybrid group, and the
test asserts that the scanner reports the hybrid group, that it is classified
post-quantum, and that hybrid support is detected. The second server is
restricted to X25519 at the TLS configuration level, and the test asserts that
the scanner reports no hybrid support, that classical support is detected, and
that the endpoint is not classified as post-quantum.

The third test probes a closed port and asserts that the report says the
endpoint was unreachable and carries an error.

## 20.6 The verification question, and its answer

The scanner skips certificate verification. This is deliberate and it is the
single most important thing to understand about the tool's output.

The scanner is measuring a property of the key exchange. Whether the
certificate is trusted is a different property, and the two are independent: an
endpoint with a perfectly valid public certificate can negotiate a classical
group, and an endpoint with a self-signed certificate can negotiate a hybrid
group. The scanner reports the certificate's details so that an operator can
see them, and the scan is therefore not a trust check and must not be used as
one.

For a trust check, the scanner is the wrong tool, and it is worth being explicit
about why. A scanner that verified certificates would fail against every
internal endpoint with a private certificate authority, which is most of the
estate that needs migrating, and it would hide the key exchange results behind
a trust error. The separation is the correct design: measure the thing you are
migrating, and report the certificate for context.

## 20.7 Using it as a gate

The scanner exits non-zero when a target is unreachable, and, with the
post-quantum requirement set, when a target does not negotiate a post-quantum
group. That makes it usable as a deployment gate.

§§§bash
# fail the pipeline if any endpoint is not post-quantum
hades-scan --require-pq api.example.com:443 internal.example.com:8443
§§§

Two patterns are worth stating.

**A nightly sweep** over the discovered estate produces a time series. The value
of the series is not the level but the direction, and a stable estate and a
stalled estate look completely different in a time series and almost identical
in a snapshot.

**A gate in the release pipeline** for the endpoints the pipeline owns. This is
the pattern that stops the estate from regressing, because a regression is
otherwise invisible: a configuration change that removes the hybrid group from a
server's group list breaks nothing and protects nothing.

The gate should run against the estate's own endpoints rather than against a
sample, and it should be allowed to fail. A gate that is allowed to fail is a
policy; a gate that cannot fail is a report.

## 20.8 The limits

Three limits should be stated.

**The scanner sees the endpoint as it is today.** A server behind a load
balancer is probed through the load balancer. The load balancer's group
preference decides what the probe sees, and the origin behind it is invisible
to the scanner entirely. For an estate behind a content delivery network, the
scanner measures the network.

**The scanner does not measure the internal leg.** Application-to-application
traffic is not probed, because there is no endpoint to probe and the traffic
does not arrive at a boundary the scanner can reach.

**The scanner does not measure what is archived.** A perfect negotiation
protects traffic that is captured today. It does nothing about traffic that was
captured before the migration, which is why the migration's value is
proportional to how long the estate has been capturing it.
