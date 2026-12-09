// Holds tools/agent-extensions/pibot-integration.ts - the tools whose act is the bridge's or the process's that
// carries this conversation: the question tool for the reader, the one restart a run may reach, the journal reader.
// The restart cases came over from workbench.wiring.test.mjs with their assertions unchanged; what moved with them
// is the module under test and the fake deps it is wired with (row 2.1 of bridge-tools-and-session-handoff).
// The fake names its own paths, so no case reads a scratch file as this machine's marker.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdtempSync, mkdirSync, readFileSync, existsSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import * as unit from "./pibot-integration.ts";
import { makeDeps, makeHostRestartState, buildTools, hostSettledGuard, default as activate } from "./pibot-integration.ts";

function text(result) {
	return result.content.map((c) => c.text).join("");
}

function tool(f, name) {
	const found = f.tools.find((t) => t.name === name);
	assert.ok(found, "the tool is built: " + name);
	return found;
}

function shaOf(file) {
	return createHash("sha256").update(readFileSync(file)).digest("hex");
}

// The fake the restart cases came over with: the same keys, the same injectable clock, so crossing the window is a
// move of a number and never a wait. The marker path is the scratch directory's; the window keeps the value the
// case names, which is the ten minutes the answers quote.
function fakeDeps(o) {
	const opts = o || {};
	const dir = mkdtempSync(join(tmpdir(), "pibot-integration-"));
	const clock = opts.clock || { value: 1000 };
	const f = { dir: dir, clock: clock, calls: { program: [] } };
	f.deps = makeDeps({
		log: () => undefined,
		now: () => clock.value,
		cwd: () => dir,
		runProgram: async (argv) => {
			f.calls.program.push(argv);
			return { code: 0, stdout: "", stderr: "", killed: false, failedToStart: null };
		},
		restartMarkerFile: () => join(dir, "cache", "self-restart", "marker.json"),
		selfRestartWindowMs: opts.windowMs === undefined ? 600000 : opts.windowMs,
		sessionToolInventory: () => (opts.inventory === undefined ? null : opts.inventory),
	});
	return f;
}

// The same facts the restart needs: where the marker lives, how long the window is, and a clock the case moves.
function restartHarness(o) {
	const opts = Object.assign({ clock: { value: 1000 } }, o || {});
	const f = fakeDeps(opts);
	mkdirSync(dirname(f.deps.restartMarkerFile()), { recursive: true });
	const host = makeHostRestartState();
	f.tools = buildTools(f.deps, host);
	f.host = host;
	f.marker = f.deps.restartMarkerFile();
	f.shuts = 0;
	f.lines = [];
	f.deps.log = (line) => { f.lines.push(line); };
	f.ctx = { shutdown: () => { f.shuts++; } };
	return f;
}

test("the bridge extension registers the question tool, the two machine tools and the hand-off tool, and nothing else", () => {
	const registered = [];
	activate({ registerTool: (t) => registered.push(t) }, {
		runProgram: async () => ({ code: 0, stdout: "", stderr: "", killed: false, failedToStart: null }),
		cwd: () => process.cwd(),
	});
	const names = registered.map((t) => String(t.name)).sort();
	assert.deepEqual(names, ["ask_user_question", "journal", "next_session", "restart_host", "send_file"], "registered: " + names.join(", "));
	// The reach each tool carries on this unit's first day of its own is pinned here, because row 2.1 is a move and
	// not a change of reach: the question tool is declared today (user-ask.ts sets no exposure field on it), and the
	// two machine tools follow the mode rule the workbench applied to them while they stood there.
	const byName = {};
	for (const t of registered) byName[String(t.name)] = t;
	assert.notEqual(String(byName.ask_user_question.exposure || "direct"), "deferred", "the question tool keeps the reach its own definition gives it");
});

test("a codemode-only session is handed this unit's machine tools deferred, and another mode declares them", () => {
	const tools = buildTools(makeDeps({}), makeHostRestartState());
	const declared = tools.filter((t) => String(t.exposure || "direct") !== "deferred").map((t) => String(t.name));
	assert.deepStrictEqual(declared, [], declared.length + " tool(s) of this unit stand declared to a codemode-only session: " + declared.join(", "));
	const names = tools.map((t) => String(t.name)).sort();
	assert.deepEqual(names, ["journal", "next_session", "restart_host", "send_file"], "the machine tools this unit registers: " + names.join(", "));
	const other = buildTools(makeDeps({}), makeHostRestartState(), "plain-tools");
	const deferred = other.filter((t) => t.exposure === "deferred").map((t) => String(t.name));
	assert.deepStrictEqual(deferred, [], "in another mode no machine tool of this unit is deferred: " + deferred.join(", "));
});

// ---- restart_host (change the-agent-restarts-its-own-host) ----

// Row 5.6 of the work-restarts-when-the-work-needs-it change, come over with the tool (row 2.1 of
// bridge-tools-and-session-handoff): "Кроме того, ты волен перезапускать себя столько, сколько тебе нужно" - a
// standing word, not one tap per need. The proof belongs in the description, because of what today's reading
// showed: the ask of 11:11:06 armed the marker, pi was asked to shut down at 11:11:35, and the host started at
// 10:03:52 was still answering at 11:26 (proc 2125572, etimes 4502) - so a session that restarted itself and did
// not check cannot know whether it did.
test("the standing word for restarting (5.6)", () => {
	const f = restartHarness();
	const r = tool(f, "restart_host");
	const d = r.description;
	assert.match(d, /as often as (the work|the session|it|you) needs/i, "the standing permission is carried in the description: " + d.slice(0, 600));
	assert.match(d, /ten-minute window|window marker/i, "and the guard that still limits the rate: " + d.slice(0, 600));
	assert.match(d, /md5|which copy|installed copy/i, "and the reading that says whether the new process loaded the installed code: " + d.slice(0, 600));
	rmSync(f.dir, { recursive: true, force: true });
});

