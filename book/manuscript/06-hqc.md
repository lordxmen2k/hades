---
part: "Part II - The Standards"
number: 6
title: "The Second Family"
subtitle: "HQC, algorithmic diversity, and the case for a backup key exchange"
---

# Chapter 6: The Second Family

## 6.1 Why one family is not enough

A hybrid protects a connection against a break in *one* of two mathematical
families. It does not protect against a break in the family both halves share.

ML-KEM and ML-DSA both rest on module lattice problems. X25519 and the classical
half of every hybrid in this book rest on elliptic curve problems. A connection
protected by X25519MLKEM768 is therefore robust against a quantum attack on
elliptic curves and against a quantum attack on module lattices, but it is not
robust against an attack that breaks both, and it is entirely dependent on the
continued correctness of the module lattice constructions.

That dependency is no longer hypothetical. The finding of 30 November 2026 was
exactly an attack on the module lattice family, asymptotically. The attack did
not break the deployed parameters. It demonstrated that the family is not
impregnable in the way that had been assumed, and that the assumption was
load-bearing for the entire migration plan. [1][2][3]

The Cryptography Incident Review Group's recommendation to encourage hybrids
that combine schemes based on different mathematical foundations, and its
recommendation that standards bodies prioritise additional public-key systems
based on diverse designs even at some cost in efficiency, is the community's
answer to this. [2] A second family is insurance, and insurance is worth paying
for in the currency of performance when the alternative is a single point of
failure in a plan that runs for a decade.

## 6.2 HQC

In March 2025 NIST selected HQC, Hamming Quasi-Cyclic, for standardisation as a
second post-quantum key encapsulation mechanism, documented in NISTIR 8545. [50]
HQC is code-based: its security rests on the hardness of decoding random
quasi-cyclic codes, a problem that is not a lattice problem and shares none of
the structure that the November finding attacked.

The security argument is the familiar one for code-based cryptography, with the
same caveat that applies to all of it: the best known attacks are far from
breaking the parameters, and structured problems in the code-based family have
been attacked successfully before. A quasi-cyclic structure is a restriction on
the code's generator matrix, and restrictions are what cryptanalysts attack. The
relevant observation, made explicitly in the IETF draft that accompanies the
standardisation effort, is that HQC's assumption is the hardness of decoding
random quasi-cyclic codes and is therefore not affected by advances in the
cryptanalysis of Goppa codes, which is the structure behind Classic McEliece.
[32]

NIST is specifying HQC-KEM in FIPS 207. As of the October 2026 draft of the
corresponding TLS document, FIPS 207 had not been published, not even as an
initial public draft, and the document's sizes and parameter names were therefore
explicitly flagged as requiring verification against the published standard. [32]
That is the state of play for any algorithm whose standard is in flight, and it is
the reason the group registry in this book's implementation carries HQC names
that will need updating once the standard appears.

## 6.3 The cost

HQC is not free. The IETF draft states plainly that HQC-KEM has larger
encapsulation keys and ciphertexts and is slower than ML-KEM. [32]

This is the trade the community has decided to make, and it is worth being
explicit about the shape of the trade. ML-KEM is the fast, small, widely deployed
option; HQC is the slower, larger, independent option. A migration that deploys
ML-KEM hybrids everywhere gets the protection of hybridisation against elliptic
curve breaks, at low cost, immediately. A migration that *also* holds a
code-based option in the registry, ready to be promoted by a policy change,
buys insurance against a family-level surprise at the cost of a capability that
is rarely exercised.

The word in that last sentence matters. Insurance that is never used is an
expense; insurance that is exercised in a drill is an asset. The drill described
in Chapter 4 is the difference, and the reason the registry must contain the
group before the standard is published is that an untested path is not a
capability.

## 6.4 What HQC does not fix

It is worth being precise about the scope of the insurance, because
over-claiming here would produce a false sense of security.

HQC is a key encapsulation mechanism. It protects key establishment. It does
nothing for signatures. The post-quantum signature algorithms in the standard set
are ML-DSA, which is lattice-based, and SLH-DSA, which is hash-based. There is no
code-based post-quantum signature in the standards, and none on the near
horizon.

So a fully diverse estate requires three things: a code-based key establishment
mechanism, which HQC provides once FIPS 207 is published; a hash-based signature,
which SLH-DSA provides now, at a performance cost; and a lattice-based signature,
which ML-DSA provides now, at a size cost. The diversity is achievable but it is
not uniform, and the planning should say so rather than pretend that "post-quantum"
means "not lattice".

## 6.5 Signatures: the slower lane

FIPS 206, which will specify FN-DSA, the Fast Fourier Transform over NTRU-Lattice
signature algorithm derived from Falcon, is the fourth member of the standard
family and is the one designed for small signatures. The JOSE and COSE
serialisation draft for FN-DSA, published in November 2026, expected the
standard in late 2026 or early 2027. [33]

FN-DSA matters for a specific reason: signature size. Smaller signatures are what
make a post-quantum certificate chain plausible in a web browser, and FN-DSA is
the standardised answer to the size problem that ML-DSA leaves open. It is also
the answer with the most implementation risk, because a Falcon-style signature
requires careful floating-point handling to remain constant-time, and the
implementation guidance for it is correspondingly unforgiving.

## 6.6 Registering an algorithm before it exists

The engineering pattern that the HQC case teaches is worth stating as a rule,
because it is unusual and because it is the single most useful thing an
organisation can do in preparation for a standard that has not been published.

**A registry that names a future algorithm costs nothing and buys the ability to
switch to it on the day it is standardised.**

The registry in this book's implementation is a map from a group name to a TLS
curve identifier. Adding an entry for a group whose specification is not final
requires no code change, because the identifier is assigned by the IANA registry
process and the parameters are carried by the library, not by the policy. The
cost is one line of data and the discipline to keep it accurate.

The alternative, which is the one most organisations choose by default, is to
wait for the standard, and then to implement, test, certify and roll out. That
sequence is measured in months. The registry approach converts the switch into a
policy change on the day the standard appears, and into a rehearsal that was
exercised before that day.

## 6.7 The multi-family architecture

Pulling the threads of this chapter together with Chapter 4, the target
architecture for a post-quantum estate in 2030 is not a single algorithm but a
small portfolio:

- **A fast, widely deployed hybrid** for key establishment, ML-KEM-768 combined
  with X25519, which carries the overwhelming majority of traffic.
- **A code-based alternative in the registry**, HQC, promotable by policy, which
  covers the case where the lattice family's confidence is impaired.
- **A hash-based signature path**, SLH-DSA, for artifacts whose signatures must
  outlive the plausible lifetime of a quantum advantage, accepting the size and
speed cost.
- **A lattice signature path**, ML-DSA, for everything else, with FN-DSA taking
  over the size-sensitive cases as it is deployed.

No single element of that portfolio is exotic. Each is standardised or in
standardisation. The engineering work is entirely in the selection mechanism, the
policy, and the measurement, which is what the rest of this book is about.
