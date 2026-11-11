// Guidance naming a tool no session can be given is a rule the agent breaks with a wasted turn, so this file
// holds the checker apart: a fixture file with known names, and the verdict it must produce.
//
//   node --test tools/measure/guidance-tool-names.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { checkFiles, namesIn, TOOLS_MARKER } from "./guidance-tool-names.mjs";

test("a guidance file's candidate names are the identifiers it puts in backticks", () => {
	const names = namesIn("Answer with `symbol_search`, not `grep`; `install.sh` and `--force` are not tools; `mcp__ripwire__batch` is.");
	assert.ok(names.has("symbol_search"), `the tool named: ${[...names]}`);
	assert.ok(names.has("mcp__ripwire__batch"), "an MCP tool is named with its whole name");
	assert.ok(!names.has("install.sh"), "a file is not a tool name");
	assert.ok(!names.has("force"), "a flag is not a tool name");
});

test("a name neither a command of the shell nor a tool of the machine is reported with its file", () => {
	const dir = mkdtempSync(join(tmpdir(), "guidance-names-"));
	try {
		const good = join(dir, "good.md");
		const bad = join(dir, "bad.md");
		// The marker is what makes a file's backticks a claim about tools. Without it the file is prose, and
		// auditing it would invent tool names out of ordinary words.
		const marker = `<!-- ${TOOLS_MARKER} -->\n`;
		writeFileSync(good, `${marker}Read a file with \`read\`, a body with \`read_symbol\`, history with \`git\`, an index lookup with \`ripwire\`.\n`);
		writeFileSync(bad, `${marker}Read a file with \`read_file_whole\` and a long build with \`bg_run\`.\n`);
		const unmarked = join(dir, "prose.md");
		writeFileSync(unmarked, "A note in prose that mentions `nonsense_tool_name` in passing.\n");
		const allowed = new Set(["read", "read_symbol", "symbol_search"]);
		const commands = new Set(["git", "ripwire", "grep", "rg"]);
		const unknown = checkFiles([{ path: good, source: "fixture" }, { path: bad, source: "fixture" }, { path: unmarked, source: "fixture" }], allowed, commands);
		assert.deepEqual(unknown.map((u) => u.name).sort(), ["bg_run", "read_file_whole"], `only the names nothing can give: ${JSON.stringify(unknown)}`);
		assert.equal(unknown.find((u) => u.name === "bg_run").file, bad, "the report names the file that used it, not a guess");
	} finally {
		rmSync(dir, { recursive: true, force: true });
	}
});
