// The classifiers of session-scan.mjs are the whole value of that tool, and both of them were sighted
// failing in earlier measurements: prose quoting a command counted as a shell run, and another tool's own
// error text counted as a refusal of ours. So they get tests, in the style of the other measure tools.

import test from "node:test";
import assert from "node:assert/strict";
import { classify, walk } from "./session-scan.mjs";

let counter = 0;
function user(text) {
	return JSON.stringify({ type: "message", message: { role: "user", content: [{ type: "text", text: "[reader] " + text }] } });
}
function call(toolName, args) {
	counter += 1;
	const id = "call-" + counter;
	return {
		line: JSON.stringify({ type: "message", message: { role: "assistant", content: [{ type: "toolCall", id: id, name: toolName, arguments: args }] } }),
		id: id,
	};
}
function resultOf(id, toolName, text, isError) {
	return JSON.stringify({
		type: "message",
		message: { role: "toolResult", toolCallId: id, toolName: toolName, isError: Boolean(isError), content: [{ type: "text", text: text }] },
	});
}
function run(lines) {
	const walked = walk(lines);
	const flat = walked.windows.reduce((all, window) => all.concat(window.calls), []);
	return { walked: walked, first: flat[0], results: walked.results };
}

test("a shell read of a change's tasks.md is named as a call the tool exists to make", () => {
	const c = call("bash", { command: "cd /repo && grep -n \"2.7\" openspec/changes/some-change/tasks.md" });
	const out = run([user("count the rows"), c.line, resultOf(c.id, "bash", "44:- [ ] 2.7 ...", false)]);
	assert.match(classify(out.first, out.results.get(c.id)), /openspec read by shell|tasks\.md read by shell/);
});

test("a command named inside prose is not a shell run of that command", () => {
	// The sighted classifier bug: matching a program's name anywhere in a command counted a message that
	// only quoted it. The verb has to be where it runs.
	const c = call("bash", { command: "echo \"in the shell this is openspec list, parsed by hand\" && git status --porcelain" });
	const out = run([user("explain it"), c.line, resultOf(c.id, "bash", "in the shell this is openspec list", false)]);
	assert.equal(classify(out.first, out.results.get(c.id)), null, "prose about a command is not a run of it");
});

test("an error text from another tool is not a refusal by one of ours", () => {
	// The other sighted bug: matching "refused" in any output. The prefix is scoped to the tool whose name
	// it begins with, so an editor that printed these words is not our contract speaking.
	const c = call("edit", { path: "openspec/changes/x/tasks.md" });
	const out = run([user("tick it"), c.line, resultOf(c.id, "edit", "openspec_query: this text arrived from an editor, not from us", false)]);
	assert.equal(classify(out.first, out.results.get(c.id)), null, "scoped to the tool, or the count lies");
});

test("a refusal from the tool that owns it is counted, and so is an error", () => {
	const asked = call("ask_user_question", { questions: [] });
	const askedLines = [user("ask"), asked.line, resultOf(asked.id, "ask_user_question", "ask_user_question refused the questionnaire, nobody was asked:\n- description is 284 characters, the bound is 200", false)];
	const a = run(askedLines);
	assert.match(classify(a.first, a.results.get(asked.id)), /refusal by one of our own tools/);

	const built = call("codemode", { code: "1 +" });
	const b = run([user("run"), built.line, resultOf(built.id, "codemode", "Script error: SyntaxError", true)]);
	assert.match(classify(b.first, b.results.get(built.id)), /tool reported an error/);
});

test("a call whose result never came is a wasted move too", () => {
	const c = call("bash", { command: "sleep 1" });
	const out = run([user("wait"), c.line]);
	assert.equal(classify(out.first, out.results.get(c.id)), "no result recorded");
});

test("the session splits into one window per message the reader sent", () => {
	const a = call("bash", { command: "go test ./..." });
	const b = call("edit", { path: "internal/x.go" });
	const out = run([
		user("first"),
		a.line,
		resultOf(a.id, "bash", "ok  \tgithub.com/brom/pibot/internal/x", false),
		user("second"),
		b.line,
		resultOf(b.id, "edit", "ok", false),
	]);
	assert.equal(out.walked.windows.length, 3, "two reader messages open two windows, plus the one open at the start");
	assert.equal(out.walked.windows[1].calls.length, 1);
	assert.equal(out.walked.windows[2].reader, "second");
	assert.equal(classify(out.walked.windows[1].calls[0], out.results.get(a.id)), null, "a go test run is the shell doing its own job");
});
