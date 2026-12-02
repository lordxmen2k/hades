---
part: "Appendices"
number: "B"
title: "Standards Dossier"
---

# Appendix B: Standards Dossier

Each entry states what the document establishes and, equally important, what it
does not.

| Document | Date | Establishes | Does not establish |
|---|---|---|---|
| NIST FIPS 203 | August 2024 | ML-KEM, the module-lattice key encapsulation mechanism, with three parameter sets and the implicit rejection rule | That any deployed system has adopted it, or that its parameters are sufficient against every future attack |
| NIST FIPS 204 | August 2024 | ML-DSA, the module-lattice signature algorithm, at three parameter sets | That any certificate authority or signing pipeline issues it |
| NIST FIPS 205 | August 2024 | SLH-DSA, the hash-based signature algorithm, independent of lattice mathematics | That it is fast enough for high-volume use |
| NIST IR 8547 | October 2026 | The transition schedule: deprecation of quantum-vulnerable public-key algorithms after 2030, disallowance after 2035, and ML-KEM-768 as the recommended default | Any obligation on private organisations, which is a matter of contract and regulation rather than of NIST's authority |
| NISTIR 8545 | March 2025 | The selection of HQC as a second key encapsulation mechanism | The parameters or the standard itself |
| NIST SP 800-208 | 2020 | LMS and XMSS, stateful hash-based signatures suitable for firmware signing | That any firmware in the field uses them |
| NIST SP 800-227 | September 2025 | Recommendations for using key encapsulation mechanisms | Any requirement to use one |
| NIST CSWP 39 | 2023, updated | The definition of cryptographic agility and the conditions under which a transition may be needed | That any given organisation has the capability to execute one |
| Executive Order 14412 | 22 June 2026 | The United States federal migration obligation, the 2030 and 2031 dates, the contractor requirement, and the NIST pilot | Any obligation on systems outside the federal estate, other than through contracts |
| OMB Memorandum M-26-15 | 24 June 2026 | The phased migration process, the plan submission deadline, and the TLS 1.3 requirement | Which specific algorithms a given agency must use beyond NIST's FIPS |
| RFC 9794 | 2026 | The terminology for post-quantum traditional hybrid schemes, including composite and parallel signature constructions | Any specific wire format |
| RFC 9954 | July 2026 | The hybrid key exchange construction for TLS 1.3 | Which groups are standardised |
| RFC 10024 | August 2026 | The three standardised PQ/T hybrid key exchange groups for TLS 1.3 | That any server supports them |
| RFC 9980 | June 2026 | Post-quantum cryptography in OpenPGP, as composites with classical algorithms | That any OpenPGP implementation supports it |
| RFC 8392 | 2018 | S/MIME, the mail security standard, which has no post-quantum path | Anything about post-quantum mail |
| draft-ietf-lamps-pq-hybrid-x509 | work in progress | The mechanics of multiple public keys and alternative signatures in X.509 | A published standard, or browser acceptance |
| draft-preussmattsson-tls-hqckem | October 2026 | Nine HQC-KEM key exchange groups for TLS 1.3 | The parameters, which are explicitly flagged as requiring verification against the forthcoming FIPS 207 |
| draft-ietf-ipsecme-ikev2-mlkem | June 2026 | How to use ML-KEM alone or alongside a traditional exchange in IKEv2 | That any VPN appliance implements it |
| draft-ietf-cose-falcon | November 2026 | The JOSE and COSE serialisations for FN-DSA | The FN-DSA standard itself |
| draft-ietf-lamps-cms-frodokem | October 2026 | The first working-group draft of FrodoKEM in the Cryptographic Message Syntax | Any deployment mandate, rollout date or migration deadline |
