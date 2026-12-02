#!/usr/bin/env python3
"""Insert figure directives into the manuscript at fixed anchors."""
import pathlib, re

M = pathlib.Path('/workspace/hades/book/manuscript')
FIGS = {
    '01-state-of-the-crypt.md': ('fig-01-path.svg', 'The request path and who owns the cryptography on each leg'),
    '03-the-clock.md': ('fig-02-calendar.svg', 'The migration calendar from 2026 to 2035'),
    '08-tls-handshake.md': ('fig-03-handshake.svg', 'The TLS 1.3 handshake under a hybrid key exchange'),
    '13-bytes-not-cycles.md': ('fig-04-sizes.svg', 'Measured handshake sizes, classical and hybrid'),
    '15-architecture.md': ('fig-05-architecture.svg', 'The HADES sidecar'),
    '17-policy.md': ('fig-06-policy.svg', 'How a policy becomes a negotiated group'),
    '20-scanner.md': ('fig-07-scanner.svg', 'Three probes, three different questions'),
    '22-deployment.md': ('fig-08-topology.svg', 'Deployment topology'),
}

for name, (svg, cap) in FIGS.items():
    p = M / name
    text = p.read_text(encoding='utf-8')
    if '{{figure' in text:
        continue
    lines = text.split('\n')
    for i, ln in enumerate(lines):
        if ln.startswith('# Chapter'):
            directive = '\n\n{{figure ' + svg + '|' + cap + '}}\n'
            lines.insert(i + 1, directive)
            break
    p.write_text('\n'.join(lines), encoding='utf-8')
    print('figure inserted:', name)
