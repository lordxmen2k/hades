---
part: "Part II - The Standards"
number: 9
title: "The Certificate Problem"
subtitle: "Identity cannot be bought yet, so it has to be built"
---

# Chapter 9: The Certificate Problem

## 9.1 The asymmetry of the transition

Everything up to this point has been about key exchange, and key exchange is
solved. This chapter is about the other half, and it is the harder half, because
the key exchange can be upgraded by two parties who both decide to upgrade,
while identity requires a third party to change its mind.

A certificate is a statement by a certificate authority about a public key, and
its usefulness depends on a root programme that has decided to trust the
authority. The chain of trust for a website certificate runs from the leaf
certificate, through one or two intermediates, to a root that a browser's root
store contains. Every one of those objects is signed with an algorithm that
breaks, eventually.

The certificate chain is, cryptographically, the longest-lived artifact in the
system. A transport session lasts seconds. A certificate is valid for weeks or
months. The root of trust is valid for decades. So the chain is exactly where a
break in 2045 does the most damage: it lets an adversary forge a certificate for
any domain, for any time in the past, and any verifier in the future will accept
it.

## 9.2 Why no certificate authority can serve you today

As of 30 September 2026, no certificate authority was issuing post-quantum
certificates that are trusted by default in a major browser's ordinary public
root programme. [27]

The capability behind that statement is real. DigiCert is the most advanced, and
through Trust Lifecycle Manager it offers ML-DSA certificates at ML-DSA-44,
ML-DSA-65 and ML-DSA-87 key sizes for private PKI use, with the same certificate
profile workflow as classical certificates, SLH-DSA certificates across all
parameter sets, and composite certificates combining ML-DSA with RSA or ECDSA for
hybrid authentication. Composite and Falcon certificates are marked experimental
and are available through DigiCert LABS, which also provides free quantum-safe
test certificates. [27]

The constraint is not the issuer's capability. It is that browser root programmes
do not yet contain post-quantum root certificates, so DigiCert cannot issue a
publicly trusted post-quantum certificate however willing it is to. [27]

Entrust's position is different in kind rather than degree. Its nShield hardware
security modules support ML-KEM, ML-DSA and SLH-DSA, which means it can generate
and sign with post-quantum keys inside a validated boundary, but it had not
launched a production post-quantum certificate issuance service equivalent to
DigiCert's. [27] Let's Encrypt, whose mission of universal HTTPS adoption
through automation makes it the most consequential issuer of all, had announced
no timeline for post-quantum issuance. [27]

## 9.3 The standardisation work in progress

The IETF LAMPS working group is where the certificate formats are being
specified. The multiple-public-key approach, which embeds alternative
cryptographic material in X.509 version 3 extensions, in CRLs and in PKCS #10
certificate signing requests, has been in the working group for years: the
original approach describes the mechanics of placing an alternative public key
and an alternative signature into custom extensions, which effectively embeds
multiple certificate chains within a single chain, and it does so explicitly to
support a PKI's transition from a classical public-key algorithm to a
quantum-safe one while maintaining backwards compatibility with systems using the
existing algorithms. [26]

The hybrid signature constructions are named in RFC 9794 as parallel signatures,
composite signatures and nested signatures, and the composite form is the one
that presents a single interface, which matters for adoption. [15]

The current state of that work is the point to hold on to: the certificate path
is not blocked by mathematics or by implementation. It is blocked by a consensus
process involving dozens of browser vendors, operating system vendors, root
programme operators and certificate authorities, each of which has a
compatibility burden that is independent of everyone else's. The timeline is
therefore set by the slowest participant's incentive rather than by the
fastest participant's capability.

## 9.4 The size problem, which is the real problem

Post-quantum signatures are large. An ML-DSA signature is measured in
kilobytes. A chain of two such certificates plus a root is a chain of several
kilobytes, transmitted in the handshake before any application data flows.

Three things break or get expensive at that size.

**The ClientHello and the certificate chain together exceed the path MTU.**
The largest TLS 1.3 handshake measured with a hybrid key exchange was 7,544
bytes, spanning seven to eight TCP packets. [21] Adding a post-quantum
certificate chain to that is a further step change, and it pushes the first
flight of the handshake into multiple segments at every hop.

