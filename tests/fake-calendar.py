#!/usr/bin/env python3
"""A pretend OpenTimestamps calendar and Bitcoin explorer, for tests/install.sh:
no test talks to the real ones.

Usage: fake-calendar.py <folder>     writes its port in <folder>/port
  POST [/x]/digest             a pending attestation; one line in <folder>/asked
  GET  [/x]/timestamp/<hex>    its block, once <folder>/confirm exists
  GET  /api/..., /bad/...      an explorer that agrees, and one that does not
With <folder>/down there, the calendars answer 503.
"""
import hashlib
import json
import os
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

here = sys.argv[1]
PENDING, BITCOIN = bytes.fromhex("83dfe30d2ef90c8e"), bytes.fromhex("0588960d73d71901")
blocks = {}   # height -> merkle root
heights = {}  # commitment -> height


def number(v):
    out = b""
    while v > 0x7F:
        out += bytes([v & 0x7F | 0x80])
        v >>= 7
    return out + bytes([v])


def text(b):
    return number(len(b)) + b


def there(name):
    return os.path.exists(os.path.join(here, name))


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def answer(self, code, body=b""):
        self.send_response(code)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_POST(self):
        self.rfile.read(int(self.headers["Content-Length"]))
        if there("down"):
            return self.answer(503)
        with open(os.path.join(here, "asked"), "a") as f:
            f.write(self.path + "\n")
        uri = "http://" + self.headers["Host"] + self.path[: -len("/digest")]
        # append <salt>, sha256, then the promise.
        self.answer(200, b"\xf0" + text(b"salt") + b"\x08\x00" + PENDING + text(text(uri.encode())))

    def do_GET(self):
        parts = self.path.strip("/").split("/")
        if "timestamp" in parts:
            if there("down") or not there("confirm"):
                return self.answer(503 if there("down") else 404)
            what = bytes.fromhex(parts[-1])
            height = heights.setdefault(what, 900000 + len(heights))
            blocks[height] = hashlib.sha256(b"left" + what).digest()
            return self.answer(200, b"\xf1" + text(b"left") + b"\x08\x00" + BITCOIN + text(number(height)))
        if len(parts) == 3 and parts[0] in ("api", "bad"):
            if parts[1] == "block-height" and int(parts[2]) in blocks:
                return self.answer(200, hashlib.sha256(parts[2].encode()).hexdigest().encode())
            for height, root in blocks.items():
                if parts[1] == "block" and parts[2] == hashlib.sha256(str(height).encode()).hexdigest():
                    shown = root[::-1].hex() if parts[0] == "api" else "00" * 32
                    return self.answer(200, json.dumps({"merkle_root": shown, "timestamp": 1795000000}).encode())
        self.answer(404)


server = HTTPServer(("127.0.0.1", 0), Handler)
with open(os.path.join(here, "port.tmp"), "w") as f:
    f.write(str(server.server_port))
os.replace(os.path.join(here, "port.tmp"), os.path.join(here, "port"))
server.serve_forever()
