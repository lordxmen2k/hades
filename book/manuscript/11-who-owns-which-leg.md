---
part: "Part III - The Market"
number: 11
title: "Who Owns Which Leg"
subtitle: "The market has organised itself, and the gap is in the middle"
---

# Chapter 11: Who Owns Which Leg

## 11.1 A path with five segments

A request to a website crosses five security boundaries before it reaches the
data, and at each boundary the cryptography changes owner.

1. **The visitor and the content delivery network.** The network terminates the
   browser's TLS connection. This leg is post-quantum in the large networks and
   has been for over a year. [17][18]
2. **The network and the origin server.** The connection between the edge and the
   application. This leg is overwhelmingly classical, and it is the leg this
   book is about. [18]
3. **The origin server and its own dependencies.** The application talking to its
   database, its cache, its queue, its identity provider and its peers. Almost
   entirely classical, and almost entirely invisible to the operator, because
   the applications are not configured with an eye to cryptography at all.
4. **The signing layer.** Certificates, release signing, firmware, mail,
   documents. Blocked, partly by the certificate ecosystem and partly by
   habit.
5. **The storage layer.** Backups, archives, data at rest. Whatever protects
   data at rest, plus whatever protects the key that protects it.

The market has a product for each segment, and the products do not compose. The
purpose of this chapter is to map them, because the absence of a product that
spans segments two and three is the commercial observation on which this book
rests.

## 11.2 The edge

The edge segment is owned by content delivery networks and by the browser
vendors, and it was solved by them without the operator doing anything. Chrome
has offered a post-quantum hybrid group by default since November 2024, Firefox
since October 2024, and the Apple 26 releases since September 2025. [17] Cloudflare
terminates hybrid ML-KEM for a large majority of browser traffic and reports
roughly seventy percent of browser-generated traffic to its network as protected
by September 2026. [18]

It is worth noticing what the edge vendors did not have to do. They did not have
to change the application. They did not have to get a new certificate. They
changed the edge configuration, and the change propagated to every customer
simultaneously and for free.

That is the shape of a successful migration: the component that changed was the
one closest to the untrusted network, and the change was invisible to everything
downstream.

## 11.3 Key custody

The key custody segment is owned by the cloud providers and by the hardware
vendors, and it has been remarkably responsive.

AWS Key Management Service added ML-KEM support on 26 October 2026, covering all
three FIPS 203 parameter sets, protecting the private key of an ML-KEM key pair
inside FIPS 140-3 Level 3 validated hardware security modules, and available in
every region where KMS runs except the Middle East (UAE), Middle East (Bahrain)
and China. AWS KMS has supported ML-DSA signing keys since June 2025, and
CloudHSM supports ML-DSA as well. [34][35]

Google Cloud KMS offers ML-KEM along with ML-DSA and SLH-DSA signing, with
software keys only, and post-quantum certificates in Certificate Authority
Service planned for 2027. [35]

Microsoft is the outlier. As of late November 2026 there were no post-quantum
key types in Key Vault, post-quantum was on by default at Front Door with a
rollout at App Service, the provider's stated target for finishing its programme
was 2029, and the company had said in June 2026 that it was accelerating its
post-quantum programme. [35]

The Thales Luna hardware security module firmware 7.9.0, released in July 2025,
added ML-DSA and ML-KEM support, and Entrust's nShield modules support the same
algorithms. [41]

Two observations follow. The first is that key custody has been solved by
exactly the organisations whose business is key custody, which is what one would
expect and which is a reminder that the problem is solvable when the incentive
structure is aligned. The second is the caveat that the survey of the three
clouds makes explicit: post-quantum keys now sit in the vaults, and nothing
changes until a customer creates such a key and uses it. [35]

The competitive consequence is direct. A product that stores post-quantum keys
is competing with the key management services of the three largest cloud
providers and with a hardware security module market that has been serving
enterprises for decades. A product that makes those keys *usable* is competing
with nobody.

## 11.4 Visibility and inventory

The visibility segment is the most crowded, and the most honest evidence of the
state of the market.

The PQC Discovery Index, edition 2026.7, scored fourteen products against seven
weighted criteria: cryptographic discovery, evidence artefact, change detection,
quantum-risk quantification, detection correctness, remediation loop and
reporting. The top of the ranking was QScout Pulse Gold from Qtonic Quantum
Corp, followed by CBOM Secure from Encryption Consulting, then Keyfactor AgileSec
with Command, QCecuring CBOM, AppViewX Quantum Trust Hub, SandboxAQ AQTive
Guard, Fortanix Key Insight and PQC Central, IBM Guardium with Quantum Safe, O3
Security, ISARA Advance, DigiCert Quantum Central, QuSecure QuProtect R3, TYCHON
Quantum Command and CryptoNext COMPASS. [43]

