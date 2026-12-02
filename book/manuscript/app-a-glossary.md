---
part: "Appendices"
number: "A"
title: "Glossary"
---

# Appendix A: Glossary

**Agile (cryptographic)**. The capability to replace or adapt a cryptographic
algorithm in a deployed system without rebuilding the system. See Chapter 4.

**Algorithm family**. The mathematical structure an algorithm relies on. Two
algorithms in different families do not share a cryptanalytic weakness. See
Chapter 6.

**Attack, chosen-ciphertext**. An attack in which the adversary submits
chosen ciphertexts and observes the system's responses. ML-KEM's implicit
rejection rule exists to remove a distinguisher of this kind.

**Attack, harvest-now decrypt-later (HNDL)**. Recording encrypted traffic today
and decrypting it once a quantum computer can break the key exchange. See
Chapters 1 and 13.

**Certificate Transparency (CT)**. A public, append-only log of issued
certificates, used to make certificate issuance publicly auditable.

**Composite signature**. A single signature object carrying more than one
algorithm's signature, verifiable if any one verifies. Defined in RFC 9794.

**CRQC**. Cryptographically relevant quantum computer: a quantum computer
capable of running Shor's algorithm at a scale that threatens deployed public-key
parameters.

**Cryptographic agility**. NIST's definition is "the capabilities needed to
replace and adapt cryptographic algorithms in protocols, applications, software,
hardware, firmware, and infrastructures while preserving security and ongoing
operations". See Chapter 4.

**Cryptographic estate**. The full set of algorithms, keys, certificates,
protocols and signed artifacts an organisation operates.

**Downgrade**. The negotiation of a weaker algorithm than the peer is capable
of. The design in this book prevents downgrade by policy rather than by
negotiation. See Chapters 7 and 17.

**Elliptic curve discrete logarithm problem (ECDLP)**. The problem underlying
ECDSA, ECDH and EdDSA, and one of the two problems a quantum computer breaks.

**Encapulation**. The operation in a key encapsulation mechanism in which a
party produces a ciphertext and a shared secret using a public encapsulation
key. See Chapter 5.

**FIPS**. The United States federal processing standards, the NIST publications
that federal agencies and their contractors are measured against.

**FrodoKEM**. An unstructured lattice key encapsulation mechanism, and the
subject of the first LAMPS working-group CMS draft for post-quantum mail
encryption.

**Group (TLS)**. A named key exchange mechanism. The IANA registry assigns
identifiers; the important ones here are X25519MLKEM768, SecP256r1MLKEM768,
SecP384r1MLKEM1024, MLKEM1024 and X25519.

**Harvest-now, decrypt-later**. See attack, harvest-now decrypt-later.

**HelloRetryRequest**. The TLS 1.3 message by which a server asks a client to
retry with a different key exchange group, which happens when the client sent a
key share for a group the server does not support. See Chapter 8.

**HKDF**. The HMAC-based key derivation function, in its extract-then-expand
form, used in this book's hybrid construction and in the TLS key schedule.

**HQC**. The code-based key encapsulation mechanism selected by NIST in March
2025 as a second post-quantum KEM, and the subject of the forthcoming FIPS 207.
See Chapter 6.

**Hybrid, PQ/T**. A multi-algorithm scheme combining a post-quantum and a
traditional algorithm such that breaking the scheme requires breaking all of
the components. Defined in RFC 9794. See Chapter 7.

**Identity, quantum-safe**. In this book, an ML-DSA-65 key pair whose public
half is published and whose fingerprint is pinned out of band. See Chapter 21.

**Implicit rejection**. The FIPS 203 rule by which an invalid ML-KEM ciphertext
produces a pseudorandom shared secret rather than an error. See Chapter 5.

**Key establishment**. The process by which two parties agree on a shared
secret. The operation at risk from quantum attacks on RSA and elliptic curves.

**Key encapsulation mechanism (KEM)**. A primitive for key establishment in
which a public encapsulation key and a ciphertext suffice to derive a shared
secret.

**Key rotation**. The periodic replacement of a key. In an agile system it is
also the mechanism by which an algorithm is replaced.

**Lattice, module**. The structured lattices underlying ML-KEM and ML-DSA. The
family attacked, asymptotically, by the 30 November 2026 result. See Chapter 2.

**Lattice, unstructured**. The family underlying schemes such as FrodoKEM, and
the family whose foundations the same papers strengthened.

**Measurement, not inference**. The distinction between recording what a
connection negotiated and inferring it from configuration. The distinction on
which this book's architecture rests.

**ML-DSA**. The Module-Lattice-Based Digital Signature Algorithm, NIST FIPS
204, derived from CRYSTALS-Dilithium.

**ML-KEM**. The Module-Lattice-Based Key-Encapsulation Mechanism, NIST FIPS
203, derived from CRYSTALS-KYBER.

**Mosca's inequality**. The timing relation: if the time data must remain
secret, plus the time the migration takes, exceeds the time until a quantum
computer exists, the migration is already late.

**Path MTU**. The largest packet that traverses a network path without
fragmentation. The post-quantum ClientHello exceeds many path MTUs. See
Chapter 13.

**Peer**. The other end of a connection.

**Post-quantum cryptography (PQC)**. Algorithms designed to resist attack by
both a classical and a quantum computer. Not to be confused with quantum key
distribution.

**Prefix**. The combined key agreement group that a TLS client offers, allowing
a server to choose a group and to request a retry. See Chapter 8.

**Private PKI**. A certificate hierarchy trusted by an organisation rather than
by a public root programme.

**Quantum-safe identity**. See identity, quantum-safe.

**Root programme**. The curated set of trusted root certificates that a browser
or operating system accepts. Post-quantum roots are not yet present in the
majority of them.

**Security level**. The NIST categorisation of a cryptographic strength, used
to compare classical and post-quantum parameters.

**Shared secret**. The key material that two parties agree on and that an
adversary must not learn.

**Sidecar**. A process deployed alongside an application that intercepts and
secures traffic on the application's behalf. See Chapter 15.

**Signature, detached**. A signature over a document that is transmitted
separately from the document, usually over the document's digest.

**SLH-DSA**. The Stateless Hash-Based Signature Algorithm, NIST FIPS 205,
derived from SPHINCS+, and the only standardised signature whose security does
not rest on lattice mathematics.

**SNI**. Server Name Indication, the TLS extension carrying the hostname.

**Transcript**. The running hash of the handshake messages, which a TLS 1.3
signature covers.

**Trusted computing base**. The set of components whose compromise defeats the
guarantees. For the sidecar, that set includes the host.

**TLS 1.3**. The version of the Transport Layer Security protocol that this
book's transport work depends on, and the minimum version the policy permits.

**Timing inequality**. See Mosca's inequality.