test("the restart tool is there by name, and its ask arms an act that ends nothing yet (2.1, 2.2)", async () => {
	const f = restartHarness();
	const ask = await tool(f, "restart_host").execute("c1", { note: "\u043f\u0435\u0440\u0435\u0437\u0430\u043f\u0443\u0441\u0442\u0438 \u0441\u0432\u043e\u0439 \u043f\u0440\u043e\u0446\u0435\u0441\u0441 \u043f\u043e\u0441\u043b\u0435 \u0442\u043e\u0433\u043e, \u043a\u0430\u043a \u0434\u043e\u043f\u0438\u0448\u0435\u0448\u044c" }, undefined, undefined, f.ctx);
	assert.equal(f.shuts, 0, "the ask made no shutdown request: pi is asked at the settle boundary, not here");
	assert.equal(ask.details.armed, true, "the ask is armed: " + text(ask).slice(0, 80));
	assert.equal(ask.details.refused, false, "and it was accepted, on a harness that can shut down");
	const marker = JSON.parse(readFileSync(f.marker, "utf8"));
	assert.equal(marker.at, 1000, "the marker names the accepted ask's time: " + JSON.stringify(marker));
	console.log("RESTART ARMED shuts_after_ask=" + f.shuts + " marker=" + JSON.stringify(marker));
	assert.equal(marker.note, "\u043f\u0435\u0440\u0435\u0437\u0430\u043f\u0443\u0441\u0442\u0438 \u0441\u0432\u043e\u0439 \u043f\u0440\u043e\u0446\u0435\u0441\u0441 \u043f\u043e\u0441\u043b\u0435 \u0442\u043e\u0433\u043e, \u043a\u0430\u043a \u0434\u043e\u043f\u0438\u0448\u0435\u0448\u044c", "and the reader's ask travels into it: a reason that outlives the process");
	assert.match(f.lines.join(" "), /the ask named: \u043f\u0435\u0440\u0435\u0437\u0430\u043f\u0443\u0441\u0442\u0438/, "and into the journal line: " + f.lines.join(" | ").slice(0, 200));
	assert.equal(f.lines.filter((l) => l.startsWith("self-restart: armed")).length, 1, "the accepted ask writes exactly one journal line: " + f.lines.join(" | "));
	assert.match(f.lines.join(" "), /window 10m0s/, "and it names the window it wrote: " + f.lines.join(" | ").slice(0, 200));
	const settled = hostSettledGuard(f.deps, f.host);
	await settled({}, f.ctx);
	console.log("RESTART SETTLE shutdowns=" + f.shuts);
	assert.equal(f.shuts, 1, "the settle boundary made exactly one request");
	await settled({}, f.ctx);
	await settled({}, f.ctx);
	assert.equal(f.shuts, 1, "and never a second one for one armed ask, however many settles follow");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the window is kept outside the process: a second ask inside it is refused, past it accepted (2.3)", async () => {
	const f = restartHarness({ windowMs: 600000 });
	const first = await tool(f, "restart_host").execute("c1", {}, undefined, undefined, f.ctx);
	assert.ok(text(first).startsWith("restart_host: armed"), "the first ask is taken: " + text(first).slice(0, 60));
	assert.equal(JSON.parse(readFileSync(f.marker, "utf8")).note, "", "and an ask with no note is still an ask: the note is not a gate");
	const bytesBefore = statSync(f.marker).size;
	const shaBefore = shaOf(f.marker);
	f.clock.value = 60000; // 59s after the accepted ask, inside the window
	const second = await tool(f, "restart_host").execute("c2", {}, undefined, undefined, f.ctx);
	const body = text(second);
	assert.equal(second.details.refused, true, "the second ask inside the window is refused: " + body.slice(0, 90));
	assert.match(body, /is 59s old/, "the refusal gives the age it measured: " + body.slice(0, 200));
	assert.match(body, /runs after (\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})/, "and the moment the window clears: " + body.slice(0, 240));
	assert.match(body, /project directory/, "and that the window is the directory's, so a second chat shares it: " + body.slice(0, 300));
	assert.equal(f.lines.filter((l) => l.startsWith("self-restart: refused")).length, 1, "and the refusal writes exactly one journal line: " + f.lines.join(" | ").slice(0, 240));
	assert.equal(statSync(f.marker).size, bytesBefore, "the refusal left the marker byte for byte as it was: " + bytesBefore + " then " + statSync(f.marker).size);
	console.log("RESTART WINDOW marker bytes=" + bytesBefore + " then=" + statSync(f.marker).size + " sha_same=" + (shaBefore === shaOf(f.marker)) + " refusal=" + body.match(/is \d+[ms][^:]* old/)[0]);
	assert.equal(f.shuts, 0, "and no process was ended by the refusal");
	f.clock.value = 601001; // past the window, as a fresh process would find it
	const third = await tool(f, "restart_host").execute("c3", {}, undefined, undefined, f.ctx);
	assert.ok(text(third).startsWith("restart_host: armed"), "past the window the ask is taken again: " + text(third).slice(0, 60));
	rmSync(f.dir, { recursive: true, force: true });
});

test("a harness with no shutdown request is refused, and writes no marker (2.4)", async () => {
	const f = restartHarness();
	const ask = await tool(f, "restart_host").execute("c1", {}, undefined, undefined, {});
	assert.match(text(ask), /refused/, text(ask).slice(0, 80));
	assert.match(text(ask), /`ctx\.shutdown` is absent/, "the refusal names what is missing: " + text(ask).slice(0, 160));
	assert.equal(existsSync(f.marker), false, "no marker at " + f.marker + ": nothing was accepted, so no later process is disarmed by an act that never happened");
	assert.equal(f.host.armed, false, "nothing is armed");
	assert.equal(f.shuts, 0, "and nothing ended");
	rmSync(f.dir, { recursive: true, force: true });
});

