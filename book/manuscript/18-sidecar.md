---
part: "Part IV - Building HADES"
number: 18
title: "The Sidecar in Detail"
subtitle: "Termination, forwarding, refusal, and the accounting that has to be exact"
---

# Chapter 18: The Sidecar in Detail

## 18.1 The listener, and why it is wrapped

The sidecar does not hand the raw listener to the HTTP server. It wraps it, and
the wrapper is where the accounting happens.

Go's TLS listener completes the handshake lazily, on the first read of a
connection. That is the right default for a general-purpose server and the
wrong one for a component whose job is to measure handshakes, because a
connection that completes a handshake and then sends no request at all never
reaches the state a naive implementation would count.

The wrapper in this implementation records the connection state at the moment
the handshake is known to be complete, and it records it whether or not an
HTTP request ever arrives. A scanner probe is precisely a connection that
completes a handshake and sends nothing, and the difference between counting
those connections and not counting them is the difference between a number that
measures the estate and a number that measures only the HTTP traffic.

## 18.2 The listing

{{listing internal/proxy/proxy.go}}

## 18.3 Termination

The serving configuration is built from the policy and is deliberately narrow.

The minimum version is TLS 1.3, because there is no post-quantum key exchange
below it and because the policy validation will not permit it.

The curve preferences come from the policy's effective group list, which is
where the post-quantum requirement is enforced. When the policy requires
post-quantum, the classical groups are absent from the list, and a client that
offers only classical groups cannot complete the handshake. The refusal is not
implemented as a special case; it is the ordinary consequence of the
configuration, which means it cannot be bypassed by a code path that forgot to
check a flag.

NextProtos is restricted to HTTP/1.1, because the sidecar proxies HTTP and
because ALPN negotiation with an unsupported protocol would produce a confusing
failure rather than a clear one.

## 18.4 The certificate

The serving certificate is loaded from disk when a certificate and key are
supplied. When they are not, and the self-signed option is set, an ephemeral
certificate is generated for the lifetime of the process.

The self-signed certificate exists for local testing and for the demonstration in
this book. It is an ECDSA P-256 certificate, which means it is not a
post-quantum certificate, and the process logs a warning saying so. This is
deliberate: the tool should never imply a protection it has not provided, and
the warning is the honest form of that.

In a real deployment the serving certificate is still a classical certificate,
because no publicly trusted post-quantum certificate exists. The quantum-safe
identity in Chapter 21 runs alongside it.

## 18.5 Forwarding

The upstream is proxied with Go's standard reverse proxy, over a transport
configured for the upstream scheme. When the upstream is HTTPS, the transport
is configured for TLS 1.3, which means the upstream leg also prefers the hybrid
group by default, because that is the Go default.

That behaviour is worth stating explicitly, because it is a policy decision
taken by default rather than by configuration: the sidecar protects the
application's *inbound* connection, and the connection it makes to the
application is protected by the runtime's defaults rather than by the
operator's policy. An operator whose policy requires post-quantum on the
internal leg as well has to configure it, and the absence of that configuration
should be visible in the documentation rather than assumed.

Errors from the upstream are logged with the path and returned as a bad gateway
with a body that says which component failed. A sidecar that returns an empty
502 is a sidecar that generates support tickets.

## 18.6 Accounting

The accounting rule is that **every completed handshake is counted exactly
once**, and the count is attributed to the group that was negotiated.

The implementation records the group at the connection's active state, when the
server has a request, and again at the closed state, for connections that never
produced one. A per-connection flag ensures that a connection which reaches
both states is counted once.

The group comes from the TLS connection state, which in Go 1.27 exposes the
negotiated key exchange mechanism directly. This is the single most important
property of the design, and it is why the accounting does not need to infer
anything: there is no model of the server's preference order, no attempt to
reconstruct a HelloRetryRequest, and no possibility of the counter disagreeing
with the wire.

## 18.7 Refusal

When the policy requires post-quantum and a classical client connects, the
handshake fails. There is no fallback, no downgrade, and no warning-then-proceed
path, because each of those is a way for the protection to be silently absent.

The refusal is observable from three directions: the client sees a handshake
failure, the sidecar's log records the client, and the metrics record the
failure. Chapter 24 covers the operational consequence, which is that a
refusal is a migration signal and should be treated as one.

## 18.8 The admin interface

The health and metrics endpoints are bound to a separate address from the proxy,
and the default is a different port on the loopback interface. The metrics
endpoint renders the Prometheus exposition; the health endpoint returns a fixed
string.

Binding the admin interface separately is a small decision with a large
consequence: an operator can expose the metrics to a scraper without exposing
the proxy, and can bind the admin interface to a management network without
changing the proxy's exposure.

## 18.9 Operational notes

**The sidecar is stateless.** A restart loses the counters and nothing else.
There is no session state, no key state and no database, which makes the
component straightforward to run in a container, to run several instances of,
and to replace during a deployment.

**One process per protected service.** The sidecar binds one port and proxies
to one upstream. Multiple services are protected by running multiple instances,
which keeps the failure domain and the policy per service.

**The upstream should be on loopback.** The trust model in Chapter 15 makes
the host part of the trusted computing base, and the application should be
reachable only from the sidecar. On a host with several applications, that
means binding the application's port to the loopback interface, or placing the
pair in a private network namespace.
