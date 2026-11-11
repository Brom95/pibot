# Design

## D1. One tool with an action parameter

OpenSpec's questions differ in payload but not in kind: one CLI invocation, one answer. A single tool with an
`action` parameter keeps one declaration where MCP ripwire needs seven, and the action names are the CLI's own words,
so the agent does not learn a second vocabulary. Where ripwire splits into two tools (change
`ripwire-carries-code-reading-and-replacement`, D2), the difference is that reading and replacing carry different
guidance; here one guidance covers all actions.

## D2. Row close requires the evidence the row demands

The project rule says a row closes when its Verify line is satisfied, and the repository's own practice is an indented
note under the ticked row carrying measured numbers ("Measured 2026-11-06: 38 448 lines..."). So the close call
requires an evidence string, writes it as that note, and refuses without it. This is the deterministic half of the
rule "a row is never ticked to make a report look finished": the tick without evidence becomes impossible to write by
accident. Whether the evidence actually satisfies the Verify line stays the agent's and the reader's judgement - the
tool holds the shape, not the meaning.

## D3. The wrapper never writes anything else

Task rows are the only file the wrapper writes. Proposals, spec deltas and design files stay the agent's writing, so
that the planning boundary of `openspec-propose` - artifacts now, implementation only after a new request - keeps
meaning something a tool did not dissolve.

## D4. Counting lives in the wrapper, not in the CLI

`openspec status` reports artifact states, not row counts; the project's completion criterion is a row count. So the
wrapper counts rows itself from the file it read, in the same call that read it, and stamps the answer with the file
and the counts read. The alternative - telling the agent to run `grep -c` - is what this change removes.

## D5. Where the source lives

Same pattern as the ripwire change: `tools/agent-extensions/openspec.ts` in the repository, installed by
`install.sh` into `~/.pi/agent/extensions/`, because that directory is the reader's tree and the reviewed artifact
must be in the repository diff.

## D6. Update channel

Installed `1.15.0` (binary dated 2026-10-26), upstream `v1.16.1` published 2026-11-07, update path
`openspec install [version]` per the CLI's own help. The state answer compares them. An update replaces
`~/.local/bin/openspec` while the running agent may be mid-task on the old version, so the plan is reported and the
install happens only on the reader's named word; the answer after an install names the version before and after.

## D7. What is testable

No extension test harness ships in this release (measured: no `docs/testing.md`, no `dist/test/`). The pure part -
action-to-argv map, row parsing and counting, the evidence-required refusal, the version comparison - is a module under
`node --test` with fixtures taken from this repository's own `tasks.md` files. The registration glue stays untested,
and the change says so.
