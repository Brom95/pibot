// Holds tools/agent-extensions/finish-guard.ts - the subscription, the read, the ask and the journal line,
// over a fake pi and a fake file system. No run is real, no suite is waited on, and no file of this repository
// is read by these tests: the tasks.md the guard counts is a string held here.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { observeRun, default as activate } from "./finish-guard.ts";

function fakePi(options = {}) {
	const handlers = {};
	const registered = [];
	return {
		handlers,
		registered,
		on(event, fn) {
			if (options.noSettle && event === "agent_before_settle") throw new Error("unknown event: agent_before_settle");
			if (options.throwOn) registered.push(event), (handlers[event] = handlers[event] || []).push(fn);
			else registered.push(event), (handlers[event] = handlers[event] || []).push(fn);
		},
		registerTool(tool) { registered.push("tool:" + tool.name); },
		async fire(event, arg) {
			let result;
			for (const fn of handlers[event] || []) result = await fn(arg, { isIdle: () => true });
			return result;
		},
	};
}

const TASKS_TOUCHED = "# Tasks\n\n- [ ] 2.1 Ask once.\n- [ ] 2.2 Journal it.\n- [x] 1.1 Done already.\n";
const TASKS_OTHER = "# Tasks\n\n- [ ] 9.9 Somebody else's change.\n";

function host(files = {}, options = {}) {
	const journal = [];
	const reads = [];
	const logged = [];
	const deps = {
		cwd: () => "/repo",
		readText: (path) => {
			reads.push(path.replace("/repo/openspec/changes/", ""));
			if (!(path in files)) throw new Error("ENOENT: no such file " + path);
			return files[path];
		},
		appendLine: options.throwJournal
			? () => { throw new Error("EACCES: the journal is not writable"); }
			: (path, line) => { journal.push({ path, record: JSON.parse(line) }); },
		journalPath: () => "/home/tester/.pibot/journal/settles.jsonl",
		now: () => "2026-11-12T12:00:00.000Z",
		log: (line) => logged.push(line),
	};
	const pi = fakePi(options);
	activate(pi, deps);
	return { pi, journal, reads, logged, deps };
}

const touched = "/repo/openspec/changes/touched/tasks.md";
const other = "/repo/openspec/changes/untouched/tasks.md";

function touchedRun(pi, change = "touched") {
	return pi.fire("tool_call", { toolName: "edit", toolCallId: "t1", input: { path: "/repo/openspec/changes/" + change + "/tasks.md", edits: [] } });
}

test("2.1 the guard subscribes to three events, registers no tool, and names a host without an event bus", async () => {
	const h = host({ [touched]: TASKS_TOUCHED });
	assert.deepEqual(h.pi.registered, ["agent_start", "tool_call", "agent_before_settle"], "exactly the three boundaries this guard owns");
	assert.equal(h.pi.registered.filter((n) => n.startsWith("tool:")).length, 0, "it registers no tool, so it cannot shadow anything the reader taps");

	const logged = [];
	activate({}, { log: (l) => logged.push(l) });
	assert.equal(logged.length, 1);
	assert.match(logged[0], /cannot subscribe events/);

	// A pi older than the settle boundary: the guard says so and the rest of its subscriptions still hold.
	const old = host({ [touched]: TASKS_TOUCHED }, { noSettle: true });
	assert.deepEqual(old.pi.registered, ["agent_start", "tool_call"], "the two events it could take are still taken");
	assert.match(old.logged[0], /no settle boundary/);
	await old.pi.fire("agent_start", {});
	await touchedRun(old.pi);
	assert.deepEqual(old.reads, [], "and it asks nothing it cannot ask");
});

test("2.2 the ask is one custom_message plus continue, and a finished run is returned nothing at all", async () => {
	const h = host({ [touched]: TASKS_TOUCHED });
	await h.pi.fire("agent_start", {});
	await touchedRun(h.pi);
	const given = [{ type: "custom", customType: "something-else" }];
	const result = await h.pi.fire("agent_before_settle", { outcome: "completed", entries: given, context: { contextMessages: [{ role: "assistant", content: [{ type: "text", text: "Готово." }] }] } });
	assert.ok(result, "an unfinished run is asked");
	assert.equal(result.continue, true, "pi's own word for one more request");
	assert.equal(result.entries.length, 2, "the entries pi handed over are carried, not dropped");
	assert.deepEqual(result.entries[0], given[0], "the first entry is exactly the one pi already had");
	const entry = result.entries[1];
	assert.equal(entry.type, "custom_message");
	assert.equal(entry.customType, "pibot-finish-check");
	assert.equal(entry.display, false, "the reader's transcript keeps his messages and the agent's answers, not this");
	assert.match(entry.content, /touched/);
	assert.match(entry.content, /2 open rows \(2.1, 2.2\)/, "the count and the numbers the file holds");
	assert.deepEqual(h.journal.length, 1);
	assert.equal(h.journal[0].record.asked, true);

	// A run that left nothing open: no object, so the settle goes through exactly as if the guard were not there.
	const clean = host({ [touched]: "# Tasks\n\n- [x] 1.1 Done.\n" });
	await clean.pi.fire("agent_start", {});
	await touchedRun(clean.pi);
	const quiet = await clean.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
	assert.equal(quiet, undefined, "nothing is returned to pi");
	assert.equal(clean.journal.length, 1, "but the decision is still written down");
	assert.equal(clean.journal[0].record.asked, false);
	assert.deepEqual(clean.journal[0].record.reasons, ["nothing-open"]);
});

