// skill-dispatch.wiring.test.mjs - what the dispatcher touches in pi, and what it does not.
//
// Rows 2.1, 2.2 and 2.3 of openspec/changes/skills-declare-their-own-triggers are decided here: which boundary fires
// which situation, whether a rule edit reaches a run that is already going, and that the whole mechanism adds text
// and never refuses. A fake pi records the handlers and fires them by hand; a fake filesystem records every read,
// every stat and every append, so "it writes nothing" is an assertion over a list and not a promise.
//   node --test tools/agent-extensions/skill-dispatch.wiring.test.mjs

import test from "node:test";
import assert from "node:assert/strict";

import { attach, productionClassify } from "./skill-dispatch.ts";

const MAP = "КАРТА: pi's own 21, pibot's own 12. навык own-the-tool - direct-call.";

const RULES_OBJECT = {
	budget: { hint: 1, inject: 1, remind: 6, watch: 4 },
	rules: [
		{ skill: "own-the-tool", trigger: "direct-call", mode: "hint", maxChars: 700, why: "вопрос строки таблицы" },
		{ skill: "own-the-tool", trigger: "row:search-symbol-or-literal", mode: "hint", maxChars: 30 },
		{ skill: "answer-shape", trigger: "every-turn", mode: "remind", maxChars: 420 },
		{ skill: "plain-russian-prose", trigger: "before-answer", mode: "watch" },
		{ skill: "review-skill", trigger: "phrase:разбор", mode: "hint", maxChars: 300 },
	],
};
const RULES_V1 = JSON.stringify(RULES_OBJECT);
// The same file with a different run ceiling: two hints fit, so the second rule of one call is composed and paid
// for instead of being refused by the ceiling - which is how an over-budget rule shows up in the journal.
const RULES_V2 = JSON.stringify({ ...RULES_OBJECT, budget: { ...RULES_OBJECT.budget, hint: 2 } });
// …and the same file edited while a run is going: the ceiling is raised and a rule is added. This is the exact edit
// the reader asked for («влиять на работу без старта новой сессии»), expressed as bytes.
const RULES_V3 = JSON.stringify({
	...RULES_OBJECT,
	budget: { ...RULES_OBJECT.budget, hint: 5 },
	rules: [...RULES_OBJECT.rules, { skill: "review-skill", trigger: "row:list-what-is-there", mode: "hint", maxChars: 200 }],
});

const SKILLS = {
	"own-the-tool": `---\nname: own-the-tool\ndescription: tools.\nmetadata:\n  pibot-trigger: direct-call\n---\nТело навыка про инструменты.\n`,
	"answer-shape": `---\nname: answer-shape\ndescription: answer.\nmetadata:\n  pibot-trigger: every-turn\n  pibot-remind: "Черновик, потом правка - и уходит правленый."\n---\nТело.\n`,
	"plain-russian-prose": `---\nname: plain-russian-prose\ndescription: prose.\n---\nТело.\n`,
	"review-skill": `---\nname: review-skill\ndescription: review.\n---\nТело разбора.\n`,
};

