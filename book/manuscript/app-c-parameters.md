---
part: "Appendices"
number: "C"
title: "Parameter Reference"
---

# Appendix C: Parameter Reference

## C.1 ML-KEM (FIPS 203)

| Parameter set | Encapsulation key | Ciphertext | Shared secret | Recommended use |
|---|---|---|---|---|
| ML-KEM-512 | 800 bytes | 768 bytes | 32 bytes | Constrained links or devices that cannot afford the larger set |
| ML-KEM-768 | 1,184 bytes | 1,088 bytes | 32 bytes | The NIST default and the general-purpose choice |
| ML-KEM-1024 | 1,568 bytes | 1,568 bytes | 32 bytes | Where the highest level the application can support is required |

## C.2 TLS 1.3 hybrid groups

| Group | Classical component | Post-quantum component | IANA identifier | Standard |
|---|---|---|---|---|
| X25519MLKEM768 | X25519 | ML-KEM-768 | 4588 | RFC 10024 |
| SecP256r1MLKEM768 | NIST P-256 | ML-KEM-768 | 4587 | RFC 10024 |
| SecP384r1MLKEM1024 | NIST P-384 | ML-KEM-1024 | 4589 | RFC 10024 |
| MLKEM1024 | none | ML-KEM-1024 | 514 | FIPS 203, pure post-quantum |
| X25519 | X25519 | none | 29 | Classical |
| X25519Kyber768Draft00 | X25519 | Kyber draft | obsolete | Retained for historical parsing only; never deploy |

## C.3 Measured handshake sizes

| Configuration | Client key share | Server key share | ClientHello | Full handshake |
|---|---|---|---|---|
| X25519 | 32 B | 32 B | 288 B | 4,345 B |
| ML-KEM-768 | 1,184 B | 1,088 B | 1,434 B | 6,614 B |
| X25519MLKEM768 | 1,216 B | 1,120 B | 1,466 B | 6,646 B |
| SecP256r1MLKEM768 | 1,249 B | 1,153 B | 1,499 B | 6,712 B |
| SecP384r1MLKEM1024 | 1,665 B | 1,665 B | 1,915 B | 7,544 B |

## C.4 Measured latency

| Configuration | Median TLS handshake | Effect size against baseline |
|---|---|---|
| x25519 | 5.547 ms | baseline, standard deviation 2.893 ms |
| x25519 with ML-KEM-512 | 5.879 ms | negligible |
| x25519 with ML-KEM-768 | 6.495 ms | negligible to small |

## C.5 Signature algorithms

| Algorithm | Standard | Families | Availability |
|---|---|---|---|
| ML-DSA-44, ML-DSA-65, ML-DSA-87 | FIPS 204 | module lattice | Standardised; library support in OpenSSL 3.5 and later |
| SLH-DSA | FIPS 205 | hash-based | Standardised; large signatures, slow, independent of lattices |
| FN-DSA | FIPS 206, expected | NTRU lattice | In standardisation; small signatures, demanding implementation |
