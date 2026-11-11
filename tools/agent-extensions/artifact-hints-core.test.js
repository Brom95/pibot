// Holds artifact-hints-core.js: which artifact file earns which line, and that no change earns the same
// one twice. No pi, no filesystem, no clock - the table is the whole behaviour, so the test drives it
// straight through decide().
//   node --test tools/agent-extensions/

"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const core = require("./artifact-hints-core.js");

const CONFIG = "/tmp/pi-agent-dir";

function decide(over) {
	const base = {
		toolName: "write",
		path: "/repo/openspec/changes/my-change/tasks.md",
		isError: false,
		configDir: CONFIG,
		seen: new Set(),
	};
	return core.decide(Object.assign({}, base, over || {}));
}

test("tasks.md earns the Verify line, and it points at the skill instead of repeating it", () => {
	const hit = decide();
	assert.equal(hit.group, "tasks");
	assert.match(hit.message, /Verify line naming what FAILS/);
	assert.ok(hit.message.includes(core.skillDir(CONFIG)), "the line names the installed skill: " + hit.message);
	assert.match(hit.message, /\[artifact-hints]$/, "the line says who wrote it");
});

test("proposal.md earns the four-sections line", () => {
	const hit = decide({ path: "/repo/openspec/changes/my-change/proposal.md" });
	assert.equal(hit.group, "proposal");
	assert.match(hit.message, /Why \/ What Changes \/ Capabilities \/ Impact/);
});

test("a specs delta earns the copy-whole line, at any depth", () => {
	for (const p of [
		"/r/openspec/changes/c/specs/capability/spec.md",
		"openspec/changes/c/specs/a/b/spec.md",
	]) {
		const hit = decide({ path: p });
		assert.equal(hit.group, "spec", p);
		assert.match(hit.message, /copies the whole requirement/);
	}
});

test("design.md, an archived change and a file outside a change earn nothing", () => {
	for (const p of [
		"/r/openspec/changes/c/design.md",
		"/r/openspec/changes/archive/2026-11-10-c/tasks.md",
		"/r/openspec/specs/capability/spec.md",
		"/r/internal/bot/bot.go",
		"/r/openspec/changes/c/tasks.md.bak",
		"/r/openspec/changes/tasks.md",
		"",
		null,
	]) {
		assert.equal(decide({ path: p }), null, String(p));
	}
});

test("a failed call, another tool and a tool that carries no path earn nothing", () => {
	assert.equal(decide({ isError: true }), null);
	assert.equal(decide({ toolName: "bash" }), null);
	assert.equal(decide({ toolName: "repo_read" }), null);
});

test("one change earns each rule once, and another file of it earns its own", () => {
	const seen = new Set();
	const first = decide({ seen, path: "/r/openspec/changes/c/tasks.md" });
	assert.ok(first);
	seen.add(first.key);
	assert.equal(decide({ seen, path: "/r/openspec/changes/c/tasks.md" }), null, "the same file says nothing twice");
	const second = decide({ seen, path: "/r/openspec/changes/c/proposal.md" });
	assert.ok(second && second.group === "proposal", "another artifact of the same change still gets its own line");
	assert.equal(decide({ seen, path: "/r/openspec/changes/other/tasks.md" }).change, "other");
});

test("a path written with backslashes classifies like a path written with slashes", () => {
	const hit = core.classify("C:\\repo\\openspec\\changes\\c\\tasks.md");
	assert.deepEqual(hit, { change: "c", file: "tasks.md", group: "tasks" });
});

test("every reminder stays a pointer, not a second copy of the rules", () => {
	for (const group of core.GROUPS_ORDER) {
		const message = core.reminderFor(group, CONFIG);
		assert.ok(message.length < 400, group + " runs to " + message.length + " characters, and a longer line is a rule restated");
		assert.ok(message.includes(core.skillDir(CONFIG)), group + " must name the skill it points at");
	}
	assert.equal(core.reminderFor("design", CONFIG), "", "a file with no rule of its own earns no line");
});

test("the skill directory follows pi's own directory", () => {
	assert.equal(core.skillDir("/x/pi"), "/x/pi/skills/" + core.SKILL_NAME);
	assert.ok(core.skillDir("").endsWith("skills/" + core.SKILL_NAME), "an empty config dir still lands in the skills of a home directory");
});

test("the seen cap forgets the oldest changes and keeps the newest", () => {
	const seen = new Set();
	for (let i = 0; i < core.MAX_SEEN + 25; i++) seen.add("key" + i);
	assert.equal(core.prune(seen), 25);
	assert.equal(seen.size, core.MAX_SEEN);
	assert.ok(seen.has("key" + (core.MAX_SEEN + 24)), "the newest key stays");
	assert.ok(!seen.has("key0"), "the oldest key is gone");
	assert.equal(core.prune(new Set(["a"])), 0, "under the cap nothing is touched");
});
