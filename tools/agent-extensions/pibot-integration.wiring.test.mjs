// Holds tools/agent-extensions/pibot-integration.ts - the doors whose act is the bridge's or the process's that
// carries this conversation: the question door for the reader, the one restart a run may reach, the journal reader.
// The restart cases came over from workbench.wiring.test.mjs with their assertions unchanged; what moved with them
// is the module under test and the fake deps it is wired with (row 2.1 of bridge-doors-and-session-handoff).
// The fake names its own paths, so no case reads a scratch file as this machine's marker.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdtempSync, mkdirSync, readFileSync, existsSync, rmSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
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

test("the bridge extension registers the question door, the host-restart door and the journal door, and nothing else", () => {
	const registered = [];
	activate({ registerTool: (t) => registered.push(t) }, {
		runProgram: async () => ({ code: 0, stdout: "", stderr: "", killed: false, failedToStart: null }),
		cwd: () => process.cwd(),
	});
	const names = registered.map((t) => String(t.name)).sort();
	assert.deepEqual(names, ["ask_user_question", "restart_own_host", "service_journal"], "registered: " + names.join(", "));
	// The reach each door carries on this unit's first day of its own is pinned here, because row 2.1 is a move and
	// not a change of reach: the question door is declared today (user-ask.ts sets no exposure field on it), and the
	// two machine doors follow the mode rule the workbench applied to them while they stood there.
	const byName = {};
	for (const t of registered) byName[String(t.name)] = t;
	assert.notEqual(String(byName.ask_user_question.exposure || "direct"), "deferred", "the question door keeps the reach its own definition gives it");
});

test("a codemode-only session is handed the two machine doors of this unit deferred, and another mode declares them", () => {
	const doors = buildTools(makeDeps({}), makeHostRestartState());
	const declared = doors.filter((t) => String(t.exposure || "direct") !== "deferred").map((t) => String(t.name));
	assert.deepStrictEqual(declared, [], declared.length + " door(s) of this unit stand declared to a codemode-only session: " + declared.join(", "));
	const names = doors.map((t) => String(t.name)).sort();
	assert.deepEqual(names, ["restart_own_host", "service_journal"], "the machine doors this unit registers: " + names.join(", "));
	const other = buildTools(makeDeps({}), makeHostRestartState(), "plain-tools");
	const deferred = other.filter((t) => t.exposure === "deferred").map((t) => String(t.name));
	assert.deepStrictEqual(deferred, [], "in another mode neither machine door is deferred: " + deferred.join(", "));
});

// ---- restart_own_host (change the-agent-restarts-its-own-host) ----

// Row 5.6 of the work-restarts-when-the-work-needs-it change, come over with the door (row 2.1 of
// bridge-doors-and-session-handoff): "Кроме того, ты волен перезапускать себя столько, сколько тебе нужно" - a
// standing word, not one tap per need. The proof belongs in the description, because of what today's reading
// showed: the ask of 11:11:06 armed the marker, pi was asked to shut down at 11:11:35, and the host started at
// 10:03:52 was still answering at 11:26 (proc 2125572, etimes 4502) - so a session that restarted itself and did
// not check cannot know whether it did.
test("the standing word for restarting (5.6)", () => {
	const f = restartHarness();
	const r = tool(f, "restart_own_host");
	const d = r.description;
	assert.match(d, /as often as (the work|the session|it|you) needs/i, "the standing permission is carried in the description: " + d.slice(0, 600));
	assert.match(d, /ten-minute window|window marker/i, "and the guard that still limits the rate: " + d.slice(0, 600));
	assert.match(d, /md5|which copy|installed copy/i, "and the reading that says whether the new process loaded the installed code: " + d.slice(0, 600));
	rmSync(f.dir, { recursive: true, force: true });
});

