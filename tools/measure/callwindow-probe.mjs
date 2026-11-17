// A one-off reading of this session's transcript: the shell line whose refusal lost a chained command, and what
// the next command showed about it.
import { readFileSync } from "node:fs";
import { walk } from "/media/brom/storage/Projects/personal/pibot/tools/measure/session-scan.mjs";

const walked = walk(readFileSync(process.argv[2], "utf8").split("\n").filter(Boolean));
const flat = walked.windows.reduce((all, w) => all.concat(w.calls), []);
const wanted = Number(process.argv[3]);
const at = flat.findIndex((call) => flat.indexOf(call) + 1 === wanted);
for (const i of [at - 1, at, at + 1, at + 2]) {
	if (i < 0 || i >= flat.length) continue;
	const call = flat[i];
	const result = walked.results.get(call.id);
	const command = String((call.arguments && call.arguments.command) || JSON.stringify(call.arguments || {}).slice(0, 120));
	console.log("#" + (i + 1) + " " + call.name + ": " + command.replace(/\s+/g, " ").slice(0, 430));
	console.log("     -> " + String(result ? result.text : "(no result)").replace(/\s+/g, " ").slice(0, 190));
}
