#!/usr/bin/env node
// A hand tool: answer, per search engine, what this machine's network actually says back.
//
//   node tools/agent-measure/web-engine-sweep.mjs ["the query to probe"]
//   node tools/agent-measure/web-engine-sweep.mjs --engines yandex,duckduckgo "openapi example"
//   node tools/agent-measure/web-engine-sweep.mjs --probe-only        # the endpoints only, no package sweep
//   node tools/agent-measure/web-engine-sweep.mjs --sweep-only        # the package's own sweep, no endpoint probe
//
// Two readings per engine, because each one alone said the wrong thing about the same engine when this
// tool was written: the sweep that the installed search package really runs (its own `autoTextSearch`,
// which raises EmptySweepError for the empty answer the door prints as `No results found.`), and the HTTP
// signal of the endpoint that sweep depends on. Startpage returns HTTP 200 with a page the parser finds no
// results in; DuckDuckGo returns HTTP 202 with an anti-bot challenge page. The `signal` column is the word
// that pairs the two readings; `web-engine-sweep.test.mjs` pins those pairings.
//
// The engine set is read from the machine's own settings before anything is swept, and the reading says
// which file and key it came from, or that nothing was declared and what the package would sweep instead.
//
// Node refuses TypeScript type-stripping under node_modules (ERR_UNSUPPORTED_NODE_MODULES_TYPE_STRIPPING),
// so the package is copied to a scratch directory outside node_modules and imported from there. The tool
// prints the version and the path of what it copied. It writes nothing outside that scratch directory.

import { cpSync, existsSync, mkdtempSync, readFileSync, rmSync } from "node:fs";
import { homedir, tmpdir } from "node:os";
import { join, dirname } from "node:path";

export const SIGNAL_WORDS = {
	answered: "answered",
	challenge: "challenge",
	emptyPage: "empty-page",
	rateLimited: "rate-limited",
	forbidden: "forbidden",
	unreachable: "unreachable",
	captcha: "captcha",
	responds: "responds",
	other: "no-signal",
};

// The words that mark a page as a block rather than a result set, read line by line so the count says how
// strongly the page insisted.
const BLOCK_WORDS = /anomaly|captcha|challenge|not a robot|access denied|unusual traffic|blocked|verify you are/i;

// The request each package engine sends, read out of the installed package's engines.ts on 2026-11-17, plus
// the public engines considered as substitutes. The probe sends the same request the sweep sends - same URL,
// same parameters, same method - because a probe that described a different request reported an endpoint the
// door never uses. The one deliberate difference: the package draws a random User-Agent per request, the
// probe sends one fixed Chrome string, and that alone can change a challenge row.
export const PROBES = [
	{
		engine: "duckduckgo",
		from: "the package's engines.ts: POST form q,b,l",
		request: (q) => ({ url: "https://html.duckduckgo.com/html/", body: new URLSearchParams({ q: decodeURIComponent(q), b: "", l: "wt-wt" }).toString() }),
	},
	{ engine: "startpage", from: "the package's engines.ts: GET query,qsr", request: (q) => ({ url: "https://www.startpage.com/sp/search?query=" + q + "&qsr=en_US" }) },
	{
		engine: "yandex",
		from: "the package's engines.ts: GET text,web=1,searchid",
		request: (q) => ({ url: "https://yandex.com/search/site/?text=" + q + "&web=1&searchid=" + String(1000000 + Math.floor(Math.random() * 9000000)) }),
	},
	{ engine: "brave", from: "the package's engines.ts (render-only there)", request: (q) => ({ url: "https://search.brave.com/search?q=" + q }) },
	{ engine: "yahoo", from: "the package's engines.ts (render-only there)", request: (q) => ({ url: "https://search.yahoo.com/search?p=" + q }) },
	{ engine: "ddg-lite", from: "substitute considered", request: (q) => ({ url: "https://lite.duckduckgo.com/lite/?q=" + q }) },
	{ engine: "ddg-instant-answer", from: "substitute considered", request: (q) => ({ url: "https://api.duckduckgo.com/?q=" + q + "&format=json&no_html=1" }) },
	{ engine: "mojeek", from: "substitute considered", request: (q) => ({ url: "https://www.mojeek.com/search?q=" + q }) },
	{ engine: "ecosia", from: "substitute considered", request: (q) => ({ url: "https://www.ecosia.org/search?q=" + q }) },
	{ engine: "marginalia", from: "substitute considered", request: (q) => ({ url: "https://search.marginalia.nu/search?query=" + q }) },
];

