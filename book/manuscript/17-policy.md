---
part: "Part IV - Building HADES"
number: 17
title: "Policy as Code"
subtitle: "The registry, the rules, and how to change an algorithm without a release"
---

# Chapter 17: Policy as Code


{{figure fig-06-policy.svg|How a policy becomes a negotiated group}}


## 17.1 The registry

The registry is the only place in the system that names an algorithm. Every
other package refers to groups through the registry, and the registry is a map
from a name to a TLS curve identifier plus three pieces of metadata: whether the
group contains a post-quantum component, whether it combines a post-quantum and
a classical algorithm, and which mathematical family it belongs to.

The families are the important metadata, because they are what makes the
portfolio in Chapter 6 expressible. A group that belongs to the lattice family
and a group that belongs to a different family are, by definition, not
vulnerable to the same cryptanalytic advance. That is the property that allows
a policy to say "prefer lattice, fall back to code-based" and to mean something
precise.

## 17.2 The policy

A policy has three fields.

**@@min_tls_version@@** is the minimum acceptable TLS version. Only 1.3 is
permitted, and the validation rejects anything else with an explanation. TLS 1.2
has no post-quantum key exchange path at all, so a policy that permits it is
permitting a protocol that cannot deliver the protection the policy is about.

**@@require_post_quantum@@** is the switch that governs downgrade. When it is
set, classical groups are removed from the effective preference list, and a
client that offers no post-quantum group cannot complete the handshake. The
failure is a handshake failure, which is visible to the client, countable by the
sidecar, and impossible to mistake for a successful classical connection.

**@@preferred_groups@@** is the server preference order. The first group in the
list that the client also supports is the one that is selected, which mirrors
the selection behaviour of the server in Go's TLS stack, and the policy package
implements that selection so that a caller can compute what will happen before
a connection is made.

## 17.3 The listing

{{listing internal/policy/policy.go}}

## 17.4 What the validation catches

The validation function is short and each check corresponds to a real failure.

**An empty preference list.** A sidecar with no groups offers nothing and
accepts nothing. The error is explicit rather than a silent fallback.

**An unknown group name.** A typo in a configuration file would otherwise be
discovered at handshake time, as a mysterious failure on one path. The
validation rejects it at load time, with the offending name in the message.

**A duplicate group.** Harmless in principle, but it indicates a
misunderstanding of what the list means, and it makes the effective preference
order ambiguous.

**Post-quantum required with no post-quantum group.** This is the
misconfiguration that matters most, because it produces a sidecar that refuses
every connection while appearing to be configured correctly. It is rejected.

**A TLS version below 1.3.** As described above.

## 17.5 Changing an algorithm

The agility property is demonstrated by this sequence.

1. A new standard is published and the IANA assigns a curve identifier.
2. The group is added to the registry with its identifier, its post-quantum
   flag, its hybrid flag and its family.
3. The policy is edited to move the group up the preference list, or to make it
   the only group.
4. The sidecar is reloaded. No binary is rebuilt, no image is pushed, no
   application is touched.

The first step is the only one that requires waiting for somebody else, and it
is the step the field cannot compress.

## 17.6 The tests

{{listing internal/policy/policy_test.go}}

The test suite covers the default policy, the effect of the post-quantum
requirement on the effective group list, the rejection of an inconsistent
policy, the rejection of TLS 1.2, the selection algorithm's agreement with the
server preference order, and the parsing of a group list.

The selection test is the most valuable of them, because it pins the behaviour
that the telemetry depends on: given a client's offered groups, the policy
resolves to the same group that the server will actually select, and the test
asserts the hybrid group wins over the classical one even when the client
offers the classical group first.

## 17.7 Writing a policy

Three policies cover almost every case.

**Default.** TLS 1.3, hybrid first, classical retained. Suitable for an estate
whose priority is coverage and whose risk profile does not include a client
that cannot speak post-quantum.

**Required.** TLS 1.3, post-quantum only. Suitable for the front end of an
estate with a modern client population, and for any estate that needs to be
able to demonstrate post-quantum coverage to an auditor. The cost is that a
classical client cannot connect, which is a product decision and should be a
deliberate one.

**Diverse.** TLS 1.3, the hybrid group first, a code-based group second, and
classical last. Suitable for estates that have read Chapter 6 and have decided
that a family-level surprise is a risk they would rather not carry alone.

The policy is data, not code, and it should be version-controlled as data. The
reference implementation accepts a policy as a command-line expression, and
the natural next step for any real deployment is a file, which is why the
configuration is designed to serialise to JSON.

## 17.8 The discipline that matters

The policy layer is where agility is won or lost, and the discipline it imposes
is this: **the policy states what is acceptable, and the peer does not.**

An implementation in which the client chooses and the server accepts whatever
the client offers has negotiation, and negotiation is a downgrade path. The
policy in this design is enforced by the server, and a client that cannot meet
it is refused rather than accommodated.

This is the difference between a migration that can be proven and a migration
that can be asserted, and it costs nothing except the occasional refusal of a
client that was never going to be protected anyway.
