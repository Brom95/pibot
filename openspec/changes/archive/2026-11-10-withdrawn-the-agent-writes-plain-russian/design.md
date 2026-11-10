# Design

## D1. The check runs where the agent can still answer

Two boundaries are available: the bridge, which already cleans a machine-detectable class before delivery
(`harnessCallIsWhole`, `internal/bot/bot.go:3608`), and the agent process at `agent_before_settle` - documented as "the
final actionable boundary: it can append session entries and request one continuation". The bridge is later and deafer:
by the time it holds the text, the agent is gone, and only substitution or silence remain. So the check belongs to the
extension, where one continuation is still possible, and it then covers console `pi` sessions as well as Telegram. The
bridge's existing cleanup stays as the last net, not as the guarantee.

## D2. Two layers, and the cheap one carries the guarantee

Layer 1 needs no runtime and decides the classes the reader is willing to enumerate: forbidden wordings, banned
fillers, a fixed misspelling, two subordinate clauses as a heuristic. Layer 2 (LanguageTool) may decide grammar and
wordiness that Layer 1 cannot, but it needs a JRE this machine does not have, and its Russian coverage is unmeasured
here. Adoption of Layer 2 is therefore a measured decision behind the gate of the last requirement, and Layer 1 carries
the guarantee in the meantime. That ordering is the point: the promise does not wait on a download.

## D3. Rules are data, in two files

A base file (global: fillers, fixed misspellings, classes that hold in any project) and a project file (this
repository's reader glossary: "тап", "гейт", "фрейм", "сеттл", "лендить", "пинк", "езда"). Each entry carries: pattern,
class, source (whose word, which date), and the sentence to show the agent when it fires. Keeping rules as data is what
lets the reader add a word today, and lets row 5.4 retire a dead rule next month with its log behind it.

## D4. Log first, ask later

Default: record only. The log is the instrument the whole change depends on, and a switch that demands a rewrite on day
one would train the reader to switch it off. `speech_check` as a tool lets the agent verify a draft voluntarily, which
costs nothing and needs no trust.

## D5. Which text counts as addressed to the reader

The candidate set is each assistant message of the run that carries no tool call - the message the agent offers as its
answer. Whether that matches what the reader actually receives is a fact about the bridge's coalescing, not an
assumption: `openspec/specs/message-slot-coalescing/spec.md` describes how blocks become Telegram messages, and row 2.1
checks the candidate rule against it. A run that ends in a refusal or an apology is still addressed, and is checked.

## D6. Cost and placement of Layer 2

If adopted, LanguageTool runs as a local HTTP server (`dev.languagetool.org/http-server`, `POST /v2/check`) on a
loopback port, started lazily by the extension and reused for the process lifetime. Memory headroom exists: 18 GiB
available of 62 GiB, 56 GiB in cache. Its absence must never delay Layer 1, and "Layer 2 absent" is reported once per
process.

## D7. Testability

This release ships no extension test harness (measured 2026-11-08: `docs/testing.md` absent, `dist/test/` absent). The
checker is therefore a pure module - rule-file parsing, pattern matching with positions, class aggregation, the
two-clause heuristic - under `node --test`, with a fixture corpus built from the agent's own past answers taken from
session files (row 1.2). Every rate quoted in the requirements names the corpus size it was measured on, and the hook
glue stays untested - the change says so instead of pretending coverage.
