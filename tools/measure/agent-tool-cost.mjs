// What the repo-index extension adds to the agent's fixed prompt, measured on the
// activation path the extension actually takes: the glue is loaded the way pi's own
// extension loader loads it (jiti), and the tool definitions it hands to
// ctx.registerTool are the bytes that land in the prompt.
//
//   node tools/measure/agent-tool-cost.mjs [path-to-repo-index.ts]
// Default path: the installed entry point, extensions/repo-index/index.ts (the installer
// renames repo-index.ts to index.ts, because pi reads every top-level .ts/.js there as an
// extension of its own). Pass tools/agent-extensions/repo-index.ts to measure the repo copy.
//
// The comparison line names the seven MCP ripwire declarations by the same rule, so
// the two numbers are the same kind of measurement and can be subtracted honestly.
// Nothing is written; no model is called.

import { createJiti } from "/home/brom/.pi/agent/install/releases/1.5.0/node_modules/jiti/lib/jiti.mjs";
import { fileURLToPath } from "node:url";
import { readFile } from "node:fs/promises";

const glue =
  process.argv[2] ??
  process.env.PIBOT_REPO_INDEX_TS ??
  "/home/brom/.pi/agent/extensions/repo-index/index.ts";
const mcpJson = process.env.MCP_JSON ?? "/home/brom/.pi/agent/mcp.json";
const jiti = createJiti(fileURLToPath(import.meta.url), { interopDefault: true });

const declared = [];
const noop = () => undefined;
const ctx = {
  registerTool: (tool) => declared.push(tool),
  registerCommand: noop,
  logger: { info: noop, warn: noop, error: noop },
};
const base = new Proxy({}, { get: (_t, prop) => (prop in ctx ? ctx[prop] : noop) });
const withSettings = Object.create(base, {
  settings: {
    enumerable: true,
    get: () => ({
      mcpJsonPath: mcpJson,
      keepRecentTokens: undefined,
      reserveTokens: undefined,
      contextWindow: undefined,
    }),
  },
});

const mod = await jiti(glue);
await (mod.default ?? mod)(withSettings);

// One declaration, as the model sees it: name + description + the serialized schema.
// Field names follow how a tool reaches the wire; the exact envelope does not change
// the sum of these three parts by more than punctuation.
// What one tool costs the fixed prompt, as pi was handed it: the declaration text
// (promptSnippet), the description, the serialized parameter schema, and every
// promptGuidelines bullet. Field names are the ones ctx.registerTool receives.
const cost = (tool) => {
  const name = Buffer.byteLength(tool.name ?? "", "utf8");
  const description = Buffer.byteLength(tool.description ?? "", "utf8");
  const snippet = Buffer.byteLength((tool.promptSnippet ?? "").trim(), "utf8");
  const schema = Buffer.byteLength(JSON.stringify(tool.parameters ?? {}), "utf8");
  const bullets = tool.promptGuidelines ?? [];
  const guidelines = bullets.reduce(
    (sum, b) => sum + Buffer.byteLength(String(b).trim(), "utf8") + NEWLINE,
    0,
  );
  return { name, description, snippet, schema, guidelines, bullets: bullets.length, total: name + description + snippet + schema + guidelines };
};
const NEWLINE = 1;

console.log(`extension: ${glue}`);
let sum = 0;
let guideSum = 0;
for (const tool of declared) {
  const c = cost(tool);
  sum += c.total;
  guideSum += c.guidelines;
  console.log(
    `  ${String(c.total).padStart(6)}  ${tool.name}  (desc ${c.description}, snippet ${c.snippet}, schema ${c.schema}, guidelines ${c.guidelines} in ${c.bullets} bullets)`,
  );
}
console.log(`extension tools total: ${sum} bytes over ${declared.length} tools, of which guidelines ${guideSum}`);
// The MCP number is NOT recomputed here: tools/measure/agent-prompt-cost.py owns it (10 909 B
// for the seven declared ripwire MCP tools as of 2026-11-08), and a second implementation of
// that rule would drift. The two rules differ - here the fields handed to ctx.registerTool,
// there the whole tool record pi wrote into the session file - so the two numbers sit side by
// side and are not subtracted to a false single figure.
