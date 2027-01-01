#!/usr/bin/env python3
"""Record a real Claude Code session in a pseudo-terminal as asciicast v2.

record.py <project dir> <out.cast> <prompt>

Opens `claude --permission-mode auto` in <project dir>, types <prompt>, waits
until the screen stops changing, then types /exit. Fails loud if a permission
prompt shows up, since nobody is there to answer it. Used by make-gif.sh.
"""
import fcntl
import json
import os
import pty
import select
import struct
import sys
import termios
import time

COLS, ROWS = 110, 34
# Markers a Claude Code launched from inside another Claude session inherits;
# with them the child turns transcript saving off and says so on screen.
PARENT_MARKERS = ("CLAUDE_CODE_CHILD_SESSION", "CLAUDECODE", "CLAUDE_CODE_SESSION_ID",
                  "CLAUDE_CODE_HOST_SESSION_ID", "CLAUDE_PID")
# With a key in the environment the session is paid by use, and its first screen says so.
KEYS = ("ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL")

if len(sys.argv) != 4:
    sys.exit("usage: record.py <project dir> <out.cast> <prompt>")
cwd, out, prompt = sys.argv[1:]

pid, fd = pty.fork()
if pid == 0:
    os.chdir(cwd)
    for k in PARENT_MARKERS + KEYS:
        os.environ.pop(k, None)
    os.environ["TERM"] = "xterm-256color"
    os.environ["COLORTERM"] = "truecolor"
    os.execvp("claude", ["claude", "--permission-mode", "auto"])

fcntl.ioctl(fd, termios.TIOCSWINSZ, struct.pack("HHHH", ROWS, COLS, 0, 0))
t0 = time.time()
events = []
tail = b""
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
    events.append([round(time.time() - t0, 4), "o", data.decode("utf-8", "replace")])
    tail = (tail + data)[-20000:]
    last_out = time.time()
    return False


def wait_idle(idle, min_s, max_s, label):
    start = time.time()
    while True:
        if pump(0.2):
            return
        if b"Do you want to proceed" in tail or b"Allow once" in tail:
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
# Trusting a folder is the user's answer, never this script's.
if b"trust" in tail:
    save()
    sys.exit("record.py: Claude Code asks whether it may trust " + cwd + ". Open claude there once and answer it yourself, or record inside a folder you already trust.")
command, _, rest = prompt.partition(" ")
type_text(command + (" " if rest else ""), 0.09)
wait_idle(0.8, 1, 5, "the command menu")
type_text(rest, 0.05)
os.write(fd, b"\r")
wait_idle(10, 30, 420, "the answer")
type_text("/exit", 0.09)
wait_idle(0.8, 1, 5, "the command menu")
os.write(fd, b"\r")
wait_idle(2, 2, 15, "exit")
save()
try:
    os.kill(pid, 15)
except ProcessLookupError:
    pass
print("record.py: %d events, %.0f s -> %s" % (len(events), events[-1][0], out))
