---
part: "Appendices"
number: "E"
title: "Annotated Bibliography"
---

# Appendix E: Annotated Bibliography

Each entry records what the source is and what it does and does not establish.
Sources are numbered in the order of first citation.

1. Anthropic, "Four papers on lattices: a Lean 4 formalization",
   https://github.com/anthropics/formal-math/tree/main/lattices
   The primary artefact of the 30 November 2026 release: four papers and a Lean 4
   formalisation of their results. Establishes what was claimed and how it was
   checked. A research artefact by the authors' own description, not a peer
   reviewed publication.
2. Cryptography Incident Review Group, "Initial Assessment of Anthropic's
   Findings on Lattice Cryptography", https://cirg.org/statements/1/
   The independent assessment, published the same day as the papers. The source
   of the six recommendations that Chapter 2 treats as a product specification.
3. Tenable, "Anthropic's lattice cryptography papers: Frequently asked
   questions", https://www.tenable.com/blog/anthropics-lattice-cryptography-papers-what-they-mean-for-post-quantum-security
   A clear secondary explanation of the same result. Useful for the structural
   reason the attack misses the deployed parameters.
4. Nature, "Anthropic releases quantum code-breaking algorithm - but the
   Internet is safe for now", https://www.nature.com/articles/d41586-026-03913-3
   Independent commentary from cryptographers, including the framing of the
   scale as impractical.
5. Reuters via Rappler, "Anthropic says mathematical find raises questions
   about some forms of post-quantum encryption",
   https://www.rappler.com/technology/anthropic-mathematical-find-raises-questions-post-quantum-encryption/
   Contemporary reporting, with the outside assessments of Bart Preneel and the
   Cryptography Incident Review Group.
6. TechXplore, "Anthropic's AI has poked new holes in global cybersecurity",
   https://techxplore.com/news/2026-12-anthropic-ai-holes-global-cybersecurity.html
   Secondary reporting on the same disclosure, with the migration guidance
   quoted directly.
7. Anthropic Frontier Red Team, "Finding and fixing an 18-year-old vulnerability
   in server firmware", https://www.anthropic.com/research/server-firmware-vulnerability
   The disclosure of CVE-2026-97631 in the EDK II network-boot driver, published
   on the same date as the lattice papers.
8. Anthropic, "Updating our coordinated vulnerability disclosure policy
   timelines", https://www.anthropic.com/research/coordinated-vulnerability-disclosure-timelines
   The disclosure policy update of 16 November 2026, in response to AI-enabled
   vulnerability discovery.
9. BlockBeats, "Anthropic plans to issue an announcement regarding
   post-quantum cryptography security issues",
   https://en.theblockbeats.news/flash/380100
   Contemporary reporting of the July 2025 finding of mathematical weaknesses
   in the HAWK signature candidate. A secondary source, used only for the
   chronology.
10. NIST, "NIST IR 8547: Transition to Post-Quantum Cryptography Standards",
    October 2026, https://nvlpubs.nist.gov/nistpubs/ir/2026/NIST.IR.8547.pdf
    The authoritative transition schedule: deprecation after 2030, disallowance
    after 2035, and the recommendation of ML-KEM-768 as the default.
11. The White House, "Executive Order 14412 of June 22, 2026: Securing the
    Nation Against Advanced Cryptographic Attacks",
    https://www.whitehouse.gov/wp-content/uploads/2026/06/eo-14412.pdf
    The federal obligation, its deadlines, the FAR change and the NIST pilot.
12. The White House, "OMB Memorandum M-26-15: Execution of the Migration to
    Post-Quantum Cryptography", June 24, 2026,
    https://www.whitehouse.gov/wp-content/uploads/2026/06/m-26-15-execution-of-the-migration-to-post-quantum-cryptography.pdf
    The process, the phasing and the TLS 1.3 requirement.
13. Google Research, "Safeguarding cryptocurrency by disclosing quantum
    vulnerabilities responsibly", March 31, 2026,
    https://www.research.google/blog/safeguarding-cryptocurrency-by-disclosing-quantum-vulnerabilities-responsibly/
    Updated quantum resource estimates for the elliptic curve discrete logarithm
    problem, and a zero-knowledge-proof disclosure method.
14. RFC 10024, "Post-Quantum Traditional (PQ/T) Hybrid Key Agreement Mechanisms
    for TLS 1.3", August 2026, https://www.rfc-editor.org/rfc/rfc10024.html
    The three standardised hybrid groups and the combination rule, including
    the ordering of the component secrets.
15. RFC 9794, "Terminology for Post-Quantum Traditional Hybrid Schemes",
    https://www.rfc-editor.org/info/rfc9794/
    The definitions of hybrid, composite and parallel constructions.
