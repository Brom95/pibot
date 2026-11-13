// Holds route-guard.ts: the two seams it subscribes to, what each returns, and what neither touches. A fake pi
// records the handlers and fires them by hand, so the block is a value and no call is ever run.
//   node --test tools/agent-extensions/route-guard.wiring.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";

import { default as activate, gateFor, noteFor, makeDeps } from "./route-guard.ts";
import core from "./route-guard-core.js";

function fakePi() {
	const handlers = {};
	return {
		handlers,
		on(event, fn) {
			const list = handlers[event] || [];
			list.push(fn);
			handlers[event] = list;
		},
		async fire(event, arg) {
			let out;
			for (const fn of handlers[event] || []) out = await fn(arg, {});
			return out;
		},
	};
}

function host(over) {
	const logged = [];
	const pi = fakePi();
	// The ceiling is pinned to one here because most of this file is about the seams and the sequence, and a test
	// of the sequence should not move when a row's ceiling moves. The ceilings the machine actually runs with are
	// held by their own test below, which passes `ceiling: null` and lets the rows speak.
	activate(pi, Object.assign({ mode: () => "block", ceiling: 1, log: (line) => logged.push(line) }, over || {}));
	return { pi, logged };
}

const bash = (command, over) => Object.assign({ toolName: "bash", toolCallId: "c1", input: { command }, content: [{ type: "text", text: "the file, printed" }] }, over || {});

/** Everything the guard said about calls, with the line it says once at load taken out. */
const spoken = (logged) => logged.filter((line) => !line.startsWith("route-guard: watching the shell"));

test("the extension stands at the two seams of a call and at the boundary of a new question, nowhere else", () => {
	const h = host();
	// `agent_start` joined on 2026-11-13 with the repeat reminder: a message from the reader is a new question, and
	// a count carried across it would speak about a repeat the reader already ended by changing the subject. The
	// handler clears a counter and touches nothing else - which is what the test below holds it to.
	assert.deepEqual(Object.keys(h.pi.handlers).sort(), ["agent_start", "tool_call", "tool_result"]);
});