const USER_AGENT = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36";

/**
 * The word that pairs the two readings of one engine. The two orders matter: an HTTP 200 with no results is
 * a page the parser could not read, not an answer; a challenge page is a block, not an empty result set.
 */
export function signalOf(entry) {
	if (entry.results > 0) return SIGNAL_WORDS.answered;
	const network = networkSignal(entry);
	if (network) return network;
	// The network said nothing bad; only a sweep can say what the page meant to the package's parser, so a
	// probe-only row stops at the fact that a page arrived.
	return entry.results === null || entry.results === undefined ? SIGNAL_WORDS.responds : SIGNAL_WORDS.emptyPage;
}

/** What the network said, read from the status code and the page's own protest; nothing when the status is healthy. */
function networkSignal(entry) {
	if (entry.status === 0) return SIGNAL_WORDS.unreachable;
	if (entry.status === 429) return SIGNAL_WORDS.rateLimited;
	if (entry.status === 403) return SIGNAL_WORDS.forbidden;
	if (entry.status === 202 || entry.blockLines > 0) return /captcha/i.test(entry.blockText || "") ? SIGNAL_WORDS.captcha : SIGNAL_WORDS.challenge;
	if (entry.status < 200 || entry.status >= 300) return SIGNAL_WORDS.other;
	return undefined;
}

/**
 * Pair the two readings of one engine. The sweep's own result count, time and error win; the endpoint
 * contributes the status, the body size and the block markers. Folding them the other way round with a
 * plain Object.assign printed `yandex 0` over a sweep that had returned five results, and hid the
 * EmptySweepError behind the probe's null: the pairing is the tool's whole output, so it gets its own
 * function and its own test.
 */
export function mergeReadings(sweptRows, probeRows) {
	return sweptRows.map((row) => {
		const probe = probeRows.find((p) => p.engine === row.engine);
		if (!probe) return { ...row };
		return { ...probe, ...row, status: probe.status, bytes: probe.bytes, blockLines: probe.blockLines, blockText: probe.blockText };
	});
}

/** One line per engine, with the header naming every reading the line carries. */
export function sweepTable(rows) {
	const header = ["engine", "results", "ms", "http", "bytes", "block-lines", "signal", "sweep-error"].join("\t");
	return [
		header,
		...rows.map((r) =>
			[r.engine, String(r.results ?? "-"), String(r.ms), String(r.status ?? "-"), String(r.bytes ?? "-"), String(r.blockLines ?? "-"), signalOf(r), r.error ?? "-"].join("\t"),
		),
	].join("\n");
}

/**
 * The engine set a settings object declares, read at the two paths the package itself reads
 * (pi-unsloth-webtools settings.ts:167: ["unslothWebTools","engines"] and ["webSearch","engines"]).
 * A value that is not an array is not a set: it yields none rather than one invented engine.
 */
export function declaredEngines(settings) {
	for (const path of [
		["unslothWebTools", "engines"],
		["webSearch", "engines"],
	]) {
		let cur = settings;
		for (const key of path) {
			cur = cur && typeof cur === "object" && !Array.isArray(cur) ? cur[key] : undefined;
			if (cur === undefined) break;
		}
		if (Array.isArray(cur)) return cur.map((s) => String(s).trim().toLowerCase()).filter(Boolean);
	}
	return [];
}

