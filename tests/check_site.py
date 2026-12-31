#!/usr/bin/env python3
"""Check the website that site/build.py wrote. Usage:
check_site.py <repo root> <site> <indexnow.json>

Reads the pages as a browser, a search engine and an AI agent would, and
compares them with the documents of the repo, not with the builder. Prints one
line per topic, "<topic>: ok" or "<topic>: <what is wrong>":

  pages      every page is there in every language, and says so
  selector   the language menu goes to the same page in the other language
  links      every link leads to a page and a heading that exist, in the same
             language, and nothing is loaded from another site
  words      what surrounds the text is in the language of the page
  search     titles, hreflang, Open Graph, structured data, sitemap, IndexNow
  agents     llms.txt, llms-full.txt and the Markdown of each page
  lost       404.html
"""
import collections
import html.parser
import json
import os
import re
import sys
from urllib.parse import unquote, urljoin

REPO, SITE, INDEXNOW = sys.argv[1:4]
BASE = "https://compota334.github.io/relevio/"
TOPICS = ("pages", "selector", "links", "words", "search", "agents", "lost")
bad = {t: [] for t in TOPICS}


def read(*path):
    with open(os.path.join(*path), encoding="utf-8") as f:
        return f.read()


LANGS = json.loads(read(REPO, "site", "i18n.json"))
SLUGS = sorted(f[:-3] for f in os.listdir(os.path.join(REPO, "site", "articles")) if f.endswith(".md"))
PATHS = ["", "articles/"] + ["articles/%s/" % s for s in SLUGS]
# A list and not os.path.exists: macOS and Windows do not tell pt-BR from pt-br, and the site's server does.
FILES = {os.path.relpath(os.path.join(d, f), SITE).replace(os.sep, "/") for d, _, fs in os.walk(SITE) for f in fs}


def home(lang):
    return "" if lang == "en" else lang.lower() + "/"


def source(slug, lang):
    """An article, without the first line that says what it was translated from."""
    return re.sub(r"\A<!--.*-->\n", "", read(REPO, "site", "articles", *([] if lang == "en" else [lang]), slug + ".md"))


def title(slug, lang):
    return re.search(r'(?m)^title: "?(.*?)"?$', source(slug, lang)).group(1)


def questions(lang):
    return re.findall(r"(?m)^### (.*)$", read(REPO, "docs", "faq.md") if lang == "en" else read(REPO, "docs", "i18n", "faq.%s.md" % lang))


class Page(html.parser.HTMLParser):
    """What the checks need of a page."""

    def __init__(self, text):
        super().__init__()
        self.lang, self.ids, self.links, self.menu, self.loaded = None, [], [], [], []
        self.meta, self.rel, self.data, self.h1, self.title = collections.defaultdict(list), [], [], [], ""
        self.labels, self.open, self.text = set(), [], []
        self.feed(text)

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag not in ("meta", "link", "br", "img", "path", "hr"):
            self.open.append((tag, a.get("class", ""), a.get("type", "")))
        if tag == "html": self.lang = a.get("lang")
        if "id" in a: self.ids.append(a["id"])
        if "aria-label" in a: self.labels.add(a["aria-label"])
        if tag == "a": (self.menu if any(c == "langs" for _, c, _ in self.open) else self.links).append((a["href"], a.get("lang")))
        if "src" in a: self.loaded.append(a["src"])
        if tag == "meta": self.meta[a.get("name") or a.get("property")].append(a.get("content"))
        if tag == "link":
            self.rel.append(a)
            if a["rel"] in ("icon", "stylesheet", "preload"): self.loaded.append(a["href"])
        if tag == "h1": self.h1.append("")
        if tag == "time": self.text.append(a["datetime"])

    def handle_endtag(self, tag):
        while self.open and self.open.pop()[0] != tag:
            pass

    def handle_data(self, data):
        tag, _, kind = self.open[-1] if self.open else ("", "", "")
        if kind == "application/ld+json": self.data = json.loads(data)
        elif tag == "title": self.title += data
        elif tag not in ("style", "script"):
            self.text.append(data)
            if any(t == "h1" for t, _, _ in self.open): self.h1[-1] += data


pages = {}
for lang in LANGS:
    for path in PATHS:
        name = home(lang) + path
        if name + "index.html" in FILES:
            pages[name] = (lang, path, Page(read(SITE, name, "index.html")))
        else:
            bad["pages"].append("no page %s" % (name or "/"))
for name in sorted(FILES):
    if name.endswith("index.html") and name[:-len("index.html")] not in pages:
        bad["pages"].append("a page that should not be there: " + name)