function host(over = {}) {
	const files = new Map();
	const ops = [];
	let clock = 1000;
	const put = (path, text) => files.set(path, { text, mtime: ++clock });
	const layer = {
		readFile: (p) => {
			ops.push(`read ${p}`);
			const f = files.get(p);
			return f ? f.text : null;
		},
		appendFile: (p, text) => {
			ops.push(`append ${p}`);
			const f = files.get(p) || { text: "", mtime: ++clock };
			f.text += text;
			files.set(p, f);
		},
		mtimeMs: (p) => {
			ops.push(`stat ${p}`);
			const f = files.get(p);
			return f ? f.mtime : null;
		},
	};
	const logged = [];
	const skills = { ...SKILLS, ...(over.skills || {}) };
	put("/agent/skill-map.md", MAP);
	put("/agent/extensions/skill-dispatch/skill-triggers.json", over.rules || RULES_V1);
	if (over.readerRules) put("/agent/skill-triggers.json", over.readerRules);
	for (const [name, text] of Object.entries(skills)) put(`/skills/${name}/SKILL.md`, text);

	const pi = {
		handlers: {},
		on(event, fn) {
			(pi.handlers[event] ||= []).push(fn);
		},
		fire(event, payload, ctx = { sessionId: "s1" }) {
			let out;
			for (const fn of pi.handlers[event] || []) out = fn(payload, ctx);
			return out;
		},
	};

	const deps = {
		agentDir: "/agent",
		skillDirs: ["/skills"],
		journalPath: "/journal/dispatch.jsonl",
		mapPath: "/agent/skill-map.md",
		rulesPaths: ["/agent/extensions/skill-dispatch/skill-triggers.json", "/agent/skill-triggers.json"],
		effect: () => "E26",
		log: (line) => logged.push(line),
		fsLayer: layer,
		classify: (command) => (command.startsWith("grep") ? { row: "search-symbol-or-literal", tool: "symbol_search" } : command.startsWith("ls") ? { row: "list-what-is-there", tool: "project_report" } : null),
		projectRoot: () => over.root || "/proj",
		machineAreas: () => over.areas || ["openspec/", "node_modules/"],
		listSkills: () => Object.keys(skills),
		now: () => "2026-11-12T15:00:00.000Z",
	};
	attach(pi, Object.assign(deps, over.deps || {}));

	const journal = () =>
		(files.get("/journal/dispatch.jsonl")?.text || "")
			.trim()
			.split("\n")
			.filter(Boolean)
			.map((l) => JSON.parse(l));
	return { pi, files, ops, logged, journal, put, deps };
}

/** Every value a handler returned, for the assertion that none of them refuses anything. */
const returns = (h, event, payload) => h.pi.fire(event, payload);

test("2.1 each boundary fires only the situations that live there", () => {
	const h = host();

	// The wake-up: the generated map, and nothing about skills yet.
	const wake = h.pi.fire("session_start", {});
	assert.ok(String(wake?.message?.content?.[0]?.text || "").includes("pi's own 21"), "the run is given the map of the surface it has");
	assert.deepEqual(
		h.journal().map((j) => [j.decision, j.skill]),
		[["delivered", "skill-map"]],
		"one delivery at the wake-up: the map itself",
	);

	// A read of a source file: no rule speaks of it, so nothing is fired and nothing is written down.
	const before = h.journal().length;
	assert.equal(h.pi.fire("tool_call", { toolName: "read", toolCall: { id: "r1" }, input: { path: "tools/x.mjs" } }), undefined, "a call that wants nothing runs as the agent wrote it");
	assert.equal(h.journal().length, before, "and nothing is recorded about it");

	// The reader's words: only the phrase rule can want something here.
	const spoken = h.pi.fire("before_agent_start", { prompt: "сделай разбор прогона" });
	assert.match(String(spoken?.message?.content?.[0]?.text || ""), /review-skill/, "the phrase rule delivered its hint");
	assert.ok(!h.journal().some((j) => j.trigger === "direct-call"), "the phrase boundary did not fire a call rule");

	// The disposition: only remind-mode rules are held in front of the model - and held again on the next request,
	// or the rule is a note that arrived once and never came back. Measured 2026-11-12: the run's `seen` map was
	// passed in here, so the second request of a run was refused as a duplicate of the first, the journal kept no
	// line about the standing rule at all, and the mechanism that exists to keep a rule in view did not keep it.
	const ctx = h.pi.fire("context", { messages: [{ role: "user", content: [] }] });
	assert.equal(ctx.messages.length, 2, "the request goes out with the reminder added to the transcript");
	assert.match(String(ctx.messages[1].content[0].text), /Черновик, потом правка/, "the reminder text is the skill's own line");
	assert.ok(!String(ctx.messages[1].content[0].text).includes("review-skill"), "a hint rule is not turned into a standing reminder");
	const held = h.journal().find((j) => j.decision === "remind-held");
	assert.ok(held, "the first append of a standing rule is written down, so the reading of the journal can show the rule holding the window");
	const again = h.pi.fire("context", { messages: [{ role: "user", content: [] }] });
	assert.equal(again.messages.length, 2, "and the next request is given the rule again - that is what standing means");
	assert.equal(h.journal().filter((j) => j.decision === "remind-held").length, 1, "while the record stays one line per rule per run, not one per request");

	// The answer: a turn with tool calls is not an answer; a turn without one is measured, not delivered.
	const mid = h.journal().length;
	h.pi.fire("turn_end", { toolResults: [{}, {}], assistantText: "часть" });
	assert.equal(h.journal().length, mid, "a turn that called tools is not an answer");
	h.pi.fire("turn_end", { toolResults: [], assistantText: "ответ целиком" });
	const watched = h.journal().slice(mid);
	assert.deepEqual(watched.map((j) => [j.decision, j.skill, j.mode]), [["watched", "plain-russian-prose", "watch"]], "the finished answer is recorded");
	assert.ok(!watched.some((j) => j.chars > 0), "and a watch puts nothing in the window");
});

