"""The small Markdown subset of the site, to HTML: paragraphs, numbered and
bulleted lists (whose items may hold a code block), tables, code blocks,
`code`, **bold** and [links](...), plus ## headings in articles. Anything else
stops the build with the file and line that has it, instead of rendering wrong.
"""
import html
import re
import textwrap

from config import LANGS, fail

LINK = r"\[([^\]]+)\]\(([^)\s]+)\)"
FENCE = "```"
# "text" is something to paste and not a command: its long lines wrap.
CODE = {"": "", "bash": "", "json": "", "text": ' class="wrap"'}


def slug(text):
    """GitHub's heading anchor, so README and page links share fragments."""
    return re.sub(r"[^\w\- ]", "", text.strip().lower()).replace(" ", "-")


def plain(text):
    """The subset reduced to text, for meta tags and structured data."""
    return re.sub(r"`|\*\*", "", re.sub(LINK, r"\1", text))


class Markdown:
    """Renders for one page: `lang` is the language of its buttons, and
    `link` turns the target of a link into the address that the page uses."""

    def __init__(self, lang, link):
        self.lang, self.link = lang, link

    def inline(self, text):
        """The inline subset, escaping everything else."""
        out, pos = [], 0
        for m in re.finditer(r"`([^`]+)`|\*\*(.+?)\*\*|" + LINK, text):
            out.append(html.escape(text[pos:m.start()]))
            if m.group(1) is not None:
                code = m.group(1)
                # A short command stays whole: browsers break a line after a hyphen, and "--resume" is not two words.
                out.append('<code%s>%s</code>' % (' class="whole"' if len(code) <= 24 else "", html.escape(code)))
            elif m.group(2) is not None:
                out.append("<strong>" + self.inline(m.group(2)) + "</strong>")
            else:
                out.append('<a href="' + html.escape(self.link(m.group(4))) + '">' + self.inline(m.group(3)) + "</a>")
            pos = m.end()
        out.append(html.escape(text[pos:]))
        return "".join(out)

    def code_block(self, code, info, source, n):
        if info not in CODE:
            fail("%s line %d: a code block is one of %s, not %s" % (source, n, ", ".join(filter(None, CODE)), info))
        # site.js shows the button: without scripts it could do nothing.
        words = tuple(html.escape(LANGS[self.lang][k]) for k in ("copied", "copy_failed", "copy"))
        return ('<div class="term"><pre%s tabindex="0">%s</pre><button class="copy" type="button" aria-live="polite" hidden '
                'data-copied="%s" data-failed="%s">%s</button></div>' % ((CODE[info], html.escape(code)) + words))

    def table(self, rows, source, n):
        """A Markdown table, whose first row is the heading."""
        cells = [[c.strip() for c in row.strip().strip("|").split("|")] for row in rows]
        if len(cells) < 3 or any(not re.fullmatch(r"-+", c) for c in cells[1]) or len({len(c) for c in cells}) != 1:
            fail("%s line %d: a table needs a heading, a line of dashes and rows of the same width" % (source, n))
        named = cells[0][0] == ""  # no heading over the first column: its cells are the headings of the rows
        head = "".join('<th scope="col">%s</th>' % self.inline(c) if c else "<td></td>" for c in cells[0])
        # On a phone each row is a card, and each cell says which column it is.
        body = "".join("<tr>%s</tr>" % "".join(
            '<th scope="row">%s</th>' % self.inline(c) if named and i == 0 else
            '<td data-label="%s">%s</td>' % (html.escape(plain(cells[0][i])), self.inline(c))
            for i, c in enumerate(row)) for row in cells[2:])
        return "<table><thead><tr>%s</tr></thead><tbody>%s</tbody></table>" % (head, body)

    def blocks(self, lines, start, source, headings=False):
        """Render `lines`, of which the first is number start + 1 of `source`.
        ## headings are taken only with `headings`. Returns (html, the
        paragraphs as plain text, the headings as (id, html))."""
        out, texts, heads, para, items, i = [], [], [], [], [], 0
        kind = None  # "ol" or "ul" while a list is open

        def flush():
            if para:
                text = " ".join(para)
                (items[-1] if items else out).append("<p>" + self.inline(text) + "</p>")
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
                code = textwrap.dedent("\n".join(lines[i + 1:end]))
                (items[-1] if items else out).append(self.code_block(code, stripped[len(FENCE):], source, n))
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
                text = line[3:].strip()
                if not slug(text) or slug(text) in [h[0] for h in heads]:
                    fail("%s line %d: two headings have the same address, or this one has none: %s" % (source, n, text))
                heads.append((slug(text), self.inline(text)))
                out.append('<h2 id="%s">%s</h2>' % heads[-1])
            elif line.startswith("|") and not para:
                close_list()
                end = next((j for j in range(i, len(lines)) if not lines[j].startswith("|")), len(lines))
                out.append(self.table(lines[i:end], source, n))
                i = end
                continue
            elif re.match(r"\s*([*+] |>|\||#)", line) or "![" in line:
                fail("%s line %d: unsupported Markdown for the page: %s" % (source, n, stripped))
            elif stripped:
                para.append(stripped)
            else:
                flush()
            i += 1
        close_list()
        return "".join(out), texts, heads
