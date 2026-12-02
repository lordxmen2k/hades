---
part: "Part II - The Standards"
number: 7
title: "Hybrid Constructions"
subtitle: "What RFC 9794 means and why the order of two secrets matters"
---

# Chapter 7: Hybrid Constructions

## 7.1 The vocabulary

RFC 9794, published in 2026, defines the terminology for post-quantum traditional
hybrid schemes, and it is short, which is a compliment: a standard that exists
largely to stop people using the same words for different things is doing its
job. [15]

A **post-quantum traditional (PQ/T) hybrid scheme** is a multi-algorithm scheme
where at least one component algorithm is post-quantum and at least one is
traditional, where the components operate on the same input message, and where
their output is used together to complete the cryptographic operation, either
serially or in parallel. The design goal is stated without ambiguity: breaking
the scheme requires breaking all of the component algorithms, not any one of
them. [15]

Two specific constructions matter here.

A **PQ/T hybrid digital signature** is a multi-algorithm digital signature scheme
made up of two or more component digital signature algorithms, at least one
post-quantum and at least one traditional. RFC 9794 names three ways of building
one: parallel signatures, composite signatures and nested signatures. [15]

A **PQ/T hybrid composite scheme** is the variant in which the composite scheme
is exposed as a single interface of the same type as the component algorithms.
The distinction is not academic. A composite signature presented as a single
signature object with a single verification entry point can be implemented
without changing the calling code, whereas parallel signatures require the
verifier to know about both algorithms and to decide what to do when one of them
fails to verify. [15]

This is the difference between an operation that can be dropped into an existing
system and one that requires the system to be taught a new concept.

## 7.2 The classical argument for composition

The security argument for composition is elementary and worth stating, because
the standard's requirement that the components "operate on the same input
message" is what makes the argument work.

Suppose a key exchange produces a shared secret from two independent component
agreements, one classical and one post-quantum, and combines them. If the
combination is a key derivation function over the concatenation of the two
component secrets, then the derived key is secure as long as *at least one*
component secret is unknown to the adversary. An adversary who breaks the
classical component learns one half of the input to the derivation and gains
nothing. An adversary who breaks the post-quantum component learns the other
half and gains nothing. Only an adversary who breaks both learns the derived
key, and that requires defeating a classical and a post-quantum assumption
simultaneously. [15]

The same argument applies to signatures in the composite case: a signature that
carries a classical and a post-quantum signature over the same message is
verifiable if either verifies, so forgery requires forging both.

The subtlety is the word *simultaneously*, and it deserves more attention than it
usually gets. An adversary with two decades of compute and an archive of
recorded traffic is not attacking one algorithm at a time. They are attacking the
weakest available break of either component, applying it to everything they
recorded, and waiting for the other to become cheap as well. The hybrid
construction raises the cost of the *weaker* component's break to the point where
it is no longer the weakest link. It does not raise the cost of the stronger
component's break at all.

Which is exactly the argument that makes hybridisation urgent rather than
optional, and exactly the argument that the findings of 30 November 2026 stress:
a hybrid protects you from a break in one family, and only from a break in one
family. It does not protect you from a break in the family both halves share.

## 7.3 The three standard groups

RFC 10024, published in August 2026, defines three PQ/T hybrid key agreement
mechanisms for TLS 1.3: X25519MLKEM768, SecP256r1MLKEM768 and
SecP384r1MLKEM1024. [14]

Each combines ML-KEM with an ephemeral elliptic curve Diffie-Hellman exchange.
X25519 is described in the standard as widely deployed and the most practical
choice for a single PQ/T hybrid combiner; the other two pair ML-KEM with the
NIST curves P-256 and P-384 respectively. Each group may be implemented in a
FIPS-approved manner, and the standard notes that the ML-KEM implementation must
be certified for X25519MLKEM768. [14]

The parameter choices are a design argument, not an accident. X25519MLKEM768
combines the smallest fast curve with the middle KEM parameter set, and it is
what the browsers and the large networks shipped first. SecP384r1MLKEM1024
combines the largest NIST curve with the largest KEM parameter set, and is the
choice for an environment that has decided it wants the highest level its
applications can support, in the Cryptography Incident Review Group's terms. [2]
SecP256r1MLKEM768 sits in between and exists largely for environments with
existing P-256 policy or FIPS 140 validation constraints.