test("an ask whose marker will not read back is refused rather than taken unguarded", async () => {
	const f = restartHarness();
	f.deps.writeJson = () => undefined; // the marker cannot land
	const ask = await tool(f, "restart_host").execute("c1", {}, undefined, undefined, f.ctx);
	assert.match(text(ask), /could not be written and read back/, text(ask).slice(0, 120));
	assert.equal(f.host.armed, false, "an unguarded restart is not armed");
	assert.equal(f.shuts, 0, "and nothing ended");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the restart reaches no process by any other route (2.5)", async () => {
	const f = restartHarness();
	const t = tool(f, "restart_host");
	const src = t.execute.toString();
	const forbidden = src.match(/spawn|exec\(|child_process|systemctl|systemd-run|go build|\.kill\(|SIGKILL|SIGTERM/g) || [];
	assert.deepEqual(forbidden, [], "the tool's own code runs no build, no service manager and no signal: " + forbidden.join(", "));
	await t.execute("c1", {}, undefined, undefined, f.ctx);
	assert.equal(f.calls.program.length, 0, "and the ask started no program while it ran");
	await hostSettledGuard(f.deps, f.host)({}, f.ctx);
	assert.equal(f.calls.program.length, 0, "nor did the settle boundary");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the restart description carries the window, the service, and what the tool cannot check (3.2)", () => {
	const f = restartHarness();
	const d = tool(f, "restart_host").description;
	assert.match(d, /ten minutes|PIBOT_SELF_RESTART_WINDOW_MS/, "the window is in the text the agent reads before calling");
	assert.match(d, /cannot check that/, "and the words that the reader's word is not verified by the tool");
	assert.match(d, /no build, no service manager/, "and what it never touches");
	assert.match(d, /(reader's restart command|Go code)/, "and where the other restart lives");
	const all = d + " " + tool(f, "restart_host").promptGuidelines.join(" ");
	assert.match(all, /question open when the host ends|leave a question open/, "and the rule about asking in the same turn");
	rmSync(f.dir, { recursive: true, force: true });
});

// The seam the split is about: the ask that arms and the boundary that carries it out stand in one unit, so
// the handler this unit subscribes is the one the armed ask reaches. A tool built from a different host state
// would arm a state nobody is watching, which is what an earlier form of this case mistook for a pass.
test("this unit subscribes the settle boundary an armed ask waits on, and it makes the one request", async () => {
	const f = restartHarness();
	const handlers = [];
	const built = [];
	activate({ registerTool: (t) => built.push(t), on: (name, handler) => { handlers.push({ name: name, handler: handler }); } }, f.deps);
	const settled = handlers.filter((h) => h.name === "agent_settled");
	assert.equal(settled.length, 1, "this unit subscribes agent_settled exactly once: " + handlers.map((h) => h.name).join(", "));
	const tool = built.find((t) => String(t.name) === "restart_host");
	assert.ok(tool, "the unit registered no restart tool: " + built.map((t) => t.name).join(", "));
	await tool.execute("c1", {}, undefined, undefined, f.ctx);
	assert.equal(f.shuts, 0, "the ask alone ends nothing");
	await settled[0].handler({}, f.ctx);
	assert.equal(f.shuts, 1, "the boundary the unit subscribed makes exactly one request: " + f.shuts);
	await settled[0].handler({}, f.ctx);
	assert.equal(f.shuts, 1, "and never a second one");
	rmSync(f.dir, { recursive: true, force: true });
});


// Row 2.2 of bridge-tools-and-session-handoff: the statement a run writes about its own ending is written by
// THIS unit, because the ending of a run is a fact the bridge reads across the pipe. The two spellings that
// carry it - the custom type of the entry and the kind names inside it - are read out of the Go files that
// compare them, not remembered here: one drifted character and the bridge answers an unrecognised cause, which
// is the failure this split exists to keep impossible. Both Go files are opened as text, so a rename there
// turns this case red on the same run instead of in the next deploy.
const REPO = join(import.meta.dirname, "..", "..");
function goSource(rel) {
	return readFileSync(join(REPO, rel), "utf8");
}
function goEntryType() {
	const found = /\bRunEndingEntryType\s*=\s*"([^"]*)"/.exec(goSource("internal/agent/pi/run_ending_statement.go"));
	assert.ok(found, "internal/agent/pi/run_ending_statement.go names no RunEndingEntryType string constant to compare against");
	return found[1];
}
function goEndingSpellings() {
	const source = goSource("internal/contract/run_ending.go");
	const spellings = [];
	const re = /\bRunEnding\w+\s*=\s*"([^"]*)"/g;
	let found;
	while ((found = re.exec(source)) !== null) spellings.push(found[1]);
	assert.ok(spellings.length >= 4, "internal/contract/run_ending.go offers " + spellings.length + " ending spellings, where this change names four: " + spellings.join(", "));
	return spellings;
}

