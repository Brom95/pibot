// The installer of the translator service (row 1.1 of the-readers-side-of-the-bridge-speaks-his-language).
//
// The translator is a standalone thing on this machine, not a piece of the bridge: its own systemd user unit, its
// own installer, its own record and its own check, and the reader may leave it out of the install entirely (the
// architecture word of 2026-11-25). This suite holds the installer half of that: the unit and the record it
// writes, a check that notices a hand edit, a refusal to write a unit whose model file or runner the machine does
// not hold, and no touch of the bridge unit that shares the unit directory with it.
//
//   bun test tools/translator/installer.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE = fileURLToPath(new URL(".", import.meta.url));
const INSTALLER = join(HERE, "install.sh");
const UNIT_NAME = "pibot-translator.service";

function scratchMachine() {
  const root = mkdtempSync(join(tmpdir(), "translator-install-"));
  const configHome = join(root, "config");
  const unitDir = join(configHome, "systemd", "user");
  mkdirSync(unitDir, { recursive: true });
  const models = join(root, "models");
  mkdirSync(models, { recursive: true });
  const model = join(models, "Hy-MT3-1.8B-Q4_K_M.gguf");
  writeFileSync(model, "FIXTURE GGUF\n");
  const server = join(root, "llama-server");
  writeFileSync(server, "#!/bin/sh\nexit 0\n");
  chmodSync(server, 0o755);
  return { configHome, model, root, server, unitDir };
}

function run(machine, args) {
  return spawnSync("bash", [INSTALLER, ...args], {
    encoding: "utf8",
    env: { ...process.env, XDG_CONFIG_HOME: machine.configHome },
  });
}

test("the installer writes the unit and the record beside it", () => {
  const machine = scratchMachine();
  try {
    const result = run(machine, ["--model=" + machine.model, "--server=" + machine.server, "--port=18083"]);
    const unitPath = join(machine.unitDir, UNIT_NAME);
    assert.equal(result.status, 0, "installer exited " + result.status + ": " + result.stderr);
    const unit = readFileSync(unitPath, "utf8");
    assert.match(unit, /ExecStart=/);
    assert.ok(unit.includes(machine.server), "the unit does not run the runner it was given:\n" + unit);
    assert.ok(unit.includes(machine.model), "the unit does not load the model it was given:\n" + unit);
    assert.ok(unit.includes("--port 18083") || unit.includes("--port=18083"), "the unit names no port:\n" + unit);
    const record = readFileSync(join(machine.unitDir, ".pibot-installed"), "utf8");
    const columns = record.trim().split("\n")[0].split("\t");
    assert.equal(columns.length, 3, "the record is not installedPath<TAB>sha256<TAB>sourcePath: " + record);
    assert.equal(columns[0], unitPath, "the record names no installed path: " + record);
    assert.ok(columns[2].startsWith(join(HERE, "..", "..")), "the record's source is outside the repository: " + columns[2]);
    assert.ok(columns[2].endsWith(UNIT_NAME), "the record's source is not the unit the repository ships: " + columns[2]);
  } finally {
    rmSync(machine.root, { recursive: true, force: true });
  }
});

test("the check says same after an install and names a hand edit as a difference", () => {
  const machine = scratchMachine();
  try {
    const install = run(machine, ["--model=" + machine.model, "--server=" + machine.server]);
    assert.equal(install.status, 0, install.stderr);
    const same = run(machine, ["--check"]);
    assert.equal(same.status, 0, "the check of a fresh install failed: " + same.stdout + same.stderr);
    assert.match(same.stdout, /same 1/, same.stdout);
    const unitPath = join(machine.unitDir, UNIT_NAME);
    writeFileSync(unitPath, readFileSync(unitPath, "utf8") + "\n# edited by hand on the machine\n");
    const drifted = run(machine, ["--check"]);
    assert.notEqual(drifted.status, 0, "a hand-edited unit passed the check");
    assert.match(drifted.stdout + drifted.stderr, /differs/, "the drift is not named: " + drifted.stdout);
    assert.match(drifted.stdout + drifted.stderr, new RegExp(UNIT_NAME), "the drift names no unit: " + drifted.stdout);
  } finally {
    rmSync(machine.root, { recursive: true, force: true });
  }
});

test("a model file or a runner the machine does not hold is refused and named", () => {
  const machine = scratchMachine();
  try {
    const missingModel = run(machine, ["--model=" + join(machine.root, "absent.gguf"), "--server=" + machine.server]);
    assert.notEqual(missingModel.status, 0, "an installer wrote a unit for a model that is not on the machine");
    assert.match(missingModel.stderr, /absent\.gguf/, "the refusal does not name the model path: " + missingModel.stderr);
    const unitPath = join(machine.unitDir, UNIT_NAME);
    let written = true;
    try { readFileSync(unitPath, "utf8"); } catch { written = false; }
    assert.equal(written, false, "the unit was written anyway");
    const missingServer = run(machine, ["--model=" + machine.model, "--server=" + join(machine.root, "no-llama-server")]);
    assert.notEqual(missingServer.status, 0, "an installer wrote a unit for a runner that is not on the machine");
    assert.match(missingServer.stderr, /no-llama-server/, "the refusal does not name the runner: " + missingServer.stderr);
  } finally {
    rmSync(machine.root, { recursive: true, force: true });
  }
});

// The translator shares the unit directory with the bridge. Touching the bridge unit is not this installer's job
// - the bridge is restarted by the reader's own command.
test("the bridge unit in the same directory is left exactly as it was", () => {
  const machine = scratchMachine();
  try {
    const bridgeUnit = join(machine.unitDir, "pibot.service");
    writeFileSync(bridgeUnit, "[Unit]\nDescription=pi Telegram bot bridge\n");
    const result = run(machine, ["--model=" + machine.model, "--server=" + machine.server]);
    assert.equal(result.status, 0, result.stderr);
    assert.equal(readFileSync(bridgeUnit, "utf8"), "[Unit]\nDescription=pi Telegram bot bridge\n", "the bridge unit was rewritten");
    const record = readFileSync(join(machine.unitDir, ".pibot-installed"), "utf8");
    assert.ok(!record.includes("pibot.service"), "the record claims a file this installer never wrote: " + record);
  } finally {
    rmSync(machine.root, { recursive: true, force: true });
  }
});

test("the help names the switches a reader needs to leave it out or move it", () => {
  const machine = scratchMachine();
  try {
    const help = run(machine, ["--help"]);
    assert.equal(help.status, 0, help.stderr);
    for (const flag of ["--model", "--server", "--port", "--check", "--restart", "--force"]) {
      assert.match(help.stdout, new RegExp(flag.replace(/-/g, "\\-")), "the help does not name " + flag);
    }
  } finally {
    rmSync(machine.root, { recursive: true, force: true });
  }
});
