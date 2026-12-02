---
part: "Part IV - Building HADES"
number: 16
title: "The Hybrid KEM"
subtitle: "X25519 and ML-KEM-768, combined, and the rule that governs the combination"
---

# Chapter 16: The Hybrid KEM

## 16.1 Why a library for this at all

TLS 1.3 provides the hybrid group natively, and the sidecar uses it. So why a
standalone hybrid key encapsulation mechanism?

Three reasons.

**Protocols other than TLS need it.** A protocol that does not use the TLS key
schedule needs its own combination rule, and a protocol that must interoperate
with something else needs the standard rule rather than a local one.

**The rule needs to be testable in isolation.** The interesting properties of a
hybrid construction are properties of the combination: that both components
contribute, that a failure in either is detected by the caller, and that the
derivation is domain-separated. Testing them through a TLS handshake is
awkward; testing them directly is not.

**It is where the implicit rejection behaviour lives.** The FIPS 203 rule that
a failed decapsulation returns a different secret rather than an error is
subtle enough that it should be implemented once, carefully, with tests that
assert it, rather than in every place that needs it.

The construction here is deliberately a *library* construction and not a wire
protocol. It uses its own HKDF label and is therefore not interchangeable with
the TLS 1.3 group. Chapter 7 explains why that distinction matters and what the
rule is for interoperability.

## 16.2 The construction

The client generates two long-lived key pairs: an ML-KEM-768 decapsulation key
and an X25519 key pair. It publishes the ML-KEM-768 encapsulation key, 1,184
bytes, and the X25519 public key, 32 bytes.

The server generates an ephemeral X25519 key pair. It encapsulates to the
client's ML-KEM encapsulation key, producing a ciphertext of 1,088 bytes and a
post-quantum shared secret. It computes the X25519 shared secret against the
client's public key. It combines the two component secrets and derives the
final shared secret.

The client decapsulates the ciphertext to recover the post-quantum shared
secret, computes the X25519 shared secret, and derives the same final secret.

The combination is HKDF-SHA256, extract-then-expand, over the concatenation of
the post-quantum secret followed by the X25519 secret, with an information
label that names the construction and version. The ordering matches the TLS 1.3
X25519MLKEM768 group, where the ML-KEM shared secret comes first. [14]

## 16.3 The listing

{{listing internal/hybrid/hybrid.go}}

## 16.4 Reading the code

Three details in the listing deserve comment.

**The sizes are constants, and they are asserted in the tests.** The
encapsulation key size of 1,184 bytes, the ciphertext size of 1,088 bytes and the
shared secret size of 32 bytes are the FIPS 203 parameter sizes, and the test
suite checks them against the live objects rather than against a comment. [46]

**Decapsulate validates the ciphertext length and nothing else about the
ciphertext.** The length check is a framing check, not a cryptographic one, and
it is the only failure that produces an error. Everything else about a bad
ciphertext is handled by the implicit rejection rule inside ML-KEM, and the
result is a different shared secret. The test suite asserts this behaviour
directly, because it is the behaviour most likely to be "fixed" by a future
maintainer who assumes an error is the correct response.

**The combination is a single function with a single label.** @@derive@@ takes
the two component secrets and returns the final secret. It is the only place
where the two halves meet, which means that the domain separation, the ordering
and the length are all auditable in one screen.

## 16.5 The tests

{{listing internal/hybrid/hybrid_test.go}}

The test suite establishes five properties, and two of them are about the
failure modes rather than the success path.

**The round trip produces identical secrets.** The server's secret and the
client's secret are byte-identical, and the length is 32 bytes.

**The sizes match the standard.** The encapsulation key, the X25519 public key
and the ciphertext are checked against the FIPS 203 sizes.

**A tampered ciphertext does not produce the same secret.** This is the
implicit rejection test. The ciphertext is flipped and the client is required to
recover a *different* shared secret, not to receive an error. A test that
expected an error would be testing an implementation that does not conform to
FIPS 203.

**A ciphertext intended for a different client does not produce the same
secret.** The same property from the other direction, and the reason the
mechanism tolerates a malicious peer without leaking a distinguisher.

**A malformed public key is rejected.** A peer key that is not a valid X25519
public key produces an error at the parsing boundary, before any secret is
derived.

## 16.6 Using it

The API is three calls. The client generates a key pair and publishes two
values. The server encapsulates. The client decapsulates and compares.

§§§go
client, err := hybrid.NewClient()
if err != nil {
    return err
}

server, err := hybrid.NewServer()
if err != nil {
    return err
}

ciphertext, serverPublic, serverSecret, err :=
    server.Encapsulate(client.EncapsulationKey(), client.X25519PublicKey())
if err != nil {
    return err
}

clientSecret, err := client.Decapsulate(ciphertext, serverPublic)
if err != nil {
    return err
}

if subtle.ConstantTimeCompare(serverSecret, clientSecret) != 1 {
    return errors.New("shared secrets differ")
}
§§§

The comparison is the important line. Implicit rejection means that a
tamaged ciphertext does not fail loudly; it produces a different secret, and
the caller's comparison is what detects it. A caller that forgets the
comparison has a mechanism that returns a secret to a peer who should not have
one. This is the same discipline that TLS applies to the Finished message, and
it is the reason the constant-time comparison is used rather than an equality
check.
