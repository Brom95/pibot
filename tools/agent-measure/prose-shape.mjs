#!/usr/bin/env node
// A hand tool: read a piece of prose the way an editor reads it, and print what she would mark.
//
//   node tools/agent-measure/prose-shape.mjs report.md [another.md ...]
//
// It answers two questions about a text. One: how the sentences are shaped - how many there are, how long the
// longest runs, how many go past 25 words. Two: which tell families appear, how often, and which line each
// one was found in. The tell families and their word lists come from the research note of the change that
// added this tool (openspec/changes/*/research-prose-tells-*.md), and the date of that reading is printed
// with the numbers, because word habits age while structural habits do not.
//
// A tell is a reason to look, not a verdict. A false contrast or a triad may be exactly what a careful writer
// chooses on purpose, so those families carry a `weak alone` marker and the tool never says what to cut. It
// reads only: it changes nothing, and it skips fenced code, table rows and headings, which are not prose.
//
// The character count is printed at the end, as context. It is not a score and no row of any change asks a
// report to be shorter - the reader said so in words on 2026-11-17.

export const TELL_LIST_DATE = "2026-11-17";

// Common nouns that end like a Russian verbal noun but are not one, so the chain tell does not fire on them.
// Words that end like a Russian verbal noun but are ordinary terms of this trade, not канцелярит: sighted on
// 2026-11-17 in this machine's own reports, where «предложение» means a sentence and «соединение» is a
// networking term. The list grows from sightings, which is why the tool prints the date of its reading.
// Stop words: nouns that end like a deverbal nominalisation but name a thing of the trade. The list grows only
// from a sighting in this machine's own text, with the sighting named: «сообщение» is what the bridge sends,
// «несовпадение» is the state service_journal reports between an artifact and a process (both sighted in the
// analysis report of 2026-11-18). «изменение» is deliberately absent: stopping it would hide «внесение
// изменений», the shape this tell exists to find.
const VERBAL_NOUN_STOPS = /(наци|ситуаци|акци|станци|инфекци|функци|верси|мелоди|эмоци|традици|пози|специ|территори|ауди|истори|матери|привилеги|предложени|соединени|сообщени|несовпадени)/i;

// No `\b` around Cyrillic: in JavaScript `\w` means [A-Za-z0-9_], so a Cyrillic word has no word boundary at
// all. Measured in this tool's own first green run: with `\b` in place every Russian pattern matched nothing,
// which is how a tool of this kind would have reported a clean bill of health for a text full of tells. The
// Cyrillic patterns below look around over the alphabet instead.
const RU_VERBAL_NOUN = /(?<![а-яё])[а-яё]{5,}(?:овани|евани|ывани|ивани|ани|ени|аци|яци)[а-яё]{0,3}(?![а-яё])/giu;
const RU_GENITIVE_STACK = /(?:^|[^а-яё])[а-яё]{4,}(?:а|я|ы|и)(?:\s[а-яё]{3,}(?:а|я|ы|и)){2,}(?![а-яё])/giu;

/**
 * The families, in the order the research puts them: strongest first, so a sighting of one of the first few
 * is enough to justify an edit, and a `weakAlone` family needs company in the same passage.
 */
