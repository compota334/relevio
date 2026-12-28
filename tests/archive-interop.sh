#!/usr/bin/env bash
# relevio: an archive made by the bash versions of relevio (up to v0.26) must open
# and go on working with the program, and the reverse. The bash version comes from
# git, at the last commit that had it, and encrypts with the real age.
#
# Usage: archive-interop.sh <relevio-archive.sh>
# Every line says PASS or FAIL. Exit 77 when it cannot run, with the reason.
set -uo pipefail
NEW="$1"; REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LAST_BASH=5d615292bcdd29d95703c4cb12d5f2bddc5d3d9d
for p in age age-keygen jq python3; do command -v "$p" >/dev/null 2>&1 || { echo "$p is not installed"; exit 77; }; done
[ "${BASH_VERSINFO[0]}" -ge 4 ] || { echo "the bash version needs bash 4"; exit 77; }
t="$(mktemp -d)"; trap 'rm -rf "$t"' EXIT
mkdir -p "$t/old/scripts" "$t/old/hooks"
for f in relevio-archive.sh relevio-archive-remote.sh relevio-archive-stamps.sh relevio-handoffs-lib.sh; do
  git -C "$REPO" show "${LAST_BASH}:scripts/$f" > "$t/old/scripts/$f" 2>/dev/null || { echo "the bash version is not in this clone's history"; exit 77; }
done
git -C "$REPO" show "${LAST_BASH}:hooks/session-start.sh" > "$t/old/hooks/session-start.sh"
OLD="$t/old/scripts/relevio-archive.sh"

FAILURES=0
check() { if [ "$2" = "$3" ]; then echo "  PASS  $1"; else echo "  FAIL  $1 (expected '$3', got '$2')"; FAILURES=$((FAILURES + 1)); fi; }
has() { grep -q -- "$2" <<<"$1" && echo yes || echo no; }

age-keygen 2>/dev/null > "$t/rec.key"
key() { grep '^AGE-SECRET-KEY' "$t/rec.key"; }
# run <script> <home> <claude folder> <command>
run() {
  local script="$1" home="$2" claude="$3"; shift 3
  RELEVIO_HOME="$home" CLAUDE_CONFIG_DIR="$claude" RELEVIO_TEST_INSECURE_KEYS=1 \
    RELEVIO_TEST_RECOVERY_IDENTITY="$t/rec.key" RELEVIO_TEST_STABLE_WAIT=0 bash "$script" "$@"
}
old_file() { touch -d '1 hour ago' "$@" 2>/dev/null || touch -t 202601010000 "$@"; }
s1=11111111-0000-4000-8000-000000000001; s2=22222222-0000-4000-8000-000000000002

