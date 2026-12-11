// journal-core.js - one reading of a systemd unit's journal and of the artifact its process runs.
//
// The shape here is the one this machine's own debugging showed the cost of not having (2026-11-16, 23 hand-built
// journalctl calls, one false positive from a phrase the agent had written into a log payload, and one restart
// armed on the belief that the unit rebuilds the binary it starts). Two rules run through every action:
//
//   1. A number is measured over what was read, and a truncated list never stands in for that number. When the
//      read stopped at a ceiling, the answer says "at least" in words that cannot be misread as exact.
//   2. Nothing arrives unbounded: the per-line bound, the line cap and the answer's own cap are all stated.
//
// Nothing in this file names any application. The unit is a name, the pattern is the caller's, and a message is a
// string.

export const JOURNAL_ACTIONS = ["state", "units", "find", "count", "tail", "fold"];

const DEFAULTS = { scope: "user", cap: 40, maxChars: 240, ceiling: 4000, since: "1h", around: 3, groups: 10, anchorWithin: 120, answerChars: 4000 };
const HARD = { cap: 200, maxChars: 2000, ceiling: 20000, around: 20, groups: 40, answerChars: 12000 };

function opts(args) {
	const o = {};
	for (const k of Object.keys(DEFAULTS)) {
		const raw = args && args[k] !== undefined && args[k] !== null ? args[k] : DEFAULTS[k];
		const value = typeof raw === "number" ? raw : DEFAULTS[k];
		if (k === "scope") {
			o[k] = raw === "system" ? "system" : "user";
		} else {
			o[k] = Math.min(Math.max(value, 1), HARD[k] !== undefined ? HARD[k] : value);
		}
	}
	o.unit = args && args.unit ? String(args.unit) : "";
	o.pattern = args && args.pattern ? String(args.pattern) : "";
	o.since = windowWord(args && args.since !== undefined ? String(args.since) : DEFAULTS.since);
	o.until = windowWord(args && args.until !== undefined ? String(args.until) : "");
	o.fixedString = !!(args && args.fixedString);
	// Row 1.1 of agent-tool-surface-rework: the anchored reading is the default, because the ordinary call is the
	// one that misleads. Measured 2026-11-17 14:27-14:28: five calls for one question, and the four that came first
	// counted the session's own quoted words as signal; only the fifth, the one that asked for the guard by name,
	// said "3 matched, 3 dropped as quoted payload". The raw reading keeps a name the caller gives it.
	o.unanchored = !!(args && args.unanchored);
	o.anchor = !o.unanchored;
	o.aroundAsked = !!(args && typeof args.around === "number");
	o.exclude = args && args.exclude ? String(args.exclude) : "";
	return o;
}

const scopeFlag = (o) => (o.scope === "system" ? [] : ["--user"]);

// Measured on this machine 2026-11-16: journalctl answers `--since 1h` with "Failed to parse timestamp: 1h", and
// a refused read kills the whole answer. The short relative words an agent reaches for first are rewritten into
// the form this journalctl parses, and everything else - an absolute date, an @epoch, "yesterday" - is passed
// through untouched, because a window the tool invented is worse than a window it refused.
const UNIT_WORDS = { s: "second", sec: "second", secs: "second", m: "minute", min: "minute", mins: "minute", h: "hour", hr: "hour", hrs: "hour", d: "day", day: "day", days: "day", w: "week", week: "week", weeks: "week" };
function windowWord(raw) {
	const s = String(raw || "").trim();
	const m = /^(\d+)\s*(s|sec|secs|second|m|min|mins|minute|h|hr|hrs|hour|d|w|week)s?$/i.exec(s);
	if (!m) return s;
	const n = Number(m[1]);
	const unit = UNIT_WORDS[m[2].toLowerCase()];
	if (!unit) return s;
	return n + " " + unit + (n === 1 ? "" : "s") + " ago";
}

/** The journalctl command one reading would run. Exported so a test can read the shape without a journal. */
export function buildJournalArgv(o, withGrep) {
	const argv = ["journalctl"];
	argv.push(...scopeFlag(o));
	if (o.unit) argv.push("-u", o.unit);
	argv.push("--no-pager", "-o", "json", "--output-fields", "__REALTIME_TIMESTAMP,MESSAGE,_PID", "-n", String(o.ceiling));
	if (o.since) argv.push("--since", o.since);
	if (o.until) argv.push("--until", o.until);
	if (withGrep && o.pattern && !o.fixedString) argv.push("--grep", o.pattern);
	return argv;
}

