#!/usr/bin/env node
// The two numbers of a row with an owner, read out of the dispatcher's own journal.
//
// Row 5.1 of universal-triggers-and-rows-with-owners: a hint is a claim about behaviour, and a count of hints is not
// evidence of it. The claim is "this shell call belongs to another tool, and the next call will go there", and the
// only fact that answers it is what the run did next. The dispatcher writes both halves - the delivery, and the one
// observation of the call that followed it - so the reading is a group-by over its journal and not a story about it,
// and the counting lives in dispatch-journal-core.mjs where a fixture journal can hold it.
//
// This file is the thin part around that: the path, the window, the printing, and the exit code.
//
// Usage:
//   node tools/measure/dispatch-journal.mjs [--journal=<path>] [--effect=E##] [--session=<id>] [--json] [--quiet]
import { readFileSync } from "node:fs";
import { pinStdout } from "./cli-io.mjs";
import { journalPath as effectJournalPath, read as readEffects, resolve as resolveEffect } from "./effect-journal.mjs";
import { dispatchJournalPath, readLines, hintOutcome, repairList, render } from "./dispatch-journal-core.mjs";

// The counting is the module's public name too: the test reads the numbers through this path, and the census may
// want them beside the shell's own before long.
export { dispatchJournalPath, readLines, pairOf, hintOutcome, repairList, render } from "./dispatch-journal-core.mjs";

const DECLARED = ["journal", "effect", "session", "json", "quiet", "help"];
// Which of them want a value. The split is written down rather than inferred from `typeof flags.x === "string"`,
// because the hole this closes is exactly the one where a valueless flag became a value: `--journal <path>` was read
// as a boolean true and the reading reported a journal named "true" as if that were a file the machine had.
const TAKES_VALUE = new Set(["journal", "effect", "session"]);

/** The flags this reading reads, and nothing else.
 *
 * A reading that silently accepts a flag it does not read reports somebody else's window, so the unknown ones are
 * refused with the vocabulary this file really has. Both spellings of a value are taken (`--journal=<path>` and
 * `--journal <path>`), because a person reaches for one and a script for the other, and a reading that answers
 * "the file does not exist" to the second spelling wastes the answer it was called for. */
function parseFlags(argv) {
	const flags = {};
	const unknown = [];
	for (let i = 0; i < argv.length; i++) {
		const a = argv[i];
		if (!a.startsWith("--")) continue;
		const eq = a.indexOf("=");
		const name = eq === -1 ? a.slice(2) : a.slice(2, eq);
		if (!DECLARED.includes(name)) {
			unknown.push(a);
			continue;
		}
		if (eq !== -1) {
			flags[name] = a.slice(eq + 1);
			continue;
		}
		if (!TAKES_VALUE.has(name)) {
			flags[name] = true;
			continue;
		}
		const next = argv[i + 1];
		if (next === undefined || next.startsWith("--")) {
			console.error(`dispatch-journal: --${name} asks for a value and none was given; write --${name}=<значение> or --${name} <значение>. Nothing was printed.`);
			process.exit(2);
		}
		flags[name] = next;
		i++;
	}
	if (unknown.length) {
		const asks = DECLARED.map((d) => `--${d}`).join(", ");
		console.error(`dispatch-journal: ${unknown.join(", ")} ${unknown.length === 1 ? "is" : "are"} not a flag this reading reads. It asks for ${asks}. Nothing was printed.`);
		process.exit(2);
	}
	return flags;
}

if (process.argv[1] && process.argv[1].endsWith("dispatch-journal.mjs")) {
	pinStdout();
	const flags = parseFlags(process.argv.slice(2));
	if (flags.help) {
		console.log("использование: node tools/measure/dispatch-journal.mjs [--journal=<path>] [--effect=E##] [--session=<id>] [--json] [--quiet]");
		process.exit(0);
	}

	const path = String(flags.journal || dispatchJournalPath());
	let text = "";
	let unread = "";
	try {
		text = readFileSync(path, "utf8");
	} catch (e) {
		if (e && e.code === "ENOENT") unread = "файла журнала нет";
		else unread = `журнал не прочитан: ${e && e.message ? e.message : String(e)}`;
	}
	const { lines, broken } = readLines(text);

	// A window cut at a deploy is cut at the instant that deploy became live. The dispatcher stamps `at` on every
	// line it writes, so the same instant the census cuts by is what this file filters on.
	let kept = lines;
	let windowNote = "";
	if (flags.effect) {
		const row = resolveEffect(readEffects(effectJournalPath()), String(flags.effect));
		if (!row) {
			console.error(`dispatch-journal: в журнале развёрток нет строки ${flags.effect}; числа были бы за всё время, а не за окно. Ничего не напечатано.`);
			process.exit(1);
		}
		const from = String(row.live_from || "");
		kept = lines.filter((l) => String(l.at || "") >= from);
		windowNote = `окно от ${from} (${row.id}, ${row.effect}) - из ${lines.length} строк журнала здесь ${kept.length}`;
	}
	if (flags.session) {
		const want = String(flags.session);
		kept = kept.filter((l) => l.session === want);
	}

	const outcome = hintOutcome(kept);
	if (flags.json) {
		console.log(JSON.stringify({ journal: path, read: kept.length, broken, unread: unread || null, window: windowNote || null, rows: outcome, repair: repairList(outcome).map((r) => r.row) }));
	} else if (!flags.quiet) {
		const head = [`подсказки диспетчера с названным хозяином ряда - ${path}`];
		if (windowNote) head.push(`(${windowNote})`);
		if (broken) head.push(`, ${broken} ${broken === 1 ? "строка прочитана с ошибкой и пропущена" : "строк прочитаны с ошибкой и пропущены"}`);
		if (unread) head.push(`- ${unread}`);
		console.log(head.join(" "));
		for (const l of render(outcome)) console.log(l);
	}

	// The exit code is the finding. A row whose hints fire and whose next call stays at the shell is what a report
	// must not soften, and a reading that always exits zero cannot be the gate of anything.
	process.exit(repairList(outcome).length ? 3 : 0);
}
