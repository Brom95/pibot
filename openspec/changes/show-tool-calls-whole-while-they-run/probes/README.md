# Live samples of what pi reports about a tool call

These files are pi's own words about a tool call - the call opening and the call closing - recorded
verbatim. They belong to `show-tool-calls-whole-while-they-run`, and they came from the change this
one replaces (`readable-codemode-tool-output`, removed 2026-11-10 at the reader's word): the
measurement outlived the plan it was taken for.

They are here because the presentation is written against what arrives, not against what the
documentation describes, and the two differ in the ways listed at the foot of this file.

## How a sample is taken

Nothing is installed. The probe registers two event handlers and writes one JSON line per event, and it
writes only when `PI_PROBE_TOOL_RESULT_OUT` names a file - a probe that writes on its own is a side
effect in every run of whoever has it loaded.

```bash
PI_PROBE_TOOL_RESULT_OUT=$PWD/openspec/changes/show-tool-calls-whole-while-they-run/probes/sample-<what>-<date>.jsonl \
  pi -p --no-session -e $PWD/openspec/changes/show-tool-calls-whole-while-they-run/probes/tool-execution-end.ts \
  "<prompt asking for exactly the calls named there>"
```

`-e` loads the probe for that one invocation. The 2026-11-10 samples were taken against the pi the
machine carries (`~/.pi/agent/install/current-version` → `1.5.1`).

One trap, measured: with `--no-extensions` the nested run has only `read`, `bash`, `edit`, `write` -
codemode comes from an extension, so a codemode sample needs the flag left off, and the model then has
the machine's own extensions loaded.

## What the two files hold

| file | calls |
|---|---|
| `sample-bash-2026-11-10.jsonl` | a clean shell call, a call whose output was cut, a call that exited 2 |
| `sample-codemode-2026-11-10.jsonl` | a script that made a nested call and returned one part, a script that returned one part |
| `sample-failed-2026-11-10.jsonl` | a script that threw, a script that threw after logging, and a `read` call |

## What the opening side carries

- `tool_execution_start` carries `toolCallId`, `toolName` and `args`, and `args` is the **whole**
  argument object the call was made with: `{"command": "seq 1 4000"}` for the shell, `{"code": "…"}`
  for a script. Nothing in it is truncated: the samples carry a script of 116 characters and a
  `read` call's path in full. So the reader can be given the call exactly as the agent wrote it, and
  every shortening of it between this event and the chat is the bridge's own doing.
- One sample records the model handing a codemode script to `bash` as its `command`. A rendering that
  keeps only the argument it recognises is not distinguishable, in the chat, from a rendering that
  understood the call: what the reader needs is the argument as it came.

## What they say that the documentation does not

- `result` is an **object**, `{content: [{type: text, text: ...}], structuredContent?, details?, isError?}`;
  the adapter hands it to the presentation as its JSON, which is what `ParseScriptResult` receives.
- For `bash`, `structuredContent.output` is the **whole** output (`18893` bytes for the `seq 1 4000`
  sample) while `content[0].text` is the **window pi gave the model** (the last `2000` lines, `9999`
  bytes, ending in a line naming `/tmp/pi-bash-<id>.log`). `structuredContent.truncated` reads `false` in
  that same sample. The truncation is recorded in `details.truncation` - `truncated: true`,
  `truncatedBy: "lines"`, `totalLines: 4000`, `outputLines: 2000`, `maxLines: 2000`, `maxBytes: 51200` -
  and the file holding the full text is `details.fullOutputPath`. A parser that read only the documented
  `truncated` / `full_output_path` keys would present a 2000-line window as if it were the whole result.
- For `codemode`, `content[0].text` is the header (`Script completed`, `Wall time 0.1 seconds`, `Output:`)
  and the parts follow in later `content` items - with the console block **inside** one of them
  (`first item\n<console_output>\nprobe-console-line\n</console_output>`), not in an item of its own.
  `details.calls[]` names the calls the script made with `{id, name, args, status, durationMs}`.
- A nested call carries `parentToolCallId` on both its start and its end, and its `toolCallId` is
  `<parent id>/<n>` (`call_a2a6c96eb24f498f9b61ed5f/1` in the sample). The parent's own end event names
  no parent. So the rule "a call another tool made is not a tool block of its own in the chat" has a
  field to decide it, and `pairToolResultByID` would not match it anyway.
- `durationMs` is on the end event for every finalized call measured here (`9`, `21`, `26`, `27`, `72` ms).
- The **bridge journal holds no payload**: `handleEvent` writes
  `pibot: agent event chat=… type="tool_execution_end"` and nothing beside it
  (`internal/pi/journal.go`, `internal/pi/manager.go`). So the journal is not a place where the whole
  text of a call can be looked up; a note about text left out of a message cannot point there.
