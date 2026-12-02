---
part: "Part I - The Inflection"
number: 2
title: "The Lattice Finding"
subtitle: "30 November 2026, and what it did and did not change"
---

# Chapter 2: The Lattice Finding

## 2.1 What was released

On 30 November 2026, Anthropic released four papers on lattice cryptography
together with a Lean 4 formalisation of their results, in a public repository
rather than as a conventional publication. The README describes the folder as a
research artefact, states that the results were discovered by an internal research
Claude model, and notes that the formalisation was written by AI models. [1]

The papers are, in order: *Galactic quasi-polynomial quantum algorithms for
integral and module lattices*; *Approximate search SVP reduces to SIS and SIVP and,
quantumly, to LWE and GapSVP*; *A converse of the dual attack, and a quantum
equivalence of SIVP and LWE at small noise rates*; and *Public-key encryption from
GapSVP within O(n), classically: an adaptive reduction to decision LWE in dimension
kn with exponential modulus*. [1] The first is the quantum algorithm; the other
three are reductions that, in the opposite direction, establish lower bounds.

The methodological detail is worth noting because it changes how the result should
be read. The Lean development formalises the theorems without assuming any
conjecture or published theorem: the cited results used in the proofs are themselves
formalised, with proofs. The algorithms are defined as programs over a quantum
word-RAM model, with running time counted as the number of steps. The main
theorems are stated in 132 formal statements, with 190 further statements covering
intermediate results and detailed forms, and 63 theorems concerning the
machine definitions. [1]

Anthropic shared the results in draft with a group of outside cryptographers and
with the United States government before release, and the Cryptography Incident
Review Group received them on 16 November 2026 and published its initial
assessment the same day the papers appeared. [2][3]

## 2.2 The result, and the reason it does not break anything

The headline claim is a quantum algorithm for integral and module lattices that is
asymptotically faster than any previously known attack on the corresponding
problems. The reason it does not threaten the deployed standards is structural,
and it is the single most useful thing to understand about the finding.

ML-KEM and ML-DSA do not obtain their security by using large-dimensional
lattices. They use a fixed module dimension of 256 and obtain higher security
levels by stacking more modules, increasing the rank rather than the dimension of
each module. The new algorithm's advantage grows with the dimension of each
structured component. The standards therefore gain nothing from it as parameterised,
and the paper states plainly that the algorithms are not practical for the
parameter sets of ML-KEM and ML-DSA. [2][3]

The scale is worth retaining as an intuition. One step of the algorithm on a
lattice of rank 1,024 prepares on the order of 2^840 quantum states, against
roughly 2^266 atoms in the observable universe. [3] The Cryptography Incident
Review Group put the same point in terms an engineer can use: even ten to the
thousandth quantum operations would fall far short of the cost of breaking the
smallest parameter sets, ML-KEM-512 and ML-DSA-44, and at the key sizes actually in
use the new attack is *slower* than the best previously known attacks, which are
themselves far beyond practical reach. [2]

## 2.3 Why the finding still matters

Three reasons, in increasing order of importance to an operator.

First, it is a demonstration that the class of risk is not hypothetical. The
discoverer was a machine, the mathematics was deep enough that the result required
a formal proof to be checked at all, and the result was found years before the
quantum hardware to exploit it. [2] The timeline of cryptographic research has
compressed.

Second, the asymptotic framing is a warning about parameter scaling. The new
attack's advantage does not apply to the standards as parameterised, but the
analysis shows that if the standards had been scaled in one direction rather than
another, their quantum security would have increased more slowly than previously
believed. [2] Standards are frozen; the ability to respond to a scaling lesson
is not.

Third, and decisively, the finding changed what an informed buyer asks for. The
Incident Review Group's recommendations are not an abstract statement of principle;
they are a specification for a product:

1. Continue the transition, because delaying it prolongs reliance on systems that
   can be broken with far fewer quantum resources than the new attack requires.
2. Choose the highest security level each application can support.
3. Encourage hybrids that combine schemes based on different mathematical
   foundations.
4. Design agile systems so that individual schemes can be replaced quickly.
5. Strongly urge standards bodies to prioritise additional public-key systems based
   on diverse designs, even at some cost in efficiency.
6. Ask frontier AI laboratories to work with the cryptographic community, to share
   what they tried and what resisted attack, and to treat cryptanalysis as an
   investment rather than a side effect. [2]

Recommendations 3 and 4 are the HADES charter written by people who did not have
a HADES to point at. They are also, notably, the same two properties that the
acronym encodes.

