#!/usr/bin/env python3
"""Build relevio's website from the README and site/articles/. Usage:
build.py <out dir>

The README and docs/faq.md are the only home of the home page's words: the page
takes the README's opening paragraph, the demo's description and the
sections "Why", "Quick start" and "What you get", and the questions of docs/faq.md, and fills them into
site/template.html. Each article lives
in site/articles/<slug>.md, whose front matter is dev.to's, so the same file
is pasted there as a draft pointing back here (canonical_url). The home
page's words cannot drift from them; an article's install commands are
checked against the README's Quick start, and its links to this site against
the pages that exist. The `published` field is dev.to's (draft or not): on
this site every article is published. GitHub Pages runs
this on every push to main (.github/workflows/pages.yml).

Only a small Markdown subset is understood: paragraphs, numbered and bulleted
lists (whose items may hold a code block), code blocks, `code`, **bold** and
[links](...), plus ## headings in articles and ### questions in the FAQ.
Anything else stops the build with the file and line that has it, instead of
rendering wrong.
"""
import datetime
import html
import json
import os
import posixpath
import re
import shutil
import subprocess
import sys
import textwrap

SITE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(SITE)
REPO = json.load(open(os.path.join(ROOT, ".claude-plugin", "plugin.json"), encoding="utf-8"))["repository"]
OWNER, NAME = REPO.rstrip("/").split("/")[-2:]
HOST = OWNER + ".github.io"
PAGE = "https://%s/%s/" % (HOST, NAME)
ASSETS = ["demo.mp4", "social-preview.png"]
STATIC = ["site.js"]
# IndexNow key: public by design (published as <key>.txt), it only proves that
# requests about pages under this site come from its owner.
INDEXNOW_KEY = "0d35ba040bb047c90d56e729e3c4a020"
# Google Search Console ownership proof (HTML file method): public by design,
# Google fetches <token>.html and expects exactly this one line.
GOOGLE_VERIFICATION = "googleea67934c584612ce"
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


def jsonld(obj):
    """Structured data for a <script> block: "</" escaped, so no text inside
    it can close the tag."""
    return json.dumps(obj, ensure_ascii=False).replace("</", "<\\/")


def section(lines, heading, source="README.md"):
    """The lines under a '## heading' up to the next '## ', and the index of
    the first one."""
    try:
        start = lines.index("## " + heading) + 1
    except ValueError:
        fail(source + " has no '## " + heading + "' section")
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
            if lines[i - 1].strip():
                fail("%s line %d: indent the continuation of a list item, or leave a blank line before"
                     " a new paragraph" % (source, n))
            close_list()
        if stripped.startswith(FENCE):
            flush()
            end = next((j for j in range(i + 1, len(lines)) if lines[j].strip() == FENCE), None)
            if end is None:
                fail("%s line %d: code block never closed" % (source, n))
            code = textwrap.dedent("\n".join(lines[i + 1:end])).split("\n")
            (items[-1] if items else out).append(code_block(code))
            i = end + 1
            continue
        # A list line starts an item only after a blank line or another item:
        # inside a paragraph it is a wrapped sentence ("2026. ...").
        if item and (items or not para):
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
        elif re.match(r"\s*([*+] |>|\||#)", line) or "![" in line:
            fail("%s line %d: unsupported Markdown for the page: %s" % (source, n, stripped))
        elif stripped:
            para.append(stripped)
        else:
            flush()
        i += 1
    close_list()
    return "".join(out), texts


def front_matter(path, name):
    """(fields, body lines, index of the first body line) of an article."""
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


NAV_ANCHORS = [("Install", "install"), ("FAQ", "faq"), ("Articles", "articles")]


def nav(root):
    """The top menu; `root` leads from the page back to the home page."""
    return ('<nav class="top"><a class="home" href="%s">relevio</a>' % (root or "./")
            + "".join('<a href="%s#%s">%s</a>' % (root, a, t) for t, a in NAV_ANCHORS)
            + '<a href="%s">GitHub</a></nav>' % REPO)


