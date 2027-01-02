#!/usr/bin/env python3
"""Build relevio's website, every page in every language. Usage:
build.py <out dir>

The words have one home each: the home page takes the README's opening
paragraph, the demo's description, the sections of PARTS (sources.py) and the
questions of docs/faq.md; an article is site/articles/<slug>.md, whose front
matter is dev.to's, so the same file is pasted there as a draft pointing back
here (canonical_url). Their translations are in docs/i18n/ and
site/articles/<lang>/, and whatever else a page says is in site/i18n.json.

  config.py        addresses, languages and the groups of articles
  translations.py  checks the translations against the English
  sources.py       reads and checks the documents
  render.py        the Markdown subset, to HTML
  agents.py        the Markdown pages, llms.txt and llms-full.txt
  build.py         the pages and the files for search engines

A page has the same path in every language, under the folder of the language.
Whatever the builder does not understand stops it, with the file and the line.
GitHub Pages runs this on every push to main (.github/workflows/pages.yml).
"""
import html
import json
import os
import re
import shutil
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import translations  # noqa: E402  (beside this file: python3 -I does not look there)
from agents import article_md, home_md, index_md, llms  # noqa: E402
from config import GROUPS, HOST, LANGS, NAME, OWNER, PAGE, REPO, ROOT, SITE, VERSION, address, fail, home_of, length_problem, width  # noqa: E402
from render import plain, slug  # noqa: E402
from sources import PARTS, check_groups, check_guides, dates, read_article, read_home  # noqa: E402

ASSETS = ["demo.mp4", "demo.jpg", "social-preview.png"]
STATIC = ["site.js", "icon.svg"]
# IndexNow key: public by design (published as <key>.txt), it only proves that
# requests about pages under this site come from its owner.
INDEXNOW_KEY = "0d35ba040bb047c90d56e729e3c4a020"
# Google Search Console ownership proof (HTML file method): public by design,
# Google fetches <token>.html and expects exactly this one line.
GOOGLE_VERIFICATION = "googleea67934c584612ce"
INDEX = "articles/"
NAV_ANCHORS = ["get", "install", "faq"]
TOC_FROM = 4  # headings that an article needs to get a table of contents
RELATED = 4
esc = html.escape
# Before the page is painted: a light page that flashes dark first is worse than either.
THEME = ("<script>try{if(localStorage.getItem('relevio-theme')==='light')document.documentElement.dataset.theme='light'}"
         "catch(e){}</script>")


def logo():
    """relevio's logo, inside the page: it takes the colors of the theme that the reader chose."""
    text = translations.read("internal/handoff/text/logo.svg").strip()
    for name, value in (("box", "4 6 282 68"), ("ground", ""), ("text", "var(--text)"), ("accent", "var(--accent)")):
        text = text.replace("{%s}" % name, value)
    return text


def jsonld(obj):
    """Structured data for a <script> block: every "<" escaped, so that no text
    inside it can close the tag, or open a comment that hides its end."""
    return json.dumps(obj, ensure_ascii=False).replace("<", "\\u003c")


def fill(template, fills):
    """Fill a template's {{PLACEHOLDERS}} in one pass, so a placeholder written
    inside the source text is never filled; every one must be known."""
    with open(os.path.join(SITE, template), encoding="utf-8") as f:
        page = f.read()
    found = set(re.findall(r"\{\{\w+\}\}", page))
    if found != set(fills):
        fail("site/%s placeholders differ: missing %s, unknown %s"
             % (template, sorted(set(fills) - found), sorted(found - set(fills))))
    return re.sub(r"\{\{\w+\}\}", lambda m: fills[m.group(0)], page)


def words(lang, *keys):
    """The {{T_KEY}} placeholders: words of site/i18n.json."""
    return {"{{T_%s}}" % k.upper(): esc(LANGS[lang][k]) for k in keys}


def summary(text):
    """The first sentences of a text, as many as a search result shows."""
    out = ""
    for sentence in re.split(r"(?<=[.!?])\s+|(?<=。)", text):
        longer = (out + ("" if out.endswith("。") else " ") + sentence).strip()
        if out and width(longer) > 160:
            break
        out = longer
    return out


def day(lang, iso):
    """A date as the language writes it."""
    year, month, number = iso.split("-")
    return LANGS[lang]["date"].format(year=year, month=LANGS[lang]["months"].split()[int(month) - 1], day=int(number))


