---
part: "Part I - The Inflection"
number: 3
title: "The Clock"
subtitle: "What the deadlines actually require, and what they quietly permit"
---

# Chapter 3: The Clock


{{figure fig-02-calendar.svg|The migration calendar from 2026 to 2035}}


## 3.1 Three instruments, one direction

The post-quantum transition in the United States federal estate is governed by
three documents issued within four months of each other, and read together they
define the most precise migration schedule any large estate has ever had to
follow.

**Executive Order 14412 of 22 June 2026**, titled *Securing the Nation Against
Advanced Cryptographic Attacks*, is the top-level instrument. It sets the policy
that the United States executes a transition of federal information systems to
NIST-approved FIPS for post-quantum cryptography, and it extends that obligation
to critical infrastructure owners and operators. It defines post-quantum
cryptography precisely, as those cryptographic algorithms or methods designed to
be resistant to attack by both a quantum computer and a classical computer, and
it assigns strategic coordination of the national migration to the Director of
the Office of Management and Budget together with the National Cyber Director.
[11]

**OMB Memorandum M-26-15 of 24 June 2026**, titled *Execution of the Migration to
Post-Quantum Cryptography*, implements the order for the executive branch. It
implements the statutory obligation of OMB under the Quantum Computing
Cybersecurity Preparedness Act to direct agencies to prioritise critical
information technology for migration and to develop a plan for that migration. It
excludes national security systems, which are governed separately. [12]

**NIST IR 8547**, published in October 2026, is the technical document that
defines the algorithms being migrated to and the dates after which the old ones
are no longer acceptable. [10]

Each has a distinct function. The order creates the obligation and the
deadlines. The memorandum creates the process, the reporting cadence and the
phasing. The NIST report creates the specification that compliance is measured
against. An operator who has read only the order knows the dates but not the
method; an operator who has read only the memorandum knows the method but not the
technical target.

## 3.2 The dates that matter

The operative deadlines are these.

| Obligation | Applies to | Date |
|---|---|---|
| Identify a PQC migration lead | Each agency head | 30 days from the order, that is, by 22 July 2026 |
| Issue OMB guidance requiring inventory review and migration plans | Director of OMB, with CISA and the National Cyber Director | 90 days from the order, that is, by 20 September 2026 |
| Complete a PQC migration pilot on an appropriate subset of NIST systems | Director of NIST | 31 December 2027 |
| Transition high-value assets and high-impact systems to post-quantum key establishment | Federal agencies | 31 December 2030 |
| Transition high-value assets and high-impact systems to post-quantum digital signatures | Federal agencies | 31 December 2031 |
| Require covered contractors to comply with NIST's FIPS, including all applicable post-quantum FIPS | Acquisition via the FAR | 31 December 2030 |
| Support TLS 1.3 | Federal agencies and, through OMB guidance, contractors | 2 January 2030 |
| Deprecate quantum-vulnerable public-key algorithms | NIST standards and guidelines | After 2030 |
| Disallow quantum-vulnerable public-key algorithms | NIST standards and guidelines | After 2035 |

[11][12][10]

Two features of that table deserve emphasis.

The first is that the signature deadline is a year later than the key establishment
deadline. This is not a soft distinction. Key establishment protects traffic that
is captured and stored; digital signatures protect the fact of origin of things
that are created today and verified decades later. A certificate signed with ECDSA
in 2029 is an artifact that an adversary can forge in 2045, and nothing about the
transport protecting the 2029 session mitigates that. The signature deadline is
therefore the harder of the two, and it is the one that the certificate ecosystem
cannot currently meet.

The second is the Federal Acquisition Regulation clause. It is the most
consequential line in the table, because it converts a federal obligation into a
supply-chain obligation for every vendor that sells to the government. A vendor
that cannot produce a post-quantum key exchange, or that cannot produce a
post-quantum certificate, cannot bid on covered work after the end of 2030. This
is the mechanism by which the transition reaches private-sector estates that have
no regulatory reason of their own to move.

## 3.3 The process the memorandum demands

M-26-15 requires each agency to submit a PQC migration plan to OMB and the
Office of the National Cyber Director within 120 days of the memorandum, and
describes the migration as a multiyear effort executed in phases. [12]

**Phase 1, strategy, planning and discovery, 2026 to 2027.** The initial period
focuses on inventory, including high-value assets and high-impact systems;
assessment; strategy definition; awareness and training; and the development of
further plans for migration.

**Phase 2, pilots and early migration, 2027 to 2028.** Pilots, execution of early
migrations of prioritised systems, and refinement of the migration plan based on
lessons learned.

**Phase 3, broad migration, from 2028.** The remaining estate.

The phase structure is the part that should be read as guidance for private
operators too, because it encodes a hard-won ordering. Discovery comes first
because you cannot prioritise what you have not found. Pilots come before broad
migration because a migration that has never been piloted is a migration whose
failure modes are unknown. And the phase boundaries are dated, not gated on
readiness, which is the correct choice: a migration programme that waits until it
is ready has built a discovery phase of indefinite length.

Note also what the memorandum says about priority. It does not say to start with
the most sensitive data, and it does not say to start with the easiest systems.
It says *risk-prioritised*, and it defines the risk in terms of high-value assets
and high-impact systems, which in practice means: the assets whose compromise
would be most damaging, and the systems whose compromise would be most damaging.
Those are different lists, and an estate usually needs both.