Two things about that index should be said plainly. It is published by a
research imprint whose owner also builds the top-ranked product, and it declares
the conflict. And the four products in the cluster it calls established, Keyfactor,
QCecuring, AppViewX and SandboxAQ, are separated by 0.32 points, which is a
difference that should be read as a tie rather than a ranking. [43]

It is useful as a map of who exists. It is not usable as a quality judgement.

## 11.5 The agility overlay

The agility segment is owned by QuSecure, whose QuProtect R3 platform positions
itself as policy-driven crypto agility: replacing algorithms across a network
by policy rather than by project, upgrading applications to TLS 1.3 and
post-quantum cryptography without replatforming or recoding, and protecting
connections between applications inside the network rather than only at the
perimeter. The company reports deployments in defence, healthcare, telecom and
finance, raised an additional 28 million dollar Series A in February 2025 led by
Two Bear Capital with Accenture Ventures participating, and describes itself as
recognised as a global post-quantum cryptography product leader. [40]

The historical detail that matters for reading the market is in the corporate
lineage. Keyfactor acquired InfoSec Global and its CipherInsights discovery
product in May 2025. [41] A certificate management vendor buying a cryptographic
discovery vendor is the shape of the convergence: the certificate estate and the
cryptographic estate are becoming one estate.

The Meticulous Next outlook on crypto agility platforms places the major
participants as IBM, Entrust, Thales, DigiCert and Cloudflare among others, and
characterises the 2026 base as resting on early orchestration platforms,
hybrid certificate and key management products with post-quantum support, and
integration services for migration programmes. [41]

## 11.6 The sidecar, and its competitor

Closest to the design in this book is a product that is easy to overlook because
it is small and new: the SQP QuantumBridge agent from SuperQubit, a
single-binary agent that runs beside legacy client software and upgrades its
outbound connections to hybrid post-quantum TLS 1.3, with an AWS-LC based
FIPS 140-3 validated core, a policy engine that can require post-quantum and
refuse downgrades, negotiation telemetry exported over OTLP, and a roadmap that
includes ML-DSA and SLH-DSA signatures, LMS and XMSS for firmware, SSH and
IKEv2 support, an HQC backup key encapsulation mechanism, and PKCS #11 and
hardware-backed key storage. [41]

That is very nearly this book's design, including the HQC roadmap entry, which
is a useful independent signal that the architecture is the right one and not
merely the author's preference. It is also the reason the differentiation
cannot be "we have a sidecar".

## 11.7 The gap

The composition that no vendor currently sells is the one described in Part IV:
a component that upgrades the origin leg and the application-to-application leg
without changing the applications, that measures what it negotiated and reports
it, that provides an identity that does not wait for a root programme, and that
does all of this under a policy whose algorithm can be replaced.

Each piece exists separately. The edge exists. The key custody exists. The
discovery exists. The network overlay exists. The sidecar exists. What does not
exist is the composition, because composition is precisely the work that no
single incumbent is rewarded for doing: the edge vendor gains nothing from
securing the origin, the key vendor gains nothing from measuring negotiation,
and the discovery vendor gains nothing from issuing identity.

That is the structural argument for building HADES rather than buying it, and
it is why the licence and the source are part of the proposition. An operator
whose estate is long-tailed, whose origins are classical, and whose compliance
clock is fixed has to assemble this themselves, from components, or wait for
someone whose business model rewards assembly. The first is available now.

## 11.8 A note on what to buy and what to build

The honest reading of this chapter is a procurement recommendation rather than a
commercial one.

Buy the edge. It is free, it is universal, and it is the segment that protects
the largest number of connections per unit of effort.

Buy the key custody. The cloud providers and hardware vendors have done that
work well, and a self-hosted key management service for post-quantum keys is a
poor use of an operator's time.

Buy the discovery, if the estate is large enough to need it, but treat the
output as an input to measurement rather than as a report: the coverage claims
in the market are not independently validated, and the same information can be
obtained by probing endpoints directly.

Build the middle. The origin leg, the application leg and the identity are
where the remaining work is, where the market is thinnest, and where the
compliance deadline lands.
