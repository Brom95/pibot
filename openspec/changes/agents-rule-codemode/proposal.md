# Proposal: make script-first tool use a project rule

## Why

Every measurement in this repo so far was done faster and with fewer tokens by running one JavaScript batch that calls other tools than by a chain of single calls: three ripwire searches plus a grep in one script instead of four turns. The rule is not written anywhere, so the next session does not know it and pays the cost again. The Master asked for it to become a project rule.

## What changes

- `AGENTS.md` gains a standing rule: use codemode to batch independent tool calls, to chain a measurement whose result feeds the next call, and to filter large output. Single-call turns stay allowed for one file read or one edit.
- The rule names the limits that make it safe: the codemode sandbox has no file system, no network and no Node APIs of its own, so file and shell work goes through the tools it calls; long work is split rather than looped (a script is killed at 200000 characters of generated script text and at a wall-clock cap), and a call cancelled by a bridge restart is not retried blindly because its earlier tool calls were not undone.
- This change writes only `AGENTS.md`. No code, no tests.

## Impact

One docs file. It changes what a future session is required to do, so it must be written before the next non-trivial task, and it is intentionally independent of `layered-module-architecture` so that change stays readable.
