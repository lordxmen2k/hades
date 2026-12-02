---
part: "Part III - The Market"
number: 14
title: "What the Surveys Measure"
subtitle: "Reading the readiness numbers without being misled by them"
---

# Chapter 14: What the Surveys Measure

## 14.1 Two surveys, one story

The two most-cited readiness surveys of 2026 come from different organisations,
different samples and different methodologies, and they agree on the shape of
the problem.

DigiCert's Quantum Readiness Outlook 2026, released on 23 July 2026, surveyed
1,001 information technology and cybersecurity decision-makers. [38]

The Entrust and Ponemon Institute's 2026 Global State of Post-Quantum and
Cryptographic Security Trends report, released on 27 January 2026, surveyed
4,149 practitioners across the United States, Canada, the United Kingdom and
Ireland, the DACH region, Indonesia and Singapore. [39]

The reported figures are as follows.

| Measure | DigiCert 2026 | Entrust and Ponemon 2026 |
|---|---|---|
| Planning, testing or implementing post-quantum | 87% | 38% actively preparing, down from 41% |
| Deployed quantum-safe or hybrid across most certificates | 7% | not reported in the same form |
| Believe some encrypted data is already exposed to harvest-now, decrypt-later | 84% | not reported in the same form |
| Completed a quantum risk assessment | 50% | not reported in the same form |
| Hold a post-quantum transition plan | 44% | not reported in the same form |
| Hold a cryptographic inventory | 44% | not reported in the same form |
| Expect the move to take three to five years | 39% | not reported in the same form |
| Cite legacy complexity as the biggest barrier | 25.6% | not reported in the same form |
| Cite inability to discover and inventory the cryptographic estate as top concern | not reported in the same form | 41% |
| Believe a quantum computer capable of breaking RSA and ECC will arrive within five years | not reported in the same form | 51% |

[38][39]

## 14.2 Why the headline numbers are not comparable

The first thing to notice is that the two surveys do not measure the same thing,
and that the difference is not in the arithmetic but in the questions.

The DigiCert figure of 87% counts organisations that are "planning, testing or
implementing". Planning is included, and planning is what most of an
organisation's post-quantum activity consists of for the first year. The
Entrust figure of 38% counts organisations that are *actively preparing*, and
the word "actively" does the work.

There is no contradiction between 87% and 38%. One of them counts intent
broadly, the other counts activity narrowly, and both are correct about their
own question.

The second thing to notice is that the 7% figure is not a deployment figure for
post-quantum key exchange. It is a deployment figure for *quantum-safe or hybrid
cryptography across most of their digital certificates*. Certificates are the
segment that cannot be deployed yet, as Chapter 9 sets out. So the 7% is not a
measure of migration progress in the sense that an operator would use the word;
it is a measure of progress in the one segment where progress is structurally
blocked. That is not a criticism of the survey. It is a reason to read the number
correctly.

## 14.3 The two findings that are actionable

**Finding one: inventory is the binding constraint.** 41% of respondents in the
Entrust survey named the inability to discover and inventory their cryptographic
estate as their top concern, and only 44% of DigiCert's respondents said they
hold a cryptographic inventory. [38][39]

This is the single most actionable fact in the readiness literature, and it is
consistent with the structural analysis in Chapter 11. The organisations that
cannot enumerate their cryptography cannot prioritise it, cannot budget it,
cannot test it and cannot prove it. Every one of those activities has the
inventory as a precondition.

**Finding two: the population is not converging.** DigiCert's deployment figure
moved by two percentage points year on year. The Entrust preparing figure moved
*downward*, from 41% to 38%. [38][39]

A downward trend in active preparation, in a field where the regulatory clock
advanced, is the signature of a population that is paying attention to the
problem without acting on it. The two readings are compatible: attention
increased, action did not.

## 14.4 What the surveys cannot tell you

Three limitations should be stated, because they bound what the numbers can be
used for.

**They measure respondents, not estates.** A respondent is a person who chose
to answer a survey about post-quantum cryptography. That population is more
likely to be engaged with the problem than the population of estates as a whole.
The absolute percentages are, if anything, optimistic about the field.

**They measure certificates, not connections.** Both surveys are anchored in the
certificate estate. An organisation with a mature content delivery network and
a classical origin has a large protected share of *connections* and a near-zero
share of protected *certificates*. Neither number is wrong; they answer
different questions, and the one an operator needs is usually the first.

**They are self-reported.** The DigiCert figure of 7% for deployment across most
certificates is a claim about the respondent's own estate. There is no
independent validation in the published methodology, and a respondent who
believes their estate is migrated is exactly the respondent whose estate is not.

## 14.5 The measurement that would be better

The field has an instrument available that the surveys do not use, and it is
the instrument this book builds.

A measurement of the estate itself, taken by probing each endpoint and reading
the negotiated group from the connection state, has the properties that the
survey lacks. It is not self-reported. It measures the estate rather than the
respondent. And it can be repeated, so it shows the trend that the survey
figures have failed to show.

The cost is one handshake per endpoint. The output is a number that means what
it says.

This is not a criticism of the surveys, which are doing useful work on a
question that is genuinely hard to measure any other way, and which have
identified the inventory constraint correctly. It is an observation that the
field has better instruments than it is using, and that the instruments are
cheap.

## 14.6 The reading to take away

The readiness literature, read carefully, says this.

Almost everybody is thinking about it. Almost nobody is doing it. The reason is
not the algorithm, the certificate, the cost, or the absence of a standard.
The reason is that the first task, enumeration, has not been done, and it has
not been done because it is unglamorous and difficult and produces no badge.

An organisation that takes the enumeration task seriously inherits every
advantage that the others are waiting for: the prioritisation, the budget
argument, the compliance evidence, the measurement of its own progress, and the
ability to say something true when asked.
