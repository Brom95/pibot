// The plumbing both extension units of this repository install, as one source file the installer copies into
// each unit directory (decision 2 of bridge-tools-and-session-handoff: no import crosses an extension
// directory, because pi reads every top-level .ts or .js in the extensions directory as an extension of its
// own, and a shared directory beside them would be read as one too). Each unit gets a byte-identical copy, and
// the install record names each destination.
//
// What lives here is what must not be spelled twice: the child process that answers a machine question, the
// key of the marker an accepted host restart leaves outside the process (the bridge's Go side derives the same
// path from the same ingredients, and a second derivation is the trap that cost this machine a live bug), the
// mode word the exposure rule answers for, and the reading of which copy of this surface the answering process
// loaded. Plain JavaScript, under node --test like the other cores.

import { spawn } from "node:child_process";
import { createHash } from "node:crypto"; // md5 and sha256 are both read here, by name
import { readdirSync, readFileSync, statSync } from "node:fs";
import { homedir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

// What the child-process answers carry: a program's exit, its two streams, whether it was ended by a bound, and
// the words of the error when it never started.
//   { code, stdout, stderr, killed, failedToStart }

// An environment variable read as a positive whole number, the fallback standing when it is absent or nonsense.
function envInt(name, fallback) {
	const raw = process.env[name];
	if (raw === undefined) return fallback;
	const n = Number(raw);
	return Number.isFinite(n) && n > 0 ? n : fallback;
}

// What a tool answer carries to pi: the words, and the facts a script reads beside them.
function textResult(text, details) {
	return { content: [{ type: "text", text: text }], details: details };
}

// runProgram starts the program named at the head of the vector, with the rest of the vector as its arguments.
// This is how a machine command is asked a question: the answer is the program's own, and the tool can name it.
function runProgram(argv, timeoutMs, signal, cwd) {
	if (!argv.length) return Promise.resolve({ code: null, stdout: "", stderr: "", killed: false, failedToStart: "no program named" });
	return runProcess(argv[0], argv.slice(1), timeoutMs, signal, cwd);
}

function runProcess(program, argv, timeoutMs, signal, cwd) {
	return new Promise((done) => {
		// cwd is the root the call named. Without it the CLI answers the project this process sits in while
		// the wrapper's own file reads answer the project the caller named - two roots in one reply (measured
		// 2026-11-10: a status asked with path=/tmp/brace-live reported the pibot repository as its root).
		const child = spawn(program, argv, { stdio: ["ignore", "pipe", "pipe"], ...(cwd ? { cwd } : {}) });
		let stdout = "";
		let stderr = "";
		let killed = false;
		const timer = setTimeout(() => {
			killed = true;
			child.kill("SIGKILL");
		}, timeoutMs);
		signal?.addEventListener("abort", () => {
			killed = true;
			child.kill("SIGKILL");
		});
		child.stdout.on("data", (d) => (stdout += String(d)));
		child.stderr.on("data", (d) => (stderr += String(d)));
		child.on("error", (e) => {
			clearTimeout(timer);
			done({ code: null, stdout: "", stderr: "", killed: false, failedToStart: String(e && e.message) });
		});
		child.on("close", (code) => {
			clearTimeout(timer);
			done({ code: code, stdout: stdout, stderr: stderr, killed: killed, failedToStart: null });
		});
	});
}

// The mode a session of this machine runs in, and the only one the exposure rule below answers for today:
// "codemode-only" is a session whose tool calls go through a codemode script, which is how the bridge starts
// every pi process it owns. Passing any other word asks for the tools as their own definitions set them.
// The mode name this repository's exposure rule answers for, and the map from pi's own setting onto it
// (decision 1 of the-rules-name-the-way-to-a-tool-not-the-tools). pi spells the script-only mode "only" in
// codemode.mode; a host that answers nothing keeps the surface written for that mode, which is what this machine
// runs today. "plain-tools" is the mode the mode-visibility test already keeps: nothing here changes for it.
const SCRIPT_ONLY_MODE = "codemode-only";

function modeFromHarness(raw) {
	return raw === "on" ? "plain-tools" : SCRIPT_ONLY_MODE;
}

// Ten minutes (change the-agent-restarts-its-own-host, D4). The loop this stands in is a process
// restarting itself over and over, and one reload reads the code the deployment already installed;
// measured the day the guard was written, six restarts of pibot.service were asked for one session's
// extension reload, and three chats were being served.
const DEFAULT_SELF_RESTART_WINDOW_MS = 10 * 60 * 1000;

// Where the marker of an accepted host restart stands: keyed by the working directory, not by pi's session
// file - a raised session may be resumed under a new file name, and a guard that disarms itself at the moment
// it is needed guards nothing. Two chats working in one directory share one window, and the refusal says so.
// The Go side derives the same path from the same two ingredients (internal/manager/selfwake.go); the two
// spellings are pinned against each other by a test, because a marker one side reads and the other writes is
// a guard that never fires.
function restartMarkerFileOf(env, cwd) {
	return join(env.XDG_CACHE_HOME || join(env.HOME || homedir(), ".cache"), "pibot", "self-restart",
		createHash("sha256").update(cwd).digest("hex").slice(0, 16) + ".json");
}

// Which copy of this surface the answering process loaded, and when it started - row 1.2 of
// agent-tool-surface-rework. Measured 2026-11-17 at 14:24:38, 14:25:20 and 14:26:24: the deploy question was
// asked three times in fifteen minutes and every time as two calls, the second one a shell reading of the
// installed copy's digest and of the process start. The digests here are read from the directory pi loaded this
// module from, so the answer speaks of the copy that is running and not of a source tree that may be absent.
// Since row 2.1 of bridge-tools-and-session-handoff each unit reads its own directory: the copy of the unit
// that answers is the copy that was loaded.
function agentSurfaceInfo() {
	let dir = "";
	try { dir = dirname(fileURLToPath(import.meta.url)); } catch { dir = ""; }
	let files = [];
	if (dir) {
		try {
			files = readdirSync(dir)
				.filter((f) => /\.(ts|js|mjs)$/.test(f))
				.slice(0, 6)
				.map((f) => {
					const p = join(dir, f);
					return { path: p, md5: createHash("md5").update(readFileSync(p)).digest("hex"), writtenMs: statSync(p).mtimeMs };
				});
		} catch { files = []; }
	}
	let processStartMs = null;
	try {
		const b = /btime\s+(\d+)/.exec(readFileSync("/proc/stat", "utf8"));
		const fields = readFileSync("/proc/self/stat", "utf8").trim().split(/\s+/);
		// /proc/self/stat field 2 is the command name in parentheses and may hold spaces, which shifts the rest:
		// the start time is the 20th field after the closing parenthesis.
		const close = fields.findIndex((x) => x.endsWith(")"));
		const ticks = Number(close >= 0 ? fields[close + 20] : fields[21]);
		if (b && Number.isFinite(ticks)) processStartMs = (Number(b[1]) + ticks / 100) * 1000;
	} catch { processStartMs = null; }
	return { dir, files, pid: String(process.pid), processStartMs };
}

export {
	DEFAULT_SELF_RESTART_WINDOW_MS,
	SCRIPT_ONLY_MODE,
	agentSurfaceInfo,
	envInt,
	modeFromHarness,
	restartMarkerFileOf,
	runProcess,
	runProgram,
	textResult,
};
