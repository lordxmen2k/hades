#!/usr/bin/env python3
"""Build the Welcome to HADES book PDF from the manuscript.

Usage:
    python book/build/insert_figures.py     # once, adds figure directives
    python book/build/build_book.py

Requires: python3, pandoc, a Chromium binary for Playwright, pypdf.
"""
import html as H
import pathlib
import re
import subprocess
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
BOOK = ROOT / 'book'
MAN = BOOK / 'manuscript'
WORK = pathlib.Path('/tmp/hades-bookbuild')
WORK.mkdir(parents=True, exist_ok=True)
OUT = ROOT / 'book' / 'welcome-to-hades.pdf'

ORDER = (
    ['00-imprint.md', '00-abstract.md', '00-charter.md', '00-how-to-read.md', '00-preface.md']
    + ['%02d-%s.md' % (i, n) for i, n in [
        (1, 'state-of-the-crypt'), (2, 'the-finding'), (3, 'the-clock'), (4, 'agility'),
        (5, 'fips'), (6, 'hqc'), (7, 'hybrid-terminology'), (8, 'tls-handshake'),
        (9, 'certificates'), (10, 'signatures-beyond-tls'), (11, 'who-owns-which-leg'),
        (12, 'measured-state'), (13, 'bytes-not-cycles'), (14, 'readiness'),
        (15, 'architecture'), (16, 'hybrid-kem'), (17, 'policy'), (18, 'sidecar'),
        (19, 'telemetry'), (20, 'scanner'), (21, 'identity'), (22, 'deployment'),
        (23, 'runbooks'), (24, 'failure-modes'), (25, 'calendar'), (26, 'templates')]]
    + ['app-a-glossary.md', 'app-b-standards.md', 'app-c-parameters.md',
       'app-d-commands.md', 'app-e-bibliography.md', 'app-f-index.md']
)

CSS = open(pathlib.Path(__file__).with_name('book.css'), encoding='utf-8').read()


def read(p):
    return (MAN / p).read_text(encoding='utf-8')


def meta(text):
    m = re.match(r'^---\n(.*?)\n---\n', text, re.S)
    d = {}
    if not m:
        return d
    for line in m.group(1).split('\n'):
        if ':' in line:
            k, v = line.split(':', 1)
            d[k.strip()] = v.strip().strip('"')
    return d


def preprocess(text):
    text = text.replace('@@', chr(96))
    text = re.sub(chr(167) * 3 + r'(\w*)\n(.*?)' + chr(167) * 3,
                  lambda m: '\n' + chr(96) * 3 + m.group(1) + '\n' + m.group(2) + '\n' + chr(96) * 3 + '\n',
                  text, flags=re.S)
    text = re.sub(r'\{\{listing ([^}]+)\}\}',
                  lambda m: '\n<!--LISTING:' + m.group(1).strip() + '-->\n', text)
    text = re.sub(r'\{\{figure ([^}]+)\}\}',
                  lambda m: '\n<!--FIGURE:' + m.group(1).strip() + '-->\n', text)
    return text


def expand(html_text):
    def listing(m):
        path = m.group(1).strip()
        src = (ROOT / path).read_text(encoding='utf-8')
        return ('<figure class="listing"><figcaption>' + H.escape(path) +
                '</figcaption><pre><code>' + H.escape(src) + '</code></pre></figure>')
    html_text = re.sub(r'<!--LISTING:([^>]+?)-->', listing, html_text)
    def figure(m):
        svg, cap = m.group(1).split('|', 1)
        return ('<figure class="fig"><img src="file://' + str(BOOK / 'figures') + '/' + H.escape(svg.strip()) +
                '" alt="' + H.escape(cap.strip()) + '"><figcaption>' + H.escape(cap.strip()) +
                '</figcaption></figure>')
    html_text = re.sub(r'<!--FIGURE:([^>]+?)-->', figure, html_text)
    return html_text


