// A tool that dies with a stack because its reader stopped reading is not an answer.
import test from "node:test";
import assert from "node:assert/strict";
import { PassThrough } from "node:stream";

import { pinStdout } from "./cli-io.mjs";

test("a reader that closes the pipe ends the tool quietly, and anything else still throws", () => {
	const out = new PassThrough();
	pinStdout(out);
	out.emit("error", Object.assign(new Error("closed"), { code: "EPIPE" }));
	const seen = [];
	process.on("exit", () => seen.push("exited quietly"));
	// process.exit is what the handler calls; assert the handler ran by watching its side effect instead.
	let called = null;
	const realExit = process.exit;
	process.exit = (code) => { called = code; throw new Error("__exit__"); };
	try {
		out.emit("error", Object.assign(new Error("closed"), { code: "EPIPE" }));
	} catch (err) {
		assert.equal(err.message, "__exit__");
	}
	process.exit = realExit;
	assert.equal(called, 0, "an early reader is a normal finish, and the tool leaves with 0");

	const other = new PassThrough();
	pinStdout(other);
	assert.throws(
		() => other.emit("error", Object.assign(new Error("no space left on device"), { code: "ENOSPC" })),
		/no space left/,
		"a real write failure is still a real failure",
	);
});