16. RFC 9954, "Hybrid Key Exchange in TLS 1.3", July 2026,
    https://www.rfc-editor.org/info/rfc9954/
    The generic construction that RFC 10024 instantiates.
17. anoni.net, "Post-Quantum Cryptography",
    https://anoni.net/en/articles/post-quantum/
    A secondary deployment timeline, used for the browser and OpenSSH release
    dates.
18. Cloudflare, post-quantum visibility in HTTP Analytics, Log Explorer and
    Logpush, September 29, 2026, https://blog.cloudflare.com/tag/post-quantum/rss
    The origin readiness figure of 12.8 percent and the browser traffic figure
    of roughly seventy percent.
19. Cloudflare, "Bringing more transparency to post-quantum usage, encrypted
    messaging, and routing security", February 27, 2026,
    https://blog.cloudflare.com/radar-origin-pq-key-transparency-aspa/
    The earlier measurement, showing client support above sixty percent and
    origins below one percent a year earlier.
20. Cloudflare, "Post-Quantum Roadmap", https://blog.cloudflare.com/post-quantum-roadmap/
    The internal target of 2029, and the reasoning behind it.
21. arXiv:2611.21206, "PQC Migration: End-to-End Performance Profiling of Post
    Quantum Cryptographic Algorithms in mTLS", https://arxiv.org/html/2611.21206
    The measured key sizes, handshake sizes and fragmentation behaviour.
22. arXiv:2603.11006, "Layered Performance Analysis of TLS 1.3 Handshakes",
    https://arxiv.org/html/2603.11006v1
    The measured handshake latencies and effect sizes, and the 5G testbed
    figures.
23. arXiv:2603.01091, "On the Practical Feasibility of Harvest-Now,
    Decrypt-Later Attacks", https://arxiv.org/html/2603.01091
    The economics of archiving, quantified against cloud and tape pricing.
24. OpenSSH, "Post-Quantum Cryptography", https://www.openssh.org/pq.html
    The documented default key agreement since version 9.0 and the addition of
    ML-KEM in 9.9.
25. OpenSSH, "OpenSSH 10.1 release notes",
    https://www.openssh.org/txt/release-10.1
    The warning on non-post-quantum key agreement, and the note that a
    post-quantum signature scheme is expected.
26. IETF, "draft-truskovsky-lamps-pq-hybrid-x509: Multiple Public-Key
    Algorithm X.509 Certificates",
    https://datatracker.ietf.org/doc/html/draft-truskovsky-lamps-pq-hybrid-x509-01
    The mechanics of embedding alternative keys and signatures in X.509.
27. PostQuantumField, "Certificate Authorities Preparing for Post-Quantum",
    September 30, 2026,
    https://www.postquantumfield.com/blog/certificate-authorities-preparing-for-pqc-2026/
    The state of certificate authority readiness, with the explicit statement
    that no publicly trusted post-quantum certificate is being issued.
28. pqprobe, "AI Cryptography Rumors: What to Check on a Developer Workstation",
    November 30, 2026,
    https://pqprobe.com/blog/ai-cryptography-rumors-developer-workstation
    The current state of signing tooling: Sigstore's experimental ML-DSA, the
    npm and Go constraints, and RFC 9980 for OpenPGP.
29. Sigstore at TDays 2026, "How the PQC Migration is Streamlining Sigstore",
    https://transparency.dev/pdfs/summit2026/sigstore.pdf
    The project's own account of its post-quantum redesign and its mid-2027
    target.
30. Suped, "IETF draft proposes FrodoKEM support for S/MIME encryption",
    October 30, 2026,
    https://www.suped.com/blog/ietf-draft-proposes-frodokem-support-for-smime-encryption
    The first working-group CMS draft, and the absence of any mandate.
31. IETF, "draft-ietf-ipsecme-ikev2-mlkem-07: Post-Quantum Key Exchange with
    ML-KEM in IKEv2", https://datatracker.ietf.org/doc/draft-ietf-ipsecme-ikev2-mlkem/07/
    The IKEv2 specification in IESG evaluation.
32. IETF, "draft-preussmattsson-tls-hqckem-03: HQC-KEM Key Agreement for
    TLS 1.3", October 20, 2026,
    https://datatracker.ietf.org/doc/html/draft-preussmattsson-tls-hqckem-03
    The nine proposed HQC groups, the size and speed cost, and the explicit
    statement that FIPS 207 had not been published.
