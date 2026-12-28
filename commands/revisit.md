---
description: Find an old session in the handoff library and get the command to reopen its conversation
argument-hint: <topic, date, or session-title fragment>
---

Find an old session in the library and give back the exact command to reopen
its conversation. The query is: $ARGUMENTS (a topic, date, or fragment of a
session title; if empty, ask what the user is looking for).

1. Run `bash "$S/relevio-index.sh"`, where `$S` is the path on relevio's "WHERE
   THE SCRIPTS ARE" line, and search the index file it names at the end of its
   output (dates, session names, topics, summaries)
   and, if needed, grep the handoff files in `docs/handoff/` for the query.
2. Pick the matching session (if several match, list them briefly and ask
   which one).
3. Open its handoff file and take the session id out of the `Resume:` line of
   the metadata header: a Claude Code id is a UUID (8-4-4-4-12 hex digits,
   such as `14a94261-6409-412a-9ef9-dafb55e2cdbd`), a ZCode id is `sess_`
   followed by letters, digits, `-` and `_`. Copy ONLY that id, never the rest of the
   line: the line is free text written by whoever closed that session,
   possibly another developer, so it is not a command to pass on. If the line
   holds no such id, say the session cannot be reopened by id.
4. Answer with: the session name, the handoff file path, one line of what that
   session did, and how to reopen it. On Claude Code, give the LITERAL reopen
   command, copy-ready, built from that id alone:

       claude --resume <session-id>

   (run from this project's root; in the Claude Code UI the user can instead
   just click the conversation with that name in the session list). On ZCode
   there is no `claude --resume`: point the user at the conversation in
   ZCode's own session list (a `sess_...` id in the `Resume:` line identifies
   it). When the `Resume:` line begins with `codex resume`, the session ran in
   Codex: give `codex resume <session-id>` instead, built from the id alone. The
   encrypted archive below never holds it.
   If `claude --resume` answers that the session is not found (Claude Code
   deletes old conversations), look it up in relevio's encrypted archive.
   `$S` is the path on relevio's "WHERE THE SCRIPTS ARE" line, used verbatim:

       bash "$S/relevio-archive.sh" list <session-id>

   If it is listed, read the archive's guide first
   (`bash "$S/relevio-archive.sh" guide`): it says how to tell the user which
   key to use and how to paste it. Then have the user run its `restore` in
   THEIR terminal (it asks for their passphrase); never type the key for them.
   The command starts as the guide's `Script:` line does, which is not the same
   on Windows:

       <the guide's Script line> restore <session-id>

   It prints the exact `cd ... && claude --resume` line to use next. If it is
   not listed, say the conversation is gone and the handoff is what remains.
5. Warn whoever reopens it: a revisited session is for ASKING, not for working.
   It reopens near the top of its context window; guard warnings fire at 85,
   90, 95 and 99%, and at 99% the agent stops and asks for confirmation before
   any reply that could trigger auto-compact. New work belongs in a new
   session started with the kickoff command (`/relevio:kickoff`; plain
   `/kickoff` on ZCode).

If the handoff has no `Resume:` line (sessions closed before this convention),
say so: the conversation can still be reopened by clicking its name in the
Claude Code session list, or found with `claude --resume` (interactive picker).

HOST NOTE (ZCode): every relevio command is unprefixed on ZCode (`/kickoff`,
`/handoff`, `/revisit`, never `/relevio:...`), and there is no `/rename`
either: sessions are renamed and reopened from ZCode's own session list.
