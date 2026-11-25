// Row 6.1 of a-run-stops-narrating-a-turn-it-never-had: the reading that names which harness this machine
// runs must answer on a machine where pi is NOT under the managed install. Measured 2026-11-25 here:
// PI_MANAGED_INSTALL_ROOT unset, `command -v pi` answering /home/brom/.bun/bin/pi whose real target is
// /home/brom/.bun/install/global/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js - and
// written-call-pi-runner.test.mjs died at line 18 on a path this machine does not have.

import assert from 'node:assert/strict';
import { mkdtempSync, mkdirSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

import { readManagedPiInstall } from './workbench.ts';

function scratch() { return mkdtempSync(join(tmpdir(), 'harness-install-')); }

test('a harness reached through PATH is named with the directory its package sits in', () => {
  const root = scratch();
  const pkgDir = join(root, 'global', 'node_modules', '@scope', 'pi-coding-agent');
  mkdirSync(join(pkgDir, 'dist', 'bundle'), { recursive: true });
  const cli = join(pkgDir, 'dist', 'bundle', 'cli.js');
  writeFileSync(cli, '#!/usr/bin/env node\n');
  writeFileSync(join(pkgDir, 'package.json'), JSON.stringify({ name: '@scope/pi-coding-agent', version: '9.9.9' }));
  const binDir = join(root, 'bin');
  mkdirSync(binDir, { recursive: true });
  const link = join(binDir, 'pi');
  symlinkSync(cli, link);

  const got = readManagedPiInstall({ PATH: binDir });
  assert.ok(got, 'a machine whose only pi is a PATH link answered nothing at all');
  assert.equal(got.packageDir, pkgDir, 'the walk from the real target to the package directory did not happen: ' + JSON.stringify(got));
  assert.equal(got.version, '9.9.9', 'the version came from somewhere other than the package that was found: ' + got.version);
  assert.equal(got.readFrom, 'pi found in PATH', 'the answer does not name which reading produced it: ' + got.readFrom);
});

test('a machine with neither a managed install nor a pi in PATH is answered with nothing, not with a composed path', () => {
  const root = scratch();
  const got = readManagedPiInstall({ PATH: root });
  assert.equal(got, null, 'the reading invented an install this machine does not have: ' + JSON.stringify(got));
});