function parseEntries(stdout) {
	const out = [];
	for (const line of String(stdout).split("\n")) {
		const t = line.trim();
		if (!t) continue;
		let rec;
		try { rec = JSON.parse(t); } catch { continue; }
		const micros = Number(rec.__REALTIME_TIMESTAMP || 0);
		out.push({ t: micros / 1e6, msg: String(rec.MESSAGE || ""), pid: String(rec._PID || "") });
	}
	return out;
}

const compile = (source, fixedString) => new RegExp(fixedString ? source.replace(/[.*+?^${}()|[\]\\]/g, "\\$&") : source);

function cut(text, n) {
	return text.length <= n ? { text, full: false, len: text.length } : { text: text.slice(0, n) + "…", full: true, len: text.length };
}

const fmtTime = (t) => `t=${Math.floor(t)}s ${new Date(t * 1000).toISOString().slice(11, 19)}`;

const windowLine = (o, entries) => {
	if (!entries.length) return `window: since ${o.since || "(journal start)"}${o.until ? " until " + o.until : ""}, nothing read`;
	return `window: since ${o.since || "(journal start)"}${o.until ? " until " + o.until : ""}, ${entries[0].t ? fmtTime(entries[0].t) : ""} .. ${fmtTime(entries.at(-1).t)} (${entries.length} lines read)`;
};

function refusal(ran) {
	const err = String((ran && ran.stderr) || "");
	if (/ENOENT/i.test(err) || (ran && ran.enoent)) return "no journal: this machine offers no journal reader to run (journalctl is absent): no answer is possible and none is given here.";
	if (/no journal files/i.test(err)) return "no journal: this machine has no journal the asked scope can read: no answer is possible and none is given here.";
	if (ran && ran.code !== 0 && !entriesOf(ran).length) {
		// Measured live on this machine 2026-11-16: a `--grep` that matches nothing in the window makes journalctl
		// exit 1 with an empty stdout and an empty stderr. That is a read which ran and found nothing - the most
		// ordinary answer there is - and not a machine refusing to be read: a refusal arrives with a cause in
		// stderr. Confusing the two turned an empty window into "no answer is possible here".
		if (err.trim() === "" && String((ran && ran.stdout) || "").trim() === "") return null;
		return `journalctl refused the reading (exit ${ran.code}): ${err.trim().slice(0, 200) || "no reason given"} - no partial answer is offered for this scope.`;
	}
	return null;
}

const entriesOf = (ran) => { try { return parseEntries(ran.stdout); } catch { return []; } };

async function readJournal(o, deps, withGrep) {
	try {
		return await deps.runCli(buildJournalArgv(o, withGrep), 30000, undefined, undefined);
	} catch (e) {
		return { code: -1, stdout: "", stderr: /ENOENT/.test(String(e && e.code)) || /ENOENT/.test(String(e && e.message)) ? "ENOENT" : String(e && e.message), enoent: /ENOENT/.test(String(e && (e.code || e.message))) };
	}
}

function keep(o, entries) {
	// Two readings: journalctl's own --grep narrowed the window cheaply; this one is the caller's own rules, and
	// what it drops is reported rather than left invisible. A pattern meant literally is matched here instead.
	let droppedExclude = 0, droppedAnchor = 0, matched = 0;
	let re = null;
	try { re = o.pattern ? compile(o.pattern, o.fixedString) : null; } catch (e) { return { error: `the pattern is not a usable regular expression: ${e.message}` }; }
	const ex = o.exclude ? new RegExp(o.exclude) : null;
	const kept = [];
	for (const e of entries) {
		if (ex && ex.test(e.msg)) { droppedExclude++; continue; }
		if (!re) { kept.push(e); continue; }
		const m = re.exec(e.msg);
		if (!m) continue;
		matched++;
		if (o.anchor && insideQuotedPayload(e.msg, m.index)) { droppedAnchor++; continue; }
		kept.push(e);
	}
	return { kept, matched, droppedExclude, droppedAnchor };
}

