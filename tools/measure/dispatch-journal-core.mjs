// The counting of the dispatcher's journal, with no filesystem and no printing.
//
// Row 5.1 of universal-triggers-and-rows-with-owners: a row that gained an owner is judged by two numbers, and only
// the dispatcher sees both - the hint it delivered, and the call that came after it. It writes both into its journal
// (a delivery carries the claim as `ряд -> хозяин`; the call after it answers with `hint-followed` or
// `hint-unmoved`, naming the same pair and the instant of the hint it answers). The reading is then a group-by over
// those lines, and the group-by is what belongs here: pure, testable on a fixture journal, and free of the file it
// is read from.
//
// A row whose hints fire and whose next call stays at the shell is the finding this file exists to make. It is not
// softened into a percentage: it is listed, with both numbers, as a row to repair - the closing of such a row is a
// change of the tool, of the wording, or of the table's row, and never a line saying the work was done (row 5.2).
import { homedir } from "node:os";
import { join } from "node:path";

/** Where the dispatcher's journal lives: the path the machine runs with, said once so the writer and the reader of
 * that file cannot part. An explicit environment name lets a second machine, or a test, be read without moving the
 * daemon's own. */
export function dispatchJournalPath(env = process.env, home = homedir()) {
	return env.PIBOT_DISPATCH_JOURNAL || join(home, ".pibot", "journal", "dispatch.jsonl");
}

/** The journal, line by line, with the lines that are not ours skipped and counted.
 *
 * A torn last line is normal here: the dispatcher appends, and the file can be read mid-append. Skipping it is right;
 * calling the rest empty because one line broke is how a reading reports a silent mechanism that was only unlucky. */
export function readLines(text) {
	const kept = [];
	let broken = 0;
	for (const raw of String(text || "").split("\n")) {
		const line = raw.trim();
		if (!line) continue;
		try {
			kept.push(JSON.parse(line));
		} catch {
			broken++;
		}
	}
	return { lines: kept, broken };
}

/** The row and the owner a line speaks about, or null. Both halves carry the pair in `detail`: the delivery as the
 * whole of it, the answer as the whole of it followed by the sentence about what happened. */
export function pairOf(line) {
	// The tool name stops at the first comma or space, and that is not a detail: the writer puts a sentence after the
	// pair, and a name read as "git_history," groups the row's numbers under a tool that does not exist.
	const m = /^(\S+) -> ([^,\s]+)/.exec(String(line?.detail || ""));
	return m ? { row: m[1], tool: m[2] } : null;
}

/** Two numbers per row, from the journal's lines.
 *
 * `fired` counts the deliveries of a hint that named an owner. `moved` counts the calls that went to that owner,
 * `stayed` the calls that went somewhere else. What is left of `fired` after both is `unanswered`: a hint delivered
 * at the end of a session has no answer in this window, and it belongs in its own number rather than in either of
 * the two - counting it as a move would flatter the mechanism, counting it as a miss would accuse it of a thing it
 * has not been shown.
 */
export function hintOutcome(lines, { session = null } = {}) {
	const rows = new Map();
	for (const line of lines) {
		if (session && line.session !== session) continue;
		const decision = line.decision;
		if (decision !== "delivered" && decision !== "hint-followed" && decision !== "hint-unmoved") continue;
		const pair = pairOf(line);
		if (!pair) continue; // a delivery of no owner - a map, a reminder, a moment of the first file - is nobody's number
		const key = `${pair.row}\t${pair.tool}`;
		let row = rows.get(key);
		if (!row) {
			row = { row: pair.row, tool: pair.tool, fired: 0, moved: 0, stayed: 0, unanswered: 0, skills: new Set() };
			rows.set(key, row);
		}
		if (decision === "delivered") {
			row.fired++;
			if (line.skill) row.skills.add(line.skill);
		} else if (decision === "hint-followed") row.moved++;
		else row.stayed++;
	}
	for (const row of rows.values()) {
		row.unanswered = Math.max(0, row.fired - row.moved - row.stayed);
		row.skills = [...row.skills].sort();
	}
	return [...rows.values()].sort((a, b) => b.fired - a.fired || a.row.localeCompare(b.row));
}

/** The rows whose hint fired and changed nothing: the hint went out, a call came after it, and that call went back
 * to the shell. Exported as a value because the same list is the finding of row 5.2 - the report, the exit code and
 * the next change all want the rows, not a sentence to parse back.
 *
 * `stayed > 0` belongs in the condition, and it is not tidiness: a hint with no call after it yet has not been shown
 * to fail, and calling it a failure would make the reading accuse the mechanism of waiting. */
export function repairList(outcome) {
	return outcome.filter((r) => r.fired > 0 && r.moved === 0 && r.stayed > 0);
}

/** The numbers in the words the reader asked for: the two of them side by side, the row marked where it stands, and
 * a last line gathering the rows to repair so a run asked to look at the mechanism reads the finding, not a table. */
export function render(outcome) {
	const out = [];
	const toRepair = repairList(outcome);
	for (const r of outcome) {
		const said = `  ${r.row} - ${r.moved} из ${r.fired} подсказок дошли до хозяина ${r.tool}`;
		const tail = [
			r.stayed ? `${r.stayed} ушли в шелл снова` : "",
			r.unanswered ? `${r.unanswered} ещё ждут своего вызова` : "",
		]
			.filter(Boolean)
			.join(", ");
		const marked = toRepair.includes(r) ? " - РЯД НА ПОЧИНКУ: подсказка сработала и ничего не изменила" : "";
		out.push(`${said}${tail ? ` (${tail})` : ""}${marked}`);
	}
	if (!outcome.length) out.push("  ни одной подсказки с названным хозяином в этом окне: ряд ещё не судят по числам, которых нет");
	if (toRepair.length) out.push(`  на починку: ${toRepair.length} ${toRepair.length === 1 ? "ряд" : "ряда"} - подсказка сработала, следующий вызов остался в шелле; молчание этот ряд не закрывает`);
	return out;
}
