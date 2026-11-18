// Print the calls at given numbers of a session transcript, with their result text in full.
// The numbering is the one tools/measure/session-scan.mjs prints, so a "#N" quoted in a note means this call.
import { readFileSync } from "node:fs";
import { walk } from "/media/brom/storage/Projects/personal/pibot/tools/measure/session-scan.mjs";

const wanted = new Set(process.argv.slice(3).map(Number));
const walked = walk(readFileSync(process.argv[2], "utf8").split("\n").filter(Boolean));
const flat = walked.windows.reduce((all, w) => all.concat(w.calls), []);
flat.forEach((call, i) => {
	if (!wanted.has(i + 1)) return;
	const result = walked.results.get(call.id);
	const args = JSON.stringify(call.arguments || {});
	console.log("###" + (i + 1) + " " + call.name + " isError=" + (result ? result.isError : "no result"));
	console.log("ARGS: " + args.slice(0, 300));
	console.log("TEXT: " + JSON.stringify(String(result ? result.text : "").slice(0, 300)));
});