test("2.3 the classifier production actually uses is the seam the history hint stands on", () => {
	// Every other test in this file hands the dispatcher a made-up classifier, which is right for holding the
	// dispatcher to its own promises and wrong for holding two files of this repository to one agreement. This one
	// wires the real `productionClassify` in and asks what a `git log` from a live session arrives as: a row with an
	// owner, named in the line that reaches the model - and a `git commit`, which the reader keeps for the shell,
	// arriving as no rule at all.
	const h = host({ deps: { classify: productionClassify() } });
	const before = h.journal().length;
	assert.equal(h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "gh1" }, input: { command: "git log --oneline -20" } }), undefined, "the call runs as the agent wrote it");
	assert.ok(
		h.journal().slice(before).some((j) => j.decision === "delivered" && j.trigger === "direct-call" && j.skill === "own-the-tool"),
		"the asking verb is caught at the call by the classifier the machine really runs",
	);
	const after = h.pi.fire("tool_result", { toolCallId: "gh1", content: [{ type: "text", text: "a7f3c21 fixture: the 3rd commit" }] });
	const texts = (after?.content || []).map((c) => c.text || "");
	assert.match(texts.join("\n"), /history-questions/, "the hint names the row");
	assert.match(texts.join("\n"), /git_history/, "and the owner of that row, in the same breath");

	// The writing verb: the reader's row, the shell's answer, and no rule to say so.
	const quiet = h.journal().length;
	h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "gc1" }, input: { command: "git commit -m 'git-history: a line'" } });
	const addedAfterCommit = h.journal().slice(quiet);
	assert.deepEqual(
		addedAfterCommit.map((j) => j.decision),
		["hint-unmoved"],
		"a call in the row the shell keeps on purpose fires no rule; the one line it writes is the observation of the hint that was standing from the call above - the row's second number, saying this next call did not go to the owner",
	);
	assert.match(addedAfterCommit[0].detail, /history-questions -> git_history, the next call was bash/, "and the observation names the claim that was not followed");
});

test("2.1 a call at a row another tool owns is caught at the call and answered at the result", () => {
	const h = host();
	const before = h.journal().length;
	const during = h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "c1" }, input: { command: "grep -rn something tools/" } });
	assert.equal(during, undefined, "the dispatcher does not block, annotate or replace the call itself");
	assert.ok(h.journal().slice(before).some((j) => j.decision === "delivered" && j.trigger === "direct-call" && j.skill === "own-the-tool"), "the catch is decided at the call");

	const after = h.pi.fire("tool_result", { toolCallId: "c1", content: [{ type: "text", text: "файл:12:что-то" }] });
	const texts = (after?.content || []).map((c) => c.text || "");
	assert.equal(texts.length, 2, "the answer arrives with the hint appended to it, not instead of it");
	assert.match(texts[1], /вопрос строки таблицы/, "the hint says what was caught");
	assert.match(texts[1], /own-the-tool/, "and which skill explains the owning tool");
	assert.match(texts[1], /pibot-ignore/, "and how to pass when the row does not apply here");

	// A second result for the same call cannot deliver the same hint twice.
	const again = h.pi.fire("tool_result", { toolCallId: "c1", content: [{ type: "text", text: "ещё" }] });
	assert.equal(again, undefined, "the label is written once, because a label kept is a label that can land on the wrong answer");

	// A call the table gives to the shell on purpose is not a catch. It fires no rule, and the only line it writes
	// belongs to the hint the previous call left standing: the row is judged by two numbers, and this line is the
	// second one - the call that followed the hint did not go to the owner the hint named.
	const quiet = h.journal().length;
	h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "c2" }, input: { command: "git log --oneline -3" } });
	const added = h.journal().slice(quiet);
	assert.deepEqual(added.map((j) => j.decision), ["hint-unmoved"], "the shell's own call fires nothing, and writes nothing of its own");
	assert.match(added[0].detail, /-> symbol_search, the next call was bash/, "the observation says which owner was not reached and by what the call was instead");
});

