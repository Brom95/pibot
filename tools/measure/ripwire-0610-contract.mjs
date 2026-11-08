#!/usr/bin/env node
// Чем каждый глагол ripwire отвечает в 0.6.10: JSON или текст, принимает ли --limit.
//
// Таблица нужна потому, что модуль расширения приклеивает --json и --limit ко всем
// глаголам подряд, а ripwire 0.6.10 читает их выборочно: на --around он отказывается
// выдавать JSON, на --around+--limit выходит с ошибкой. Чинить вслепую нельзя -
// сначала таблица с каждого глагола, снятая живым вызовом, потом константа в модуле.
//
//   node tools/measure/ripwire-0610-contract.mjs [путь к репо]
//
// Выход - markdown-таблица глагол | флаг | answer | page | строка отказа.

import { execFileSync, spawnSync } from "node:child_process";
import path from "node:path";
import { createRequire } from "node:module";

const require = createRequire(import.meta.url);
const core = require(path.resolve("tools/agent-extensions/repo-index-core.js"));
const repo = path.resolve(process.argv[2] || ".");
const CLI = process.env.RIPWIRE_CLI || `${process.env.HOME}/.local/bin/ripwire`;

// Чем зовём каждый глагол, чтобы он вообще взял запрос: имя символа, файл или фразу.
const ARG = {
	orientation: "where the bridge reads a run's settle",
	task_command: "add a tool that edits one definition",
	docs_recall: "compaction wait",
	search: "awaitReply",
	check_claim: "the bridge waits out a compaction",
	line_context: "internal/pi/manager.go:1",
	file_map: "internal/pi/manager.go",
	cochange: "internal/pi/manager.go",
	fetch_body: "Manager",
	call_path: "Manager,Bot",
	join_symbols: "Manager,Bot",
	interface_impls: "Manager",
	graph_query: "callers of Manager",
	variable_flow: "internal/pi/manager.go:cfg",
	trace: "Manager",
	affected_tests: "Manager",
	deletable: "Manager",
	people: "internal/pi/manager.go",
	external_surface: "Manager",
	imitate: "Manager",
	callers: "Manager",
	callees: "Manager",
	uses: "Manager",
	reach: "Manager",
	symbol: "Manager",
	definitions: "Manager",
	locate_name: "Manager",
	quality_baseline: "",
	quality_delta: "",
	sweep: "",
};

function run(argv) {
	const res = spawnSync(CLI, argv, { cwd: repo, encoding: "utf8", timeout: 90_000 });
	const out = res.stdout || "";
	const err = (res.stderr || "").split("\n").map((s) => s.trim()).filter(Boolean);
	return { rc: res.status, out, err };
}

// --limit принимает тот набор, который ripwire называет сам в своём отказе.
const pageList = (() => {
	const probe = run([".", "--around=Manager", "--limit=2"]);
	const m = (probe.err.join(" ").match(/honored only by:\s*(.+?)\./s) || [])[1] || "";
	return new Set(m.split(/\s+/).map((f) => f.replace(/^--/, "").split("/")[0]));
})();

const rows = [];
for (const [verb, spec] of Object.entries(core.READ_VERBS)) {
	const flag = spec.flag;
	const bare = flag.slice(2);
	const arg = ARG[verb];
	const selector = spec.kind === "bool" ? [flag] : arg ? [`${flag}=${arg}`] : [flag];
	const json = run([".", ...selector, "--json"]);
	const text = run([".", ...selector]);
	const takesLimit = pageList.has(bare);
	let answer;
	if (json.rc === 0 && json.out.trimStart().startsWith("{")) answer = "json";
	else if (/--json is not yet supported/.test(json.err.join(" "))) answer = "text";
	else if (json.rc === 0) answer = "text(проигнорирован)";
	else answer = `отказ rc=${json.rc}`;
	const note = (text.err.find((l) => l.includes("note:") || l.includes("only by") || l.includes("not read by")) || text.err[0] || "").slice(0, 90);
	rows.push({ verb, flag, answer, page: takesLimit ? "да" : "нет", bytes: text.out.length, note });
	console.log(`| ${verb} | ${flag} | ${answer} | ${takesLimit ? "да" : "нет"} | ${text.out.length} б | ${note} |`);
}

console.log(`\nверсия CLI: ${(execFileSync(CLI, ["--version"], { encoding: "utf8" }).split("\n")[0] || "").trim()}`);
console.log(`глаголов: ${rows.length}, отдают JSON: ${rows.filter((r) => r.answer === "json").length}, текст: ${rows.filter((r) => r.answer.startsWith("text")).length}, отказ: ${rows.filter((r) => r.answer.startsWith("отказ")).length}`);
console.log(`принимают --limit: ${rows.filter((r) => r.page === "да").map((r) => r.verb).join(", ") || "-"}`);
