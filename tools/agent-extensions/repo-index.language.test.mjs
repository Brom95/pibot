// Holds the gate row 4.1 put in front of the index: a root ripwire cannot read is refused before anything is
// spawned, and a root it can read is refused nothing. The three fixture roots are real directories - the walk
// is what is under test - and the CLI is replaced by a recorder, so a call is a fact you can count rather than
// a parse you sit through (AGENTS.md, "No real time in tests").
//
//   node --test tools/agent-extensions/repo-index.language.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";

import { buildTools, defaultDeps } from "./repo-index.ts";
import { namesIn } from "../measure/guidance-tool-names.mjs";
import core from "./repo-index-core.js";

const HERE = dirname(fileURLToPath(import.meta.url));

/** One answer, as small as a test needs it and with the header row 4.4 lifts out of the XML. */
function bundle({ confidence = "low", bodies = "0", reason = "compact-route", margin = "7" } = {}) {
	return `<rp confidence="${confidence}" bodies="${bodies}" reason="${reason}" margin_pct="${margin}"><file path="main.go"><func name="main"/></file></rp>`;
}

/** A tool pair whose CLI is a recorder: `calls` is how many times anything was spawned. */
function fixturePair(answer = bundle()) {
	const home = mkdtempSync(join(tmpdir(), "repo-index-language-"));
	const calls = [];
	const deps = Object.assign(defaultDeps(), {
		cacheDir: join(home, "cache"),
		warm: false,
		runCli: async (argv) => { calls.push(argv); return { code: 0, stdout: answer, stderr: "", killed: false, failedToStart: null }; },
	});
	const tools = {};
	for (const tool of buildTools(deps)) tools[tool.name] = tool;
	return { home, calls, deps, tools, cleanup: () => rmSync(home, { recursive: true, force: true }) };
}

function rootWith(home, name, files) {
	const dir = join(home, name);
	for (const one of files) {
		const at = join(dir, one);
		mkdirSync(dirname(at), { recursive: true });
		writeFileSync(at, "// fixture content\n");
	}
	return dir;
}

const text = (ran) => ran.content.map((part) => part.text).join("");

test("a root of nothing ripwire parses is refused with no call recorded, and says what it looked at", async () => {
	const pair = fixturePair();
	try {
		const root = rootWith(pair.home, "haskell-only", ["Parser.hs", "Main.hs", "Ast.hs", "build.zig"]);
		const ran = await pair.tools.repo_read.execute("id-1", { path: root, verb: "orientation", args: { task: "what is here" } });
		const body = text(ran);
		assert.equal(pair.calls.length, 0, `the gate must refuse before the spawn, not after it: ${JSON.stringify(pair.calls)}`);
		assert.equal(ran.details.refused, true, "the refusal is a refusal in the details too");
		assert.match(body, /^repo_read: REFUSED: this root holds no file ripwire parses/, body);
		assert.match(body, /\.hs x3/, `the file types are counted, newest first: ${body}`);
		assert.match(body, /\.zig x1/, body);
		assert.match(body, /looked at 4 file\(s\)/, body);
		// 4.2: the route the refusal offers is one a session can actually be given - so every name it puts in
		// backticks is a tool this extension registers, and nothing else.
		assert.match(body, /Read the files and search the literal strings instead/, "the refusal names a route, not just a no");
		assert.equal(body.includes("mcp__ripwire__"), false, "and the way out it offers names no MCP verb, since a name the session cannot be handed is not a way out");
		const registered = new Set(Object.keys(pair.tools));
		const named = [...namesIn(text({ content: [{ type: "text", text: core.gateRefusal(core.languageGate(["a.hs", "b.zig", "c.txt"])) }] }))];
		assert.ok(named.length > 0, "the refusal does name a way out, so there is something to check");
		for (const one of named) {
			assert.ok(registered.has(one), `the refusal names ${one}, which no session of this project is given`);
		}
	} finally {
		pair.cleanup();
	}
});

test("a root the index reads is not gated - this repository is the case that must never be refused", async () => {
	const pair = fixturePair();
	try {
		const root = rootWith(pair.home, "go-only", ["main.go", "server_test.go", "internal/sort.go"]);
		const ran = await pair.tools.repo_read.execute("id-2", { path: root, verb: "orientation", args: { task: "what is here" } });
		assert.equal(pair.calls.length, 1, "exactly one call for a readable root - the gate adds a spawn, it does not replace one");
		assert.equal(ran.details.refused, undefined, `a readable root is not refused: ${text(ran)}`);
		assert.equal(text(ran).includes("hold nothing ripwire parses"), false, text(ran));
	} finally {
		pair.cleanup();
	}
});

test("the repository itself passes the gate on its own files", async () => {
	const pair = fixturePair();
	try {
		const ran = await pair.tools.repo_read.execute("id-2b", { path: join(HERE, "..", ".."), verb: "orientation", args: { task: "what is here" } });
		assert.equal(pair.calls.length, 1, `the gate must never fire on this repository: ${text(ran)}`);
		assert.equal(ran.details.refused, undefined, text(ran));
	} finally {
		pair.cleanup();
	}
});

test("a mixed root answers, and the answer carries the count it did not read", async () => {
	const pair = fixturePair();
	try {
		const root = rootWith(pair.home, "mixed", ["app.go", "README.txt", "diagram.png", "notes.txt"]);
		const ran = await pair.tools.repo_read.execute("id-3", { path: root, verb: "orientation", args: { task: "what is here" } });
		const body = text(ran);
		assert.equal(pair.calls.length, 1, "the readable half of the root still gets its answer");
		assert.match(body, /4 file\(s\) looked at in this root, 3 hold nothing ripwire parses/, body);
		assert.match(body, /\.txt x2, \.png x1/, `the unread kinds are named: ${body}`);
		assert.ok(body.includes("<rp"), `and the answer itself is still there: ${body}`);
	} finally {
		pair.cleanup();
	}
});

