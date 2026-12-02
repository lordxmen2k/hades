---
title: "Preface"
---

# Preface: The Ninth Circle

There is a moment in every cryptography project when the conversation stops being
about mathematics and starts being about inventory. You can prove that a scheme is
sound, publish the parameters, and watch the implementation proceed exactly as
planned. Then someone asks which of your servers are still offering RSA, and the
project turns out to be 4% done.

That is the state of the post-quantum transition as of December 2026, and it is worth
being precise about why, because the usual explanations are the wrong ones.

The popular story is that post-quantum cryptography is expensive. It is not, at least
not in the way the story implies. A hybrid handshake adds roughly two thousand bytes
to a connection and, measured carefully, adds a fraction of a millisecond to the
handshake itself. A 5G testbed running ML-KEM-768 in hybrid mode showed a throughput
cost below 4.3%. These are not the numbers of a technology that is waiting for the
hardware to catch up.

The popular story is also that the standards are not settled. They are settled. ML-KEM,
ML-DSA and SLH-DSA were standardised in August 2024 and have been implemented,
shipped and deployed by every major browser and content delivery network. RFC 10024
fixed the transport-layer groups in August 2026. NIST published its transition
schedule in October 2026. If the standards were the problem, the problem would be
solved.

The real story is that the transition has three frontiers with different owners and
different clocks, and only one of them has moved. The public edge has moved: browsers
negotiate a post-quantum group by default and the networks in front of them absorb
the change for free. The origin leg has not: the connection between the content
delivery network and the application server, where the application actually lives,
still negotiates a classical group on the overwhelming majority of the Internet. The
identity layer has not moved at all, and cannot move quickly, because the public
certificate ecosystem has no post-quantum root to issue from and no schedule to
acquire one.

And then, on 30 November 2026, the thing that had been treated as a background risk
became a concrete one. Anthropic released four papers, with a Lean 4 formalisation of
the results, describing a quantum algorithm that is asymptotically faster than the
best previously known attacks on the problems underlying ML-KEM and ML-DSA. It does
not break either standard. The Cryptography Incident Review Group, which had been
given the draft results, described the scale of the new attack as galactic and
recommended, in the same breath, that the migration continue and that systems be
built so that individual schemes can be replaced quickly.

That recommendation is the reason this book exists. A team that hard-codes ML-KEM
into a protocol, a deployment pipeline and a certificate request will find that
replacing it later is a project. A team that puts the algorithm in policy, measures
what it actually negotiated and keeps a second mathematical family in the registry
will find that replacing it is a configuration change. The difference between those
two outcomes is worth a book, and it is worth a system.

This book is organised around that difference. Part I establishes what is actually
being defended against, what the standards now require, and why agility is an
engineering obligation rather than a virtue. Part II works through the standards
themselves, including the parts that are still in draft, and explains the hybrid
constructions on the wire. Part III looks at the market as it has actually formed,
separating what has been measured from what has been claimed. Part IV builds the
system: the sidecar, the policy engine, the telemetry, the scanner and the identity
channel, with the implementation in full. Part V is about running it, including the
failure modes that do not announce themselves and a calendar that ends at the dates
NIST and the United States government have already fixed.

One note on method. Where this book reports a measurement, it reports one that was
taken, and it says how. Where it reports a survey, it says who ran it and over what
sample, because readiness figures in this field are unusually prone to being read as
facts about the world when they are facts about respondents. Where a source disagrees
with another source, both are given. And where something is not yet known, the book
says so rather than rounding it up into a recommendation.

The code in this book is not illustrative pseudo-code. It is the code in the
accompanying repository, at the commit the reader can download, and it passes its own
test suite. Where the book shows a listing, that listing is the listing that runs.
