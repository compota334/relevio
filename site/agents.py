"""What AI agents read: the Markdown version of every page, and the llms.txt
(llmstxt.org) and llms-full.txt of every language."""
import re

from config import GROUPS, LANGS, REPO, address
from render import FENCE, LINK, plain
from sources import PARTS, web


def absolute(md, lang):
    return re.sub(LINK, lambda m: "[%s](%s)" % (m.group(1), web(m.group(2), lang)), md)


def demote(md):
    """Move ## headings down a level, outside code blocks only."""
    out, fence = [], False
    for line in md.split("\n"):
        if line.strip().startswith(FENCE):
            fence = not fence
        out.append("#" + line if not fence and line.startswith("## ") else line)
    return "\n".join(out)


def grouped(lang, posts, head):
    """The articles as Markdown lists, each group under a `head` heading."""
    out = []
    for group, slugs in GROUPS.items():
        mine = [a for a in posts if a["slug"] in slugs]
        if mine:
            out.append("%s %s\n\n%s" % (head, LANGS[lang]["group_" + group], "\n".join(
                "- [%s](%s): %s" % (a["title"], a["url"], a["description"]) for a in mine)))
    return out


def home_md(lang, doc, posts):
    words = LANGS[lang]
    return "\n\n".join(
        ["# relevio", absolute(doc["lead"], lang)]
        + ["## %s\n\n%s" % (words[name], absolute(doc["text"][name], lang)) for name in PARTS]
        + ["## " + words["faq"]] + ["### %s\n\n%s" % (q, absolute(md, lang)) for q, _, _, md in doc["faq"]]
        + ["## " + words["articles"]] + grouped(lang, posts, "###")) + "\n"


def index_md(lang, posts):
    words = LANGS[lang]
    return "\n\n".join(["# " + words["articles_title"], words["articles_intro"]] + grouped(lang, posts, "##")) + "\n"


def article_md(a):
    return "# %s\n\n> %s\n\n%s, %s\n\n%s\n" % (a["title"], a["description"], a["url"], a["updated"], a["markdown"])


def llms(lang, doc, posts):
    """(llms.txt, llms-full.txt). The first is what somebody who chooses a tool
    for a person needs, how to install it first and its limits included. The
    second adds the text of the FAQ and the articles, so that an agent can
    answer from it without reading HTML."""
    words, home = LANGS[lang], address(lang)
    needs = doc["text"]["quick"].split("\n\n")[0]
    short = "\n\n".join([
        "# relevio",
        "> " + plain(doc["lead"]),
        "%s\n\n```\n%s\n```" % (words["agent_install"], "\n".join("claude " + c[1:] for c in doc["commands"])),
        absolute(needs, lang),
        *("## %s\n\n%s" % (words[name], absolute(doc["text"][name], lang))
          for name in ("works", "not_for", "get", "shared", "changes", "compare")),
        "## %s\n\n" % words["agent_more"] + "\n".join("- [%s](%s)" % one for one in (
            (words["agent_home"], home + "index.md"),
            (words["articles_title"], home + "articles/index.md"),
            (words["agent_full"], home + "llms-full.txt"),
            ("GitHub", REPO))),
        "## %s\n\n" % words["agent_languages"] + "\n".join(
            "- [%s](%sllms.txt)" % (LANGS[one]["name"], address(one)) for one in LANGS if one != lang),
    ]) + "\n"
    # Each question and each article sits under its own ## title; an article's
    # own ## headings move down a level, so that the outline stays clear.
    full = short + "".join("\n## %s\n\n%s\n" % (plain(q), absolute(md, lang)) for q, _, _, md in doc["faq"]) + "".join(
        "\n## %s\n\n%s\n\n%s\n" % (a["title"], a["url"], demote(a["markdown"])) for a in posts)
    return short, full
