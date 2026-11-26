// The installed-to-source map of this machine, read out of process: the same door a session calls, built from the
// checkout's own code and asked of the records the installers left. A row about what the live machine answers is
// closed on its output, and the next review can re-take the figure without a pi process running.
//
// Run: node tools/agent-measure/surface-map-live.mjs [surface]
import { buildTools, makeDeps } from "../agent-extensions/workbench.ts";

const door = buildTools(makeDeps({})).find((tool) => tool.name === "agent_surface");
if (!door) { console.log("no agent_surface door to ask"); process.exit(1); }
const params = process.argv[2] ? { action: "map", surface: process.argv[2] } : { action: "map" };
const res = await door.execute("surface-map-live", params);
console.log(res.content.map((item) => item.text || "").join(""));
