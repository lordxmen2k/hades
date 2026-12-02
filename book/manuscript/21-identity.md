---
part: "Part IV - Building HADES"
number: 21
title: "The Identity Channel"
subtitle: "A quantum-safe identity that does not wait for a root programme"
---

# Chapter 21: The Identity Channel

## 21.1 The gap, restated

Chapter 9 established the problem. Key exchange can be upgraded today by two
parties who both decide to upgrade. Identity cannot, because the identity of a
website is asserted by a certificate authority whose signature a browser trusts,
and no such authority issues a post-quantum certificate that any major browser
root programme currently trusts. [27]

The deadline for post-quantum digital signatures on high-value assets is 31
December 2031. [11] The measurement that matters is not whether the ecosystem
will arrive in time; it is whether the estate has done anything about the gap
while waiting.

This chapter is about the gap, and the answer is an identity channel that does
not depend on the ecosystem.

## 21.2 The design

The identity channel has four parts.

**A key pair.** ML-DSA-65, generated locally, with the private key never
leaving the operator's control.

**A published identity document.** A small JSON file carrying the algorithm, the
creation time, the validity window, the encoded public key, and the SHA-256
fingerprint of that key.

**A detached signature.** A JSON file carrying the SHA-256 digest of a document,
the signature over that digest, the fingerprint of the signing key, and the time
of signing.

**A pinned fingerprint.** The value that a peer holds out of band and that
verification checks the presented key against.

The trust model is the one that transparency-log-based software signing already
uses for key rotation: the distribution of the key is the trust anchor, and the
signature is the evidence. [29]

## 21.3 Why ML-DSA-65

The choice among the three standardised signature parameter sets is a trade of
size against performance.

ML-DSA-44 is the smallest and the fastest. ML-DSA-87 is the largest and the
slowest, and it is the one to choose when the signature must remain valid for
decades and the verification rate is not a concern. ML-DSA-65 sits between them
and is the default in this implementation, on the grounds that the identity
document is verified rarely and by automated processes rather than by
interactive users, so the performance of the higher parameter set is rarely the
binding constraint while the additional margin is cheap.

For a signing pipeline that signs every release of every service, the
performance of the parameter set is a real constraint, and the right answer there
is to measure: generate a key, sign a thousand documents, and see what the
machine does.

## 21.4 The listing

{{listing internal/identity/identity.go}}

## 21.5 The tests

{{listing internal/identity/identity_test.go}}

## 21.6 Reading the code

Three decisions in the listing are worth stating explicitly.

**The signature is over a digest, not over the document.** The document's
SHA-256 digest is what is signed. This is the standard pattern for detached
signatures of large artifacts, and it means the signature is a fixed size
regardless of the document's size. The consequence for verification is that the
verifier must have the document, which is the point of a detached signature.

**The context string is fixed.** The signature is computed with the context
"HADES identity v1", which is part of the construction and not decoration. It
prevents a signature produced in one role from being replayed in another, which
is the standard reason for including a context in a signature scheme.

**Fingerprint mismatches are distinguished from invalid signatures.** A document
whose digest does not match the signature, and a signature made by a different
key, produce different errors, because they call for different responses. The
first means the document changed; the second means the wrong key was presented.

**Validity windows are enforced.** An identity that has expired is rejected
even when its signature is perfectly valid, which is what makes rotation
possible without a key compromise.

## 21.7 The command line

§§§bash
# create an identity
hades-id keygen --private hades.key.json --public hades.pub.json --valid-for 8760h

# publish it
#   the public half goes wherever the peer already trusts the host

# sign a release artifact
hades-id sign --private hades.key.json --document release.bin --out release.sig.json

# verify before release
hades-id verify --public hades.pub.json --document release.bin --signature release.sig.json

# print the fingerprint to pin
hades-id fingerprint --public hades.pub.json
§§§

The private identity file is written with owner-only permissions, and the public
file is the one that travels.

## 21.8 Key custody

The private key is a file, and a file is a poor place for a key that will be
valid for a decade. Three levels of custody, in increasing order of effort.

**A file, encrypted at rest.** The private identity is encrypted with a secret
from the platform's key management service or an equivalent hardware-backed
store, and decrypted only at the moment of signing. This is the minimum, and it
is adequate for a signing pipeline that runs in a controlled environment.

**A hardware-backed store.** The key material is generated inside a hardware
security module and never leaves it. Both Entrust's nShield modules and
Thales Luna firmware 7.9.0 support ML-DSA and ML-KEM, so this is available
today with hardware that exists. [27][41]

**A signing service.** A dedicated service holds the key and signs on request,
with the request authenticated and the result recorded. This is the right answer
for an estate with many pipelines and a compliance requirement, and it is also
the shape that transparency-log-based signing already uses, where the key is
ephemeral and the trust anchor is the log. [29]

The implementation in this book supports the first level directly and is
deliberately indifferent to the other two, because the algorithm is the same and
the custody is a deployment decision.

## 21.9 How the peer uses it

The verification sequence for a peer is short.

1. Obtain the public identity from the out-of-band channel that already carries
   trust for the host.
2. Compute its fingerprint and compare it with the pinned value.
3. Verify the signature over the document.
4. Check the validity window.

Steps two and three are independent, and the order matters. The fingerprint check
establishes that the key is the one that was pinned; the signature check
establishes that the document is the one that was signed. A verifier that
skips the first step will accept a valid signature from an attacker's key, which
is the failure that turns a signature scheme into an inconvenience.

## 21.10 What this does not do

It does not replace certificates. A peer that has not been updated will not
check the identity, and the server will still present a classical certificate.
It does not appear in a Certificate Transparency log. It does not carry
revocation in the web PKI sense; it carries an expiry window, which is a
weaker mechanism but a real one.

It also does not solve the browser case, and it is worth being clear about why.
A browser connecting to a website has no channel to receive an out-of-band
fingerprint. The browser's trust store is the channel, and it is the one the
ecosystem has not yet updated. For browser-facing services, the identity channel
is an internal and partner-facing control today, and it is the bridge that a
future composite certificate can be built over, because a peer that already
trusts the operator's key is a peer that can verify a composite chain without
further change.

## 21.11 The migration value

The value of the identity channel is that it converts a blocked problem into a
solved one.

Without it, a post-quantum identity is a dependency on a process with dozens of
participants and no published schedule, and the estate's identity posture is
therefore whatever that process delivers, whenever it delivers it.

With it, the estate has a post-quantum identity today, in its own trust chain,
verifiable by any peer that has been updated, and independent of the root
programmes. When the composite chains arrive, the operator's key is already
there to be included, and the migration is a change of certificate rather than
a change of trust architecture.

That is the difference between an estate that is waiting and an estate that is
ready.
