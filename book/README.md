# Book assets

The manuscript, the figures, the build scripts and the built PDF for the book
this software accompanies.

- Built book: [welcome-to-hades.pdf](welcome-to-hades.pdf), 175 pages
- Title: *Welcome to HADES: Drop-In Post-Quantum Security for Web Servers and Applications*
- Subtitle: *Hybrid Key Exchange, Quantum-Safe Identity, and Cryptographic Agility in Practice*
- Author: Gerald Enrique Nelson Mc Kenzie, Tico Internet LLC
- DOI: [10.5281/zenodo.24758826](https://doi.org/10.5281/zenodo.24758826)
- Cover art: [cover.jpg](cover.jpg)
- Companion code: the repository root, Apache-2.0

## Contents

- `manuscript/` - the 37 source files: front matter, 26 chapters in five parts,
  and six appendices. 43,312 words.
- `figures/` - eight technical diagrams, authored as SVG.
- `build/` - the build scripts.
- `welcome-to-hades.pdf` - the built book.

## Building the book

The build needs Python 3, pandoc, and a Chromium binary for Playwright.

```bash
pip install playwright pypdf
python book/build/insert_figures.py
python book/build/build_book.py
```

The builder assembles the manuscript, expands every `{{listing}}` directive
from the live source tree, substitutes the figures, resolves the contents page
numbers in two passes, and merges the cover with the body.

Because the listings are expanded from the repository rather than copied into
the manuscript, the book and the code cannot drift apart: if a file changes,
the listing in the book changes with it.

## Structure

| Part | Chapters | Subject |
|---|---|---|
| Front matter | - | Imprint, abstract, the HADES charter, how to read this book, preface |
| I | 1-4 | The Inflection: what breaks, the lattice finding, the clock, agility |
| II | 5-10 | The Standards: the algorithms, HQC, hybrid constructions, the handshake, certificates, signatures beyond TLS |
| III | 11-14 | The Market: ownership, measured state, bytes not cycles, what the surveys measure |
| IV | 15-22 | Building HADES: architecture, the hybrid KEM, policy, the sidecar, telemetry, the scanner, identity, deployment |
| V | 23-26 | Operating it: runbooks, failure modes, the calendar, templates |
| Appendices | A-F | Glossary, standards dossier, parameter reference, command reference, bibliography, index |

Licensed under the Apache License, Version 2.0.
