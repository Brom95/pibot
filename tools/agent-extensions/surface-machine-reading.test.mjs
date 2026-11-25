// Rows 1.1-1.3 of the-agent-surface-door-reads-the-machine.
// The surface door answers the installed machine in one call: what the harness lists as the
// machine's packages, what this repository's check says about its installed files, and what a
// session started after that install registers. A reading that could not be taken is named.
// Run: node --test tools/agent-extensions/surface-machine-reading.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { buildTools, makeDeps } from "./workbench.ts";

async function ask(deps, params) {
	const tools = buildTools(makeDeps(deps));
	const door = tools.find((t) => t.name === "agent_surface");
	assert.ok(door, "no agent_surface door to widen");
	const res = await door.execute("m1", params || {});
	assert.equal(res.content[0].type, "text", "pi renders content items of type text");
	return { body: res.content.map((c) => c.text).join(""), details: res.details };
}

function readable(seen) {
	return {
		harnessBinary: () => "/fixture/bin/pi",
		installedSurfaceDrift: () => ({ absent: 0, differs: [], matches: 0, problem: null }),
		readPackageDeclarations: () => ({
			source: "/fixture/agent/settings.json",
			entries: ["npm:pi-lens", "packages/pibot-agent"],
			problem: null,
		}),
		runInstallerCheck: (timeoutMs) => {
			seen.checkTimeout = timeoutMs;
			return {
				command: "bash install.sh --check",
				line: "agent extensions check: 8 same, 0 differ, 0 missing",
				problem: null,
			};
		},
		startSurfaceReading: (opts) => {
			seen.start = opts;
			return {
				command: "pi -p --no-session one-word-prompt",
				counts: "13 registered, 1 declared, 12 hidden",
				startedIn: opts.scratchDir,
				problem: null,
			};
		},
	};
}

test("the door answers the installed machine and names its sources (1.1)", async () => {
	const seen = {};
	const a = await ask(readable(seen), { action: "installed" });
	const head = a.body.slice(0, 300);
	assert.ok(a.body.indexOf("agent_surface answers") < 0, "refused as unknown action: " + head);
	assert.ok(a.body.includes("packages of this machine:"), "no package listing: " + head);
	assert.ok(a.body.includes("packages/pibot-agent"), "no package named: " + head);
	assert.ok(a.body.includes("/fixture/agent/settings.json"), "package line names no file: " + head);
	assert.ok(a.body.includes("check: agent extensions check: 8 same"), "no check line: " + head);
	assert.ok(a.body.includes("registers: 13 registered, 1 declared, 12 hidden"), "no counts: " + head);
});

test("the fresh reading is started away from every project (1.2)", async () => {
	const seen = {};
	const a = await ask(readable(seen), { action: "installed" });
	assert.ok(seen.start, "the door never asked the seam for a start");
	assert.ok(seen.start.scratchDir, "the start was given no directory");
	const cwd = process.cwd();
	const inside = seen.start.scratchDir === cwd || seen.start.scratchDir.indexOf(cwd + "/") === 0;
	assert.ok(!inside, "reading started in or under the project: " + seen.start.scratchDir);
	assert.equal(typeof seen.start.timeoutMs, "number", "the door gave no timeout of its own");
	assert.ok(seen.checkTimeout > 0, "no timeout for the check: " + String(seen.checkTimeout));
	assert.ok(a.body.includes(seen.start.scratchDir), "answer names no start directory");
});

test("a reading that could not be taken is named, not silent (1.3)", async () => {
	const cases = [
		{
			name: "no harness to ask",
			deps: { harnessBinary: () => "" },
			want: "no harness binary to ask",
			absent: "registered",
		},
		{
			name: "the reading answered nothing",
			deps: {
				startSurfaceReading: (o) => ({
					command: "pi -p --no-session one-word-prompt",
					counts: null,
					startedIn: o.scratchDir,
					problem: "printed nothing inside the timeout",
				}),
			},
			want: "the reading printed nothing",
			absent: "registered",
		},
		{
			name: "the check failed",
			deps: { runInstallerCheck: () => ({ command: "bash install.sh --check", line: null, problem: "exited 1" }) },
			want: "check answered: exited 1",
			absent: "same",
		},
	];
	for (const c of cases) {
		const deps = Object.assign(readable({}), c.deps);
		const a = await ask(deps, { action: "installed" });
		const head = c.name + ": " + a.body.slice(0, 400);
		assert.ok(a.body.length > 40, "the answer is silence: " + head);
		assert.ok(a.body.includes(c.want), "failure not named: " + head);
		assert.ok(a.body.indexOf(c.absent) < 0, "a number was printed for an unread reading: " + head);
	}
});
