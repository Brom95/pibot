// research-tool-surface-2026-11-18.mjs - counts a tool review re-runs: what the session's scripts did,
// how they died, and which quoted facts in a change are found nowhere in the tree.
// usage:
//   node <this> patterns <record.jsonl> [regex ...]
//   node <this> errors <record.jsonl>
//   node <this> quotes <change-dir> [minSpanChars]
import fs from "node:fs";
import path from "node:path";
import { execFileSync } from "node:child_process";

const cmd = process.argv[2];
const target = process.argv[3];
const extra = process.argv.slice(4);

function entries(recordPath) {
  const out = [];
  for (const line of fs.readFileSync(recordPath, "utf8").split("\n")) {
    if (!line.trim()) continue;
    try { out.push(JSON.parse(line)); } catch { /* a partial line at the end of a live record */ }
  }
  return out;
}

function blocks(entry) {
  const m = entry.message || entry;
  const c = m.content;
  return Array.isArray(c) ? c : [];
}

function isCall(block, name) {
  if (!block || typeof block !== "object") return false;
  const kind = String(block.type || "");
  if (!(kind === "toolCall" || kind === "tool_use" || kind === "tool-call")) return false;
  return !name || block.name === name;
}

function scriptSources(recordPath) {
  const codes = [];
  for (const e of entries(recordPath)) for (const b of blocks(e)) {
    if (isCall(b, "codemode")) {
      const a = b.arguments || b.args || b.input || {};
      if (typeof a.code === "string") codes.push(a.code);
    }
  }
  return codes;
}

function patterns(recordPath) {
  const codes = scriptSources(recordPath);
  const names = new Map();
  for (const code of codes) {
    for (const m of code.matchAll(/tools\.([a-zA-Z_][a-zA-Z0-9_]*)\s*\(/g)) {
      names.set(m[1], (names.get(m[1]) || 0) + 1);
    }
  }
  console.log("codemode scripts in the record: " + codes.length);
  console.log("nested tool calls made from inside those scripts:");
  for (const [n, k] of [...names.entries()].sort((a, b) => b[1] - a[1])) console.log("    " + n + " " + k);
  const pats = extra.length ? extra : ["go test", "gofmt -l", "git worktree add", "worktree prune", "go version -m", "content.indexOf", "restored=", "openspec_row_close\\\\("] ;
  console.log("patterns counted over script text only (a ceiling: a script can name a shape without running it):");
  for (const p of pats) {
    let scripts = 0, hits = 0;
    for (const code of codes) { let n = 0; try { n = code.split(p).length - 1; } catch { n = 0; }
      if (n > 0) scripts += 1; hits += n; }
    console.log("    " + p + "  scripts=" + scripts + "  occurrences=" + hits);
  }
}

function types(recordPath) {
  const seen = new Map();
  for (const e of entries(recordPath)) {
    seen.set("entry:" + String(e.type || "?"), (seen.get("entry:" + String(e.type || "?")) || 0) + 1);
    for (const b of blocks(e)) seen.set("block:" + String(b && b.type ? b.type : "?"), (seen.get("block:" + String(b && b.type ? b.type : "?")) || 0) + 1);
  }
  for (const [k, n] of [...seen.entries()].sort((a, b) => b[1] - a[1])) console.log("    " + k + " " + n);
}

function errors(recordPath) {
  const klass = [
    ["syntax in the script text", /SyntaxError|Expected ., got|missing\)  code/],
    ["file the script looked for is not there", /ENOENT|no such file or directory/],
    ["the door refused and named why", /Script refused|Validation failed for tool/],
    ["a tool call the model wrote as text, not a script death", /carried a tool call written as text/],
  ];
  const counts = new Map();
  let deaths = 0;
  for (const e of entries(recordPath)) {
    const m = e.message || e;
    const texts = typeof m.content === "string" ? [m.content] : blocks(e).map((b) => (typeof b.content === "string" ? b.content : JSON.stringify(b.content || "")));
    for (const text of texts) {
    if (!/Script failed|Script error|Script refused|Validation failed/.test(text)) continue;
    deaths += 1;
    let label = "other";
    for (const [name, re] of klass) if (re.test(text)) { label = name; break; }
    counts.set(label, (counts.get(label) || 0) + 1);
    }
  }
  console.log("script deaths in the record: " + deaths);
  for (const [k, n] of [...counts.entries()].sort((a, b) => b[1] - a[1])) console.log("    " + k + ": " + n);
}

function walk(dirPath, out) {
  for (const e of fs.readdirSync(dirPath, { withFileTypes: true })) {
    if (e.name === ".git") continue;
    const p = path.join(dirPath, e.name);
    if (e.isDirectory()) walk(p, out);
    else if (/\.(md|task)$/.test(e.name)) out.push(p);
  }
  return out;
}

function quotes(changeDir, minChars) {
  const files = walk(changeDir, []);
  const spans = [];
  for (const f of files) {
    const lines = fs.readFileSync(f, "utf8").split("\n");
    lines.forEach((line, i) => {
      for (const m of line.matchAll(/`([^`]+)`/g)) {
        const s = m[1].trim();
        if (s.length >= minChars) spans.push({ file: path.relative(changeDir, f), line: i + 1, span: s });
      }
    });
  }
  let missing = 0, looked = 0;
  const report = [];
  for (const sp of spans) {
    if (!/[:=(]|\bboundary\b|\bfunc\b/.test(sp.span)) continue;
    looked += 1;
    let found = true;
    try { execFileSync("git", ["grep", "-F", "--quiet", "--", sp.span], { cwd: path.resolve(changeDir, "../../.."), stdio: "ignore" }); }
    catch { found = false; }
    if (!found) { missing += 1; report.push(sp); }
  }
  console.log("backticked spans read from the change: " + spans.length + "; code-shaped ones checked with git grep: " + looked + "; found nowhere in the tree: " + missing);
  for (const sp of report) console.log("    " + sp.file + ":" + sp.line + "  " + sp.span.slice(0, 120));
  let lineClaims = 0, stale = 0;
  for (const sp of spans) {
    const m = sp.span.match(/([A-Za-z0-9_./-]+\.(?:go|md|ts|json))[^0-9]{0,3}(\d{2,4})(?:-(\d{2,4}))?/);
    if (!m) continue;
    const repo = path.resolve(changeDir, "../../..");
    let hit = null;
    try { hit = execFileSync("git", ["ls-files", "*" + m[1]], { cwd: repo, encoding: "utf8" }).trim().split("\n")[0]; } catch {}
    lineClaims += 1;
    if (!hit) { stale += 1; console.log("    named file not in the tree: " + sp.span.slice(0, 100)); continue; }
    const n = fs.readFileSync(path.join(repo, hit), "utf8").split("\n").length;
    const want = Math.max(Number(m[2]), Number(m[3] || 0));
    if (want > n) { stale += 1; console.log("    " + sp.span.slice(0, 100) + " - " + hit + " holds " + n + " lines"); }
  }
  console.log("line-number claims: " + lineClaims + "; claims the file cannot hold or the file is not in the tree: " + stale);
}

if (cmd === "patterns") patterns(target);
else if (cmd === "types") types(target);
else if (cmd === "errors") errors(target);
else if (cmd === "quotes") quotes(target, Number(extra[0] || 12));
else console.log("say patterns, errors or quotes");
