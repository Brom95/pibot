// What a skill costs the prompt is computed here; pi is the one who renders it. This file holds the two
// halves together: pi's own `formatSkillsForPrompt` and `escapeXml`, read out of the installed release and
// run, against the section this script builds from the same fixtures. If pi changes the rendering, the test
// goes red and names the release it stopped matching - instead of this script reporting a number the prompt
// no longer pays.
//
//   node --test tools/measure/prompt-surface.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

import { blockOf, collectSkills, escapeXml, frontmatterOf, listingCost, listingOf } from "./prompt-surface.mjs";

const RELEASES = "/home/brom/.pi/agent/install/releases";
const SKILLS_JS = ["node_modules", "@earendil-works", "pi-coding-agent", "dist", "core", "skills.js"];

/** Installed pi releases, oldest first, the way a person would list them. */
function releaseVersions() {
	let names = [];
	try {
		names = readdirSync(RELEASES);
	} catch {
		return [];
	}
	return names.filter((d) => /^\d+\.\d+\.\d+$/.test(d)).sort((a, b) => {
		const pa = a.split(".").map(Number);
		const pb = b.split(".").map(Number);
		return pa[0] - pb[0] || pa[1] - pb[1] || pa[2] - pb[2];
	});
}

/** The skill renderer of the newest installed pi release, or "" when none ships one. */
function piSkillsSource() {
	const versions = releaseVersions();
	for (let i = versions.length - 1; i >= 0; i--) {
		const p = join(RELEASES, versions[i], ...SKILLS_JS);
		if (existsSync(p)) return readFileSync(p, "utf8");
	}
	return "";
}

/** Slice a whole function out of a source file, counting braces from the keyword to its closing brace. */
function extractFunction(src, signature) {
	const start = src.indexOf(signature);
	if (start === -1) return "";
	let depth = 0;
	let seenOpen = false;
	for (let i = start; i < src.length; i++) {
		if (src[i] === "{") {
			depth++;
			seenOpen = true;
		} else if (src[i] === "}") {
			depth--;
			if (seenOpen && depth === 0) return src.slice(start, i + 1);
		}
	}
	return "";
}

/** Run pi's own renderer and escaper, from the installed release, in this process. */
function piRenderer(t) {
	const src = piSkillsSource();
	if (!src) {
		t.skip(`no installed pi release ships ${SKILLS_JS.join("/")}; looked under ${RELEASES}`);
		return null;
	}
	const escapeSrc = extractFunction(src, "function escapeXml(");
	const renderSrc = extractFunction(src, "function formatSkillsForPrompt(");
	if (!escapeSrc || !renderSrc) {
		t.skip(`the installed pi no longer spells formatSkillsForPrompt / escapeXml the way this test extracts them; check ${SKILLS_JS.join("/")}`);
		return null;
	}
	const made = new Function(`${escapeSrc}\n${renderSrc}\nreturn { formatSkillsForPrompt, escapeXml };`)();
	return { made, version: releaseVersions().slice(-1)[0] };
}

const FIXTURES = [
	{ name: "plain", description: "Answers one kind of question.", filePath: "/machine/skills/plain/SKILL.md" },
	{ name: "hostile", description: 'Says <tag> & "quote" \'apos\' backslash, plus Cyrillic: сжатие контекста.', filePath: "/machine/skills/we&ird/<x>/SKILL.md" },
	{ name: "long-one", description: "d".repeat(400), filePath: "/machine/skills/long/SKILL.md" },
];

test("the section this script costs is the section pi renders", (t) => {
	const pi = piRenderer(t);
	if (!pi) return;
	const theirs = pi.made.formatSkillsForPrompt(FIXTURES.map((f) => ({ ...f, disableModelInvocation: false })), "read");
	assert.equal(listingOf(FIXTURES), theirs, `the rendering drifted from pi ${pi.version}: compare blockOf/listingOf with dist/core/skills.js`);
});

test("the escaper is pi's escaper, on a needle that carries every hostile character", (t) => {
	const pi = piRenderer(t);
	if (!pi) return;
	const probe = `&<>"' mixed сжатие \\ \\d+`;
	assert.equal(escapeXml(probe), pi.made.escapeXml(probe));
});

test("a skill only ever reached by command is hidden and costs nothing", () => {
	const root = mkdtempSync(join(tmpdir(), "surface-skills-"));
	try {
		const agentDir = join(root, "agent");
		const project = join(root, "project");
		mkdirSync(join(agentDir, "skills", "visible"), { recursive: true });
		mkdirSync(join(agentDir, "skills", "command-only"), { recursive: true });
		mkdirSync(join(project, ".pi", "skills", "project-skill"), { recursive: true });
		mkdirSync(join(agentDir, "skills", "no-description"), { recursive: true });

		writeFileSync(join(agentDir, "skills", "visible", "SKILL.md"), "---\nname: visible\ndescription: A visible skill that costs the prompt.\n---\nbody\n");
		writeFileSync(join(agentDir, "skills", "command-only", "SKILL.md"), "---\nname: command-only\ndescription: Reached only by its command.\ndisable-model-invocation: true\n---\nbody\n");
		writeFileSync(join(project, ".pi", "skills", "project-skill", "SKILL.md"), "---\ndescription: >\n  A folded description that spans\n  two lines of frontmatter.\n---\nbody\n");
		writeFileSync(join(agentDir, "skills", "no-description", "SKILL.md"), "---\nname: no-description\n---\nbody\n");

		const { listed, hidden } = collectSkills(project, agentDir);
		assert.deepEqual(
			listed.map((s) => s.name).sort(),
			["project-skill", "visible"],
			`the listed skills: ${listed.map((s) => s.name)}`,
		);
		assert.deepEqual(hidden.map((s) => s.name), ["command-only"], "the hidden one is reported beside the listed ones, never counted as free by accident");
		assert.match(listed.find((s) => s.name === "project-skill").description, /folded description that spans two lines/, "a folded scalar is read the way pi's YAML parser reads it");
		assert.ok(!listed.some((s) => s.name === "no-description"), "a declared skill without a description is not loaded at all");
	} finally {
		rmSync(root, { recursive: true, force: true });
	}
});

test("the cost splits into the entries and the wrapper they travel in", () => {
	const cost = listingCost(FIXTURES);
	const joined = FIXTURES.map((f) => blockOf(f.name, f.description, f.filePath)).join("\n");
	assert.equal(cost.entries, Buffer.byteLength(joined, "utf8"));
	assert.equal(cost.total, Buffer.byteLength(listingOf(FIXTURES), "utf8"));
	assert.ok(cost.total > cost.entries, "the section carries a wrapper around the entries, and the wrapper is counted");
});

test("frontmatter keys are read with their continuation lines", () => {
	const fm = frontmatterOf("---\nname: x\ndescription: one line\nlicense: MIT\nmetadata:\n  author: brom\n---\nbody");
	assert.equal(fm.name, "x");
	assert.equal(fm.description, "one line");
	assert.equal(fm.metadata, "author: brom");
	assert.deepEqual(frontmatterOf("no frontmatter here"), {});
});