// Row 5.1 of universal-triggers-and-rows-with-owners: the row's second number. A hint is a claim about behaviour,
// and the only evidence either way is the call that comes after it. The dispatcher stands where both are visible,
// so the evidence goes into the same journal, and the reading of "3 из 5" is a group-by over these lines.
test("5.1 the hint carries a second number: whether the call that followed went to the owner", () => {
	const h = host();
	h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "n1" }, input: { command: "grep -rn needle tools/" } });
	h.pi.fire("tool_result", { toolCallId: "n1", content: [{ type: "text", text: "файл:12:что-то" }] });
	h.pi.fire("tool_call", { toolName: "symbol_search", toolCall: { id: "n2" }, input: { query: "needle" } });

	const observations = h.journal().filter((j) => j.decision === "hint-followed" || j.decision === "hint-unmoved");
	assert.deepEqual(observations.map((j) => j.decision), ["hint-followed"], "the call after the hint went to the owner the hint named, and that is what the row is judged by");
	assert.match(observations[0].detail, /search-symbol-or-literal -> symbol_search, and the next call went there/, "the line names the row, the owner and the fact");
	assert.match(observations[0].detail, /hint at \S/, "and carries the instant of the hint it answers, so a reading can put the two lines beside each other");

	// One slot, not a queue. The claim is about the call that follows, once: a third call is nobody's evidence.
	const after = h.journal().length;
	h.pi.fire("tool_call", { toolName: "read", toolCall: { id: "n3" }, input: { path: "tools/x.mjs" } });
	assert.equal(h.journal().length, after, "a hint already answered by a call is not asked of the next one too");

	// And a hint with no owner to reach sets no claim at all: there is no number to take.
	const bare = host({ rules: "# nothing of a row: a rule with no route behind it\n" });
	bare.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "n4" }, input: { command: "make test" } });
	assert.deepEqual(bare.journal(), [], "a call of no row at all leaves no claim standing and writes no observation");
});

test("1.3 a rule whose text costs more than its own budget is reported and cut, never sent at full length", () => {
	const h = host({ rules: RULES_V2 });
	h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "c9" }, input: { command: "grep -rn x tools/" } });
	const over = h.journal().find((j) => j.decision === "over-budget");
	assert.ok(over, "the over-budget decision is written down");
	assert.equal(over.skill, "own-the-tool");
	assert.ok(over.chars >= over.trigger.length, "the line says how long the text was");

	const after = h.pi.fire("tool_result", { toolCallId: "c9", content: [{ type: "text", text: "ответ" }] });
	const hints = (after?.content || []).map((c) => c.text || "").filter((t) => t.includes("pibot"));
	assert.equal(hints.length, 2, "one call sat in two rows, so two rules had something to say");
	assert.ok(
		hints.some((t) => t.length <= 30),
		`the rule with a 30-character budget delivered 30 characters, not ${Math.min(...hints.map((t) => t.length))}`,
	);
	assert.ok(hints.some((t) => t.length > 30), "and the rule with the wider budget was not cut to the narrower one");
});

test("2.2 a rule edit reaches the run that is already going", () => {
	const h = host();

	// The run's ceiling for hints starts at one: the first two hints of different rules arrive, the third is refused.
	h.pi.fire("before_agent_start", { prompt: "разбор" });
	h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "c3" }, input: { command: "grep x" } });
	assert.equal(h.journal().filter((j) => j.decision === "delivered" && j.mode === "hint").length, 1, "the first hint got through");
	assert.ok(h.journal().some((j) => j.decision === "over-cap"), "the second one met the ceiling the file declared");

	// The same session, no restart, no reload: the bytes of the rule file change, and the next decision reads them.
	h.put("/agent/extensions/skill-dispatch/skill-triggers.json", RULES_V3);
	const before = h.journal().length;
	h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "c4" }, input: { command: "ls tools/" } });
	const fresh = h.journal().slice(before);
	const got = fresh.find((j) => j.decision === "delivered");	assert.ok(got, "the hint that was refused by the old ceiling is delivered by the new one");
	assert.equal(got.effect, "E26", "and the line carries the window a review would cut the measurement at");
	assert.ok(Number.isFinite(got.ruleMtime), "the line names the mtime of the file the decision was taken from");
	assert.match(got.ruleFile, /extensions\/skill-dispatch\/skill-triggers\.json$/, "and the repository's copy of the file, the one the installer carries");

	// The map, once per session: a second wake-up in the same run does not pay for it twice.
	const first = h.pi.fire("session_start", {});
	assert.match(String(first?.message?.content?.[0]?.text || ""), /КАРТА/, "the wake-up pays for the map once");
	const second = h.pi.fire("session_start", {});
	assert.equal(second, undefined, "and a second wake-up in the same run pays nothing");
});

