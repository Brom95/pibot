#!/usr/bin/env node
// skill-map.mjs - the surface of this machine, the rules that fire skills, and the reading of what they did.
//
//   node tools/measure/skill-map.mjs                       print the map (tools by origin, skills by trigger)
//   node tools/measure/skill-map.mjs --out=<path>          write it there (the installer generates the machine's copy)
//   node tools/measure/skill-map.mjs --replay [--limit=N]  what the live rules WOULD have done to the transcripts
//   node tools/measure/skill-map.mjs --account [--effect=<id>]  what the dispatcher really did, from its journal
//
// Why the map is generated and not written (design §6): a hand-typed list of tools and skills is a list that goes
// stale the day an installer adds one thing, and a stale map is worse than none - a run steers by it. Every line
// below therefore says which file or directory it was read from, and a count that came from a listing says so.
//
// Why the replay exists (design §7): «Надо наблюдать и смотреть». A rule that was never run over the transcripts is
// a guess about the reader's patience. The replay reads, decides and prints; it writes no journal line, so the live
// record stays a record of what actually happened to a run.

import { readdirSync, readFileSync, existsSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join, resolve, dirname } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

// One parser for the declaration of a skill, shared with the thing that acts on it. The map had its own reading for
// a while, and the two disagreed about `[direct-call, row:unrouted]` - the map showed brackets, the dispatcher saw
// two moments. A file describing the same rule twice is how that starts; importing the dispatcher's parser is how
// it stops.
import core from "../agent-extensions/skill-dispatch-core.js";

const HERE = dirname(fileURLToPath(import.meta.url));
const REPO = resolve(HERE, "..", "..");
const SESSIONS = join(homedir(), ".pi/agent/sessions");
const JOURNAL = join(homedir(), ".pibot/journal/dispatch.jsonl");
const EFFECTS = join(homedir(), ".pibot/journal/effectiveness.jsonl");
const RULES_FILE = join(REPO, "tools/agent-rules/skill-triggers.json");
const SKILL_DIRS = [join(REPO, "tools/agent-skills"), join(REPO, ".pi/skills"), join(homedir(), ".pi/agent/skills")];

async function load(path) {
	return import(pathToFileURL(path).href);
}

/** Every skill file we can see, with the trigger it declared. A name met twice keeps the first listing, which is the
 * rule pi applies to a name collision, so the map and pi cannot disagree about who wins. */
export function readSkills(dirs) {
	const skills = new Map();
	const sources = [];
	for (const dir of dirs) {
		if (!existsSync(dir)) continue;
		sources.push(dir);
		for (const name of readdirSync(dir, { withFileTypes: true }).filter((d) => d.isDirectory()).map((d) => d.name)) {
			if (skills.has(name)) continue;
			const file = join(dir, name, "SKILL.md");
			if (!existsSync(file)) continue;
			const text = readFileSync(file, "utf8");
			const declared = core.parseDeclarations(text);
			const light = parseFrontmatter(text);
			skills.set(name, { name, dir: join(dir, name), file, triggers: declared.triggers, off: declared.off, declared: declared.declared, maxChars: declared.maxChars, remind: declared.remind, description: light.description, from: dir });
		}
	}
	return { skills, sources };
}

/** The two lines of frontmatter this file cares about. Deliberately smaller than a YAML parser: the shape of a
 * SKILL.md here is one flat key per line, and a value we cannot find is reported as absent, never guessed. */
