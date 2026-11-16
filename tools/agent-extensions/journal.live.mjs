// journal.live.mjs - the same reading against the machine, with no fixture in sight. Run it with
// "node tools/agent-extensions/journal.live.mjs [unit]": it prints what the actions answer on this machine and
// asserts nothing, because its purpose is to be re-run by whoever next doubts what the unit tests assert about
// the machine. It reads the user scope, the default window, and one pattern that matches nothing.

import { spawn } from "node:child_process";
import { statSync, readFileSync } from "node:fs";
import { journalAnswer } from "./journal-core.js";
const runCli = (argv) => new Promise((res) => {
  const p = spawn(argv[0], argv.slice(1), { stdio: ["ignore", "pipe", "pipe"] });
  let stdout = "", stderr = "";
  p.stdout.on("data", (d) => { stdout += d; });
  p.stderr.on("data", (d) => { stderr += d; });
  p.on("error", (e) => res({ code: 127, stdout, stderr: stderr + String(e), killed: false }));
  p.on("close", (c) => res({ code: c, stdout, stderr, killed: false }));
});
const deps = { runCli, stat: async (p) => { try { const st = statSync(p); return { mtimeMs: st.mtimeMs, size: st.size }; } catch { return null; } }, readFile: async (p) => readFileSync(p, "utf8") };
for (const [label, action, args] of [
  ["1.6 state of the unit that was restarted 2h ago", "state", { unit: "pibot.service", scope: "user" }],
  ["1.5 a window with nothing matching is one refusal sentence", "find", { unit: "pibot.service", pattern: "draft replayed a chat nobody has", since: "6h" }],
  ["2.5 the same pattern anchored against payload", "find", { unit: "pibot.service", pattern: "draft replayed", since: "6h", anchor: true, cap: 3 }],
  ["fold over the whole afternoon", "fold", { unit: "pibot.service", since: "4h", cap: 6 }],
]) {
  console.log("=== " + label);
  console.log((await journalAnswer(action, args, deps)).slice(0, 1400));
  console.log("");
}