test("2.3 one ask per run, two per reason across the process - and new evidence gets its own ask", async () => {
	const h = host({ [touched]: TASKS_TOUCHED });
	const boundary = { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } };

	await h.pi.fire("agent_start", {});
	await touchedRun(h.pi);
	assert.ok(await h.pi.fire("agent_before_settle", boundary), "the first ask of the first run");
	assert.ok(await h.pi.fire("agent_before_settle", boundary) === undefined, "the same run is not asked twice, however many boundaries it passes");
	await h.pi.fire("agent_start", {});
	await touchedRun(h.pi);
	assert.ok(await h.pi.fire("agent_before_settle", boundary), "the second time the same reason is still asked");
	await h.pi.fire("agent_start", {});
	await touchedRun(h.pi);
	assert.ok(await h.pi.fire("agent_before_settle", boundary) === undefined, "twice per reason is the bound, and the third is refused");
	assert.match(h.journal[3].record.reasons.join(","), /cap:reason:2/, "the refusal says which bound refused it");

	// New evidence is another reason: a row was closed, so the run gets its own ask.
	const second = host({ [touched]: "# Tasks\n\n- [ ] 2.1 Ask once.\n" });
	await second.pi.fire("agent_start", {});
	await touchedRun(second.pi);
	assert.ok(await second.pi.fire("agent_before_settle", boundary), "a different set of open rows is a different reason");
});

test("2.4 the rows come from the change this run worked in, and a file that cannot be read is named, not guessed", async () => {
	const h = host({ [touched]: TASKS_TOUCHED, [other]: TASKS_OTHER });
	await h.pi.fire("agent_start", {});
	await touchedRun(h.pi);
	await h.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
	assert.deepEqual(h.reads, ["touched/tasks.md"], "the change nobody worked in was never opened");
	assert.match(h.journal[0].record.changes.join(","), /^touched$/, "the journal names what was counted");

	// A codemode script names the change inside a nested call: the guard counts nested calls as the run's own.
	const nested = host({ [touched]: TASKS_TOUCHED });
	await nested.pi.fire("agent_start", {});
	await nested.pi.fire("tool_call", { toolName: "edit", toolCallId: "codemode-1/3", parentToolCallId: "codemode-1", input: { path: "/repo/openspec/changes/touched/proposal.md" } });
	await nested.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
	assert.deepEqual(nested.reads, ["touched/tasks.md"], "a nested call still names the change");

	// A change named by a tool argument, not by a path: openspec_row_close carries `change` alone.
	const byName = host({ [touched]: TASKS_TOUCHED });
	await byName.pi.fire("agent_start", {});
	await byName.pi.fire("tool_call", { toolName: "openspec_row_close", input: { change: "touched", row: "2.1", evidence: "node --test: 6 pass" } });
	await byName.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
	assert.deepEqual(byName.reads, ["touched/tasks.md"], "the tool argument names the change too");

	// A change whose tasks.md is not there is reported unread and is never asked about.
	const missing = host({});
	await missing.pi.fire("agent_start", {});
	await touchedRun(missing.pi);
	const quiet = await missing.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
	assert.equal(quiet, undefined, "an unreadable file is not a reason to ask");
	assert.deepEqual(missing.journal[0].record.unread, ["touched"], "and the journal says it could not be read");
});

