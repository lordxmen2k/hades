---
part: "Part V - Operating It"
number: 23
title: "Runbooks"
subtitle: "The procedures that turn a migration into an operation"
---

# Chapter 23: Runbooks

## 23.1 Why runbooks and not plans

A migration plan describes an intention. A runbook describes a procedure that
somebody can execute at three in the morning without re-deriving the
reasoning. The difference is the difference between a document that is read
once and a document that is used.

The runbooks in this chapter assume the state described at the end of Part IV:
a scanned estate, a policy, a sidecar deployment pattern, a pipeline gate and a
set of published identities. They assume an operator with access to the sidecar
metrics, to the scanner, and to the estate's configuration management.

## 23.2 The thirty-day runbook: discovery

**Day one: enumerate.** Every host, every load balancer, every container
orchestrator object, every appliance with a TLS interface. The output is a
list of endpoints, and it does not have to be complete on day one. It has to
exist.

**Day two: probe.** Run the scanner against the whole list. Use a conservative
timeout and a bounded concurrency, because the list will contain hosts that are
maintenance-mode or decommissioned, and the scanner should be polite to a
network that is not expecting it.

§§§bash
hades-scan --timeout 5s --json -i endpoints.txt > baseline.json
§§§

**Day three: classify.** Sort the results into three piles.

*Already post-quantum.* The endpoint negotiates a post-quantum group with a
modern client. These need nothing, and they are the control group against
which the other piles are measured.

*Capable but classical.* The endpoint supports the hybrid group but negotiated a
classical one. This is the configuration drift pile, and it is usually the
largest and the cheapest.

*Incapable.* The endpoint does not support the hybrid group at all. These need
a software upgrade or a sidecar, and they need an owner.

**Day four: attach an owner.** Every endpoint gets a team and a date. The
baseline file is the evidence, and the evidence is what makes the later
conversations about priority possible.

**Day five to seven: publish the baseline.** The baseline is the "before"
that a regulator, an auditor or an internal risk committee will ask for, and
publishing it internally is what converts a technical migration into an
organisational one.

## 23.3 The sixty-day runbook: the easy win

**Week one: fix the drift.** For every endpoint in the capable-but-classical
pile, change the group list so that the hybrid group is preferred, or remove
the hardened directive that was overriding the library default. The procedure
per endpoint is small: change, restart, re-probe, confirm.

§§§bash
hades-scan --json app.example.com:443 | jq '.[0] | {group:.negotiated_group, pq:.post_quantum}'
§§§

**Week two: sidecar the incapable.** Choose three applications: one high value,
one high traffic and one awkward. Run them through the full procedure in
Chapter 22, including the traffic comparison.

**Week three: add the gate.** Put the scanner in the pipeline that owns the
endpoints you have already migrated. The gate is what makes the work stick.

**Week four: measure and publish.** Run the scanner across the whole estate
again and diff it against the baseline. Publish the ratio, the delta, and the
remaining list.

The purpose of this runbook is to produce a number that moved, and to produce
it from measurement rather than from opinion.

## 23.4 The ninety-day runbook: the structures

**Issue the first identities.** Select the five services with the longest
data-retention horizons. Generate an ML-DSA-65 key pair for each, publish the
public half through the existing trust channel, and record the fingerprint in
the inventory.

**Define the certificate exception.** Write down, explicitly, that the
certificate remains classical, why, and what will change when composite chains
arrive. This is the document that stops the migration being mistaken for
incomplete work.

**Write the algorithm drill.** Choose a date. On that date, promote a
secondary group to primary for one non-production service, observe, and roll
back. Record what broke, what the metrics said, and how long the rollback took.

**Commission the quarterly review.** The review takes the current scan, the
metrics, and the exception list, and compares them with the previous quarter.

## 23.5 The refusal runbook

The most likely operational incident is a burst of refusals after a policy
change to post-quantum-only. It is not a failure of the migration; it is the
migration working, and it should be handled as a work list rather than as an
outage.

**Detect.** The refusal counter on the sidecar, or a rise in handshake failures
in the load balancer's logs.

**Diagnose.** The sidecar's log records the client. The scanner identifies
whether the endpoint is refusing because the client is classical.

§§§bash
# which endpoints are refusing, and from where
journalctl -u hades --since '-15 min' | grep -i 'handshake' | tail -50
§§§

**Decide.** If the refusals come from an identified legacy consumer, that
consumer gets an exception: a separate endpoint with the default policy,
documented, with an expiry date. If they come from a scanner or a monitoring
agent, that agent needs a post-quantum-capable build.

**Do not.** The tempting response, reverting to the default policy for
everyone, converts a specific, bounded problem into a general loss of
protection. The right response is to narrow the exception to the source of the
problem.

## 23.6 The rollback runbook

**Before the change.** Export the current policy and the current scan result.
The policy is one line of configuration, but the scan result is the evidence
that the rollback restored what was there before.

**During the change.** The sidecar reconfiguration is a restart, and the restart
is the rollback. There is no in-flight state to migrate because the sidecar
holds none.

**After a rollback.** Re-probe, and compare the metric series. If the
post-quantum ratio was zero before the change and is zero after, the rollback
is complete and nothing was lost.

**If the rollback does not restore the previous state**, the cause is almost
always the client population rather than the server: a refusal storm can be
resolved by the server in one restart, and a client population that cannot
speak post-quantum requires the client to change.

## 23.7 The algorithm substitution runbook

This is the runbook for the day a result like the one of 30 November 2026
arrives.

**Hour one: determine applicability.** Which algorithms are affected, which
parameter sets, and whether the new attack is practical at the parameters in
use. In the case of the lattice finding, the answer was that it was not, and
the incident closed with a monitoring change.

**Hour four: determine coverage.** Which of the estate's endpoints negotiate an
affected algorithm. The scanner answers this in one pass, because the
negotiated group is the label.

**Day one: decide.** If the affected algorithm is the estate's only option, the
decision is whether to accept the risk, with a documented rationale, or to move
to a family that is not affected. The second decision depends on whether the
registry already contains an alternative, which is the argument for the
registry containing HQC before its standard exists.

**Day one: prepare the change.** Write the alternative policy. Test it on a
non-production endpoint. Run the drill that Chapter 4 prescribed, because it
should already have been run and its timing is known.

**Day two: roll.** Promote the alternative group, re-probe, compare the metric
series.

**After: write it up.** What the estate's coverage was, what changed, how long
it took, and what the estate would do differently. The last part is the one
that determines whether the next incident takes hours or months.