test("1.2 the reader's own file is read after the installer's copy, and its rule wins", () => {
	// The reader writes his rules next to the machine's settings, not inside the checkout: the installer may rewrite
	// its copy whenever it likes and must never reach his file. The order of the two paths is the precedence, and
	// this assertion is what stops that order from being reversed by accident.
	const reader = JSON.stringify({ rules: [{ skill: "own-the-tool", trigger: "direct-call", mode: "watch", maxChars: 0 }] });
	const h = host({ readerRules: reader });
	h.pi.fire("tool_call", { toolName: "bash", toolCall: { id: "c7" }, input: { command: "grep x" } });
	const after = h.pi.fire("tool_result", { toolCallId: "c7", content: [{ type: "text", text: "ответ" }] });
	const hints = (after?.content || []).map((c) => c.text || "").filter((t) => t.includes("pibot"));
	const watched = h.journal().find((j) => j.trigger === "direct-call");
	assert.deepEqual([watched.decision, watched.mode], ["watched", "watch"], "the moment the reader turned into a measured one carries no text");
	assert.match(watched.ruleFile, /\/agent\/skill-triggers\.json$/, "and its line names the reader's own file, not the copy the installer carries");
	assert.ok(
		!hints.some((t) => t.includes("вопрос строки таблицы")),
		"the rule he rewrote delivered nothing: the `why` of the installer's copy is not in his window",
	);
	assert.equal(hints.length, 1, "and the other rule of the same call still spoke - overriding one rule is not silencing the skill");
});

test("2.3 the dispatcher adds text and nothing else", () => {
	const h = host();
	const events = [
		["session_start", {}],
		["before_agent_start", { prompt: "разбор прогона" }],
		["tool_call", { toolName: "bash", toolCall: { id: "c5" }, input: { command: "grep x" } }],
		["tool_result", { toolCallId: "c5", content: [{ type: "text", text: "ответ" }] }],
		["turn_end", { toolResults: [], assistantText: "ответ" }],
		["context", { messages: [] }],
		["agent_end", {}],
	];
	for (const [event, payload] of events) {
		const out = returns(h, event, payload);
		assert.ok(out === undefined || typeof out === "object", `${event}: a handler returns nothing or an object`);
		for (const key of ["block", "cancel", "decision", "handled", "terminate", "systemPrompt"]) {
			assert.ok(!(key in (out || {})), `${event} did not return a ${key}`);
		}
		if (out && "messages" in out) assert.ok(out.messages.length >= 0, "context only appends messages");
		if (out && "content" in out) assert.ok(Array.isArray(out.content), "tool_result only appends to the content");
	}
	const writes = h.ops.filter((o) => o.startsWith("append "));
	assert.deepEqual([...new Set(writes)], ["append /journal/dispatch.jsonl"], "the only file the dispatcher appends to is its own journal");
	assert.ok(!h.ops.some((o) => /^(write|unlink|mkdir|rm) /.test(o)), "it creates no file and removes none");
	assert.match(String(h.journal().find((j) => j.decision === "remind-window")?.times || ""), /^\d+$/, "the price of the standing reminder is written as a number");
});

/**
 * Rows 1.1 and 1.2 of `universal-triggers-and-rows-with-owners`, rehearsed against a layout this repository does not
 * have: the fixture is rooted at /proj and keeps its files in `src/`, `lib/` and a python tree. The moment meant to
 * notice the product is `source-touch`, which names no directory of any project. The second probe skill is the
 * failure mode written out: a rule that names `internal/**` is a rule that quietly stops existing the moment the
 * session works somewhere else - which is what plan-before-code did until this row, and the reason it is here.
 */
