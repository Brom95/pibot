#!/usr/bin/env python3
"""Read one pi session record when every tool call goes through one wrapper.

In codemode-only mode the model is shown one tool: the wrapper script. The doors it really called - the
project's own, the shell, the reader's question door - live inside the script text, so a reading that counts
the outer calls prints one bucket and concludes that the project's doors were never touched. This reading
goes inside: it counts the doors called inside the scripts, names the scripts that died and the error each
died on, and puts the time each script held the run next to the doors it carried.

    tools/agent-measure/wrapper-call-scan.py SESSION.jsonl [--top 12] [--show-failures]

Reads only. Writes nothing.
"""

import argparse
import json
import re
import sys
from collections import Counter

INNER_CALL = re.compile(r"\btools\.([A-Za-z_][A-Za-z0-9_]*)\s*\(")
SCRIPT_ERROR = re.compile(r"Script error:\s*(.{0,90})", re.S)
WRAPPER = 'codemode'


def read_entries(path):
    """Yield the session's own entries; a line that is not JSON is named and skipped."""
    try:
        with open(path, encoding='utf-8', errors='replace') as handle:
            for number, line in enumerate(handle, 1):
                line = line.strip()
                if not line:
                    continue
                try:
                    yield json.loads(line)
                except ValueError:
                    print(f'line {number} is not JSON and was skipped', file=sys.stderr)
    except OSError as error:
        raise SystemExit(f'the session record could not be read: {error}') from error


def blocks_of(message):
    content = message.get('content')
    if isinstance(content, str):
        return [{'type': 'text', 'text': content}]
    if isinstance(content, list):
        return [block for block in content if isinstance(block, dict)]
    return []


def result_text(message):
    parts = []
    for block in blocks_of(message):
        text = block.get('text') or block.get('content') or ''
        if isinstance(text, list):
            text = json.dumps(text)
        parts.append(str(text))
    return '\n'.join(parts)


def scan(path, top, show_failures):
    outer = Counter()
    inner = Counter()
    inner_died = Counter()
    failures = Counter()
    slowest = []
    windows = []
    tokens = Counter()
    calls = 0
    wrapper_calls = 0
    wrapper_died = 0
    seconds = 0.0
    in_window = {'calls': 0, 'died': 0, 'tokens': Counter()}
    script_of = {}

    for entry in read_entries(path):
        message = entry.get('message') or entry
        role = message.get('role')
        usage = message.get('usage') or {}
        for key in ('input', 'output', 'cacheRead', 'cacheWrite'):
            value = usage.get(key) or 0
            tokens[key] += value
            in_window['tokens'][key] += value

        if role == 'user':
            text = ' '.join(block.get('text', '') for block in blocks_of(message)).strip()
            if text:
                windows.append(in_window)
                in_window = {'calls': 0, 'died': 0, 'tokens': Counter()}
        elif role == 'assistant':
            for block in blocks_of(message):
                if block.get('type') != 'toolCall':
                    continue
                name = block.get('name', '?')
                outer[name] += 1
                calls += 1
                in_window['calls'] += 1
                if name != WRAPPER:
                    continue
                wrapper_calls += 1
                source = json.dumps(block.get('arguments') or {})
                doors = INNER_CALL.findall(source)
                for door in doors:
                    inner[door] += 1
                script_of[block.get('id', '')] = doors
        elif role == 'toolResult':
            call_id = message.get('toolCallId', '')
            if message.get('toolName') != WRAPPER or call_id not in script_of:
                continue
            duration = (message.get('durationMs') or 0) / 1000.0
            seconds += duration
            doors = script_of[call_id]
            slowest.append((duration, len(doors), Counter(doors).most_common(3)))
            if message.get('isError'):
                wrapper_died += 1
                in_window['died'] += 1
                found = SCRIPT_ERROR.search(result_text(message))
                label = ' '.join((found.group(1) if found else 'unlabelled').split())[:90]
                failures[label] += 1
                for door in doors:
                    inner_died[door] += 1
    windows.append(in_window)

    print(f'file: {path}')
    print(f'tool calls the model made: {calls}  of which the wrapper: {wrapper_calls}')
    for name, count in outer.most_common(top):
        if name != WRAPPER:
            print(f'  outside the wrapper: {name} {count}')
    print(f'door calls read out of the wrapper scripts: {sum(inner.values())}')
    for name, count in inner.most_common(top):
        died = inner_died.get(name, 0)
        print(f'  {name:22} {count:4}   in scripts that died: {died}')
    print(f'wrapper scripts that died: {wrapper_died} of {wrapper_calls}', end='')
    print(f'  ({100.0 * wrapper_died / wrapper_calls:.1f}%)' if wrapper_calls else '')
    for text, count in failures.most_common(top):
        print(f'  {count:3}  {text}')
    if show_failures:
        for text, count in failures.most_common():
            print(f'  failure x{count}: {text}')
    print(f'wrapper wall time: {seconds:.0f}s total')
    slowest.sort(reverse=True)
    print('the ten scripts that held the run longest:')
    for duration, door_count, common in slowest[:10]:
        carried = ', '.join(f'{name} {count}' for name, count in common)
        print(f'  {duration:7.1f}s  {door_count:3} door call(s)  {carried}')
    print('tokens: ' + '  '.join(f'{key} {tokens[key]}' for key in ('input', 'output', 'cacheRead', 'cacheWrite')))
    print('windows between reader messages: calls, died, cache read')
    for window in windows:
        print(f"  {window['calls']:4} calls, {window['died']:2} died, cacheRead {window['tokens']['cacheRead']}")
    return 0


def main():
    doc = __doc__ or ''
    parser = argparse.ArgumentParser(description=doc.splitlines()[0] if doc else '')
    parser.add_argument('session', help='a pi session JSONL file')
    parser.add_argument('--top', type=int, default=12, help='how many names to print per section')
    parser.add_argument('--show-failures', action='store_true', help='print every failure label, not the top ones')
    args = parser.parse_args()
    return scan(args.session, args.top, args.show_failures)


if __name__ == '__main__':
    sys.exit(main())

