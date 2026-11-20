// The whole value of web-engine-sweep.mjs is one table whose rows say what an engine answered and what the
// network said back. Two confusions this change measured are pinned here, because both were produced by
// reading one half alone: Startpage returns HTTP 200 with a page the package's parser finds no results in,
// and DuckDuckGo returns HTTP 202 with a challenge page. A status code with no sweep, and a sweep with no
// status code, each said the wrong thing about the same engine.

import test from "node:test";
import assert from "node:assert/strict";
import { sweepTable, signalOf, declaredEngines, defaultsOf, mergeReadings, resolveSweptSet, PROBES, SIGNAL_WORDS } from "./web-engine-sweep.mjs";

// Startpage: the sweep found nothing, and the endpoint looked healthy at HTTP level.
const startpage = {
	engine: "startpage",
	results: 0,
	ms: 918,
	error: "EmptySweepError",
	status: 200,
	bytes: 22085,
	blockLines: 0,
};

// DuckDuckGo: the sweep found nothing, and the endpoint answered its anti-bot challenge.
const duckduckgo = {
	engine: "duckduckgo",
	results: 0,
	ms: 1486,
	error: "EmptySweepError",
	status: 202,
	bytes: 14252,
	blockLines: 47,
};

// Yandex: the sweep answered.
const yandex = { engine: "yandex", results: 5, ms: 1131, error: null, status: 200, bytes: 148123, blockLines: 0 };

test("signalOf tells an empty page from a challenge, and both from an answer", () => {
	assert.equal(signalOf(yandex), SIGNAL_WORDS.answered);
	// HTTP 200 is not an answer: the page carried no results the parser could see.
	assert.equal(signalOf(startpage), SIGNAL_WORDS.emptyPage);
	// HTTP 202 with challenge markers is a block, not an empty result set.
	assert.equal(signalOf(duckduckgo), SIGNAL_WORDS.challenge);
});

test("signalOf names the other measured signals instead of folding them into empty", () => {
	assert.equal(signalOf({ engine: "brave", results: 0, ms: 300, error: "Error", status: 429, bytes: 79781, blockLines: 3 }), SIGNAL_WORDS.rateLimited);
	assert.equal(signalOf({ engine: "ecosia", results: 0, ms: 200, error: "Error", status: 403, bytes: 4518, blockLines: 1 }), SIGNAL_WORDS.forbidden);
	// curl reported yahoo with no status at all: the connection, not the page, failed.
	assert.equal(signalOf({ engine: "yahoo", results: 0, ms: 20000, error: "TypeError", status: 0, bytes: 0, blockLines: 0 }), SIGNAL_WORDS.unreachable);
});

test("sweepTable prints one row per engine and every row names all four readings", () => {
	const lines = sweepTable([duckduckgo, startpage, yandex]).split("\n");
	assert.match(lines[0], /engine/i);
	assert.match(lines[0], /results/i);
	assert.match(lines[0], /ms|time/i);
	assert.match(lines[0], /http|status/i);
	assert.match(lines[0], /signal|sweep/i);
	assert.equal(lines.length, 4, "a header and one row per engine: " + JSON.stringify(lines));
	for (const [row, entry] of [
		[lines[1], duckduckgo],
		[lines[2], startpage],
		[lines[3], yandex],
	]) {
		assert.ok(row.includes(entry.engine), row);
		assert.ok(row.includes(String(entry.results)), row);
		assert.ok(row.includes(String(entry.ms)), row);
		assert.ok(row.includes(String(entry.status)), row);
		assert.ok(row.includes(SIGNAL_WORDS[entry.error === "EmptySweepError" && entry.blockLines > 0 ? "challenge" : entry.results > 0 ? "answered" : "emptyPage"]), row);
	}
});

test("the engine set the machine declares is read from the paths the package itself reads", () => {
	// settings.ts:167 of pi-unsloth-webtools reads these two paths; an instrument that looked at a third
	// key would report an empty set for a machine that had configured one.
	assert.deepEqual(declaredEngines({ unslothWebTools: { engines: ["yandex", "duckduckgo"] } }), ["yandex", "duckduckgo"]);
	assert.deepEqual(declaredEngines({ webSearch: { engines: ["yandex"] } }), ["yandex"]);
	assert.deepEqual(declaredEngines({}), []);
	assert.deepEqual(declaredEngines({ webSearch: { engines: "yandex" } }), [], "a string is not a set");
});

test("defaultsOf reads the pair the package would sweep when the machine declares nothing", () => {
	const source = 'export const DEFAULT_ENGINE_NAMES = ["duckduckgo", "startpage"] as const;';
	assert.deepEqual(defaultsOf(source), ["duckduckgo", "startpage"]);
	assert.deepEqual(defaultsOf("no default here"), [], "the instrument says it found nothing rather than inventing a pair");
});