def page(template, root, title, description, url, og_type, data, fills):
    """A whole page: the shared head and foot (site/head.html, site/foot.html,
    with the stylesheet inlined) around `template` filled with `fills`."""
    style = open(os.path.join(SITE, "style.css"), encoding="utf-8").read()
    common = {"{{ROOT}}": root, "{{REPO}}": REPO}
    return fill(template, dict(fills, **{
        "{{HEAD}}": fill("head.html", {
            "{{TITLE}}": html.escape(title), "{{DESCRIPTION}}": html.escape(description),
            "{{CANONICAL}}": url, "{{OGTYPE}}": og_type, "{{PAGE}}": PAGE,
            "{{JSONLD}}": jsonld(data), "{{STYLE}}": style}),
        "{{NAV}}": nav(root),
        "{{FOOT}}": fill("foot.html", common),
    }))


def articles(commands):
    """Every site/articles/*.md, by file name, as its front matter fields plus
    "slug" and "body" (html). `commands` are the README's install commands: an
    article that shows them must show them as the README does."""
    out, names = [], sorted(f[:-3] for f in os.listdir(ARTICLES) if f.endswith(".md"))
    own = [PAGE] + [PAGE + "articles/" + n + "/" for n in names]
    for slug_ in names:
        path = os.path.join(ARTICLES, slug_ + ".md")
        name = os.path.relpath(path, ROOT)
        fields, body, start = front_matter(path, name)
        if not re.match(r"^[a-z0-9]+(-[a-z0-9]+)*$", slug_):
            fail(name + ": the file name must be lowercase words joined by '-'")
        if fields["canonical_url"] != own[names.index(slug_) + 1]:
            fail("%s: canonical_url must be %s" % (name, own[names.index(slug_) + 1]))
        if any(line.startswith("# ") for line in body):
            fail(name + ": the title comes from the front matter; the body has no '# ' heading")
        full = "\n".join(body)
        prose = re.sub(r"^\s*```.*?^\s*```\s*$", "", full, flags=re.S | re.M)
        for url in re.findall(LINK, prose):
            target = url[1]
            if not target.startswith("https://"):
                fail("%s: link %s must be a full https:// address (the dev.to copy needs it)" % (name, target))
            if target.startswith(PAGE) and target.split("#")[0] not in own:
                fail("%s: link %s points at a page this site does not have" % (name, target))
        for cmd in re.findall(r"^\s*(/plugin .*)$", full, re.M):
            if cmd.strip() not in commands:
                fail("%s: '%s' is not one of the README's install commands" % (name, cmd.strip()))
        body_html, texts = blocks(body, start, name, headings=True)
        if not texts:
            fail(name + ": the article has no text")
        out.append(dict(fields, slug=slug_, body=body_html, markdown=full.strip(), path=path))
    if not out:
        fail("site/articles/ has no articles")
    return out


def from_docs(line):
    """Links of a file in docs/ are relative to it; from here on, to the repo."""
    def target(m):
        url = m.group(2)
        if url.startswith(("http://", "https://")):
            return m.group(0)
        if url.startswith("#"):
            url = "faq.md" + url
        return "[%s](%s)" % (m.group(1), posixpath.normpath("docs/" + url))
    return re.sub(LINK, target, line)


def faq():
    """(question, answer html, answer text) for each '### ' of docs/faq.md."""
    lines = open(os.path.join(ROOT, "docs", "faq.md"), encoding="utf-8").read().split("\n")
    body, start = section(lines, "FAQ", "docs/faq.md")
    body = [from_docs(line) for line in body]
    heads = [i for i, line in enumerate(body) if line.startswith("### ")]
    if not heads:
        fail("docs/faq.md has no '### ' questions")
    if any(x.strip() for x in body[:heads[0]]):
        fail("docs/faq.md line %d: FAQ text before the first question" % (start + 1))
    items = []
    for a, b in zip(heads, heads[1:] + [len(body)]):
        q = body[a][4:].strip()
        answer, texts = blocks(body[a + 1:b], start + a + 1, "docs/faq.md")
        if not texts:
            fail("docs/faq.md question has no answer: " + q)
        items.append((q, answer, " ".join(texts), "\n".join(body[a + 1:b]).strip()))
    return items


def demote(md):
    """Move ## headings down a level, outside code blocks only."""
    out, fence = [], False
    for line in md.split("\n"):
        if line.strip().startswith(FENCE):
            fence = not fence
        out.append("#" + line if not fence and line.startswith("## ") else line)
    return "\n".join(out)


