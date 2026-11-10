// artifact-hints-core.js - which reminder an OpenSpec artifact earns, and which one it never earns twice.
//
// The rules themselves live in the skill this repository installs (tools/agent-skills/
// openspec-artifact-writing/, installed under <pi dir>/skills/), and this file carries the pointer to it
// plus the one sentence that says which part of it the file at hand needs. That split is the point: a rule
// written in two places drifts, and the copy an agent reads off a tool result is the copy nobody maintains.
// The reminder line therefore stays short on purpose, and a test keeps it short.
//
// Why a reminder at all. The shape of an artifact is a contract - an archived delta grows into the main
// spec, a task row is what the next session finishes from - and the shape is easiest to get wrong exactly
// where writing it is cheap: a Verify line that cannot fail, a MODIFIED requirement that dropped a
// scenario, a requirement named after a mechanism nobody says out loud. A skill is read once and forgotten;
// one line attached to the file being written is read while it is being written.
//
// Pure: no fs, no clock, no process.env. The caller passes the path and the set of what has already been
// said, so the test drives the whole table without a pi, a run or a filesystem.

"use strict";

const path = require("node:path");

const SKILL_NAME = "openspec-artifact-writing";

// Only these three tools carry a path, and only the result of these is worth a line.
const WATCHED_TOOLS = ["read", "write", "edit"];

// openspec/changes/<change>/<what is inside it>, anchored at the end of the path so the file the agent is
// holding is named, not a same-named tree a vendor directory might carry. The change is the segment after
// "changes/" and the rest is the artifact inside it - a row file at its root, a specs delta one level deeper.
const CHANGE_FILE_RE = /(?:^|\/)openspec\/changes\/([^/]+)\/(.+)$/;

// design.md is deliberately absent: the validator checks no contract of its own on it, and a reminder per
// file would spend its welcome on the one artifact that is free-form by choice.
const GROUPS = {
	"tasks.md": "tasks",
	"proposal.md": "proposal",
};

const GROUPS_ORDER = ["tasks", "proposal", "spec"];

// One sentence and the path of the skill. Longer is a second copy of the rules by another means.
const REMINDERS = {
	tasks: function (skill) {
		return (
			"A task row needs a Verify line naming what FAILS when the requirement does not hold, and a " +
			"closed row keeps the number that line asked for. The whole rule, with examples: " +
			path.join(skill, "SKILL.md") +
			" [artifact-hints]"
		);
	},
	proposal: function (skill) {
		return (
			"proposal.md holds Why / What Changes / Capabilities / Impact, and every capability named there " +
			"is a directory under openspec/specs/. The whole rule, with examples: " +
			path.join(skill, "SKILL.md") +
			" [artifact-hints]"
		);
	},
	spec: function (skill) {
		return (
			"A MODIFIED requirement copies the whole requirement out of openspec/specs/ - heading, body and " +
			"every scenario - and a requirement is named by what changes, not by the mechanism. The whole " +
			"rule, with examples: " + path.join(skill, "SKILL.md") +
			" [artifact-hints]"
		);
	},
};

// A cap, not a leak: a session touches a handful of changes, so the cap only bites in a run that walked the
// whole archive, and there forgetting the oldest keys costs nothing.
const MAX_SEEN = 200;

function normalize(p) {
	return String(p === undefined || p === null ? "" : p).replace(/\\/g, "/");
}

/** Where the skill lives once installed. configDir is pi's own directory (~/.pi/agent, or $PI_CONFIG_DIR). */
function skillDir(configDir) {
	const root = configDir && String(configDir).trim() !== ""
		? String(configDir)
		: path.join(require("node:os").homedir(), ".pi", "agent");
	return path.join(root, "skills", SKILL_NAME);
}

/** { change, file, group } for a file that can earn a reminder, null for anything else. */
function classify(artifactPath) {
	const hit = CHANGE_FILE_RE.exec(normalize(artifactPath));
	if (!hit) return null;
	const change = hit[1];
	const inside = hit[2];
	if (change === "archive") return null;
	const file = inside.split("/").pop();
	if (!file.endsWith(".md")) return null;
	if (file === "design.md") return null;
	// A row file or a proposal sits at the change's root; a delta is inside specs/<capability>/, and any
	// other nested markdown of a change is read as a delta rather than as nothing.
	const group = GROUPS[file] || (inside.indexOf("/") >= 0 ? "spec" : null);
	if (!group) return null;
	return { change: change, file: inside, group: group };
}

/** The line for a group, or "" for a group with no rule to earn. */
function reminderFor(group, configDir) {
	const build = REMINDERS[group];
	return build ? build(skillDir(configDir)) : "";
}

/**
 * The whole decision: does this tool result earn a line, and which one.
 * `seen` is the caller's Set of keys already said in this process - one change earns each rule once.
 */
function decide(input) {
	const args = input || {};
	if (!WATCHED_TOOLS.includes(args.toolName)) return null;
	if (args.isError) return null;
	const hit = classify(args.path);
	if (!hit) return null;
	const message = reminderFor(hit.group, args.configDir);
	if (message === "") return null;
	const key = `${hit.change}\u001f${hit.group}`;
	if (args.seen && typeof args.seen.has === "function" && args.seen.has(key)) return null;
	return { key: key, group: hit.group, change: hit.change, message: message };
}

/** Forget the oldest keys once the set outgrows its cap; returns how many were dropped. */
function prune(seen) {
	if (!seen || typeof seen.values !== "function" || typeof seen.delete !== "function") return 0;
	const over = seen.size - MAX_SEEN;
	if (over <= 0) return 0;
	let dropped = 0;
	for (const key of seen.values()) {
		if (dropped >= over) break;
		seen.delete(key);
		dropped++;
	}
	return dropped;
}

module.exports = {
	SKILL_NAME: SKILL_NAME,
	WATCHED_TOOLS: WATCHED_TOOLS,
	GROUPS_ORDER: GROUPS_ORDER,
	MAX_SEEN: MAX_SEEN,
	skillDir: skillDir,
	classify: classify,
	reminderFor: reminderFor,
	decide: decide,
	prune: prune,
};