seen = {}
for name, (lang, path, page) in pages.items():
    here, ui = BASE + name, LANGS[lang]
    slug = path.split("/")[1] if path.count("/") == 2 else ""
    say = lambda topic, what: bad[topic].append("%s: %s" % (name or "/", what))

    if page.lang != lang: say("pages", "lang is %s" % page.lang)
    want = title(slug, lang) if slug else ui["articles_title"] if path else ui["headline"]
    if page.h1 != [want]: say("pages", "h1 is %s" % page.h1)
    if len(page.ids) != len(set(page.ids)): say("pages", "an id is used twice")

    if [(urljoin(here, h), l) for h, l in page.menu] != [(BASE + home(one) + path, one) for one in LANGS]:
        say("selector", "it goes to %s" % [h for h, _ in page.menu])

    for href in [h for h, _ in page.links] + page.loaded:
        url, _, anchor = urljoin(here, href).partition("#")
        if not url.startswith(BASE):
            if href in page.loaded: say("links", "loads %s from another site" % href)
            continue
        file = url[len(BASE):]
        if file in pages:
            if pages[file][0] != lang: say("links", "%s is in another language" % href)
            if anchor and unquote(anchor) not in pages[file][2].ids: say("links", "%s: no such heading" % href)
        elif file not in FILES: say("links", "%s does not exist" % href)

    text = " ".join(" ".join(page.text).split())
    keys = ["skip", "language", "get", "install", "faq", "articles", "foot", "foot_link", "markdown"]
    keys += ["kicker", "articles_intro", "all_articles"] if not path else ["about"]
    if slug:
        keys += ["related", "all_articles"] + ["toc"] * (len(re.findall("(?m)^## ", re.sub(r"(?ms)^```.*?^```", "", source(slug, lang)))) >= 4)
    for key in keys:
        if ui[key] not in text: say("words", "does not say %s" % ui[key])
    for key in ["menu"] + ["crumbs"] * bool(path):
        if ui[key] not in page.labels: say("words", "no label %s" % ui[key])
    if 'data-copied="%s" data-failed="%s">%s</button>' % (ui["copied"], ui["copy_failed"], ui["copy"]) not in read(SITE, name, "index.html") and (slug or not path):
        say("words", "the copy button is not in the language")

    m = {k: v[0] for k, v in page.meta.items()}
    for what, value in (("title", page.title), ("description", m.get("description"))):
        if not value or seen.setdefault((what, value), name) != name: say("search", "%s missing or repeated" % what)
    if [r["href"] for r in page.rel if r["rel"] == "canonical"] != [here]: say("search", "canonical")
    alternates = [(one, BASE + home(one) + path) for one in LANGS] + [("x-default", BASE + path)]
    if [(r["hreflang"], r["href"]) for r in page.rel if "hreflang" in r] != alternates: say("search", "hreflang")
    if (m.get("og:url"), m.get("og:title"), m.get("og:locale"), m.get("twitter:card")) != (here, page.title, ui["locale"], "summary_large_image"):
        say("search", "Open Graph")
    if sorted(page.meta["og:locale:alternate"]) != sorted(LANGS[one]["locale"] for one in LANGS if one != lang): say("search", "og:locale:alternate")
    data = {d["@type"]: d for d in page.data}
    types = {"TechArticle", "BreadcrumbList"} if slug else {"CollectionPage", "BreadcrumbList"} if path else {"SoftwareApplication", "FAQPage"}
    if set(data) != types: say("search", "structured data %s" % sorted(data))
    if any(d.get("inLanguage", lang) != lang or "inLanguage" not in d and t != "BreadcrumbList" for t, d in data.items()): say("search", "inLanguage")
    if path and [s["item"] for s in data.get("BreadcrumbList", {}).get("itemListElement", [])] != [BASE + home(lang) + p for p in dict.fromkeys(("", "articles/", path))]:
        say("search", "breadcrumb")
    if not path and [q["name"] for q in data["FAQPage"]["mainEntity"]] != [re.sub("`", "", q) for q in questions(lang)]: say("search", "FAQPage")
    if slug:
        a = data["TechArticle"]
        times = [a["datePublished"], a["dateModified"]]
        if not all(re.fullmatch(r"\d{4}-\d\d-\d\d", t) for t in times) or times != [m.get("article:published_time"), m.get("article:modified_time")]:
            say("search", "article times")
        year, month, day = times[0].split("-")
        shown = ui["date"].format(year=year, month=ui["months"].split()[int(month) - 1], day=int(day))
        if times[0] not in text or shown not in text: say("words", "does not say the date as %s" % shown)
        if a["headline"] != title(slug, lang): say("search", "headline")

    if [r["href"] for r in page.rel if r.get("type") == "text/markdown"] != [here + "index.md"] or name + "index.md" not in FILES:
        say("agents", "no Markdown version")
    else:
        md = read(SITE, name, "index.md")
        body = source(slug, lang).split("\n---\n", 1)[1].strip() if slug else "](%s" % (BASE + home(lang) + "articles/")
        if body not in md: say("agents", "the Markdown version is not whole")
        if re.search(r"\]\((?!https://)", md): say("agents", "the Markdown version has a relative link")

