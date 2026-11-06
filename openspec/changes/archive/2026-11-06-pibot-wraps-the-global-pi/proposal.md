# Proposal: pibot wraps the global pi, and nothing of ours runs inside it

## Why

The goal experiment measured what happens when this project puts its own code inside the harness. The
supervision script survived the run it was written for: the journal of 2026-11-06 shows the goal
g5131412575-1 with 12 continuations used and no limit, then drain evidence
"drain: waiting up to 4m0s for 1 run(s) in flight" and "giving up on chat 123456789 after 4m18.7s" -
the reader pressed stop, the run ended, and the goal kept the chat busy anyway. The same extension
asked the bridge for terminal chrome it cannot carry, and its widget polling is the largest single
source of the journal flood measured in the change foreign-chrome-flood-is-quiet. The reader own
command list picked up the extension own commands, which is half of what he complained about
(Master 2026-11-06: "мой список команд сессии забит непонятными командами со смайлами вместо
описания").

The reader ruled the direction twice on 2026-11-06 (Master: "не надо goal и вообще не надо плагинов,
удали их все и отмени связанные с ними changes"; "сконцентрируем проект на том, чтобы сделать удобную
и стабильную обертку на харнессом, в данном случае над pi. тащить pi прям в проект тоже больше не
нужды, можем работать с глобальным"). pibot is the wrapper: its work is the transport, the rendering,
the controls and the recovery around the harness, not code that runs inside the harness.

## What Changes

- BREAKING - the repository ships no pi extension. The directory pi-extensions/ is deleted, and with it
  the goal extension that carried /goal, /goal-close, the goal block, the status line and the
  continuation logic.
- BREAKING - five active changes are withdrawn and moved to openspec/changes/archive/ with a banner that
  says why: goal-as-core-concept, goal-close-act-and-abort-recovery, goal-extension-carries-long-runs,
  goal-rides-the-agent-loop, pi-kernel-and-own-extension-set. Their rows are not implemented; the last of
  them held the idea of a pi vendored into this project and an extension set carried under our own name.
- The daemon talks to the pi it finds in the reader's environment through the documented RPC protocol and
  nothing else. It does not install an extension, does not register one in his settings, does not remove
  one, and does not pass an extension path to the process it starts.
- An extension the reader installed himself is his environment. The bridge carries what the protocol
  carries, refuses what this transport cannot render, and names the refusal.
- The command-menu rule keeps its shape and its measurements. After the removal the offer for this project
  is what a fresh live capture answers: 17 commands, 6 of them prompt templates this project ships - the
  six opsx ones - and everything else held back.

## Scope

Out of scope, cancelled rather than postponed: goal semantics, goal budgets, the goal close act, the goal
status line, a pi checkout living inside this repository, an extension set under our own name, and any
supervision that starts a model from outside the agent loop.

In scope and untouched by this retraction: the eight changes still working on the wrapper -
reader-text-steers-the-run, emergency-stop-for-runs, command-menu-carries-this-project,
foreign-chrome-flood-is-quiet, background-work-visibility, carry-agent-questions-to-the-interface,
layered-module-architecture, readable-codemode-tool-output. The question the agent asks the reader stays
a wrapper concern; the ask tool itself moves to its own change, user-ask-asks-the-reader.

## Impact

Deleted: pi-extensions/goal (five files), and with them the goal command pair the menu change measured.
Tests re-anchored: internal/bot/menu_command_curation_test.go stops asserting the goal pair and gains the
capture taken after the removal, so the offer is pinned against what the machine answers now. Comments in
internal/bot/bot.go that named the goal rows are re-pointed at the change that now owns the rule.
New capability: harness-boundary. Related specs touched by name only: telegram-bridge (menu offer evidence),
agent-questions (the ask tool moves out of this change).
Risk: the reader loses /goal and /goal-close in the chat he drives through this bridge. Nothing else in
the daemon read goal state, measured by grep over internal/ - the goal strings in the Go tree are sample
values in tests and two comments.
