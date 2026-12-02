---
part: "Part IV - Building HADES"
number: 22
title: "Deployment Patterns"
subtitle: "Putting the sidecar in front of real systems, step by step"
---

# Chapter 22: Deployment Patterns


{{figure fig-08-topology.svg|Deployment topology}}


## 22.1 The five patterns

There are five ways this system gets used, and they are worth separating because
they have different constraints and different failure modes.

**Pattern one, the application sidecar.** The sidecar runs next to an
application that cannot be changed, terminates the public TLS connection, and
proxies to the application over loopback. This is the pattern for the long tail
and it is the one the rest of this chapter develops.

**Pattern two, the replaced terminator.** A reverse proxy or load balancer
already terminates TLS in front of the application. Replacing it with the
sidecar is not a migration but a substitution, and the migration work is
entirely in the configuration of the proxy being replaced.

**Pattern three, the internal leg.** Two services talk to each other over TLS
and neither can be changed. The sidecar terminates the inbound side of one of
them and proxies to the other, which protects the internal leg with the same
mechanism and the same measurement.

**Pattern four, the pipeline gate.** The scanner runs in a release pipeline and
fails the build when an endpoint the pipeline owns is not post-quantum. This
pattern prevents regression rather than causing migration, and it is the one
that keeps a migrated estate migrated.

**Pattern five, the identity pin.** The identity channel publishes a key that
partners and internal consumers verify before trusting the endpoint. This
pattern supplies the identity that the certificate ecosystem cannot yet supply.

## 22.2 Pattern one, step by step

The following is the complete procedure for putting a sidecar in front of an
application that cannot be modified.

**Step one: measure before you change anything.** Probe the endpoint as it is
today.

§§§bash
hades-scan --json app.example.com:443
§§§

The output establishes the baseline: the TLS version, the group negotiated with a
modern client, whether the endpoint supports the hybrid group, and the
certificate's details. Keep this output. It is the "before" in the comparison
that will later prove the migration did something.

**Step two: decide the policy.** For a public service with a modern client
population, the required policy is post-quantum only, because the fallback is
what makes the migration invisible and therefore unmeasurable. For a service
with legacy consumers, start with the default and plan to remove the fallback
when the consumer population is known.

**Step three: run the sidecar alongside.** Bring the sidecar up on a second
port, pointing at the same upstream, and probe it before putting it in front of
anything.

§§§bash
hades --listen 127.0.0.1:8443 \
      --admin 127.0.0.1:9090 \
      --upstream http://127.0.0.1:8080 \
      --cert /etc/hades/tls.crt --key /etc/hades/tls.key \
      --groups X25519MLKEM768,X25519 \
      --log-format json
§§§

**Step four: probe the sidecar.** The same probe against the sidecar's port must
now report the hybrid group.

§§§bash
hades-scan --json 127.0.0.1:8443
§§§

If it does not, the cause is in the sidecar's own group list, and it is now a
local problem rather than a network problem.

**Step five: switch the traffic.** Move the load balancer's upstream to the
sidecar's port. Do not change the certificate, the hostname, or the
application's configuration. The application does not know that anything
happened, which is the entire point.

**Step six: measure again.** Probe the public endpoint and compare with the
baseline. Then read the sidecar's metrics after a traffic period.

§§§bash
curl -s http://127.0.0.1:9090/hades/metrics | grep -v '^#'
§§§

The expected result is a post-quantum ratio at or near the proportion of
traffic from modern clients, with the labelled series showing exactly which
groups the remainder used.

**Step seven: remove the fallback when the ratio justifies it.** If the
classical counter is non-zero and every classical connection is an identified
legacy consumer, that consumer is now a known, named exception. Handle it
explicitly, with an exception in the scanner's gate, rather than with a
permanent fallback that protects nobody.

## 22.3 The nginx origin

Most web servers now have post-quantum support in their TLS library, and the
common failure is a configuration that overrides it.

The problem in nginx is a hardened directive such as
@@ssl_ecdh_curve X25519:prime256v1:secp384r1@@, which names only the classical
groups and silently overrides the library default. [37] The fix is to either
remove the directive, which restores the library default, or to write the
explicit preference with the hybrid group in its own tuple.

§§§nginx
# either: remove the directive entirely and take the library default
ssl_ecdh_curve auto;

# or: state the preference explicitly
ssl_ecdh_curve X25519MLKEM768/X25519:prime256v1:secp384r1;
§§§

The syntax is worth understanding, because it is the same in several servers
and it is rarely documented. A colon separates groups; a slash separates groups
that the server treats as comparable in security, which is what creates a
preference tuple; and an asterisk marks a group for which the client sends a
key share.

The security level notation, which OpenSSL calls security levels, is a
different and unrelated mechanism that some hardened configurations also use.
A configuration that sets a high security level is not what disables
post-quantum groups; it is the explicit group list that does it, and an
operator who changes the list without checking the security level can
accidentally raise the level and break the hybrid group at the same time.

## 22.4 The Apache origin

Apache httpd's mod_ssl has no dedicated group directive. The equivalent is
passed to OpenSSL's configuration layer through @@SSLOpenSSLConfCmd@@.

§§§apache
SSLProtocol -all +TLSv1.2 +TLSv1.3
SSLOpenSSLConfCmd Groups X25519MLKEM768/X25519:prime256v1:secp384r1
§§§

The same caution applies: where httpd is linked against a library older than
OpenSSL 3.5, the hybrid group does not exist and the configuration will fail
to start rather than degrade, which is the good outcome.

## 22.5 Origins that already default to hybrid

