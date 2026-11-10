// artifact-hints.ts - the extension that puts the artifact rules where the artifact is being written.
//
// The rules of an OpenSpec artifact - a Verify line that can fail, a MODIFIED requirement copied whole, a
// requirement named by what changes rather than by the mechanism - live in the skill this repository
// installs at <pi dir>/skills/openspec-artifact-writing/. This file restates none of them. It notices that
// a read, a write or an edit just touched one of the artifact files, and attaches one line to that result:
// the rule in a sentence, and the path of the skill that holds the rest. A skill is read once and forgotten;
// a line attached to the file being written is read while it is being written.
//
// The seam is pi's own tool_result event (docs/extensions.md, "tool_result": it fires after the tool ran and
// chains like middleware, so the content handed back is the latest one, and a partial patch keeps everything
// the tool returned). structuredContent is passed through untouched on purpose: the same section warns that
// replacing content without it drops it, and a reminder is not worth losing what a renderer was going to do
// with the read.
//
// The whole table - which path earns which line, and which change already heard it - lives in
// artifact-hints-core.js, plain JavaScript under node --test. Installed as artifact-hints/index.ts by
// tools/agent-extensions/install.sh; a new pi process is what loads it.

import core from "./artifact-hints-core.js";

export type HintsDeps = {
	/** pi's own directory: extensions and skills live under it (~/.pi/agent, or $PI_CONFIG_DIR). */
	configDir: string;
	log: (line: string) => void;
};

type ContentBlock = { type: string; text?: string; [key: string]: unknown };

function configDirFromEnv(): string {
	const fromEnv = typeof process !== "undefined" && process.env ? process.env.PI_CONFIG_DIR : undefined;
	// skillDir() already knows how to fall back to ~/.pi/agent; this turns that into the directory itself.
	const full = core.skillDir(fromEnv && fromEnv.trim() !== "" ? fromEnv : undefined);
	return full.slice(0, full.length - `/skills/${core.SKILL_NAME}`.length);
}

/** The patch for one tool result, or undefined to leave the result exactly as it was. */
export function hintFor(
	event: any,
	deps: HintsDeps,
	seen: Set<string>,
): { content: ContentBlock[] } | undefined {
	const hit = core.decide({
		toolName: event && event.toolName,
		path: event && event.input && (event.input.path ?? event.input.filePath ?? event.input.file),
		isError: event && event.isError,
		configDir: deps.configDir,
		seen: seen,
	});
	if (!hit) return undefined;
	seen.add(hit.key);
	if (core.prune(seen) > 0) deps.log("artifact-hints: the reminders start over from the newest changes");

	const original: ContentBlock[] = Array.isArray(event.content) ? event.content.slice() : [];
	const patched: { content: ContentBlock[]; structuredContent?: unknown } = {
		content: original.concat([{ type: "text", text: `\n\n[artifact-hints] ${hit.message}` }]),
	};
	if (event.structuredContent !== undefined) patched.structuredContent = event.structuredContent;
	deps.log(`artifact-hints: ${hit.group} reminder attached to change ${hit.change}`);
	return patched;
}

export default function activate(pi: any, injected?: Partial<HintsDeps>) {
	const deps: HintsDeps = {
		configDir: (injected && injected.configDir) || configDirFromEnv(),
		log: (injected && injected.log) || ((line: string) => { console.error(line); }),
	};
	if (typeof pi.on !== "function") {
		deps.log("artifact-hints: this pi host has no event bus, so no reminder will be attached");
		return;
	}
	const seen = new Set<string>();
	pi.on("tool_result", async (event: any) => hintFor(event, deps, seen));
}