test("the unit that writes a run's ending statement writes it in the Go side's own spelling (2.2)", async () => {
	const f = restartHarness();
	const handlers = {};
	const appended = [];
	activate({
		registerTool: () => undefined,
		on: (name, handler) => { handlers[name] = handler; },
		appendEntry: (customType, data) => appended.push({ customType: customType, data: data }),
	}, f.deps);
	assert.equal(typeof unit.RUN_ENDING_ENTRY_TYPE, "string", "this unit exports no RUN_ENDING_ENTRY_TYPE, so the statement of a run's ending is still written by another unit and nothing here appends it. Run-ending names this unit exports: " + (Object.keys(unit).filter((k) => /Ending/.test(k)).join(", ") || "(none)"));
	assert.ok(handlers.agent_end, "this unit subscribes no agent_end, the boundary pi hands the run's own messages to: " + Object.keys(handlers).join(", "));
	await handlers.agent_end({ type: "agent_end", messages: [] }, { cwd: f.dir });
	assert.equal(appended.length, 1, "one run writes exactly one statement into the agent's own record: " + JSON.stringify(appended));
	const goType = goEntryType();
	assert.equal(appended[0].customType, goType, "the custom type written here is the string that Go file compares incoming entries against - read out of it, not remembered here");
	assert.equal(unit.RUN_ENDING_ENTRY_TYPE, goType, "and the constant this unit exports is that same string");
	const spellings = goEndingSpellings();
	const written = appended[0].data.kind;
	assert.ok(spellings.includes(written), "the kind the statement carries (" + written + ") is not one of the spellings internal/contract/run_ending.go offers (" + spellings.join(", ") + "): the bridge would answer an unrecognised cause");
	const writerKinds = { RUN_ENDING_NO_ANSWER_WORDS: unit.RUN_ENDING_NO_ANSWER_WORDS, RUN_ENDING_CALL_NOT_EXECUTED: unit.RUN_ENDING_CALL_NOT_EXECUTED, RUN_ENDING_ABORTED: unit.RUN_ENDING_ABORTED };
	for (const name of Object.keys(writerKinds)) {
		assert.equal(typeof writerKinds[name], "string", "this unit exports no " + name);
		assert.ok(spellings.includes(writerKinds[name]), name + " is spelled as \"" + writerKinds[name] + "\" here and appears in no spelling of internal/contract/run_ending.go (" + spellings.join(", ") + ")");
	}
	console.log("ENDING STATEMENT BY pibot-integration entry=" + appended[0].customType + " kind=" + written + " spellings=" + spellings.join(","));
// Row 3.1 of bridge-tools-and-session-handoff: a run may ask for the session that comes after its own, and the
// tool that takes the ask says whose act carries it out. The precedent for the words is restart_host: a tool
// that arms an act this process never performs has to say so, because an answer that promised a session this
// process opens would be read as one that already happened.
test("the unit registers the hand-off tool, measures the ask, and refuses one with no command (3.1)", async () => {
	const f = restartHarness();
	const handOff = tool(f, "next_session");
	const empty = await handOff.execute("h1", { command: "   " }, undefined, undefined, f.ctx);
	assert.match(text(empty), /refused/, "an ask with no command is refused out loud: " + text(empty).slice(0, 220));
	assert.equal(f.lines.filter((l) => l.startsWith("hand-off: armed")).length, 0, "a refused ask arms nothing and writes no journal line: " + f.lines.join(" | "));
	const missing = await handOff.execute("h2", {}, undefined, undefined, f.ctx);
	assert.match(text(missing), /command/, "and the refusal names the argument that was missing: " + text(missing).slice(0, 220));
	const asked = await handOff.execute("h3", { command: "Check what the previous session committed and report what is still unverified.", reason: "the change is worked in more than one session" }, undefined, undefined, f.ctx);
	const answer = text(asked);
	assert.match(answer, /bridge/, "the answer names whose act carries the ask out: " + answer.slice(0, 300));
	assert.match(answer, /after this run ends|at this run's settle/, "and the moment it is carried out, which is never during this run: " + answer.slice(0, 300));
	assert.match(answer, /never|no session/, "and it says what this process does not do: " + answer.slice(0, 300));
	assert.ok(answer.indexOf("Check what the previous session committed and report what is still unverified.") >= 0, "with the command carried whole rather than summarised: " + answer.slice(0, 420));
	assert.equal(asked.details.armed, true, "the ask is armed for this session's ending, which is what the ending writes: " + JSON.stringify(asked.details));
	assert.equal(f.lines.filter((l) => l.startsWith("hand-off: armed")).length, 1, "and one accepted ask writes exactly one journal line: " + f.lines.join(" | "));
// Row 3.2 of bridge-tools-and-session-handoff (design decision 3): the order is armed at the call and written at
// the run's ending as ONE entry of custom type `pibot:session-handoff`, beside the `pibot:run-ending` statement -
// at the boundary pi hands the run's own messages, because a write made from the tool call would sit before this
// run's messages in the record and break the positional reading the bridge uses to find the order of a run.
test("the armed order is written once, at the run's ending, beside the statement of the ending (3.2)", async () => {
	const f = restartHarness();
	const handlers = {};
	const appended = [];
	// The ask and the boundary that writes it must be the same unit's: the tool this activation registered is the
	// one whose armed state the ending reads, so the fixture keeps what registerTool was handed rather than
	// building a second tool from a second host state.
	const built = [];
	activate({
		registerTool: (t) => built.push(t),
		on: (name, handler) => { handlers[name] = handler; },
		appendEntry: (customType, data) => appended.push({ customType: customType, data: data }),
	}, f.deps);
	const tool = built.find((t) => String(t.name) === "next_session");
	assert.ok(tool, "this activation registered no hand-off tool: " + built.map((t) => String(t.name)).join(", "));
	const asked = await tool.execute("h1", { command: "Check what the previous session committed and report what is still unverified.", reason: "the change is worked in more than one session" }, undefined, undefined, f.ctx);
	assert.equal(asked.details.armed, true, "the call arms the order: " + JSON.stringify(asked.details));
	assert.equal(appended.length, 0, "and nothing stands in the record yet: the order is this run's, and it is written only when the run reaches its ending - the tool-call write would sit before this run's messages. Appended so far: " + JSON.stringify(appended.map((e) => e.customType)));
	await handlers.agent_end({ type: "agent_end", messages: [{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "The answer this run wrote." }] }] }, { cwd: f.dir });
	const orders = appended.filter((e) => e.customType === "pibot:session-handoff");
	assert.equal(orders.length, 1, "exactly one hand-off order stands in the agent's own record: " + JSON.stringify(appended.map((e) => e.customType)));
	assert.deepEqual(appended.map((e) => e.customType), ["pibot:run-ending", "pibot:session-handoff"], "the order is written at the same boundary as the statement of the ending, and beside it: " + JSON.stringify(appended.map((e) => e.customType)));
	const order = orders[0].data;
	assert.equal(order.command, "Check what the previous session committed and report what is still unverified.", "the command travels whole, not summarised: " + JSON.stringify(order));
	assert.equal(order.reason, "the change is worked in more than one session", "and the ordering reason travels with it: " + JSON.stringify(order));
	assert.equal(typeof order.at, "number", "the moment is a number on the clock this process reads, the shape the bridge's reader already accepts: " + JSON.stringify(order));
	console.log("HAND-OFF ENTRY written type=pibot:session-handoff at=" + order.at + " commandRunes=" + [...order.command].length);

// Row 3.3 of bridge-tools-and-session-handoff: one spelling of the order's custom type, two languages. The case
// keeps the shape of the harness-tag case: it opens the Go file that reads the entry and compares the bytes, so
// renaming either side turns a test red in this repository instead of putting an unreadable entry in front of a
// bridge that answers a run as if nothing had been ordered.
test("the hand-off entry type is one spelling in the writer and in the adapter that reads it (3.3)", () => {
	const goFile = join(REPO, "internal", "agent", "pi", "session_handoff.go");
	assert.ok(existsSync(goFile), "the Go side names no file for the hand-off order (" + goFile + "), so nothing on that side reads what this unit writes");
	const source = readFileSync(goFile, "utf8");
	const found = /\b\w*EntryType\w*\s*=\s*"([^"]*)"/.exec(source);
	assert.ok(found, "no string constant ending in EntryType stands in " + goFile + " - the type this unit writes is not spelled on the side that reads it");
	assert.equal(found[1], unit.HANDOFF_ENTRY_TYPE, "the Go constant and the constant this unit writes are not the same bytes: Go says \"" + found[1] + "\", this unit says \"" + unit.HANDOFF_ENTRY_TYPE + "\"");
	console.log("HAND-OFF TYPE PINNED both sides=" + found[1] + " (read out of internal/agent/pi/session_handoff.go)");

// Row 3.4 of bridge-tools-and-session-handoff: one session arms one order. The guard is in this process, and it
// says what is already standing rather than quietly replacing it - a run that changes its mind deserves to see
// the command it would have replaced. Whether the order was already spent is a fact the bridge owns (row 4.4),
// not something this process remembers across processes.
test("one session arms one order: the second ask is refused naming the command already standing (3.4)", async () => {
	const f = restartHarness();
	const built = [];
	activate({ registerTool: (t) => built.push(t), on: () => undefined }, f.deps);
	const tool = built.find((t) => String(t.name) === "next_session");
	assert.ok(tool, "no hand-off tool was registered: " + built.map((t) => String(t.name)).join(", "));
	const first = await tool.execute("k1", { command: "Finish the review the last run started." }, undefined, undefined, f.ctx);
	assert.equal(first.details.armed, true, "the first ask arms the order: " + JSON.stringify(first.details));
	const second = await tool.execute("k2", { command: "Actually, check the tests instead." }, undefined, undefined, f.ctx);
	const refused = text(second);
	assert.match(refused, /refused/, "the second ask in the same session is refused out loud: " + refused.slice(0, 260));
	assert.ok(refused.indexOf("Finish the review the last run started.") >= 0, "and the refusal names the command that already stands, rather than replacing it in silence: " + refused.slice(0, 460));
	assert.equal(second.details.armed, false, "and nothing new is armed: " + JSON.stringify(second.details));
	assert.equal(f.lines.filter((l) => l.startsWith("hand-off: armed")).length, 1, "one armed ask writes one journal line: " + f.lines.join(" | "));
	assert.equal(f.lines.filter((l) => l.startsWith("hand-off: refused")).length, 1, "the refusal writes one line of its own: " + f.lines.join(" | "));
	console.log("HAND-OFF SECOND ASK refused, first command named in the refusal");
	rmSync(f.dir, { recursive: true, force: true });
});

});

	rmSync(f.dir, { recursive: true, force: true });
});

test("a run that asked nothing writes no order, and a settled run that never reached its ending writes none (3.2)", async () => {
	const f = restartHarness();
	const handlers = {};
	const appended = [];
	activate({
		registerTool: () => undefined,
		on: (name, handler) => { handlers[name] = handler; },
		appendEntry: (customType, data) => appended.push({ customType: customType, data: data }),
	}, f.deps);
	await handlers.agent_end({ type: "agent_end", messages: [{ role: "assistant", stopReason: "end_turn", content: [{ type: "text", text: "An ordinary answer." }] }] }, { cwd: f.dir });
	assert.deepEqual(appended.map((e) => e.customType), ["pibot:run-ending"], "a run that asked nothing appends the statement of its ending and no order: " + JSON.stringify(appended.map((e) => e.customType)));
	const second = restartHarness();
	const handlers2 = {};
	const appended2 = [];
	const built2 = [];
	activate({ registerTool: (t) => built2.push(t), on: (name, handler) => { handlers2[name] = handler; }, appendEntry: (t, d) => appended2.push({ customType: t, data: d }) }, second.deps);
	const door2 = built2.find((t) => String(t.name) === "next_session");
	assert.ok(door2, "the second activation registered no hand-off tool: " + built2.map((t) => String(t.name)).join(", "));
	await door2.execute("h2", { command: "Carry the unfinished review into the next session." }, undefined, undefined, second.ctx);
	await handlers2.agent_settled({ type: "agent_settled", outcome: {} }, { cwd: second.dir });
	assert.deepEqual(appended2.map((e) => e.customType), [], "the settle boundary is not where an order is written, and the armed ask does not turn into an entry there: " + JSON.stringify(appended2.map((e) => e.customType)));
	rmSync(f.dir, { recursive: true, force: true });
	rmSync(second.dir, { recursive: true, force: true });
});

	console.log("HAND-OFF TOOL armed commandRunes=" + asked.details.commandRunes);
	rmSync(f.dir, { recursive: true, force: true });
});

	rmSync(f.dir, { recursive: true, force: true });
});