def to_html(text):
    src = WORK / 'one.md'
    src.write_text(preprocess(text), encoding='utf-8')
    out = subprocess.run(['pandoc', str(src), '-f', 'gfm', '-t', 'html5'],
                         capture_output=True, text=True)
    if out.returncode != 0:
        raise SystemExit('pandoc failed: ' + out.stderr[:800])
    return expand(out.stdout)


TOC_ENTRIES = []


def collect_toc():
    global TOC_ENTRIES
    entries = []
    seen_part = None
    for fname in ORDER:
        m = meta(read(fname))
        title = m.get('title', '')
        num = m.get('number', '')
        part = m.get('part', '')
        if not title:
            continue
        if num.isdigit():
            label = 'Chapter ' + num + '. ' + title
            key = 'Chapter ' + num + ':'
            cls = 'sub'
        else:
            label = title
            key = title
            cls = 'apx'
        if part and part != seen_part:
            seen_part = part
            entries.append({'part': part, 'key': 'part:' + part})
        entries.append({'label': label, 'key': key, 'cls': cls})
    TOC_ENTRIES = entries
    return entries


def toc_html(toc_map, placeholders):
    toc = ['<div class="toc"><h1>Contents</h1>']
    for entry in TOC_ENTRIES:
        if entry.get('part'):
            toc.append('<div class="row part"><div class="label">' + H.escape(entry['part']) + '</div></div>')
            continue
        label = entry['label']
        shown = ('\u00b7' * max(6, len(label))) if placeholders else label
        num = '' if placeholders else str(toc_map.get(entry['key'], ''))
        toc.append('<div class="row ' + entry['cls'] + '"><div class="label">' + H.escape(shown) +
                   '</div><div class="leader"></div><div class="num">' + num + '</div></div>')
    toc.append('</div>')
    return ''.join(toc)


TITLEPAGE = """<div class="titlepage">
  <div class="kicker">Welcome to HADES</div>
  <h1>The Post-Quantum Transition Landscape and the HADES Opportunity</h1>
  <div class="sub">Drop-In Post-Quantum Security for Web Servers and Applications:
  Hybrid Key Exchange, Quantum-Safe Identity, and Cryptographic Agility in Practice</div>
  <div class="meta">
    <p><strong>Gerald Enrique Nelson Mc Kenzie</strong> &middot; Tico Internet LLC</p>
    <p>Book DOI: 10.5281/zenodo.24758826</p>
    <p>Companion source code: github.com/lordxmen2k/hades</p>
    <p>Licensed under the Apache License, Version 2.0</p>
    <p>First edition, 2 December 2026</p>
  </div>
</div>"""


def body_html(toc_map, placeholders=False):
    parts = [TITLEPAGE, toc_html(toc_map, placeholders)]
    current_part = None
    for fname in ORDER:
        raw = read(fname)
        m = meta(raw)
        part = m.get('part', '')
        is_chapter = m.get('number', '').isdigit()
        if part and part != current_part:
            current_part = part
            parts.append('<div class="partpage"><div class="pl">' + H.escape(part.split(' - ')[0]) +
                         '</div><h1>' + H.escape(part.split(' - ', 1)[1] if ' - ' in part else part) +
                         '</h1></div>')
        body = re.sub(r'^---\n.*?\n---\n', '', raw, flags=re.S)
        parts.append('<section class="' + ('chapter' if is_chapter else 'front') + '">')
        parts.append(to_html(body))
        parts.append('</section>')
    return ('<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">'
            '<title>Welcome to HADES</title><style>' + CSS + '</style></head><body>'
            + ''.join(parts) + '</body></html>')


def front_html():
    # The cover artwork is scaled to fit the page, never cropped. Using
    # object-fit:cover here would cut roughly 50 points off the top and the
    # bottom of the image and lose the title and the author line.
    return ('<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">'
            '<style>@page{size:Letter;margin:21mm 18mm 18mm 18mm}'
            'html,body{margin:0;padding:0;background:#ffffff}'
            '.cover{break-after:page;page-break-after:always;height:238mm;overflow:hidden}'
            '.cover img{height:238mm;width:auto;max-width:100%;object-fit:contain;display:block;margin:0 auto}'
            '</style></head><body>'
            '<div class="cover"><img src="file://' + str(BOOK / 'cover.jpg') +
            '" alt="Welcome to HADES cover"></div></body></html>')


