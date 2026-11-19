// The value of prose-shape.mjs is that it marks what an editor would mark, in the reader's language, and
// counts nothing else. Two failure modes are pinned here because both were measured in this machine's own
// reports on 2026-11-17: the instrument counting a fenced code block as prose (a report's bash block has
// dashes and English words in it, and those are not tells), and the instrument scoring length instead of
// shape (the reader said in words: «Не стремись сделать отчет коротким», so characters are context).
//
// A tell is a reason to look, not a verdict, so the table carries the weak-alone marker the research names:
// a false contrast or a triad may be exactly what a careful writer would do on purpose.

import test from "node:test";
import assert from "node:assert/strict";
import { proseOf, shapeOf, shapeReport, FAMILIES, TELL_LIST_DATE } from "./prose-shape.mjs";

test("code blocks and table rows are not prose", () => {
	const md = ["Обычный абзац с одним предложением.", "", "```bash", "curl -sS 'https://example.com' # это не поломка, а проверка", "```", "", "| колонка | ещё колонка |", "| --- | --- |", "| является | в рамках |"].join("\n");
	const prose = proseOf(md);
	assert.ok(!prose.includes("curl"), prose);
	assert.ok(!prose.includes("является"), prose);
	assert.ok(prose.includes("Обычный абзац"), prose);
	const shape = shapeOf(md);
	for (const family of FAMILIES) assert.equal(shape.tells[family.name], 0, "no tell may come out of a code block or a table: " + JSON.stringify(shape.matches));
});

test("the Russian tell families mark what the research names", () => {
	const cases = [
		["Важно отметить, что поиск на этой машине отвечает.", "padding"],
		["Это не поломка поиска, а закрытая для сети служба.", "falseContrast"],
		["Мы занялись осуществлением плана реализации мероприятий.", "verbalNounStack"],
		["Ошибка является следствием того, что в рамках проверки мы получили отказ.", "englishShape"],
		["Дверь отвечает, что предпролёт не пройден.", "privateWords"],
	];
	for (const [line, family] of cases) {
		const shape = shapeOf(line + "\n\nЕщё одно обычное предложение здесь.");
		assert.ok(shape.tells[family] >= 1, family + " must be marked in: " + line + " -> " + JSON.stringify(shape.tells));
		assert.ok(shape.matches.some((m) => m.family === family), "the matched line must be shown for " + family);
	}
});

test("a stacked chain of verbal nouns counts once, not once per word", () => {
	const shape = shapeOf("Нужно начать реализацию процесса осуществления плана мероприятий дальше.");
	assert.equal(shape.tells.verbalNounStack, 1, JSON.stringify(shape.matches));
});

// A chain of genitive endings is not by itself the tell: «Резервная копия файла» is three words ending in -яя,
// -я, -а in an ordinary phrase where the first word is an adjective and nothing is stacked in cases. A first
// version of the instrument counted three such phrases in a real report as verbalNounStack, which would have
// made the measure untrustworthy. The tell needs the verbal noun in it: that is the shape the research names.
test("an ordinary adjective-noun-possessive phrase is not a case chain", () => {
	for (const line of ["Резервная копия файла лежит рядом с исходным файлом.", "Живая служба одна осталась в этом списке.", "Будущая поломка выглядит как отказ службы."]) {
		const shape = shapeOf(line + "\n\nЕщё одно обычное предложение для ровного счёта предложений.");
		assert.equal(shape.tells.verbalNounStack, 0, line + " -> " + JSON.stringify(shape.matches));
	}
});

test("the private-word list does not fire on English prose, where those are documented terms", () => {
	const shape = shapeOf("The door answers that the pre-flight check did not pass, and the insert was stale.", "en");
	assert.equal(shape.tells.privateWords, 0, JSON.stringify(shape.matches));
	assert.equal(shape.lang, "en");
});

test("sentence shape is measured, and a long sentence is the finding rather than the length of the text", () => {
	const short = "Первое предложение короткое.";
	const long = "Второе предложение " + "это слово ".repeat(30).trim() + " заканчивается.";
	const shape = shapeOf(short + "\n\n" + long);
	assert.equal(shape.sentences.count, 2, JSON.stringify(shape.sentences));
	assert.ok(shape.sentences.longestWords >= 31, String(shape.sentences.longestWords));
	assert.equal(shape.sentences.over25Words, 1, JSON.stringify(shape.sentences));
});

test("a chain of verbal nouns does not cross a full stop (1.3)", () => {
	// Sighted three times, last on 2026-11-18 in this repository's own analysis report, where the detector read
	// «...имя попадает в сообщения коммитов. Открыл изменение counters-name-what-they-count» as one chain:
	// two nouns that never shared a sentence. The words are taken from that report, not invented.
	const shape = shapeOf("Эта цифра тоже завышена, потому что имя попадает в сообщения коммитов. Открыл изменение counters-name-what-they-count: пять пунктов.", "ru");
	assert.equal(shape.tells.verbalNounStack, 0, JSON.stringify(shape.matches));
});

test("and a chain inside one sentence is still marked (1.3)", () => {
	const shape = shapeOf("Нужно начать реализацию процесса осуществления плана мероприятий дальше.");
	assert.equal(shape.tells.verbalNounStack, 1, JSON.stringify(shape.matches));
});

test("a warning about a mismatch names a thing here, it is not a nominalisation (1.3)", () => {
	// Taken word for word from the analysis report of 2026-11-18, where the phrase named the strict check's own
	// warnings about a row's number and its group heading. Both words are terms of this machine's trade, so this
	// is the kind of sighting the stop list grows from - while «внесение изменений» stays markable.
	const shape = shapeOf("В заметке стоит мера: предупреждений о несовпадении группы и номера - ноль на изменение.", "ru");
	assert.equal(shape.tells.verbalNounStack, 0, JSON.stringify(shape.matches));
});

test("a message is a message in this machine's own trade, not a nominalisation (1.3)", () => {
	// Sighted 2026-11-18: «сообщение» is the thing the bridge sends, and in one sentence it chained with
	// «изменение» - both terms of this trade, neither канцелярит. The stop list grows from this sighting;
	// «изменение» does not join it, because stopping it would also hide «внесение изменений», the shape the
	// tell exists to find.
	const shape = shapeOf("Сообщения коммитов и изменения журнала лежат в одном месте.", "ru");
	assert.equal(shape.tells.verbalNounStack, 0, JSON.stringify(shape.matches));
});

test("the report names the date of the tell list and puts character count as context, not as a score", () => {
	const report = shapeReport([shapeOf("Простое предложение здесь.", "ru")]);
	assert.match(report, new RegExp(TELL_LIST_DATE), report);
	assert.match(report, /context/i, report);
	for (const family of FAMILIES) assert.match(report, new RegExp(family.name, "i"), "every family must get a line: " + report);
});

test("families that a careful writer may use on purpose carry the weak-alone marker", () => {
	// blader/humanizer numbers its tells strongest first and marks patterns that need company from other
	// tells in the same passage before you act; the table has to keep that, or the instrument reads as a ban.
	const byName = Object.fromEntries(FAMILIES.map((f) => [f.name ?? f, f]));
	const weak = FAMILIES.filter((f) => f.weakAlone === true).map((f) => f.name ?? f);
	assert.ok(weak.includes("falseContrast"), JSON.stringify(weak));
	assert.ok(weak.includes("triad"), JSON.stringify(weak));
	assert.ok(byName.padding?.weakAlone !== true, "padding is never a deliberate choice");
});
