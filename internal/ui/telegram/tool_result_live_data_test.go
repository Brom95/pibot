package telegram

// The live shapes, recorded by a probe from a run of the pi this machine carries (2026-11-10, pi 1.5.1;
// probes/README.md of this change states how a sample is taken and what the samples say that the
// documentation does not. Row 3a of readable-codemode-tool-output exists because these are not the
// shapes the prose describes, and the parser is written against the ones that arrive.

// Each constant is the `result` of one recorded tool_execution_end event and nothing beside it:
// that is what the adapter hands on as Block.ResultText, so it is what ReadToolResultShape receives.
// Only the two payloads of the truncated sample are shortened - the "…" stands for bytes no test
// needs - and every key and every number around them is what the probe wrote.

const liveCodemodeNestedCall = "{\"content\":[{\"type\":\"text\",\"text\":\"Script completed\\nWall time 0.1 seconds\\nOutput:\\n\"},{\"type\":\"text\",\"text\":\"first item\\n<console_output>\\nprobe-console-line\\n</console_output>\"}],\"details\":{\"calls\":[{\"id\":\"call_a2a6c96eb24f498f9b61ed5f/1\",\"name\":\"bash\",\"args\":\"{\\\"command\\\":\\\"echo nested-probe-line\\\"}\",\"status\":\"ok\",\"durationMs\":8.388350000001083}]}}"

const liveCodemodeOnePart = "{\"content\":[{\"type\":\"text\",\"text\":\"Script completed\\nWall time 0.0 seconds\\nOutput:\\n\"},{\"type\":\"text\",\"text\":\"one\"}],\"details\":{\"calls\":[]}}"

const liveCodemodeFailed = "{\"content\":[{\"type\":\"text\",\"text\":\"Script failed\\nWall time 0.2 seconds\\nOutput:\\n\"},{\"type\":\"text\",\"text\":\"Script error:\\nError: probe-failure\\n    at <anonymous> (codemode.js:1:39)\\n\\nNo tool calls were made.\"}],\"details\":{\"calls\":[]},\"isError\":true}"

const liveCodemodeFailedWithConsole = "{\"content\":[{\"type\":\"text\",\"text\":\"Script failed\\nWall time 0.0 seconds\\nOutput:\\n\"},{\"type\":\"text\",\"text\":\"<console_output>\\nbefore-failure\\n</console_output>\\nScript error:\\nError: probe-failure-after-output\\n    at <anonymous> (codemode.js:1:70)\\n\\nNo tool calls were made.\"}],\"details\":{\"calls\":[]},\"isError\":true}"

const liveBashClean = "{\"content\":[{\"type\":\"text\",\"text\":\"probe-shell-line\\n\"}],\"structuredContent\":{\"output\":\"probe-shell-line\\n\",\"truncated\":false,\"exit_code\":0,\"wall_time_seconds\":0}}"

const liveBashExited2 = "{\"content\":[{\"type\":\"text\",\"text\":\"/bin/bash: -c: line 1: syntax error near unexpected token `'probe-console-line''\\n/bin/bash: -c: line 1: `console.log('probe-console-line'); const a = await tools.bash({ command: 'echo nested-probe-line' }); return text('first item');'\\n\\n\\nCommand exited with code 2\"}],\"structuredContent\":{\"output\":\"/bin/bash: -c: line 1: syntax error near unexpected token `'probe-console-line''\\n/bin/bash: -c: line 1: `console.log('probe-console-line'); const a = await tools.bash({ command: 'echo nested-probe-line' }); return text('first item');'\\n\",\"truncated\":false,\"exit_code\":2,\"wall_time_seconds\":0},\"isError\":true}"

const liveBashTruncated = "{\"content\":[{\"type\":\"text\",\"text\":\"2001\\n2002\\n2003\\n…\\n4000\\n[… output: /tmp/pi-bash-1cdd7363bd0384e9.log]\"}],\"details\":{\"truncation\":{\"truncated\":true,\"truncatedBy\":\"lines\",\"totalLines\":4000,\"totalBytes\":18893,\"outputLines\":2000,\"outputBytes\":9999,\"lastLinePartial\":false,\"firstLineExceedsLimit\":false,\"maxLines\":2000,\"maxBytes\":51200},\"fullOutputPath\":\"/tmp/pi-bash-1cdd7363bd0384e9.log\"},\"structuredContent\":{\"output\":\"1\\n2\\n3\\n…\\n4000\\n\",\"truncated\":false,\"exit_code\":0,\"wall_time_seconds\":0}}"