export const FAMILIES = [
	{
		name: "padding",
		note: "a sentence signals importance instead of adding a fact",
		ru: [/важно отметить|следует отметить|стоит отметить|нельзя не отметить|надо подчеркнуть|подчеркну[юл]|стоит подчеркнуть|как известно|без сомнения|более того|в современном мире|в наше время|таким образом|открывает новые горизонты|играет [а-яё]{1,12} (?:роль|значени)/i],
		en: [/\bit is important to note\b|\bit'?s worth noting\b|\bin today'?s world\b|\bneedless to say\b|\bdelve[sd]? into\b|\bseamless(?:ly)?\b|\brobust\b|\bgame-?changer\b|\bunlocks? new (?:possibilit|horizon)/i],
	},
	{
		name: "falseContrast",
		weakAlone: true,
		note: "a contrast that only adds weight: not X but Y",
		ru: [/(?:^|[^а-яё])не (?:просто|лишь|только)[^.\n]{1,60},?\s*а [а-яё]/iu, /(?:^|[^а-яё])это не [^.\n]{1,60},\s*а [а-яё]/iu, /(?:^|[^а-яё])не только[^.\n]{1,60},\s*но и(?:\s|$)/iu],
		en: [/\bnot (?:just|merely|only)[^.\n]{1,60},?\s*but\b/i, /\bit'?s not about [^.\n]{1,60}, it'?s about\b/i],
	},
	{
		name: "triad",
		weakAlone: true,
		note: "three parallel items applied because the rhythm asked, not because the meaning did",
		ru: [/[а-яё][^,.;:\n]{2,40},\s*[^,.;:\n]{2,40},\s*(?:и|а|то)\s+[а-яё][^,.;:\n]{2,40}(?:\.|:|!|\?|;)/iu],
		en: [/\b[a-z]{3,}[^,.;:\n]{2,40},\s*[^,.;:\n]{2,40},\s*(?:and|or)\s+[a-z]{3,}[^,.;:\n]{2,40}(?:\.|:|!|\?|;)/i],
	},
	{
		name: "verbalNounStack",
		note: "verbal nouns, especially chained in cases: осуществление плана реализации мероприятий",
		special: true,
	},
	{
		name: "englishShape",
		note: "constructions that give a translated text away in the reader's own language",
		ru: [/(?:^|[^а-яё])(?:является|имеет место быть|имеет место|в рамках|будучи|на основании того|по факту того|данный [а-яё]+(?:ый|ое|ая|ие|ых|ом)|доступен для|позволяет нам|в случае наличия|осуществляется [а-яё]+)/iu],
	},
	{
		name: "privateWords",
		note: "this machine's private names for its own parts, unexplained: door for a tool, line for a plan item, pre-flight, insert, delivery",
		ru: [/(?:двер[ьы][аиеюей]?|предпролёт|врезк[аиойе]?|подач[аи][ейаию]?й?|живой (?:тест|замер|показание)|измеримо|строка \d)/iu],
	},
];

