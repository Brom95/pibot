# Proposal: the run reached for a tool it was not given

## Why the bridge changes hands of a fact it already knows

A run can end with its tool request sitting in the assistant text instead of reaching the harness as a call.
The bridge sees that text, strips it, and closes the chat with the line 🛁 "The run wrote its request to you
as text and the bridge never sent it". Both halves of that line are true and neither is useful: the request
named a tool, and the bridge is holding that name.

Measured in this repository's own sessions on 2026-11-08 (files under
`~/.pi/agent/sessions/--media-brom-storage-Projects-personal-pibot--/`):

| Session | Real calls | Messages carrying the markup | The name the run reached for |
|---|---|---|---|
| `2026-11-08T14-14-00-457Z` (the daemon, chat 123456789) | 0 | 17 | `code`, 17 times out of 17; the first one carried `<parameter=arguments>` with a JSON body inside |
| `2026-11-08T15-04-48-160Z` (the Master's fresh daemon session) | 16 `codemode` | 1 | `read`, once, in the middle of a run that went on working afterwards |
| `2026-11-08T14-28-06-257Z` (a console session of this run) | 36 `codemode` | 1 | `tools.write`, never declared at all |

The names in the right-hand column are the whole finding. Every one of them is a name the harness does not
declare in that session. `read` is hidden by `codemode.mode: "only"` in `~/.pi/agent/settings.json`; `code`,
`codecode_mode` and `tools.write` are not tools at all. A declared name comes back as a call: a direct
`POST /v1/chat/completions` against the same model with one declared tool `list_files` returned
`finish_reason: tool_calls`, name `list_files`, arguments `{"path":"/tmp"}`, in 6.9 s.

What is ruled out by measurement, so it is not chased twice:

- **Not the process the daemon starts.** The daemon's child pi runs on `node v26.13.0` (`/usr/local/bin/node`)
  and the console pi on `node v24.22.0`, but the same pi release (1.5.0) under the daemon's node 26 executed
  two real `codemode` calls in a fresh session, each returning `PONG-OK`.
- **Not the model server.** It parses a declared name into `tool_calls` as above.
- **Not the length of the context.** A fork of the failing session failed with 34k tokens in context; a fresh
  session on the same model and the same node worked.
- **Not a stale binary.** The service was restarted at 17:37:44 and the ending repeated at 17:38:31 and 17:38:42.

## What this change does

The bridge already reads the markup: `answerToolCallBlocks` and `EndingKind` in `internal/agent/pi/protocol.go`
recognise the ending, `closingAskChainLimit` already bounds how often the agent is asked for the answer it did
not write. What is missing is the one fact that could end the repetition. Three places hold it silently:

1. the closing line the reader gets says "a request" where it could say which tool;
2. the ask the bridge sends the agent says "re-issue the call in the form this harness takes calls" - the form
   was never the problem, the name was, and an agent told to re-issue re-issues the same name;
3. the journal line says `kind=call_not_executed` and drops the name, so a reader diagnosing from the journal
   cannot see that the run reached for a hidden tool.

## What this change does not do

It does not remove the agent's text from the session. pi 1.5.0 offers no RPC to rewind or delete an entry
(`docs/rpc-commands.md` lists `fork`, `clone`, `get_tree`, `get_entries` and nothing of the kind), so the
markup that already landed stays in the transcript and the bridge has no door to it. The bridge is also not
given a tool list to publish: the ask will say that no tool of that name is declared, and will not invent a
list of names it has not read from the harness.

Whether the habitual names should be declared at all - `codemode.mode: "only"` hides `read`, `bash`, `edit`
and `write`, and `read` is exactly the name the fresh daemon session reached for - is a setting the reader
owns, not code. This change states the measurement and leaves the choice with him.
