// journal.live.mjs - the same reading against the machine, with no fixture in sight. Run it with
// "node tools/agent-extensions/journal.live.mjs [unit]": it prints what the actions answer on this machine and
// asserts nothing, because its purpose is to be re-run by whoever next doubts what the unit tests assert about
// the machine. Six questions: what the unit runs and whether the process carries it, the artifact's own bytes,
// a window where nothing matches, the anchored count with its dropped count named, the raw reading asked for by
// name, and the neighbourhood of a match asked of find.

import { spawn } from "node:child_process";
import { statSync, readFileSync } from "node:fs";
import { journalAnswer } from "./journal-core.js";

const unit = process.argv[2] || "pibot.service";
const runCli = (argv) => new Promise((res) => {
  const p = spawn(argv[0], argv.slice(1), { stdio: ["ignore", "pipe", "pipe"] });
  let stdout = "", stderr = "";
  p.stdout.on("data", (d) => { stdout += d; });
  p.stderr.on("data", (d) => { stderr += d; });
  p.on("error", (e) => res({ code: 127, stdout, stderr: stderr + String(e), killed: false }));
  p.on("close", (c) => res({ code: c, stdout, stderr, killed: false }));
});
const deps = {
  runCli,
  stat: async (p) => { try { const st = statSync(p); return { mtimeMs: st.mtimeMs, size: st.size }; } catch { return null; } },
  readFile: async (p) => readFileSync(p, "utf8"),
  readBytes: async (p) => { try { return readFileSync(p); } catch { return null; } },
};

for (const [label, action, args] of [
  ["what does the unit run, and does the process carry it", "state", { unit, scope: "user" }],
  ["does the artifact on disk carry this marker in its own bytes", "state", { unit, scope: "user", marker: process.argv[3] || "richPayloadParts" }],
  ["a window where nothing matches", "count", { unit, pattern: "no-shape-of-this-question-at-all", since: "2h" }],
  ["the same reading with the default anchor, naming what it dropped as payload", "count", { unit, pattern: "draft replayed", since: "6h" }],
  ["the raw reading, asked for by name", "count", { unit, pattern: "draft replayed", since: "6h", unanchored: true }],
  ["the lines around the last match, asked of find with around", "find", { unit, pattern: "draft replayed", since: "6h", around: 3 }],
  ["the withdrawn action, which must teach the shape that replaced it", "around", { unit, pattern: "draft replayed", since: "6h" }],
  ["the repetition of the window, folded", "fold", { unit, since: "4h", cap: 6 }],
]) {
  console.log("=== " + label);
  console.log((await journalAnswer(action, args, deps)).slice(0, 1400));
  console.log("");
}
