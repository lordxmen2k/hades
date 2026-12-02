---
part: "Part II - The Standards"
number: 5
title: "The Algorithms"
subtitle: "ML-KEM, ML-DSA, SLH-DSA and what each one is actually for"
---

# Chapter 5: The Algorithms

## 5.1 Three standards and two families

NIST published its first three post-quantum standards in August 2024, and they
remain the entire production surface of post-quantum cryptography for the
practical purposes of this book. [46][47][48]

**FIPS 203** specifies ML-KEM, the Module-Lattice-Based Key-Encapsulation
Mechanism, derived from the CRYSTALS-KYBER submission. A key encapsulation
mechanism is a way for two parties who have never met to agree on a shared
secret: the party with a public encapsulation key produces a ciphertext and a
shared secret, and the party holding the corresponding private decapsulation key
recovers the same secret from the ciphertext. The mechanism is the primitive
underneath every post-quantum key exchange in this book.

**FIPS 204** specifies ML-DSA, the Module-Lattice-Based Digital Signature
Algorithm, derived from CRYSTALS-Dilithium. This is the post-quantum signature
algorithm, and it is the one that will eventually replace ECDSA in certificate
chains, code signing and firmware signing.

**FIPS 205** specifies SLH-DSA, the Stateless Hash-Based Signature Algorithm,
derived from SPHINCS+. Its security rests on hash function assumptions alone,
which makes it the only signature algorithm in the standard set that is
independent of lattice mathematics.

Two families, therefore. Module lattices supply the key establishment and the
mainstream signature. Hash functions supply an independent signature. That
combination is the entire standardised menu, and Chapter 6 is about the third
family that is coming.

## 5.2 ML-KEM, parameter by parameter

ML-KEM comes in three parameter sets. The sizes below are the wire sizes, and they
matter more than any other property of the algorithm for an operator, because
they are what appear on the network. [21]

| Parameter set | Encapsulation key | Ciphertext | Shared secret |
|---|---|---|---|
| ML-KEM-512 | 800 bytes | 768 bytes | 32 bytes |
| ML-KEM-768 | 1,184 bytes | 1,088 bytes | 32 bytes |
| ML-KEM-1024 | 1,568 bytes | 1,568 bytes | 32 bytes |

NIST recommends ML-KEM-768 as the default parameter set, on the grounds that it
provides a large security margin at a reasonable performance cost. [10] The
Cryptography Incident Review Group's guidance is consistent and slightly stronger:
those adopting the current standards should choose the highest security level
each application can support. [2]

That recommendation has a practical corollary that the default does not capture.
The two are not the same instruction. A default is what you get when you express
no preference; the review group's guidance is what you get when you express one.
The review group's phrasing is the one to implement, because it asks a question
of the application rather than of the algorithm: what can this specific system
afford, in bytes, in CPU time, and in the number of connections it must
establish per second?

For a content delivery network fronting millions of connections, the answer for
the most part is ML-KEM-768, and the extra bytes of the larger set are absorbed by
the fact that the CDN is close to the client. For a constrained embedded device
negotiating over a slow link, the answer might be ML-KEM-512, and the decision
belongs to the device's operator rather than to the protocol.

## 5.3 The KEM as a protocol, not a function

The encapsulation mechanism is often described as a function, which invites a
misunderstanding. It is a two-party protocol, and the two parties have different
roles.

The party that wants to establish a shared secret, which in TLS is the client,
holds a long-lived key pair. It publishes an encapsulation key. The party that
responds, in TLS the server, uses that encapsulation key to produce a ciphertext
and a shared secret, and sends the ciphertext. The client decapsulates the
ciphertext with its private key and recovers the same shared secret. The server
discards its ephemeral private key immediately; the client keeps its long-lived
key pair until it is rotated.

This shape has two consequences that an operator should internalise. The first is
that the client's public key is long-lived and must be distributed and protected,
which means that a post-quantum key exchange introduces a new long-lived
credential into the client, and with it a new thing to manage, back up and rotate.
The second is that the server's per-connection work is a decapsulation and a
handshake-time multiplication, both of which are cheap.

