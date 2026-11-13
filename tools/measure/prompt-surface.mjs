// What the fixed part of the prompt costs, piece by piece, on this machine.
//
// Three things are measured, and they are not the same kind of thing, so they are not mixed:
//
//   * skills  - the list of skills the model may pick by itself. pi builds it one XML block per skill in
//               `formatSkillsForPrompt` in core/skills.js; the escaper in the same file decides what a
//               description with an angle bracket costs. Both are reproduced here and pinned by
//               prompt-surface.test.mjs, which runs pi's own functions against the same needle.
//   * tools   - the declarations of the tools themselves, read out of a live session's `toolsAdded` records,
//               because the exact serialization belongs to pi and to the model, and this must not be a guess.
//   * context - the prose files the operator wrote, each with its own size and location.
//
// The prompt pi sent is also split into its own sections, read from the section map a live session records
// beside the text it sent, and into what repeats against what varies per request (the rule that decides that
// is `dynamicSection` below), so a person can see which part a change moves.
//
// It writes only where it is told to (see --json). Re-run any time:
//   node tools/measure/prompt-surface.mjs                      # the report, on the terminal
//   node tools/measure/prompt-surface.mjs --json               # also writes docs/research/prompt-surface.json
//   node tools/measure/prompt-surface.mjs --json=/tmp/x.json   # writes there instead
//   node tools/measure/prompt-surface.mjs --cwd=DIR            # another project's skill locations
//   node tools/measure/prompt-surface.mjs --no-session         # skip the live-session reading

import { existsSync, readFileSync, readdirSync, statSync, writeFileSync, mkdirSync } from "node:fs";
import { homedir } from "node:os";
import { dirname, join } from "node:path";

/** A report is printed, not returned; stdout is written directly so the report itself is the product. */
function say(text) {
	process.stdout.write(`${text}\n`);
}

function bytesOf(s) {
	return Buffer.byteLength(s, "utf8");
}

const fileBytes = (p) => (existsSync(p) ? Buffer.byteLength(readFileSync(p)) : -1);
const fileLines = (p) => (existsSync(p) ? readFileSync(p, "utf8").split("\n").length : -1);

export const AGENT_DIR = process.env.PI_CODING_AGENT_DIR || join(homedir(), ".pi/agent");
export const RELEASES_ROOT = join(AGENT_DIR, "install", "releases");

// The window the model was served with, as the running pi was configured at the time of the first run. It is
// a configured number, not a fact of nature: a share of the prompt is only meaningful next to it, so it is
// stamped into every report it computed and nothing reads it as a constant of this file.
export const CONTEXT_LIMIT_TOKENS = 128_000;

/** The newest installed pi release, which is the one whose renderer a report was measured against. */
export function piVersion() {
	let names = [];
	try {
		names = readdirSync(RELEASES_ROOT);
	} catch {
		return "";
	}
	return names.filter((d) => /^\d+\.\d+\.\d+$/.test(d)).sort((a, b) => {
		const pa = a.split(".").map(Number);
		const pb = b.split(".").map(Number);
		return pa[0] - pb[0] || pa[1] - pb[1] || pa[2] - pb[2];
	}).slice(-1)[0] || "";
}

/**
 * Which sections of the prompt are rebuilt from what the machine looks like, rather than from what pi says
 * about itself. `skills` lists the skills found on disk this very moment, `cwd` and `mcp_servers` name the
 * directory and the servers this session was started in: a person changing a skill file or a server
 * declaration changes them between two turns, so their cost is paid again while the operator's prose and
 * pi's own preamble stay in the cached prefix. The names are pi's own, taken from the section map it records
 * in the session file (see readSession).
 */
export function dynamicSection(title) {
	const t = title.toLowerCase().replace(/[ _]/g, "");
	return ["skills", "cwd", "mcpservers", "environment", "deferredtools", "repostate", "/goal"].some((n) => t === n || t.startsWith(n));
}

