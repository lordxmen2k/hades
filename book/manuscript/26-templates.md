---
part: "Part V - Operating It"
number: 26
title: "Templates"
subtitle: "Policy, inventory, review and acceptance criteria, ready to copy"
---

# Chapter 26: Templates

## 26.1 The policy file

The policy is the smallest and most important artifact in the system. This
template is the default for an estate that wants coverage first and is
preparing to remove the fallback.

§§§json
{
  "min_tls_version": "1.3",
  "require_post_quantum": false,
  "preferred_groups": [
    "X25519MLKEM768",
    "X25519",
    "P-256"
  ]
}
§§§

The required-post-quantum version, for an estate whose clients are all modern:

§§§json
{
  "min_tls_version": "1.3",
  "require_post_quantum": true,
  "preferred_groups": [
    "X25519MLKEM768"
  ]
}
§§§

The diverse version, for an estate that has read Chapter 6:

§§§json
{
  "min_tls_version": "1.3",
  "require_post_quantum": true,
  "preferred_groups": [
    "X25519MLKEM768",
    "SecP256r1MLKEM768"
  ]
}
§§§

When HQC's FIPS 207 is published and the IETF groups are finalised, the
diverse policy becomes a three-entry list with the code-based group in it, and
the change is a file edit.

## 26.2 The inventory schema

The inventory is the precondition for everything else, and its schema should
carry the measurement rather than the intention.

§§§json
{
  "endpoint": "api.example.com:443",
  "owner": "team-payments",
  "criticality": "high",
  "data_retention_years": 25,
  "scanned_at": "2026-12-02T19:40:00Z",
  "tls_version": "TLS 1.3",
  "negotiated_group": "X25519MLKEM768",
  "post_quantum": true,
  "supports_hybrid": true,
  "certificate": {
    "subject": "CN=api.example.com",
    "issuer": "CN=Example CA 3",
    "not_after": "2027-01-14T09:21:44Z",
    "public_key_algorithm": "ECDSA"
  },
  "pq_identity_fingerprint": "sha256:aeef3caea299775bf52f71b8815d924af59004e302902da8e5f39d4e53ab9d18",
  "exception": null,
  "exception_expires": null
}
§§§

Four fields carry the weight. @@data_retention_years@@ is what converts a
technical inventory into a risk priority, because it is the input to the
timing inequality in Chapter 1. @@negotiated_group@@ is the measurement rather
than the configuration. @@pq_identity_fingerprint@@ binds the identity channel
to the endpoint. And @@exception_expires@@ is what stops an exception from
becoming permanent by inattention.

## 26.3 The exception record

An exception should be a first-class, dated, owned object.

§§§json
{
  "endpoint": "legacy-billing.example.com:443",
  "owner": "team-billing",
  "reason": "Consumer is a Windows XP terminal, vendor EOL. Cannot upgrade.",
  "mitigation": "Segmented to a dedicated VLAN with no inbound internet access",
  "approved_by": "ciso@example.com",
  "approved_at": "2026-11-04",
  "expires_at": "2027-06-30",
  "review": "quarterly"
}
§§§

Every field is there because its absence is a problem. Without an owner, nobody
is accountable. Without a mitigation, the exception is an acceptance of risk
with no further thought. Without an expiry, it becomes permanent by inattention.

## 26.4 The quarterly review agenda

A review that takes an hour, with a fixed agenda.

**The measurement.** The current scan and the metric series, with the ratio and
the delta against the previous quarter.

**The exceptions.** Every exception, with its expiry date and whether it is
being renewed. An exception renewed twice without a plan should be escalated.

**The drift.** The endpoints that regressed since the last review, which the
gate should have caught, and why it did not.

**The drill.** The date of the last algorithm substitution exercise and its
duration, and the date of the next one.

**The calendar.** Progress against the dates in Chapter 25, and specifically
whether the identity work is ahead of the certificate ecosystem, because that
is the item with no external dependency and therefore the one that will slip if
it is left until the ecosystem forces it.

## 26.5 The acceptance criteria

For a migration to be declared complete on a given estate, all of the
following must hold.

1. Every endpoint in the inventory has a scanned record with a date.
2. No endpoint negotiates a classical group, except under a dated exception.
3. Every exception has an owner, a mitigation and an expiry date.
4. Every endpoint with a data retention horizon over ten years has a published
   quantum-safe identity and a recorded fingerprint.
5. Every release pipeline that owns an endpoint runs the post-quantum gate and
   is allowed to fail it.
6. The algorithm substitution drill has been run at least once, with a recorded
   duration.
7. The certificate exception is written down, with the date at which it will be
   revisited.

The seventh criterion is the one that will be forgotten, and it is the one that
determines whether the estate notices when the ecosystem finally arrives.

## 26.6 The one-page brief

For an audience that will not read the rest of this book, the following is the
whole of it.

**What is at risk.** A quantum computer breaks today's key exchange and
today's digital signatures. An adversary can record encrypted traffic now and
decrypt it in fifteen years, and storing it is cheap.

**What is being done.** Every connection from a browser to a large network is
already protected. The connection from that network to the servers running the
applications is not, and neither are the certificates, the signing keys or the
firmware roots.

**What we are doing about it.** A sidecar in front of the servers that cannot
be changed, a scanner that measures rather than assumes, and a quantum-safe
identity that does not wait for the certificate ecosystem. The cryptography is
standard and shipped; the measurement is what we are building.

**When it has to be done.** Key establishment by 31 December 2030 and digital
signatures by 31 December 2031, for federal agencies and for anyone who sells
to them, with NIST deprecating the old algorithms after 2030 and disallowing
them after 2035.

**What it costs.** About 1,200 extra bytes per handshake, and a fraction of a
millisecond. Against an adversary whose archive costs billions of dollars a
year, that is not a close comparison.

**How we will know it is working.** Every connection is counted with the group
it negotiated, every endpoint is probed on a schedule, and the ratio is
published quarterly. The number is measured from the wire, and it is the number
this programme will be judged on.

## 26.7 A closing note on the maintenance of this document

The templates in this chapter are starting points, and they will need editing.
The two edits that will be needed most often are the group list, when a new
standard is published, and the exception register, when the quarterly review
renews or retires an exception.

Both are edits to data, which is the property the whole system was designed
around. An estate that finds itself rewriting code to change an algorithm has
learned something important about how its own migration is structured, and the
answer is to move the algorithm into policy where it belongs.
