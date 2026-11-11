// What the repo-index extension adds to the agent's fixed prompt, measured on the
// activation path the extension actually takes: the glue is loaded the way pi's own
// extension loader loads it (jiti), and the tool definitions it hands to
// ctx.registerTool are the bytes that land in the prompt. Counting them is a byte count, not a token
// count: the rule of thumb that turns bytes into tokens (four characters) belongs to the reader of this
// number, not to the instrument that prints it.
//
//   node tools/measure/agent-tool-cost.mjs [path-to-repo-index.ts]
// Default path: the installed entry point, extensions/repo-index/index.ts (the installer
// renames repo-index.ts to index.ts, because pi reads every top-level .ts/.js there as an
// extension of its own). Pass an absolute path to tools/agent-extensions/repo-index.ts to
// measure the repository copy.
//
// The rule lives here and nowhere else: tools/agent-extensions/repo-index.wiring.test.mjs
// imports toolCost and holds the byte ceilings with it, so a test and a measurement cannot
// grow two different definitions of "what one declaration costs".
//
// Importing this module does nothing: the extension is loaded only when the script is run
// directly, because loading it *activates* it - and activation starts the index warming of
// whatever repository the calling process sits in (measured 2026-11-08: measuring the prompt
// cost built this repository's 4 831 827 B artifact).
//
// Nothing is written; no model is called.

import { fileURLToPath, pathToFileURL } from "node:url";
import { realpathSync } from "node:fs";
import { join } from "node:path";
import { agentDir, jitiEntryOfPi } from "./pi-jiti.mjs";

const NEWLINE = 1;

/**
 * One declaration, as the model sees it: name + description + the serialized parameter
 * schema + promptSnippet + every promptGuidelines bullet. Field names are the ones
 * ctx.registerTool receives; the exact envelope around them changes the sum by punctuation,
 * not by substance.
 */
export function toolCost(tool) {
	const name = Buffer.byteLength(tool.name ?? "", "utf8");
	const description = Buffer.byteLength(tool.description ?? "", "utf8");
	const snippet = Buffer.byteLength((tool.promptSnippet ?? "").trim(), "utf8");
	const schema = Buffer.byteLength(JSON.stringify(tool.parameters ?? {}), "utf8");
	const bullets = tool.promptGuidelines ?? [];
	const guidelines = bullets.reduce((sum, b) => sum + Buffer.byteLength(String(b).trim(), "utf8") + NEWLINE, 0);
	return { name, description, snippet, schema, guidelines, bullets: bullets.length, total: name + description + snippet + schema + guidelines };
}

/** Load the extension the way pi's loader loads it and collect what it registers. */
export async function declaredToolsOf(glue) {
	// Asked of the machine, and only here: a test that imports toolCost - the pure byte count of one
	// declaration - must not need an installed pi, and a release path written into this file dies the day
	// pi updates itself (measured 2026-11-10, when the release named here stopped existing and importing
	// this module for a byte count was enough to fail a whole wiring test).
	const { createJiti } = await import(pathToFileURL(jitiEntryOfPi()).href);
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
				mcpJsonPath: process.env.MCP_JSON ?? join(agentDir(), "mcp.json"),
				keepRecentTokens: undefined,
				reserveTokens: undefined,
				contextWindow: undefined,
			}),
		},
	});
	const mod = await jiti(glue);
	await (mod.default ?? mod)(withSettings);
	return declared;
}

export async function report(glue) {
	const declared = await declaredToolsOf(glue);
	console.log(`extension: ${glue}`);
	let sum = 0;
	let guideSum = 0;
	for (const tool of declared) {
		const c = toolCost(tool);
		sum += c.total;
		guideSum += c.guidelines;
		console.log(
			`  ${String(c.total).padStart(6)}  ${tool.name}  (desc ${c.description}, snippet ${c.snippet}, schema ${c.schema}, guidelines ${c.guidelines} in ${c.bullets} bullets)`,
		);
	}
	console.log(`extension tools total: ${sum} bytes over ${declared.length} tools, of which guidelines ${guideSum}`);
	return sum;
}

// The MCP number is NOT recomputed here: tools/measure/agent-prompt-cost.py owns it, and a
// second implementation of that rule would drift. The two rules differ - here the fields handed
// to ctx.registerTool, there the whole record pi wrote into the session file - so the two numbers
// sit side by side and are not subtracted into a false single figure.

const invokedDirectly = (() => {
	try {
		return Boolean(process.argv[1]) && realpathSync(process.argv[1]) === fileURLToPath(import.meta.url);
	} catch {
		return false;
	}
})();

if (invokedDirectly) {
	const glue =
		process.argv[2] ??
		process.env.PIBOT_REPO_INDEX_TS ??
		join(agentDir(), "extensions", "repo-index", "index.ts");
	await report(glue);
}
