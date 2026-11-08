# Design

## D1. The CLI, not MCP, behind the tools

The CLI and the MCP server read the same on-disk index, and the CLI answers a verb in one process spawn measured in
seconds. Going through the CLI costs one declaration per tool instead of seven, drops the `tool_search` round trip for
the 26 undeclared verbs, and keeps the refusal semantics (`@FILE:LINE`, ambiguous address, stale index) which the CLI
and MCP share. MCP stays installed: `~/.pi/agent/mcp.json` is the reader's file, and this change states only what
becomes redundant. Where the MCP path is still used, the 10 802 bytes of declarations remain paid; the measurement in
row 1.1 is the number the reader needs to decide.

## D2. Two tools with a `verb` parameter, not one tool and not 33 tools

A single tool with a 33-value verb enum puts every verb's rules in one description and makes a wrong verb cheap to
make; 33 tools is the MCP situation we are leaving. Two tools split along the line the reader drew - reading and
replacement - because the guidance differs: reading answers "which verb answers this question", replacement answers
"address it or lose your edit". A third small tool (`repo_tool_state`, `repo_tool_update`) carries the version story,
which belongs to neither.

## D3. The extension source belongs to the repository

`~/.pi/agent/extensions/` is outside the repository and the project rule says an edit in someone else's tree is named
and left to the reader. So the source lives at `tools/agent-extensions/repo-index.ts` with
`tools/agent-extensions/install.sh` copying it to `~/.pi/agent/extensions/` and reporting the diff it applied. The
reader runs the installer, or names the agent to run it; either way the reviewed artifact is in the repository diff.

## D4. "Newer" is a revision comparison, not a version comparison

Installed binary: `ripwire 0.6.9 ... built_from=b059ac593`. Latest upstream release: `v0.6.9`, published
2026-10-29. Local clone HEAD: `b059ac593`, 2026-11-05. A version compare would report equality; the honest answer is
`ahead/behind` between the installed build revision and (a) the clone HEAD after a fetch, (b) the release tag.
Build path is the clone's documented one, `CONTRIBUTING.md:26`: `cmake -S . -B build && cmake --build build -j`.
The update never happens inside a request that only asked "is there an update": the tool that answers a question about
state must not be the thing that changes it.

## D5. Output budget

Index answers can be large (`batch` with 16 sub-queries, `explore`). The tool truncates with the CLI's own paging
fields and says what it dropped, so the agent asks a narrower question instead of trusting a half answer. Row 2.6 fixes
the byte ceiling by measurement, not by taste.

## D6. What is testable here, and what is not

This release (1.5.0) ships no extension test harness - `docs/testing.md` is absent and `dist/test/` is absent
(measured 2026-11-08). So the testable part is a pure module: verb-to-argv mapping, argument validation, truncation
decision, revision-gap arithmetic - each under `node --test` with fixtures. The hook registration in the extension is
glue and stays untested; the change says so rather than pretending coverage.

## D7. Failure posture

Every handler fails open: an exception inside the extension returns an error result for its own tool and never blocks
another tool's call. The extension holds no long-lived process; each call spawns the CLI and lets it exit.