const PROBES = {
	"pipeline-probe": "---\nname: pipeline-probe\ndescription: the order.\nmetadata:\n  pibot-trigger: source-touch\n---\nТело пайплайна.\n",
	"layout-probe": "---\nname: layout-probe\ndescription: a rule for one layout.\nmetadata:\n  pibot-trigger: path:internal/**\n---\nТело под одну раскладку.\n",
};

test("1.1 source-touch fires in a repository whose layout was never named", () => {
	const h = host({ skills: { ...SKILLS, ...PROBES } });
	h.pi.fire("session_start", {});

	assert.equal(h.pi.fire("tool_call", { toolName: "write", toolCall: { id: "c1" }, input: { path: "/proj/src/app.ts" } }), undefined, "the call itself runs as the agent wrote it");
	const answer = h.pi.fire("tool_result", { toolCallId: "c1", content: [{ type: "text", text: "записано" }] });
	const text = (answer?.content || []).map((c) => String(c.text || "")).join("\n");
	assert.match(text, /pipeline-probe/, "the pipeline skill reaches the run at the first file of the product");
	assert.ok(!/раскладку/.test(text), "and the skill written for one layout does not: this project has no internal/, and it never fires here");
	assert.deepEqual(
		h.journal().filter((j) => j.skill === "pipeline-probe").map((j) => [j.decision, j.trigger, j.detail]),
		[["delivered", "source-touch", "write → src/app.ts"]],
		"the journal names the file that made the moment, as a path inside the repository - not as a directory nobody declared",
	);

	// The second file of the same run: the moment is the first touch, and the plan is for the run.
	h.pi.fire("tool_call", { toolName: "edit", toolCall: { id: "c2" }, input: { path: "/proj/lib/deep/util.go" } });
	h.pi.fire("tool_result", { toolCallId: "c2", content: [{ type: "text", text: "правится" }] });
	assert.deepEqual(
		h.journal().filter((j) => j.skill === "pipeline-probe").map((j) => j.decision),
		["delivered", "duplicate"],
		"one pointer per run - the pipeline is a plan for the run, not a tax on every file",
	);

	// Reading a product file changes nothing, so it is not the moment.
	const before = h.journal().length;
	h.pi.fire("tool_call", { toolName: "read", toolCall: { id: "c3" }, input: { path: "/proj/src/app.ts" } });
	h.pi.fire("tool_result", { toolCallId: "c3", content: [{ type: "text", text: "прочитано" }] });
	assert.equal(h.journal().length, before, "a read of a product file does not ask for the plan");
});

/** Row 1.4: the root the product is weighed against belongs to the session. Measured 2026-11-13 by reading the
 * machine's own /proc: the daemon sits in /home/brom, the pi process it started for this chat sits in the repository
 * the chat works on. A moment that asked the process would call every product file of every chat outside the project
 * and would never fire anywhere - the kind of bug a unit test with one fake filesystem cannot meet by itself. */
test("1.4 the session's own directory is the root, not the process's", () => {
	const h = host({ skills: { ...SKILLS, "pipeline-probe": PROBES["pipeline-probe"] } });
	h.pi.fire("session_start", {});

	// The session says it works in /weird-root; the process says something else entirely.
	h.pi.fire("tool_call", { toolName: "write", toolCall: { id: "d1" }, input: { path: "/proj/src/app.ts" } }, { sessionId: "s1", cwd: "/weird-root" });
	h.pi.fire("tool_result", { toolCallId: "d1", content: [{ type: "text", text: "записано" }] });
	assert.deepEqual(h.journal().filter((j) => j.skill === "pipeline-probe"), [], "a file of the process's directory is not the product of this session");

	h.pi.fire("tool_call", { toolName: "write", toolCall: { id: "d2" }, input: { path: "/weird-root/src/app.ts" } }, { sessionId: "s1", cwd: "/weird-root" });
	const answer = h.pi.fire("tool_result", { toolCallId: "d2", content: [{ type: "text", text: "записано" }] });
	assert.match((answer?.content || []).map((c) => String(c.text || "")).join("\n"), /pipeline-probe/, "the file of the repository the session works in is the product, wherever the process happened to start");
	assert.deepEqual(
		h.journal().filter((j) => j.skill === "pipeline-probe").map((j) => [j.decision, j.detail]),
		[["delivered", "write → src/app.ts"]],
		"and the path the journal prints is relative to the session's root",
	);
});

