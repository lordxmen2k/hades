---
part: "Part III - The Market"
number: 13
title: "Bytes, Not Cycles"
subtitle: "The cost of post-quantum, measured properly"
---

# Chapter 13: Bytes, Not Cycles


{{figure fig-04-sizes.svg|Measured handshake sizes, classical and hybrid}}


## 13.1 The argument that is not worth having

Any book about the post-quantum transition will eventually have to deal with the
claim that post-quantum cryptography is too slow. It is worth disposing of this
quickly, because it is the claim that most often prevents migration from being
approved.

It is not true. It was never true. The interesting cost is in bytes, and bytes
cost money in a way that is worth quantifying precisely, because that is where
the engineering decisions actually are.

## 13.2 The byte cost

The measured sizes, from a profiling study of post-quantum migration across TLS
1.3, QUIC and mTLS, are the reference numbers. [21]

| Configuration | Key size | Ciphertext | ClientHello | ServerHello | Handshake |
|---|---|---|---|---|---|
| X25519 | 32 B | n/a | 288 B | 127 B | 4,345 B |
| SECP256r1 | 65 B | n/a | 321 B | 160 B | 4,411 B |
| SECP384r1 | 97 B | n/a | 353 B | 192 B | 4,475 B |
| ML-KEM-512 | 800 B | 768 B | 1,050 B | 863 B | 5,854 B |
| ML-KEM-768 | 1,184 B | 1,088 B | 1,434 B | 1,183 B | 6,614 B |
| ML-KEM-1024 | 1,568 B | 1,568 B | 1,818 B | 1,663 B | 7,414 B |
| X25519 + ML-KEM-768 | 1,216 B | 1,120 B | 1,466 B | 1,215 B | 6,646 B |
| SECP256r1 + ML-KEM-768 | 1,249 B | 1,153 B | 1,499 B | 1,248 B | 6,712 B |
| SECP384r1 + ML-KEM-1024 | 1,665 B | 1,665 B | 1,915 B | 1,760 B | 7,544 B |

[21]

Three readings of that table matter.

The hybrid costs more than the classical, and it costs roughly what ML-KEM alone
costs. Adding the X25519 half to ML-KEM-768 costs 32 bytes of key share and 32
bytes of shared secret, which is negligible. The hybrid is free relative to the
post-quantum component. This is the single most important number in the table
and it is the reason hybridisation is the obvious default.

The ClientHello roughly quintuples, from 288 bytes to 1,466. This is the cost
that causes real problems, because 288 bytes fits inside a TCP segment with
room to spare and 1,466 bytes does not fit inside a 1,400-byte path maximum.

And the largest hybrid, with ML-KEM-1024, produces a handshake that spans seven
to eight TCP packets. [21]

## 13.3 The compute cost

The compute cost, measured across more than thirty performance tests and roughly
one million requests per configuration, is negligible. [22]

The finding is that the TLS handshake layer is effectively algorithm-neutral:
classical, hybrid and pure ML-KEM configurations all show negligible effect
sizes, with Glass's delta below 0.2 to 0.33, with no practically meaningful
penalty or advantage attributable to the key exchange algorithm.

The handshake latency numbers make the same point in absolute terms. The median
TLS handshake latency was 5.547 ms for x25519, 6.495 ms for x25519 with
ML-KEM-768 and 5.879 ms for x25519 with ML-KEM-512, against a baseline standard
deviation of 2.893 ms. The differences of between 0.332 and 0.948 ms sit well
inside the run-to-run variance of the measurement itself. [22]

A separate evaluation on a physical 5G testbed using ML-KEM-768 hybrid for TLS,
IPsec and SUCI found a throughput reduction below 4.3% and latency variation
within plus or minus 0.3 ms, consistent with the finding that post-quantum
overhead is concentrated in connection establishment and negligible at steady
state. [22]

That last phrase carries an operational instruction. Post-quantum overhead is a
connection-establishment cost. An estate with high connection rates pays it
more often. An estate with long-lived connections pays it once. The measurement
protocol must say which, because a benchmark that reuses a connection measures
nothing.

## 13.4 The fragmentation cost, which is the real cost

If the compute cost is negligible and the byte cost is real, then the interesting
question is what the bytes do to the network.

The problem is that a ClientHello larger than the path maximum cannot fit in one
segment. It is fragmented at the sender and reassembled at the receiver, and on a
path with packet loss the fragmentation means retransmitting a fragment, and a
lost fragment costs a retransmission timeout.

The profiling study measured precisely this, varying MTU size, link loss and
network delay, and its conclusion is that the retransmission overhead introduced
by TCP-level fragmentation across the standardised algorithms in the presence of
packet loss is not quantified by the general performance literature, and that
deployment guidance grounded in measured fragmentation thresholds is what is
actually needed. [21]

The guidance that follows from it is straightforward and is what this book
recommends.

**Measure the path, not the algorithm.** The same hybrid group costs nothing on
a path with a 1,500-byte MTU and something on a path with a 1,280-byte MTU. A
migration plan that does not measure the path MTU of the links the traffic will
cross is guessing.

**Fragment deliberately where you can.** A TLS stack that splits its own
ClientHello across segments predictably, and that tolerates the resulting
inter-packet delay, behaves better than one that lets the network fragment it
under retransmission pressure.

**Watch the long-haul links.** The estate's internal links between regions,
between a data centre and a colocation facility, and between a cloud region and
an on-premises site are where the loss and the small MTUs combine. Those are the
links to measure first.

**Expect the classic symptom.** A connection that works over a short path and
hangs over a long one is the characteristic presentation of MTU fragmentation
with post-quantum key exchange. Chapter 24 treats it as a failure mode with a
diagnostic procedure.

## 13.5 The economics of the archive

The other side of the byte cost is the adversary's cost, and it is the number
that justifies the whole exercise.

A 2026 study reframing harvest-now, decrypt-later attacks as an economic
problem quantifies the storage cost of a selective archive: a one percent
selective harvest requires on the order of 10^19 bytes per year, and even under
a conservative, fully loaded commercial cloud upper bound, storing a one percent
global harvest costs on the order of 10^9 US dollars per year, with dedicated
tape archives pushing the raw media cost lower still. [23]

Compare that with the cost of the defence. A hybrid group adds 1,178 bytes to a
ClientHello. A sidecar is a single binary and a configuration change. The
economics are not close, and they have not been close since the point at which
archiving became cheap, which was several years ago.

The cost asymmetry is the reason the clock in Chapter 3 is a clock and not a
suggestion. The adversary's bill grows linearly with the years of traffic
archived. The defender's bill is paid once, and the only question is when.

## 13.6 What the cost model changes

Three decisions follow directly.

**The default should be a hybrid, not a pure post-quantum group.** The hybrid
costs 64 bytes more than the post-quantum group it wraps. [21] Paying 64 bytes
to remove a whole class of risk is not a close call.

**The parameter set should be chosen per path, not per organisation.** The
difference between ML-KEM-768 and ML-KEM-1024 is 384 bytes of encapsulation key
and 480 bytes of ciphertext, which is meaningful on a constrained link and
irrelevant on a local one. [21] A per-path policy is therefore better engineering
than a single global parameter, and the cost model is the reason.

**The measurement that matters is the handshake rate on the slowest path, not
the average throughput.** A service with two hundred connections per second
across a transatlantic link should be modelled with the fragmentation study, not
with the server benchmark.
