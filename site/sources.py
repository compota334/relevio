"""Reads and checks what the pages are made of: the README, the FAQ and the
articles, in every language, and the dates that git has for them."""
import datetime
import posixpath
import re
import subprocess

import translations
from config import GROUPS, LANGS, PAGE, REPO, ROOT, address, fail, home_of, localized
from render import LINK, Markdown

FRONT_KEYS = {"title", "published", "description", "tags", "canonical_url"}
# The sections of the README that the home page shows, by their key in site/i18n.json.
PARTS = ["why", "get", "shared", "quick", "changes", "compare"]


def web(url, lang):
    """The full address of a link in the README or the FAQ, whose links are
    relative to the repo: the site's own pages in this language, else GitHub."""
    path, _, anchor = url.partition("#")
    if path == translations.file_of("faq", lang):
        return address(lang) + "#" + (anchor or "faq")
    if url.startswith(("http://", "https://")):
        return localized(url, lang)
    return REPO + url if url.startswith("#") else REPO + "/blob/main/" + url


def renderer(lang, root):
    """Markdown for a page from which `root` leads back to the root of the site.
    Links between pages are relative, so that a copy of the site works anywhere."""
    def link(url):
        full = web(url, lang)
        return (root + full[len(PAGE):] or "./") if full.startswith(PAGE) else full
    return Markdown(lang, link)


def section(lines, heading, source, first=0):
    """The lines under a '## heading' up to the next '## ', and the number of
    lines of the file before them; `first` is how many come before lines[0]."""
    try:
        start = lines.index("## " + heading) + 1
    except ValueError:
        fail(source + " has no '## " + heading + "' section")
    end = next((i for i in range(start, len(lines)) if lines[i].startswith("## ")), len(lines))
    return lines[start:end], start + first


def from_root(line, path):
    """Links of a document are relative to it; from here on, to the repo."""
    def target(m):
        url = m.group(2)
        if url.startswith(("http://", "https://")) or url.startswith("#") and path == "README.md":
            return m.group(0)
        if url.startswith("#"):
            url = posixpath.basename(path) + url
        return "[%s](%s)" % (m.group(1), posixpath.normpath(posixpath.join(posixpath.dirname(path), url)))
    return re.sub(LINK, target, line)


def document(kind, lang):
    """(path, lines, number of lines before them) of a document without its
    stamp, the links of README and faq relative to the repo."""
    path, text = translations.file_of(kind, lang), translations.text_of(kind, lang)
    lines = text.split("\n")
    if kind in translations.DOCS:
        lines = [from_root(line, path) for line in lines]
    return path, lines, int(translations.read(path) != text)


def faq(lang, md):
    """(question, answer html, answer text, answer Markdown) for each '### ' of the FAQ."""
    path, lines, first = document("faq", lang)
    body, start = section(lines, LANGS[lang]["faq"], path, first)
    heads = [i for i, line in enumerate(body) if line.startswith("### ")]
    if not heads:
        fail(path + " has no '### ' questions")
    if any(x.strip() for x in body[:heads[0]]):
        fail("%s line %d: FAQ text before the first question" % (path, start + 1))
    items = []
    for a, b in zip(heads, heads[1:] + [len(body)]):
        q = body[a][4:].strip()
        answer, texts, _ = md.blocks(body[a + 1:b], start + a + 1, path)
        if not texts:
            fail(path + " question has no answer: " + q)
        items.append((q, answer, " ".join(texts), "\n".join(body[a + 1:b]).strip()))
    return items


def read_home(lang):
    """What the home page of a language takes from its README and its FAQ."""
    words = LANGS[lang]
    md = renderer(lang, "../" * home_of(lang).count("/"))
    path, lines, first = document("README", lang)
    if translations.text_of("README", lang).split("\n")[0] != translations.heading(lang):
        fail(path + " does not start with " + translations.heading(lang))
    lead = " ".join(x.strip() for x in lines[2:lines.index("", 2)])
    demo = next((m.group(1) for x in lines for m in [re.match(r"!\[([^\]]+)\]\(docs/assets/demo\.gif\)$", x)] if m), None)
    if not demo:
        fail(path + " has no ![description](docs/assets/demo.gif) line")
    # The sections as Markdown, also those that only agents get, and as HTML.
    text, page = {}, {}
    for name in PARTS + ["works", "not_for"]:
        body, start = section(lines, words[name], path, first)
        text[name] = "\n".join(body).strip()
        if name in PARTS:
            page[name] = md.blocks(body, start, path)[0]
    commands = [c.strip() for c in re.findall(r"^\s*(/plugin .*)$", text["quick"], re.M)]
    if not commands:
        fail("%s has no /plugin commands under '%s'" % (path, words["quick"]))
    return {"lines": lines, "lead": lead, "demo": demo, "text": text, "page": page, "commands": commands,
            "faq": faq(lang, md), "md": md}


