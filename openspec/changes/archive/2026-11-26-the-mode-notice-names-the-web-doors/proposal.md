# Proposal

## Why

This machine has web doors and never tells a run about them. `web_search` and `web_fetch` are installed
machine-wide by `pi-unsloth-webtools`, and sessions use them: measured 2026-11-25 over the 99 session files
under `~/.pi/agent/sessions`, 58 of them carry one of those names on a call entry (396 `web_search`,
462 `web_fetch`), while 25 carry a `curl` or `wget` mention. The standing machine rules tell a run to search
the internet; nothing in the session names the door that answers it.

The text this repository writes about the machine's ready-made doors - the mode message a script-only run is
handed at run start - names none of them. Measured the same day: `bun tools/agent-measure/tool-surface.mjs`
composes that message as 2830 characters in "13 lines covering 25 tool names", with no web name among them,
and the message this session was actually handed reads the same way. The cause is in `workbench.ts`: the
catalog is fed the doors that are hidden from the model plus the foreign doors that are *not declared*, and
`surfaceReading` builds the second set as "registered and not declared". The live tool table of this machine
(2026-11-25, `PI_TOOL_DUMP=/tmp/tool-dump.json pi -e tools/agent-measure/pi-tool-table-probe.mjs --print
--thinking off "ok"`) reports both web doors with exposure `direct` and active, alongside nine other active
foreign doors - `vcc_recall`, `lens_diagnostics`, `symbol_search`, `effective_config`, `project_report`,
`module_report`, `read_symbol`, `read_enclosing`, `pi_lens_activate_tools` - that the message names just as
little. In the script-only mode the harness hides the top-level declaration of an active `direct` tool
(docs/extensions.md, "Tool Exposure", and the loadout rule the extension's own comment cites), so such a
door reaches the model only as text inside the `codemode` tool's description: a schema entry, not a door with
a job and a tag.

## What Changes

- The catalog the mode message carries is built from every ready-made door the process reports - this
  repository's own or another extension's, declared or not - with the harness's own builtins left out for the
  reason the file already states: the message names the shell work they stand in for.
- A catalog line names the web doors as a kind of work, with the shape a script writes for each and the shell
  work they take over: a URL pulled with `curl` or `wget`, a search engine swept by hand.
- Two doors this machine reports that no tag covers today - `lens_diagnostics` and `pi_lens_activate_tools` -
  get lines, so the "no tag covers" tail names nothing on this machine.
- The message's price is quoted on both sides of the change, which is what `agent-tool-review` asks of a
  pointer chosen between wording and declaring. This change declares no door to the model.
- A process that reports no web door is handed no web line: the catalog stays built from what the process
  reports, not from a name list of what a web-capable machine usually has.

## Capabilities

### New Capabilities

None. The work belongs to `agent-tool-review`, which already governs the catalog the mode message carries.

### Modified Capabilities

- `agent-tool-review`: the requirement "The mode message names what a ready-made tool replaces in the shell"
  is rewritten so that the catalog covers a ready-made door whether or not the harness declares it to the
  model, and names the shape this machine has - a declared door whose declaration the script-only mode puts
  inside the script tool's own description.

## Impact

- `tools/agent-extensions/workbench.ts` - `surfaceReading` (which reported doors reach the catalog),
  `TOOL_CATALOG`, `TOOL_SHAPES`, and the catalog lines `modeNoticeText` composes.
- `tools/agent-extensions/mode-notice-catalog.test.mjs` - the cases that go red against today's filter, and
  the character figure the message costs over this machine's door set.
- `tools/agent-measure/tool-surface.mjs` - the composed figure for a machine that reports foreign doors.
- `BACKLOG.md` - Q5 ("a run does not know it has web tools") recorded closed with the numbers it closed on.