function parseFrontmatter(text) {
	const out = { trigger: null, remind: null, name: null, description: null };
	const lines = text.split(/\r?\n/);
	if (lines[0].trim() !== "---") return out;
	const end = lines.findIndex((l, i) => i > 0 && l.trim() === "---");
	if (end === -1) return out;
	for (const line of lines.slice(1, end)) {
		const m = /^\s*([A-Za-z0-9_-]+):\s*(.*)$/.exec(line);
		if (!m) continue;
		const value = m[2].trim().replace(/^["']|["']$/g, "");
		if (m[1] === "pibot-trigger") out.trigger = value || null;
		if (m[1] === "pibot-remind") out.remind = value || null;
		if (m[1] === "name") out.name = value;
		if (m[1] === "description") out.description = value;
	}
	return out;
}

/** The map, as text. Each part names what it was read from, because a map that cannot be checked against a file is
 * decoration. */
export async function buildMap({ skillDirs = SKILL_DIRS, rulesFile = RULES_FILE, surfaceFile = join(REPO, "tools/measure/tool-surface.mjs"), routeFile = join(REPO, "tools/agent-extensions/skill-dispatch-core.js") } = {}) {
	const surface = await load(surfaceFile);
	const core = await load(routeFile);
	const { skills, sources } = readSkills(skillDirs);
	const rules = core.parseRules(readFileSync(rulesFile, "utf8"));
	const at = new Date().toISOString();

	const out = [
		// The mark tells the installer these are its own bytes. Without it, text somebody wrote by hand in this file
		// would be overwritten on the next install - and a map the reader corrected is a map worth keeping.
		"<!-- pibot:generated-skill-map: собрано tools/measure/skill-map.mjs; правка переживёт установку, только если этот знак остался на месте -->",
		`# Карта машины - собрана ${at}`,
		``,
		`Инструменты - по происхождению. Списки держит ${surfaceFile}; их же читает перепись вызовов, так что карта и`,
		`отчёт о вызовах называют одну и ту же вещь одним именем.`,
	];
	for (const origin of surface.ORIGINS) {
		const names = [...surface.PI_OWN, ...surface.PIBOT_OWN, ...surface.INSTALLER].filter((n) => surface.classifyTool(n) === origin);
		const extra = origin === "what the installer brings" ? ` (+ всё с префиксом ${surface.PREFIXES.map((p) => p[0]).join(", ")})` : "";
		out.push(``, `## ${origin} - ${names.length} шт.${extra}`);
		for (const n of names) out.push(`- \`${n}\``);
	}

	const declared = [...skills.values()].filter((s) => s.declared && !s.off);
	out.push(``, `## Навыки и их триггеры - прочитано из каталогов: ${sources.join(", ")}`);
	out.push(`Всего навыков: ${skills.size}, из них объявляют триггер: ${declared.length}.`);
	for (const s of [...skills.values()].sort((a, b) => a.name.localeCompare(b.name))) out.push(`- \`${s.name}\` - ${triggerLine(s, rules.rules)}`);

	out.push(``, `## Правила машины - ${rulesFile}`);
	if (!rules.rules.length) out.push(`- ни одного правила: навыки этого репозитория объявляют свои моменты у себя в файле, а здесь живут правила для чужих навыков - тех, что этот репозиторий не ставит и потому не может их редактировать`);
	for (const r of rules.rules) out.push(`- \`${r.skill}\` на \`${r.trigger}\` → ${r.mode}, не дороже ${r.maxChars} символов`);
	for (const e of rules.errors) out.push(`- ОШИБКА: ${e}`);
	if (rules.owned) out.push(``, `Машина считает своей землёй, и момент \`source-touch\` на неё не срабатывает:`, rules.owned.map((a) => `\`${a}\``).join(", ") + `. Всё остальное в репозитории, где работает прогон, - продукт.`);
	out.push(``, `Правила читает диспетчер: ${join(REPO, "tools/agent-extensions/skill-dispatch.ts")}. Файл правил он`, `перечитывает, когда изменились байты, - правка доходит до прогона, который уже идёт.`);
	return out.join("\n") + "\n";
}

/** How one skill's moment is worth printing. Three states, and each says which of the two files decided it: the
 * skill declared its own moment, the machine's file may set the mode and the price over it, and neither is silent
 * about which one spoke. */
function triggerLine(skill, machineRules) {
	if (skill.off) return "выключен самим файлом";
	if (!skill.triggers.length) return "триггера нет";
	const mine = machineRules.filter((r) => {
		if (r.skill === skill.name) return true;
		if (!r.skill.includes("*")) return false;
		return new RegExp("^" + r.skill.split("*").join(".*") + "$").test(skill.name);
	});
	if (mine.length) return `${skill.triggers.join(", ")} -> машиной задано: ${mine.map((r) => `${r.trigger}=${r.mode}≤${r.maxChars}`).join(", ")}`;
	const price = skill.maxChars ? `, цена своя: ${skill.maxChars}` : "";
	return `${skill.triggers.join(", ")} -> по умолчанию того момента${price}`;
}

/** Replay: run the live rules over the transcripts pi stored, and print what would have been delivered. The facts
 * are built the way the wiring builds them, from the same classifier, so the replay and the live run cannot drift
 * apart in what they think a situation is. */
export async function replay({ limit = 10, project = "", rulesFile = RULES_FILE, root = SESSIONS } = {}) {
	const core = await load(join(REPO, "tools/agent-extensions/skill-dispatch-core.js"));
	const guard = await load(join(REPO, "tools/agent-extensions/route-guard-core.js"));
	const rules = core.parseRules(readFileSync(rulesFile, "utf8"));
	const { skills } = readSkills(SKILL_DIRS);
	const declarations = [...skills.values()].map((s) => ({ name: s.name, dir: s.dir, file: s.file, triggers: s.triggers, remind: s.remind, maxChars: s.maxChars, off: s.off }));
	const built = core.plan({ declarations, rules: rules.rules, log: () => {} });
	const counts = new Map();
	const st = { mode: "note", ceiling: 0, log: () => {}, counts };

	const dirs = existsSync(root) ? readdirSync(root).filter((d) => (!project ? true : d.includes(project))).sort() : [];
	let sessions = 0;
	let calls = 0;
	const fired = [];
	for (const dir of dirs) {
		const names = readdirSync(join(root, dir)).filter((n) => n.endsWith(".jsonl")).sort();
		const chosen = limit > 0 ? names.slice(-limit) : names;
		for (const name of chosen) {
			sessions++;
			const seen = new Map();
			const delivered = new Map();
			const state = { seen, delivered };
			for (const line of readFileSync(join(root, dir, name), "utf8").split("\n")) {
				for (const call of (await census()).callsInLine(line)) {
					calls++;
					const facts = { kind: "tool-call", paths: [call.input?.path, call.input?.file_path].filter((p) => typeof p === "string") };
					if (call.tool === "bash" && typeof call.input?.command === "string") {
						const decided = guard.decide(call.input.command, { ...st, mode: "note" });
						if (decided.action !== "pass") {
							facts.kind = "direct-call";
							facts.route = { row: decided.bucket ?? decided.action, tool: decided.action === "note" ? decided.tool ?? null : null };
						}
					}
					for (const { rule, decision } of core.gate({ plan: built.wanted, facts, state, caps: rules.budget, log: () => {} }).fired) {
						fired.push({ session: `${dir}/${name}`, skill: rule.skill, trigger: rule.trigger, mode: rule.mode, upTo: rule.maxChars, decision });
					}
				}
			}
		}
	}
	// The rules the replay ran are the ones the dispatcher would run: the machine's file plus every moment a skill
	// declared for itself. Counting only the file would report four while the run decided about nine.
	return { sessions, calls, fired, rulesRead: built.wanted.length };
}

let censusCache = null;
async function census() {
	if (!censusCache) censusCache = await load(join(REPO, "tools/measure/bash-census.mjs"));
	return censusCache;
}

/** The reading of the live journal: firings by trigger and by skill, with the number of runs each share comes from.
 *
 * A window is asked for by the moment a change became live (`--effect=E28`, read out of the effects journal the
 * machine's installer writes) or by an instant (`--since=<iso>`). It cuts by the line's own stamp and not by the
 * calendar: an extension reaches a session only when that session starts, so a week that mostly lived without the
 * mechanism measures the week. A line with no stamp cannot be placed in a window, so it is not dropped in silence -
 * it is counted and said. */
export function account({ journal = JOURNAL, lines = null, from = null, effect = null, effectsFile = EFFECTS } = {}) {
	const text = Array.isArray(lines) ? lines.join("\n") : lines !== null ? lines : existsSync(journal) ? readFileSync(journal, "utf8") : "";
	let cut = null;
	if (effect) {
		const row = readEffects(effectsFile).find((one) => one.id === effect);
		if (!row) return `# Эффекта ${effect} нет в ${effectsFile}. Без окна: отсеивать нечем.\n`;
		const live = row.live_from || row.applied_at;
		cut = { from: Date.parse(live), label: `${effect}, live from ${live}` };
	} else if (from) {
		const at = Date.parse(from);
		if (Number.isNaN(at)) return `# Время не распознано: ${from}. Без окна.\n`;
		cut = { from: at, label: `с ${from}` };
	}
	const rows = text.split("\n").filter(Boolean).map((l) => {
		try {
			return JSON.parse(l);
		} catch {
			return null;
		}
	}).filter(Boolean);
	let kept = rows;
	let outside = 0;
	let undated = 0;
	if (cut) {
		kept = [];
		for (const r of rows) {
			const at = Date.parse(r.at || "");
			if (Number.isNaN(at)) undated++;
			else if (at < cut.from) outside++;
			else kept.push(r);
		}
	}
	const windowNote = cut ? `; окно ${cut.label}: в окне ${kept.length}, до него ${outside}, без штампа ${undated}` : "";
	const runs = new Set(kept.map((r) => r.session));
	const byDecision = new Map();
	for (const r of kept) {
		const key = `${r.trigger}|${r.skill}|${r.mode}`;
		const b = byDecision.get(key) || { trigger: r.trigger, skill: r.skill, mode: r.mode, delivered: 0, duplicate: 0, over: 0, chars: 0, appends: 0 };
		if (r.decision === "delivered") {
			b.delivered++;
			b.chars += r.chars || 0;
		} else if (r.decision === "duplicate") b.duplicate++;
		else if (r.decision === "over-cap" || r.decision === "over-budget") b.over++;
		else if (r.decision === "remind-window") {
			b.appends += r.times || 0;
			b.chars += r.chars || 0;
		}
		byDecision.set(key, b);
	}
	const out = [`# Прогон диспетчера: ${kept.length} строк журнала, прогонов (сессий): ${runs.size}${windowNote}`];
	if (runs.size < 5) out.push(`Прогонов меньше пяти - это ещё не вывод о привычках, это наблюдение.`);
	out.push(``, `| триггер | навык | режим | доставлено | повторов | отказов | в окне, симв. |`, `| --- | --- | --- | --- | --- | --- | --- |`);
	for (const b of [...byDecision.values()].sort((a, c) => c.delivered - a.delivered)) {
		out.push(`| \`${b.trigger}\` | \`${b.skill}\` | ${b.mode} | ${b.delivered} | ${b.duplicate} | ${b.over} | ${b.chars}${b.appends ? ` (${b.appends} раз приложено)` : ""} |`);
	}
	if (!byDecision.size) out.push(cut ? `(в этом окне ни одной доставки; весь журнал - ${rows.length} строк)` : `(ни одной доставки: ни одно правило не сработало)`);
	return out.join("\n") + "\n";
}

/** The journal of moments: which change became live and when. The same file `bash-census` cuts its windows by. */
function readEffects(path) {
	if (!existsSync(path)) return [];
	return readFileSync(path, "utf8")
		.split("\n")
		.filter(Boolean)
		.map((l) => {
			try {
				return JSON.parse(l);
			} catch {
				return null;
			}
		})
		.filter(Boolean);
}

async function main() {
	const argv = process.argv.slice(2);
	// A flag of this tool takes its value either joined or in the next word, because the installer writes the second
	// shape and a person typing by hand writes the first. Reading only the joined shape made `--out PATH` mean
	// `--out <nothing>`, and the map went to stdout instead of to the file - which is what it did on 2026-11-12.
	const flag = (name) => {
		const i = argv.findIndex((a) => a === `--${name}` || a.startsWith(`--${name}=`));
		if (i === -1) return null;
		const hit = argv[i];
		if (hit.includes("=")) return hit.slice(hit.indexOf("=") + 1);
		const next = argv[i + 1];
		return next !== undefined && !next.startsWith("--") ? next : true;
	};
	if (flag("replay") !== null) {
		const limit = Number(flag("limit") ?? 10);
		const r = await replay({ limit, project: typeof flag("project") === "string" ? flag("project") : "" });
		const bySkill = new Map();
		for (const f of r.fired) bySkill.set(`${f.skill} ${f.trigger}`, (bySkill.get(`${f.skill} ${f.trigger}`) || 0) + 1);
		console.log(`Прочитано: сессий ${r.sessions}, вызовов ${r.calls}, правил ${r.rulesRead}.`);
		console.log(`Сработало бы доставок: ${r.fired.length}`);
		for (const [k, n] of [...bySkill.entries()].sort((a, b) => b[1] - a[1])) console.log(`  ${k} - ${n} раз, не дороже ${r.fired.find((f) => `${f.skill} ${f.trigger}` === k).upTo} символов каждая`);
		for (const f of r.fired.slice(0, 20)) console.log(`  ${f.session}: ${f.skill} на ${f.trigger} (${f.mode})`);
		if (!r.fired.length) console.log("  ни одна доставка не сработала бы");
		return;
	}
	if (flag("account") !== null) {
		const eff = flag("effect");
		const since = flag("since");
		process.stdout.write(account({ effect: typeof eff === "string" ? eff : null, from: typeof since === "string" ? since : null }));
		return;
	}
	const out = flag("out");
	const text = await buildMap();
	if (typeof out === "string") {
		writeFileSync(resolve(out), text);
		console.log(`карта записана: ${out} (${text.length} символов, ${new Date().toISOString()})`);
		return;
	}
	process.stdout.write(text);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
	await main();
}
