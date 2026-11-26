// Row 3.1 of agent-tool-surface-rework: the installed agent surface has to say where its own files come from.
//
// A session working in some other project can hit a defect in the extension, a skill or the rules file installed on
// this machine, and it has no door that writes rows back into this repository. Without an answer naming the source
// checkout, the fix is found in the installed copy and dies there; with one, the session records the source path in
// its own row notes and the fix reaches the tree it belongs to. That was measured on 2026-11-17: two defects were
// fixed in the installed copy while the row that found them carried no source path at all.
//
// The map belongs to the installers: tools/agent-extensions/install.sh and tools/agent-skills/install.sh each keep a
// `.pibot-installed` record of `installedPath<TAB>sha256<TAB>sourcePath`, and tools/agent-environment/agent-env.sh
// keeps the same shape for the rules file it copies. The door below only reads those records out; it invents no path,
// and when the checkout the records name is not on the machine it says absent.
//
//   bun test tools/agent-extensions/surface-provenance.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, rmSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { agentSurfaceRecordSources, buildTools, makeDeps, readManagedPiInstall } from "./workbench.ts";

const HERE = import.meta.dirname;
const REPO = join(HERE, "..", "..");
const ENV_SH = join(REPO, "tools/agent-environment/agent-env.sh");

const sha = (text) => createHash("sha256").update(text).digest("hex");

function put(root, rel, bytes) {
	const at = join(root, rel);
	mkdirSync(join(at, ".."), { recursive: true });
	writeFileSync(at, bytes);
	return at;
}

// A fixture machine: a source checkout, an installed tree, and the installers' records joining them. The four states
// the answer has to tell apart are all present: one file matching its source, one hand-edited after install, one the
// record names but the disk does not hold, and one whose source has left the checkout.
function fixture() {
	const src = mkdtempSync(join(tmpdir(), "provenance-src-"));
	const inst = mkdtempSync(join(tmpdir(), "provenance-inst-"));
	put(src, "tools/agent-extensions/workbench.ts", "SOURCE WORKBENCH\n");
	put(src, "vendor/legacy-rules/AGENTS.md", "SOURCE RULES\n");
	put(src, "tools/agent-skills/keep/SKILL.md", "SOURCE SKILL\n");

	put(inst, "extensions/workbench/index.ts", "SOURCE WORKBENCH\n");
	put(inst, "skills/keep/SKILL.md", "HAND EDITED AFTER INSTALL\n");
	// inst/AGENTS.md: the record names it, the disk does not hold it, and the source is still in the checkout.
	// inst/extensions/git-history/index.ts: neither the disk nor the checkout holds it any more - a line of history,
	// and saying only "not installed" would send a reader to install something the source tree cannot build.
	put(inst, "skills/dropped/SKILL.md", "ORPHAN STILL ON DISK\n");
	// A file the installer generates rather than copies, and a second one somebody edited by hand afterwards:
	// no checkout file stands behind either, and the record line carries the digest of the bytes the installer left
	// (rows 2.1 and 2.2 of a-generated-file-is-not-a-difference).
	put(src, "tools/agent-extensions/install.sh", "#!/usr/bin/env bash\nINSTALLER\n");
	put(inst, "legacy/package.unmarked.json", "GENERATED, UNMARKED\n");
	put(inst, "package.json", "GENERATED MANIFEST\n");
	put(inst, "package.touched.json", "GENERATED MANIFEST, THEN EDITED BY HAND\n");

	const records = [
		{
			surface: "extension files",
			path: put(inst, "extensions/.pibot-installed", [
				`${join(inst, "extensions/workbench/index.ts")}\t${sha("SOURCE WORKBENCH\n")}\t${join(src, "tools/agent-extensions/workbench.ts")}`,
				`${join(inst, "skills/dropped/SKILL.md")}\t${sha("ORPHAN STILL ON DISK\n")}\t${join(src, "tools/agent-skills/dropped/SKILL.md")}`,
				`${join(inst, "extensions/git-history/index.ts")}\t${sha("GONE BOTH SIDES\n")}\t${join(src, "tools/agent-extensions/git-history.ts")}`,
				`${join(inst, "package.json")}\t${sha("GENERATED MANIFEST\n")}\t${join(src, "tools/agent-extensions/install.sh")}\tgenerated`,
				`${join(inst, "package.touched.json")}\t${sha("GENERATED MANIFEST\n")}\t${join(src, "tools/agent-extensions/install.sh")}\tgenerated`,
			].join("\n") + "\n"),
		},
		{
			surface: "skills",
			// The digest is of the bytes the installer left, exactly as install.sh records them for a copy: the copy has
			// been hand-edited since, so its bytes still match the record while its source has moved on - a real drift.
			path: put(inst, "skills/.pibot-installed", `${join(inst, "skills/keep/SKILL.md")}\t${sha("HAND EDITED AFTER INSTALL\n")}\t${join(src, "tools/agent-skills/keep/SKILL.md")}\n`),
		},
		{
			// A record written before installers marked the files they generate: the line names the installer's own
			// script as the source, and the bytes on disk are still the digest the record carries for them.
			surface: "legacy extension files",
			path: put(inst, "legacy/.pibot-installed", `${join(inst, "legacy/package.unmarked.json")}\t${sha("GENERATED, UNMARKED\n")}\t${join(src, "tools/agent-extensions/install.sh")}\n`),
		},
		{
			surface: "rules file",
			path: put(inst, ".pibot-installed", `${join(inst, "AGENTS.md")}\t${sha("SOURCE RULES\n")}\t${join(src, "vendor/legacy-rules/AGENTS.md")}\n`),
		},
	];
	return { src, inst, records };
}