test("2.5 every decision appends one line, and a journal that cannot be written does not stop the ask", async () => {
	const h = host({ [touched]: TASKS_TOUCHED });
	const boundary = { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } };
	await h.pi.fire("agent_start", {});
	await touchedRun(h.pi);
	await h.pi.fire("agent_before_settle", { ...boundary, outcome: "aborted" });
	await h.pi.fire("agent_start", {});
	await touchedRun(h.pi);
	await h.pi.fire("agent_before_settle", boundary);
	assert.equal(h.journal.length, 2, "asked and not asked are both written down");
	assert.deepEqual(h.journal[0].record.reasons, ["outcome:aborted"]);
	assert.equal(h.journal[0].record.asked, false);
	assert.equal(h.journal[1].record.asked, true);
	assert.match(h.journal[1].path, /\/\.pibot\/journal\/settles\.jsonl$/, "the account lives in the machine's own journal");
	for (const line of h.journal) {
		for (const field of ["at", "asked", "reasons", "changes", "open_rows", "outcome", "test_command", "stale_after_write"]) {
			assert.ok(field in line.record, "the field " + field + " is in every line: " + JSON.stringify(line.record));
		}
	}

	const loud = host({ [touched]: TASKS_TOUCHED }, { throwJournal: true });
	await loud.pi.fire("agent_start", {});
	await touchedRun(loud.pi);
	const result = await loud.pi.fire("agent_before_settle", boundary);
	assert.ok(result && result.continue === true, "the ask goes to pi even when the journal is unwritable");
	assert.match(loud.logged.find((l) => /could not be written/.test(l)), /EACCES/);
});

test("2.6 a run the reader stopped, a run that ended in error, and a run that said nothing are left alone", async () => {
	const h = host({ [touched]: TASKS_TOUCHED });
	await touchedRun(h.pi);
	for (const outcome of ["aborted", "error"]) {
		await h.pi.fire("agent_start", {});
		const result = await h.pi.fire("agent_before_settle", { outcome: outcome, entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
		assert.equal(result, undefined, outcome + " is asked about nothing");
	}
	assert.deepEqual(h.journal.map((l) => l.record.reasons[0]), ["outcome:aborted", "outcome:error"], "and the journal carries the outcome it read");

	// Silence is run-guard's defect: this guard declines before reading a file, and says which guard owns it.
	const silent = host({ [touched]: TASKS_TOUCHED });
	await touchedRun(silent.pi);
	await silent.pi.fire("agent_start", {});
	const quiet = await silent.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: [{ type: "text", text: "" }] }] } });
	assert.equal(quiet, undefined);
	assert.deepEqual(silent.journal[0].record.reasons, ["silent:empty"], "the reason names the guard that owns the ending");
	assert.deepEqual(silent.reads, [], "and no file was read to find that out");
});

test("the stale suite is remembered from the run's own command and asked with that command named", async () => {
	const h = host({ [touched]: "# Tasks\n\n- [x] 1.1 Everything closed.\n" });
	await h.pi.fire("agent_start", {});
	await h.pi.fire("tool_call", { toolName: "bash", input: { command: "node --test tools/ 2>&1 | grep -E '^ℹ (tests|pass|fail)'" } });
	await h.pi.fire("tool_call", { toolName: "edit", input: { path: "/repo/tools/agent-extensions/finish-guard.ts", edits: [] } });
	const result = await h.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
	assert.ok(result, "a write after the run's own last test run is asked about");
	assert.match(result.entries.at(-1).content, /node --test tools\//, "the command the run itself used");
	assert.equal(h.journal[0].record.stale_after_write, true);

	// A run that never ran a suite is not nagged about one.
	const never = host({ [touched]: "# Tasks\n\n- [x] 1.1 Everything closed.\n" });
	await never.pi.fire("agent_start", {});
	await never.pi.fire("tool_call", { toolName: "edit", input: { path: "/repo/tools/agent-extensions/finish-guard.ts", edits: [] } });
	const quiet = await never.pi.fire("agent_before_settle", { outcome: "completed", entries: [], context: { contextMessages: [{ role: "assistant", content: "Готово." }] } });
	assert.equal(quiet, undefined, "no suite in this run, no ask about tests");
	assert.deepEqual(never.journal[0].record.reasons, ["nothing-open"]);
	assert.equal(never.journal[0].record.test_command, null);
});

test("observeRun counts the changes a run named and nothing else, and resets between runs", () => {
	const reads = [];
	const run = observeRun({ cwd: () => "/r", readText: (p) => { reads.push(p); return "- [ ] 1.1 x\n"; }, appendLine: () => {}, journalPath: () => "/j", now: () => "at", log: () => {} });
	run.noteCall("read", { path: "/r/openspec/changes/alpha/tasks.md" });
	run.noteCall("bash", { command: "openspec_query --change=beta" });
	run.noteCall("bash", { command: "ls -1 openspec/changes/archive/2026-11-11-gamma" });
	run.noteCall("bash", { command: "cat tools/measure/bash-census.mjs" });
	assert.deepEqual([...run.state.changes].sort(), ["alpha", "beta", "gamma"], "a directory, a tool argument and an archive name all name a change");
	run.reset();
	assert.deepEqual([...run.state.changes], [], "a new run starts with no evidence at all");
});