def render(html_text, out_path, header=True):
    hpath = WORK / 'page.html'
    hpath.write_text(html_text, encoding='utf-8')
    script = WORK / 'render.py'
    script.write_text('''from playwright.sync_api import sync_playwright
import pathlib, sys
with sync_playwright() as p:
    b = p.chromium.launch(executable_path='/usr/local/bin/chromium', args=['--no-sandbox','--font-render-hinting=none'])
    pg = b.new_page()
    pg.goto('file://' + str(pathlib.Path(sys.argv[1])), wait_until='networkidle')
    pg.emulate_media(media='print')
    kw = dict(path=sys.argv[2], format='Letter', print_background=True)
    if sys.argv[3] == 'head':
        kw.update(display_header_footer=True,
           header_template='<div style="font-family:DejaVu Sans,sans-serif;font-size:7pt;color:#8a8378;width:100%;padding:0 18mm;display:flex;justify-content:space-between;"><span>Welcome to HADES</span><span>The Post-Quantum Transition Landscape</span></div>',
           footer_template='<div style="font-family:DejaVu Sans,sans-serif;font-size:7.5pt;color:#8a8378;width:100%;padding:0 18mm;text-align:center;"><span class="pageNumber"></span></div>',
           margin={'top':'16mm','bottom':'14mm','left':'18mm','right':'18mm'})
    else:
        kw.update(display_header_footer=False,
                  margin={'top':'21mm','bottom':'18mm','left':'18mm','right':'18mm'})
    pg.pdf(**kw)
    b.close()
''', encoding='utf-8')
    r = subprocess.run([sys.executable, str(script), str(hpath), str(out_path), 'head' if header else 'nohead'],
                       capture_output=True, text=True)
    if r.returncode != 0:
        raise SystemExit('render failed: ' + r.stderr[-1500:])


def page_map(pdf):
    info = subprocess.run(['pdfinfo', str(pdf)], capture_output=True, text=True).stdout
    pages = int(re.search(r'Pages:\s+(\d+)', info).group(1))
    out = {}
    for p in range(1, pages + 1):
        txt = subprocess.run(['pdftotext', '-f', str(p), '-l', str(p), str(pdf), '-'],
                             capture_output=True, text=True).stdout
        flat = ' '.join(txt.split())
        for entry in TOC_ENTRIES:
            if entry.get('part') or entry['key'] in out:
                continue
            if entry['key'] in flat:
                out[entry['key']] = p
    return out, pages


def main():
    collect_toc()
    tmp = WORK / 'pass1.pdf'
    render(body_html({}, True), tmp)
    pm, pages = page_map(tmp)
    render(body_html(pm), WORK / 'body.pdf')
    final, fpages = page_map(WORK / 'body.pdf')
    render(front_html(), WORK / 'front.pdf', header=False)
    from pypdf import PdfWriter, PdfReader
    w = PdfWriter()
    for f in [WORK / 'front.pdf', WORK / 'body.pdf']:
        for page in PdfReader(str(f)).pages:
            w.add_page(page)
    with open(OUT, 'wb') as fh:
        w.write(fh)
    words = sum(len(read(f).split()) for f in ORDER)
    missing = [e['label'] for e in TOC_ENTRIES if not e.get('part') and e['key'] not in final]
    print('files:', len(ORDER), 'words:', words)
    print('body pages:', fpages, 'total pages:', len(PdfReader(str(OUT)).pages))
    print('toc entries:', len([e for e in TOC_ENTRIES if not e.get('part')]), 'unresolved:', missing)
    print('written:', OUT, OUT.stat().st_size, 'bytes')


main()
