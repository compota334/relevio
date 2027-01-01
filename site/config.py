"""What every part of the site's builder shares: where things are, the
languages, the addresses of the pages and the groups of the articles."""
import json
import os
import sys
import unicodedata

SITE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(SITE)


def _json(*path):
    with open(os.path.join(ROOT, *path), encoding="utf-8") as f:
        return json.load(f)


PLUGIN = _json(".claude-plugin", "plugin.json")
REPO, VERSION = PLUGIN["repository"], PLUGIN["version"]
OWNER, NAME = REPO.rstrip("/").split("/")[-2:]
HOST = OWNER + ".github.io"
PAGE = "https://%s/%s/" % (HOST, NAME)
# The languages in the order of the menu, English first, with every word that
# the pages add to the documents.
LANGS = _json("site", "i18n.json")
# The articles by the problem they solve: the order of the lists, and what
# decides which ones are related. An article that is in no group stops the build.
GROUPS = {
    "continue": ["continue-claude-code-session-next-day", "claude-code-handoff-template",
                 "claude-code-session-memory-tools-compared"],
    "full": ["claude-code-context-window-full", "claude-code-disable-auto-compact"],
    "keep": ["claude-code-deletes-conversations", "recover-deleted-claude-code-conversations",
             "back-up-claude-code-conversations"],
    "parallel": ["run-several-claude-code-sessions", "stop-parallel-ai-agents-overwriting-work",
                 "leave-claude-code-working-alone"],
}
# Search engines cut what is longer, and a very short one says nothing.
LENGTHS = {"title": (10, 90), "description": (50, 190)}


def width(text):
    """In columns: a Chinese, Japanese or Korean character takes two."""
    return sum(2 if unicodedata.east_asian_width(c) in "WF" else 1 for c in text)


def length_problem(what, text):
    least, most = LENGTHS[what]
    if not least <= width(text) <= most:
        return "its %s takes %d columns, and must take from %d to %d" % (what, width(text), least, most)


def fail(msg):
    sys.exit("site/build.py: " + msg)


def home_of(lang):
    """Where the pages of a language are, from the root of the site."""
    return "" if lang == "en" else lang.lower() + "/"


def address(lang, path=""):
    """The address of a page; `path` is the same in every language."""
    return PAGE + home_of(lang) + path


def page_language(url):
    """(language, path) of an address of this site."""
    rest = url[len(PAGE):]
    for lang in LANGS:
        if lang != "en" and rest.startswith(home_of(lang)):
            return lang, rest[len(home_of(lang)):]
    return "en", rest


def localized(url, lang):
    """The same page of this site in another language; other addresses as they are."""
    return address(lang, page_language(url)[1]) if url.startswith(PAGE) else url