## 2.4 What the other three papers did

The three reduction papers are, if anything, more reassuring than the attack paper,
and their direction matters for design. They establish new connections between
lattice problems, showing that breaking certain schemes built on *unstructured*
lattices is at least as hard as solving worst-case lattice problems, with better
bounds than were known, and that public-key encryption can be built from a
GapSVP-style assumption with an adaptive reduction to decision LWE. [1]

The effect is to raise confidence in the unstructured-lattice family, which is the
family used by schemes such as FrodoKEM, and which is a code-based-free,
lattice-based alternative with entirely different structural assumptions from the
module-lattice family that ML-KEM and ML-DSA depend on. The Anthropic assessment
is explicit that no improvement was found in classical attacks on mainstream lattice
cryptosystems of either flavour, and none in quantum attacks on unstructured
lattices. [2]

This is the practical shape of algorithmic diversity: two families, one of which
just produced a surprise, and a standards process that is already trying to
populate the other.

## 2.5 The disclosure machinery around it

The finding did not arrive in isolation, and the surrounding pattern is as
instructive as the mathematics.

In July 2025, Anthropic reported that an internal model had found mathematical
weaknesses in HAWK, a NIST post-quantum signature candidate, halving its effective
key strength. HAWK was never deployed, and it has since been withdrawn from the
round-three candidate list. [9][45] On 16 November 2026 Anthropic updated its
coordinated vulnerability disclosure policy timelines in response to AI-enabled
vulnerability discovery. [8] On 30 November 2026, the same day as the lattice
papers, Anthropic's Frontier Red Team published details of an 18-year-old remote
code execution flaw in the TianoCore EDK II network-boot driver used by most
server firmware, tracked as CVE-2026-97631, coordinated with TianoCore and
vendors including AMI, Insyde, AMD, Intel, Dell and Supermicro. [7]

Three points follow. First, a machine-found mathematical weakness in a standards
candidate is now a routine occurrence rather than a curiosity, and the standards
process has responded by withdrawing the candidate. Second, the disclosure
machinery around AI-assisted cryptanalysis is maturing fast enough that the
coordination itself is becoming a routine part of the release. Third, the two
releases on the same day are not coincidental: the same model, with the same
access to deep technical material, is being pointed at mathematics and at systems
code, and both produce findings that require a coordinated response.

## 2.6 The correct response, and the incorrect one

The incorrect response is to read the finding as a reason to wait. That is exactly
what the Incident Review Group argued against, and the argument is airtight: the
new attack is vastly more expensive than the classical attacks it would replace,
and a classical attack on RSA or elliptic curves remains available to any adversary
with a quantum computer today. Waiting for the lattice result to be improved
before migrating means waiting with classical key exchange while the classical
attack gets cheaper.

The correct response has three parts, and they are the three parts of this book.

Deploy the hybrid now. A hybrid handshake protected by X25519MLKEM768 is not
exposed to a break in lattices, because the X25519 half survives it, and it is not
exposed to a break in elliptic curves, because the ML-KEM half survives that. The
hybrid is not a compromise between two risks; it is the construction that is
genuinely robust to both.

Instrument the estate so that you know what is actually negotiated. Not what the
configuration says, not what the library defaults to, not what the vendor's
roadmap promises. What the handshake on the wire negotiated, per connection.

Keep the algorithm in policy. A system whose algorithm is a constant in a source
file has a migration project waiting for it. A system whose algorithm is a
configuration value with a registry behind it has a migration afternoon.

## 2.7 A note on what this chapter does not claim

Nothing in this chapter should be read as a claim that the finding was a near
miss, that ML-KEM or ML-DSA should be withdrawn, or that parameter sizes need to
change. Anthropic's own assessment is that ML-KEM and ML-DSA remain among the
strongest available public-key algorithms and that no parameter change is needed.
Independent cryptographers interviewed at the time characterised the result as a
significant theoretical advance with no immediate operational consequence, and one
of them noted that it means the community now has a better idea of the strengths
and weaknesses of existing post-quantum systems and of what future upgrades should
look like. [4][5][6]

What the finding did is make the cost of a slow migration visible. A migration
that takes fifteen years, started in 2026, ends in 2041, in a world where the
attack that matters may have been improved in the interim by the same kind of
effort that produced this result. A migration that takes three years ends in 2029,
in a world where the classical algorithms are still the ones that break first.

That is the entire argument of this book, and it is why the title is a welcome
rather than a warning. The systems that need to be secured are the ones that will
not be rewritten. The rest is engineering.
