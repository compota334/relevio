#!/usr/bin/env python3
"""Keep the translations of README.md and docs/faq.md true to the English ones.

  translations.py check          names each translation that is out of date or
                                 lost something (exit 1)
  translations.py stamp <lang> <README|faq>
                                 says that this file was brought up to date with
                                 the English as it is now

Each file in docs/i18n/ begins with the fingerprint of the English text it was
translated from. What a translation has to keep as it is: the code, the links,
the images, and the number of headings, list items and table rows.
"""
import hashlib
import json
import os
import posixpath
import re
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DIR = "docs/i18n"
SOURCES = {"README": "README.md", "faq": "docs/faq.md"}
STAMP = re.compile(r"<!-- Translated from (\S+) ([0-9a-f]{12})\. .*-->\n")
LANGS = json.load(open(os.path.join(ROOT, "site", "i18n.json"), encoding="utf-8"))


def read(path):
    return open(os.path.join(ROOT, path), encoding="utf-8").read()


def fingerprint(source):
    return hashlib.sha256(read(source).encode()).hexdigest()[:12]


def file_of(kind, lang):
    return SOURCES[kind] if lang == "en" else "%s/%s.%s.md" % (DIR, kind, lang)


def text_of(kind, lang):
    """A document without its stamp."""
    return STAMP.sub("", read(file_of(kind, lang)), count=1)


def selector(lang):
    """The line of a README that links the other languages."""
    here = posixpath.dirname(file_of("README", lang))
    return " · ".join(LANGS[one]["name"] if one == lang else "[%s](%s)" % (
        LANGS[one]["name"], posixpath.relpath(file_of("README", one), here or ".")) for one in LANGS)


def shape(path, text):
    """What has to be the same in every language."""
    code = re.findall(r"(?ms)^ *```.*?^ *```", text)
    prose = re.sub(r"(?ms)^ *```.*?^ *```", "", text)
    links = []
    for url in re.findall(r"\]\(([^)\s]+)\)", prose):
        if not url.startswith("http"):
            url = posixpath.normpath(posixpath.join(posixpath.dirname(path), url.split("#")[0])) if url[0] != "#" else "#"
            url = re.sub(r"^%s/(README|faq)\.[\w-]+\.md$" % DIR, lambda m: SOURCES[m.group(1)], url)
        links.append(url)
    return {
        "code blocks": [re.sub(r"(?m)^ +", "", c) for c in code],
        "links": sorted(links),
        "headings": [len(h) for h in re.findall(r"(?m)^(#+) ", prose)],
        "list items": len(re.findall(r"(?m)^(?:- |\d+\. )", prose)),
        "table rows": len(re.findall(r"(?m)^\|", prose)),
        "`code`": sorted({" ".join(c.split()) for c in re.findall(r"`[^`]+?`", prose)}),
    }


def problems():
    bad = []
    for lang in LANGS:
        path = file_of("README", lang)
        if os.path.exists(os.path.join(ROOT, path)) and selector(lang) not in text_of("README", lang).split("\n"):
            bad.append("%s does not link every language with this line: %s" % (path, selector(lang)))
        if lang == "en":
            continue
        missing = set(LANGS["en"]) - set(LANGS[lang])
        if missing:
            bad.append("site/i18n.json: %s misses %s" % (lang, ", ".join(sorted(missing))))
        for kind, source in SOURCES.items():
            path = file_of(kind, lang)
            if not os.path.exists(os.path.join(ROOT, path)):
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
        if text_of("README", lang).split("\n")[0] != "# relevio":
            bad.append(file_of("README", lang) + " does not start with '# relevio'")
    return bad


def difference(ours, theirs):
    if isinstance(ours, int):
        return "%d and %d" % (ours, theirs)
    extra, missing = [x for x in ours if x not in theirs], [x for x in theirs if x not in ours]
    return "too many %s, missing %s" % (extra[:3], missing[:3]) if extra or missing else "%d and %d" % (len(ours), len(theirs))


def stamp(lang, kind):
    if lang not in LANGS or lang == "en":
        sys.exit("translations.py: there is no translation to %r" % lang)
    if kind not in SOURCES:
        sys.exit("translations.py: %r is not one of %s" % (kind, ", ".join(SOURCES)))
    source, text = SOURCES[kind], text_of(kind, lang)
    with open(os.path.join(ROOT, file_of(kind, lang)), "w", encoding="utf-8") as f:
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