// Row 1.1 of run-ending-policy-belongs-to-the-extension: the fact that a run ended, and what it ended as,
// is written by the side that watched the run, into the record that agent keeps about its own conversation -
// which outlives the process that wrote it. Until this row the only record of an ending was a field in the
// bridge's own memory (endingPublishedFor, git 2ff26f1), and that is what died at 13:26:06 on 2026-11-17,
// letting the bridge publish a second, wordless ending over a draft whose run had written «Этот процесс
// сейчас завершится по моей просьбе…» one second earlier. The line quoted below is that run's own text,
// read out of the commit note of 2ff26f1 rather than invented: the same note gives the pair
// `emit run_end ... text="Этот процесс сейчас завершится по моей просьбе…"` at 13:26:05 and
// `emit run_end ... draft="3" text="" stop="" kind=""` at 13:26:06.
test("a run states its own ending into the record the agent keeps, once per run (1.1)", async () => {
	const f = restartHarness();
	const appended = [];
	const pi = {
		handlers: {},
		registerTool: () => undefined,
		on: (name, fn) => { pi.handlers[name] = fn; },
		appendEntry: (customType, data) => { appended.push({ customType: customType, data: data }); },
	};
	activate(pi, f.deps);
	assert.ok(pi.handlers.agent_end, "the extension still subscribes to agent_end: " + Object.keys(pi.handlers).join(", "));
	await pi.handlers.agent_end({
		type: "agent_end",
		messages: [{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "Этот процесс сейчас завершится по моей просьбе, а не потому, что работа кончилась." }] }],
	}, { cwd: "/tmp" });

	const stated = appended.filter((e) => e.customType === "pibot:run-ending");
	assert.equal(stated.length, 1, "one statement of this run's ending is appended to the agent's own record: " + JSON.stringify(appended.map((e) => e.customType)));
	const data = stated[0].data;
	// decision 2 of design.md names what the statement carries: which kind of ending, whether the run wrote
	// answer words, pi's own word for why it stopped, whether an accepted restart ask stands, the moment, and
	// how many runes the answer ran to - the last of these because the 13:26:06 pair is readable in runes.
	assert.equal(typeof data.wroteAnswer, "boolean", "the statement says whether the run wrote answer words: " + JSON.stringify(data));
	assert.equal(data.wroteAnswer, true, "a run that wrote the sentence above wrote answer words: " + JSON.stringify(data));
	assert.equal(typeof data.kind, "string", "the statement names the kind of ending it reached, or an empty string for a run that wrote its answer: " + JSON.stringify(data));
	assert.equal(data.stopReason, "stop", "pi's own word for why the run stopped travels unchanged: " + JSON.stringify(data));
	assert.equal(data.answerRunes, [..."Этот процесс сейчас завершится по моей просьбе, а не потому, что работа кончилась."].length, "the answer is counted in runes, the unit the 13:26:05 reading is quoted in: " + JSON.stringify(data));
	assert.equal(data.restartAsked, false, "no self-restart ask stands in this fixture, and the statement says so rather than guessing: " + JSON.stringify(data));
	assert.equal(typeof data.at, "number", "the statement carries the moment it was written: " + JSON.stringify(data));

	// The arrival line row 5.4 of work-resumes-on-the-readers-word put in this handler stays: the statement is
	// written next to it, not instead of it.
});

