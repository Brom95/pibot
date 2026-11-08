# Design

## D1. The CLI, not MCP, behind the tools

The CLI answers a verb in one process spawn. Measured on this repository 2026-11-08
(`tools/measure/ripgwire-verb-latency.sh`): warm `for` 0.74 s, `callers` 0.29 s, `grep` 0.26 s, a `--batch` of eight
1.42 s, an address edit 0.02 s - and a cold first call **19.24 s**, because the CLI's index cache had to be built or
revalidated. The cache lives outside the repository: after the whole measurement run, `git status` showed nothing but
the new `tools/`, and no `.ripwire/` directory appeared. Going through the CLI costs one declaration per tool instead of seven, drops the `tool_search` round trip for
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

The reader fixed the shape of that door on 2026-11-08: extension installation is **part of pibot's own `install.sh`**,
**optionally disabled**, and **each extension installable on its own**. So `install.sh` grows one step that calls
`tools/agent-extensions/install.sh`, with two switches in the installer's existing long-flag style -
`--no-agent-extensions` to skip the step, `--extension <name>` (repeatable) to install one named extension and nothing
else - and one script answering both doors, so a full daemon install and a single-extension install cannot drift apart.
`install.sh` today is 186 lines and knows only `-n/--non-interactive` and `-h/--help`; the new flags follow that shape.

## D4. "Newer" is a revision comparison, not a version comparison

Installed binary: `ripwire 0.6.9 ... built_from=b059ac593`. Latest upstream release: `v0.6.9`, published
2026-10-29. Local clone HEAD: `b059ac593`, 2026-11-05. A version compare would report equality; the honest answer is
`ahead/behind` between the installed build revision and (a) the clone HEAD after a fetch, (b) the release tag.
Build path is the clone's documented one, `CONTRIBUTING.md:26`: `cmake -S . -B build && cmake --build build -j`.
The update never happens inside a request that only asked "is there an update": the tool that answers a question about
state must not be the thing that changes it.

## D5. Output budget

Index answers are large, measured 2026-11-08: a warm `for` lens on this repository is **38 172 bytes**, a
`--batch` of eight sub-queries **47 806 bytes**, one `grep` 18 621 bytes, one `callers` answer 1 166 bytes. The tool truncates with the CLI's own paging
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

## D8. The answer bound, fixed by measurement (row 2.6)

The ceiling is 24 000 bytes, chosen against the answer sizes row 1.3 measured in this repository on 2026-11-08 with
tools/measure/ripgwire-verb-latency.sh: edit 1 042 B, callers 1 166 B, grep 18 621 B, for 38 172 B, a batch of 8
lookups 47 806 B. So the ceiling sits at roughly half of the biggest answer seen: a single ordinary lookup arrives
whole and uncut, and only the largest lenses - the task lens with its folded bodies, and a big batch - ever reach the
notice line. It is a knob, not a constant: PIBOT_REPO_INDEX_MAX_BYTES overrides it, and the number is handed to the
pure module by the extension, so no test waits on a production-sized answer to exercise a cut.

A sweep splits the same bound: each part gets floor((ceiling - 320 * parts) / parts), where 320 B per part is the
worst case for the framing line and the summary line. One lookup therefore keeps 23 680 B of answer, and the notice
that follows a cut is under 210 B - the kept answer stays below the ceiling by more than the paging line needs, which
is what this row's Verify asks for. A sweep whose per-part share would fall under 400 B is refused with the number of
lookups that does fit, rather than answering five questions with five unreadable fragments.

The notice is inside the budget, not added after it: truncateAnswer shrinks the head until the returned byte count
fits, names kept and dropped counts and the way out (--limit, --offset, --top-k, --token-budget), and refuses a
ceiling too small to hold both an answer and its own line. A cut is never made inside a character.
