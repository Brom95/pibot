// The tool has to be on the surface a session actually builds, not only in a module a test imports. The fake
// runner here stands in for the machine's own program: it answers one journalctl read, and the answer the tool
// returns is the core's answer reached through that program. Since row 1.3 of
// the-journal-tool-runs-journalctl-and-systemctl the journal readings start `journalctl` instead of being handed
// to the OpenSpec CLI's argument line, so the override is runProgram: overriding runCli here would let a real
// journalctl run and answer with the machine's journal instead of the fixture's one line.

import test from "node:test";
import assert from "node:assert";
import { makeDeps, makeWorkState, makeHostRestartState, buildTools } from "./workbench.ts";

function build(overrides) {
	const deps = makeDeps(Object.assign({
		runProgram: async () => ({
			code: 0,
			stdout: JSON.stringify({ __REALTIME_TIMESTAMP: "1700000000000000", MESSAGE: "bot: draft replayed chat=1 quiet=30s", _PID: "1" }) + "\n",
			stderr: "",
			killed: false,
		}),
	}, overrides || {}));
	const tools = buildTools(deps, makeHostRestartState(), makeWorkState());
	return { tools, tool: tools.find((t) => t.name === "service_journal") };
}

test("the surface a session builds carries service_journal and answers through the core", async () => {
	const { tools, tool } = build();
	assert(tool, "the built surface does not carry service_journal; it carries: " + tools.map((t) => t.name).join(", "));
	for (const action of ["state", "units", "find", "count", "tail", "fold"]) {
		assert(tool.description.includes(action), "the description does not name the action " + action);
	}
	assert(tool.description.includes("measured"), "the description does not promise that a count is measured");
	assert(tool.promptGuidelines && tool.promptGuidelines.length >= 3, "the surface carries no guidance about when to reach for it");

	const res = await tool.execute("w1", { action: "find", unit: "pibot.service", pattern: "draft replayed", since: "1h" }, undefined, undefined, {});
	const text = res.content.map((c) => c.text).join(" ");
	assert(text.includes("showing 1 of 1"), text);
	assert(text.includes("draft replayed"), text);
});

test("an unknown action is refused with the actions the tool does answer", async () => {
	const { tool } = build();
	const res = await tool.execute("w2", { action: "restart", unit: "pibot.service" }, undefined, undefined, {});
	const text = res.content.map((c) => c.text).join(" ");
	assert(text.includes("unknown action"), text);
	assert(text.includes("fold"), text);
	assert(res.details && res.details.refused === true, "an unknown action must be marked refused: " + JSON.stringify(res.details));
});

// Rows 1.1 and 1.2 of openspec/changes/the-journal-tool-runs-journalctl-and-systemctl. The fake runner below
// records the program the tool asked the machine to start, which is the thing the older fake never looked at -
// and while it did not look, the wiring sent every journal and unit reading to the OpenSpec binary as an argument
// line. Measured on this machine 2026-11-16: the tool answered "journalctl refused the reading (exit 1): error:
// unknown command 'journalctl'" for a window and "unit pibot.service is not loaded ... unknown command 'systemctl'"
// for a unit, on a machine that has both programs.

function buildWithStarted(overrides) {
	const started = [];
	const deps = makeDeps(Object.assign({
		runProgram: async (argv) => {
			started.push(argv);
			if (argv[0] === "systemctl" && argv.indexOf("show") >= 0) {
				return { code: 0, stderr: "", killed: false, stdout: [
					"Id=pibot.service", "LoadState=loaded", "ActiveState=active", "SubState=running",
					"MainPID=1", "NRestarts=0", "ActiveEnterTimestamp=Mon 2026-11-16 15:59:14 MSK",
					"ExecStart={ path=/home/brom/.local/bin/pibot ; argv[]=/home/brom/.local/bin/pibot ; ignore_errors=no ; start_time=[n/a] ; stop_time=[n/a] }",
				].join("\n") + "\n" };
			}
			if (argv[0] === "systemctl") {
				return { code: 0, stderr: "", killed: false, stdout: "pibot.service loaded active running pi Telegram bot bridge\n" };
			}
			return { code: 0, stderr: "", killed: false, stdout: JSON.stringify({ __REALTIME_TIMESTAMP: "1700000000000000", MESSAGE: "bot: draft replayed chat=1 quiet=30s", _PID: "1" }) + "\n" };
		},
		// The runner every OpenSpec tool uses. A journal reading that reaches it is the bug: the program there is
		// the OpenSpec CLI, which answers "unknown command" for journalctl and systemctl alike.
		runCli: async (argv) => ({ code: 1, stdout: "", stderr: "error: unknown command '" + argv[0] + "'", killed: false }),
	}, overrides || {}));
	const tools = buildTools(deps, makeHostRestartState(), makeWorkState());
	return { tool: tools.find((t) => t.name === "service_journal"), started };
}

