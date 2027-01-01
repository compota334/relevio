#!/usr/bin/env python3
"""Record a real Claude Code session in a pseudo-terminal as asciicast v2.

record.py <project dir> <pane folder> <out.cast> <step> [<step> ...]

Opens `claude --permission-mode auto` in <project dir>, with relevio's pane, and does
each step. "say: ..." types a prompt and waits until the screen stops changing.
"keys: ..." presses keys one by one, left and right among them. Fails loud if a
permission prompt shows up, since nobody is there to answer it. Used by make-gif.sh.

A marker ("m") goes where somebody who looks needs time to read, and one named "work"
where the agent begins to: render.py holds the first and speeds up the second.
"""
import codecs
import fcntl
import json
import os
import pty
import re
import select
import signal
import struct
import sys
import termios
import time

COLS, ROWS = 110, 42
# Markers a Claude Code launched from inside another Claude session inherits;
# with them the child turns transcript saving off and says so on screen.
PARENT_MARKERS = ("CLAUDE_CODE_CHILD_SESSION", "CLAUDECODE", "CLAUDE_CODE_SESSION_ID",
                  "CLAUDE_CODE_HOST_SESSION_ID", "CLAUDE_PID")
# With a key in the environment the session is paid by use, and its first screen says so.
KEYS = ("ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL")

if len(sys.argv) < 5:
    sys.exit("usage: record.py <project dir> <pane folder> <out.cast> <step> [<step> ...]")
cwd, pane, out, steps = sys.argv[1], sys.argv[2], sys.argv[3], sys.argv[4:]
for step in steps:
    if step.split(": ")[0] not in ("say", "keys"):
        sys.exit("record.py: a step begins with say or keys: " + step)

pid, fd = pty.fork()
if pid == 0:
    os.chdir(cwd)
    for k in PARENT_MARKERS + KEYS:
        os.environ.pop(k, None)
    os.environ["TERM"] = "xterm-256color"
    os.environ["COLORTERM"] = "truecolor"
    os.environ["CLAUDE_CODE_NO_FLICKER"] = "0"  # the pane goes over the message and not at the side
    os.execvp("claude", ["claude", "--permission-mode", "auto", "--plugin-dir", pane])

fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", ROWS, COLS, 0, 0))
t0 = time.time()
events = []
tail = b""
# A read can end in the middle of a letter: what is left of it waits for the next one.
text = codecs.getincrementaldecoder("utf-8")("replace")
last_out = time.time()


def save():
    # The cast is a full session transcript: readable by its owner only.
    with os.fdopen(os.open(out, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600), "w") as f:
        f.write(json.dumps({"version": 2, "width": COLS, "height": ROWS,
                            "env": {"TERM": "xterm-256color"}}) + "\n")
        for e in events:
            f.write(json.dumps(e) + "\n")


def pump(timeout):
    global tail, last_out
    if not select.select([fd], [], [], timeout)[0]:
        return False
    try:
        data = os.read(fd, 65536)
    except OSError:
        return True  # the session ended
    events.append([round(time.time() - t0, 4), "o", text.decode(data)])
    tail = (tail + data)[-20000:]
    last_out = time.time()
    return False


def wait_idle(idle, min_s, max_s, label):
    start = time.time()
    while True:
        if pump(0.2):
            return
        # The words of a line can be apart by codes that move the cursor: compared with neither.
        plain = re.sub(rb"\x1b\[[0-9;?]*[A-Za-z]|\s", b"", tail)
        if b"Doyouwanttoproceed" in plain or b"Allowonce" in plain:
            save()
            sys.exit("record.py: a permission prompt appeared during " + label)
        now = time.time()
        if now - start >= min_s and now - last_out >= idle:
            return
        if now - start >= max_s:
            save()
            sys.exit("record.py: the screen never went idle during " + label)


def type_text(s, delay):
    for ch in s:
        os.write(fd, ch.encode())
        t = time.time()
        while time.time() - t < delay:
            pump(0.02)


wait_idle(3, 4, 40, "startup")
# Words are apart by codes that move the cursor, so one of them is looked for.
if b"Login" in tail or b"login" in tail:
    sys.exit("record.py: Claude Code is not signed in. Sign in with: env -u ANTHROPIC_API_KEY claude auth login")
# Trusting a folder is the user's answer, never this script's.
if b"trust" in tail:
    save()
    sys.exit("record.py: Claude Code asks whether it may trust " + cwd + ". Open claude there once and answer it yourself, or record inside a folder you already trust.")


def mark(name):
    events.append([round(time.time() - t0, 4), "m", name])


for step in steps:
    kind, _, what = step.partition(": ")
    if kind == "keys":
        for key in what.split():
            os.write(fd, {"left": b"\x1b[D", "right": b"\x1b[C"}.get(key, key.encode()))
            wait_idle(1, 1, 10, "the key " + key)
            mark("look")
        continue
    command, _, rest = what.partition(" ")
    # A command goes fast: its menu names whatever else this computer has.
    type_text(command + (" " if rest else ""), 0.01 if command.startswith("/") else 0.07)
    if command.startswith("/"):
        wait_idle(0.8, 1, 5, "the command menu")
    type_text(rest, 0.04)
    os.write(fd, b"\r")
    mark("work")
    is_pane = command == "/relevio-panel"
    wait_idle(2 if is_pane else 9, 3 if is_pane else 12, 420, "the answer")
    mark("read")
# The demo ends here, with what it shows: how it closes is not part of it.
save()
os.kill(pid, signal.SIGTERM)
print("record.py: %d events, %d s -> %s" % (len(events), events[-1][0], out))