class Site:
    """Every page of the build: `docs` and `posts` by language."""

    def __init__(self, docs, posts):
        self.docs, self.posts = docs, posts
        self.style = open(os.path.join(SITE, "style.css"), encoding="utf-8").read()
        self.logo = logo()
        self.seen = {}

    def languages(self, path):
        """The languages that have a page: all, except in a preview."""
        slug_ = path[len(INDEX):].strip("/")
        return [one for one in LANGS if not slug_ or slug_ in [a["slug"] for a in self.posts[one]]]

    def nav(self, root, lang, path):
        """The top menu; `root` leads from the page back to the root of the site."""
        home = root + home_of(lang)
        # A list of links and not a script: it works everywhere, and search
        # engines find the other languages through it.
        langs = "".join('<a href="%s" lang="%s" hreflang="%s"%s>%s</a>' % (
            (root + home_of(one) + path) or "./", one, one, ' aria-current="true"' if one == lang else "", LANGS[one]["name"])
            for one in self.languages(path))
        return ('<a class="skip" href="#content">%s</a>\n<nav class="top" aria-label="%s"><a class="home" href="%s">%s</a>'
                % (esc(LANGS[lang]["skip"]), esc(LANGS[lang]["menu"]), home or "./", self.logo)
                + "".join('<a href="%s#%s">%s</a>' % (home, a, esc(LANGS[lang][a])) for a in NAV_ANCHORS)
                + '<a href="%s"%s>%s</a>' % (home + INDEX, ' aria-current="page"' if path == INDEX else "", esc(LANGS[lang]["articles"]))
                + '<a href="%s">GitHub</a><span class="set"><button class="theme" type="button" data-light="%s" data-dark="%s" hidden></button><details class="langs"><summary><span class="sr">%s: </span>%s</summary><div>%s</div></details></span></nav>'
                % (REPO, esc(LANGS[lang]["theme_light"]), esc(LANGS[lang]["theme_dark"]), esc(LANGS[lang]["language"]), LANGS[lang]["name"], langs))

    def page(self, template, lang, path, title, description, data, fills, article=None):
        """A whole page: the shared head and foot, with the stylesheet inlined,
        around `template` filled with `fills`."""
        where = article["file"] if article else "%s in %s" % (path or "the home page", lang)
        for what, text in (("title", title), ("description", description)):
            if length_problem(what, text):
                fail("%s: %s" % (where, length_problem(what, text)))
            if self.seen.setdefault((what, text), where) != where:
                fail("%s has the same %s as %s: %s" % (where, what, self.seen[what, text], text))
        root = "../" * (home_of(lang) + path).count("/")
        others = self.languages(path)
        og = [("og:locale", LANGS[lang]["locale"])] + [("og:locale:alternate", LANGS[one]["locale"]) for one in others if one != lang]
        if article:
            og += [("article:published_time", article["published"]), ("article:modified_time", article["updated"])]
            og += [("article:tag", tag) for tag in article["tags"].split(", ")]
        return fill(template, dict(fills, **{
            "{{LANG}}": lang,
            "{{HEAD}}": fill("head.html", {
                "{{TITLE}}": esc(title), "{{PICTURE}}": esc("relevio. " + LANGS[lang]["headline"]), "{{DESCRIPTION}}": esc(description), "{{CANONICAL}}": address(lang, path),
                "{{ALTERNATES}}": "".join('<link rel="alternate" hreflang="%s" href="%s">\n' % one for one in self.alternates(path)),
                "{{OGTYPE}}": "article" if article else "website", "{{PAGE}}": PAGE, "{{ROOT}}": root,
                "{{OGMORE}}": "".join('<meta property="%s" content="%s">\n' % (k, esc(v)) for k, v in og),
                "{{JSONLD}}": jsonld(data), "{{STYLE}}": self.style, "{{THEME}}": THEME}),
            "{{NAV}}": self.nav(root, lang, path),
            "{{FOOT}}": fill("foot.html", {"{{ROOT}}": root, "{{HOME}}": root + home_of(lang), "{{REPO}}": REPO,
                                           **words(lang, "foot", "foot_link", "markdown")}),
        }))

    def alternates(self, path):
        """(language, address) of a page in every language, for search engines."""
        return [(one, address(one, path)) for one in self.languages(path)] + [("x-default", address("en", path))]

    def crumbs(self, lang, path, title):
        """Where a page is: (for the page, for the structured data)."""
        ui, up = LANGS[lang], "../" * path.count("/")
        steps = [("Relevio", "", up)] + ([(ui["articles"], INDEX, "../")] if path != INDEX else [])
        shown = '<nav class="crumbs" aria-label="%s"><ol>%s</ol></nav>' % (esc(ui["crumbs"]), "".join(
            '<li><a href="%s">%s</a></li>' % (href, esc(name)) for name, _, href in steps))
        return shown, {"@context": "https://schema.org", "@type": "BreadcrumbList", "itemListElement": [
            {"@type": "ListItem", "position": n, "name": name, "item": address(lang, to)}
            for n, (name, to) in enumerate([s[:2] for s in steps] + [(title, path)], 1)]}

    def about(self, lang, path):
        """From an article to what relevio is and how to install it."""
        return fill("about.html", {"{{LEAD}}": self.docs[lang]["md"].inline(self.docs[lang]["lead"]),
                                   "{{HOME}}": "../" * path.count("/"), **words(lang, "about", "install", "get")})

    def groups(self, lang, root, heading, described):
        """The articles by the problem they solve."""
        out = []
        for group, slugs in GROUPS.items():
            mine = [a for s in slugs for a in self.posts[lang] if a["slug"] == s]
            if mine:
                out.append('<section><%s id="%s">%s</%s><ul class="articles">%s</ul></section>' % (
                    heading, group, esc(LANGS[lang]["group_" + group]), heading, "".join(
                        '<li><a href="%s%s/">%s</a>%s</li>' % (root, a["slug"], esc(a["title"]),
                                                               "<p>%s</p>" % esc(a["description"]) if described else "")
                        for a in mine)))
        return "\n".join(out)

    def home(self, lang):
        ui, doc = LANGS[lang], self.docs[lang]
        features = [plain(x) for x in re.findall(r"(?m)^- \*\*(.+?)\*\*", doc["text"]["get"])]
        if not features:
            fail("%s: no '- **Name.**' under '%s'" % (translations.file_of("README", lang), ui["get"]))
        description = summary(plain(doc["lead"]))
        out = self.page("home.html", lang, "", ui["title"], description, [
            {"@context": "https://schema.org", "@type": "SoftwareApplication", "@id": PAGE + "#relevio",
             "name": "relevio", "applicationCategory": "DeveloperApplication",
             "operatingSystem": "Linux, macOS, Windows", "url": PAGE, "sameAs": REPO,
             "license": "https://opensource.org/licenses/MIT", "description": plain(doc["lead"]), "softwareVersion": VERSION,
             "featureList": features, "image": PAGE + "social-preview.png",
             "author": {"@type": "Person", "name": OWNER, "url": "https://github.com/" + OWNER},
             "offers": {"@type": "Offer", "price": "0", "priceCurrency": "USD"}},
            {"@context": "https://schema.org", "@type": "WebPage", "url": address(lang), "name": ui["title"], "inLanguage": lang,
             "about": {"@id": PAGE + "#relevio"}},
            # What the page shows first, for a search engine that cannot watch it.
            {"@context": "https://schema.org", "@type": "VideoObject", "name": ui["headline"], "description": doc["demo"], "inLanguage": lang,
             "thumbnailUrl": PAGE + "demo.jpg", "contentUrl": PAGE + "demo.mp4", "uploadDate": dates("docs/assets/demo.mp4")[1],
             "about": {"@id": PAGE + "#relevio"}},
            {"@context": "https://schema.org", "@type": "FAQPage", "inLanguage": lang, "url": address(lang) + "#faq",
             "mainEntity": [{"@type": "Question", "name": plain(q), "acceptedAnswer": {"@type": "Answer", "text": text}}
                            for q, _, text, _ in doc["faq"]]},
        ], {
            "{{ROOT}}": "../" * home_of(lang).count("/"), "{{REPO}}": REPO,
            "{{LEAD}}": doc["md"].inline(doc["lead"]), "{{DEMO}}": esc(doc["demo"]),
            **{"{{%s}}" % name.upper(): doc["page"][name] for name in PARTS},
            "{{MORE}}": doc["md"].inline(ui["more"]),
            "{{FAQ}}": "\n".join('<section class="q" id="{id}"><h3><a href="#{id}">{q}</a></h3>{a}</section>'.format(
                id=slug(q), q=doc["md"].inline(q), a=answer) for q, answer, _, _ in doc["faq"]),
            "{{ARTICLES}}": self.groups(lang, INDEX, "h3", described=False),
            **words(lang, "kicker", "headline", "install", "source", "why", "get", "shared", "changes", "compare", "faq",
                    "articles", "articles_intro", "all_articles"),
        })
        missing = [a for a in NAV_ANCHORS if 'id="%s"' % a not in out]
        if missing:
            fail("the menu links to #%s, which the home page does not have" % ", #".join(missing))
        return out

    def index(self, lang):
        ui = LANGS[lang]
        crumbs, trail = self.crumbs(lang, INDEX, ui["articles"])
        return self.page("articles.html", lang, INDEX, ui["articles_title"], ui["articles_intro"], [
            {"@context": "https://schema.org", "@type": "CollectionPage", "name": ui["articles_title"], "inLanguage": lang,
             "description": ui["articles_intro"], "url": address(lang, INDEX),
             "mainEntity": {"@type": "ItemList", "itemListElement": [
                 {"@type": "ListItem", "position": n, "name": a["title"], "url": a["url"]}
                 for n, a in enumerate(self.posts[lang], 1)]}},
            trail,
        ], {"{{CRUMBS}}": crumbs, "{{ARTICLES}}": self.groups(lang, "", "h2", described=True), "{{ABOUT}}": self.about(lang, INDEX),
            **words(lang, "articles_title", "articles_intro")})

    def article(self, lang, a):
        ui, posts = LANGS[lang], self.posts[lang]
        crumbs, trail = self.crumbs(lang, a["path"], a["title"])
        body = a["body"]
        if len(a["heads"]) >= TOC_FROM:
            # After the opening paragraphs, which have the answer.
            opening, first, rest = body.partition("<h2 ")
            body = '%s<nav class="toc" aria-labelledby="toc"><p id="toc">%s</p><ol>%s</ol></nav>%s%s' % (
                opening, esc(ui["toc"]), "".join('<li><a href="#%s">%s</a></li>' % (
                    i, re.sub(r"</?a\b[^>]*>", "", text)) for i, text in a["heads"]), first, rest)
        # The ones of its group, and then those of the groups that follow.
        group = next(g for g, slugs in GROUPS.items() if a["slug"] in slugs)
        order = list(GROUPS)[list(GROUPS).index(group):] + list(GROUPS)[:list(GROUPS).index(group)]
        related = [o for g in order for s in GROUPS[g] for o in posts if o["slug"] == s and o is not a][:RELATED]
        data = {"@context": "https://schema.org", "@type": "TechArticle", "@id": a["url"], "headline": a["title"], "description": a["description"],
                "inLanguage": lang, "url": a["url"], "mainEntityOfPage": a["url"], "image": PAGE + "social-preview.png",
                "datePublished": a["published"], "dateModified": a["updated"], "keywords": a["tags"],
                "author": {"@type": "Person", "name": OWNER, "url": "https://github.com/" + OWNER},
                "about": {"@type": "SoftwareApplication", "@id": PAGE + "#relevio", "name": "relevio", "url": PAGE}}
        if lang != "en":
            data["translationOfWork"] = {"@type": "TechArticle", "@id": address("en", a["path"]), "inLanguage": "en"}
        shown = [ui[k].format(date='<time datetime="%s">%s</time>' % (a[k], day(lang, a[k])))
                 for k in ("published", "updated") if k == "published" or a["updated"] != a["published"]]
        return self.page("article.html", lang, a["path"], a["title"], a["description"], [data, trail], {
            "{{CRUMBS}}": crumbs, "{{TITLE}}": esc(a["title"]), "{{DESCRIPTION}}": esc(a["description"]),
            "{{DATES}}": " · ".join(shown), "{{BODY}}": body, "{{ABOUT}}": self.about(lang, a["path"]),
            "{{RELATED}}": "".join('<li><a href="../%s/">%s</a></li>' % (o["slug"], esc(o["title"])) for o in related),
            **words(lang, "related", "all_articles"),
        }, a)

    def lost(self):
        """404.html, in every language: GitHub Pages has one for the whole site."""
        base = "/%s/" % NAME
        return fill("404.html", {
            "{{TITLE}}": esc(LANGS["en"]["lost_title"]) + " - relevio", "{{BASE}}": base, "{{STYLE}}": self.style, "{{THEME}}": THEME, "{{LOGO}}": self.logo,
            "{{SECTIONS}}": "\n".join(
                '<section lang="{0}"><h1>{1}</h1><p>{2}</p><div class="cta"><a class="btn primary" href="{3}">{4}</a>'
                '<a class="btn" href="{3}{5}">{6}</a></div></section>'.format(
                    lang, *(esc(x) for x in (ui["lost_title"], ui["lost_text"], base + home_of(lang), ui["lost_home"], INDEX, ui["articles"])))
                for lang, ui in LANGS.items())})


