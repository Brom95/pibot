// A one-off reading: which calls the new send-back class captures, by tool and by the word it matched, and
// whether any of them merely quotes the marker instead of being a send-back.
import { readFileSync } from "node:fs";
import { sentBack, walk } from "/media/brom/storage/Projects/personal/pibot/tools/agent-measure/session-scan.mjs";

const walked = walk(readFileSync(process.argv[2], "utf8").split("\n").filter(Boolean));
const flat = walked.windows.reduce((all, w) => all.concat(w.calls), []);
const byTool = new Map();
const byWord = new Map();
const quoted = [];
for (const call of flat) {
	const result = walked.results.get(call.id);
	const back = sentBack(result);
	if (!back) continue;
	byTool.set(call.name, (byTool.get(call.name) || 0) + 1);
	byWord.set(back.word, (byWord.get(back.word) || 0) + 1);
	const head = String(result.text || "").trim();
	if (!/^[^\p{L}\p{N}]*RETRYABLE|^[^\p{L}\p{N}]*RE-READ REQUIRED|^[^\p{L}\p{N}]*PARTIAL APPLY/u.test(head)) quoted.push(call.name + ": " + head.slice(0, 90).replace(/\s+/g, " "));
}
console.log("captured:", [...byTool.entries()].map(([k, v]) => k + " " + v).join(", "));
console.log("words:", [...byWord.entries()].map(([k, v]) => k + " " + v).join(", "));
console.log("marker not at the head of the result (quoted material):", quoted.length);
for (const one of quoted.slice(0, 6)) console.log("   " + one);