def front_matter(lines, name, first):
    """(fields, body lines, number of lines of the file before them) of an article."""
    if lines[0] != "---" or "---" not in lines[1:]:
        fail(name + ": must start with a '---' front matter block")
    end = lines.index("---", 1)
    fields = {}
    for n, line in enumerate(lines[1:end], first + 2):
        m = re.match(r"(\w+): (.+)$", line)
        if not m or m.group(1) not in FRONT_KEYS:
            fail("%s line %d: front matter takes only %s" % (name, n, ", ".join(sorted(FRONT_KEYS))))
        fields[m.group(1)] = m.group(2).strip().strip('"')
    missing = FRONT_KEYS - set(fields)
    if missing:
        fail(name + ": front matter misses " + ", ".join(sorted(missing)))
    return fields, lines[end + 1:], first + end + 1


def read_article(slug, lang, slugs, commands):
    """An article as its front matter plus its text. `slugs` are the articles
    of this language and `commands` the README's install commands: an article
    that shows them must show them as the README does."""
    name, lines, first = document(slug, lang)
    if not re.match(r"^[a-z0-9]+(-[a-z0-9]+)*$", slug):
        fail(name + ": the file name must be lowercase words joined by '-'")
    fields, body, start = front_matter(lines, name, first)
    path = "articles/%s/" % slug
    if fields["canonical_url"] != address(lang, path):
        fail("%s: canonical_url must be %s" % (name, address(lang, path)))
    if any(line.startswith("# ") for line in translations.prose("\n".join(body)).split("\n")):
        fail(name + ": the title comes from the front matter; the body has no '# ' heading")
    full = "\n".join(body)
    own = [address(lang), address(lang, "articles/")] + [address(lang, "articles/%s/" % s) for s in slugs]
    for _, target in re.findall(LINK, translations.prose(full)):
        if not target.startswith("https://"):
            fail("%s: link %s must be a full https:// address (the dev.to copy needs it)" % (name, target))
        if target.startswith(PAGE) and target.split("#")[0] not in own:
            fail("%s: link %s points at a page this site does not have" % (name, target))
    for cmd in re.findall(r"^\s*(/plugin .*)$", full, re.M):
        if cmd.strip() not in commands:
            fail("%s: '%s' is not one of the README's install commands" % (name, cmd.strip()))
    page, texts, heads = renderer(lang, "../" * (home_of(lang) + path).count("/")).blocks(body, start, name, headings=True)
    if not texts:
        fail(name + ": the article has no text")
    return dict(fields, slug=slug, path=path, url=address(lang, path), file=name, body=page, heads=heads, markdown=full.strip())


def check_groups(slugs):
    listed = [s for group in GROUPS.values() for s in group]
    for s in slugs:
        if listed.count(s) != 1:
            fail("site/config.py: GROUPS must have %s once, and has it %d times" % (s, listed.count(s)))
    for s in listed:
        if s not in slugs:
            fail("site/config.py: GROUPS has %s, which is not an article" % s)


def check_guides(home, posts):
    """The README lists every article under ## Guides (GitHub ranks the README
    well): exactly the articles that exist."""
    guides, start = section(home["lines"], "Guides", "README.md")
    listed = re.findall(LINK, "\n".join(guides))
    for a in posts:
        if (a["title"], a["url"]) not in listed:
            fail("README.md ## Guides (line %d) does not list [%s](%s)" % (start, a["title"], a["url"]))
    for _, url in listed:
        if url.startswith(PAGE + "articles/") and url not in [a["url"] for a in posts]:
            fail("README.md ## Guides links to %s, which is not an article" % url)


def git(*args):
    r = subprocess.run(["git", "-C", ROOT, "-c", "core.quotePath=false"] + list(args), capture_output=True,
                       text=True, encoding="utf-8")
    if r.returncode != 0:
        fail("git %s failed: %s" % (" ".join(args), r.stderr.strip()))
    return r.stdout


_history = {}


def history():
    """{file: its days in git} of everything the site is made of, read at once:
    asking git about each of a hundred files is slow. Renames are not followed:
    a renamed article is a new page."""
    if not _history:
        if git("rev-parse", "--is-shallow-repository").strip() == "true":
            fail("article dates need the full git history: check out with fetch-depth: 0")
        what = ["--", "README.md", "docs", "site"]
        day = None
        for line in git("log", "--format=%x00%cs", "--name-only", *what).split("\n"):
            if line.startswith("\0"):
                day = line[1:]
            elif line:
                _history.setdefault(line, set()).add(day)
        # What is not committed yet counts as changed today.
        for line in git("status", "--porcelain", "--untracked-files=all", *what).split("\n"):
            if line:
                _history.setdefault(line[3:].split(" -> ")[-1].strip('"'), set()).add(datetime.date.today().isoformat())
    return _history


def dates(*paths):
    """(first published, last updated) of a set of files."""
    days = set()
    for path in paths:
        if path not in history():
            fail(path + " is not in git's history, and git does not see it as new: is it ignored?")
        days |= history()[path]
    return min(days), max(days)