// Row 3.2 of agent-surface-travels-as-one-declared-package: the door reads the installers' own records, so the
// answer follows where the installer writes. A package's record stands beside its manifest, and the record of the
// layout before the package stays readable while a machine is being upgraded - a door that reads only one of the
// two answers a half-upgraded machine as if it were either.
test("the door reads the record beside the package, and the one beside the layout it replaced", () => {
	const sources = agentSurfaceRecordSources({ PI_CONFIG_DIR: "/fixture/agent", HOME: "/fixture/home" });
	const paths = sources.map((s) => s.path);
	assert.ok(paths.includes(join("/fixture/agent", "packages", "pibot-agent", ".pibot-installed")), "the package record is read: " + paths.join(" | "));
	assert.ok(paths.includes(join("/fixture/agent", "extensions", ".pibot-installed")), "the record of the layout before the package is still read: " + paths.join(" | "));
	const packageEntry = sources.find((s) => s.path.endsWith("packages/pibot-agent/.pibot-installed"));
	assert.equal(packageEntry.surface, "extension files", "the package record answers for the extension surface: " + JSON.stringify(packageEntry));
});

async function answer(records) {
	const tools = buildTools(makeDeps({ surfaceRecords: () => records }));
	const door = tools.find((t) => t.name === "agent_surface");
	assert.ok(door, "no agent_surface door: the installed surface cannot say where its files come from");
	const res = await door.execute("p1", {});
	// The shape pi renders, not the shape the door hand-built. Measured 2026-11-18 in a session of another project:
	// `tools.agent_surface({})` came back a string of length 0, because the content item was typed "string" and pi
	// renders items typed "text". A test that only read `.text` of each item could not see that.
	assert.equal(res.content[0].type, "text", `pi renders content items of type "text"; this door returns type "${res.content[0].type}", which answers live as an empty message`);
	assert.ok(res.content[0].text.length > 40, `the answer is a message of ${res.content[0].text.length} characters`);
	return { body: res.content.map((c) => c.text).join(""), door: door, res: res };
}