test("repo_edit is gated by the same words, because an addressed edit needs the same index", async () => {
	const pair = fixturePair();
	try {
		const root = rootWith(pair.home, "haskell-edit", ["Main.hs"]);
		const ran = await pair.tools.repo_edit.execute("id-4", { path: root, verb: "replace_body", symbol: "main", payload: "main = return ()" });
		assert.equal(pair.calls.length, 0, "the edit refuses before spawning too");
		assert.match(text(ran), /^repo_edit: REFUSED: this root holds no file ripwire parses/, text(ran));
	} finally {
		pair.cleanup();
	}
});

// ---- Row 4.4: the answer's own header, in front of the bundle ----

test("confidence, bodies, reason and the wait the call spent arrive before the first tag", async () => {
	const pair = fixturePair(bundle({ confidence: "low", bodies: "0", reason: "compact-route", margin: "7" }));
	try {
		const root = rootWith(pair.home, "go-header", ["main.go"]);
		const body = text(await pair.tools.repo_read.execute("id-5", { path: root, verb: "orientation", args: { task: "x" } }));
		const firstTag = body.indexOf("<");
		assert.ok(firstTag > 0, `the bundle still arrives: ${body}`);
		const head = body.slice(0, firstTag);
		for (const fact of ["confidence=low", "bodies=0", "reason=compact-route", "margin_pct=7", "this call took"]) {
			assert.ok(head.includes(fact), `${fact} belongs before the first <: ${head}`);
		}
		assert.match(head, /read this before spending a second call/, "a low confidence says what to do with it");
	} finally {
		pair.cleanup();
	}
});

test("a high-confidence answer states its confidence and invents no warning its header did not carry", async () => {
	const pair = fixturePair(bundle({ confidence: "high", bodies: "12", reason: "ranked", margin: "31" }));
	try {
		const root = rootWith(pair.home, "go-high", ["main.go"]);
		const body = text(await pair.tools.repo_read.execute("id-6", { path: root, verb: "orientation", args: { task: "x" } }));
		assert.match(body, /confidence=high/, body);
		assert.equal(body.includes("read this before spending a second call"), false, `a high confidence is not a warning: ${body}`);
	} finally {
		pair.cleanup();
	}
});

test("an answer carrying no header at all grows no header line", () => {
	assert.match(core.answerNotice("plain text, no XML", 12), /^header: this call took 12 ms$/, "the wait is still told; nothing else is invented");
	assert.equal(core.answerNotice("", undefined), "", "nothing to read, nothing to say");
});

// ---- The list itself, against the CLI that defines it ----

test("the languages the index parses are stated where a session asks what the index is", () => {
	const answer = core.formatState({
		clone: "/home/brom/ripwire", fetched: false,
		installedVersion: "0.8.3", installedRevision: "a45c558",
		cloneHead: "d231597", cloneDate: "2026-11-08", latestTag: "v1.3.2", latestTagDate: "2026-10-22",
		gapToHead: { ok: true, ahead: 1, behind: 0 }, gapToTag: { ok: true, ahead: 1, behind: 24 }, unreachable: [],
	});
	assert.match(answer.text, /parses \d+ languages over \d+ file extensions/, answer.text);
	assert.match(answer.text, /refused by repo_read and repo_edit before the spawn/, answer.text);
	// The count in the words is the count in the list, derived here rather than repeated as a literal: the
	// day a language is added to the list, the line in the answer moves with it and this test still passes.
	const families = answer.text.match(/parses (\d+) languages/)[1];
	const extensions = answer.text.match(/over (\d+) file extensions/)[1];
	assert.equal(Number(families), new Set(core.PARSABLE_LANGUAGES.map((entry) => entry.language)).size, answer.text);
	assert.equal(Number(extensions), core.PARSABLE_BY_EXTENSION.size, answer.text);
	assert.ok(Number(families) >= 25, `a list of one or two languages would be the drift this row came to close: ${families}`,);
});

test("the language list in the core is the list the installed ripwire prints, when one is installed", () => {
	const ran = spawnSync(process.env.PIBOT_RIPWIRE_BIN || "ripwire", ["--help"], { encoding: "utf8" });
	if (ran.status !== 0) return; // the list stands on its own record; a machine without the CLI skips this check
	const line = String(ran.stdout).replace(/\s+/g, " ");
	// How the CLI spells each language differs from how the list does in three places, and that is the CLI's
	// choice, not a drift: the help says "ObjC/ObjC++" where the list says Objective-C.
	const SPELLINGS = { "Objective-C": ["ObjC", "Objective-C"] };
	const named = core.PARSABLE_LANGUAGES.map((entry) => entry.language);
	const absent = named.filter((language) => !(SPELLINGS[language] || [language]).some((spelling) => line.includes(spelling)));
	assert.deepEqual(absent, [], `the core names languages the installed ripwire does not: ${absent.join(", ")} - re-read \`ripwire --help\` and update the list`);
	for (const extension of [".go", ".py", ".ts", ".md", ".json", ".yaml"]) {
		assert.ok(core.PARSABLE_BY_EXTENSION.has(extension), `${extension} must be in the gate - it is the point of this repository`);
	}
});