33. IETF, "draft-ietf-cose-falcon-05: FN-DSA for JOSE and COSE",
    November 1, 2026, https://datatracker.ietf.org/doc/html/draft-ietf-cose-falcon-05
    The JOSE and COSE serialisations, and the expected date of FIPS 206.
34. AWS, "AWS Key Management Service now supports ML-KEM for post-quantum key
    encapsulation", October 26, 2026,
    https://aws.amazon.com/about-aws/whats-new/2026/10/kms-ml-kem-post-quantum/
    Primary vendor documentation for the key custody layer.
35. CMS InfoSec, "Post-quantum in AWS, Azure and Google Cloud",
    https://cmsinfosec.com/guides/post-quantum-aws-azure-google-cloud/
    A secondary comparison of the three clouds, current as of 24 November 2026.
36. Cloudflare, "PQC support",
    https://developers.cloudflare.com/ssl/post-quantum-cryptography/pqc-support/
    The third-party software support matrix used for the library and runtime
    tables.
37. Qunoq Research, "X25519MLKEM768: How to Enable and Test Post-Quantum TLS",
    November 18, 2026, https://qunoq.com/blog/enable-post-quantum-tls-x25519mlkem768
    The configuration-drift phenomenon and the group list syntax.
38. DigiCert, "DigiCert Research Shows Quantum Security Deployment Remains
    Stuck Despite Enterprise Planning", July 23, 2026,
    https://www.digicert.com/news/quantum-security-deployment-remains-stuck
    The 2026 Quantum Readiness Outlook, from a survey of 1,001 decision-makers.
39. Entrust and Ponemon Institute, "2026 Global State of Post-Quantum and
    Cryptographic Security Trends", January 27, 2026,
    https://postquantum.com/security-pqc/entrust-ponemon-pqc-report-2026/
    The 38 percent preparing figure and the 41 percent inventory concern, from
    4,149 respondents.
40. QuSecure, "When Encryption Breaks: Why Cryptographic Agility Is the
    Answer", https://www.qusecure.com/when-encryption-breaks/
    The incumbent agility platform's own description of its approach.
41. Meticulous Next, "Crypto Agility Platforms Outlook 2026-2033",
    https://www.meticulousresearch.com/meticulous-next/crypto-agility-platforms-outlook-2026-2033
    A market survey, used for the corporate timeline and the inventory of
    participants.
42. PQC Discovery Index, "Post-Quantum Discovery Tool Rankings", edition
    2026.7, https://pqc-index.org/rankings
    A map of the discovery market, published by an imprint whose owner also
    builds the top-ranked product. Used as a list of participants, not as a
    quality judgement.
43. NIST, "CSWP 39: Considerations for Achieving Crypto Agility",
    https://csrc.nist.gov/pubs/cswp/39/upd1/considerations-for-achieving-crypto-agility/final
    The definition of crypto agility and the anticipation of an immediate
    transition.
44. QuantumState.news, "NIST post-quantum cryptography standards tracker",
    https://quantumstate.news/trackers/nist-pqc-standards
    A secondary tracker, used for the status of the standards in flight.
45. NIST, "SP 800-208: State Hash-Based Signatures",
    https://csrc.nist.gov/pubs/sp/800/208/final
    The stateful hash-based signature standard for firmware signing.
46. NIST, "FIPS 203: Module-Lattice-Based Key-Encapsulation Mechanism Standard",
    https://csrc.nist.gov/pubs/fips/203/final
    The standard itself, including the parameter sizes and the implicit
    rejection rule.
47. NIST, "FIPS 204: Module-Lattice-Based Digital Signature Standard",
    https://csrc.nist.gov/pubs/fips/204/final
    The signature standard.
48. NIST, "FIPS 205: Stateless Hash-Based Digital Signature Standard",
    https://csrc.nist.gov/pubs/fips/205/final
    The hash-based signature standard.
49. NIST, "SP 800-227: Recommendations for Using Key-Encapsulation Mechanisms",
    September 18, 2025, https://csrc.nist.gov/pubs/sp/800/227/final
    The usage guidance for KEMs.
50. NIST, "NISTIR 8545: Transition to Post-Quantum Cryptography Standards:
    Second Round Selection of Additional KEMs",
    https://nvlpubs.nist.gov/nistpubs/ir/2025/NIST.IR.8545.pdf
    The selection of HQC.
51. IACR, "Practical cryptographic flaws in post-quantum key exchange",
    https://eprint.iacr.org/2015/1075
    The timing inequality that frames the migration deadline.
52. RFC 9980, "Post-Quantum Cryptography in OpenPGP", June 2026,
    https://www.rfc-editor.org/info/rfc9980/
    The post-quantum additions to OpenPGP.