Most modern runtimes already prefer the hybrid group without any configuration
at all: Go from 1.24, Java from 27 under JEP 527, Node.js from 24.5 through its
bundled OpenSSL, and any TLS stack linked against OpenSSL 3.5 or later. [36]

For these origins, the sidecar is not needed for the key exchange, and adding it
would be a pointless complication. The sidecar is needed when the runtime is
older, when the runtime is not yours to upgrade, or when the origin is an
appliance.

The right use of the scanner on a modern origin is as a regression check rather
than a migration tool.

## 22.6 Containers and orchestration

The sidecar container shares a network namespace with the application container,
so that the sidecar can listen on a port that the application believes it owns
and forward to the application's real port.

§§§yaml
services:
  app:
    image: registry.internal/app:1.4.2
    ports:
      - "127.0.0.1:8080:8080"
    networks: [private]

  hades:
    image: registry.internal/hades:0.1.0
    depends_on: [app]
    volumes:
      - hades-tls:/etc/hades:ro
    ports:
      - "443:8443"
    networks: [private, public]
    command:
      - --listen=:8443
      - --upstream=http://127.0.0.1:8080
      - --cert=/etc/hades/tls.crt
      - --key=/etc/hades/tls.key
      - --admin=127.0.0.1:9090
      - --groups=X25519MLKEM768,X25519
    healthcheck:
      test: ["CMD", "/usr/local/bin/hades-scan", "--json", "127.0.0.1:8443"]
      interval: 60s

networks:
  public: {}
  private: {internal: true}

volumes:
  hades-tls: {}
§§§

Two details in that manifest carry weight. The application is published only on
the loopback interface of the internal network, which is the trust assumption
from Chapter 15 made concrete: the application is reachable only by the
sidecar. And the health check is the scanner, not a socket probe, which means
the orchestration platform's health assessment includes a statement about
quantum protection rather than only about liveness.

## 22.7 The systemd unit

§§§ini
[Unit]
Description=HADES post-quantum TLS sidecar
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=hades
Group=hades
ExecStart=/usr/local/bin/hades \
  --listen=127.0.0.1:8443 \
  --admin=127.0.0.1:9090 \
  --upstream=http://127.0.0.1:8080 \
  --cert=/etc/hades/tls.crt \
  --key=/etc/hades/tls.key \
  --groups=X25519MLKEM768,X25519 \
  --log-format=json
Restart=on-failure
RestartSec=2
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadOnlyPaths=/etc/hades

[Install]
WantedBy=multi-user.target
§§§

The hardening directives matter here for the same reason the trust model does:
the sidecar holds the serving private key, and the process should be as
constrained as the function allows.

## 22.8 Replacing a terminator

When a reverse proxy already terminates TLS, the migration is a substitution
rather than an addition, and the procedure is shorter.

1. Run the sidecar on a spare port, proxying to the existing proxy's upstream,
   or to the application if the proxy is being removed entirely.
2. Probe the sidecar and confirm the hybrid group.
3. Move the load balancer's upstream to the sidecar.
4. Compare the sidecar's metrics against the proxy's access logs for a
   representative period, to confirm that the traffic that used to arrive is
   arriving.
5. Decommission the proxy's TLS configuration once the metrics agree.

The one thing not to skip is step four. Replacing a terminator changes the
connection accounting, and a migration that has not verified that the same
traffic still arrives is a migration that has lost traffic.

## 22.9 The pipeline gate

The gate belongs in the pipeline that owns the endpoint, and it is cheap.

§§§yaml
post-quantum-gate:
  stage: verify
  script:
    - hades-scan --require-pq --json "$ENDPOINT" > pq-report.json
    - |
      if [ "$(jq -r '.[0].post_quantum' pq-report.json)" != "true" ]; then
        echo "endpoint $ENDPOINT is not post-quantum protected"; exit 1
      fi
  rules:
    - if: $POST_QUANTUM_GATE_FAILED
      when: always
      allow_failure: false
§§§

The gate should run against the deployed endpoint rather than against a build
artifact, because the failure mode it is designed to catch, a configuration
change that removes the hybrid group, only exists in the deployed
configuration.

## 22.10 The identity pin

The identity pattern has three moving parts: the operator's key pair, the
published public half, and the peer's pinned fingerprint.

The public half is distributed through whatever channel already carries trust
for the host. In practice that is one of four things: the configuration
management system, the service catalogue entry for the service, the hardware
attestation record of the host, or a TUF repository. What matters is that it is
a channel the peer already trusts, because introducing a new distribution
channel would introduce a new trust problem, which is the failure mode the
whole design exists to avoid.

The fingerprint is recorded in the peer's configuration and in the inventory
alongside the endpoint, so that a change of fingerprint is a visible event
rather than a silent one.

## 22.11 What to run, in what order

For an estate that is starting now, the order that produces the fastest
movement is not the order that sounds most important.

1. **Scan everything.** One probe per endpoint, one week. This is the
   inventory and it is the precondition for everything else.
2. **Fix the easy origins.** Modern runtimes already default to hybrid. A
   configuration change on those origins converts them immediately, and the
   scan confirms it.
3. **Sidecar the awkward origins.** Old runtimes, appliances, and anything
   whose owner will not schedule a change.
4. **Add the pipeline gate.** It stops the estate from regressing while the
   rest proceeds.
5. **Issue identities for the priority services.** The estates that face the
   2031 signature deadline are the ones with the longest-lived data, and
   starting those identities early is what makes the composite chain easy when
   it arrives.
6. **Schedule the algorithm drill.** Chapter 4 described it; it belongs in the
   calendar now, not after the next finding.
