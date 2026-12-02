---
part: "Part IV - Building HADES"
number: 19
title: "Telemetry That Proves Something"
subtitle: "Counting what was negotiated, and why the obvious metric is the wrong one"
---

# Chapter 19: Telemetry That Proves Something

## 19.1 The metric that is always wrong

The obvious metric for a post-quantum migration is the percentage of
connections that are protected. Every organisation has this number somewhere,
and in most organisations it is derived from something other than the
connection itself.

The usual derivations are all approximations of the same mistake.

**The configuration is read.** If the server is configured with the hybrid
group, the number of protected connections is assumed to be the number of
connections. It is not: a client that offers no post-quantum group, a hardened
group list that overrides the configuration, or an intermediary that strips the
extension all produce classical connections on a server that is configured for
hybrid ones.

**The client population is sampled.** A browser sends a hybrid group by default,
so a measurement taken from browsers reports a number that is a property of the
browsers in the sample and of nothing else.

**The aggregate is read from the network.** A packet capture tells you what
crossed the wire on the path you captured. It tells you nothing about the paths
you did not capture, which are the paths most likely to be different.

Each of these produces a number that is defensible in a slide and wrong in an
audit. The measurement has to come from the connection state, at the point
where the negotiation actually happened.

## 19.2 The counters

The telemetry package holds six numbers.

**@@hades_handshakes_total@@** counts completed handshakes, of any kind.

**@@hades_handshakes_post_quantum_total@@** counts completed handshakes whose
negotiated group contained a post-quantum component.

**@@hades_handshakes_classical_total@@** counts completed handshakes whose
negotiated group was classical.

**@@hades_handshakes_rejected_total@@** counts handshakes refused by policy.

**@@hades_handshakes_by_group_total@@** counts completed handshakes by the exact
group negotiated, labelled.

The ratio of the second to the first is the number a migration is judged on.
The labelled series is the number a migration is *diagnosed* with: when the
ratio drops, the label distribution says which group the connections fell back
to.

## 19.3 Why the counter is per connection and not per request

A TLS 1.3 connection carries many requests over one handshake. Counting
requests would inflate the number and hide the handshake rate, which is the
quantity that determines the byte cost and the fragmentation risk described in
Chapter 13.

Counting handshakes is also the honest unit for the security question. The
protection is established at the handshake and it applies to the connection. A
million requests over one handshake are protected by one key exchange, and a
thousand handshakes are protected by a thousand.

## 19.4 The listing

{{listing internal/telemetry/telemetry.go}}

## 19.5 The tests

{{listing internal/telemetry/telemetry_test.go}}

## 19.6 Reading the code

Three properties are worth noting.

**The classification is derived from the registry, not from a hard-coded
list.** The telemetry asks the policy package whether a group is post-quantum,
which means that adding a group to the registry changes the classification
automatically. There is no second place to update and therefore no way for the
two to disagree.

**Unknown groups are counted as classical.** If a connection negotiates a group
the registry does not know, it is counted as classical rather than as
post-quantum. This is the conservative direction: an unknown group is assumed
to be unprotected until somebody says otherwise. The counter also records it
under the label "unknown", so an unknown group is visible as a distinct
population rather than being silently folded into the classical total.

**The exposition format is generated from the same snapshot as the JSON.** The
Prometheus output and the JSON snapshot are two renderings of one state, so
they cannot disagree, and a dashboard cannot show a number the API does not.

## 19.7 What to do with the numbers

**The ratio is the coverage figure.** A migration that reports 40% of
connections protected has a specific, defensible statement, and it is more
useful than any survey figure because it is measured.

**The labelled series finds the problem.** If the ratio drops on a Tuesday, the
labels say whether the connections moved to X25519, to P-256, or to something
unexpected, and that is the beginning of the diagnosis in Chapter 24.

**The refusal counter is a migration work list.** Every refusal is a client or
a path that could not speak post-quantum, and the volume of refusals per source
is the list of things that need upgrading.

**The comparison against the scanner is the audit.** The scanner measures what
is offered at a point in time; the telemetry measures what is negotiated over
a period. If the two disagree, the disagreement is the finding.

## 19.8 A note on what is not counted

The counters do not measure several things that people expect them to measure,
and the omission is deliberate.

**They do not measure the certificate's algorithm.** That is the scanner's
business, and it is a different question from what the key exchange used. A
connection can be perfectly protected against a quantum attacker in its key
exchange and still be authenticated by a classical signature that will break
eventually, and a single counter cannot express both.

**They do not measure the upstream leg.** The sidecar measures what it
terminates. The connection it makes to the application is governed by the
runtime's defaults, and measuring it would require the upstream to cooperate.
This is an honest limitation of the metric, and Chapter 22 covers the
deployment patterns in which the internal leg is protected explicitly.

**They do not measure anything about the peer's identity.** The identity
channel in Chapter 21 is verified by the peer, not by the sidecar, and the
sidecar's counters say nothing about whether the peer pinned the right
fingerprint.
