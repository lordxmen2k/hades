---
part: "Part I - The Inflection"
number: 4
title: "Agility as a Requirement"
subtitle: "The property that survives the next result"
---

# Chapter 4: Agility as a Requirement

## 4.1 A definition worth arguing with

NIST's definition of cryptographic agility is the one this book works from: the
capabilities needed to replace and adapt cryptographic algorithms in protocols,
applications, software, hardware, firmware and infrastructures, while preserving
security and ongoing operations. [44]

Two words in that sentence carry the weight. *Replace and adapt* excludes
solutions that add a new algorithm alongside the old one and leave the old one
wired in. *Preserving security and ongoing operations* excludes solutions that
require a coordinated shutdown, a flag day, or an outage window to swap a
primitive.

The same NIST publication anticipates precisely the situation that occurred on
30 November 2026: in the worst case a breakthrough cryptanalytic technique can
indicate the need for an immediate algorithm transition, and crypto agility is
needed to smoothly implement such a transition. [44] The publication is not a
response to the finding. The finding is a demonstration that the publication was
right.

## 4.2 Five layers, and which one usually fails

Following the areas NIST's guidance names, agility has to exist at five
layers, and in practice it fails at a different layer in each organisation.

**The protocol layer.** The protocol must be able to carry a new key exchange
without being rewritten. TLS 1.3 achieves this for key exchange because the group
is negotiated, and RFC 10024 added three post-quantum groups to the registry in
August 2026 without changing the protocol. [14] Protocol agility is largely
solved for TLS key exchange and largely absent for the certificate and signature
paths, where the profile of a certificate is constrained by what root programmes
accept.

**The application layer.** The application must be able to state, in configuration
rather than in code, which algorithms it will accept. Most applications inherit
this from a library, and the library's defaults are the reason many systems are
still classical even after the library was upgraded. Chapter 6 of the deployment
material covers this in detail.

**The library layer.** The cryptographic library must expose algorithm selection
at run time, must be able to add an algorithm without a new language runtime, and
must be able to be patched on a schedule that is independent of the application.
OpenSSL 3.5 made hybrid key agreement the default and added ML-DSA signatures,
with 3.6 adding further hybrid groups; Go enabled post-quantum key agreement by
default in 1.24; Java 27 does the same under JEP 527, having provided ML-DSA
APIs since Java 24 under JEP 497. [36] The pattern is consistent: the library is
where agility is easiest to buy.

**The hardware and firmware layer.** Devices that cannot be updated are devices
whose algorithms are fixed forever. This is why NIST retained SP 800-208, the
stateful hash-based signature standard for LMS and XMSS, as a permissible
mechanism for firmware signing: a hash-based signature can be verified by a
device whose verifier was shipped before the algorithm was chosen. [10][45]

**The infrastructure layer.** The estate must be able to change algorithms without
changing every host. This is the layer that a sidecar exists to address, and the
one that conventional infrastructure practice, with configuration management
across thousands of hosts, handles worst.

## 4.3 The inversion of control

The design principle that follows from the definition is worth stating plainly,
because it is the difference between a system that is agile and a system that
merely contains multiple algorithms.

**The algorithm must be selected by policy at run time, from outside the
component that implements it.**

A system that hard-codes ML-KEM-768 in a configuration file that is baked into a
container image has an algorithm in a policy location, but not in a policy
mechanism: changing it still requires an image rebuild, a rollout and a restart,
and the code that consumes it still has the group compiled into its switch
statement. A system in which the group is a runtime policy value, the registry of
available groups is data rather than code, and the implementation is written
against the registry rather than against a named algorithm has the property that
matters, which is that substitution does not require a code change.

This is the same principle that the HQC case in Chapter 6 exercises: the group is
named in the registry before its standard exists, so that when the standard is
published the switch is a data change.

## 4.4 Agility is not negotiation, and negotiation is a downgrade risk

A serious hazard accompanies any scheme in which a client and a server agree on
an algorithm at run time. If the negotiation is a choice between a post-quantum
and a classical algorithm, and the client can be made to choose the classical one,
then the system is not protected. The failure is usually not an attack. It is a
configuration.

The empirical evidence for this is in the deployment data. The most common reason
a server that has been upgraded to a library with post-quantum support still
negotiates a classical group is a hardened group list in the server configuration
that overrides the library default, such as an nginx directive naming only the
elliptic curves. [37] The library was upgraded, the operator believes the
migration is complete, and the connection is protected by exactly the algorithm
that was supposed to be replaced.

The correct design follows from the charter. Agility means the operator chooses
what is acceptable, not the peer. Where the operator's policy says a
post-quantum group is required, a client that cannot provide one is refused, and
the refusal is an observable event with a counter, not a silent downgrade. That
is the difference between a negotiated algorithm and a governed one, and it is the
difference between a migration you can prove and a migration you can assert.

## 4.5 The cost of agility

Agility is not free, and an honest account has to include the bill.

**Complexity.** Algorithm selection is a policy surface, and policy surfaces are
where configuration mistakes live. A policy with four groups, three levels of
preference and a per-path override has more states than a policy with one
setting, and every additional state is a potential misconfiguration. The mitigations
are unglamorous: a small, validated policy grammar; a registry that rejects
unknown names at load time rather than at handshake time; and a scanner that
measures the outcome rather than trusting the intent.

**Testing.** A system with several algorithms needs a test matrix rather than a
test. The matrix is not only about the algorithms; it is about the failure modes.
What happens when the peer offers nothing acceptable? Does the failure produce a
clear error, a clear counter and a clear log line, or does it produce a timeout?

**Latency of change.** Agility does not make the change free; it makes the change
*possible*. The claim that a system is agile means that on the day the decision is
made, the change can be made in hours rather than months. It does not mean the
change is free, and a claim of agility that has never been exercised is a claim
about a hypothetical.

## 4.6 The crypto inventory is a precondition

Nothing in the five layers works without knowing what is running, and this is the
constraint the survey data keeps naming. 41% of organisations cite inability to
discover and inventory their cryptographic estate as their top concern. [39]
DigiCert's 2026 Quantum Readiness Outlook, from a survey of 1,001 information
technology and cybersecurity decision-makers, reports 44% of organisations holding
a post-quantum transition plan and 44% holding a cryptographic inventory, 50% with
a completed quantum risk assessment, and 84% believing some encrypted data is
already exposed to harvest-now, decrypt-later attack. [38]

The two surveys agree on the ordering even where they disagree on the numbers.
Preparation is common; inventory is the bottleneck; deployment is rare.

That is why this book puts a scanner in the middle of the architecture rather than
at the end. Discovery is not a phase that precedes the work; it is a component
that runs continuously, because the estate changes underneath you and the only
defensible answer to "what are we protecting" is a measurement taken now.

## 4.7 What an agile system looks like at the end of the year

The practical test of agility is a drill, and it is worth specifying what the
drill looks like so that it can be run.

Take a group that is currently preferred in the policy. Remove it from the
registry, or mark it as refused, and deploy the change. Observe what breaks,
what the telemetry says, how long the rollback takes, and whether the operator
could tell the difference between a planned transition and an outage. Then
restore the group and confirm that the restore was equally routine.

A system that passes that drill has the property that NIST's definition asks for:
it can replace an algorithm while preserving security and ongoing operations. A
system that fails it has, at best, a roadmap.
