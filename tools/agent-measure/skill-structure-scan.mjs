#!/usr/bin/env node
// The standing measure over the machine's own skills (spec agent-tool-review, requirement "A machine skill
// states its three parts"). One row per skill, in the shape a skill edit must quote on both sides:
//   <name> chars=<n> longSentences=<n> activation=<yes|no> procedure=<yes|no> end=<yes|no>
// Exit is non-zero when a skill is missing a part, and the missing parts are named on stderr.
//
//   node tools/agent-measure/skill-structure-scan.mjs
//   node tools/agent-measure/skill-structure-scan.mjs --skills-dir=tools/agent-skills
//
// The three parts come from Skill-Pro (arXiv 2602.01869v2): activation condition, execution procedure,
// termination condition. The 140-character long-sentence rule is the one
// tools/agent-extensions/tool-surface-budget.test.mjs measures the declared surface with, so the two measures
// agree on what a long sentence is.

import { existsSync, readFileSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";

const SENTENCE_MAX_CHARS = 140;
const DEFAULT_SKILLS_DIR = "/home/brom/.pi/agent/skills";

function skillsDir(argv) {
  const flag = argv.find((arg) => arg.startsWith("--skills-dir="));
  return flag ? flag.slice("--skills-dir=".length) : DEFAULT_SKILLS_DIR;
}

function headings(body) {
  return body
    .split("\n")
    .map((line) => line.match(/^#{1,6} (.+)$/))
    .filter(Boolean)
    .map((match) => match[1].trim());
}

function frontMatter(text) {
  const lines = text.split("\n");
  if (lines[0].trim() !== "---") return { body: text, fields: {} };
  const end = lines.findIndex((line, index) => index > 0 && line.trim() === "---");
  if (end === -1) return { body: text, fields: {} };
  const fields = {};
  let key = "";
  for (const line of lines.slice(1, end)) {
    const match = line.match(/^([A-Za-z][A-Za-z0-9_-]*):\s*(.*)$/);
    if (match) {
      key = match[1].toLowerCase();
      // A folded YAML value (description: >-) continues on the indented lines that follow.
      fields[key] = match[2].replace(/^[|>][-+]?\s*/, "").trim();
      continue;
    }
    if (key && /^\s{2,}\S/.test(line)) fields[key] = (fields[key] + " " + line.trim()).trim();
  }
  return { body: lines.slice(end + 1).join("\n"), fields };
}

// Long sentences are counted the way the surface-budget test counts them: split on terminal punctuation, then
// count the pieces longer than the limit.
function longSentences(text) {
  const sentences = text
    .replace(/\s+/g, " ")
    .split(/(?<=[.!?]) /)
    .map((sentence) => sentence.trim())
    .filter(Boolean);
  return sentences.filter((sentence) => sentence.length > SENTENCE_MAX_CHARS).length;
}

function hasActivation(fields) {
  const description = fields.description || "";
  return description.length > 0 && /use when|use to|when|before|after|while|whenever/i.test(description);
}

function hasProcedure(body) {
  return headings(body).length > 0 || Boolean(body.match(/^\s*\d+\.\s+\S/m));
}

// The end is a heading about the skill's own stopping. A heading about finishing a task ("When the change is
// finished") is not it.
function hasEnd(body) {
  return headings(body).some((head) => /where this skill ends|where it ends|when this skill stops|ends when|stops when|termination/i.test(head));
}

function readSkills(dir) {
  const skills = [];
  for (const entry of readdirSync(dir).sort()) {
    const path = join(dir, entry);
    if (!statSync(path).isDirectory()) continue;
    const file = join(path, "SKILL.md");
    if (!existsSync(file)) continue;
    const text = readFileSync(file, "utf8");
    const parsed = frontMatter(text);
    skills.push({
      activation: hasActivation(parsed.fields),
      chars: text.length,
      description: parsed.fields.description || "",
      end: hasEnd(parsed.body),
      longSentences: longSentences(parsed.body),
      name: parsed.fields.name || entry,
      procedure: hasProcedure(parsed.body),
    });
  }
  return skills;
}

function main() {
  const dir = skillsDir(process.argv.slice(2));
  if (!existsSync(dir)) {
    process.stderr.write("no skills directory at " + dir + "\n");
    process.exitCode = 2;
    return;
  }
  const skills = readSkills(dir);
  process.stdout.write("skills from " + dir + "\n");
  const missing = [];
  for (const skill of skills) {
    process.stdout.write([
      skill.name,
      "chars=" + skill.chars,
      "longSentences=" + skill.longSentences,
      "activation=" + (skill.activation ? "yes" : "no"),
      "procedure=" + (skill.procedure ? "yes" : "no"),
      "end=" + (skill.end ? "yes" : "no"),
    ].join(" ") + "\n");
    for (const part of ["activation", "procedure", "end"]) {
      if (!skill[part]) missing.push(skill.name + " " + part);
    }
  }
  process.stdout.write("skills measured: " + skills.length + ", parts missing: " + missing.length + "\n");
  if (missing.length > 0) {
    process.stderr.write("missing parts: " + missing.join(", ") + "\n");
    process.exitCode = 1;
  }
}

main();
