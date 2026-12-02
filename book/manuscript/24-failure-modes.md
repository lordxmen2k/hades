---
part: "Part V - Operating It"
number: 24
title: "Failure Modes"
subtitle: "The ways this goes wrong, and how to recognise each one"
---

# Chapter 24: Failure Modes

## 24.1 The catalogue

Most of the work in operating a migration is recognising which of a small
number of things has happened. This chapter is the catalogue, written so that
each entry can be matched against a symptom.

| Symptom | Likely cause | Detection | Fix |
|---|---|---|---|
| Server upgraded, connection still negotiates X25519 | Hardened group list in the server configuration overriding the library default | Scanner reports a classical group on a server whose library supports the hybrid one | Remove the directive or add the hybrid group to the preference tuple |
| Connection hangs on some paths, works on others | ClientHello larger than the path MTU, with fragmentation and retransmission | Scanner succeeds from a nearby host and fails from a distant one; packets capture shows fragmentation | Raise the path MTU, or enable a stack that splits the ClientHello deliberately |
| Handshake fails on old clients after a policy change | Post-quantum required and the client cannot offer a hybrid group | Refusal counter rises; sidecar log names the client | Add a documented exception for that consumer, or upgrade the consumer |
| Second round trip on some connections | Server does not support the client's preferred group, so it issues a HelloRetryRequest | Scanner's retry observation; extra round trip in latency distribution | Add the hybrid group to the server's list; the client already prefers it |
| Intermittent failures behind an appliance | Middlebox rejecting a larger ClientHello | Failure correlates with a specific path or device; works on one segment and not another | Update the appliance, or allow the larger handshake through it |
| Protection looks enabled in configuration but not in metrics | Metrics collected from the wrong process, or the sidecar is not in the path | The metric ratio is zero while the scan reports hybrid | Trace the actual data path; a sidecar not in the path protects nothing |
| Sidecar metrics flat while traffic is high | Traffic bypassing the sidecar, going directly to the application port | Application access logs show traffic the sidecar never saw | Close the application's port to everything but the sidecar |
| Identity verification fails intermittently | Clock skew between signer and verifier | Verification failures cluster around a boundary time | Synchronise the clock; the validity window is enforced in local time |
| Post-quantum ratio falls after a deployment | The new release changed the TLS configuration | Metric series breaks at the deployment timestamp | Put the scanner in the pipeline; this is exactly what the gate is for |
| Scanner reports a different group from the server logs | Different path: the scanner reaches a different endpoint than the clients do | Scanner target resolves differently from the clients' destination | Scan the endpoint as the clients address it |
| Certificate expires and traffic fails | Classical certificate expiry, unrelated to post-quantum | Standard certificate expiry alerts | Renew; and use the downtime to note the date the certificate ecosystem should have delivered |

## 24.2 The drift, in detail

The first row is the important one, and it deserves a section of its own
because it is the failure that the whole design exists to detect.

The mechanism is a configuration override. A library that prefers the hybrid
group will negotiate it unless something tells it otherwise, and the something
is almost always a group list written during a previous hardening exercise.
The directive names classical groups, the library honours the directive over
its own default, and the connection succeeds with a classical group.

The reason it survives is that nothing about the connection is anomalous. It is
a successful TLS 1.3 connection, with a normal certificate, at normal latency.
The only thing wrong with it is that it is not post-quantum, and nothing in
ordinary monitoring reports that.

This is the failure that makes the scanner necessary rather than merely useful.
A dashboard derived from configuration would show the hardened directive
removed, or would show the library version, and would conclude that the estate
is migrated. The scanner shows the negotiated group and concludes the opposite,
and it is right.

## 24.3 The fragmentation, in detail

The second row is the most confusing failure, because it is intermittent and
path-dependent.

A hybrid ClientHello is 1,466 bytes, and the largest hybrid configuration
produces a 1,915-byte ClientHello. [21] Both exceed the 1,400-byte path
maximum that a great deal of infrastructure still assumes. When the segment
does not fit, it is fragmented, and if a fragment is lost, the retransmission
cost is a timeout rather than a fast retransmit.

The symptom is a connection that works from one location and hangs from
another, and a latency distribution with a long tail that appears and
disappears with the network path rather than with the server.

The diagnosis has three steps. First, establish that it is path-dependent by
probing from two networks, one near the server and one far away. Second,
measure the path MTU on the failing path. Third, check the retransmission
statistics for the connection: a high initial retransmission count on the
handshake with a normal rate afterwards is the signature.

The fixes are, in order of preference: raise the path MTU, which is a network
change and a permanent fix; enable a stack that fragments its own ClientHello
predictably; or accept the latency on the specific paths where it occurs, which
is a decision to make explicitly with the data in hand rather than by ignoring
the symptom.

## 24.4 The refusal, in detail

A refusal is not an incident. It is a measurement.

The instinct after a policy change is to revert, and reverting converts a
specific population of clients into a general loss of protection for everyone.
The refusal counter exists precisely so that the population can be identified
and handled individually.

The procedure is in Chapter 23. The principle is worth repeating: the sidecar
refuses because the policy says the connection would not be protected, and a
connection that would not be protected is not worth accepting. The cost of a
refusal is one legacy client and a ticket. The cost of a silent fallback is an
estate that believes it has migrated and has not.

## 24.5 The invisible sidecar

A failure mode specific to the sidecar pattern deserves its own treatment,
because it is the one that this architecture introduces.

A sidecar that is not in the data path protects nothing while appearing in the
inventory. The ways this happens are mundane: the load balancer still points at
the application port, the application port is still open to the network, the
container's port mapping was edited without updating the load balancer, or a
second instance of the application was deployed without a sidecar.

The detection is a comparison between two numbers that should agree. The
sidecar's handshake counter should track the traffic that the load balancer
reports sending. A persistent difference between them means traffic is
reaching the application without passing the sidecar.

The prevention is to make the application unreachable except through the
sidecar, which in the container example means publishing the application's port
only on the internal network. A protection that can be bypassed by a
configuration change is not a protection, and the network policy is what makes
it one.

## 24.6 The failure that has not happened yet

The last failure mode is the one with no symptom, and it is the reason for the
quarterly review.

An estate can complete every step of this book and still be more exposed than
it believes, because the exposure it is managing is a function of the date. A
migration completed in 2027 protects traffic captured in 2027. Traffic captured
in 2025, before the migration, remains exposed to the classical break that the
hybrid was introduced to avoid.

The practical consequence is that the migration's value grows with the time it
starts and shrinks with the time it takes, and the correct question to ask at
any review is not "is the estate post-quantum" but "what fraction of the
traffic we care about was captured before we began". An estate that began in
2026 and finished in 2027 has closed almost all of the window. An estate that
begins in 2030 has not, and no amount of subsequent work will close it.
