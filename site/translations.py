#!/usr/bin/env python3
"""Keep the translations of README.md, docs/faq.md and the articles true to the
English ones.

  translations.py check          names each translation that is missing, out of
                                 date or lost something (exit 1)
  translations.py stamp <lang> <README|faq|article>
                                 says that this file was brought up to date with
                                 the English as it is now; <article> is the name
                                 of its file, without .md

Each translation (docs/i18n/, site/articles/<lang>/) begins with the
fingerprint of the English text it was translated from. What it has to keep as
it is: the code, the links, the images, and the number of headings, paragraphs,
list items and table rows. A link to this site goes to the page in the same language, and
what is inside a ```text block is translated, except its ## headings, its paths
and its commands.
"""
import hashlib
import os
import posixpath
import re
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from config import LANGS, PAGE, ROOT, address, length_problem, localized, page_language  # noqa: E402  (python3 -I does not look beside this file)

DIR = "docs/i18n"
DOCS = {"README": "README.md", "faq": "docs/faq.md"}
ARTICLES = "site/articles"
STAMP = re.compile(r"<!-- Translated from (\S+) ([0-9a-f]{12})\. .*-->\n")
BLOCK = r"(?ms)^ *```.*?^ *```"
# What an article's front matter has to say in the language of the page.
WORDS = ("title", "description")


def read(path):
    with open(os.path.join(ROOT, path), encoding="utf-8") as f:
        return f.read()


def exists(path):
    # Not os.path.exists: macOS and Windows would take pt-br for pt-BR.
    folder, name = posixpath.split(path)
    folder = os.path.join(ROOT, folder)
    return os.path.isdir(folder) and name in os.listdir(folder)


def slugs():
    return sorted(f[:-3] for f in os.listdir(os.path.join(ROOT, ARTICLES)) if f.endswith(".md"))


def file_of(kind, lang):
    """The file of a document, "README", "faq" or the slug of an article, in a language."""
    if kind in DOCS:
        return DOCS[kind] if lang == "en" else "%s/%s.%s.md" % (DIR, kind, lang)
    return "%s/%s%s.md" % (ARTICLES, "" if lang == "en" else lang + "/", kind)


def heading(lang):
    """The first line of a README: relevio's logo, for a dark page and for a light one."""
    folder = posixpath.relpath("docs/assets", posixpath.dirname(file_of("README", lang)) or ".")
    return ('# <picture><source media="(prefers-color-scheme: dark)" srcset="{0}/logo-dark.svg">'
            '<img src="{0}/logo-light.svg" alt="relevio" height="52"></picture>').format(folder)


def fingerprint(source):
    return hashlib.sha256(read(source).encode()).hexdigest()[:12]


def text_of(kind, lang):
    """A document without its stamp."""
    return STAMP.sub("", read(file_of(kind, lang)), count=1)


def prose(text):
    """A document without its code blocks."""
    return re.sub(BLOCK, "", text)


def selector(lang):
    """The line of a README that links the other languages."""
    here = posixpath.dirname(file_of("README", lang))
    return " · ".join(LANGS[one]["name"] if one == lang else "[%s](%s)" % (
        LANGS[one]["name"], posixpath.relpath(file_of("README", one), here or ".")) for one in LANGS)


def block(code):
    """What a translation keeps of a code block: all of it, except in a
    ```text, where the words are for a person to paste."""
    code = re.sub(r"(?m)^ +", "", code)
    if not code.startswith("```text\n"):
        return code
    # Sorted: another language may name the paths and the commands in another order.
    return " ".join(["text with"] + re.findall(r"(?m)^## .*$", code) + sorted(
        re.findall(r"\b(?:docs|src)/[\w./-]*[\w/]|\bclaude plugin [\w ]+ \w[\w@/]*", code, re.ASCII)))


def paragraphs(text):
    """The prose of a document in pieces, without its front matter."""
    return [" ".join(p.split()) for p in re.split(r"\n\s*\n", prose(re.sub(r"\A---\n.*?\n---\n", "", text, flags=re.S))) if p.strip()]


