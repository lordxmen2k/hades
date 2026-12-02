---
part: "Part II - The Standards"
number: 10
title: "Signatures Beyond TLS"
subtitle: "SSH, mail, VPN, code and firmware, and the deadline arithmetic for each"
---

# Chapter 10: Signatures Beyond TLS

## 10.1 Why this chapter exists

The key exchange problem is largely solved. The signature problem is not, and it
is spread across half a dozen protocols that each have their own deadlines and
their own state of readiness. A migration plan that covers only HTTPS is a
migration plan that covers the easy part.

This chapter takes each of them in turn: what is post-quantum today, what is
coming, and what the deadline arithmetic says about the order of work.

## 10.2 SSH

SSH is the most advanced of the non-TLS protocols, and it is a useful example of
how quickly a small, opinionated user base can move.

OpenSSH has offered post-quantum key agreement by default since version 9.0 in
April 2022, initially using sntrup761x25519-sha512. Version 9.9 added a second
post-quantum key agreement, mlkem768x25519-sha256, which became the new default
in version 10.0 in April 2025. [24]

Version 10.1, released on 6 October 2025, added a warning to the client when the
connection negotiates a non-post-quantum key agreement algorithm, citing the risk
of store-now, decrypt-later attacks, with the text stating that the session may
be vulnerable and that the server may need to be upgraded. The warning is on by
default and can be controlled with the WarnWeakCrypto option. [24][25]

OpenSSH's own documentation states that a post-quantum signature scheme is
expected to be implemented in the near future. [25] Until it is, SSH host keys
and user keys remain classical, and the same forgery argument applies as to
certificates: an adversary who breaks the host key algorithm in 2045 can
impersonate the host to a verifier running in 2045.

For a system that provisions hosts automatically, the practical consequence is
that host keys are usually ephemeral in modern infrastructure, generated at first
boot and never persisted, which limits the exposure. The systems where SSH host
keys persist for years, and where those keys authorise production access, are
the ones to inventory first.

## 10.3 Mail

Mail is the protocol with the longest history of long-lived signatures and the
worst ratio of exposure to readiness.

S/MIME, the mail security standard built on the Cryptographic Message Syntax,
has no post-quantum path. The first LAMPS working-group draft using FrodoKEM in
CMS was published on 30 October 2026, with a companion certificate draft
published the previous day. Both remain active working-group documents, neither
is a published RFC, and neither creates a sender requirement, a deployment
mandate, a rollout date or a migration deadline. [30]

The draft's framing is instructive about the appropriate audience: the
practical audience is S/MIME client implementers and certificate teams
evaluating post-quantum encryption, not domain owners changing their email
settings. [30]

FrodoKEM is worth noting as an example of a different design point from
ML-KEM. It is an unstructured lattice scheme, and it is precisely the family
whose foundations the November 2026 papers strengthened. [1][2] It is also
considerably larger and slower than ML-KEM, which is why it appears in an
experiment rather than in a default.

The realistic conclusion for mail is that organisations whose mail carries
long-lived confidential content should be planning for a post-quantum mail
migration that has not yet been standardised, and the practical preparation is
to know which mail systems carry which sensitivities, because the migration
cannot be specified yet.

OpenPGP, by contrast, has moved. RFC 9980, published in June 2026, adds
post-quantum cryptography to OpenPGP as composites with a classical algorithm:
ML-KEM with X25519 or X448 for encryption, ML-DSA with Ed25519 or Ed448 for
signatures, and SLH-DSA as a standalone signature. [28] The gap is in
implementation and in the tools around it: the hosting platforms have not
adopted post-quantum signing keys, with GitHub listing RSA, ElGamal, DSA, ECDH,
ECDSA and EdDSA for GPG, and GitLab listing ED25519, ED25519_SK, RSA, ECDSA and
ECDSA_SK for SSH signing keys, with no post-quantum or hybrid type in either
list. [28]

## 10.4 Virtual private networks

IPsec is the protocol family where the standards work is furthest along and the
deployment is slowest.

The Internet Key Exchange Protocol version 2 has an active draft, now at
revision 07, specifying how to use ML-KEM either on its own or as an additional
key exchange alongside a traditional one, allowing the negotiation of IKE and
Child SA keys that are safe against cryptographically relevant quantum
computers. The document was submitted to the IESG for publication, passed the
IESG evaluation, and had a shepherding review completed in June 2026. [31]

Enterprise and site-to-site VPN deployment is the practical bottleneck. A VPN
terminator is usually a purchased appliance with a firmware lifecycle measured
in years, and the classical risk it carries is a long-lived key exchange for
traffic that, in many cases, is the most sensitive traffic in the estate.