test("the journal tool starts journalctl, not another program's argument line", async () => {
	const { tool, started } = buildWithStarted();
	const res = await tool.execute("p1", { action: "count", unit: "pibot.service", pattern: "draft replayed", since: "1h" }, undefined, undefined, {});
	const text = res.content.map((c) => c.text).join(" ");
	assert(started.length >= 1, "no program of the machine was started; the reading went to: " + text.slice(0, 200));
	assert.equal(started[0][0], "journalctl", "the program started for a journal window is not journalctl: " + JSON.stringify(started[0]));
	assert(!text.includes("unknown command"), "the answer is another program's words: " + text.slice(0, 200));
});

test("the unit readings start systemctl with the scope the call asked for", async () => {
	const { tool, started } = buildWithStarted();
	await tool.execute("p2", { action: "units", unit: "pibot.service", scope: "user" }, undefined, undefined, {});
	await tool.execute("p3", { action: "state", unit: "pibot.service", scope: "user" }, undefined, undefined, {});
	const vectors = started.filter((argv) => argv[0] === "systemctl");
	assert(vectors.length >= 2, "the unit readings started no systemctl: " + JSON.stringify(started));
	for (const argv of vectors) assert(argv.includes("--user"), "the scope flag did not ride with the reading: " + JSON.stringify(argv));
});


// Row 3.2: the surface carries the marker reading and says what it reads - the file on disk, never the process.
test("the surface takes a marker for the artifact reading and names what it reads", async () => {
	const { tool } = build();
	const params = tool.parameters.properties;
	assert(params.marker && typeof params.marker === "object", "the surface takes no marker parameter");
	assert(tool.description.includes("on disk"), "the description does not say the marker reading is of the file on disk");
	assert(/not the running process|and not the running process|never the running process/.test(tool.description), "the description does not say the reading never inspects the running process");
});

// Row 1.1 of agent-tool-surface-rework: six actions answered three questions, and the guard against counting a
// quoted payload as signal was opt-in, so the ordinary call was the misleading one. The surface now answers the
// neighbourhood as an argument of find and states the anchored reading as its default.
test("the surface offers the anchored reading by default and the neighbourhood as an argument of find", async () => {
	const { tool } = build();
	const params = tool.parameters.properties;
	assert(!tool.description.includes("around ("), "the description still names around as an action");
	assert(params.around && /find/.test(String(params.around.description)), "the around parameter does not say it belongs to find: " + JSON.stringify(params.around));
	assert(params.unanchored && /payload/.test(String(params.unanchored.description)), "the surface offers no named escape from the anchored reading");
	assert(!params.anchor, "the surface still offers the opt-in anchor parameter the default replaced");
	assert(/by default|the default/.test(tool.description), "the description does not say the anchored reading is the default");
	const res = await tool.execute("w3", { action: "around", unit: "pibot.service", pattern: "draft replayed", since: "1h" }, undefined, undefined, {});
	const text = res.content.map((c) => c.text).join(" ");
	assert(/around is not an action/i.test(text), "the surface answered the withdrawn action without teaching the shape: " + text);
	assert(res.details && res.details.refused === true, "a withdrawn action must be marked refused: " + JSON.stringify(res.details));
});