def left_in_english(path, ours, theirs):
    """Paragraphs that nobody translated. Eight words or more, without code and links: a name can be the same."""
    english = {localized_text(p) for p in paragraphs(theirs)}
    bare = lambda p: re.sub(r"`[^`]*`|\[[^\]]*\]\([^)]*\)", "", p)
    return ["%s: this is still in English: %s" % (path, p[:60]) for p in paragraphs(ours)
            if localized_text(p) in english and len(re.findall(r"[A-Za-z]{2,}", bare(p))) >= 8]


def localized_text(text):
    return re.sub(r"(?<=\]\()%s[^)\s]*" % re.escape(PAGE), lambda m: localized(m.group(0), "en"), text)


def shape(path, text):
    """What has to be the same in every language."""
    article = path.startswith(ARTICLES)
    words, links = prose(text), []
    for url in re.findall(r"\]\(([^)\s]+)\)", words):
        if url.startswith("http"):
            url = localized(url, "en")
        elif not article:
            url = posixpath.normpath(posixpath.join(posixpath.dirname(path), url.split("#")[0])) if url[0] != "#" else "#"
            url = re.sub(r"^%s/(README|faq)\.[\w-]+\.md$" % DIR, lambda m: DOCS[m.group(1)], url)
        links.append(url)
    return {
        "code blocks": [block(c) for c in re.findall(BLOCK, text)],
        "links": sorted(links),
        "headings": [len(h) for h in re.findall(r"(?m)^(#+) ", words)],
        "paragraphs": len(paragraphs(text)),
        "list items": len(re.findall(r"(?m)^(?:- |\d+\. )", words)),
        "table rows": len(re.findall(r"(?m)^\|", words)),
        "`code`": sorted({" ".join(c.split()) for c in re.findall(r"`[^`]+?`", words)}),
    }


def front(text):
    """The front matter of an article, as it is written."""
    return dict(re.findall(r"(?m)^(\w+): (.*)$", text.split("\n---\n")[0]))


def article_problems(slug, lang):
    """What only an article has: its front matter, and links to pages in its own language."""
    path, text = file_of(slug, lang), text_of(slug, lang)
    ours, theirs = front(text), front(read(file_of(slug, "en")))
    bad = []
    if list(ours) != list(theirs):
        bad.append("%s: its front matter must have %s, in this order" % (path, ", ".join(theirs)))
    for key in set(ours) & set(theirs):
        want = address(lang, "articles/%s/" % slug) if key == "canonical_url" else theirs[key]
        if key in WORDS and ours[key] == want:
            bad.append("%s: its %s is still in English" % (path, key))
        elif key not in WORDS and ours[key] != want:
            bad.append("%s: %s must be %s" % (path, key, want))
        if key in WORDS and length_problem(key, ours[key].strip('"')):
            bad.append("%s: %s" % (path, length_problem(key, ours[key].strip('"'))))
    return bad


def link_problems(kind, lang):
    """Links to this site go to the page in the same language, and a README calls each article by its title."""
    path, text = file_of(kind, lang), prose(text_of(kind, lang))
    bad = ["%s links to %s, which is in another language: it must be %s" % (path, url, localized(url, lang))
           for url in re.findall(r"\]\((%s[^)\s]*)\)" % re.escape(PAGE), text) if page_language(url)[0] != lang]
    for slug in slugs() if kind == "README" else []:
        if exists(file_of(slug, lang)):
            want = "[%s](%s)" % (front(text_of(slug, lang)).get("title", "").strip('"'), address(lang, "articles/%s/" % slug))
            if want not in text:
                bad.append("%s does not list %s" % (path, want))
    return bad


def word_problems(lang):
    """site/i18n.json: every language has the same keys, each with something in it."""
    ours, theirs, bad = LANGS[lang], LANGS["en"], []
    for key in sorted(set(theirs) | set(ours)):
        if not ours.get(key):
            bad.append("site/i18n.json: %s misses %s" % (lang, key))
        elif key not in theirs:
            bad.append("site/i18n.json: %s has %s, which English does not" % (lang, key))
        elif key != "date" and re.findall(r"\{\w+\}", ours[key]) != re.findall(r"\{\w+\}", theirs[key]):
            bad.append("site/i18n.json: %s has other {places} to fill in %s" % (lang, key))
    if len(ours.get("months", "").split()) != 12:
        bad.append("site/i18n.json: %s must have 12 months" % lang)
    return bad