// Row 1.2 of run-ending-policy-belongs-to-the-extension: the statement names which ending the run reached,
// and the four shapes are the ones this machine has already measured and dated in the shared vocabulary
// (internal/contract/run_ending.go: without_answer_words, call_not_executed, run_aborted, and a run that
// wrote its answer). The fixtures are copied from records, not written from memory: the tool-call markup is
// line 13 of internal/contract/call_as_text_tool_name_test.go, whose own comment says the tag shapes are the
// assistant texts recorded in this machine's session files on 2026-11-08; the aborted pair is pi's stopReason
// "aborted" with its errorMessage "This operation was aborted", measured at 16:08:36, 16:30:46 and 16:34:09 on
// 2026-11-09 (the same file names them). A statement that named the wrong kind would be worse than none: the
// bridge would carry that wrong name into the reader's line about his run.
test("the statement names the kind of ending the run reached, for each shape measured here (1.2)", async () => {
	const statementFor = (messages) => {
		const f = restartHarness();
		const appended = [];
		const pi = {
			handlers: {},
			registerTool: () => undefined,
			on: (name, fn) => { pi.handlers[name] = fn; },
			appendEntry: (customType, data) => { appended.push({ customType: customType, data: data }); },
		};
		activate(pi, f.deps);
		pi.handlers.agent_end({ type: "agent_end", messages: messages }, { cwd: "/tmp" });
		assert.equal(appended.length, 1, "one statement per run: " + JSON.stringify(appended.map((e) => e.customType)));
		return appended[0].data;
	};

	// A run that wrote its answer is not one of the endings this names, and saying so is what stops the
	// bridge asking the agent for words the reader already has.
	const answered = statementFor([{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "Готово." }] }]);
	assert.equal(answered.kind, "", "a run that wrote its answer names no ending kind: " + JSON.stringify(answered));
	assert.equal(answered.wroteAnswer, true, "and says it wrote words: " + JSON.stringify(answered));

	// The ending whose whole text is tool-call markup: the harness never executed a call, so the reader was
	// never asked anything, and a line saying "the run wrote no answer" is a sentence about something that
	// never happened (contract/run_ending.go, RunEndingCallNotExecuted; the markup below is the shape a real
	// run wrote for a tool this session does not declare).
	const callMarkup = "<tool_call>\n<function=read>\n<parameter=path>\n/media/x/SKILL.md\n</parameter>\n</function>\n</tool_call>";
	const call = statementFor([{ role: "assistant", stopReason: "end_turn", content: [{ type: "text", text: callMarkup }] }]);
	assert.equal(call.kind, "call_not_executed", "text that is nothing but call markup is named as the call that never ran: " + JSON.stringify(call));
	assert.equal(call.wroteAnswer, false, "and it wrote no answer words: " + JSON.stringify(call));

	// A run pi stopped mid-work. The name is the one contract/run_ending.go dates to 2026-11-09: pi spells the
	// stop reason "aborted" and carries "This operation was aborted" as its error, seconds after a restart the
	// bridge itself asked for.
	const aborted = statementFor([{ role: "assistant", stopReason: "aborted", errorMessage: "This operation was aborted", content: [{ type: "text", text: "I was working on " }] }]);
	assert.equal(aborted.kind, "run_aborted", "a run pi aborted is named as aborted, not as a run that finished without words: " + JSON.stringify(aborted));

	// The ending the closing ask was written for: finished on its own, and no answer text left behind
	// (contract/run_ending.go, RunEndingWithoutAnswerWords).
	const wordless = statementFor([{ role: "assistant", stopReason: "stop", content: [] }]);
	assert.equal(wordless.kind, "without_answer_words", "a run that ended with no words at all names that ending: " + JSON.stringify(wordless));
	assert.equal(wordless.wroteAnswer, false, "and says so: " + JSON.stringify(wordless));

	// The 🏁 line the harness writes into a streamed answer is not the run's own prose; a run whose only text
	// is that marker reached the same ending as one that wrote nothing.
	const markerOnly = statementFor([{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "🏁 Generation stopped" }] }]);
	assert.equal(markerOnly.kind, "without_answer_words", "a run left with only the harness stop marker wrote no answer either: " + JSON.stringify(markerOnly));
});