/** The pair the package sweeps when the machine declares nothing, read from its source text. */
export function defaultsOf(sourceText) {
	const m = /DEFAULT_ENGINE_NAMES\s*=\s*\[([^\]]*)\]/.exec(String(sourceText || ""));
	if (!m) return [];
	return [...m[1].matchAll(/["']([a-z0-9-]+)["']/g)].map((x) => x[1]);
}

function readJson(path) {
	try {
		return JSON.parse(readFileSync(path, "utf8"));
	} catch {
		return null;
	}
}

function settingsFiles(cwd) {
	const globalFile = join(homedir(), ".pi", "agent", "settings.json");
	const files = existsSync(globalFile) ? [{ file: globalFile, settings: readJson(globalFile) }] : [];
	const projectFile = join(cwd, ".pi", "settings.json");
	if (existsSync(projectFile)) files.push({ file: projectFile, settings: readJson(projectFile) });
	return files.filter((entry) => entry.settings);
}

/** Where the declared set came from: the file, and the key path the package reads it at. */
export function declaredSet(cwd, files = settingsFiles(cwd)) {
	for (const entry of files.toReversed()) {
		const engines = declaredEngines(entry.settings);
		if (!engines.length) continue;
		const key = Array.isArray(entry.settings?.unslothWebTools?.engines) ? "unslothWebTools.engines" : "webSearch.engines";
		return { engines, file: entry.file, key };
	}
	return { engines: [], file: null, key: null };
}

async function probeEngine(request, timeoutMs) {
	const headers = { "user-agent": USER_AGENT, accept: "text/html,application/xhtml+xml" };
	const init = { redirect: "follow", signal: AbortSignal.timeout(timeoutMs), headers };
	if (request.body) {
		init.method = "POST";
		init.body = request.body;
		headers["content-type"] = "application/x-www-form-urlencoded";
	}
	try {
		const res = await fetch(request.url, init);
		const body = await res.text();
		const lines = body.split("\n");
		const blockLines = lines.filter((l) => BLOCK_WORDS.test(l));
		return { status: res.status, bytes: Buffer.byteLength(body), blockLines: blockLines.length, blockText: blockLines.slice(0, 3).join(" ").slice(0, 200) };
	} catch (err) {
		return { status: 0, bytes: 0, blockLines: 0, blockText: "", errorDetail: String(err && err.message ? err.message : err) };
	}
}

function copyPackageToScratch(packageDir) {
	const scratch = mkdtempSync(join(tmpdir(), "pibot-web-sweep-"));
	// cpSync lays the source contents straight into a destination that does not exist yet, so the
	// destination is named here and the scratch parent is what gets removed afterwards.
	const copy = join(scratch, "pkg");
	cpSync(packageDir, copy, { recursive: true });
	return copy;
}

/** Which set to sweep: the flag, else the machine's declaration, else the package's own default pair. */
export function resolveSweptSet(flags, enginesFlagValue, declared, packageEngines) {
	if (flags.has("--engines")) return String(enginesFlagValue).split(",").map((s) => s.trim()).filter(Boolean);
	if (declared.engines.length) return declared.engines;
	return packageEngines;
}

/** The sweep the door really runs, one engine at a time, through the installed package's own code. */
async function sweepEngines(rows, packageDir, query, timeoutMs) {
	if (!existsSync(join(packageDir, "engines.ts"))) {
		console.log("# sweep skipped: no engines.ts under " + packageDir);
		return;
	}
	const version = readJson(join(packageDir, "package.json"))?.version ?? "unknown";
	const copyDir = copyPackageToScratch(packageDir);
	console.log("# sweep drives the installed package pi-unsloth-webtools " + version + ", copied to " + copyDir + " (Node will not strip types under node_modules)");
	try {
		const pkg = await import("file://" + join(copyDir, "engines.ts"));
		for (const row of rows) {
			const started = Date.now();
			try {
				const results = await pkg.autoTextSearch(query, 5, timeoutMs, undefined, { engines: [row.engine] });
				row.results = results.length;
			} catch (err) {
				row.error = err && err.constructor ? err.constructor.name : "Error";
			}
			row.ms = Date.now() - started;
		}
	} finally {
		rmSync(dirname(copyDir), { recursive: true, force: true });
	}
}

/** The endpoint behind each engine, read directly: status, body size, and how loudly the page protests. */
async function probeEngines(probes, q, timeoutMs) {
	for (const row of probes) {
		const spec = PROBES.find((p) => p.engine === row.engine);
		const started = Date.now();
		Object.assign(row, await probeEngine(spec.request(q), timeoutMs));
		row.ms = Date.now() - started;
	}
}

export async function main(argv) {
	const args = argv.slice(2);
	const flags = new Set(args.filter((a) => a.startsWith("--")));
	const opt = (name, dflt) => {
		const i = args.indexOf(name);
		return i >= 0 && args[i + 1] ? args[i + 1] : dflt;
	};
	const query = args.find((a) => !a.startsWith("--") && a !== opt("--engines") && a !== opt("--package") && a !== opt("--timeout"));
	const q = encodeURIComponent(query || "node.js backpressure stream");
	const timeoutMs = Number(opt("--timeout", "30000"));
	const cwd = process.cwd();
	const packageDir = opt("--package", join(homedir(), ".pi", "agent", "npm", "node_modules", "pi-unsloth-webtools"));

	const declared = declaredSet(cwd);
	const packageEngines = existsSync(join(packageDir, "engines.ts")) ? defaultsOf(readFileSync(join(packageDir, "engines.ts"), "utf8")) : [];
	const swept = resolveSweptSet(flags, opt("--engines", ""), declared, packageEngines);
	console.log("# web-engine-sweep " + new Date().toISOString().slice(0, 16).replace("T", " "));
	console.log("# query: " + decodeURIComponent(q) + "; timeout per engine: " + timeoutMs + "ms");
	if (declared.engines.length) console.log("# engine set declared: " + declared.engines.join(",") + " (from " + declared.file + " key " + declared.key + ")");
	else console.log("# engine set: none declared in the settings files read; the package would sweep " + (packageEngines.length ? packageEngines.join(",") : "an unknown default") + " (DEFAULT_ENGINE_NAMES read from " + join(packageDir, "engines.ts") + ")");

	const rows = swept.map((engine) => ({ engine, results: 0, ms: 0, error: null }));
	const probes = flags.has("--sweep-only") ? [] : PROBES.map((p) => ({ engine: p.engine, results: null, ms: 0, error: null }));
	if (!probes.length) console.log("# endpoint probe skipped (--sweep-only): without it the signal column cannot name a network reason, so it reads no-signal");
	if (flags.has("--probe-only")) console.log("# sweep skipped (--probe-only): the endpoint rows below carry no sweep claim");
	else await sweepEngines(rows, packageDir, decodeURIComponent(q), timeoutMs);
	await probeEngines(probes, q, timeoutMs);

	const sweptRows = mergeReadings(rows, probes);
	console.log("");
	console.log("# the sweep the door runs, per engine");
	console.log(sweepTable(sweptRows));
	if (probes.length) {
		console.log("");
		console.log("# the endpoint behind each engine, probed directly (substitutes included)");
		console.log(sweepTable(probes));
	}
	console.log("");
	console.log("# read: signal=answered means the sweep returned results; empty-page means the sweep read a 2xx page with nothing in it the parser could use; responds means a 2xx page arrived where no sweep was taken; challenge/captcha/rate-limited/forbidden/unreachable name why.");
	console.log("# the probe sends the request the package sends (same URL, parameters, method), but one fixed User-Agent where the package draws a random one per request.");
	console.log("# the sweep of a render-only engine (brave, yahoo) raises EmptySweepError unless a renderer is passed; the endpoint row is what tells those apart.");
}

if (import.meta.url === "file://" + process.argv[1]) {
	main(process.argv).catch((err) => {
		console.error("web-engine-sweep: " + (err && err.message ? err.message : err));
		process.exit(1);
	});
}
