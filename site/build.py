#!/usr/bin/env python3
"""Build relevio's one-page website from the README. Usage: build.py <out dir>

The README is the only home of the words: the page takes its opening
paragraph, the demo's description, the whole "Quick start" section and the
"FAQ" section, and fills them into site/template.html. Nothing is copied by
hand, so the page cannot drift from the README. GitHub Pages runs this on
every push to main (.github/workflows/pages.yml).

Only the Markdown the README actually uses in those parts is understood:
paragraphs, numbered lists (whose items may hold a code block), code blocks,
### headings in the FAQ, `code`, **bold** and [links](...). Anything else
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
REPO = json.load(open(os.path.join(ROOT, ".claude-plugin", "plugin.json"), encoding="utf-8"))["repository"]
OWNER, NAME = REPO.rstrip("/").split("/")[-2:]
PAGE = "https://%s.github.io/%s/" % (OWNER, NAME)
ASSETS = ["demo.mp4", "social-preview.png"]
LINK = r"\[([^\]]+)\]\(([^)\s]+)\)"
FENCE = "```"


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
    for m in re.finditer(r"`([^`]+)`|\*\*(.+?)\*\*|" + LINK, text):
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
    return re.sub(r"`|\*\*", "", re.sub(LINK, r"\1", text))


def section(lines, heading):
    """The lines under a '## heading' up to the next '## ', and the index of
    the first one."""
    try:
        start = lines.index("## " + heading) + 1
    except ValueError:
        fail("README.md has no '## " + heading + "' section")
    end = next((i for i in range(start, len(lines)) if lines[i].startswith("## ")), len(lines))
    return lines[start:end], start


def code_block(cmds):
    return ('<div class="term"><button class="copy" type="button">Copy</button><pre>'
            + html.escape("\n".join(cmds)) + "</pre></div>")


def blocks(lines, start):
    """Render paragraphs, code blocks and numbered lists; `start` is the
    index of lines[0] in the README, for error messages. Returns (html, the
    paragraphs as plain text)."""
    out, texts, para, items, i = [], [], [], [], 0

    def flush():
        if para:
            text = " ".join(para)
            (items[-1] if items else out).append("<p>" + inline(text) + "</p>")
            texts.append(plain(text))
            para.clear()

    def close_list():
        flush()
        if items:
            out.append("<ol>" + "".join("<li>" + "".join(it) + "</li>" for it in items) + "</ol>")
            items.clear()

    while i < len(lines):
        line, n = lines[i], start + i + 1
        stripped = line.strip()
        indented = line.startswith("   ")
        if items and stripped and not indented and not re.match(r"\d+\. ", line):
            close_list()
        if stripped.startswith(FENCE):
            flush()
            end = next((j for j in range(i + 1, len(lines)) if lines[j].strip() == FENCE), None)
            if end is None:
                fail("README.md line %d: code block never closed" % n)
            (items[-1] if items else out).append(code_block([x.strip() for x in lines[i + 1:end]]))
            i = end + 1
            continue
        # A numbered line starts an item only after a blank line or another
        # item: inside a paragraph it is a wrapped sentence ("2026. ...").
        m = None if para and not items else re.match(r"\d+\. (.*)", line)
        if m:
            flush()
            items.append([])
            para.append(m.group(1).strip())
        elif re.match(r"\s*([-*] |>|\||#)", line):
            fail("README.md line %d: unsupported Markdown for the page: %s" % (n, stripped))
        elif stripped:
            para.append(stripped)
        else:
            flush()
        i += 1
    close_list()
    return "".join(out), texts


def faq(lines):
    """(question, answer html, answer text) for each '### ' of the FAQ."""
    body, start = section(lines, "FAQ")
    heads = [i for i, line in enumerate(body) if line.startswith("### ")]
    if not heads:
        fail("README.md FAQ section has no '### ' questions")
    if any(x.strip() for x in body[:heads[0]]):
        fail("README.md line %d: FAQ text before the first question" % (start + 1))
    items = []
    for a, b in zip(heads, heads[1:] + [len(body)]):
        q = body[a][4:].strip()
        answer, texts = blocks(body[a + 1:b], start + a + 1)
        if not texts:
            fail("README.md FAQ question has no answer: " + q)
        items.append((q, answer, " ".join(texts)))
    return items


def write(out, name, text):
    with open(os.path.join(out, name), "w", encoding="utf-8") as f:
        f.write(text)


def build(out):
    lines = open(os.path.join(ROOT, "README.md"), encoding="utf-8").read().split("\n")
    if lines[0] != "# relevio":
        fail("README.md does not start with '# relevio'")
    lead = " ".join(x.strip() for x in lines[2:lines.index("", 2)])
    demo = next((m.group(1) for x in lines for m in [re.match(r"!\[([^\]]+)\]\(docs/assets/demo\.gif\)$", x)] if m), None)
    if not demo:
        fail("README.md has no ![description](docs/assets/demo.gif) line")
    quick, qstart = section(lines, "Quick start")
    quick_html, _ = blocks(quick, qstart)
    items = faq(lines)

    faq_html = "\n".join(
        '<section class="q" id="{id}"><h3><a href="#{id}">{q}</a></h3>{a}</section>'
        .format(id=slug(q), q=inline(q), a=answer) for q, answer, _ in items)
    jsonld = json.dumps([
        {"@context": "https://schema.org", "@type": "SoftwareApplication",
         "name": "relevio", "applicationCategory": "DeveloperApplication",
         "operatingSystem": "Linux, macOS", "url": PAGE, "codeRepository": REPO,
         "license": "https://opensource.org/licenses/MIT", "description": plain(lead),
         "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}},
        {"@context": "https://schema.org", "@type": "FAQPage",
         "mainEntity": [{"@type": "Question", "name": plain(q),
                         "acceptedAnswer": {"@type": "Answer", "text": text}}
                        for q, _, text in items]},
    ], ensure_ascii=False).replace("</", "<\\/")

    page = open(os.path.join(SITE, "template.html"), encoding="utf-8").read()
    fills = {
        "{{LEAD}}": inline(lead),
        "{{DESCRIPTION}}": html.escape(plain(lead)),
        "{{DEMO}}": html.escape(demo),
        "{{QUICKSTART}}": quick_html,
        "{{FAQ}}": faq_html,
        "{{JSONLD}}": jsonld,
        "{{PAGE}}": PAGE,
        "{{REPO}}": REPO,
    }
    found = set(re.findall(r"\{\{\w+\}\}", page))
    if found != set(fills):
        fail("site/template.html placeholders differ: missing %s, unknown %s"
             % (sorted(set(fills) - found), sorted(found - set(fills))))
    # One pass, so a placeholder written inside README text is never filled.
    page = re.sub(r"\{\{\w+\}\}", lambda m: fills[m.group(0)], page)

    os.makedirs(out, exist_ok=True)
    write(out, "index.html", page)
    for a in ASSETS:
        shutil.copy(os.path.join(ROOT, "docs", "assets", a), os.path.join(out, a))
    write(out, "robots.txt", "User-agent: *\nAllow: /\nSitemap: " + PAGE + "sitemap.xml\n")
    write(out, "sitemap.xml", '<?xml version="1.0" encoding="UTF-8"?>\n'
          '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'
          "<url><loc>" + PAGE + "</loc></url></urlset>\n")
    print("site/build.py: wrote %s (%d FAQ entries)" % (out, len(items)))


if __name__ == "__main__":
    if len(sys.argv) != 2:
        fail("usage: build.py <out dir>")
    build(sys.argv[1])