// The merge is where this tool first lied to itself: folding the endpoint reading into the sweep row with a
// plain Object.assign overwrote the sweep's own result count, its milliseconds and its error with the probe's
// zeros, so the table printed `yandex 0` while the sweep had returned five results. The two readings must
// survive the merge next to each other, which is the whole point of pairing them.
test("mergeReadings keeps the sweep's numbers and adds the endpoint's, in either order", () => {
	const swept = [{ engine: "yandex", results: 5, ms: 1131, error: null }];
	const probed = [{ engine: "yandex", results: null, ms: 418, error: null, status: 200, bytes: 11832, blockLines: 0 }];
	const [merged] = mergeReadings(swept, probed);
	assert.equal(merged.results, 5, "the sweep's count survives");
	assert.equal(merged.ms, 1131, "the sweep's time survives");
	assert.equal(merged.status, 200, "the endpoint's status arrives");
	assert.equal(merged.bytes, 11832, "the endpoint's body size arrives");
	assert.equal(signalOf(merged), SIGNAL_WORDS.answered);

	// And the reverse reading: a sweep that raised EmptySweepError against a challenge page.
	const [blocked] = mergeReadings([{ engine: "duckduckgo", results: 0, ms: 1486, error: "EmptySweepError" }], [
		{ engine: "duckduckgo", results: null, ms: 517, error: null, status: 202, bytes: 14231, blockLines: 47, blockText: "anomaly" },
	]);
	assert.equal(blocked.error, "EmptySweepError", "the sweep's error survives");
	assert.equal(blocked.ms, 1486);
	assert.equal(signalOf(blocked), SIGNAL_WORDS.challenge);
	assert.ok(sweepTable([blocked]).includes("EmptySweepError"));
});

// The three runs that measured this change printed two different sets: the 17:39 and 17:42 runs swept the set
// named by --engines, the 17:44 run swept the set declared in settings.json. So the precedence is observed,
// not designed, and it is pinned here because a reader re-running the tool must get the same set the door uses.
test("the set to sweep: the flag wins, then the machine's declaration, then the package's default pair", () => {
	const declared = { engines: ["yandex"], file: "/home/brom/.pi/agent/settings.json", key: "unslothWebTools.engines" };
	assert.deepEqual(resolveSweptSet(new Set(["--engines"]), "mojeek,yandex", declared, ["duckduckgo", "startpage"]), ["mojeek", "yandex"]);
	assert.deepEqual(resolveSweptSet(new Set(), "", declared, ["duckduckgo", "startpage"]), ["yandex"]);
	assert.deepEqual(resolveSweptSet(new Set(), "", { engines: [], file: null, key: null }, ["duckduckgo", "startpage"]), ["duckduckgo", "startpage"]);
});

// A probe that describes a different request than the sweep sends is worse than no probe: the yandex probe
// left out the web=1 and searchid parameters the package sends and reported an endpoint the sweep does not
// use, and the duckduckgo probe used a GET while the package POSTs a form. So the shape of each package
// engine's probe request is pinned against what engines.ts was read to send on 2026-11-17.
test("a package engine's probe sends the request the package sends", () => {
	const ddg = PROBES.find((p) => p.engine === "duckduckgo");
	const ddgRequest = ddg.request("searxng%20instance");
	assert.equal(ddgRequest.url, "https://html.duckduckgo.com/html/");
	assert.match(ddgRequest.body ?? "", /(^|&)q=searxng(%20|\+)instance(&|$)/, "the form carries the query, and URLSearchParams writes a space as a plus: " + ddgRequest.body);
	assert.match(ddgRequest.body ?? "", /(^|&)l=/, "the form carries the region the package passes: " + ddgRequest.body);

	const yandex = PROBES.find((p) => p.engine === "yandex");
	const yandexUrl = yandex.request("searxng%20instance").url;
	assert.match(yandexUrl, /yandex\.com\/search\/site\//);
	assert.match(yandexUrl, /text=searxng%20instance/);
	assert.match(yandexUrl, /web=1/, "the site-search endpoint needs web=1: " + yandexUrl);
	assert.match(yandexUrl, /searchid=\d+/, "the package sends a random searchid: " + yandexUrl);
});

test("a probe row carries no sweep claim at all", () => {
	const row = { engine: "mojeek", results: null, ms: 924, error: null, status: 200, bytes: 5389, blockLines: 3, blockText: "captcha" };
	assert.ok(sweepTable([row]).includes("-"), "the results and sweep-error columns read dash for a probe-only row: " + sweepTable([row]));
	assert.equal(signalOf(row), SIGNAL_WORDS.captcha);

	// A probe that got a healthy page says the page arrived; it cannot say the parser found nothing, since no
	// parser ran. yandex measured 200 / 59068 bytes in the probe and 5 results in the sweep, and the probe row
	// labelled that endpoint empty-page - a claim about a reading it never took.
	const healthy = { engine: "yandex", results: null, ms: 1031, error: null, status: 200, bytes: 59068, blockLines: 0 };
	assert.equal(signalOf(healthy), SIGNAL_WORDS.responds, "a probe row with 2xx and no protest reads as a response, not as an empty page");
	assert.ok(!sweepTable([healthy]).includes("empty-page"), sweepTable([healthy]));
});