def llms(lead, commands, items, posts):
    """llms.txt (llmstxt.org): a map of the site for AI agents, and
    llms-full.txt with the full Markdown of the FAQ and the articles, so an
    agent that lands here can answer from it without parsing HTML."""
    short = "\n\n".join([
        "# relevio",
        "> " + plain(lead),
        "Install it from inside Claude Code:\n\n```\n%s\n```" % "\n".join(commands),
        "The next steps are in the [Quick start](%s#install)." % PAGE,
        "## FAQ\n\n" + "\n".join("- [%s](%s#%s)" % (plain(q), PAGE, slug(q)) for q, *_ in items),
        "## Articles\n\n" + "\n".join(
            "- [%s](%s): %s" % (a["title"], a["canonical_url"], a["description"]) for a in posts),
        "## Source\n\n- [GitHub repository](%s)\n"
        "- [Full text of this site for language models](%sllms-full.txt)" % (REPO, PAGE),
    ]) + "\n"
    # Each source sits under its own ## title; an article's own ## headings
    # move down a level so the outline stays unambiguous.
    absolute = lambda md: re.sub(LINK, lambda m: "[%s](%s)" % (m.group(1), link_target(m.group(2))), md)
    full = short + "".join("\n## %s\n\n%s\n" % (plain(q), absolute(md)) for q, _, _, md in items) + "".join(
        "\n## %s\n\n%s\n\n%s\n" % (a["title"], a["canonical_url"], demote(a["markdown"]))
        for a in posts)
    return short, full


def git(*args):
    r = subprocess.run(["git", "-C", ROOT] + list(args), capture_output=True, text=True)
    if r.returncode != 0:
        fail("git %s failed: %s" % (" ".join(args), r.stderr.strip()))
    return r.stdout.strip()


def dates(*paths):
    """(first published, last updated) of a set of files, from git: when the
    oldest was added and when any last changed. A file git has not seen yet,
    or one with uncommitted changes, counts as changed today. Needs the full
    history (checked once per build in build())."""
    days = git("log", "--format=%cs", "--", *paths).split()
    if not days or git("status", "--porcelain", "--", *paths):
        days = [datetime.date.today().isoformat()] + days
    return min(days), max(days)


def write(out, name, text):
    with open(os.path.join(out, name), "w", encoding="utf-8") as f:
        f.write(text)