# both <first name> <first script> <second name> <second script>: an archive made
# by the first goes on with the second.
both() {
  local n="$1 to $3" a="$2" b="$4" d="$t/$1" out h c p
  h="$d/home"; c="$d/cc"; p="$c/projects/-p"
  mkdir -p "$p/$s1/subagents" "$d/cloud" "$d/work dir"
  printf '{"cwd":"%s","version":"2.1.1"}\n{"n":"uno"}\n' "$d/work dir" > "$p/$s1.jsonl"
  echo side > "$p/$s1/subagents/a.txt"
  # A name over 100 bytes, which the two tar programs write each in its own way.
  echo long > "$p/$s1/subagents/$(printf 'n%.0s' $(seq 150)).txt"
  printf '{"cwd":"%s"}\n' "$d/work dir" > "$p/$s2.jsonl"
  old_file $(find "$p" -type f)
  key | run "$a" "$h" "$c" setup >/dev/null 2>&1
  run "$a" "$h" "$c" backfill >/dev/null 2>&1
  # A generation, so there is one of each kind of name.
  printf '{"cwd":"%s","again":1}\n' "$d/work dir" > "$p/$s2.jsonl"; old_file "$p/$s2.jsonl"
  run "$a" "$h" "$c" sync --all >/dev/null 2>&1
  run "$a" "$h" "$c" remote set folder "$d/cloud" >/dev/null 2>&1
  run "$a" "$h" "$c" push >/dev/null 2>&1
  cp -R "$p" "$d/orig"; cp "$h/index.tsv" "$d/index"
  check "$n: made (2 active, 1 generation, sealed twice, sent)" \
    "$(grep -c '^active' "$h/index.tsv"):$(grep -c '^superseded' "$h/index.tsv"):$(grep -c . "$h/keys/recipients.mac"):$(sed -n 's/^state //p' "$h/remote.status")" "2:1:2:ok"

  out="$(run "$b" "$h" "$c" status 2>&1)"
  check "$n: status reads it all" "$(has "$out" 'archived: 2 session(s)'):$(has "$out" '1 older generation'):$(has "$out" 'last push: ok'):$(has "$out" 'CANNOT READ')" "yes:yes:yes:no"
  run "$b" "$h" "$c" sync --all >/dev/null 2>&1
  check "$n: nothing changed, so nothing is archived or sent again" \
    "$(sed -n 's/^counts //p' "$h/status"):$(cmp -s "$h/index.tsv" "$d/index" && echo same):$(sed -n 's/^message //p' "$h/remote.status")" "archived 0 skipped 2 deferred 0 failed 0:same:sent 0"
  check "$n: keys check opens the canary and accepts both seals" \
    "$(has "$(run "$b" "$h" "$c" keys check 2>&1)" 'sealed and intact'):$(has "$(key | run "$b" "$h" "$c" keys check --recovery 2>&1)" 'sealed and intact')" "yes:yes"
  check "$n: verify accepts the copy" "$(run "$b" "$h" "$c" verify >/dev/null 2>&1; echo $?)" "0"
  rm -rf "$p"; mkdir -p "$p"
  run "$b" "$h" "$c" restore "$s1" >/dev/null 2>&1
  key | run "$b" "$h" "$c" restore "$s2" --recovery >/dev/null 2>&1
  check "$n: restore gives every byte back, with either key" "$(diff -r "$p" "$d/orig" >/dev/null && echo same)" "same"

  echo '{"more":1}' >> "$p/$s1.jsonl"; old_file "$p/$s1.jsonl"
  run "$b" "$h" "$c" sync --all >/dev/null 2>&1
  check "$n: a conversation that grew is archived over its bundle" \
    "$(sed -n 's/^counts //p' "$h/status" | cut -d' ' -f1-2):$(grep -c "$s1" "$h/index.tsv")" "archived 1:1"
  # And back: the first one takes what the second left.
  cp "$p/$s1.jsonl" "$d/grown"; rm -rf "$p"; mkdir -p "$p"
  run "$a" "$h" "$c" restore "$s1" >/dev/null 2>&1
  check "$n: ... and the first version restores that one" "$(cmp -s "$p/$s1.jsonl" "$d/grown" && echo same)" "same"
  check "$n: ... finds the copy as the second left it" \
    "$(run "$a" "$h" "$c" verify >/dev/null 2>&1; echo $?):$(has "$(run "$a" "$h" "$c" push 2>&1)" '0 bundle(s) sent')" "0:yes"
  check "$n: ... and age itself opens every bundle" \
    "$(find "$h/archive" -name '*.age' | while IFS= read -r f; do age -d -i "$t/rec.key" "$f" 2>/dev/null | tar -tzf - | head -1; done | sort | uniq -c | tr -s ' ')" " 3 MANIFEST"

  mkdir -p "$d/cc2/projects"
  local one=--only-recovery; [ "$b" = "$NEW" ] || one=--recovery  # the bash one asked for one key
  key | run "$b" "$d/home2" "$d/cc2" pull folder "$d/cloud" "$one" >/dev/null 2>&1
  check "$n: pull brings the whole copy to a new machine" \
    "$(find "$d/home2/archive" -name '*.age' | grep -c .):$(cmp -s "$h/index.tsv" "$d/home2/index.tsv" && echo same)" "3:same"
  key | run "$b" "$h" "$c" keys reset >/dev/null 2>&1
  check "$n: after keys reset the first version still opens it all" \
    "$(has "$(run "$a" "$h" "$c" keys check 2>&1)" 'sealed and intact'):$(run "$a" "$h" "$c" verify >/dev/null 2>&1; echo $?)" "yes:0"

  # A lock is one lock for both.
  mkdir "$h/lock"; sleep 30 & local lp=$!; echo "$lp" > "$h/lock/pid"
  echo z >> "$p/$s1.jsonl"; old_file "$p/$s1.jsonl"; cp "$h/index.tsv" "$d/index"
  run "$b" "$h" "$c" sync --folder -p >/dev/null 2>&1
  check "$n: a live lock is respected" "$(cmp -s "$h/index.tsv" "$d/index" && echo same)" "same"
  kill "$lp" 2>/dev/null; wait "$lp" 2>/dev/null

  # The passphrase, typed in a real terminal, with no test gate.
  printf 'interop pass phrase\n' > "$t/pass"
  local pty=(python3 "$REPO/tests/pty-drive.py" --pass-file "$t/pass" --log "$t/log" --timeout 90 --)
  RELEVIO_HOME="$d/real" CLAUDE_CONFIG_DIR="$d/cc3" "${pty[@]}" bash "$a" setup >/dev/null
  check "$n: a passphrase set by the first opens with the second" \
    "$(RELEVIO_HOME="$d/real" CLAUDE_CONFIG_DIR="$d/cc3" "${pty[@]}" bash "$b" keys check | tail -1)" "pty-drive: exit=0 passphrase_prompts=1 recovery_prompts=0"
  check "$n: ... and with age itself" \
    "$("${pty[@]}" age -d -o "$t/main.txt" "$d/real/keys/main.age" | tail -1):$(grep -c '^AGE-SECRET-KEY-1' "$t/main.txt")" "pty-drive: exit=0 passphrase_prompts=1 recovery_prompts=0:1"
  rm -f "$t/main.txt"
}
both bash "$OLD" program "$NEW"
both program "$NEW" bash "$OLD"
[ "$FAILURES" -eq 0 ]