// Row 1.3 of run-ending-policy-belongs-to-the-extension: a statement that cannot be written must not take the
// rest of the boundary down with it, and it must not fail in silence. The case is not hypothetical: the entry
// is written into the agent's own record, and a record that is read-only, or a pi build whose appendEntry is
// not there, is an ordinary Tuesday. Today the handler calls appendEntry guarded only by a typeof check, so a
// throw escapes the handler and everything after it in the same handler is lost without a word in the journal.
test("a statement that cannot be written is said out loud and costs nothing else (1.3)", async () => {
	// The write throws: the boundary must still do the work that comes after the statement.
	const f = restartHarness();
	const handlers = {};
	activate({
		registerTool: () => undefined,
		on: (name, fn) => { handlers[name] = fn; },
		appendEntry: () => { throw new Error("the session record is read-only"); },
	}, f.deps);
	let threw = null;
	try {
		await handlers.agent_end({ type: "agent_end", messages: [{ role: "assistant", stopReason: "end_turn", content: [{ type: "text", text: "An answer the reader will get." }] }] }, { cwd: "/tmp" });
	} catch (e) {
		threw = e;
	}
	assert.equal(threw, null, "a failing entry write does not escape the run's boundary: " + (threw && threw.message));
	const logged = f.lines.join("\n");
	assert.match(logged, /run-ending: .*not written/, "and the failure is named in the journal, not left to the bridge to discover: " + logged);
	assert.match(logged, /the session record is read-only/, "with the reason this harness gave: " + logged);


	// A harness that offers no way to append an entry says so once, in the journal, and nothing else changes:
	// the degradation rule of layer-boundaries is that a missing capability is recorded, not hidden.
	const g = restartHarness();
	const handlersBlind = {};
	activate({ registerTool: () => undefined, on: (name, fn) => { handlersBlind[name] = fn; } }, g.deps);
	await handlersBlind.agent_end({ type: "agent_end", messages: [] }, { cwd: "/tmp" });
	const blindLogged = g.lines.join("\n");
	assert.match(blindLogged, /run-ending: .*no .*appendEntry/, "and the missing tool is named, so a bridge that decides the ending alone can say why: " + blindLogged);
});

// Change the-agent-extensions-stop-writing-into-the-readers-terminal, row 1.1: the same boundary of one run,
// seen from the two sessions it has to tell apart. The line these cases look for is the unit's own sentence at
// pibot-integration.ts:940. A session the bridge launched hands its streams to a reader that logs every line
// (internal/agent/pi/client.go:184-240, and the process is launched with --mode rpc at :277); a session the
// reader is looking at has no such reader, and pi 1.8.0 rebinds standard output onto the raw stderr writer
// (dist/core/output-guard.js, takeOverStdout), so the same line is drawn over the reader's input field.
test("a session the bridge launched keeps its journal line for the reader of the stream (1.1)", async () => {
	const f = restartHarness();
	const handlers = {};
	const appended = [];
	activate({
		registerTool: () => undefined,
		on: (name, fn) => { handlers[name] = fn; },
		appendEntry: (customType, data) => { appended.push({ customType: customType, data: data }); },
	}, f.deps);
	await handlers.agent_end({ type: "agent_end", messages: [] }, { cwd: "/tmp", mode: "rpc" });
	const lines = f.lines.filter((l) => l.startsWith("run-ending:"));
	assert.equal(lines.length, 1, "a run whose session hands its streams to the daemon that logs them owes that daemon one line: " + f.lines.join(" | "));
	assert.match(lines[0], /^run-ending: (stated|not written):/, "and it is the family that reading exists for: " + lines[0]);
	assert.equal(appended.length, 1, "and the statement of the ending stands in the record beside it: " + JSON.stringify(appended.map((e) => e.customType)));
	console.log("JOURNAL LINE mode=rpc line=" + lines[0].slice(0, 72));
});

test("a session the reader is looking at is left its own streams (1.1)", async () => {
	const f = restartHarness();
	const handlers = {};
	const appended = [];
	activate({
		registerTool: () => undefined,
		on: (name, fn) => { handlers[name] = fn; },
		appendEntry: (customType, data) => { appended.push({ customType: customType, data: data }); },
	}, f.deps);
	await handlers.agent_end({ type: "agent_end", messages: [{ role: "assistant", stopReason: "stop", content: [{ type: "text", text: "An answer the reader is reading." }] }] }, { cwd: "/tmp", mode: "tui" });
	const lines = f.lines.filter((l) => l.startsWith("run-ending:"));
	assert.equal(lines.length, 0, "nothing of this unit's journal is written into the streams of the session the reader is looking at: " + f.lines.join(" | "));
	assert.equal(appended.length, 1, "and the fact that line stated is carried by the entry the session keeps: " + JSON.stringify(appended.map((e) => e.customType)));
	console.log("JOURNAL LINE mode=tui linesWritten=" + f.lines.length + " entries=" + appended.map((e) => e.customType).join(","));
});