## 5.4 Implicit rejection, and why it matters to your library

ML-KEM, following FIPS 203, does not report an invalid ciphertext as an error.
It performs implicit rejection: when the ciphertext fails its integrity check,
the decapsulation returns a pseudorandom shared secret derived from the private
key and the invalid ciphertext, rather than an error. [46]

The reason is security. An implementation that returns an error for an invalid
ciphertext and a secret for a valid one leaks a distinguisher, and distinguishing
valid from invalid ciphertexts is exactly the capability an attacker wants when
trying to recover a shared secret. Implicit rejection removes the distinguisher
by making the failure indistinguishable from a legitimate peer that simply chose
a different secret.

The consequence for a library author is that the caller must detect the failure,
and the way it does so is by comparing the two derived secrets. This is not an
obscure corner. It is how TLS itself detects a modified handshake, by comparing
the Finished message. A library that returns an error instead of a different
secret is not more secure; it is a different implementation that has to be
justified.

The reference implementation in Chapter 16 takes this seriously. Its decapsulation
returns an error only when the ciphertext length is wrong, which is a protocol
framing error rather than a cryptographic one, and its tests assert that a
tampered ciphertext produces a *different* shared secret rather than an error.

## 5.5 ML-DSA and the problem of size

ML-DSA comes in three parameter sets, 44, 65 and 87, providing security in
increasing steps. [47] Its signature sizes are large compared with the classical
alternatives they would replace, and this is the reason the certificate problem in
Chapter 9 exists at all. A public key infrastructure chain carrying post-quantum
signatures is a chain measured in kilobytes rather than bytes, and every party
that must fetch, store or transmit that chain, from the browser to the middlebox,
pays for it.

The engineering consequence is that a post-quantum signature cannot simply be
dropped into an existing chain without changing the chain's size class. This is
why the composite and multiple-key approaches described in Chapter 9 exist, and
why private certificate authorities moved first: a private hierarchy can accept
large chains because it controls both ends.

## 5.6 SLH-DSA and the value of independence

SLH-DSA is the slowest and the largest of the three, and its security depends
only on hash function resistance. That independence is precisely its value.

After the findings of 30 November 2026, the argument for keeping a signature
algorithm whose security does not rest on the same mathematics as the key
establishment algorithm is considerably stronger than it was a year earlier. A
system whose signatures are lattice-based and whose key exchange is lattice-based
has a single point of mathematical failure. A system whose signatures are
hash-based does not. [2][3]

The trade-offs are real: hash-based signatures are large and slow, and SLH-DSA
is not a practical choice for a high-volume TLS endpoint. But for long-lived
signatures, firmware roots, and the situations in which the signature must
remain verifiable for decades, the independence is worth more than the
performance.

## 5.7 Parameters, and the one thing not to do

A closing warning about parameter sets, because it is where operators make
mistakes that are expensive to undo.

The temptation, in the face of a finding that lowers confidence in a family, is
to move up a parameter set or two for safety. In the case of ML-KEM the
Cryptography Incident Review Group explicitly advises against changing
parameters in response to the November finding, because the attack is not
practical against the deployed parameter sets and because the recommendation is
the highest level each application can support, not the highest level that
exists. [2][3] Moving to ML-KEM-1024 everywhere costs bytes and buys nothing
against the attack that was actually described.

The other temptation is worse: rolling your own parameter set, a custom padding
mode, or a modified lattice. The standards exist precisely so that implementations
are not creative. Every hybrid construction in this book uses the standard
parameters, and the design principle in Chapter 7 is that a protocol is a
composition of standardised components, not a place for invention.

## 5.8 What this means for the rest of the book

The three standards give an operator three things: a key establishment mechanism
with three parameter sets and a wire cost of between 800 and 1,568 bytes for the
client's key, a signature algorithm with three parameter sets and a size problem
that the certificate ecosystem has not solved, and a hash-based signature
algorithm that is slow and large and independent.

What they do not give is a way to combine them with a classical algorithm, which
is the entire point of a hybrid, and they do not give a second mathematical family
for key establishment, which is the insurance policy that the November finding
suggests everyone should hold. Those are Chapters 6 and 7.
