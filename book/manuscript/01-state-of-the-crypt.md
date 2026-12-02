---
part: "Part I - The Inflection"
number: 1
title: "The State of the Crypt"
subtitle: "What actually breaks, when it breaks, and who pays for the wait"
---

# Chapter 1: The State of the Crypt


{{figure fig-01-path.svg|The request path and who owns the cryptography on each leg}}


## 1.1 What quantum computing threatens, precisely

The phrase "quantum computers break encryption" is inaccurate in a way that damages
planning, because it collapses three separate things into one. A cryptographically
relevant quantum computer does not break encryption. It breaks two specific classes
of public-key algorithm, and it does nothing at all to symmetric cryptography beyond
what a classical computer cannot already do at double the key length.

The two vulnerable classes are the ones that underpin public-key key agreement and
public-key signatures: integer factorisation, which underpins RSA, and the elliptic
curve discrete logarithm problem, which underpins ECDSA, ECDH, EdDSA and the
Diffie-Hellman key exchange in every TLS handshake you have ever made. The threat
model is Shor's algorithm and its variants, which solve both problems in time
polynomial in the size of the input, given a sufficiently large fault-tolerant
quantum computer.

Everything else holds. AES-256 resists Grover-style search with a square-root
quantum speedup, which is indistinguishable from a security margin already paid for
by using 256-bit keys. SHA-256 and SHA-3 resist collision attacks at a comparable
advantage. Symmetric cryptography, hash functions, and the key derivation that
depends on them are not what is ending.

The consequence for a systems operator is narrower than the headlines suggest and
more specific. The systems at risk are the ones that rely on RSA or elliptic curves
for *key establishment* and for *signatures*, and the exposure that matters is not
the traffic of the day but the traffic that an adversary can archive today and
decrypt in fifteen or twenty years.

## 1.2 Harvest now, decrypt later

This is the concept that converts a cryptographic risk into an engineering deadline.
An adversary who cannot break TLS today does not need to. They record the
handshake, including the ephemeral public values, and store it. They do this
cheaply, at scale, for years. When a cryptographically relevant quantum computer
exists, they run Shor's algorithm against the stored key exchange and recover the
session key, then read the archived traffic.

The economics of that operation are no longer hypothetical in the way they were a
decade ago. A 2026 study modelling harvest-now, decrypt-later attacks as an economic
problem, with an open-source testbed that reproduces the full attack sequence
across TLS 1.2, TLS 1.3, QUIC and SSH, concludes that storing a one percent
selective harvest of global encrypted traffic costs on the order of 10^19 bytes per
year, roughly 10^9 US dollars annually at conservative cloud archive pricing, and
less on tape. [15]

Put differently: the adversary's storage bill for twenty years of one percent of
the Internet's encrypted traffic is on the order of tens of billions of dollars.
That is a large number. It is also a number that every intelligence agency, every
state actor and every large criminal organisation can absorb, and that the
sensitivity of the data justifies.

The Mihir Bellare and Shafi Goldwasser framing of the problem, later formalised as
the timing inequality, states it exactly: if the time your data must remain secret
plus the time your migration takes is greater than the time until a quantum
computer can break the algorithm, you have already lost. Nothing about the
migration changes the first term. Only the second term is under your control.

## 1.3 The data that cannot be re-collected

This is why the deadline is a deadline and not a preference. Some categories of
data have a second life measured in decades, and the cryptography protecting them
in transit today has to survive a break that happens after their entire useful life
has ended.

Long-lived scientific and medical data is the obvious case: genomic sequences,
clinical trial records, imaging archives and longitudinal cohorts. A break in 2043
discloses a 2026 sample. So does national defence traffic with classification
lifetimes that outlast any hardware refresh cycle. So does the long tail of
infrastructure whose compromise is not about the data but about the ability to forge
a signature: firmware signing roots, code-signing intermediates, the public key
infrastructure that issues certificates, and the root of trust for software update
channels.

For the last group the risk is not decryption at all. It is forgery. An adversary
who breaks ECDSA in 2041 can mint a certificate for a domain, or sign a firmware
image, that looks authentic to a verifier running in 2041. The verification
happens long after the key exchange that carried the payload, which means that the
algorithm protecting the *signature* has to have been post-quantum from the moment
the signature was made.

That is the argument for migrating signatures and certificates on a clock, rather
than treating key exchange as the whole job. It is also why a post-quantum
certificate is not a nice-to-have that can wait for the ecosystem to catch up.

