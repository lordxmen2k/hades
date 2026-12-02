---
part: "Part V - Operating It"
number: 25
title: "The Calendar"
subtitle: "What happens between now and 2035"
---

# Chapter 25: The Calendar

## 25.1 Why a calendar rather than a deadline

The federal deadlines are the outer boundary. They are fixed, published and
enforceable, and they are in Chapter 3. They are not the same as a plan, because
a deadline tells you when you must be finished and not when to start each
piece.

What follows is a calendar for an estate that begins now. It is anchored on the
published dates, and the milestones are the events that will change the
landscape whether or not the estate is ready for them.

## 25.2 The near term: 2026 and 2027

**Now.** The standards are published, the transports are standardised, the
libraries support the algorithms, and the edges are protected. Everything in
this list is available today, and the only thing standing between an estate and
a protected origin leg is the inventory.

**2027.** Two milestones. The first is the NIST pilot deadline of 31 December
2027, which is a pilot rather than a mandate but which produces public
evidence about what a real migration costs. [11] The second is the expected
publication of FIPS 206 for FN-DSA, the small-signature algorithm, which is the
enabling technology for post-quantum certificates that fit in a browser. [33]

The practical action for 2027 is to have the inventory, the policy and the
identity channel in place, so that when the small-signature standard arrives the
estate can add it to a registry and promote it with a configuration change.

## 25.3 2028: the pilot phase ends

By the end of 2028, the estates that began in 2026 and 2027 will have been
through a full migration cycle, including the algorithm drill. The estates that
began late will be in the middle of their first cycle.

The 2028 milestone to watch is the ecosystem. The absence of a publicly trusted
post-quantum certificate in September 2026 was the defining constraint of the
field. [27] The question for 2028 is whether the root programmes have acted,
and the answer determines whether the estate's identity problem is solved by
someone else or must remain solved by the operator.

An estate that has published and pinned its own identities is not blocked by
that answer. It has a path either way, and it is the path that Chapter 21
describes.

## 25.4 2029: the year the clouds finish

The three largest cloud providers have stated targets of 2029 for completing
their post-quantum programmes, and Azure made that statement in June 2026 while
accelerating its programme. [35] The large networks have moved their own
internal targets to 2029 as well. [20]

Two implications. The first is that by the end of 2029 the managed services an
estate depends on will largely be post-quantum by default, which removes the
"we will do it when the vendor does" argument for anything the estate buys.
The second is that the internal estate will still be the estate's own problem,
because nobody else is going to terminate the estate's internal connections.

## 25.5 2030: the enforcement year

31 December 2030 is the federal date for post-quantum key establishment on
high-value assets and high-impact systems, and the date after which NIST
deprecates quantum-vulnerable public-key algorithms. [11][12][10] It is also the
date by which covered contractors must comply with NIST's FIPS, including the
post-quantum ones. [11]

The practical content of 2030 is that the question stops being "should we" and
becomes "how do we evidence that we did". An estate that has been measuring
since 2026 has the evidence. An estate that starts measuring in 2030 has a
quarter.

**2 January 2030** is also the date by which agencies and, through OMB
guidance, contractors must support TLS 1.3. [12] It is worth checking that the
estate's own internal protocols are on TLS 1.3, because nothing else in the
post-quantum world works on TLS 1.2, and an estate with an internal service
still on TLS 1.2 has a dependency it will discover late.

## 25.6 2031: the signature year

31 December 2031 is the federal date for post-quantum digital signatures on
high-value assets and high-impact systems. [11]

This is the hardest date in the calendar, and the reason is Chapter 9. The
transport side is solved. The identity side depends on an ecosystem that, in
September 2026, had no publicly trusted post-quantum certificate. [27]

The mitigation that this book advocates is the identity channel, and it has a
characteristic that matters at this particular date: it does not depend on the
ecosystem. An estate that published and pinned ML-DSA-65 identities in 2027 is
holding a post-quantum identity in 2031 regardless of what the root programmes
did.

## 25.7 2035: the end of the migration

After 2035, NIST disallows quantum-vulnerable public-key algorithms under its
standards and guidelines. [10] The 2030 to 2035 window that the window was
designed to create is the time in which an estate that missed the earlier
dates can still act, with the disadvantage that the data it was protecting
before it started is already exposed.

By 2035 the migration is finished as an engineering project and has become a
property of the estate's ordinary operation: a registry, a policy, a gate in
the pipeline, a quarterly measurement and an annual drill.

## 25.8 The four dates that matter to you

If an estate does nothing else with this chapter, it should remember four
dates and one question.

**31 December 2030**: post-quantum key establishment, for federal agencies and
for contractors.

**31 December 2031**: post-quantum digital signatures, for federal agencies and
for contractors.

**After 2030**: quantum-vulnerable public-key algorithms deprecated under NIST
standards.

**After 2035**: quantum-vulnerable public-key algorithms disallowed.

And the question, which is the one that determines the value of everything else:
what fraction of the traffic that matters was captured before the migration
started.

## 25.9 The calendar from the estate's side

Translated into estate terms, the calendar has four anniversaries.

**The ninety-day anniversary**, at which the estate should have a baseline, a
measured ratio, a policy, a gate and a first set of identities.

**The first anniversary**, at which the estate should have completed the
inherited-origins migration, run the algorithm drill once, and produced its
first quarterly review.

**The 2030 anniversary**, at which the estate should have post-quantum key
establishment everywhere it matters, with the evidence to prove it, and should
be in its second full cycle of the algorithm drill.

**The 2031 anniversary**, at which the estate should have post-quantum
signatures on the pipelines and roots whose verifiers outlive the migration,
whether it obtained them from a certificate authority or from its own key.
