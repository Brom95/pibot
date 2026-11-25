#!/usr/bin/env node
// A hand tool, and the standing measurement row 3.1 of a-run-stops-narrating-a-turn-it-never-had
// installed: how often the local model narrates about instructions it was never given - the
// «my previous thinking is essentially empty», «Understood. I will follow these instructions» kind of
// thinking block.
//
//   node tools/agent-measure/thinking-narration-scan.mjs --sessions <dir> [--since <YYYY-MM-DD>]
//
// It answers four things for the window it read: the thinking blocks it read, how many carry a marker,
// the rate per checkpoint per 1000 thinking blocks (a clean checkpoint is named with its zero), and what
// each marked block followed - a tool result, a message of the reader's, or a notice the harness added.
//
// Reads only. Writes nothing, so `git status --porcelain` and the session store are byte-identical after
// a run. thinking-narration-scan.test.mjs beside it pins the classifiers.

import fs from 'node:fs';
import path from 'node:path';

const MARKERS = [
  'previous thinking',
  'Understood. I will follow these instructions',
  'audit tool',
  'Explore, general-purpose, Plan',
  '/home/alex/projects/webapp',
];

function argValue(argv, name) {
  const i = argv.indexOf(name);
  return i >= 0 && i + 1 < argv.length ? argv[i + 1] : '';
}

function walk(dir, out) {
  for (const name of fs.readdirSync(dir)) {
    const p = path.join(dir, name);
    const st = fs.statSync(p);
    if (st.isDirectory()) walk(p, out);
    else if (name.endsWith('.jsonl')) out.push(p);
  }
}

function isThinkingBlock(block) {
  return !!block && (block.type === 'thinking' || block.type === 'reasoning');
}

function blockText(block) {
  return String(block.thinking || block.text || block.content || '');
}

// The shape a marked block answered to. It matters more than the marker itself: 110 of the 115 marked
// blocks measured on 2026-11-25 followed a tool result, and 5 followed a message of the reader's - so the
// narration is about the machine's own traffic, not about what the reader sent.
function followedShape(messages, index) {
  for (let j = index - 1; j >= 0; j--) {
    const m = messages[j];
    if (!m || m.role === 'assistant') continue;
    if (m.role === 'toolResult' || m.role === 'tool') return 'followed a tool result';
    if (m.role === 'system') return 'followed a harness notice';
    if (m.role === 'user') return m.customType ? 'followed a harness notice' : 'followed a reader message';
    return 'followed ' + m.role;
  }
  return 'followed nothing';
}

function scan(files, since) {
  const perCheckpoint = new Map();
  const shapes = new Map();
  const markers = new Map(MARKERS.map((m) => [m, 0]));
  let filesRead = 0, thinking = 0, marked = 0, markedChars = 0;
  for (const file of files) {
    const messages = [];
    let model = 'unknown';
    let stamp = '';
    for (const line of fs.readFileSync(file, 'utf8').split('\n').filter(Boolean)) {
      let entry;
      try { entry = JSON.parse(line); } catch { continue; }
      if (entry.type === 'model_change' && entry.modelId) model = entry.modelId;
      if (entry.type === 'session' && entry.timestamp) stamp = entry.timestamp;
      if (entry.type === 'message' && entry.message) messages.push({ ...entry.message, timestamp: entry.timestamp || '' });
    }
    if (since && stamp && stamp.slice(0, 10) < since) continue;
    filesRead++;
    const counts = perCheckpoint.get(model) || { thinking: 0, marked: 0 };
    for (let i = 0; i < messages.length; i++) {
      const m = messages[i];
      if (m.role !== 'assistant' || !Array.isArray(m.content)) continue;
      let hit = false;
      for (const block of m.content) {
        if (!isThinkingBlock(block)) continue;
        thinking++;
        counts.thinking++;
        const text = blockText(block);
        const matched = MARKERS.filter((mk) => text.includes(mk));
        if (!matched.length) continue;
        hit = true;
        marked++;
        markedChars += text.length;
        for (const mk of matched) markers.set(mk, (markers.get(mk) || 0) + 1);
      }
      if (hit) {
        counts.marked++;
        const shape = followedShape(messages, i);
        shapes.set(shape, (shapes.get(shape) || 0) + 1);
      }
    }
    perCheckpoint.set(model, counts);
  }
  return { filesRead, thinking, marked, markedChars, perCheckpoint, shapes, markers };
}

function main() {
  const argv = process.argv.slice(2);
  const sessions = argValue(argv, '--sessions') || '/home/brom/.pi/agent/sessions';
  const since = argValue(argv, '--since');
  if (!fs.existsSync(sessions)) {
    console.error('no session store at ' + sessions);
    process.exit(1);
  }
  const files = [];
  walk(sessions, files);
  const r = scan(files, since);
  console.log('window: ' + (since ? 'sessions started since ' + since : 'every session record') + ' in ' + sessions);
  console.log('session files read: ' + r.filesRead);
  console.log('thinking blocks read: ' + r.thinking);
  console.log('marked thinking blocks: ' + r.marked + ' (' + r.markedChars + ' characters)');
  for (const [marker, count] of r.markers) console.log('marker ' + JSON.stringify(marker) + ' = ' + count);
  const rows = [...r.perCheckpoint.entries()].sort((a, b) => {
    const rate = (e) => e[1].marked / Math.max(1, e[1].thinking);
    return rate(b) - rate(a);
  });
  for (const [model, c] of rows) {
    const rate = (1000 * c.marked / Math.max(1, c.thinking)).toFixed(1);
    console.log(model + ': marked ' + c.marked + ' of ' + c.thinking + ' thinking blocks = ' + rate + ' per 1000');
  }
  for (const [shape, count] of [...r.shapes.entries()].sort((a, b) => b[1] - a[1])) console.log(shape + ': ' + count);
}

main();