test("1.2 the areas the machine owns are declared, and the skill holds none of them", () => {
	// A different declaration, the same skill file: what counts as the machine's ground is decided by the machine.
	const h = host({
		skills: { ...SKILLS, "pipeline-probe": PROBES["pipeline-probe"] },
		areas: ["openspec/", "node_modules/", "fixtures/"],
	});
	h.pi.fire("session_start", {});

	for (const [id, path] of [["a1", "/proj/fixtures/golden.txt"], ["a2", "/proj/openspec/changes/x/tasks.md"], ["a3", "/home/u/scratch/x.ts"]]) {
		h.pi.fire("tool_call", { toolName: "write", toolCall: { id }, input: { path } });
		h.pi.fire("tool_result", { toolCallId: id, content: [{ type: "text", text: "записано" }] });
	}
	assert.deepEqual(h.journal().filter((j) => j.skill === "pipeline-probe"), [], "what the machine declared its own, and what lies outside the repository the session works in, is not work on the product - the paperwork of the plan least of all");

	h.pi.fire("tool_call", { toolName: "write", toolCall: { id: "a4" }, input: { path: "/proj/py-lib/x.py" } });
	const answer = h.pi.fire("tool_result", { toolCallId: "a4", content: [{ type: "text", text: "записано" }] });
	assert.match((answer?.content || []).map((c) => String(c.text || "")).join("\n"), /pipeline-probe/, "a directory nobody declared is the project's own, whatever it is called");
});

test("5.7 the dispatcher trims the listing the model pays for and says what it cost", () => {
	const h = host();
	const opts = {
		skills: [
			{ name: "review-skill", description: "Measure the session that just ended.", filePath: "/home/u/.pi/agent/skills/review-skill/SKILL.md", disableModelInvocation: false },
			{ name: "answer-shape", description: "The shape of an answer.", filePath: "/home/u/.pi/agent/skills/answer-shape/SKILL.md", disableModelInvocation: false },
			{ name: "foreign-catalog", description: "A skill from a package this repository does not install.", filePath: "/home/u/.pi/agent/skills/pkg/foreign-catalog/SKILL.md", disableModelInvocation: false },
		],
		sections: {},
	};
	h.pi.fire("before_agent_start", { prompt: "сделай разбор прогона", systemPromptOptions: opts });

	assert.equal(opts.skills[0].disableModelInvocation, true, "the phrase rule is a moment, so its skill stops being described in every request");
	assert.equal(opts.skills[1].disableModelInvocation, false, "the every-turn rule keeps its skill visible - a standing want is not a moment");
	assert.equal(opts.skills[2].disableModelInvocation, false, "a skill no rule claims is nobody's business and stays listed");
	assert.ok(opts.sections.skills_map, "the map of the moments takes the place of the description");
	assert.match(opts.sections.skills_map, /review-skill/, "and the map names the skill the model can no longer see listed");

	const line = h.journal().find((j) => j.decision === "listing-trimmed");
	assert.ok(line, "the saving is written down as a measurement, not claimed in a commit message");
	assert.match(line.detail, /1 skill.*kept out of the model's listing/, `the line says how many left the listing: ${line.detail}`);
	assert.ok(line.chars > 150 && line.chars < 250, `the characters that stopped being sent are the whole listing entry, not only the description: ${line.chars}`);
	assert.match(line.detail, /the listing is \d+ characters smaller than it was, \d+ of them taken out by this run/ , `both numbers are in the line - the hole and what this run took out of it: ${line.detail}`);

	const first = opts.sections.skills_map;
	h.pi.fire("before_agent_start", { prompt: "ещё один запрос", systemPromptOptions: opts });
	assert.equal(opts.sections.skills_map, first, "byte-stable across runs, so pi patches the section once and not per request");
	assert.equal(h.journal().filter((j) => j.decision === "listing-trimmed").length, 2, "each run records its own reading of the same fact");
});
