#!/usr/bin/env python3
"""Build relevio's one-page website from the README. Usage: build.py <out dir>

The README is the only home of the words: the page takes its opening
paragraph, the install commands of "Quick start" and the "FAQ" section, and
fills them into site/template.html. Nothing is copied by hand, so the page
cannot drift from the README. GitHub Pages runs this on every push to main
(.github/workflows/pages.yml).

Only the Markdown the README actually uses in those parts is understood
(paragraphs, ### headings, `code`, **bold**, [links](...)). Anything else
there stops the build with the line that has it, instead of rendering wrong.
"""
import html
import json
import os
import re
import shutil
import sys

SITE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(SITE)
REPO = "https://github.com/compota334/relevio"
PAGE = "https://compota334.github.io/relevio/"
ASSETS = ["demo.gif", "social-preview.png"]


def fail(msg):
    sys.exit("site/build.py: " + msg)


def slug(text):
    """GitHub's heading anchor, so README and page links share fragments."""
    return re.sub(r"[^\w\- ]", "", text.strip().lower()).replace(" ", "-")


def link_target(url):
    """README links are relative to the repo; on the page they point at it."""
    if url.startswith(("http://", "https://")):
        return url
    if url.startswith("#"):
        return REPO + url
    return REPO + "/blob/main/" + url


def inline(text):
    """Markdown inline subset to HTML, escaping everything else."""
    out, pos = [], 0
    for m in re.finditer(r"`([^`]+)`|\*\*(.+?)\*\*|\[([^\]]+)\]\(([^)\s]+)\)", text):
        out.append(html.escape(text[pos:m.start()]))
        if m.group(1) is not None:
            out.append("<code>" + html.escape(m.group(1)) + "</code>")
        elif m.group(2) is not None:
            out.append("<strong>" + inline(m.group(2)) + "</strong>")
        else:
            out.append('<a href="' + html.escape(link_target(m.group(4))) + '">'
                       + inline(m.group(3)) + "</a>")
        pos = m.end()
    out.append(html.escape(text[pos:]))
    return "".join(out)


def plain(text):
    """The same subset reduced to text, for meta tags and structured data."""
    text = re.sub(r"\[([^\]]+)\]\([^)\s]+\)", r"\1", text)
    return re.sub(r"`|\*\*", "", text)


def section(lines, heading):
    """The lines under a '## heading', up to the next '## '."""
    try:
        start = lines.index("## " + heading) + 1
    except ValueError:
        fail("README.md has no '## " + heading + "' section")
    end = next((i for i in range(start, len(lines)) if lines[i].startswith("## ")), len(lines))
    return lines[start:end], start


def paragraphs(lines, first_line):
    """Blank-line separated paragraphs, each joined into one line."""
    out, cur = [], []
    for n, line in enumerate(lines, first_line + 1):
        if re.match(r"\s*(```|[-*] |\d+\. |>|\||#)", line):
            fail("README.md line %d: unsupported Markdown for the page: %s" % (n, line.strip()))
        if line.strip():
            cur.append(line.strip())
        elif cur:
            out.append(" ".join(cur))
            cur = []
    if cur:
        out.append(" ".join(cur))
    return out


def faq(lines):
    body, start = section(lines, "FAQ")
    items, q, chunk, chunk_start = [], None, [], start
    for n, line in enumerate(body + ["### "], start):
        if line.startswith("### "):
            if q is not None:
                answer = paragraphs(chunk, chunk_start)
                if not answer:
                    fail("README.md FAQ question has no answer: " + q)
                items.append((q, answer))
            elif any(x.strip() for x in chunk):
                fail("README.md line %d: FAQ text before the first question" % (start + 1))
            q, chunk, chunk_start = line[4:].strip(), [], n + 1
        else:
            chunk.append(line)
    if not items:
        fail("README.md FAQ section has no '### ' questions")
    return items


def install_commands(lines):
    body, _ = section(lines, "Quick start")
    text = "\n".join(body)
    m = re.search(r"^\s*```\n(.*?)^\s*```", text, re.S | re.M)
    if not m:
        fail("README.md Quick start has no code block with the install commands")
    cmds = [c.strip() for c in m.group(1).strip().split("\n")]
    if not all(c.startswith("/plugin ") for c in cmds):
        fail("README.md Quick start's first code block is not the /plugin commands")
    return cmds


def build(out):
    lines = open(os.path.join(ROOT, "README.md"), encoding="utf-8").read().split("\n")
    if lines[0] != "# relevio":
        fail("README.md does not start with '# relevio'")
    lead_end = lines.index("", 2)
    lead = paragraphs(lines[2:lead_end], 2)[0]
    items = faq(lines)
    cmds = install_commands(lines)

    faq_html = "\n".join(
        '<section class="q" id="%s"><h3><a href="#%s">%s</a></h3>%s</section>'
        % (slug(q), slug(q), inline(q), "".join("<p>" + inline(p) + "</p>" for p in ans))
        for q, ans in items)
    jsonld = json.dumps([
        {"@context": "https://schema.org", "@type": "SoftwareApplication",
         "name": "relevio", "applicationCategory": "DeveloperApplication",
         "operatingSystem": "Linux, macOS", "url": PAGE, "codeRepository": REPO,
         "license": "https://opensource.org/licenses/MIT", "description": plain(lead),
         "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}},
        {"@context": "https://schema.org", "@type": "FAQPage",
         "mainEntity": [{"@type": "Question", "name": plain(q),
                         "acceptedAnswer": {"@type": "Answer", "text": plain(" ".join(a))}}
                        for q, a in items]},
    ], ensure_ascii=False).replace("</", "<\\/")

    page = open(os.path.join(SITE, "template.html"), encoding="utf-8").read()
    fills = {
        "{{LEAD}}": inline(lead),
        "{{DESCRIPTION}}": html.escape(plain(lead), quote=True),
        "{{INSTALL}}": html.escape("\n".join(cmds)),
        "{{FAQ}}": faq_html,
        "{{JSONLD}}": jsonld,
        "{{PAGE}}": PAGE,
        "{{REPO}}": REPO,
    }
    for key, value in fills.items():
        if key not in page:
            fail("site/template.html has no " + key)
        page = page.replace(key, value)
    left = re.findall(r"\{\{\w+\}\}", page)
    if left:
        fail("site/template.html has unknown placeholders: " + ", ".join(sorted(set(left))))

    os.makedirs(out, exist_ok=True)
    with open(os.path.join(out, "index.html"), "w", encoding="utf-8") as f:
        f.write(page)
    for a in ASSETS:
        shutil.copy(os.path.join(ROOT, "docs", "assets", a), os.path.join(out, a))
    with open(os.path.join(out, "robots.txt"), "w", encoding="utf-8") as f:
        f.write("User-agent: *\nAllow: /\nSitemap: " + PAGE + "sitemap.xml\n")
    with open(os.path.join(out, "sitemap.xml"), "w", encoding="utf-8") as f:
        f.write('<?xml version="1.0" encoding="UTF-8"?>\n'
                '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'
                "<url><loc>" + PAGE + "</loc></url></urlset>\n")
    print("site/build.py: wrote %s (%d FAQ entries)" % (out, len(items)))


if __name__ == "__main__":
    if len(sys.argv) != 2:
        fail("usage: build.py <out dir>")
    build(sys.argv[1])