def missing_articles():
    return [file_of(s, lang) for lang in LANGS if lang != "en" for s in slugs() if not exists(file_of(s, lang))]


def problems(skip=()):
    """Everything wrong with the translations, except that the files in `skip` are missing."""
    bad = []
    for lang in LANGS:
        path = file_of("README", lang)
        if exists(path) and selector(lang) not in text_of("README", lang).split("\n"):
            bad.append("%s does not link every language with this line: %s" % (path, selector(lang)))
        bad += word_problems(lang)
        if lang == "en":
            continue
        for kind in list(DOCS) + slugs():
            path, source = file_of(kind, lang), file_of(kind, "en")
            if not exists(path):
                if path not in skip:
                    bad.append(path + " is missing")
                continue
            m = STAMP.match(read(path))
            if not m or m.group(1) != source:
                bad.append(path + " does not say which English text it comes from: stamp it")
            elif m.group(2) != fingerprint(source):
                bad.append("%s is older than %s: bring it up to date, and then stamp it" % (path, source))
            ours, theirs = shape(path, text_of(kind, lang)), shape(source, read(source))
            for what in theirs:
                if ours[what] != theirs[what]:
                    bad.append("%s does not have the same %s as %s: %s" % (path, what, source, difference(ours[what], theirs[what])))
            bad += left_in_english(path, text_of(kind, lang), read(source)) + link_problems(kind, lang)
            if kind not in DOCS:
                bad += article_problems(kind, lang)
        if exists(file_of("README", lang)) and text_of("README", lang).split("\n")[0] != heading(lang):
            bad.append(file_of("README", lang) + " does not start with " + heading(lang))
        # A translation of an article that is gone, or in a folder with another name.
        folder = os.path.join(ROOT, ARTICLES, lang)
        for name in sorted(os.listdir(folder)) if os.path.isdir(folder) else []:
            if name[:-3] not in slugs():
                bad.append("%s/%s/%s is not the translation of any article" % (ARTICLES, lang, name))
    folders = {f for f in os.listdir(os.path.join(ROOT, ARTICLES)) if os.path.isdir(os.path.join(ROOT, ARTICLES, f))}
    for name in sorted(folders - set(LANGS)):
        bad.append("%s/%s is not one of the languages of site/i18n.json" % (ARTICLES, name))
    return bad


def difference(ours, theirs):
    if isinstance(ours, int):
        return "%d and %d" % (ours, theirs)
    extra, missing = [x for x in ours if x not in theirs], [x for x in theirs if x not in ours]
    return "too many %s, missing %s" % (extra[:3], missing[:3]) if extra or missing else "%d and %d" % (len(ours), len(theirs))


def stamp(lang, kind):
    if lang not in LANGS or lang == "en":
        sys.exit("translations.py: there is no translation to %r" % lang)
    if kind not in list(DOCS) + slugs():
        sys.exit("translations.py: %r is not one of %s" % (kind, ", ".join(list(DOCS) + slugs())))
    path, source = file_of(kind, lang), file_of(kind, "en")
    if not exists(path):
        sys.exit("translations.py: write %s first" % path)
    text = text_of(kind, lang)
    with open(os.path.join(ROOT, path), "w", encoding="utf-8", newline="\n") as f:
        f.write("<!-- Translated from %s %s. If they differ, the English one is right. -->\n%s" % (source, fingerprint(source), text))


if __name__ == "__main__":
    if sys.argv[1:] == ["check"]:
        sys.stdout.reconfigure(encoding="utf-8")  # Windows has its own, without these alphabets
        found = problems()
        print("\n".join(found) or "ok")
        sys.exit(1 if found else 0)
    elif len(sys.argv) == 4 and sys.argv[1] == "stamp":
        stamp(sys.argv[2], sys.argv[3])
    else:
        sys.exit(__doc__)
