---
title: "How to Read This Book"
---

# How to Read This Book

## Who this is for

You run systems. You may be a platform engineer, a security engineer, a network
operator, a developer responsible for the service that happens to hold the
certificate, or an architect who has been handed a compliance obligation with a
date on it. The book assumes you are comfortable with the shape of public-key
cryptography and with the idea of a TLS handshake, and that you would rather be told
the truth about a limitation than be handed a slogan.

The book does not assume that you will implement a lattice-based primitive. It does
not assume that you have a research background in cryptanalysis. It does assume that
you will not deploy something you have not measured, because the central argument of
the book is that measurement is the only reliable basis for the decisions being
made.

## How the code is presented

Listings are taken verbatim from the companion repository at
https://github.com/lordxmen2k/hades, licensed under the Apache License 2.0. Each
chapter that introduces a component ends with the complete file, not an excerpt with
elisions, because the value of a listing is in the decisions it does not comment on:
the order of the checks, the shape of the error handling, the places where the code
refuses to guess.

Every component in Part IV has a test file, and the behaviour asserted by those tests
is described in prose so that the reader can tell the difference between a property
the code guarantees and a property the code merely usually enjoys.

Two behaviours are worth reading the listings for rather than skimming. The first is
the accounting of completed handshakes in the sidecar, which counts a connection that
completes a handshake and then sends no request at all, because a scanner probe is
exactly such a connection and the difference between the two numbers is the
difference between knowing and assuming. The second is the treatment of a failed
decapsulation in the hybrid key encapsulation library, which returns a different
shared secret rather than an error, because that is what the underlying standard
requires and a library that reports an error instead would be a library that lies
about the standard it implements.

## Conventions

Command-line material is shown in a fenced block with the prompt omitted. Output
from the author's own runs is shown exactly as produced. Where a figure presents
measurement, the measurement conditions appear in the caption.

Standards are cited by document number: FIPS 203 for ML-KEM, RFC 10024 for the
transport groups, and so on. The full list, with what each one actually establishes,
is in Appendix B. Citations in the text point to Appendix E, which annotates each
source with what it does and does not establish, because the difference between a
standard, a survey and a vendor announcement matters enormously in this field and is
routinely blurred.

Dates are explicit. Where a measurement was taken on one day and reported on
another, the difference matters: adoption figures for post-quantum key exchange move
by several percentage points a quarter, and quoting one without the other is how
landmarks get distorted.

## The shape of the argument

Part I is the argument that the transition is an execution problem and that agility
is the durable requirement. Part II is the reference material: the standards, the
constructions and the protocols, explained from first principles so that no later
chapter depends on something the reader was expected to already know. Part III is the
market as measured. Part IV is the construction. Part V is the operation.

A reader who needs to deploy something this week should read chapters 12, 15, 17, 20
and 23 and then work through the checklists in chapter 26. A reader who is
architecting rather than operating should read Part I, chapters 5 through 10, and
chapter 25. A reader who is writing policy should read chapters 3, 11 and 26, which
carry the deadlines, the ownership map and the templates.