**Middleboxes and caches assume small chains.** Certificate chains are cached
by clients, by intermediaries and by hardware appliances. A chain an order of
magnitude larger costs more to store, more to transfer and more to parse, and
some appliances have hard limits.

**Revocation checking costs more.** The certificate revocation list and the
OCSP responder's response are both fetched over the network, and both are
sized in bytes per response. A post-quantum chain's signature verification is
also more expensive, because signature verification is not a symmetric
operation.

## 9.5 The interim path: identity out of band

This is where the design of this book diverges from what a certificate authority
would tell you, and the divergence is deliberate.

The reference implementation does not attempt to issue certificates. It issues
**identity documents**: an ML-DSA-65 key pair, a published public half, a
fingerprint, and detached signatures over documents that the identity vouches
for. The peer verifies the signature and compares the fingerprint against a value
it obtained out of band. [21]

The trust model is the one that transparency-log-based software signing already
uses for key rotation. Sigstore's model is that a client obtains an identity
token, a certificate authority issues a short-lived certificate binding that
identity to an ephemeral key, the key signs the artifact, the signature is logged
in a transparency log, and the key is then destroyed. [29] The principle is that
key distribution, not key longevity, is what needs a trust anchor.

The same principle applies to a server identity. The operator holds a long-lived
ML-DSA-65 key pair. The public half is distributed through whatever channel
already carries trust for the host: the configuration management system, the
provisioning pipeline, the hardware attestation record, or a TUF repository. The
peer pins the fingerprint, and from that moment the peer has a quantum-safe
identity for that host that does not depend on a browser root programme adding
anything.

What this buys and what it does not is worth stating precisely.

It buys a post-quantum identity today, on a system that today has no post-quantum
identity at all. It buys it in the server operator's own trust chain, which is
the only chain that is actually under the operator's control. And it buys it in a
form that a certificate authority's eventual post-quantum certificates can be
layered *over*, because a composite chain can carry both the classical
certificate and the post-quantum identity, and the verifier can check either.

It does not buy browser-trusted post-quantum identity. It does not buy revocation
in the web PKI sense. And it does not remove the requirement to migrate the
certificate chain when the ecosystem arrives, because a pinned identity is not a
certificate and does not appear in a Certificate Transparency log.

## 9.6 What to do while waiting

Four things, in order.

**Publish the identity and pin it.** The operator generates the key pair, the
public half is distributed through the existing trust channel, and every consumer
of that channel is updated to verify. The fingerprint is recorded in the
inventory alongside the endpoint it belongs to.

**Keep the classical certificate.** The post-quantum identity supplements the
certificate; it does not replace it. Clients that have not been updated still
need the certificate to authenticate the server.

**Expect composite chains.** When root programmes do act, the first deployments
will be composite: a chain carrying a classical signature and a post-quantum
signature over the same key material, so that a verifier with only classical
capability still accepts the chain. The out-of-band identity and the composite
chain are complementary, not competing.

**Do not wait to do the key exchange.** This is the asymmetry again. The key
exchange can be finished this quarter. The certificate path cannot. An operator
who waits for the certificate path to migrate the key exchange is exposed for the
whole wait, for no benefit, because the key exchange protection does not depend
on the certificate path at all.

## 9.7 The deadline arithmetic

The federal deadline for post-quantum digital signatures on high-value assets is
31 December 2031. [11] The certificate ecosystem had not produced a publicly
trusted post-quantum certificate as of 30 September 2026. [27]

If the ecosystem needs two years to agree on formats and three years for root
programmes to incorporate them and certificate authorities to issue and browsers
to accept, the deadline is met with little margin, and any estate that has
treated the certificate problem as someone else's problem will be discovering the
margin is not there in 2029 rather than in 2026.

The purpose of the out-of-band identity channel is to make that discovery
unnecessary: it moves the estate's identity posture from "waiting on a process
the operator does not control" to "operated, measured and pinned, today", with a
composite chain to be added later when it exists.