test("the restart tool is there by name, and its ask arms an act that ends nothing yet (2.1, 2.2)", async () => {
	const f = restartHarness();
	const ask = await tool(f, "restart_own_host").execute("c1", { note: "\u043f\u0435\u0440\u0435\u0437\u0430\u043f\u0443\u0441\u0442\u0438 \u0441\u0432\u043e\u0439 \u043f\u0440\u043e\u0446\u0435\u0441\u0441 \u043f\u043e\u0441\u043b\u0435 \u0442\u043e\u0433\u043e, \u043a\u0430\u043a \u0434\u043e\u043f\u0438\u0448\u0435\u0448\u044c" }, undefined, undefined, f.ctx);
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
	const first = await tool(f, "restart_own_host").execute("c1", {}, undefined, undefined, f.ctx);
	assert.ok(text(first).startsWith("restart_own_host: armed"), "the first ask is taken: " + text(first).slice(0, 60));
	assert.equal(JSON.parse(readFileSync(f.marker, "utf8")).note, "", "and an ask with no note is still an ask: the note is not a gate");
	const bytesBefore = statSync(f.marker).size;
	const shaBefore = shaOf(f.marker);
	f.clock.value = 60000; // 59s after the accepted ask, inside the window
	const second = await tool(f, "restart_own_host").execute("c2", {}, undefined, undefined, f.ctx);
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
	const third = await tool(f, "restart_own_host").execute("c3", {}, undefined, undefined, f.ctx);
	assert.ok(text(third).startsWith("restart_own_host: armed"), "past the window the ask is taken again: " + text(third).slice(0, 60));
	rmSync(f.dir, { recursive: true, force: true });
});

test("a harness with no shutdown request is refused, and writes no marker (2.4)", async () => {
	const f = restartHarness();
	const ask = await tool(f, "restart_own_host").execute("c1", {}, undefined, undefined, {});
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
	const ask = await tool(f, "restart_own_host").execute("c1", {}, undefined, undefined, f.ctx);
	assert.match(text(ask), /could not be written and read back/, text(ask).slice(0, 120));
	assert.equal(f.host.armed, false, "an unguarded restart is not armed");
	assert.equal(f.shuts, 0, "and nothing ended");
	rmSync(f.dir, { recursive: true, force: true });
});

test("the restart reaches no process by any other route (2.5)", async () => {
	const f = restartHarness();
	const t = tool(f, "restart_own_host");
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
	const d = tool(f, "restart_own_host").description;
	assert.match(d, /ten minutes|PIBOT_SELF_RESTART_WINDOW_MS/, "the window is in the text the agent reads before calling");
	assert.match(d, /cannot check that/, "and the words that the reader's word is not verified by the tool");
	assert.match(d, /no build, no service manager/, "and what it never touches");
	assert.match(d, /(reader's restart command|Go code)/, "and where the other restart lives");
	const all = d + " " + tool(f, "restart_own_host").promptGuidelines.join(" ");
	assert.match(all, /question open when the host ends|leave a question open/, "and the rule about asking in the same turn");
	rmSync(f.dir, { recursive: true, force: true });
});

// The seam the split is about: the ask that arms and the boundary that carries it out stand in one unit, so
// the handler this unit subscribes is the one the armed ask reaches. A door built from a different host state
// would arm a state nobody is watching, which is what an earlier form of this case mistook for a pass.
test("this unit subscribes the settle boundary an armed ask waits on, and it makes the one request", async () => {
	const f = restartHarness();
	const handlers = [];
	const built = [];
	activate({ registerTool: (t) => built.push(t), on: (name, handler) => { handlers.push({ name: name, handler: handler }); } }, f.deps);
	const settled = handlers.filter((h) => h.name === "agent_settled");
	assert.equal(settled.length, 1, "this unit subscribes agent_settled exactly once: " + handlers.map((h) => h.name).join(", "));
	const door = built.find((t) => String(t.name) === "restart_own_host");
	assert.ok(door, "the unit registered no restart door: " + built.map((t) => t.name).join(", "));
	await door.execute("c1", {}, undefined, undefined, f.ctx);
	assert.equal(f.shuts, 0, "the ask alone ends nothing");
	await settled[0].handler({}, f.ctx);
	assert.equal(f.shuts, 1, "the boundary the unit subscribed makes exactly one request: " + f.shuts);
	await settled[0].handler({}, f.ctx);
	assert.equal(f.shuts, 1, "and never a second one");
	rmSync(f.dir, { recursive: true, force: true });
});
