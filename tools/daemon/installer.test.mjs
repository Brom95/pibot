// Holds the repository's own installer: the guard that stops a run started inside the daemon service it
// restarts, the step the refusal names instead, and the flag that says the restart is meant. Every run here
// works in a fixture HOME with a recorder standing in for systemctl, so no live unit, binary, or agent
// directory is touched by this file.
//
//   node --test tools/daemon/installer.test.mjs

import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, existsSync, chmodSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

const HERE = import.meta.dirname;
const REPO = join(HERE, "..", "..");
const INSTALL = join(REPO, "install.sh");

// A fixture machine: a HOME of its own, a PATH whose front holds a systemctl that only writes down what it
// was asked for, and stubs for the builders so a rehearsal does not compile the world.
function fixture() {
	const home = mkdtempSync(join(tmpdir(), "pibot-installer-"));
	const bin = join(home, "bin");
	mkdirSync(bin, { recursive: true });
	const recorder = join(home, "systemctl.calls");
	writeFileSync(join(bin, "systemctl"), '#!/bin/sh\necho "$@" >> "' + recorder + '"\nexit 0\n');
	chmodSync(join(bin, "systemctl"), 0o755);
	for (const name of ["go", "pi", "npm", "npx"]) {
		writeFileSync(join(bin, name), '#!/bin/sh\necho "' + name + ' $*" ignored\nexit 0\n');
		chmodSync(join(bin, name), 0o755);
	}
	return {
		home: home,
		bin: bin,
		calls: () => (existsSync(recorder) ? readFileSync(recorder, "utf8").split("\n").filter((l) => l.trim() !== "").length : 0),
	};
}

function run(fx, args, extra) {
	const env = { ...process.env };
	for (const drop of ["PIBOT_RESTART_PROJECT_DIR", "PIBOT_REHEARSE_HOME", "PI_CONFIG_DIR", "PI_BIN_DIR", "PI_CODING_AGENT_DIR", "XDG_CONFIG_HOME"]) delete env[drop];
	Object.assign(env, {
		HOME: fx.home,
		PATH: fx.bin + ":" + env.PATH,
		TELEGRAM_BOT_TOKEN: "123456:fixture-token-not-a-real-bot",
	}, extra || {});
	const r = spawnSync("bash", [INSTALL].concat(args), { env: env, encoding: "utf8", timeout: 180000 });
	return { text: (r.stdout || "") + (r.stderr || ""), status: r.status, signal: r.signal };
}

const IN_THE_BRIDGE = { PIBOT_RESTART_PROJECT_DIR: REPO };

test("a run from inside the bridge is refused before it can touch anything", () => {
	const fx = fixture();
	const r = run(fx, ["--non-interactive"], IN_THE_BRIDGE);
	assert.notEqual(r.status, 0, "the installer must end non-zero, it did: " + r.status + "\n" + r.text.slice(-800));
	assert.match(r.text, /из-под моста/, "the refusal must name the bridge it would restart: " + r.text.slice(-800));
	assert.match(r.text, /systemctl --user restart pibot\.service/, "the refusal must name the restart itself");
	assert.equal(fx.calls(), 0, "a refused run must leave systemctl untouched");
	assert.doesNotMatch(r.text, /Токен|token/i, "the refusal must come before the token step");
});

test("the refusal names the step that installs without a restart", () => {
	const r = run(fixture(), ["--non-interactive"], IN_THE_BRIDGE);
	assert.match(r.text, /tools\/agent-environment\/agent-env\.sh/, "the refusal must name the step that works without a restart");
	assert.match(r.text, /install/, "and the verb to run it with");
	assert.match(r.text, /tools\/agent-extensions\/install\.sh/, "and the extensions installer it installs through");
	assert.match(r.text, /tools\/agent-skills\/install\.sh/, "and the skills installer");
	assert.match(r.text, /--allow-restart/, "and the door for a run that means the restart");
});

test("--allow-restart goes past the guard", () => {
	const fx = fixture();
	const r = run(fx, ["--non-interactive", "--allow-restart"], IN_THE_BRIDGE);
	assert.doesNotMatch(r.text, /из-под моста/, "the flag must lift the guard: " + r.text.slice(-800));
	assert.equal(fx.calls(), 0, "a run that got past the guard still did not reach the restart step here");
});

test("--check is never refused by the guard", () => {
	const r = run(fixture(), ["--check"], IN_THE_BRIDGE);
	assert.doesNotMatch(r.text, /из-под моста/, "the drift answer touches no live service: " + r.text.slice(-600));
});

test("--rehearse is never refused by the guard", () => {
	const fx = fixture();
	const scratch = join(fx.home, "rehearsal");
	const r = run(fx, ["--rehearse"], { ...IN_THE_BRIDGE, PIBOT_REHEARSE_HOME: scratch });
	assert.doesNotMatch(r.text, /из-под моста/, "a rehearsal writes into its own root, not the live one: " + r.text.slice(-600));
	assert.equal(fx.calls(), 0, "a rehearsal must not call systemctl even when the environment names the bridge");
});

test("without the daemon's record the run is not refused", () => {
	const fx = fixture();
	const r = run(fx, ["--non-interactive"], {});
	assert.doesNotMatch(r.text, /из-под моста/, "a terminal outside the bridge installs as it does today: " + r.text.slice(-600));
});

test("usage names the flag and what it costs", () => {
	const r = run(fixture(), ["--help"], {});
	assert.equal(r.status, 0);
	const line = r.text.split("\n").filter((l) => l.includes("--allow-restart"))[0];
	assert.ok(line, "usage() must document --allow-restart: " + r.text.slice(0, 600));
	assert.match(line + r.text, /перезапуск|restart/i);
});

test("the script still parses and nothing else in it moved", () => {
	const r = spawnSync("bash", ["-n", INSTALL], { encoding: "utf8" });
	assert.equal(r.status, 0, "bash -n must stay silent: " + r.stderr);
	const text = readFileSync(INSTALL, "utf8");
	assert.match(text, /systemctl --user restart "\$\{SERVICE_NAME\}\.service"/, "the restart step this change guards must still be there");
});