This is a category where the deadline arithmetic is least forgiving. A VPN
device bought in 2026 is very likely to still be deployed in 2031, and if its
key exchange is classical at that point, the traffic it carried is recoverable
by an adversary with a quantum computer. Any procurement process that runs
today should be specifying post-quantum key exchange as a requirement, because
the hardware being bought now will outlive the deadline.

## 10.5 Code and artifact signing

The software supply chain is the largest signing estate in most organisations,
and it is where the readiness statistics are most uncomfortable.

Sigstore's algorithm registry lists RSA, ECDSA and Ed25519, and lists ML-DSA as
experimental and currently not operational within Sigstore. Fulcio 1.10.1 can
issue experimental ML-DSA certificates, but the Sigstore client tooling does not
yet support them. Sigstore plans a separate post-quantum stack, rooted in an
ML-DSA-signed TUF repository, with a production public instance targeted for
mid-2027. [28]

Sigstore's own summit material frames the migration as an opportunity to
redesign rather than retrofit, aligning with transparency standards, simplifying
the identity or signature transparency format into a shared one with Sigsum,
leveraging tile-backed logs to support high-throughput transparency, and
reusing Rekor v2 infrastructure. [29]

The package registries are behind. The npm registry's signatures use ECDSA
P-256, with only ecdsa-sha2-nistp256 currently supported by the npm CLI, and
the Go checksum database signs with Ed25519, the only key type its note format
defines. [28]

The deadline arithmetic here is the most sensitive in the chapter, because
software signing keys are the perfect target. A build system signing key is
used to attest to artifacts that may still be running in twenty years, on
machines that may still be receiving updates in twenty years. The consumer of
the signature is the machine, and the machine's verification policy is written
in 2026 and executed in 2046.

The practical preparation available today is straightforward and does not
require waiting for Sigstore: treat the classical signing key of a release
pipeline as a long-lived secret with a decade of exposure, and start moving
those pipelines to a post-quantum signature path using the algorithm that is
available, which for a private pipeline is ML-DSA today.

## 10.6 Firmware signing

Firmware is the strongest case for a hash-based signature, because the verifier
is the device, and the device was manufactured years before the signature
algorithm was chosen.

NIST SP 800-208, final since 2020, specifies LMS and XMSS, the stateful
hash-based signatures, explicitly for uses such as firmware signing. [10][45]
Their virtue is that a verifier can be built today for a signature scheme that
does not exist yet, because verification requires only a hash function and a
small amount of public key material.

The Anthropic Frontier Red Team's disclosure of CVE-2026-97631, an 18-year-old
remote code execution flaw in the EDK II network-boot driver used by most server
firmware, coordinated with TianoCore and vendors including AMI, Insyde, AMD,
Intel, Dell and Supermicro, is a reminder of the scale of the firmware
attestation problem. [7] Devices that boot from network firmware are running
code whose signature infrastructure has not been modernised in two decades, and
a signature algorithm that breaks in 2045 is a signature algorithm that will.

## 10.7 Document signing

Long-lived document signatures, including qualified electronic signatures under
eIDAS and similar regimes, have the same structure as code signing and the same
exposure. The algorithms that will be required are still being specified, and the
existing trust chains have a horizon problem of their own: a document signed in
2026 with a certificate whose validity ends in 2027 must still be verifiable in
2046 under the applicable retention rules.

The practical guidance is to separate the two concerns. The signature must be
verifiable for as long as the document is retained, and the certificate must be
verifiable for as long as the document is retained. These are the same problem,
and both are solved by choosing a signature algorithm with a long horizon, not
by managing certificates well.

## 10.8 The order of work

Putting the deadline arithmetic together across the six protocols produces an
order that is not the order of familiarity.

First: key exchange, everywhere, because it is the largest reduction in
harvest-now exposure and it is deployable today. Second: signing, in the
pipelines whose verifiers outlive the migration, which means release and firmware
signing ahead of document signing. Third: the protocols with the longest
standardisation horizons, which means mail, and which therefore need the most
lead time even though they have the least immediate tooling. Fourth: the
appliances, which need to be in the requirements of purchases being made now.

The mistakes to avoid are all the same mistake. Migrating a protocol that is
easy to migrate because it is popular, and leaving a protocol that is hard to
migrate because it is obscure, is how an estate ends up protected against the
adversary who records bulk web traffic and exposed against the adversary who
records a firmware update channel.