export function proseOf(markdown) {
	const lines = String(markdown).split("\n");
	const prose = [];
	let inFence = false;
	for (const line of lines) {
		if (/^\s*(?:```|~~~)/.test(line)) {
			inFence = !inFence;
			continue;
		}
		if (inFence) continue;
		if (/^\s*(?:\||# |> |!\[|https?:\/\/\S+$)/.test(line)) continue;
		prose.push(line);
	}
	return prose.join("\n").replace(/[`*_]|\s+/g, (m) => (/\s/.test(m) ? " " : "")).trim();
}

function detectLang(text) {
	const cyr = (text.match(/[а-яё]/giu) ?? []).length;
	const latin = (text.match(/[a-z]/gi) ?? []).length;
	return cyr > latin * 0.3 ? "ru" : "en";
}

function splitSentences(text) {
	return text
		.split(/(?<=[.!?…])\s+/)
		.map((s) => s.trim())
		.filter((s) => /[а-яёa-z0-9]/i.test(s));
}

/**
 * Verbal nouns and the case-chain they form. A chain counts once, not once per word: «начать реализацию
 * процесса осуществления плана» is one tell, and that is the shape the research names.
 */
function verbalNounTell(text) {
	const found = [...text.matchAll(RU_VERBAL_NOUN)]
		.map((m) => ({ start: m.index, end: m.index + m[0].length, word: m[0] }))
		.filter((hit) => !VERBAL_NOUN_STOPS.test(hit.word));
	const runs = [];
	for (const hit of found) {
		const run = runs[runs.length - 1];
		const gap = run ? text.slice(run.end, hit.start) : "";
		const gapWords = run ? gap.trim().split(/\s+/).filter(Boolean).length : 99;
		// A chain is a shape inside one sentence. Measured 2026-11-18 on this repository's own analysis report:
		// the run joined «сообщения коммитов» at the end of one sentence with «Открыл изменение» at the start of
		// the next, because only a word gap was checked. A terminator followed by the start of a new sentence -
		// a capital, a quote or a dash - breaks the run. A dot inside a number («1.5») or an abbreviation
		// («т. д.») does not, since the next word is not the start of a sentence.
		if (run && endsSentence(gap)) {
			runs.push({ start: hit.start, end: hit.end, hits: 1 });
			continue;
		}
		if (run && gapWords <= 4) {
			run.end = hit.end;
			run.hits += 1;
			continue;
		}
		runs.push({ start: hit.start, end: hit.end, hits: 1 });
	}
	const chains = runs.filter((run) => run.hits >= 2);
	// A run of words ending in -а/-я/-ы/-и is not yet a case chain: measured on this machine's own report, a
	// first version counted «Резервная копия файла» and «Живая служба одна», where the first word is an
	// adjective and nothing is stacked. A chain of cases counts only where a verbal noun sits inside it - the
	// shape the research names: осуществление плана реализации мероприятий.
	const stacks = [...text.matchAll(RU_GENITIVE_STACK)]
		.map((m) => ({ start: m.index, end: m.index + m[0].length }))
		.filter((s) => s.end - s.start > 0 && m0text(text, s).trim().split(/\s+/).length >= 3)
		.filter((s) => found.some((hit) => hit.start >= s.start && hit.end <= s.end));
	const distinctStacks = stacks.filter((stack) => !chains.some((chain) => stack.start < chain.end && chain.start < stack.end));
	return { count: chains.length + distinctStacks.length, spans: [...chains, ...distinctStacks] };
}

function m0text(text, span) {
	return text.slice(span.start, span.end);
}

// The end of a sentence: a terminator, then whitespace, then the beginning of the next sentence.
function endsSentence(gap) {
	return /[.!?…]+\s+(?:["«»„“”'()—-]*[А-ЯЁA-Z])/.test(gap) || /[.!?…]+\s*$/.test(gap);
}

export function shapeOf(markdown, lang) {
	const text = proseOf(markdown);
	const language = lang ?? detectLang(text);
	const sentences = splitSentences(text);
	const words = sentences.map((s) => s.split(/\s+/).filter(Boolean).length);
	const tells = {};
	const matches = [];
	for (const family of FAMILIES) {
		let count = 0;
		if (family.special && family.name === "verbalNounStack") {
			const tell = verbalNounTell(text);
			count = tell.count;
			for (const span of tell.spans) matches.push({ family: family.name, text: text.slice(span.start, span.end).replace(/\s+/g, " ").slice(0, 120) });
		} else {
			const patterns = family[language] ?? [];
			for (const pattern of patterns) {
				for (const m of text.matchAll(new RegExp(pattern.source, pattern.flags.includes("g") ? pattern.flags : pattern.flags + "g"))) {
					count += 1;
					const from = Math.max(0, m.index - 30);
					matches.push({ family: family.name, text: text.slice(from, m.index + m[0].length + 30).replace(/\s+/g, " ").slice(0, 120) });
				}
			}
		}
		tells[family.name] = count;
	}
	return {
		lang: language,
		chars: String(markdown).length,
		proseChars: text.length,
		sentences: { count: sentences.length, longestWords: words.length ? Math.max(...words) : 0, over25Words: words.filter((w) => w > 25).length },
		tells,
		matches,
	};
}

export function shapeReport(shapes, opts = {}) {
	const out = ["# prose-shape - tell list read " + TELL_LIST_DATE + "; a tell is a reason to look, not a verdict"];
	for (const shape of shapes) {
		out.push("");
		out.push("## " + (opts.name ?? "text") + " (" + shape.lang + ")");
		out.push("sentences: " + shape.sentences.count + ", longest: " + shape.sentences.longestWords + " words, over 25 words: " + shape.sentences.over25Words);
		for (const family of FAMILIES) {
			const weak = family.weakAlone ? " (weak alone)" : "";
			out.push(family.name.padEnd(18) + String(shape.tells[family.name]).padStart(3) + weak + "  " + family.note);
		}
		if (shape.matches.length) {
			out.push("what was matched:");
			for (const m of shape.matches.slice(0, 12)) out.push("  " + m.family + ": …" + m.text + "…");
			if (shape.matches.length > 12) out.push("  and " + (shape.matches.length - 12) + " more matches");
		}
		out.push("character count is context, not a score: " + shape.chars + " characters, of which " + shape.proseChars + " are prose");
	}
	return out.join("\n");
}

if (import.meta.url === "file://" + process.argv[1]) {
	const files = process.argv.slice(2).filter((a) => !a.startsWith("--"));
	if (!files.length) {
		console.error("usage: node tools/agent-measure/prose-shape.mjs report.md [another.md ...]");
		process.exit(1);
	}
	const { readFileSync } = await import("node:fs");
	const shapes = files.map((f) => {
		const shape = shapeOf(readFileSync(f, "utf8"));
		shape.file = f;
		return shape;
	});
	for (const shape of shapes) console.log(shapeReport([shape], { name: shape.file }));
}