// A session that has to read the harness's own code - its tool surface, its docs, the source of a surprise in
// an answer - reaches it today only by writing the path from memory. Measured 2026-11-17: two `cd` attempts at
// the same path in one run, both wrong, the real one differing by one directory. So the answer names a path it
// read, or says it could not read one; it never prints a remembered path.
test("the surface names the harness installation it read, and never a path it guessed (2.1)", async () => {
	const f = fixture();
	const real = readManagedPiInstall();
	if (!real) {
		// The honest half, stated where it can be seen rather than assumed: on a machine that does not export the
		// managed install root, no path may appear.
		const blind = await answerWith(makeDeps({ surfaceRecords: () => f.records, harnessInstall: () => null }));
		assert.match(blind.body, /the harness that runs this session: not located/, `a machine that cannot be read must say so:\n${blind.body}`);
		return;
	}
	assert.match(real.packageDir, /^\//, `a package directory, not a bare name: ${real.packageDir}`);
	const found = await answer(f.records);
	assert.match(found.body, /the harness that runs this session/, `no such line in the answer:\n${found.body}`);
	assert.ok(found.body.includes(real.packageDir), `the answer never names the harness path it read:\n${found.body}`);
	assert.ok(found.body.includes(real.versionFile), `and it names where the version came from:\n${found.body}`);

	const blind = await answerWith(makeDeps({ surfaceRecords: () => f.records, harnessInstall: () => null }));
	assert.match(blind.body, /the harness that runs this session: not located/, `a machine that cannot be read must say so:\n${blind.body}`);
	assert.ok(!blind.body.includes(real.packageDir), `and it must not print the path it did not read:\n${blind.body}`);
});

async function answerWith(deps) {
	const tools = buildTools(deps);
	const door = tools.find((t) => t.name === "agent_surface");
	const res = await door.execute("p2", {});
	return { body: res.content.map((c) => c.text).join("") };
}

test("the surface names the checkout it was installed from and each surface's own map", async () => {
	const f = fixture();
	try {
		const { body } = await answer(f.records);
		assert.ok(body.includes(f.src), `the answer never names the source checkout: ${body}`);
		for (const surface of ["extension files", "skills", "rules file"]) {
			assert.ok(body.includes(surface), `the answer leaves out a surface: ${surface}\n${body}`);
		}
		// The four states, each named by a line that carries both paths.
		assert.match(body, /^.*same: .*extensions\/workbench\/index\.ts <- .*tools\/agent-extensions\/workbench\.ts$/m, `one file matching its source:\n${body}`);
		assert.match(body, /^.*differs: .*skills\/keep\/SKILL\.md <- .*tools\/agent-skills\/keep\/SKILL\.md$/m, `one file edited after it was installed:\n${body}`);
		assert.match(body, /^.*not installed: .*AGENTS\.md <- .*vendor\/legacy-rules\/AGENTS\.md$/m, `a record whose destination is not on disk:\n${body}`);
		assert.match(body, /^.*source gone: .*skills\/dropped\/SKILL\.md <- .*tools\/agent-skills\/dropped\/SKILL\.md$/m, `a record whose source left the checkout:\n${body}`);
		// Measured live in another project on 2026-11-18: 18 of 23 extension lines and 7 of 13 skill lines named files
		// neither the disk nor the checkout holds - history left in the record by an earlier install. Marked only
		// "not installed", the answer sent a reader to install what the source tree can no longer build.
		assert.match(body, /^.*not installed \(no source in this checkout\): .*extensions\/git-history\/index\.ts <- .*tools\/agent-extensions\/git-history\.ts$/m, `a line the disk does not hold and the checkout cannot supply:\n${body}`);
		assert.match(body, /not installed 1 \(of which no source in this checkout 1\)/, `the counted line hides how many of the missing files the checkout cannot rebuild:\n${body}`);
	} finally {
		rmSync(f.src, { recursive: true, force: true });
		rmSync(f.inst, { recursive: true, force: true });
	}
});

test("the counts per surface are counted from the records, so a drift is one number away", async () => {
	const f = fixture();
	try {
		const { body } = await answer(f.records);
		const line = body.split("\n").find((l) => l.startsWith("skills:"));
		assert.ok(line, `no counted line for the skills surface:\n${body}`);
		assert.ok(/1 line/.test(line) && /differs 1/.test(line), `the skills line counts wrong: ${line}`);
		const rules = body.split("\n").find((l) => l.startsWith("rules file:"));
		assert.ok(rules && /not installed 1/.test(rules), `the rules line counts wrong: ${rules}`);
		assert.match(body, /source checkout: .*present/, `the answer never says whether the checkout is on the machine:\n${body}`);
	} finally {
		rmSync(f.src, { recursive: true, force: true });
		rmSync(f.inst, { recursive: true, force: true });
	}
});

test("when the checkout is not on this machine the answer says absent and names the path it looked for", async () => {
	// A machine that cloned the repository elsewhere, or a checkout since removed: the records still name the old
	// path. An invented path would send a session to edit the wrong tree, so the answer must refuse instead.
	const inst = mkdtempSync(join(tmpdir(), "provenance-inst-"));
	const gone = "/nonexistent-checkout-of-this-machine/vendor/legacy-rules/AGENTS.md";
	const records = [{ surface: "rules file", path: put(inst, ".pibot-installed", `${join(inst, "AGENTS.md")}\t0000\t${gone}\n`) }];
	try {
		const { body } = await answer(records);
		assert.match(body, /source checkout: \/nonexistent-checkout-of-this-machine[^\n]*\(absent/, `the answer did not refuse a checkout that is not there:\n${body}`);
		assert.ok(body.includes(gone), `the absent answer still has to name the path the records carry:\n${body}`);
	} finally {
		rmSync(inst, { recursive: true, force: true });
	}
});

test("a machine with no installer record says so instead of answering an empty map", async () => {
	const inst = mkdtempSync(join(tmpdir(), "provenance-empty-"));
	const records = [{ surface: "extension files", path: join(inst, "extensions/.pibot-installed") }];
	try {
		const { body } = await answer(records);
		assert.match(body, /no installer record/, `an empty record reads as an empty map, not as an absence of records:\n${body}`);
	} finally {
		rmSync(inst, { recursive: true, force: true });
	}
});

test("the door is registered deferred: it costs nothing until a session asks where its files came from", () => {
	const tools = buildTools(makeDeps({ surfaceRecords: () => [] }));
	const door = tools.find((t) => t.name === "agent_surface");
	assert.ok(door, "no agent_surface door");
	assert.equal(door.exposure, "deferred", `a door asked once a machine's life should not be declared to every request: ${door.exposure}`);
});

// Row 2.1 of the-machine-rules-come-from-the-extension: this layer installs no copy of the machine's rules, so it
// has no provenance to claim for one. The map keeps its rule - it names only what an installer wrote - and a record
// written by this layer says nothing about a rules file. On a machine installed before the row, the old line stays
// where it was written until the installed copy is taken away, and the map says so honestly: not installed, then
// source gone. What this test reads is that a fresh install of the layer writes no such line and names no such file.
test("agent-env.sh claims no provenance for a file it no longer installs", () => {
	const home = mkdtempSync(join(tmpdir(), "provenance-env-"));
	const dir = join(home, "agent");
	mkdirSync(dir, { recursive: true });
	writeFileSync(join(dir, "settings.json"), "{}\n");
	// The same stubs installer.test.mjs keeps: a pi that declares nothing, a Go toolchain that builds nothing, and a
	// language server this fixture machine already built off every path. Without them the run reaches the real pi and
	// the real module cache to answer a question about one line of a record.
	const bin = join(home, "bin");
	mkdirSync(bin, { recursive: true });
	for (const name of ["pi", "go"]) {
		writeFileSync(join(bin, name), "#!/bin/sh\nexit 0\n");
		mkdirSync(join(home, "go/bin"), { recursive: true });
		writeFileSync(join(home, "go/bin/gopls"), "#!/bin/sh\necho 'gopls version: fixture machine'\n");
		chmodSync(join(home, "go/bin/gopls"), 0o755);
		chmodSync(join(bin, name), 0o755);
	}
	const res = spawnSync("bash", [ENV_SH, "install", "--agent-dir", dir, "--repo-dir", REPO], {
		encoding: "utf8",
		env: { ...process.env, HOME: home, PI_CODING_AGENT_DIR: dir, PATH: `${bin}:/usr/bin:/bin` },
	});
	try {
		assert.doesNotMatch(res.stdout + res.stderr, /AGENTS\.md/, `a run of this layer named a rules copy: ${res.stdout}${res.stderr}`);
		let record = "";
		try { record = readFileSync(join(dir, ".pibot-installed"), "utf8"); } catch { record = ""; }
		const aimed = record.split("\n").filter((l) => l.split("\t")[0].endsWith("/AGENTS.md"));
		assert.equal(aimed.length, 0, `the record names a rules copy this layer does not write:\n${record}`);
		assert.equal(res.status, 0, `a fixture machine that cannot build gopls is reported, not a crash: ${res.stderr}`);
	} finally {
		rmSync(home, { recursive: true, force: true });
	}
});

// Row 1.2 of skills-carry-their-end-and-a-measured-edit-gate. The map answer classifies every recorded line
// (same / differs / not installed) and the fixture above relies on that; the answer a session actually reads
// when it asks "what does this machine have installed" printed the extension-file check and the tool counts, and
// said nothing about skills. Measured 2026-11-25 with the live door: agent_surface action=map surface=skills
// answered "skills: 13 lines, same 2, differs 4, not installed 7" for four skills a session had edited in the
// repository without reinstalling - and agent_surface action=installed answered with no line about skills at all,
// which is how a drifted skill travels as if it were the repository's.
test("the installed answer names a skill whose copy differs from its source, with both paths", async () => {
	const f = fixture();
	const deps = makeDeps({
		harnessBinary: () => "",
		installedSurfaceDrift: () => ({
			absent: 0,
			differs: [{ installed: join(f.inst, "skills/keep/SKILL.md"), source: join(f.src, "tools/agent-skills/keep/SKILL.md") }],
			matches: 0,
			problem: null,
		}),
		readPackageDeclarations: () => ({ entries: ["packages/pibot-agent"], problem: null, source: "/fixture/settings.json" }),
		runInstallerCheck: () => ({ command: "fixture check", line: "fixture check: nothing to report", problem: null }),
		surfaceRecords: () => f.records,
	});
	const tools = buildTools(deps);
	const door = tools.find((t) => t.name === "agent_surface");
	assert.ok(door, "no agent_surface door to ask");
	const res = await door.execute("p-installed", { action: "installed" });
	const body = res.content.map((c) => c.text).join("");
	assert.match(body, /installed skills compared with their sources: [0-9]+ match, [0-9]+ differ/, "the installed answer says nothing about skills: " + body);
	assert.ok(body.includes(join(f.inst, "skills/keep/SKILL.md")), "the installed path of the hand-edited skill is not named: " + body);
	assert.ok(body.includes(join(f.src, "tools/agent-skills/keep/SKILL.md")), "and neither is the source it should match: " + body);
});

// Rows 2.1 to 2.3 of a-generated-file-is-not-a-difference: the map is what a session reads to decide whether a
// file of the installed surface is its own to fix, and a file the installer generates has no checkout counterpart
// to compare against. Measured live on 2026-11-26, minutes after an install that said "8 same, 0 differ": the map
// read "same 7, differs 1" and named the package manifest as differing against install.sh - a difference no one
// can act on. Red first, all three cases meet the door exactly as a session does and read that answer.
test("the map answers a generated line as generated and keeps it out of the difference count", async () => {
	const f = fixture();
	try {
		const lines = (await answer(f.records)).body.split("\n");
		const head = lines.find((l) => l.startsWith("extension files:"));
		assert.ok(head.includes("generated 1"), "the count line says nothing about generated lines: " + head);
		assert.ok(head.includes("differs 0"), "a generated line is still counted as a difference: " + head);
		const clean = lines.filter((l) => l.trim().startsWith("generated: "));
		assert.equal(clean.length, 1, "nothing in the list is answered as generated: " + lines.join(" | "));
		assert.ok(!lines.some((l) => l.includes("differs: ") && l.includes("package.json")), "the generated manifest is named as a difference: " + lines.join(" | "));
	} finally {
		rmSync(f.src, { recursive: true, force: true });
		rmSync(f.inst, { recursive: true, force: true });
	}
});

test("a generated file whose bytes are no longer the recorded ones is named as edited after install", async () => {
	const f = fixture();
	try {
		const lines = (await answer(f.records)).body.split("\n");
		const head = lines.find((l) => l.startsWith("extension files:"));
		assert.ok(head.includes("edited after install 1"), "the counts carry no name for a generated file that moved: " + head);
		const moved = lines.filter((l) => l.includes("generated, edited after install: "));
		assert.equal(moved.length, 1, "the hand-edited generated file is not named under that name: " + lines.join(" | "));
		assert.ok(moved[0].includes("package.touched.json"), "the line named is not the file that moved: " + moved[0]);
	} finally {
		rmSync(f.src, { recursive: true, force: true });
		rmSync(f.inst, { recursive: true, force: true });
	}
});

test("a record line with no marker keeps its comparison and says it carries no marker", async () => {
	const f = fixture();
	try {
		const lines = (await answer(f.records)).body.split("\n");
		// The answer may say that a line carries no marker; it may not claim, from the digest alone, that the line
		// was generated. Measured live on 2026-11-26, a first version of this rule called a stale installed copy
		// (index.ts, whose source had moved on since the install) a generated file, because install.sh records the
		// digest of the bytes it left for copied files as well.
		const at = lines.findIndex((l) => l.startsWith("legacy extension files:"));
		const block = at >= 0 ? lines.slice(at + 1, at + 4) : [];
		const note = block.find((l) => l.includes("no generated marker"));
		assert.ok(note, "a record line with no marker is answered as if the map knew what the installer that wrote it knew: " + lines.join(" | "));
		assert.ok(/1 record line carries no generated marker/.test(note), "the answer does not say how many lines are of that shape: " + note);
		assert.ok(note.includes("re-run of the installer"), "and it does not name the act that makes the line honest: " + note);
		assert.ok(!note.includes("its bytes are still the digest"), "the answer infers generatedness from the digest of a copy: " + note);
		assert.ok(lines.some((l) => l.trim().startsWith("differs: ") && l.includes("skills/keep/SKILL.md")), "a copy whose source has moved on since the install is no longer named a difference: " + lines.join(" | "));
		assert.ok(lines.some((l) => l.trim().startsWith("source gone: ")), "the statuses an unmarked line already had lost their words: " + lines.join(" | "));
	} finally {
		rmSync(f.src, { recursive: true, force: true });
		rmSync(f.inst, { recursive: true, force: true });
	}
});