## 1.4 What has already changed

Three things have already changed, and they are easy to miss because none of them
produced a headline.

The first is the key exchange. Chrome has negotiated a post-quantum hybrid group by
default since version 131 in November 2024, having shipped the pre-standard variant
in version 124 in April 2024. Firefox followed with version 132 in October 2024,
and the Apple 26 releases in September 2025 offered the group by default on iOS and
macOS. [17] RFC 10024 standardised the construction in August 2026 under the names
X25519MLKEM768, SecP256r1MLKEM768 and SecP384r1MLKEM1024, with RFC 9954
specifying the hybrid key exchange itself in July 2026 and RFC 9794 fixing the
terminology. [14][15][16] OpenSSH has defaulted to a post-quantum key agreement
since version 10.0 in April 2025, and version 10.1, released in October 2025, warns
on the console when a connection negotiates a classical algorithm, citing the
store-now, decrypt-later risk explicitly. [24][25]

The second is the clock. NIST published IR 8547 in October 2026, deprecating
quantum-vulnerable public-key algorithms after 2030 and disallowing them under NIST
standards after 2035, and recommending ML-KEM-768 as the default parameter set. [10]
Executive Order 14412 of 22 June 2026 and OMB Memorandum M-26-15 of 24 June 2026
converted that guidance into obligations for United States federal agencies and
their contractors, with 31 December 2030 as the date for post-quantum key
establishment and 31 December 2031 for digital signatures on high-value assets and
high-impact systems. [11][12]

The third is the perception of risk itself. In March 2026, Google Quantum AI
published updated resource estimates for the quantum computation required to break
the 256-bit elliptic curve discrete logarithm problem, together with a method for
disclosing such a vulnerability under a zero-knowledge proof so that it can be
verified without publishing a roadmap for adversaries. Two circuits are given: one
requiring fewer than 1,200 logical qubits and 90 million Toffoli gates, the other
fewer than 1,450 logical qubits and 70 million Toffoli gates. [13] The direction of
travel in that field has consistently been toward cheaper attacks, not dearer ones.

## 1.5 The gap that remains

Set those three changes against the state of the Internet and the shape of the
remaining problem becomes clear.

At the public edge of the network, the migration is largely finished and it was
finished by someone other than the operator: the browser asked for a post-quantum
group, the content delivery network provided one, and no application had to change.
By September 2026 roughly seventy percent of browser-generated traffic reaching
Cloudflare's network was protected with hybrid ML-KEM, and Cloudflare moved its own
internal full-post-quantum target to 2029. [17][18][20]

Behind that edge, the picture is the opposite. Cloudflare's own automated scanning
of origin servers found that the share of origins capable of a post-quantum key
exchange grew from half a percent to 12.8 percent between 2023 and September 2026,
and the share of origins it connects to using hybrid key exchange remains around
fifteen percent. [18][19] The number that matters is not how many origins *could*
be post-quantum but how many *are*, and the answer is that the overwhelming
majority of the servers actually running applications are still classical.

And behind the origins, the identity layer is not moving at all. As of 30 September
2026 no certificate authority was issuing post-quantum certificates trusted by any
major browser root programme; the most advanced offering, DigiCert's Trust
Lifecycle Manager, provides ML-DSA and SLH-DSA certificates for private trust
hierarchies and composite certificates combining ML-DSA with RSA or ECDSA, and
Let's Encrypt had announced no timeline at all. [27]

That is the landscape this book is written against. The standards are done, the
edge is done, the deadline is fixed, and the work is in the two places where the
operator has to act: the servers, and the identity.

## 1.6 What follows from this

Three conclusions shape everything that follows.

**The remaining work is a deployment problem, not an invention problem.** The
algorithms exist, are standardised, and are implemented in every runtime that
matters. What is missing is a mechanism that upgrades a server estate without
requiring the servers to be rebuilt, and a mechanism that gives those servers an
identity when no certificate authority will issue one.

**Agility is now a requirement rather than an aspiration.** The reason is not that
ML-KEM is broken. It is that the cost of being unable to swap an algorithm later
is high, and the probability of needing to is no longer negligible.

**Measurement is the only honest basis for planning.** The gap between "the server
was upgraded" and "the connection was protected" is exactly the gap between a
library default and a hardened configuration, and no survey of intentions will find
it. Part III returns to this at length, because the industry's readiness
statistics are, on inspection, mostly measurements of how people talk about the
problem rather than of what their systems do.