## 7.4 The order of the secrets, and why it is not arbitrary

The single most concrete detail in RFC 10024 is easy to miss and expensive to get
wrong.

When the X25519MLKEM768 group is negotiated, the client's key exchange value is
the concatenation of the client's ML-KEM-768 encapsulation key and the client's
X25519 ephemeral share. The server's key exchange value is the concatenation of
the ML-KEM ciphertext returned from encapsulation and the server's ephemeral X25519
share. The shared secret is the concatenation of the ML-KEM shared secret and the
X25519 shared secret. [14]

And then the standard does something that matters: for X25519MLKEM768 the ML-KEM
shared secret is placed *first* in the concatenation, while the ECDHE shared
secret is placed first in SecP256r1MLKEM768 and SecP384r1MLKEM1024. [14]

The reason is compatibility with the earlier draft group, X25519Kyber768Draft00,
which browsers and networks deployed between April 2024 and the publication of
RFC 10024. Preserving the order for that group means that an implementation
written against the draft keeps deriving the same key schedule, and the IANA
registry now marks the draft codepoint obsolete, retained only for historical
parsing. [14][36]

The general lesson is worth stating for anyone implementing a hybrid of their
own: the combination order is part of the wire format, not an implementation
detail, and a mismatch produces a key schedule mismatch that manifests as an
interoperability failure at exactly the moment of a migration, which is the
worst possible time.

## 7.4.1 A caution about hybrids you construct yourself

It is tempting to read the RFCs as a template and to construct a private hybrid
for a product with unusual constraints. The risks are specific.

**Double counting.** If the two components share structure, the combination is
weaker than the argument suggests. An implementation that, for example, derives
both components from the same random source without domain separation has not two
independent secrets.

**Missing domain separation.** The KDF input must distinguish the hybrid from
its components and from other constructions using the same components. Two
protocols that combine the same X25519 share and the same ML-KEM secret without
separation are not independent.

**Non-standard derivation.** The reference implementation in Chapter 16 uses a
label of its own in its HKDF-Expand step, and the label is part of the
construction. That is acceptable for a library that is not a wire protocol, and
it is not acceptable for anything that must interoperate. The rule is: use the
standard combination for anything on the wire, and label anything else
distinctly so that the two can never be confused.

## 7.5 What a hybrid does to a certificate

A hybrid key exchange changes what is on the wire during the handshake. It does
not change the certificate, and this is worth separating because it is the source
of a common and expensive misunderstanding.

A TLS 1.3 handshake protected by X25519MLKEM768 has a post-quantum *confidentiality*
property and a classical *authenticity* property, unless the certificate is
itself post-quantum. The server proves possession of the certificate's private key
with ECDSA or RSA in the CertificateVerify message, and that signature is
recorded in the archive along with everything else. An adversary who later breaks
the classical signature algorithm can forge a certificate for the domain, and can
therefore produce a handshake that a verifier would accept, and the session key
would then be derived from a forged identity.

The hybrid does not stop that. It stops the adversary from decrypting a session
whose identity was honestly established, which is the majority of the value, and
it does not stop them from impersonating a site in the future.

This is the precise boundary between the two problems the book separates, and
Chapter 9 addresses the second.

## 7.6 How to choose a group

Given the three standardised groups, the decision is short.

Use **X25519MLKEM768** unless you have a specific reason not to. It is what the
browsers prefer, what the large networks offer first, and the smallest of the
three by a useful margin. [14][36]

Use **SecP384r1MLKEM1024** where the Cryptography Incident Review Group's
guidance applies and the application can afford it, which in practice means
fewer connections per second, more bytes on constrained links, or a policy
decision that the estate does not want to be an early mover on security level.
[2]

Use **SecP256r1MLKEM768** where P-256 is required by existing policy or
validation constraints, or where a FIPS 140 boundary has been scoped around
P-256.

And keep the classical fallback out of the preference list when the policy says
post-quantum is required, which is the mechanism by which a refusal becomes
observable rather than silent. Chapter 17 covers the policy mechanics and
Chapter 18 the refusal behaviour.

## 7.7 The principle

The principle that survives all of this is narrow and durable: a hybrid is a
composition of two standardised mechanisms under a standard combination rule, and
a protocol that uses it is one that can be implemented by two organisations
independently and interoperate. Everything else about hybrids, including which
family to add next, is policy.