// Row 2.2 of the-agent-extensions-stop-writing-into-the-readers-terminal: the same rule for the lines a tool call
// writes, not only for the ones the run's ending writes. The refusal texts these cases assert are the ones the
// reader already reads as the answer of his call (pibot-integration.ts:552-580, 465-490), which is why the journal
// copy of them is what may be held back from a terminal.
test("a tool refusal of the reader's own terminal is carried by its answer and not by his streams (2.2)", async () => {
	const f = restartHarness();
	const restart = tool(f, "restart_host");
	const handOff = tool(f, "next_session");
	const first = await restart.execute("r1", { note: "reload the extension" }, undefined, undefined, { shutdown: () => { f.shuts++; }, mode: "tui" });
	assert.equal(f.shuts, 0, "the ask arms an act this run never performs: " + text(first).slice(0, 120));
	const second = await restart.execute("r2", { note: "again" }, undefined, undefined, { shutdown: () => { f.shuts++; }, mode: "tui" });
	assert.match(text(second), /refused/, "and the second ask inside the window is refused: " + text(second).slice(0, 180));
	const asked = await handOff.execute("h1", { command: "Report what the session before you changed." }, undefined, undefined, { mode: "tui" });
	assert.equal(asked.details.armed, true, "the hand-off ask still arms: " + JSON.stringify(asked.details));
	const lines = f.lines.filter((l) => l.startsWith("self-restart:") || l.startsWith("hand-off:"));
	assert.equal(lines.length, 0, "while none of it is written into the streams of the session the reader is looking at: " + lines.join(" | "));
	console.log("TOOL LINES mode=tui linesWritten=" + f.lines.length);
});

test("the same refusals of a session whose streams the daemon logs still reach that journal (2.2)", async () => {
	const f = restartHarness();
	const restart = tool(f, "restart_host");
	const handOff = tool(f, "next_session");
	const rpcCtx = { shutdown: () => { f.shuts++; }, mode: "rpc" };
	await restart.execute("r1", {}, undefined, undefined, rpcCtx);
	const second = await restart.execute("r2", {}, undefined, undefined, rpcCtx);
	assert.match(text(second), /refused/, "the window refusal is the same refusal: " + text(second).slice(0, 160));
	await handOff.execute("h1", { command: "Report what the session before you changed." }, undefined, undefined, rpcCtx);
	const restartLines = f.lines.filter((l) => l.startsWith("self-restart:"));
	const handOffLines = f.lines.filter((l) => l.startsWith("hand-off:"));
	assert.equal(restartLines.length, 2, "the daemon keeps both restart lines of that session - armed and refused: " + f.lines.join(" | "));
	assert.equal(handOffLines.length, 1, "and the hand-off line it armed: " + f.lines.join(" | "));
	console.log("TOOL LINES mode=rpc selfRestart=" + restartLines.length + " handOff=" + handOffLines.length);
});

// ---- reload (change add-reader-reload-door) ----
// pi's /reload is a built-in of the interactive mode - interactive-mode.js intercepts the text and calls
// session.reload() itself - and the RPC protocol carries no reload command (measured 2026-12-09 against the
// installed 1.8.0: docs/rpc-commands.md holds no reload section, rpc-mode.js's command switch no case for one).
// The one door pi offers an RPC session into its own reload is the extension command context: ctx.reload()
// (ExtensionCommandContext, dist/core/extensions/types.d.ts), wired to session.reload() in rpc-mode.js. So this
// unit registers the command, and the bridge routes the reader's /reload to it as an ordinary prompt, which pi
// answers with {"disposition": "handled"} - the answer the bridge already reads (disposition.go).

function reloadHarness() {
	const f = fakeDeps();
	f.lines = [];
	f.deps.log = (line) => { f.lines.push(line); };
	f.commands = [];
	f.host = {
		registerTool: () => undefined,
		registerCommand: (name, options) => { f.commands.push({ name: name, options: options }); },
	};
	return f;
}

test("the unit registers the reload command, and its handler waits for the answer in flight before reloading (1.1)", async () => {
	const f = reloadHarness();
	activate(f.host, f.deps);
	const cmd = f.commands.find((c) => c.name === "reload");
	assert.ok(cmd, "the unit registered no command named reload: " + f.commands.map((c) => c.name).join(", "));
	assert.ok(String(cmd.options.description || "").length > 0, "the command carries a description the menu reads: " + JSON.stringify(cmd.options.description));
	const order = [];
	const busy = {
		mode: "rpc",
		isIdle: () => false,
		waitForIdle: async () => { order.push("wait"); },
		reload: async () => { order.push("reload"); },
	};
	await cmd.options.handler("", busy);
	assert.deepEqual(order, ["wait", "reload"], "the answer in flight is delivered before the reload: " + order.join(","));
	const idle = { mode: "rpc", isIdle: () => true, waitForIdle: async () => { order.push("wait-again"); }, reload: async () => { order.push("reload"); } };
	await cmd.options.handler("", idle);
	assert.deepEqual(order, ["wait", "reload", "reload"], "an idle session reloads without a wait: " + order.join(","));
	const reloaded = f.lines.filter((l) => l.startsWith("reload: reloaded"));
	assert.equal(reloaded.length, 2, "both reloads leave their line in the journal: " + f.lines.join(" | "));
	assert.match(reloaded[0], /reload: reloaded at \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/, "the line names the moment: " + reloaded[0]);
	rmSync(f.dir, { recursive: true, force: true });
});

test("a host that offers no reload, and a reload that throws, are named in the journal (1.2)", async () => {
	const f = reloadHarness();
	activate(f.host, f.deps);
	const cmd = f.commands.find((c) => c.name === "reload");
	await cmd.options.handler("", { mode: "rpc" });
	const refusals = f.lines.filter((l) => l.startsWith("reload: refused"));
	assert.equal(refusals.length, 1, "a context with no reload is refused by name: " + f.lines.join(" | "));
	assert.match(refusals[0], /command context carries no reload/, "and the refusal names what is missing: " + refusals[0]);
	await cmd.options.handler("", { mode: "rpc", isIdle: () => true, reload: async () => { throw new Error("Wait for the current response to finish before reloading."); } });
	const refusals2 = f.lines.filter((l) => l.startsWith("reload: refused"));
	assert.equal(refusals2.length, 2, "the throw is refused and named too: " + f.lines.join(" | "));
	assert.match(refusals2[1], /Wait for the current response to finish/, "the journal carries the reason the host gave: " + refusals2[1]);
	rmSync(f.dir, { recursive: true, force: true });
});
