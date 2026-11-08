// Holds pibot install.sh agent-extension wiring and tools/agent-extensions/install.sh behaviour.
// The daemon installer is never run here - it asks for a token and restarts the service. What runs
// is the extensions installer, into a scratch destination directory of the test.
//   node --test tools/agent-extensions/

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync, existsSync, statSync, readdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const REPO = join(HERE, "..", "..");
const EXT_INSTALL = join(HERE, "install.sh");
const PIBOT_INSTALL = join(REPO, "install.sh");
const EXT_FILES = ["repo-index.ts", "repo-index-core.js"];

function runExt(args, opts) {
  return spawnSync("bash", [EXT_INSTALL].concat(args), Object.assign({ encoding: "utf8" }, opts || {}));
}

function scratch() {
  return mkdtempSync(join(tmpdir(), "pibot-ext-dest-"));
}

test("both installers are valid shell, and the daemon one advertises the two new switches", () => {
  for (const script of [EXT_INSTALL, PIBOT_INSTALL]) {
    const check = spawnSync("bash", ["-n", script], { encoding: "utf8" });
    assert.equal(check.status, 0, script + " does not parse: " + check.stderr);
  }
  const text = readFileSync(PIBOT_INSTALL, "utf8");
  assert.ok(text.includes("--no-agent-extensions"), "install.sh must offer the skip switch");
  assert.ok(text.includes("--extension="), "install.sh must offer the one-extension switch");
  assert.ok(text.includes("tools/agent-extensions/install.sh"), "install.sh must call the extensions installer");
  assert.ok(text.includes("PIBOT_AGENT_EXTENSIONS=0"), "the skip switch must reach the installer as an env decision");
  // Row 3.2: the activation fact belongs to the file that installs the files.
  assert.match(text, /new pi process/i);
  const help = spawnSync("bash", [PIBOT_INSTALL, "--help"], { encoding: "utf8" });
  assert.equal(help.status, 0, help.stderr);
  assert.ok(help.stdout.includes("--no-agent-extensions") && help.stdout.includes("--extension="), "install.sh --help must list both switches: " + help.stdout);
});

test("the first run into an empty destination installs the extension files and reports each", () => {
  const dest = join(scratch(), "extensions");
  const ran = runExt(["--dest", dest]);
  assert.equal(ran.status, 0, ran.stderr);
  for (const file of EXT_FILES) {
    assert.ok(ran.stdout.includes("installed " + join(dest, file)), "the report must name " + file + ": " + ran.stdout);
    assert.ok(existsSync(join(dest, file)), file + " was not installed");
  }
  assert.match(ran.stdout, /2 installed, 0 unchanged/);
  // The tool imports its sibling module by a relative name, so both files must land together.
  assert.deepEqual(readdirSync(dest).sort(), EXT_FILES.slice().sort());
});

test("run twice, the same installer reports unchanged and changes nothing", () => {
  const dest = join(scratch(), "extensions");
  assert.equal(runExt(["--dest", dest]).status, 0);
  const before = EXT_FILES.map((f) => readFileSync(join(dest, f)));
  const again = runExt(["--dest", dest]);
  assert.equal(again.status, 0, again.stderr);
  assert.match(again.stdout, /0 installed, 2 unchanged/);
  assert.deepEqual(EXT_FILES.map((f) => readFileSync(join(dest, f))), before);
});

test("one named extension alone installs that extension and nothing else in the directory", () => {
  const dest = join(scratch(), "extensions");
  const ran = runExt(["--dest", dest, "--extension=repo-index"]);
  assert.equal(ran.status, 0, ran.stderr);
  assert.deepEqual(readdirSync(dest).sort(), EXT_FILES.slice().sort());
  const bad = runExt(["--dest", dest, "--extension=such-extension"]);
  assert.notEqual(bad.status, 0, "an unknown extension name must not pass");
  assert.match(bad.stderr, /unknown extension: such-extension/);
  assert.ok(bad.stderr.includes("repo-index"), "the refusal must name what is known: " + bad.stderr);
});

test("a foreign file with the same name stops the installer with a diff and keeps its own bytes", () => {
  const dest = join(scratch(), "extensions");
  assert.equal(runExt(["--dest", dest]).status, 0);
  const victim = join(dest, "repo-index-core.js");
  const foreign = "written by someone else entirely\n";
  writeFileSync(victim, foreign);
  const ran = runExt(["--dest", dest]);
  assert.notEqual(ran.status, 0, "a file this installer did not write must stop it");
  assert.match(ran.stderr, /did not install/);
  assert.ok(ran.stderr.includes("written by someone else entirely"), "the refusal must show the diff: " + ran.stderr);
  assert.equal(readFileSync(victim, "utf8"), foreign, "a refused overwrite leaves the foreign bytes alone");
  const forced = runExt(["--dest", dest, "--force"]);
  assert.equal(forced.status, 0, forced.stderr);
  assert.match(forced.stdout, /replaced/);
  assert.equal(readFileSync(victim, "utf8"), readFileSync(join(HERE, "repo-index-core.js"), "utf8"));
});

test("PIBOT_AGENT_EXTENSIONS=0 skips the step and touches nothing - the mtime says so", () => {
  const dest = join(scratch(), "extensions");
  assert.equal(runExt(["--dest", dest]).status, 0);
  const before = statSync(dest).mtimeMs;
  const files = readdirSync(dest);
  const skipped = runExt(["--dest", dest], { env: Object.assign({}, process.env, { PIBOT_AGENT_EXTENSIONS: "0" }) });
  assert.equal(skipped.status, 0, skipped.stderr);
  assert.match(skipped.stdout, /skipped/);
  assert.ok(skipped.stdout.includes("untouched"), "the skip must name the directory it left alone: " + skipped.stdout);
  assert.equal(statSync(dest).mtimeMs, before, "a skipped step must not touch the directory mtime");
  assert.deepEqual(readdirSync(dest), files);
  const fresh = join(scratch(), "never-created");
  const first = runExt(["--dest", fresh], { env: Object.assign({}, process.env, { PIBOT_AGENT_EXTENSIONS: "0" }) });
  assert.equal(first.status, 0, first.stderr);
  assert.equal(existsSync(fresh), false, "a skipped step must not create the destination directory");
});
