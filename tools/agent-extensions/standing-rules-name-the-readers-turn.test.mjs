// Row 4.1 of a-run-stops-narrating-a-turn-it-never-had: the standing machine rules name the boundary the
// «my previous thinking was empty» narration misreads. Measured 2026-11-25 with
// tools/agent-measure/thinking-narration-scan.mjs: 111 of 117 marked thinking blocks follow a tool result and 5
// follow a message of the reader's, so the sentence the run needs is the one about what a tool result is.

import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';

import { standingMachineRules } from './workbench.ts';

const HERE = path.dirname(fileURLToPath(import.meta.url));

// The bound is read from the file that keeps it, rather than copied here where it can age.
function standingBound() {
  const text = fs.readFileSync(path.join(HERE, 'tool-surface-budget.test.mjs'), 'utf8');
  const m = text.match(/const STANDING_BOUND = (\d+);/);
  assert.ok(m, 'no STANDING_BOUND found in tool-surface-budget.test.mjs to measure against');
  return Number(m[1]);
}

test('the standing rules say a tool result is not the reader turn', () => {
  const standing = standingMachineRules();
  assert.ok(/not a turn of the reader/.test(standing), 'the standing text never says what a tool result and a harness notice are not: ' + standing.slice(0, 200));
  assert.ok(/tool result/.test(standing), 'the standing text does not name a tool result: ' + standing.slice(0, 200));
});

test('the standing rules say what a run owes when it finds no earlier reasoning of its own', () => {
  const standing = standingMachineRules();
  assert.ok(/no earlier reasoning/.test(standing), 'the standing text names no case of an empty own history');
  assert.ok(/one sentence|once/.test(standing), 'and it does not name what the run does about it');
});

test('the standing text stays inside the bound the surface check keeps', () => {
  const standing = standingMachineRules();
  const bound = standingBound();
  console.log('STANDING MACHINE RULES with the boundary sentence: ' + standing.length + ' characters against the bound ' + bound);
  assert.ok(standing.length <= bound, 'the standing text sends ' + standing.length + ' characters against the bound ' + bound);
});
