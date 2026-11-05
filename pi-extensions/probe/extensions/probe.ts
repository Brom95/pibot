// Throwaway probe. OpenSpec change: goal-extension-carries-long-runs, rows 1.1 and 1.3.
// It measures three things and changes nothing else:
//   1. does turn_end / agent_before_settle fire in the RPC mode pibot drives;
//   2. does one continue: true at that boundary produce one more provider request;
//   3. does an extension input handler see a reader message before the agent gets it.
// Safety: it requests a continuation at most once per process, and only when the marker token
// PROBE-CONTINUE-MARKER appears in the event it inspects.
import { appendFileSync } from "node:fs";
import type { ExtensionAPI } from "@earendil-works/pi-coding-agent";

const LOG = "/home/brom/.pi/agent/tmp/pi-goal-probe.log";
const MARKER = "PROBE-CONTINUE-MARKER";
const MAX_CONTINUATIONS = 1;

function shallow(value: unknown, depth = 2): string {
  try {
    return JSON.stringify(value, (_key, inner) => {
      if (typeof inner === "function") return "[fn]";
      return inner;
    }, 0) ?? "null";
  } catch {
    return "[unserializable " + typeof value + "]";
  }
}

export default function (pi: ExtensionAPI) {
  let continuations = 0;
  let inputs = 0;
  const log = (name: string, event?: unknown) => {
    const stamp = new Date().toISOString();
    const body = event === undefined ? "" : " " + shallow(event).slice(0, 1200);
    try {
      appendFileSync(LOG, stamp + " " + name + body + "\n");
    } catch {}
  };

  log("loaded");

  pi.on("session_start", (event) => log("session_start", event));

  pi.on("input", (event) => {
    inputs += 1;
    log("input#" + inputs, event);
    return undefined;
  });

  pi.on("turn_end", (event) => {
    const dump = shallow(event);
    const hit = dump.includes(MARKER);
    log("turn_end keys=" + Object.keys(event as object).join(",") + " marker=" + hit, event);
    if (hit && continuations < MAX_CONTINUATIONS) {
      continuations += 1;
      log("turn_end->continue requested=" + continuations);
      return { continue: true } as never;
    }
    return undefined;
  });

  pi.on("agent_before_settle", (event) => {
    const dump = shallow(event);
    const hit = dump.includes(MARKER);
    log("agent_before_settle keys=" + Object.keys(event as object).join(",") + " marker=" + hit, event);
    if (hit && continuations < MAX_CONTINUATIONS) {
      continuations += 1;
      log("agent_before_settle->continue requested=" + continuations);
      return { continue: true } as never;
    }
    return undefined;
  });

  pi.on("agent_end", (event) => log("agent_end", event));
}