def sitemap(site, pages):
    """Every page with its versions in the other languages; `pages` has (path, language, last change)."""
    return ('<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" '
            'xmlns:xhtml="http://www.w3.org/1999/xhtml">\n'
            + "".join("<url><loc>%s</loc>%s<lastmod>%s</lastmod></url>\n" % (address(lang, path), "".join(
                '<xhtml:link rel="alternate" hreflang="%s" href="%s"/>' % one for one in site.alternates(path)), updated)
                for path, lang, updated in pages)
            + "</urlset>\n")


def build(out, indexnow=None, allow_missing=False):
    # The English first: what is wrong in it is wrong in all its translations.
    slugs = translations.slugs()
    if not slugs:
        fail("site/articles/ has no articles")
    docs = {"en": read_home("en")}
    posts = {"en": [read_article(s, "en", slugs, docs["en"]["commands"]) for s in slugs]}
    check_groups(slugs)
    check_guides(docs["en"], posts["en"])
    missing = translations.missing_articles() if allow_missing else []
    late = translations.problems(skip=missing)
    if late:
        fail("the translations are not up to date (site/translations.py check):\n  " + "\n  ".join(late))
    for lang in LANGS:
        if lang == "en":
            continue
        docs[lang] = read_home(lang)
        mine = [s for s in slugs if translations.file_of(s, lang) not in missing]
        posts[lang] = [read_article(s, lang, mine, docs["en"]["commands"]) for s in mine]
    for a in (a for one in posts.values() for a in one):
        a["published"], a["updated"] = dates(a["file"])
    order = [s for group in GROUPS.values() for s in group]
    for one in posts.values():
        one.sort(key=lambda a: order.index(a["slug"]))

    site = Site(docs, posts)
    files, pages = {}, []
    # The home page and the list are made of the documents, the articles and these.
    shared = dates("site/i18n.json", "site/style.css")[1]

    def add(lang, path, page, md, updated):
        files[home_of(lang) + path + "index.html"], files[home_of(lang) + path + "index.md"] = page, md
        pages.append((path, lang, updated))

    for lang in LANGS:
        doc, mine = docs[lang], posts[lang]
        newest = max([shared] + [a["updated"] for a in mine])
        add(lang, "", site.home(lang), home_md(lang, doc, mine),
            max(newest, dates("site/home.html", *(translations.file_of(k, lang) for k in translations.DOCS))[1]))
        add(lang, INDEX, site.index(lang), index_md(lang, mine), max(newest, dates("site/articles.html")[1]))
        for a in mine:
            add(lang, a["path"], site.article(lang, a), article_md(a), a["updated"])
        files[home_of(lang) + "llms.txt"], files[home_of(lang) + "llms-full.txt"] = llms(lang, doc, mine)
    files["404.html"] = site.lost()
    files["sitemap.xml"] = sitemap(site, pages)
    files["robots.txt"] = "User-agent: *\nAllow: /\nSitemap: " + PAGE + "sitemap.xml\n"
    files[INDEXNOW_KEY + ".txt"] = INDEXNOW_KEY
    files[GOOGLE_VERIFICATION + ".html"] = "google-site-verification: %s.html" % GOOGLE_VERIFICATION
    for name, text in files.items():
        path = os.path.join(out, *name.split("/"))
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8", newline="\n") as f:
            f.write(text)
    for src, names in ((os.path.join(ROOT, "docs", "assets"), ASSETS), (SITE, STATIC)):
        for n in names:
            shutil.copy(os.path.join(src, n), os.path.join(out, n))
    if missing:
        print("PREVIEW, not to be published. %d articles are not translated yet, and their pages are left out:\n  %s"
              % (len(missing), "\n  ".join(missing)))
    print("site/build.py: wrote %s (%d pages in %d languages, %d articles)" % (out, len(pages), len(LANGS), len(slugs)))
    if indexnow:
        # Only what changed last: engines trust less who sends the same pages each time.
        last = max(updated for _, _, updated in pages)
        with open(indexnow, "w", encoding="utf-8") as f:
            json.dump({"host": HOST, "key": INDEXNOW_KEY, "keyLocation": PAGE + INDEXNOW_KEY + ".txt",
                       "urlList": [address(lang, path) for path, lang, updated in pages if updated == last]}, f)


if __name__ == "__main__":
    import argparse
    args = argparse.ArgumentParser(description="Build relevio's website.")
    args.add_argument("out", help="output directory")
    args.add_argument("--indexnow", metavar="FILE",
                      help="also write the IndexNow request for the pages that changed last (the Pages workflow sends it)")
    args.add_argument("--preview-missing-articles", action="store_true",
                      help="to look at the site before every article is translated: leave those pages out and list them, "
                           "instead of stopping")
    a = args.parse_args()
    build(a.out, a.indexnow, a.preview_missing_articles)
