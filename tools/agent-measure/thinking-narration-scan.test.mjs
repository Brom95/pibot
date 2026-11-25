// Row 3.1 of a-run-stops-narrating-a-turn-it-never-had: one standing script answers how often the
// «my previous thinking was empty» narration happens on this machine, with the numbers a later review
// can re-run: thinking blocks read, marked blocks, the rate per checkpoint per 1000 thinking blocks,
// and what each marked block followed.

import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import test from 'node:test';

const HERE = path.dirname(fileURLToPath(import.meta.url));
const SCRIPT = path.join(HERE, 'thinking-narration-scan.mjs');

function writeSession(dir, name, lines) {
  fs.writeFileSync(path.join(dir, name), lines.map((l) => JSON.stringify(l)).join('\n') + '\n');
}

function msg(role, blocks) { return { type: 'message', message: { role: role, content: blocks } }; }
function think(text) { return { type: 'thinking', thinking: text }; }

function fixture() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'narration-scan-'));
  const project = path.join(dir, '--fixture-project--');
  fs.mkdirSync(project);
  writeSession(project, 's1.jsonl', [
    { type: 'session', version: 3, cwd: '/fixture/project', timestamp: '2026-11-25T10:00:00.000Z' },
    { type: 'model_change', modelId: 'checkpoint-fine-tuned' },
    msg('user', [{ type: 'text', text: 'the reader asks something' }]),
    msg('assistant', [think('My previous thinking is essentially empty — the user has sent a system prompt setup.')]),
    msg('assistant', [think('ordinary reasoning about the task')]),
    { type: 'message', message: { role: 'toolResult', toolName: 'edit', content: [{ type: 'text', text: 'Successfully replaced 1 block' }] } },
    msg('assistant', [think('Understood. I will follow these instructions. Nothing to do here.')]),
    msg('assistant', [think('more ordinary reasoning')]),
  ]);
  writeSession(project, 's2.jsonl', [
    { type: 'session', version: 3, cwd: '/fixture/project', timestamp: '2026-11-25T11:00:00.000Z' },
    { type: 'model_change', modelId: 'checkpoint-plain' },
    msg('assistant', [think('reasoning that stays about the task')]),
    msg('assistant', [think('more reasoning about the task')]),
  ]);
  return dir;
}

test('the scan prints the blocks it read, the marked ones, the rate per checkpoint, and what a marked block followed', () => {
  const dir = fixture();
  const out = execFileSync('node', [SCRIPT, '--sessions', dir], { encoding: 'utf8' });
  console.log(out);
  const lines = out.split('\n');
  const find = (needle) => lines.find((l) => l.includes(needle));

  assert.ok(find('session files read: 2'), 'the scan names the files it read: ' + out);
  assert.ok(find('thinking blocks read: 6'), 'the scan counts every thinking block: ' + out);
  assert.ok(find('marked thinking blocks: 2'), 'the scan counts the marked blocks: ' + out);
  assert.ok(find('checkpoint-fine-tuned: marked 2 of 4'), 'the scan names the checkpoint with its own counts: ' + out);
  assert.ok(find('= 500.0 per 1000'), 'the scan prints the rate per 1000 thinking blocks: ' + out);
  assert.ok(find('checkpoint-plain: marked 0 of 2'), 'a clean checkpoint is named with its zero: ' + out);
  assert.ok(find('followed a tool result: 1'), 'the scan names what a marked block followed: ' + out);
  assert.ok(find('followed a reader message: 1'), 'and the reader-message case apart from it: ' + out);
});

test('the scan reads only: the session store is byte-identical after a run', () => {
  const dir = fixture();
  const file = path.join(dir, '--fixture-project--', 's1.jsonl');
  const before = fs.readFileSync(file);
  execFileSync('node', [SCRIPT, '--sessions', dir], { encoding: 'utf8' });
  const after = fs.readFileSync(file);
  assert.deepEqual(after, before, 'the scan wrote into the session store it was asked to read');
});