def build(out, indexnow=None):
    lines = open(os.path.join(ROOT, "README.md"), encoding="utf-8").read().split("\n")
    if lines[0] != "# relevio":
        fail("README.md does not start with '# relevio'")
    lead = " ".join(x.strip() for x in lines[2:lines.index("", 2)])
    demo = next((m.group(1) for x in lines for m in [re.match(r"!\[([^\]]+)\]\(docs/assets/demo\.gif\)$", x)] if m), None)
    if not demo:
        fail("README.md has no ![description](docs/assets/demo.gif) line")
    quick, qstart = section(lines, "Quick start")
    quick_html, _ = blocks(quick, qstart)
    why_html, _ = blocks(*section(lines, "Why"))
    get_html, _ = blocks(*section(lines, "What you get"))
    items = faq()

    faq_html = "\n".join(
        '<section class="q" id="{id}"><h3><a href="#{id}">{q}</a></h3>{a}</section>'
        .format(id=slug(q), q=inline(q), a=answer) for q, answer, _, _ in items)
    commands = [c.strip() for c in re.findall(r"^\s*(/plugin .*)$", "\n".join(quick), re.M)]
    posts = articles(commands)
    # The README lists every article under ## Guides (GitHub ranks the README
    # well); the list must name exactly the articles that exist.
    guides, gstart = section(lines, "Guides")
    listed = {m[1] for m in re.findall(LINK, "\n".join(guides)) if m[1].startswith(PAGE + "articles/")}
    have = {a["canonical_url"] for a in posts}
    for a in posts:
        if "[%s](%s)" % (a["title"], a["canonical_url"]) not in "\n".join(guides):
            fail("README.md ## Guides (line %d) does not list [%s](%s)" % (gstart, a["title"], a["canonical_url"]))
    for url in sorted(listed - have):
        fail("README.md ## Guides links to %s, which is not an article" % url)
    if git("rev-parse", "--is-shallow-repository") == "true":
        fail("article dates need the full git history: check out with fetch-depth: 0")
    for a in posts:
        # Renames are not followed: a renamed article is a new page.
        a["published"], a["updated"] = dates(a["path"])
    posts.sort(key=lambda a: a["updated"], reverse=True)
    home = page("template.html", "", "relevio: shared memory for Claude Code sessions and teams of agents",
                plain(lead), PAGE, "website", [
        {"@context": "https://schema.org", "@type": "SoftwareApplication",
         "name": "relevio", "applicationCategory": "DeveloperApplication",
         "operatingSystem": "Linux, macOS, Windows", "url": PAGE, "codeRepository": REPO,
         "license": "https://opensource.org/licenses/MIT", "description": plain(lead),
         "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}},
        {"@context": "https://schema.org", "@type": "FAQPage",
         "mainEntity": [{"@type": "Question", "name": plain(q),
                         "acceptedAnswer": {"@type": "Answer", "text": text}}
                        for q, _, text, _ in items]},
    ], {
        "{{LEAD}}": inline(lead),
        "{{REPO}}": REPO,
        "{{DEMO}}": html.escape(demo),
        "{{WHY}}": why_html,
        "{{QUICKSTART}}": quick_html,
        "{{GET}}": get_html,
        "{{FAQ}}": faq_html,
        "{{ARTICLES}}": "".join(
            '<li><a href="articles/%s/">%s</a><p>%s</p></li>'
            % (a["slug"], html.escape(a["title"]), html.escape(a["description"]))
            for a in posts),
    })
    missing = [a for _, a in NAV_ANCHORS if 'id="%s"' % a not in home]
    if missing:
        fail("the menu links to #%s, which the home page does not have" % ", #".join(missing))

    os.makedirs(out, exist_ok=True)
    write(out, "index.html", home)
    for a in posts:
        os.makedirs(os.path.join(out, "articles", a["slug"]), exist_ok=True)
        write(out, os.path.join("articles", a["slug"], "index.html"), page(
            "article.html", "../../", a["title"], a["description"], a["canonical_url"], "article",
            {"@context": "https://schema.org", "@type": "TechArticle",
             "headline": a["title"], "description": a["description"], "url": a["canonical_url"],
             "datePublished": a["published"], "dateModified": a["updated"],
             "author": {"@type": "Person", "name": OWNER, "url": "https://github.com/" + OWNER},
             "about": {"@type": "SoftwareApplication", "name": "relevio", "url": PAGE}},
            {"{{TITLE}}": html.escape(a["title"]), "{{DESCRIPTION}}": html.escape(a["description"]),
             "{{BODY}}": a["body"], "{{PUBLISHED}}": a["published"], "{{UPDATED}}": a["updated"],
             "{{RELATED}}": "".join('<li><a href="../%s/">%s</a></li>' % (o["slug"], html.escape(o["title"]))
                                    for o in posts if o is not a)}))
    short, full = llms(lead, commands, items, posts)
    write(out, "llms.txt", short)
    write(out, "llms-full.txt", full)
    write(out, INDEXNOW_KEY + ".txt", INDEXNOW_KEY)
    write(out, GOOGLE_VERIFICATION + ".html", "google-site-verification: %s.html" % GOOGLE_VERIFICATION)
    for src, names in ((os.path.join(ROOT, "docs", "assets"), ASSETS), (SITE, STATIC)):
        for n in names:
            shutil.copy(os.path.join(src, n), os.path.join(out, n))
    # The home page is built from the README and its template, and lists the articles.
    home_updated = max([dates("README.md", "docs/faq.md", "site/template.html", "site/style.css")[1]] + [a["updated"] for a in posts])
    pages = [(PAGE, home_updated)] + [
        (a["canonical_url"], a["updated"]) for a in posts]
    urls = [u for u, _ in pages]
    write(out, "robots.txt", "User-agent: *\nAllow: /\nSitemap: " + PAGE + "sitemap.xml\n")
    write(out, "sitemap.xml", '<?xml version="1.0" encoding="UTF-8"?>\n'
          '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'
          + "".join("<url><loc>%s</loc><lastmod>%s</lastmod></url>" % p for p in pages)
          + "</urlset>\n")
    print("site/build.py: wrote %s (%d FAQ entries, %d articles)" % (out, len(items), len(posts)))
    if indexnow:
        with open(indexnow, "w", encoding="utf-8") as f:
            json.dump({"host": HOST, "key": INDEXNOW_KEY, "keyLocation": PAGE + INDEXNOW_KEY + ".txt",
                       "urlList": urls}, f)


if __name__ == "__main__":
    import argparse
    args = argparse.ArgumentParser(description="Build relevio's website.")
    args.add_argument("out", help="output directory")
    args.add_argument("--indexnow", metavar="FILE",
                      help="also write the IndexNow request for every page (the Pages workflow sends it)")
    a = args.parse_args()
    build(a.out, a.indexnow)
