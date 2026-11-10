// Probe (taken while openspec/changes/readable-codemode-tool-output was active, a plan the reader
// replaced the same day): record what pi actually reports for a finished
// tool call, verbatim, so the presentation parser is written against the shape that arrives and not
// against the prose that documents it.
//
// It writes nothing the product reads and registers no tool: two event handlers and one file.
// Take a sample the way probes/README.md states it, with `pi -e` so nothing is installed anywhere.
//
// The path comes from PI_PROBE_TOOL_RESULT_OUT; without it the probe stays silent, because a probe
// that writes when nobody asked is a side effect in every run of whoever has it loaded.

import { appendFileSync } from "node:fs";

const outPath = process.env.PI_PROBE_TOOL_RESULT_OUT || "";

function record(kind: string, ev: any): void {
  if (!outPath) return;
  const row: any = {
    at: new Date().toISOString(),
    kind,
    toolCallId: ev.toolCallId,
    toolName: ev.toolName,
  };
  if (ev.parentToolCallId !== undefined) row.parentToolCallId = ev.parentToolCallId;
  if (ev.durationMs !== undefined) row.durationMs = ev.durationMs;
  if (ev.isError !== undefined) row.isError = ev.isError;
  if (kind === "end") row.result = ev.result;
  else row.args = ev.args;
  appendFileSync(outPath, JSON.stringify(row) + "\n");
}

export default function (pi: any): void {
  if (!outPath) return;
  pi.on("tool_execution_start", async (ev: any) => {
    record("start", ev);
  });
  pi.on("tool_execution_end", async (ev: any) => {
    record("end", ev);
  });
}
