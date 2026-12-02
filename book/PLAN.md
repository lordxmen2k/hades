# Welcome to HADES: revised production plan

**Date:** 2 December 2026
**Supersedes:** the implicit plan of the previous turn, which produced a cover, a working
code repository, and a 15-page landscape briefing in place of a book.

## What changed

| Item | Previous scope | Revised scope | Reason |
|---|---|---|---|
| Manuscript | None | 26 chapters in five parts, plus six appendices | The deliverable is a book, not a briefing about a book |
| Source | Markdown report of the landscape | Chaptered manuscript with front matter, parts, code listings and figures | A book has an argument, not a list of sections |
| Figures | None | Eight technical diagrams authored as SVG | A technical book without diagrams is a memo |
| Build | Report PDF via pandoc + Chromium | Book typesetting with running heads, part openers, chapter openers, two-pass contents with page numbers | The output has to read as a printed book |
| Length | 4,928 words | Approximately 48,000 to 55,000 words | The subject has twenty-six chapters in it |
| Repository | Code at the repository root, book assets under `book/` | Same layout, with `book/manuscript/` as the source of truth and `book/welcome-to-hades.pdf` as the built artifact | One companion repository, as the DOI record implies |

## Standing constraints

- Apache-2.0 on the work, stated in the imprint page, the colophon, the README and the
  `LICENSE` file.
- No cross-references to any other title. Every concept is explained from first
  principles inside this book.
- The manuscript is finished to the end. Nothing is parked, promised or deferred.
- The cover is the one already generated and accepted: full bleed, with the bottom
  110 pixel band removed.
- The code in the repository is the code the book teaches. Listings are taken from it
  verbatim, so the book and the repository cannot drift apart.

## Chapter plan

**Front matter:** imprint, abstract, contents, preface, how to read this book, the
HADES charter.

**Part I, The Inflection (chapters 1-4):** what actually breaks and when; the lattice
finding of 30 November 2026; the regulatory clock; cryptographic agility as a
requirement rather than a aspiration.

**Part II, The Standards (chapters 5-10):** ML-KEM, ML-DSA and SLH-DSA; HQC and
algorithmic diversity; hybrid terminology; the TLS 1.3 hybrid handshake on the wire;
the certificate problem; signatures outside TLS.

**Part III, The Market (chapters 11-14):** who owns which leg of the path; the
measured deployment state; bytes rather than cycles; what the readiness surveys
actually measure.

**Part IV, Building HADES (chapters 15-22):** the sidecar architecture; the hybrid
KEM as a library; policy as code; the sidecar in detail; telemetry that proves
something; the scanner; the identity channel; deployment patterns.

**Part V, Operating It (chapters 23-26):** runbooks; failure modes; the calendar to
2035; policy templates and checklists.

**Appendices:** glossary; standards dossier; algorithm parameter reference; command
reference; annotated bibliography; index.