sitemap = read(SITE, "sitemap.xml") if "sitemap.xml" in FILES else ""
entries = re.findall(r"<url><loc>([^<]+)</loc>(.*?)<lastmod>\d{4}-\d\d-\d\d</lastmod></url>", sitemap)
if sorted(u for u, _ in entries) != sorted(BASE + n for n in pages) or sitemap.count("<url>") != len(entries): bad["search"].append("the sitemap does not have every page, with its date")
for url, links in entries:
    path = pages[url[len(BASE):]][1] if url[len(BASE):] in pages else None
    if re.findall(r'hreflang="([^"]+)" href="([^"]+)"', links) != [(one, BASE + home(one) + path) for one in LANGS] + [("x-default", BASE + path)]:
        bad["search"].append("the sitemap's languages of " + url)
request = json.loads(read(INDEXNOW))
if request["urlList"] != [u for u, _ in entries]: bad["search"].append("IndexNow and the sitemap differ")
if request["key"] + ".txt" not in FILES: bad["search"].append("no IndexNow key file")
google = [f for f in FILES if re.fullmatch(r"google[0-9a-f]+\.html", f)]
if len(google) != 1 or read(SITE, google[0]) != "google-site-verification: %s" % google[0]: bad["search"].append("Search Console file missing or malformed")

quick = read(REPO, "README.md").split("\n## Quick start\n", 1)[1].split("\n## ", 1)[0]
commands = ["claude " + c for c in re.findall(r"(?m)^ *\/(plugin .*)$", quick)]
for lang in LANGS:
    if not {home(lang) + "llms.txt", home(lang) + "llms-full.txt"} <= FILES:
        bad["agents"].append("no llms.txt or llms-full.txt in " + lang)
        continue
    short, full = read(SITE, home(lang), "llms.txt"), read(SITE, home(lang), "llms-full.txt")
    top = short.split("\n## ")[0]
    if not commands or any("\n%s\n" % c not in top for c in commands): bad["agents"].append("llms.txt in %s does not begin with how to install" % lang)
    for key in ("works", "not_for", "get", "shared", "changes", "compare"):
        if "\n## %s\n" % LANGS[lang][key] not in short: bad["agents"].append("llms.txt in %s has no %s" % (lang, LANGS[lang][key]))
    for one in LANGS:
        if one != lang and "(%s%sllms.txt)" % (BASE, home(one)) not in short: bad["agents"].append("llms.txt in %s does not name %s" % (lang, one))
    for url in re.findall(r"\]\(%s([^)#]*)" % re.escape(BASE), short):
        if url not in FILES and url not in pages: bad["agents"].append("llms.txt in %s: %s does not exist" % (lang, url))
    titles = [title(s, lang) for s in SLUGS if home(lang) + "articles/%s/" % s in pages]
    if any(t in short for t in titles): bad["agents"].append("llms.txt in %s lists the articles" % lang)
    for t in titles + [re.sub("`", "", q) for q in questions(lang)]:
        if "\n## %s\n" % t not in full: bad["agents"].append("llms-full.txt in %s misses %s" % (lang, t))

lost = Page(read(SITE, "404.html")) if "404.html" in FILES else None
if not lost: bad["lost"].append("no 404.html")
else:
    if "noindex" not in lost.meta["robots"]: bad["lost"].append("search engines may list it")
    if lost.h1 != [LANGS[one]["lost_title"] for one in LANGS]: bad["lost"].append("it is not in every language")
    # It is shown at any address: a relative link would lead anywhere.
    want = ["/relevio/" + home(one) + p for one in LANGS for p in ("", "articles/")]
    if [h for h, _ in lost.links] != want or any(not x.startswith("/relevio/") for x in lost.loaded): bad["lost"].append("its links do not start at /relevio/")

sys.stdout.reconfigure(encoding="utf-8")  # Windows has its own, without these alphabets
for t in TOPICS:
    print("%s: %s" % (t, "ok" if not bad[t] else "%d wrong: %s" % (len(bad[t]), "; ".join(bad[t][:4]))))