## 3.4 The 2030 to 2035 window

NIST IR 8547 is explicit that the 2035 goal for completing the migration remains
in place, and explains the structure of the intermediate window. Quantum-vulnerable
digital signature algorithm families, whether RSA, ECDSA or EdDSA, are deprecated
after 2030 and disallowed after 2035. The window between the two dates accommodates
lower-risk systems and applications with legacy constraints, while the overall
goal of completing the migration by 2035 stands. [10]

This is a deliberate piece of policy design, and it is worth understanding why the
gap exists. A disallowance date with no deprecation date would force a cliff: every
system would have to be compliant on the same day, and the systems that could not
be would have no legal path. A deprecation date with no disallowance date would
create no pressure at all. The two together create a four-year window in which
migration is required, funding is available, and partial compliance remains
permissible.

For a private operator the window is the single most useful fact in this chapter,
because it defines the interval in which the migration is free to be imperfect.
Systems that migrate in 2031 have a year of slack. Systems that migrate in 2030
do not.

## 3.5 What the clock does not settle

Two questions the deadlines raise are not answered by the documents, and it would
be a mistake to assume that they are.

**What counts as a transition?** The documents require agencies to transition to
"use PQC for key establishment" and to "use PQC for digital signatures". Neither
phrase defines whether a hybrid counts. The answer in practice, and the answer the
Cryptography Incident Review Group gives, is yes: a hybrid that combines a
post-quantum and a classical algorithm protects the data against a quantum
attacker, which is the actual objective. [2] For signatures, the same reasoning
applies to composite certificates that carry both a classical and a post-quantum
signature, and it applies to the transport layer, where RFC 9794's terminology
provides the vocabulary: a post-quantum traditional hybrid is a multi-algorithm
scheme in which at least one component is post-quantum and at least one is
traditional, designed so that breaking any one component is necessary but not
sufficient to break the scheme. [15]

**What happens to the certificate?** This is the part the deadlines expose and do
not resolve. A post-quantum signature deadline of 31 December 2031 on high-value
assets implies an ecosystem in which post-quantum certificates can be issued and
accepted by then. As of 30 September 2026, no certificate authority issues a
post-quantum certificate trusted by any major browser root programme. [27] The
gap between the two facts is the largest single piece of unfinished business in
this transition, and Chapter 9 is devoted to it.

## 3.6 The compliance translation problem

Federal language does not transfer directly to a private estate, and the
translation errors are expensive.

The most common error is treating the deadlines as a compliance checklist rather
than as a forcing function. An organisation that has "done its post-quantum
migration" because it has turned on a hybrid group at its content delivery network
has satisfied the letter of nothing: the CDN protects the visitor connection and
the origin connection, which is a real improvement, but the certificates, the
internal service-to-service traffic, the code signing, the database connections
and the backups are all still classical, and none of them appear in the CDN's
configuration.

The second error is treating the requirement as binary. There is no state in which
an estate is post-quantum; there is a distribution. Some fraction of connections
negotiate a post-quantum group, and the fraction is the number that matters and
the number that is usually unknown.

The third error is treating discovery as a task rather than as a product. M-26-15
puts inventory first, and the survey evidence supports that ordering. In the 2026
Entrust and Ponemon study of 4,149 IT and security practitioners across the United
States, Canada, the United Kingdom and Ireland, the DACH region, Indonesia and
Singapore, 38% of respondents reported that their organisation was actively
preparing for the quantum threat, down from 41% the previous year, and 41% of
respondents cited the inability to discover and inventory their organisation's
cryptographic estate as their top concern. [39]

That last figure is the most actionable number in the entire post-quantum
literature, because it names the actual constraint. Nobody is waiting for an
algorithm. Organisations are waiting for a list.

## 3.7 A calendar derived from the deadlines

The dates in this chapter, projected onto a private estate that wants to be
inside the federal curve rather than on it, produce the following schedule. It is
reproduced with more detail, as templates, in Chapter 26.

| Window | Objective | Evidence of completion |
|---|---|---|
| Now to 3 months | Passive inventory: scan every reachable TLS endpoint, every certificate, every key store, every signed artifact | A list of endpoints with the negotiated group measured, not assumed |
| 3 to 6 months | Pilot the sidecar on one low-risk service; measure bytes, latency, error rates | A production pilot with telemetry, and a decision on policy |
| 6 to 12 months | Roll the pilot to the highest-value assets; publish and pin quantum-safe identities | Key establishment post-quantum on the priority estate; identities pinned |
| 12 to 24 months | Extend to the long tail; integrate into procurement and release pipelines | A policy that fails the build when a new artifact is signed classically |
| 24 to 36 months | Migrate signatures, code signing, firmware, mail and long-lived archives | The 2031 federal deadline met with margin |
| 36 months onward | Operate: agility drills, algorithm substitution, inventory refresh | A documented drill that replaces an algorithm in a test window |

The schedule is deliberately front-loaded with discovery, because the federal
process does the same and because the constraint is inventory rather than
algorithm availability.

## 3.8 What the clock does not buy

A final caution. The deadlines create urgency, and urgency creates the temptation
to buy a product that makes the status go green without making the estate
safer. That is the failure mode Chapter 20 addresses head on, and it is why the
scanner in this book reports what a connection negotiated rather than what a
dashboard asserts.

The clock sets the outer boundary of the work. It does not tell you whether the
work has been done. Only measurement does that.
