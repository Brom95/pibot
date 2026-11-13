---
name: log-diagnosis
description: Check the latest log entries before diagnosing or fixing bugs. Use when the user reports a bug, asks to fix something concrete, or wants to investigate a failure; run it before proposing any fix.
allowed-tools: Bash(journalctl:*), Bash(tail:*), Bash(head:*), Bash(grep:*), Bash(ls:*), Bash(cat:*), Bash(jq:*)
license: MIT
compatibility: Requires systemd user journal access for the pibot service.
# The dispatcher delivers this skill when the reader's words name a broken thing, so the description is not paid for
# in every request. A skill hidden here must declare a trigger - the paired test says so.
disable-model-invocation: true
metadata:
  author: brom
  version: "1.0.0"
  pibot-trigger: phrase:(?:не работает|переста|ошибк|сломал|баг|падает|валится|не отвечает)
---

# Log Diagnosis

Before diagnosing any bug, or before fixing an obvious one, pull the latest log entries. Never skip this step, even if the user already described the failure in detail.

## Procedure

1. **Read the latest entries** for the running daemon:

   ```bash
   journalctl --user -u pibot.service -n 100 --no-pager
   ```

   If the service is not a user unit here, fall back to the process stderr/stdout files or `journalctl -u pibot.service -n 100 --no-pager`.

2. **Scan the child's own voice.** The agent process writes its extensions' one-line messages to its
   error stream, and the bridge copies them into the journal as `pibot: pi stderr pid=<pid>: ...` (change
   `what-an-extension-writes-arrives-in-the-journal`). Before this reached the running binary those lines
   were discarded, so an absent extension line means nothing until the binary is checked.

3. **Scan for error signatures**: lines containing `error`, `err `, `api error`, `ok=false`, `error_code`, `Bad Request`, `can't parse`, `failed`, `timeout`, `panic`.

4. **Correlate**: map the error to the reported symptom. Quote the relevant lines (with timestamps) when forming a hypothesis.

5. **Check the payload**: if the error mentions a JSON field (e.g. `Can't find field "type"`), read the code that builds that payload and verify the field name/type against the API docs in `reference/`.

6. **Decide**: only after step 1-4, state the latest log evidence and propose the fix. If the logs show no error at all, say so explicitly and do not invent a bug.

## Guardrails

- Do not propose or apply a fix before reading the latest logs in this session.
- Do not "fix" something that is already fixed in the source if the running binary is stale — check the binary/service state too.
- If logs are inconclusive, list what was checked and what is still missing.

## When to use

- The user says a bug appeared, is reproducing it, or asks to fix it.
- The user asks "что в логах?" / "check the logs".
- Before any bug-fix turn, invoke this skill.
