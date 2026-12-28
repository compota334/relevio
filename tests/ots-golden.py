"""relevio: proofs made and read by the OpenTimestamps library itself, for
internal/archive/ots_test.go to compare the program's own reader with.

Usage: python3 ots-golden.py <seed> <how many> > internal/archive/testdata/proofs.json
Needs the opentimestamps package (0.5.0 was used). Nothing here runs in CI.

Each entry has a proof (hex) and what the library says of it: "digest" and "atts"
(the lines relevio's old Python helper printed, sorted), or "bad" when it refuses
it. Half of the proofs are damaged on purpose, one byte or one cut each.
"""
import io
import json
import random
import sys
import warnings

from opentimestamps.core.dubious.notary import EthereumBlockHeaderAttestation
from opentimestamps.core.notary import (BitcoinBlockHeaderAttestation, LitecoinBlockHeaderAttestation,
                                        PendingAttestation, UnknownAttestation)
from opentimestamps.core.op import OpAppend, OpHexlify, OpPrepend, OpReverse, OpSHA1, OpSHA256
from opentimestamps.core.serialize import BytesSerializationContext, StreamDeserializationContext
from opentimestamps.core.timestamp import DetachedTimestampFile, Timestamp

warnings.simplefilter("ignore")
rnd = random.Random(int(sys.argv[1]))


def attestation():
    return rnd.choice([
        lambda: PendingAttestation("https://%s.calendar.opentimestamps.org" % rnd.choice(["alice.btc", "bob.btc", "x"])),
        lambda: BitcoinBlockHeaderAttestation(rnd.choice([0, 127, 128, 16384, rnd.randrange(1, 2**32)])),
        lambda: LitecoinBlockHeaderAttestation(rnd.randrange(2**32)),
        lambda: EthereumBlockHeaderAttestation(rnd.randrange(2**32)),
        lambda: UnknownAttestation(rnd.randbytes(8), rnd.randbytes(rnd.randrange(300))),
    ])()


def grow(node, depth):
    for _ in range(rnd.choice([0, 0, 1, 2])):
        node.attestations.add(attestation())
    for _ in range(rnd.choice([0, 1, 1, 2, 3]) if depth else 0):
        op = rnd.choice([OpSHA256(), OpSHA1(), OpReverse(), OpHexlify(), OpAppend(rnd.randbytes(rnd.randrange(1, 200))), OpPrepend(rnd.randbytes(rnd.randrange(1, 40)))])
        if op not in node.ops and len(node.msg) < 1500:
            grow(node.ops.add(op), depth - 1)
    if not node.ops and not node.attestations:
        node.attestations.add(attestation())


def read(data):
    try:
        proof = DetachedTimestampFile.deserialize(StreamDeserializationContext(io.BytesIO(data)))
    except Exception as e:
        return {"bad": type(e).__name__}
    lines = []
    for msg, att in proof.timestamp.all_attestations():
        if isinstance(att, BitcoinBlockHeaderAttestation):
            lines.append("bitcoin %d %s" % (att.height, msg[::-1].hex()))
        elif isinstance(att, PendingAttestation):
            lines.append("pending %s" % att.uri)
    return {"digest": proof.file_digest.hex(), "atts": sorted(lines)}


out = []
for i in range(int(sys.argv[2])):
    root = Timestamp(rnd.randbytes(32))
    grow(root, rnd.randrange(1, 6))
    ctx = BytesSerializationContext()
    DetachedTimestampFile(OpSHA256(), root).serialize(ctx)
    data = bytearray(ctx.getbytes())
    if i % 2:
        at = rnd.randrange(31, len(data))
        if rnd.random() < 0.3:
            data = data[:at]
        else:
            data[at] = rnd.choice([0, 0xff, 8, 0xf0, data[at] ^ 1, rnd.randrange(256)])
    out.append({"proof": bytes(data).hex(), **read(bytes(data))})
json.dump(out, sys.stdout, indent=0)