test("the same call sent again is named at 3, 5 and 8 and not at 9, and the answer itself is never touched", async () => {
	// Row 6.5 of the-tool-surface-pays-for-itself, 2026-11-13, replayed on a mock: three numbers are named and the
	// ninth is silent, each naming the count, the row that owns the question and the earlier answer's own words.
	// The stance is `off` here on purpose: the reminder is not a child of the table's stance - it is said about a
	// call the machine lets through under every stance, and a test that borrowed the row note for it would hide that.
	const h = host({ mode: () => "off", ceiling: null });
	const named = [];
	for (let i = 1; i <= 9; i += 1) {
		const event = bash("cat src/app.js", { toolCallId: `loop-${i}` });
		const gate = await h.pi.fire("tool_call", event);
		assert.ok(!gate || gate.block === undefined, `the ${i}-th identical call is stopped by nothing`);
		const answer = await h.pi.fire("tool_result", event);
		if (answer === undefined) continue;
		const text = answer.content.map((block) => String(block.text || "")).join("\n");
		if (/\[again\]/.test(text)) named.push(i);
		assert.match(answer.content[0].text, /^the file, printed$/, "the guard's line rides beside the answer, never inside it");
	}
	assert.deepEqual(named, [3, 5, 8], `the counts that speak, and only they: ${JSON.stringify(named)}`);
	const said = spoken(h.logged).filter((line) => /named the same call sent/.test(line));
	assert.equal(said.length, 3, `one journal record per reminder, and the journal carries ${said.length}`);
	assert.match(said.join(" | "), /sent 3 times in a row/);
	assert.match(said.join(" | "), /sent 5 times in a row/);
	assert.match(said.join(" | "), /sent 8 times in a row/);
	assert.match(said[0], /at the row read-a-file/, "one record per reminder, and the record names the row it quoted");

	// The third number is the one a reader reads in the transcript: the count, the row, and the earlier answer's
	// own words rather than a summary of them.
	const quoted = await replayThird(h);
	assert.match(quoted, /third identical call in a row \(3\)/);
	assert.match(quoted, /the table's row "read-a-file", which answers read/, "the row that owns the question is named with its tool");
	assert.match(quoted, /"the file, printed"/, "and what it quotes is the earlier answer, in its own words");

	// A message from the reader ends the count: the same command sent again after it is the first of its own.
	await h.pi.fire("agent_start", {});
	const event = bash("cat src/app.js", { toolCallId: "loop-after-a-question" });
	await h.pi.fire("tool_call", event);
	const after = await h.pi.fire("tool_result", event);
	assert.ok(after === undefined, "a message from the reader opens a new count, and the first call of it says nothing");
});

/** Sends the same call three times and hands back what the third answer carries. */
async function replayThird(h) {
	for (let i = 1; i <= 3; i += 1) {
		const event = bash("cat src/quote.js", { toolCallId: `quote-${i}` });
		await h.pi.fire("tool_call", event);
		const answer = await h.pi.fire("tool_result", event);
		if (i === 3) return answer ? answer.content.map((block) => String(block.text || "")).join("\n") : "";
	}
	return "";
}

test("a search for a name is blocked before it runs, and the reason names the tool and the way out", async () => {
	const h = host();
	const blocked = await h.pi.fire("tool_call", bash("rg -n resolveCachePath ."));
	assert.equal(blocked.block, true);
	assert.match(blocked.reason, /symbol_search/);
	assert.match(blocked.reason, /# pibot-ignore: symbol_search - /, "the way out is a line the caller can write without guessing at its shape");
	assert.match(blocked.reason, /records that you passed/, "and the caller is told what writing it does: a record, not a punishment");
	assert.equal(h.logged.at(-1), "route-guard: refused one search-symbol-or-literal call and named symbol_search");
	assert.equal(h.logged.length, 2, `the load line and the refusal, and nothing else between them: ${h.logged.join(" | ")}`);
	assert.match(h.logged[0], /^route-guard: watching the shell under mode "block"/, "a machine should say which policy it booted under");
});

test("the same row is refused once per session, and the second attempt through is annotated instead", async () => {
	const h = host();
	assert.equal((await h.pi.fire("tool_call", bash("cat main.go"))).block, true);
	assert.equal(await h.pi.fire("tool_call", bash("sed -n '1,5p' main.go")), undefined, "read-a-file was refused once already");
	const patched = await h.pi.fire("tool_result", bash("sed -n '1,5p' main.go"));
	assert.match(patched.content.at(-1).text, /read-a-file/);
	assert.equal(patched.content[0].text, "the file, printed", "the tool's own text is first and untouched");
});

test("a call the table leaves to the shell passes both seams without a word", async () => {
	const h = host();
	// `git status` was the example of a call the table leaves to the shell until 2026-11-13, when the four asking
	// verbs of git gained an owner (change universal-triggers-and-rows-with-owners). The writing verb took its
	// place here, because the claim of this test is exactly as true of it: the rows the table hands to the shell
	// cost the machine no words at all.
	for (const command of ["git commit -m 'measure: a line'", "go test ./...", "node tools/measure/bash-census.mjs"]) {
		assert.equal(await h.pi.fire("tool_call", bash(command)), undefined, command);
		assert.equal(await h.pi.fire("tool_result", bash(command)), undefined, command);
	}
	assert.deepEqual(spoken(h.logged), [], "the shell's own rows cost no words at all");
});

test("a tool other than the shell is not the guard's business at all", async () => {
	const h = host();
	assert.equal(await h.pi.fire("tool_call", { toolName: "grep", input: { pattern: "x" } }), undefined);
	assert.equal(await h.pi.fire("tool_result", { toolName: "read", input: { path: "x.go" }, content: [] }), undefined);
});

test("PIBOT_ROUTE_GUARD=note leaves the call alone and speaks afterwards; =off says nothing at all", async () => {
	const noted = host({ mode: () => "note" });
	assert.equal(await noted.pi.fire("tool_call", bash("cat main.go")), undefined, "note mode never blocks");
	assert.match((await noted.pi.fire("tool_result", bash("cat main.go"))).content.at(-1).text, /read-a-file/);
	// The history row, read the way this machine actually runs the guard (PIBOT_ROUTE_GUARD=note): the four asking
	// verbs of git arrive at a row of their own and the line names their owner, which is the half of row 2.3 of
	// universal-triggers-and-rows-with-owners that lives here rather than in the classifier's own file. A note that
	// named the row without naming the tool would send the caller back to the table to look the owner up - and the
	// whole argument for a row with an owner is that nobody has to look anything up mid-call.
	const historyCall = bash("git log --oneline -20");
	assert.equal(await noted.pi.fire("tool_call", historyCall), undefined, "and the asking verb is never blocked under note");
	const historyLine = (await noted.pi.fire("tool_result", historyCall)).content.at(-1).text;
	assert.match(historyLine, /history-questions/, "git log is met at the row of asking");
	assert.match(historyLine, /git_history/, "and the owner is named in the same sentence, not left to be remembered");

	const off = host({ mode: () => "off" });
	assert.equal(await off.pi.fire("tool_call", bash("cat main.go")), undefined);
	assert.equal(await off.pi.fire("tool_result", bash("cat main.go")), undefined);
	assert.deepEqual(off.logged, [], "off is silent at load and at the call, not merely unblocking");
});

test("a host without an event bus is told, in its own log, that nothing will be met", () => {
	const logged = [];
	activate({ settings: {} }, { log: (line) => logged.push(line), mode: () => "block" });
	assert.match(logged.join(" | "), /no event bus/);
});

test("escalate - the default - refuses once and answers the same row in place the second time", async () => {
	const h = host({ mode: () => "escalate" });
	assert.equal((await h.pi.fire("tool_call", bash("rg -n resolveCachePath ."))).block, true, "the first call at the row is refused, so the model makes the choice itself");

	const event = bash("rg -n otherName .");
	assert.equal(await h.pi.fire("tool_call", event), undefined, "the second call is not refused");
	assert.match(event.input.command, /^ripwire '\.' --grep='otherName' \|\| rg -n otherName \.$/, `the call was answered in place: ${event.input.command}`);

	const patched = await h.pi.fire("tool_result", { ...event, content: [{ type: "text", text: "<grep pattern=... />" }] });
	assert.match(patched.content[0].text, /^\[route\].*symbol_search/, "the label of a replaced call comes before the answer, not under it");
	assert.equal(patched.content[1].text, "<grep pattern=... />", "the answer itself is untouched");
});

test("a result is labelled once: the waiting entry is spent, not kept", async () => {
	// Written 2026-11-13 under the machine's `note` stance, which replaced the sequence: the guard no longer spends
	// a refusal before labelling a result, so this test asks the one thing that stayed true - a label waits for one
	// call, and a call that was never decided waits for nothing.
	const h = host({ mode: () => "note" });
	const event = bash("rg -n oneName .", { toolCallId: "label-once" });
	await h.pi.fire("tool_call", event);
	const first = await h.pi.fire("tool_result", event);
	assert.match(first.content.at(-1).text, /\[route\]/, "the note rides the answer the guard let through, as its own block");
	assert.equal(first.content.at(0).text, "the file, printed", "the answer itself is not rewritten");
	const again = await h.pi.fire("tool_result", { ...event, content: [{ type: "text", text: "the same bytes, asked again" }] });
	assert.equal(again, undefined, "a spent label is not attached to a second result: nothing waits for a call that already answered");
	const unguarded = await h.pi.fire("tool_result", { ...bash("echo a row of its own"), id: "never-decided" });
	assert.equal(unguarded, undefined, "a call the guard did not decide carries no line of the guard's own");
});

test("the mode a session runs under is the environment's, and nothing else decides it", () => {
	const was = process.env.PIBOT_ROUTE_GUARD;
	try {
		process.env.PIBOT_ROUTE_GUARD = "";
		assert.equal(makeDeps({ log: () => undefined }).mode(), "note", "no setting means the machine's stance: accompany the call, never stop it");
		process.env.PIBOT_ROUTE_GUARD = "off";
		assert.equal(makeDeps({ log: () => undefined }).mode(), "off");
		process.env.PIBOT_ROUTE_GUARD = "NoTe";
		assert.equal(makeDeps({ log: () => undefined }).mode(), "note", "a mode typed in any case is the mode asked for");
		process.env.PIBOT_ROUTE_GUARD = "escalate";
		assert.equal(makeDeps({ log: () => undefined }).mode(), "escalate", "the stance a reading wants is one variable away");
	} finally {
		if (was === undefined) delete process.env.PIBOT_ROUTE_GUARD;
		else process.env.PIBOT_ROUTE_GUARD = was;
	}
});

test("the machine's own stance accompanies a routed call and stops nothing", async () => {
	// Row 6.4 of the-tool-surface-pays-for-itself, 2026-11-13: the refusals are out of the machine's way, so a call
	// at a routed row runs and its answer comes back carrying the line naming the row and the tool it points at.
	// Nothing in the path writes a refusal word into the journal, and the same call three times over is accompanied
	// three times rather than stopped once and argued with twice.
	const h = host({ mode: () => "note" });
	for (let i = 0; i < 3; i += 1) {
		const event = bash(`cat tools/agent-rules/AGENTS.md`, { toolCallId: `accompany-${i}` });
		const call = await h.pi.fire("tool_call", event);
		assert.ok(!call || call.block === undefined, `the ${i + 1}-th call at the row is stopped by nothing`);
		const answer = await h.pi.fire("tool_result", event);
		assert.match(answer.content.at(-1).text, /\[route\][^\n]*read-a-file/, "the answer carries the line naming the row and its tool");
		assert.doesNotMatch(answer.content.at(0).text, /\[route\]/, "the caller's own bytes come back unaltered");
	}
});

// The ceiling is the second half of the same knob, and it is what makes `block` a hard gate rather than a synonym
// of escalate: at a big number every call the table routes is refused, which is the stance a measurement run may
// want to hold a session to, and at zero the guard asks for nothing and only answers. A number the environment
// cannot set is a stance written into a file and argued about forever.
test("how many refusals a row may buy: the machine's number wins, and its absence means the row decides", () => {
	const was = process.env.PIBOT_ROUTE_GUARD_CEILING;
	try {
		delete process.env.PIBOT_ROUTE_GUARD_CEILING;
		assert.equal(makeDeps({ log: () => undefined }).ceiling, null, "no setting means the rows decide, which is not the same as one");
		process.env.PIBOT_ROUTE_GUARD_CEILING = "0";
		assert.equal(makeDeps({ log: () => undefined }).ceiling, 0, "zero is asked for and means refuse nothing");
		process.env.PIBOT_ROUTE_GUARD_CEILING = " 3 ";
		assert.equal(makeDeps({ log: () => undefined }).ceiling, 3, "a number with spaces around it is the number asked for");
		process.env.PIBOT_ROUTE_GUARD_CEILING = "hundred";
		assert.equal(makeDeps({ log: () => undefined }).ceiling, null, "a word where a number was typed falls back to the rows, not to a surprise");
		process.env.PIBOT_ROUTE_GUARD_CEILING = "-2";
		assert.equal(makeDeps({ log: () => undefined }).ceiling, null, "a negative refusal count is not a thing, and is not obeyed");
	} finally {
		if (was === undefined) delete process.env.PIBOT_ROUTE_GUARD_CEILING;
		else process.env.PIBOT_ROUTE_GUARD_CEILING = was;
	}
});

// The ceilings the machine ships with, called one by one through the host that runs with them. These are not
// figures of speech: `read-a-file` is the dearest habit in the transcripts of thirty days and is refused the most,
// and `list-what-is-there` is refused least because the tool on its far side was measured answering in 37 506
// bytes, which is more than the caller spent - see `CEILINGS` in the core for the numbers behind each row.
test("the ceilings the machine ships with: the whole-file read twelve times, the name six, the listing twice", async () => {
	const h = host({ mode: () => "escalate", ceiling: null });
	for (let n = 1; n <= 12; n++) {
		const blocked = await h.pi.fire("tool_call", bash(`cat part${n}.go`, { toolCallId: `r${n}` }));
		assert.equal(blocked.block, true, `the read row is refused hardest and longest: refusal ${n} of 12`);
		assert.match(blocked.reason, new RegExp(`this is refusal ${n} of 12`), blocked.reason);
	}
	assert.equal(
		await h.pi.fire("tool_call", bash("cat part13.go", { toolCallId: "r13" })),
		undefined,
		"a thirteenth refusal of a row in one session is the guard repeating itself, which is what the ceiling is for",
	);

	for (let n = 1; n <= 6; n++) {
		assert.equal((await h.pi.fire("tool_call", bash(`rg -n name${n} .`, { toolCallId: `s${n}` }))).block, true, `the search row is refused ${n} of 6 times`);
	}
	const answered = bash("rg -n sevenName .", { toolCallId: "s7" });
	assert.equal(await h.pi.fire("tool_call", answered), undefined, "and answered in place after the sixth refusal");
	assert.match(answered.input.command, /^ripwire '\.' --grep='sevenName' \|\| /, `the row was answered by the index: ${answered.input.command}`);

	assert.equal((await h.pi.fire("tool_call", bash("ls", { toolCallId: "l1" }))).block, true, "the listing row is pointed, because the tool on its far side costs 14 600 tokens");
	assert.equal((await h.pi.fire("tool_call", bash("ls src", { toolCallId: "l2" }))).block, true, "twice");
	assert.equal(
		await h.pi.fire("tool_call", bash("ls src/cmd", { toolCallId: "l3" })),
		undefined,
		"and then left alone, because pushing this row further would spend tokens in order to save them",
	);
});

test("a ceiling of zero refuses nothing and answers the row in place from the first call", async () => {
	const h = host({ mode: () => "escalate", ceiling: 0 });
	const event = bash("rg -n firstName .");
	assert.equal(await h.pi.fire("tool_call", event), undefined, "no refusal is asked for, so none is made");
	assert.match(event.input.command, /^ripwire '\.' --grep='firstName' \|\| rg -n firstName \.$/, `answered from the first call: ${event.input.command}`);
});

test("every tool the guard names is a name a session of this machine is actually given", () => {
	// The refusal sends a caller to a tool by name. A name no session can be given is the defect this repository
	// already has a checker for in guidance text; here the same claim is held over the guard's own table.
	const table = readFileSync(join(import.meta.dirname, "..", "agent-rules", "AGENTS.md"), "utf8");
	for (const [bucket, route] of core.ROUTE) {
		assert.ok(table.includes(route.tool), `${route.tool} (${bucket}) is not named by the table the guard cites`);
	}
	for (const row of [...core.ROUTE.keys(), "count-something", "build-or-test", "version-history", "the-machine-itself", "shell-glue", "unrouted"]) {
		assert.ok(table.includes(row), `the table lost the row "${row}" the guard and the census both group by`);
	}
});

test("the decision made over an event and the decision made over a bare command are the same function", () => {
	const counts = new Map();
	const waiting = new Map();
	const deps = makeDeps({ mode: () => "escalate", ceiling: 1, log: () => undefined });
	const a = gateFor(bash("grep -rn Thing ."), deps, counts, waiting);
	assert.equal(a.block, true);
	const b = core.decide("grep -rn Thing .", { counts, mode: deps.mode(), ceiling: deps.ceiling });
	assert.equal(b.action, "substitute", "the gate and the core share one tally and one ceiling, so a row refused once at ceiling 1 is answered the next time");
	const event = bash("grep -rn Other .");
	gateFor(event, deps, counts, waiting, new Map());
	assert.notEqual(event.input.command, "grep -rn Other .", "the gate rewrote the call it let through");
	const patched = noteFor(event, deps, new Map(), waiting);
	assert.match(patched.content[0].text, /^\[route\][\s\S]*symbol_search/, "the answer is labelled with the tool it came from, in front of the bytes");
});

// The number a note states is a claim about the session, and it was wrong: both halves of the seam asked the core
// to decide, and every decision advances the tally of its row. Measured live on this machine the evening the
// guard went in (2026-11-11): a row the session had met twice announced itself as met four times, and by the end
// of the same run the same row was reporting itself at six. So the gate decides once, and the result half only
// says what the gate left for it to say - which is also what keeps a note off a call the guard never read.
test("one call, one count: the tally a note states is the number of calls the gate met", async () => {
	const h = host({ mode: () => "note" });
	const first = bash("cat one.go", { toolCallId: "n1" });
	assert.equal(await h.pi.fire("tool_call", first), undefined, "note mode never interferes");
	const one = await h.pi.fire("tool_result", first);
	assert.match(one.content.at(-1).text, /read-a-file/, "the call at the row is annotated");
	assert.doesNotMatch(one.content.at(-1).text, /\(\d+ such calls/, `the first call of the row is the first: ${one.content.at(-1).text}`);

	const second = bash("cat two.go", { toolCallId: "n2" });
	await h.pi.fire("tool_call", second);
	const two = await h.pi.fire("tool_result", second);
	assert.match(two.content.at(-1).text, /\(2 such calls this session\)/, `two calls met, and the note says two: ${two.content.at(-1).text}`);

	// A result nobody gated is not the guard's to annotate: it has no decision of its own, and inventing one would
	// be the second reading the tally was wrong for.
	const ungated = bash("cat three.go", { toolCallId: "n3" });
	assert.equal(await h.pi.fire("tool_result", ungated), undefined, "a call the gate never met gets no sentence");
});

// The other way out, and the one that leaves something behind. A refusal ends the conversation; a declaration
// continues it and puts the reason where the analysis can read it - which is the only honest answer to the
// question the analysis exists to ask: what this user is short of, and which tool the agent believes will not do
// the job. Master's word on 2026-11-12, in answer to whether the guard should block or replace: neither, when the
// caller is willing to say why.
test("a declared pass runs exactly as the caller wrote it, and the caller's words become a line in the log", async () => {
	const h = host();
	const passed = await h.pi.fire(
		"tool_call",
		bash("# pibot-ignore: symbol_search - the index does not read this generated file\nrg -n resolveCachePath ."),
	);
	assert.equal(passed, undefined, "not blocked, not rewritten");
	assert.match(
		spoken(h.logged).join("\n"),
		/passed one search-symbol-or-literal call the caller passed on symbol_search for symbol_search - reason: the index does not read this generated file/,
		`the reason is carried whole to the log: ${spoken(h.logged).join(" | ")}`,
	);

	// The call is still the caller's own afterwards: nothing waits on the result, so the answer comes back as the
	// shell wrote it and no sentence is added to it.
	const after = await h.pi.fire("tool_result", bash("rg -n resolveCachePath .", { toolCallId: "c1" }));
	assert.equal(after, undefined, "a passed call is not annotated either - the caller already said its piece");

	// A pass without a reason still runs, and the log says there was none. A tax paid without an answer is data
	// too, and its shape is what tells the analysis to go and ask the caller later.
	const quiet = host();
	await quiet.pi.fire("tool_call", bash("# pibot-ignore: symbol_search\nrg -n name ."));
	assert.match(spoken(quiet.logged).join("\n"), /no reason given/);
});

// Every other sentence the guard writes is meant to be read by the model. This one is meant to be counted, and a
// number taken out of prose moves each time the prose is rewritten: the morning the stamp went in, the reading
// charged to the shell the calls its own index had answered, because nothing in the transcript said otherwise.
test("an answered call carries the line that makes it countable, naming its row and its own id", () => {
	const counts = new Map();
	const waiting = new Map();
	const deps = makeDeps({ mode: () => "escalate", ceiling: 1, log: () => undefined });
	gateFor(bash("grep -rn Thing ."), deps, counts, waiting);
	const event = bash("grep -rn Other .", { toolCallId: "call-42" });
	gateFor(event, deps, counts, waiting, new Map());
	const patched = noteFor(event, deps, new Map(), waiting);
	const text = patched.content[0].text;
	assert.match(text, /^\[route\]/, "the sentence the caller reads still comes first");
	assert.match(text, /<!-- pibot:route-guard action=substitute row=search-symbol-or-literal call=call-42 -->/);
});

test("a call the guard only annotates carries no such line, because the shell did answer it", () => {
	const counts = new Map();
	const remembered = new Map();
	const deps = makeDeps({ mode: () => "note", ceiling: 9, log: () => undefined });
	const event = bash("grep -rn Thing .", { toolCallId: "call-7" });
	gateFor(event, deps, counts, new Map(), remembered);
	const patched = noteFor(event, deps, remembered, new Map());
	const text = patched.content.map((b) => b.text).join("");
	assert.match(text, /\[route\] this call answers "search-symbol-or-literal"/, "the note is still written");
	assert.doesNotMatch(text, /action=substitute/, "and it is not counted as an answer the guard produced");
});
