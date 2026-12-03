#!/usr/bin/env python3
"""Build relevio's website from the README and site/articles/. Usage:
build.py <out dir>

The README is the only home of the home page's words: the page takes its
opening paragraph, the demo's description, the whole "Quick start" section and
the "FAQ" section, and fills them into site/template.html. Each article lives
in site/articles/<slug>.md, whose front matter is dev.to's, so the same file
is pasted there as a draft pointing back here (canonical_url). Nothing is
copied by hand, so the site cannot drift from its sources. GitHub Pages runs
this on every push to main (.github/workflows/pages.yml).

Only a small Markdown subset is understood: paragraphs, numbered and bulleted
lists (whose items may hold a code block), code blocks, `code`, **bold** and
[links](...), plus ## headings in articles and ### questions in the FAQ.
Anything else stops the build with the file and line that has it, instead of
rendering wrong.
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
STATIC = ["style.css", "site.js"]
ARTICLES = os.path.join(SITE, "articles")
FRONT_KEYS = {"title", "published", "description", "tags", "canonical_url"}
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


def blocks(lines, start, source="README.md", headings=False):
    """Render paragraphs, code blocks, lists and (with `headings`) ## headings;
    `start` is the index of lines[0] in `source`, for error messages. Returns
    (html, the paragraphs as plain text)."""
    out, texts, para, items, i = [], [], [], [], 0
    kind = None  # "ol" or "ul" while a list is open

    def flush():
        if para:
            text = " ".join(para)
            (items[-1] if items else out).append("<p>" + inline(text) + "</p>")
            texts.append(plain(text))
            para.clear()

    def close_list():
        flush()
        if items:
            out.append("<%s>%s</%s>" % (kind, "".join("<li>" + "".join(it) + "</li>" for it in items), kind))
            items.clear()

    while i < len(lines):
        line, n = lines[i], start + i + 1
        stripped = line.strip()
        item = re.match(r"(\d+\.|-) (.*)", line)
        if items and stripped and not line.startswith("  ") and not item:
            close_list()
        if stripped.startswith(FENCE):
            flush()
            end = next((j for j in range(i + 1, len(lines)) if lines[j].strip() == FENCE), None)
            if end is None:
                fail("%s line %d: code block never closed" % (source, n))
            (items[-1] if items else out).append(code_block([x.strip() for x in lines[i + 1:end]]))
            i = end + 1
            continue
        # A list line starts an item only after a blank line or another item:
        # inside a paragraph it is a wrapped sentence ("2026. ...").
        if item and not (para and not items):
            new_kind = "ul" if item.group(1) == "-" else "ol"
            if items and new_kind != kind:
                close_list()
            flush()
            kind = new_kind
            items.append([])
            para.append(item.group(2).strip())
        elif headings and line.startswith("## "):
            close_list()
            out.append('<h2 id="%s">%s</h2>' % (slug(line[3:]), inline(line[3:].strip())))
        elif re.match(r"\s*([*+] |>|\||#)", line):
            fail("%s line %d: unsupported Markdown for the page: %s" % (source, n, stripped))
        elif stripped:
            para.append(stripped)
        else:
            flush()
        i += 1
    close_list()
    return "".join(out), texts


def front_matter(path):
    """(fields, body lines, index of the first body line) of an article."""
    name = os.path.relpath(path, ROOT)
    lines = open(path, encoding="utf-8").read().split("\n")
    if lines[0] != "---" or "---" not in lines[1:]:
        fail(name + ": must start with a '---' front matter block")
    end = lines.index("---", 1)
    fields = {}
    for n, line in enumerate(lines[1:end], 2):
        m = re.match(r"(\w+): (.+)$", line)
        if not m or m.group(1) not in FRONT_KEYS:
            fail("%s line %d: front matter takes only %s" % (name, n, ", ".join(sorted(FRONT_KEYS))))
        fields[m.group(1)] = m.group(2).strip().strip('"')
    missing = FRONT_KEYS - set(fields)
    if missing:
        fail(name + ": front matter misses " + ", ".join(sorted(missing)))
    return fields, lines[end + 1:], end + 1


def fill(template, fills):
    """Fill a template's {{PLACEHOLDERS}} in one pass, so a placeholder written
    inside the source text is never filled; every one must be known."""
    page = open(os.path.join(SITE, template), encoding="utf-8").read()
    found = set(re.findall(r"\{\{\w+\}\}", page))
    if found != set(fills):
        fail("site/%s placeholders differ: missing %s, unknown %s"
             % (template, sorted(set(fills) - found), sorted(found - set(fills))))
    return re.sub(r"\{\{\w+\}\}", lambda m: fills[m.group(0)], page)


def nav(prefix):
    """The top menu; `prefix` leads from the page back to the home page."""
    links = [("relevio", "", "home"), ("Install", "#install", ""), ("FAQ", "#faq", ""),
             ("Articles", "#articles", "")]
    return ('<nav class="top">' + "".join(
        '<a%s href="%s">%s</a>' % (' class="%s"' % c if c else "", (prefix + h) or "./", t)
        for t, h, c in links) + '<a href="' + REPO + '">GitHub</a></nav>')


def articles():
    """(slug, fields, body html) of every site/articles/*.md, by file name."""
    out = []
    for f in sorted(os.listdir(ARTICLES)):
        if not f.endswith(".md"):
            continue
        path = os.path.join(ARTICLES, f)
        name = os.path.relpath(path, ROOT)
        fields, body, start = front_matter(path)
        slug_ = f[:-3]
        if not re.match(r"^[a-z0-9]+(-[a-z0-9]+)*$", slug_):
            fail(name + ": the file name must be lowercase words joined by '-'")
        want = PAGE + "articles/" + slug_ + "/"
        if fields["canonical_url"] != want:
            fail("%s: canonical_url must be %s" % (name, want))
        if any(line.startswith("# ") for line in body):
            fail(name + ": the title comes from the front matter; the body has no '# ' heading")
        body_html, texts = blocks(body, start, name, headings=True)
        if not texts:
            fail(name + ": the article has no text")
        out.append((slug_, fields, body_html))
    if not out:
        fail("site/articles/ has no articles")
    return out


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

    posts = articles()
    page = fill("template.html", {
        "{{LEAD}}": inline(lead),
        "{{DESCRIPTION}}": html.escape(plain(lead)),
        "{{DEMO}}": html.escape(demo),
        "{{QUICKSTART}}": quick_html,
        "{{FAQ}}": faq_html,
        "{{ARTICLES}}": "".join(
            '<li><a href="articles/%s/">%s</a><p>%s</p></li>'
            % (s_, html.escape(f["title"]), html.escape(f["description"])) for s_, f, _ in posts),
        "{{NAV}}": nav(""),
        "{{JSONLD}}": jsonld,
        "{{PAGE}}": PAGE,
        "{{REPO}}": REPO,
    })

    os.makedirs(out, exist_ok=True)
    write(out, "index.html", page)
    for s_, f, body_html in posts:
        url = f["canonical_url"]
        os.makedirs(os.path.join(out, "articles", s_), exist_ok=True)
        write(out, os.path.join("articles", s_, "index.html"), fill("article.html", {
            "{{TITLE}}": html.escape(f["title"]),
            "{{DESCRIPTION}}": html.escape(f["description"]),
            "{{CANONICAL}}": url,
            "{{BODY}}": body_html,
            "{{NAV}}": nav("../../"),
            "{{JSONLD}}": json.dumps(
                {"@context": "https://schema.org", "@type": "TechArticle",
                 "headline": f["title"], "description": f["description"], "url": url,
                 "author": {"@type": "Person", "name": OWNER, "url": "https://github.com/" + OWNER},
                 "about": {"@type": "SoftwareApplication", "name": "relevio", "url": PAGE}},
                ensure_ascii=False).replace("</", "<\\/"),
            "{{PAGE}}": PAGE,
            "{{REPO}}": REPO,
        }))
    for a in ASSETS:
        shutil.copy(os.path.join(ROOT, "docs", "assets", a), os.path.join(out, a))
    for a in STATIC:
        shutil.copy(os.path.join(SITE, a), os.path.join(out, a))
    urls = [PAGE] + [f["canonical_url"] for _, f, _ in posts]
    write(out, "robots.txt", "User-agent: *\nAllow: /\nSitemap: " + PAGE + "sitemap.xml\n")
    write(out, "sitemap.xml", '<?xml version="1.0" encoding="UTF-8"?>\n'
          '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'
          + "".join("<url><loc>" + u + "</loc></url>" for u in urls) + "</urlset>\n")
    print("site/build.py: wrote %s (%d FAQ entries, %d articles)" % (out, len(items), len(posts)))


if __name__ == "__main__":
    if len(sys.argv) != 2:
        fail("usage: build.py <out dir>")
    build(sys.argv[1])
