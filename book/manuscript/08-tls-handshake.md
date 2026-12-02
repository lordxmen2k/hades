---
part: "Part II - The Standards"
number: 8
title: "The Hybrid Handshake"
subtitle: "What actually changes on the wire"
---

# Chapter 8: The Hybrid Handshake


{{figure fig-03-handshake.svg|The TLS 1.3 handshake under a hybrid key exchange}}


## 8.1 The TLS 1.3 handshake, before the change

A TLS 1.3 handshake in its simplest form is four messages.

The **ClientHello** offers a list of cipher suites, a list of key exchange groups
in the supported_groups extension, a key share for one group, a list of accepted
signature algorithms, and, in the usual case, the server name.

The **ServerHello** selects a cipher suite, selects a key exchange group, and
returns the server's key share.

Then come the encrypted handshake messages, in which the server sends its
certificate, its signature over the handshake transcript, and a certificate if the
server requested client authentication.

The client verifies the certificate, verifies the signature over the transcript,
and both sides derive the same traffic keys.

The property to hold in mind is that in TLS 1.3 the client sends a key share for
exactly one group. If the server does not support that group, the server
responds with a HelloRetryRequest naming the group it does want, and the client
sends a second ClientHello with a key share for that group. This matters for
post-quantum deployment because it is the mechanism by which a client that
prefers a post-quantum group and meets a server that does not support it still
completes the handshake, at the cost of an extra round trip.

## 8.2 The hybrid group on the wire

For the X25519MLKEM768 group, the client's key share contains two values: the
ML-KEM-768 encapsulation key, 1,184 bytes, followed by the X25519 ephemeral
public share, 32 bytes. The server's key share contains the ML-KEM ciphertext,
1,088 bytes, followed by the server's X25519 ephemeral public share, 32 bytes.
[14][21]

The shared secret is the ML-KEM shared secret followed by the X25519 shared
secret, and that concatenation is fed into the TLS 1.3 key schedule. [14]

Set against the classical case, the arithmetic is stark:

| Quantity | X25519 | X25519MLKEM768 | SecP384r1MLKEM1024 |
|---|---|---|---|
| Client key share | 32 B | 1,216 B | 1,665 B |
| Server key share | 32 B | 1,120 B | 1,665 B |
| ClientHello | 288 B | 1,466 B | 1,915 B |
| Full handshake | 4,345 B | 6,646 B | 7,544 B |

[21]

The consequence for the network is a ClientHello that no longer fits comfortably
inside a single network segment. A 1,466-byte ClientHello plus TLS record and
TCP/IP headers exceeds the 1,400-byte path maximum that a great deal of
infrastructure still assumes, and a 1,918-byte ClientHello for the largest
hybrid is certain to exceed it. Chapter 13 deals with what that costs and
Chapter 24 with the failure modes, but the structural point belongs here,
because it is a property of the protocol change and not of any implementation.

## 8.3 The HelloRetryRequest problem

A client that prefers a post-quantum group and encounters a server that does
not support it will receive a HelloRetryRequest. This is a normal TLS 1.3
mechanism, and it is the mechanism that allowed the ecosystem to deploy hybrid
groups ahead of the server side: the browser offered the hybrid group, the
server that only spoke classical answered with a retry naming X25519, and the
client continued in the classical group with one extra round trip.

Two practical properties follow. First, the retry is observable: a connection
that required a HelloRetryRequest took an extra round trip, and the reason is
visible to anyone who can see the packets. Second, a retry triggered by a
post-quantum preference is not a failure; it is the negotiation working. A
deployment that logs HelloRetryRequest counts is logging how many connections
were protected, because the clients that did not need one were protected on the
first pass.

In the reference implementation, the Go standard library exposes whether a
HelloRetryRequest occurred in the connection state, and a scanner that reports
the negotiated group can report the retry count alongside it. The distinction
between "negotiated classical after a retry" and "negotiated classical directly"
is the difference between an estate that is two years into a migration and an
estate that has not started.

## 8.4 What a middlebox sees

The hybrid changes the size and shape of the ClientHello, not its structure. The
extensions are the same extensions; the key share contains two values instead of
one. A middlebox that inspects the ClientHello for the supported_groups
extension sees an additional group identifier, and one that validates the
ClientHello's size against a fixed limit may reject it.

This is the historical pattern of every cryptographic upgrade to TLS, and it has
a predictable shape: some fraction of enterprise middleboxes, some fraction of
protocol-aware firewalls and some fraction of security appliances that predate
the current TLS version will reject the larger ClientHello, and the symptom will
be a connection failure that looks like a server problem and is not.

The practical mitigation is the one the ecosystem always converges on: use the
hybrid group where the path supports it, retain the classical group as a
fallback in the preference list, and use the measurement to find out which
paths fail rather than discovering it from users. A scanner that reports the
negotiated group per endpoint does exactly this, because the endpoint that
silently falls back to classical is the one that will be quietly unprotected.

## 8.5 The certificate does not change

It is worth stating plainly what the hybrid handshake does not do, because the
impression is widespread that "post-quantum TLS" means everything in the
handshake is post-quantum.

The certificate is unchanged. The CertificateVerify signature is unchanged unless
the certificate chain itself is post-quantum. The Finished message is unchanged.
What changes is the key exchange, and with it the property that the session key
is not recoverable from recorded traffic by an adversary who breaks elliptic
curves.

This is why the hybrid handshake is deployable today and a post-quantum
certificate is not: the certificate path depends on a root programme that has
not acted, while the key exchange path depends on a browser and a server
implementation, both of which have shipped.

## 8.6 Forward secrecy, and what the archive contains

The reason to prefer ephemeral key exchange over anything static is that the
archive taken today does not contain a secret that remains a secret forever. In
TLS 1.3 the key exchange is always ephemeral, so what an adversary records is a
set of public values, and the session key that an attacker with a quantum
computer can later derive is a function of the classical exchange.

The hybrid makes that function depend on two independent inputs. The classical
half must be broken on a quantum computer, which requires the resources
described in Chapter 1 and Chapter 3; the post-quantum half must be broken, which
requires breaking a module lattice.

This is the entire argument for hybridisation, stated in one sentence: the
archived public values are two problems for an attacker instead of one, and the
second one is the problem they have no answer to yet.

## 8.7 What to measure

For a deployment, four measurements are worth collecting, and the reference
implementation collects three of them.

The **negotiated group**, per connection, is the primary measurement. It is
read from the connection state rather than inferred from configuration, and it
is the number that a claim of protection should be expressed in.

The **HelloRetryRequest count** is the secondary measurement, because it
distinguishes a connection that was protected from a connection that was
allowed.

The **classical fallback rate** is the third, and it is the number that an
executive summary should contain, because it is the one that is not zero.

The fourth, which the reference implementation does not collect because it is the
scanner's job rather than the sidecar's, is the **certificate's own algorithm**,
which is the subject of the next chapter.
