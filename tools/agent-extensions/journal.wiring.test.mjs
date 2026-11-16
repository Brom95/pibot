// The tool has to be on the surface a session actually builds, not only in a module a test imports. The fake
// runner here stands in for the machine: it answers one journalctl read, and the answer the tool returns is the
// core's answer, reached through the injected runner.

import test from "node:test";
import assert from "node:assert";
import { makeDeps, makeWorkState, makeHostRestartState, buildTools } from "./workbench.ts";

function build(overrides) {
	const deps = makeDeps(Object.assign({
		runCli: async () => ({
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
	for (const action of ["state", "units", "find", "count", "tail", "around", "fold"]) {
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