/** pi's own escaper, from core/skills.js. */
export function escapeXml(s) {
	return s
		.replace(/&/g, "&amp;")
		.replace(/</g, "&lt;")
		.replace(/>/g, "&gt;")
		.replace(/"/g, "&quot;")
		.replace(/'/g, "&apos;");
}

/** The block pi puts in the prompt for one skill. */
export function blockOf(name, description, filePath) {
	return [
		"  <skill>",
		`    <name>${escapeXml(name)}</name>`,
		`    <description>${escapeXml(description)}</description>`,
		`    <location>${escapeXml(filePath)}</location>`,
		"  </skill>",
	].join("\n");
}

/** The line pi puts before the entries, chosen by the tool that would read the skill file. */
const LISTING_LEAD = {
	read: "Use the read tool to load a skill's file when the task matches its description.",
	bash: "Use bash to load a skill's file when the task matches its description.",
	default: "Load a skill's file when the task matches its description.",
};

/** The whole section pi lists for one file-read tool, wrapper included. */
export function listingOf(entries, fileReadTool = "read") {
	if (entries.length === 0) return "";
	const lead = LISTING_LEAD[fileReadTool] || LISTING_LEAD.default;
	return [
		"\n\nThe following skills provide specialized instructions for specific tasks.",
		lead,
		"Resolve relative paths against the skill's directory (parent of SKILL.md). Use absolute paths in tool calls.",
		"",
		"<available_skills>",
		...entries.map((e) => blockOf(e.name, e.description, e.filePath)),
		"</available_skills>",
	].join("\n");
}

/**
 * The cost of a whole listing, in bytes: the entries as pi joins them (the newline between two blocks is
 * paid for), and the section including the wrapper the entries travel in.
 */
export function listingCost(entries, fileReadTool = "read") {
	return {
		entries: bytesOf(entries.map((e) => blockOf(e.name, e.description, e.filePath)).join("\n")),
		total: bytesOf(listingOf(entries, fileReadTool)),
	};
}

/** The frontmatter of a SKILL.md, read as the handful of keys this report needs. */
export function frontmatterOf(raw) {
	if (!raw.startsWith("---")) return {};
	const end = raw.indexOf("\n---", 3);
	if (end === -1) return {};
	const out = {};
	let key = null;
	for (const line of raw.slice(3, end).split("\n")) {
		const m = /^([A-Za-z0-9_-]+):\s*(.*)$/.exec(line);
		if (m) {
			key = m[1];
			out[key] = m[2].trim().replace(/^["']|["']$/g, "");
		} else if (key && /^\s+\S/.test(line)) {
			// A folded scalar carries its text on the indented lines that follow the key.
			out[key] = `${out[key] ? `${out[key]} ` : ""}${line.trim()}`;
		}
	}
	return out;
}

/** Every SKILL.md under a directory, the way pi walks it: a directory containing SKILL.md is a skill. */
export function skillFilesUnder(dir, root = dir) {
	const out = [];
	if (!existsSync(dir)) return out;
	for (const entry of readdirSync(dir, { withFileTypes: true })) {
		if (entry.name === "node_modules" || entry.name.startsWith(".")) continue;
		const full = join(dir, entry.name);
		if (entry.isDirectory()) {
			if (existsSync(join(full, "SKILL.md"))) out.push(join(full, "SKILL.md"));
			else out.push(...skillFilesUnder(full, root));
			continue;
		}
		if (entry.isFile() && entry.name.endsWith(".md") && dir === root) out.push(full);
	}
	return out;
}

/** Pi packages declared in settings.json, and the skill directories each declares (`pi` in package.json, else skills/). */
export function packageSkillDirs(agentDir = AGENT_DIR) {
	const out = [];
	let settings;
	try {
		settings = JSON.parse(readFileSync(join(agentDir, "settings.json"), "utf8"));
	} catch {
		return out;
	}
	const npmRoot = join(agentDir, "npm", "node_modules");
	for (const spec of settings.packages || []) {
		const name = spec.replace(/^npm:/, "").replace(/@[^/]*$/, "");
		const dir = join(npmRoot, name);
		if (!existsSync(dir)) continue;
		let declared = ["skills"];
		try {
			const manifest = JSON.parse(readFileSync(join(dir, "package.json"), "utf8"));
			if (Array.isArray(manifest.pi?.skills)) declared = manifest.pi.skills;
		} catch {
			/* no manifest: the default location is the one to look at */
		}
		for (const rel of declared) out.push({ name: name.split("/").slice(-1)[0], dir: join(dir, rel) });
	}
	return out;
}

/** The skill locations pi reads, in the order it reads them (a name already seen is a warning, not a win). */
export function skillLocations(cwd = process.cwd(), agentDir = AGENT_DIR) {
	const found = [
		["user", join(agentDir, "skills")],
		["user .agents", join(homedir(), ".agents", "skills")],
		["project .pi", join(cwd, ".pi", "skills")],
		["project .agents", join(cwd, ".agents", "skills")],
	];
	for (const pkg of packageSkillDirs(agentDir)) found.push([`package ${pkg.name}`, pkg.dir]);
	return found.filter(([, dir]) => existsSync(dir));
}

/**
 * Every skill pi would load for this cwd, split into the ones the listing costs and the ones its frontmatter
 * keeps out. A name already taken by a nearer location is not counted twice, because pi keeps the first one
 * discovered and warns about the collision.
 */
export function collectSkills(cwd = process.cwd(), agentDir = AGENT_DIR) {
	const listed = [];
	const hidden = [];
	const seen = new Map();
	for (const [where, dir] of skillLocations(cwd, agentDir)) {
		for (const file of skillFilesUnder(dir)) {
			const raw = readFileSync(file, "utf8");
			const fm = frontmatterOf(raw);
			if (!fm.description) continue; // pi refuses to load a declared skill without a description
			const name = fm.name || file.split("/").slice(-2)[0];
			if (seen.has(name)) continue;
			seen.set(name, file);
			const rec = {
				name,
				description: fm.description,
				filePath: file,
				where,
				bytes: bytesOf(blockOf(name, fm.description, file)),
				descriptionBytes: bytesOf(fm.description),
				fileBytes: bytesOf(raw),
				lines: raw.split("\n").length,
			};
			if (fm["disable-model-invocation"] === "true") hidden.push(rec);
			else listed.push(rec);
		}
	}
	return { listed, hidden };
}

/** The newest session pi wrote anywhere, which is the session whose prompt and tools are the live truth. */
export function newestSessionFile(agentDir = AGENT_DIR) {
	const dir = join(agentDir, "sessions");
	let newest = null;
	if (!existsSync(dir)) return "";
	for (const slug of readdirSync(dir)) {
		const d = join(dir, slug);
		let names;
		try {
			names = readdirSync(d);
		} catch {
			continue;
		}
		for (const n of names) {
			if (!n.endsWith(".jsonl")) continue;
			const full = join(d, n);
			const m = statSync(full).mtimeMs;
			if (!newest || m > newest.mtime) newest = { full, mtime: m };
		}
	}
	return newest ? newest.full : "";
}

/**
 * The prompt and the tool declarations as a live session recorded them: pi writes the system message it sent
 * and the tools it added into the session file, so this is what was on the wire, not a reconstruction.
 */
export function readSession(path) {
	const out = { prompt: "", sections: {}, tools: [], toolBytes: 0, file: path };
	if (!path) return out;
	for (const line of readFileSync(path, "utf8").split("\n")) {
		if (!line) continue;
		let rec;
		try {
			rec = JSON.parse(line);
		} catch {
			continue;
		}
		const m = rec.message;
		if (!m) continue;
		if (m.role === "system" && !out.prompt) {
			out.prompt = m.content || Object.values(m.sections || {}).join("\n");
			out.sections = m.sections || {};
			// Kept whole because the rules below ask which of the two places a session stores the prompt in, and
			// answering that from `prompt` alone would mean having thrown the answer away first.
			out.systemMessage = m;
		}
		if (Array.isArray(m.toolsAdded) && out.tools.length === 0) {
			out.tools = m.toolsAdded.map((t) => ({ name: t.name || "?", bytes: bytesOf(JSON.stringify(t)) })).sort((a, b) => b.bytes - a.bytes);
			out.toolBytes = out.tools.reduce((n, t) => n + t.bytes, 0);
		}
	}
	return out;
}

/**
 * The section map a live session carries. pi records the prompt it assembled as a map of named sections
 * (`preamble`, `tools`, `rules`, `docs`, `addendum`, `skills`, `cwd`, `mcp_servers` in pi 1.5.2) beside the
 * text it sent, so the boundaries in a report are pi's own and not a guess over the text.
 */
export function sectionsOfMap(sections) {
	return Object.entries(sections || {})
		.map(([name, content]) => ({ section: name, bytes: bytesOf(content), tokens: estimateTokens(content), dynamic: dynamicSection(name) }))
		.sort((a, b) => b.bytes - a.bytes);
}

/** Where a session carries no section map, split the text along its own headings: `# Title` up to the next. */export function sectionize(prompt) {
	const lines = prompt.split("\n");
	const sections = [];
	let current = null;
	for (const l of lines) {
		const m = /^(#{1,2}) +(.+)$/.exec(l);
		if (m) {
			current = { title: m[2].trim(), content: `${l}\n` };
			sections.push(current);
			continue;
		}
		if (current) current.content += `${l}\n`;
	}
	return sections.map((s) => ({ section: s.title, bytes: bytesOf(s.content), tokens: estimateTokens(s.content), dynamic: dynamicSection(s.title) }));
}

/**
 * A token count for a report, not for a bill: pi charges by the provider's tokenizer, which this does not
 * have. ASCII prose is close to four bytes a token; anything not ASCII (the CJK of some skill descriptions)
 * runs nearer one token a character, so it is counted that way instead of being averaged away.
 */
export function estimateTokens(s) {
	let ascii = 0;
	let other = 0;
	for (const ch of s) {
		if (ch.codePointAt(0) < 128) ascii++;
		else other++;
	}
	return Math.round(ascii / 4 + other);
}

/**
 * The MCP-entry question, and the name it splits on. This is the rule `agent-prompt-cost.py` carried until the
 * row `5.5` of `the-tool-surface-pays-for-itself` retired that script and moved the question here, where the
 * rest of "what does the fixed prompt cost" already lives.
 */
export const MCP_MARK = "ripwire";
export const MCP_TAG_OPEN = "<mcp_servers>";
export const MCP_TAG_CLOSE = "</mcp_servers>";

/**
 * Rule "on the wire": the block as this session was sent it, and inside it the lines naming one server - the
 * figure one entry in `~/.pi/agent/mcp.json` costs every prompt this machine answers.
 *
 * pi puts the rendered prompt into `content` and its pieces into `sections`, and the entries this bridge writes
 * store content as an empty string and keep only the sections. So the block is looked for in `content` first and
 * in `sections.mcp_servers` next, and which one answered travels in the answer: a session that stores neither
 * cannot be measured, and saying `null` is what says so. `namedBytes` counts the lines naming the mark and leaves
 * their newlines out - a newline belongs to the block's total, not to the line a person would delete.
 */
export function mcpEntryOf(message, mark = MCP_MARK) {
	if (!message || typeof message !== "object") return null;
	const sections = message.sections;
	const candidates = [
		["content", message.content],
		["sections.mcp_servers", sections && typeof sections === "object" ? sections.mcp_servers : undefined],
	];
	for (const [source, body] of candidates) {
		if (typeof body !== "string" || !body.includes(MCP_TAG_OPEN)) continue;
		const start = body.indexOf(MCP_TAG_OPEN);
		const end = body.indexOf(MCP_TAG_CLOSE, start);
		if (end === -1) continue; // an unclosed tag is not a block, and guessing where it ends would invent the figure
		const block = body.slice(start, end + MCP_TAG_CLOSE.length);
		const lines = block.split("\n");
		const hits = lines.filter((l) => l.includes(mark));
		return {
			source,
			bytes: bytesOf(block),
			lines: lines.length,
			named: hits.length,
			namedBytes: hits.reduce((n, l) => n + bytesOf(l), 0),
		};
	}
	return null;
}

/** What the model was served with at the start of the newest session, straight from pi's own accounting. */
export function sessionContextTokens(agentDir = AGENT_DIR) {
	const path = newestSessionFile(agentDir);
	if (!path) return { file: "", tokens: 0 };
	let tokens = 0;
	for (const line of readFileSync(path, "utf8").split("\n")) {
		if (!line.includes('"usage"')) continue;
		let rec;
		try {
			rec = JSON.parse(line);
		} catch {
			continue;
		}
		const u = rec.message && rec.message.usage;
		if (!u) continue;
		const served = (u.input || 0) + (u.cacheRead || 0) + (u.cacheWrite || 0);
		if (served > 0) {
			tokens = served;
			break;
		}
	}
	return { file: path, tokens };
}

/** The prose the operator wrote, at every location pi reads it, with the name the change gave each. */
export function contextFiles(cwd = process.cwd(), agentDir = AGENT_DIR) {
	const paths = [
		["user AGENTS.md", join(agentDir, "AGENTS.md")],
		["user APPEND_SYSTEM.md", join(agentDir, "APPEND_SYSTEM.md")],
		["project AGENTS.md", join(cwd, "AGENTS.md")],
		["project .pi/APPEND_SYSTEM.md", join(cwd, ".pi", "APPEND_SYSTEM.md")],
		["project .pi/rules", join(cwd, ".pi", "rules")],
		["pi rules (user scope)", join(agentDir, "rules", "pibot.md")],
	];
	return paths.map(([name, path]) => {
		let files = [];
		if (existsSync(path)) files = statSync(path).isFile() ? [path] : readdirSync(path).filter((f) => f.endsWith(".md")).map((f) => join(path, f));
		return {
			name,
			path,
			present: files.length > 0,
			bytes: files.reduce((n, f) => n + fileBytes(f), 0),
			files: files.map((f) => ({ path: f, bytes: fileBytes(f), lines: fileLines(f) })),
		};
	});
}

/** Everything one report says, as data. */
export function measure(cwd = process.cwd(), agentDir = AGENT_DIR) {
	const { listed, hidden } = collectSkills(cwd, agentDir);
	const cost = listingCost(listed);
	const session = readSession(newestSessionFile(agentDir));
	const sections = Object.keys(session.sections || {}).length ? sectionsOfMap(session.sections) : sectionize(session.prompt);
	const ctx = sessionContextTokens(agentDir);
	const pi = piVersion();
	const context = contextFiles(cwd, agentDir);
	const contextBytes = context.reduce((n, c) => n + c.bytes, 0);
	return {
		measured_at: new Date().toISOString(),
		cwd,
		pi_version: pi,
		binary_built_at: (pi && existsSync(join(RELEASES_ROOT, pi)) && statSync(join(RELEASES_ROOT, pi)).mtime.toISOString()) || "",
		tools: { file: session.file, count: session.tools.length, bytes: session.toolBytes, largest: session.tools.slice(0, 12) },
		skills: { listed: listed.length, hidden: hidden.length, total_bytes: cost.total, entries_bytes: cost.entries, wrapper_bytes: cost.total - cost.entries },
		prompt: {
			file: session.file,
			total_bytes: bytesOf(session.prompt),
			total_tokens: estimateTokens(session.prompt),
			static_bytes: sections.filter((s) => !s.dynamic).reduce((n, s) => n + s.bytes, 0),
			dynamic_bytes: sections.filter((s) => s.dynamic).reduce((n, s) => n + s.bytes, 0),
			sections,
		},
		context_files: context,
		context_prose_bytes: contextBytes,
		// The MCP-entry question, moved here by the row 5.5 when it retired `agent-prompt-cost.py`: what one entry of
		// `~/.pi/agent/mcp.json` costs every prompt this machine answers. `null` is an answer, not a gap - it says
		// this session stores neither the rendered prompt nor its `mcp_servers` section, so the figure is not in it.
		mcp: mcpEntryOf(session.systemMessage),
		model_context: {
			limit_tokens: CONTEXT_LIMIT_TOKENS,
			session_start_tokens: ctx.tokens,
			session_file: ctx.file,
			skills_share_of_context: ctx.tokens ? Math.round((estimateTokens(listingOf(listed)) / ctx.tokens) * 1000) / 10 : 0,
		},
		_hidden_skills: hidden,
	};
}

/** The report a person reads. */
export function report(cwd = process.cwd()) {
	const m = measure(cwd);
	say(`pi ${m.pi_version || "unknown"} - measured from ${m.tools.file.split("/").slice(-2).join("/")} and from the skill files themselves`);
	say(`context the model was served with: ${m.model_context.session_start_tokens} tokens of ${m.model_context.limit_tokens}`);
	say(`skills: ${m.skills.listed} listed at ${m.skills.total_bytes} bytes (${m.skills.entries_bytes} entries + ${m.skills.wrapper_bytes} wrapper), ${m.skills.hidden} hidden by their own frontmatter`);
	say(`  that is ${m.model_context.skills_share_of_context}% of the tokens the model was served with at the start of the newest session`);
	say(`tool declarations: ${m.tools.count} tools, ${m.tools.bytes} bytes`);
	const mcp = m.mcp;
	say(
		mcp
			? `the mcp_servers block as this session was sent it (read from ${mcp.source}): ${mcp.bytes} bytes over ${mcp.lines} lines, of which ${mcp.namedBytes} bytes in ${mcp.named} line(s) naming "${MCP_MARK}"`
			: `the mcp_servers block: this session stores neither the rendered prompt nor its mcp_servers section, so what one mcp.json entry costs is not in it to be read`,
	);
	say(`the prompt as sent: ${m.prompt.total_bytes} bytes, about ${m.prompt.total_tokens} tokens (${m.prompt.static_bytes} static, ${m.prompt.dynamic_bytes} rebuilt per request)`);
	say(`the operator's prose, all sources: ${m.context_prose_bytes} bytes`);

	say("\nper section of the prompt as sent:");
	for (const s of m.prompt.sections) say(`  ${String(s.bytes).padStart(6)} B  ${String(s.tokens).padStart(4)} tok  ${s.dynamic ? "per request" : "static      "}  ${s.section.slice(0, 52)}`);

	say("\nthe ten most expensive skills (bytes of listing, bytes of description):");
	const { listed } = collectSkills(cwd);
	for (const r of [...listed].sort((a, b) => b.bytes - a.bytes).slice(0, 10)) say(`  ${String(r.bytes).padStart(5)} B  desc ${String(r.descriptionBytes).padStart(4)} B  ${r.name}  [${r.where}]`);

	say(`\ndescriptions over 320 bytes: ${listed.filter((r) => r.descriptionBytes > 320).length}`);
	for (const r of listed.filter((r) => r.descriptionBytes > 320)) say(`  ${String(r.descriptionBytes).padStart(5)} B  ${r.name}`);

	say("\nthe twelve biggest tool declarations:");
	for (const t of m.tools.largest) say(`  ${String(t.bytes).padStart(5)} B  ${t.name}`);

	say("\ncontext sources:");
	for (const c of m.context_files) {
		say(`  ${c.present ? String(c.bytes).padStart(6) : "     -  "} B  ${c.name}  ${c.path}${c.files.length > 1 ? ` (${c.files.length} files)` : ""}`);
	}
	return m;
}

/* c8 ignore start - the CLI entry a person runs; the functions above are what the tests exercise. */
if (process.argv[1] && process.argv[1].endsWith("prompt-surface.mjs")) {
	const argv = process.argv.slice(2);
	const cwdArg = argv.find((a) => a.startsWith("--cwd="));
	const m = report(cwdArg ? cwdArg.slice(6) : process.cwd());
	const jsonArg = argv.find((a) => a === "--json" || a.startsWith("--json="));
	if (jsonArg) {
		const out = jsonArg === "--json" ? "docs/research/prompt-surface.json" : jsonArg.slice("--json=".length);
		const abs = out.startsWith("/") ? out : join(process.cwd(), out);
		mkdirSync(dirname(abs), { recursive: true });
		writeFileSync(abs, `${JSON.stringify(m, null, 2)}\n`);
		say(`\nmachine-readable: ${abs}`);
	}
}
/* c8 ignore stop */