// insideQuotedPayload is the reading that makes the 12:22 false positive impossible. A journal line's own signal
// sits in its text; the words a program quotes into a log line - an agent's answer, a command's argument, a JSON
// body - sit inside quoted material, and a search that finds the phrase there has found the payload, not the
// event. Measured on 2026-11-16: `grep -c 'nothing to keep'` answered 1 for a chat whose only such line was an
// `emit run_end` carrying an answer that quoted the phrase, and the closing it stood for had never happened.
function insideQuotedPayload(msg, index) {
	let inQuote = false, opened = -1;
	for (let i = 0; i < msg.length; i++) {
		const c = msg[i];
		if (c === "\\") { i++; continue; }
		if (c === '"') {
			if (!inQuote) { inQuote = true; opened = i; } else { if (index > opened && index < i) return true; inQuote = false; }
		}
	}
	return inQuote && opened >= 0 && index > opened;
}

const normalize = (msg) => msg.replace(/"[^"]*"/g, '"…"').replace(/0x[0-9a-f]+/gi, "<hex>").replace(/\d+/g, "#");

async function actionFind(o, deps, mode) {
	const ran = await readJournal(o, deps, true);
	const ref = refusal(ran);
	if (ref) return ref;
	// A fixed-string pattern reaches this reading unfiltered, because journalctl's --grep was not asked for it:
	// keep() does the matching and says that it did.
	const entries = parseEntries(ran.stdout);
	const atCeiling = entries.length >= o.ceiling;
	const r = keep(o, entries);
	if (r.error) return r.error;
	const header = [`${o.unit || "the journal"}: pattern ${JSON.stringify(o.pattern)}${o.fixedString ? " read as a fixed string (matched by this tool, not by journalctl)" : ""}`];
	header.push(windowLine(o, entries));
	const counted = `${atCeiling ? "at least " : ""}${r.matched} line(s) matched${atCeiling ? ` (the read stopped at the ceiling of ${o.ceiling} lines; raise ceiling= to read further)` : ""}${r.droppedExclude ? `, ${r.droppedExclude} excluded` : ""}${r.droppedAnchor ? `, dropped ${r.droppedAnchor} (the match lay inside quoted payload material, so it is a payload the line quotes, not the line's own signal), so ${r.kept.length} line(s) carry the pattern as their own signal` : ""}${o.anchor ? "" : ", read unanchored because the caller asked for it by name (unanchored=true): a match inside quoted payload counts as a match here, and this number is not the anchored one"}`;
	if (mode === "count") return header.concat(counted).join("\n");
	const shown = r.kept.slice(-o.cap);
	const lines = shown.map((e) => `${fmtTime(e.t)} ${cut(e.msg, o.maxChars).text}${cut(e.msg, o.maxChars).full ? ` [line is ${cut(e.msg, o.maxChars).len} characters]` : ""}`);
	const over = `showing ${shown.length} of ${r.kept.length} kept line(s); ${counted}`;
	const body = lines.join("\n");
	if (body.length > o.answerChars) body.slice(0, o.answerChars);
	return header.concat([over, body.length > o.answerChars ? body.slice(0, o.answerChars) + "\n… the answer itself was cut to " + o.answerChars + " characters, narrow the window or lower cap=" : body]).join("\n");
}

async function actionAround(o, deps, shape) {
	const target = await readJournal(o, deps, true);
	const ref = refusal(target);
	if (ref) return ref;
	const hits = parseEntries(target.stdout);
	// The centre of a neighbourhood reading must carry the pattern as its own line's signal. Reading around a
	// quoted payload is the 12:22 false positive wearing a wider window: a sequence that never happened.
	const r = keep(o, hits);
	if (r.error) return r.error;
	if (!r.kept.length) {
		return `${o.unit || "the journal"}: ${shape}: no line carrying the pattern as its own signal in that window`
			+ (r.droppedAnchor ? `: ${r.matched} matched inside quoted payload material and were dropped as payload, so there is nothing to read around` : ": nothing matched, so there is nothing to read around")
			+ (o.anchor ? "" : " (read unanchored as asked)") + ".";
	}
	const centre = r.kept.at(-1);
	const span = Math.max(60, o.around * 10);
	const near = { ...o, since: new Date((centre.t - span) * 1000).toISOString(), until: new Date((centre.t + span) * 1000).toISOString(), ceiling: Math.max(o.ceiling, 200) };
	const ran = await readJournal(near, deps, false);
	const ref2 = refusal(ran);
	if (ref2) return ref2;
	const entries = parseEntries(ran.stdout);
	// The lines shown must be the ones either side of the match, not the tail of the window that was read.
	// Measured on this machine 2026-11-17 by the live reading of the withdrawn action: a neighbourhood of 54 lines
	// answered with its last 7, and the match's own line was not among them, so the sequence the agent read never
	// happened around the event it asked about.
	let at = entries.findIndex((e) => Math.abs(e.t - centre.t) < 1e-6);
	const outside = at < 0;
	if (outside) {
		const after = entries.findIndex((e) => e.t > centre.t);
		at = after < 0 ? entries.length - 1 : Math.max(0, after - 1);
	}
	const from = Math.max(0, at - o.around);
	const shown = entries.slice(from, Math.min(entries.length, from + o.around * 2 + 1));
	const lines = shown.map((e) => `${fmtTime(e.t)}${Math.abs(e.t - centre.t) < 1e-6 ? " >>" : "  "} ${cut(e.msg, o.maxChars).text}`);
	return [`${o.unit || "the journal"}: ${shape}, around the match at ${fmtTime(centre.t)} (${r.matched} matched${r.droppedAnchor ? `, dropped ${r.droppedAnchor} inside quoted payload` : ""})`, `window: ${near.since} .. ${near.until} (${entries.length} lines read, ${lines.length} shown)${outside ? " - the match's own line was not among the lines read in that window, so the nearest lines to it are shown" : ""}`, lines.join("\n")].join("\n");
}

async function actionFold(o, deps) {
	const ran = await readJournal(o, deps, false);
	const ref = refusal(ran);
	if (ref) return ref;
	const entries = parseEntries(ran.stdout);
	const groups = new Map();
	for (const e of entries) {
		const key = normalize(e.msg);
		let g = groups.get(key);
		if (!g) { g = { key, count: 0, first: e.t, last: e.t, example: e.msg }; groups.set(key, g); }
		g.count++; g.last = e.t;
	}
	const ranked = [...groups.values()].sort((a, b) => b.count - a.count).slice(0, o.groups);
	const lines = ranked.map((g) => {
		const c = cut(g.example, o.maxChars);
		return `count ${g.count} ${fmtTime(g.first)} .. ${fmtTime(g.last)} :: ${c.text}${c.full ? ` [line is ${c.len} characters]` : ""}`;
	});
	return [`${o.unit || "the journal"}: ${entries.length} lines read, ${groups.size} distinct shapes, top ${ranked.length} groups`, windowLine(o, entries), "alike means: digits, hex runs and quoted payloads replaced, so repetition that differs only in identifiers folds into one group", lines.join("\n")].join("\n");
}

async function actionUnits(o, deps) {
	const argv = ["systemctl", ...scopeFlag(o), "list-units", "--no-legend", "--plain", "--all"];
	if (o.unit) argv.push("*" + o.unit + "*");
	let ran;
	try { ran = await deps.runCli(argv, 30000, undefined, undefined); } catch (e) { return `no journal: this machine offers no systemctl to run (${String(e && e.code || e)}): no unit list is possible and none is given here.`; }
	const err = String(ran.stderr || "");
	if (ran.code !== 0 && !String(ran.stdout).trim()) return `systemctl refused the unit list (exit ${ran.code}): ${err.trim().slice(0, 200) || "no reason given"} - scope: ${o.scope}.`;
	const rows = String(ran.stdout).split("\n").map((l) => l.trim()).filter(Boolean).map((l) => {
		const f = l.split(/\s+/);
		return { unit: f[0] || "", load: f[1] || "", active: f[2] || "", sub: f[3] || "", rest: f.slice(4).join(" ") };
	});
	// A unit that is not active is never hidden behind a long list of healthy ones: the interesting rows come
	// first, and the answer says how many were read and how many are shown.
	const rank = (r) => (r.active !== "active" || r.load !== "loaded" ? 0 : 1);
	const wanted = rows
		.filter((r) => (!o.unit || r.unit.includes(o.unit)) || rank(r) === 0)
		.sort((a, b) => rank(a) - rank(b));
	const shown = wanted.slice(0, o.cap);
	const lines = shown.map((r) => `${r.unit} ${r.load} ${r.active} ${r.sub}${r.rest ? " " + r.rest : ""}`);
	return [`scope: ${o.scope}: read ${rows.length} unit(s), showing ${shown.length} of ${wanted.length} matching${o.unit ? " " + JSON.stringify(o.unit) : ""} or not active`, lines.join("\n")].join("\n");
}

function firstPathFromExec(v) {
	const s = String(v);
	// Measured against the live unit 2026-11-16: systemctl prints ExecStart structured, as
	// "{ path=/abs/bin ; argv[]=/abs/bin --flag ; ignore_errors=no ; start_time=[...] ; stop_time=[n/a] }", and a
	// token scan of that finds no bare absolute path. The path= field is the artifact; argv[] is what is passed.
	const structured = /(?:^|[;{,]\s*)path=(\/[^;\s}]*)/.exec(s);
	if (structured) return structured[1];
	for (const tok of s.split(/\s+/)) {
		const t = tok.replace(/^[-@+!|:]+/, "");
		if (t.startsWith("/")) return t;
	}
	return "";
}

async function actionState(o, deps) {
	// No --value here, measured 2026-11-16 against the live unit: with --value systemctl prints bare values in
	// property order, and the parser below reads the Name=value form, so every loaded unit came back "not loaded".
	const argv = ["systemctl", ...scopeFlag(o), "show", o.unit, "-p", "Id,LoadState,ActiveState,SubState,MainPID,NRestarts,ActiveEnterTimestamp,ExecMainStartTimestamp,ExecStart,ExecStartPre,ExecStartPost,FragmentPath"];
	const ran = await deps.runCli(argv, 30000, undefined, undefined);
	const f = {};
	for (const line of String(ran.stdout).split("\n")) {
		const i = line.indexOf("=");
		if (i > 0) f[line.slice(0, i)] = line.slice(i + 1);
	}
	if (ran.code !== 0 || !f.LoadState || f.LoadState === "not-found") {
		// The near matches are asked for loosely: a mistyped unit name shares most of its tokens with the real
		// one, and a filtered list would filter the near match out exactly when it is needed.
		const tokens = String(o.unit).split(/[^A-Za-z0-9]+/).filter((t) => t.length >= 4);
		const near = await actionUnits({ ...o, unit: "", cap: 8 }, deps);
		const lines = String(near).split("\n").filter((l) => tokens.some((t) => l.toLowerCase().includes(t.toLowerCase())));
		const shown = lines.length ? lines.join("\n") : near;
		return [`unit ${JSON.stringify(o.unit)} is not loaded: scope: ${o.scope}. ${String(ran.stderr || "").trim().slice(0, 160)}`, "units that could be meant:", shown].join("\n");
	}
	const out = [`unit: ${f.Id || o.unit} scope: ${o.scope} ${f.LoadState} ${f.ActiveState} ${f.SubState} restarts=${f.NRestarts || "0"}`];
	const pre = [f.ExecStartPre, f.ExecStartPost].filter((x) => x && x.trim());
	out.push(`rebuild at start: ${pre.length ? "yes - " + pre.join(" / ") : "no (no ExecStartPre or ExecStartPost builds or replaces anything)"}`);
	const exe = firstPathFromExec(f.ExecStart);
	let mtimeMs = null;
	if (exe) {
		const st = deps.stat ? await deps.stat(exe) : null;
		if (!st) out.push(`artifact ${exe}: not readable by this user, build time unknown`);
		else { mtimeMs = st.mtimeMs; out.push(`artifact ${exe} size=${st.size} written ${new Date(mtimeMs).toISOString()}`); }
		out.push(await artifactRevision(exe, deps));
	} else out.push("artifact: the ExecStart line names no absolute path");
	// Row 3.1 of the-journal-tool-runs-journalctl-and-systemctl: the bytes of the artifact on disk can be asked
	// whether they carry a marker. This is the reading that cost a hand-built `strings` call on 2026-11-16, when a
	// session had to prove that the binary a unit runs already carries a new function name. It reads the file and
	// never the running process: the process is what the verdict line above speaks of, and its memory is not a
	// fact the tool can quote back.
	if (o.marker) {
		const asked = JSON.stringify(o.marker);
		if (!exe) out.push("marker " + asked + ": not read - the ExecStart line names no artifact path to read");
		else if (!deps.readBytes) out.push("marker " + asked + ": not read - this machine gives the tool no way to read the artifact's bytes");
		else {
			const bytes = await deps.readBytes(exe);
			if (!bytes) out.push("marker " + asked + ": not read - the artifact at " + exe + " could not be read");
			else {
				// latin1 keeps every byte, so a count of the marker is a count of bytes rather than of the
				// characters a UTF-8 decode chose to keep.
				const n = bytes.toString("latin1").split(o.marker).length - 1;
				out.push("marker " + asked + " in " + exe + ": " + n + " occurrence(s), " + bytes.length + " bytes read" + (n === 0 ? " - the artifact on disk does not carry it" : ""));
			}
		}
	}
	const started = await processStartEpoch(f.MainPID, deps);
	if (started === null) out.push("process start: unknown (MainPID " + (f.MainPID || "0") + " unreadable)");
	else out.push(`process started ${new Date(started * 1000).toISOString()} (MainPID ${f.MainPID})`);
	if (mtimeMs !== null && started !== null) {
		// started is seconds from /proc, mtimeMs is milliseconds from stat: comparing them raw made every unit
		// look like it was running an old artifact (measured live 2026-11-16, where the verdict line came out
		// "newer" for a process that had started two minutes after the artifact was written).
		out.push(mtimeMs > started * 1000 + 1000
			? "verdict: the artifact on disk is newer than the running process - what is on disk is NOT what is running; the unit must be restarted (and rebuilt) before the change is live"
			: "verdict: the running process is not older than the artifact on disk - what is running matches what is on disk as far as these two stamps reach");
	}
	// Row 1.2 of agent-tool-surface-rework: the deploy question has a second half, and it is about the agent
	// itself. Measured 2026-11-17 14:24:38, 14:25:20 and 14:26:24: the same question was asked three times in
	// fifteen minutes and every time as two calls, the second one a shell reading of the loaded extension copy
	// and of the answering process. One answer carries both halves, and names the program behind each stamp.
	out.push(...(await agentSurfaceLines(deps)));
	return out.join("\n");
}

// artifactRevision asks the machine's own program what revision is stamped into the built artifact. The tool does
// not parse Go's build info itself: a parser of this format would drift the day the format does, and an answer
// that names `go version -m` can be re-run by whoever doubts it.
async function artifactRevision(exe, deps) {
	let ran;
	try {
		ran = await deps.runCli(["go", "version", "-m", exe], 15000, undefined, undefined);
	} catch {
		return `revision: not read - this machine offers no \`go\` to run (the reading wanted was: go version -m ${exe})`;
	}
	if (ran && ran.enoent) return `revision: not read - no \`go\` program on this machine (the reading wanted was: go version -m ${exe})`;
	const err = String((ran && ran.stderr) || "").trim();
	if (ran && ran.code !== 0) return `revision: not read - go version -m ${exe} refused it (exit ${ran.code}): ${err.slice(0, 160) || "no reason given"}`;
	const out = String((ran && ran.stdout) || "");
	const rev = /vcs\.revision=([0-9a-f]+)/.exec(out);
	const mod = /vcs\.modified=(true|false)/.exec(out);
	const when = /vcs\.time=(\S+)/.exec(out);
	if (!rev) return `revision: no stamped revision - go version -m ${exe} answers no vcs stamp (built outside a source tree, or with the stamp turned off), so only the write time can be compared`;
	return `revision ${rev[1]}${when ? ", stamped " + when[1] : ""}, tree modified=${mod ? mod[1] : "unknown"} (read by go version -m ${exe})`
		+ (mod && mod[1] === "true" ? " - the tree was modified when this was built, so the revision named here is not the whole build" : "");
}

// agentSurfaceLines is the half of the deploy question that the bridge cannot answer: which copy of the agent's
// own surface this reading is coming from, and when the process answering it began. The extension hands the tool
// the paths and the digests; the tool states the derived fact, in the same words the artifact verdict uses.
async function agentSurfaceLines(deps) {
	const s = deps && deps.agentSurface;
	if (!s || !Array.isArray(s.files) || !s.files.length) {
		return ["agent surface: not read - this caller gave the tool no view of the copy it was loaded from (the extension passes it; a script running the core does not)"];
	}
	const out = [`agent surface: the copy this reading comes from, in ${s.dir} (${s.files.length} file(s) read)`];
	let newest = 0;
	for (const f of s.files) {
		newest = Math.max(newest, Number(f.writtenMs) || 0);
		out.push(`agent surface ${f.path} md5=${f.md5} written ${new Date(Number(f.writtenMs) || 0).toISOString()}`);
	}
	const startMs = Number.isFinite(s.processStartMs) ? s.processStartMs : null;
	const started = startMs !== null ? startMs / 1000 : await processStartEpoch(s.pid, deps);
	if (started === null) return out.concat([`this process start: unknown (pid ${s.pid || "?"} unreadable in /proc)`]);
	out.push(`this process started ${new Date(started * 1000).toISOString()} (pid ${s.pid || "self"})`);
	out.push(newest > started * 1000 + 1000
		? "verdict (agent surface): the agent surface on disk is newer than the answering process - this process does NOT carry the copy on disk; a NEW pi process is what loads it"
		: "verdict (agent surface): the answering process is not older than the agent surface on disk - this process carries the copy that is on disk");
	return out;
}

async function processStartEpoch(pid, deps) {
	if (!deps.readFile || !pid || pid === "0") return null;
	let btime = null, ticks = null;
	try {
		const stat = await deps.readFile("/proc/stat");
		const m = /btime\s+(\d+)/.exec(String(stat));
		btime = m ? Number(m[1]) : null;
		const p = await deps.readFile("/proc/" + pid + "/stat");
		const fields = String(p).trim().split(/\s+/);
		// The second field of /proc/<pid>/stat is the command name in parentheses and may contain spaces, which
		// shifts every later field: the start time is the 20th field after the closing parenthesis.
		const close = fields.findIndex((x) => x.endsWith(")"));
		if (close >= 0) ticks = Number(fields[close + 20]);
	else if (fields.length >= 22) ticks = Number(fields[21]);
	else ticks = null;
	} catch { return null; }
	if (btime === null || ticks === null || !Number.isFinite(ticks)) return null;
	return btime + ticks / 100;
}

/** Answer one question about a unit's journal or its running artifact. deps: {runCli, stat, readFile}. */
export async function journalAnswer(action, args, deps) {
	const o = opts(args);
	// Row 1.1 of agent-tool-surface-rework: the around action was withdrawn, and its refusal teaches the shape that
	// answers the question - six actions answered three questions, and the lines either side of a match are the
	// same search with a wider window. It is checked before the unknown-action line, or the teaching never arrives.
	if (action === "around") {
		return `unknown action "around": around is not an action of this tool. The lines either side of a match are answered by find with around=N (ask find with the same unit, pattern and window; around defaults to 3, hard bound 20).`;
	}
	if (!JOURNAL_ACTIONS.includes(action)) return `unknown action ${JSON.stringify(action)}; this tool answers ${JOURNAL_ACTIONS.join(", ")}.`;
	if ((action === "find" || action === "count") && !o.pattern) return `${action} needs a pattern; without one the reading would be an unbounded dump.`;
	if (action === "tail") { o.pattern = ""; }
	o.marker = String((args && args.marker) || "");
	// The vectors are recorded as they run so the answer can name the program it started: a number in this
	// tool's answer is worth what the program that produced it says, and a reader should be able to re-run it.
	const ran = [];
	const tracked = Object.assign({}, deps, { runCli: (argv, t, s, c) => { ran.push(argv); return deps.runCli(argv, t, s, c); } });
	let answer;
	if (action === "state") answer = await actionState(o, tracked);
	else if (action === "units") answer = await actionUnits(o, tracked);
	else if (action === "fold") answer = await actionFold(o, tracked);
	else if (action === "find" && o.aroundAsked) answer = await actionAround(o, tracked, `find with around=${o.around}`);
	else if (action === "count") answer = await actionFind(o, tracked, "count");
	else answer = await actionFind(o, tracked, "find");
	if (!ran.length) return answer;
	return answer + "\n" + readThroughLine(ran);
}

// readThroughLine names the programs that were started, each with its own first reading in the form it was run,
// so any count or stamp in the answer above can be traced to a machine command and re-run by whoever doubts it.
// Measured 2026-11-17: a state reading now runs systemctl, `go version -m` and sometimes journalctl, and the older
// wording claimed "+1 more reading by the same program" for a reading that had used three different programs.
function readThroughLine(vectors) {
	const byProgram = new Map();
	for (const v of vectors) {
		const p = v[0];
		const g = byProgram.get(p) || { n: 0, first: v.join(" ") };
		g.n++;
		byProgram.set(p, g);
	}
	return "read through: " + [...byProgram.values()].map((g) => `${g.first} (${g.n} reading${g.n > 1 ? "s" : ""})`).join("; ");
}
