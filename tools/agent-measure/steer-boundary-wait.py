#!/usr/bin/env python3
"""Read how long a reader's text waits between being handed to a run and the turn that reads it.

The reading pairs two journal records of one daemon: the hand-over line the centre writes when it puts a
reader's text in front of a run that is already going, and the first block line of the next assistant turn,
which is the first thing the agent says after it read that text. The numbers are what the chat cannot show:
the reader sees his message accepted and sees the agent go on working, and nothing in between tells him how
long the agent sat on his words before using them.

Run it against a unit's journal:

    tools/agent-measure/steer-boundary-wait.py --unit pibot.service --since '7 days ago'

The unit, the window and both patterns are arguments, because the same reading answers any unit on any
machine: --handover and --boundary take regular expressions matched against the journal line. The reading
prints count, median, p90 and max in seconds; --samples prints the pairs behind them. A record
that names the wait in its own text is read the other way: --wait-record takes its pattern and the
reading reports the seconds it states, pairing nothing. Row 1.3 of
reader-text-joins-the-run-at-the-nearest-boundary.

The first line doubles as the tool's own description.
"""

import argparse
import json
import re
import subprocess
import sys
from datetime import datetime

DESCRIPTION_LINES = (__doc__ or "").splitlines()


def journal_lines(unit, since, until):
    cmd = [
        'journalctl', '--user', '-u', unit, '--no-pager', '-o', 'json',
        '--output-fields', '__REALTIME_TIMESTAMP,MESSAGE',
    ]
    if since:
        cmd += ['--since', since]
    if until:
        cmd += ['--until', until]
    out = subprocess.run(cmd, capture_output=True, text=True)
    if out.returncode != 0:
        raise SystemExit(f"journalctl for {unit} failed: {out.stderr.strip()}")
    rows = []
    for line in out.stdout.splitlines():
        try:
            rec = json.loads(line)
            stamp = int(rec.get('__REALTIME_TIMESTAMP', ''))
        except (ValueError, TypeError):
            continue
        msg = rec.get('MESSAGE', '')
        if isinstance(msg, list):
            msg = ' '.join(str(part) for part in msg)
        rows.append((stamp, str(msg)))
    return rows


def percentiles(values):
    ordered = sorted(values)

    def at(fraction):
        index = int(round(fraction * (len(ordered) - 1)))
        return ordered[max(0, min(index, len(ordered) - 1))]

    return at(0.5), at(0.9), ordered[-1]


NAMED_WAIT = re.compile(r'\s(\d+(?:\.\d+)?)s\b')


def report_named_waits(rows, args):
    """Report the waits a journal record already names in its own text. The centre writes such
    a record once it knows both ends of the wait, so pairing two records here would only re-measure
    what the record states.
    """
    record = re.compile(args.wait_record)
    print(f"unit: {args.unit}  window asked: {args.since!r} until {args.until!r}")
    if args.bounds and rows:
        first = datetime.fromtimestamp(rows[0][0] / 1_000_000).strftime('%Y-%m-%d %H:%M:%S')
        last = datetime.fromtimestamp(rows[-1][0] / 1_000_000).strftime('%Y-%m-%d %H:%M:%S')
        print(f"window read: {first} .. {last}")
    print(f"record naming the wait: {args.wait_record}")
    named = []
    for _, line in rows:
        if not record.search(line):
            continue
        found = NAMED_WAIT.search(line)
        if found is not None:
            named.append((float(found.group(1)), line.strip()[:90]))
    print(f"lines read: {len(rows)}  records naming a wait: {len(named)}")
    if not named:
        print('no matched record names a wait in this window')
        return 1
    values = [seconds for seconds, _ in named]
    median, p90, maximum = percentiles(values)
    print(f"seconds named by the records themselves: median {median:.1f}  p90 {p90:.1f}  max {maximum:.1f}")
    if args.samples:
        for seconds, line in named:
            print(f"  {seconds:8.1f}s  {line}")
    return 0


def main():
    parser = argparse.ArgumentParser(description=DESCRIPTION_LINES[0] if DESCRIPTION_LINES else '')
    parser.add_argument('--unit', default='pibot.service', help='journal unit to read')
    parser.add_argument('--since', default='7 days ago', help='journalctl window start: \'7 days ago\', or an absolute time like \'2026-11-12 07:00:00\'')
    parser.add_argument('--until', default='', help='journalctl window end; an absolute time pins the window, so a before-and-after pair can be compared')
    parser.add_argument('--bounds', action='store_true', help='print the first and last journal line read, so the window is named in the numbers')
    parser.add_argument('--handover', default=r"pibot: chat \d+: the reader's text joined the run in flight",
                       help='regular expression for the hand-over record; the centre prefix is part of it, so a thinking block that quotes the sentence is not counted as a hand-over')
    parser.add_argument('--boundary', default=r'emit run_block .*kind=(thinking|answer)',
                       help='regular expression for the first record of the turn that read the text')
    parser.add_argument('--samples', action='store_true', help='print the pairs behind the numbers')
    wait_record_default = r"pibot: chat=\d+ the reader's text was read at the opening of a turn"
    parser.add_argument('--wait-record', nargs='?', const=wait_record_default, default='', metavar='PATTERN',
                       help=f'read the seconds a record names in its own text instead of pairing two records; bare reads the centre record about a reader text read at the opening of a turn ({wait_record_default})')
    args = parser.parse_args()

    handover = re.compile(args.handover)
    boundary = re.compile(args.boundary)
    rows = journal_lines(args.unit, args.since, args.until)
    if args.wait_record:
        return report_named_waits(rows, args)
    waits = []
    pairs = []
    for index, (stamp, message) in enumerate(rows):
        if not handover.search(message):
            continue
        for later_stamp, later_message in rows[index + 1:]:
            if boundary.search(later_message):
                seconds = (later_stamp - stamp) / 1_000_000
                waits.append(seconds)
                pairs.append((seconds, message.strip()[:70], later_message.strip()[:70]))
                break

    print(f"unit: {args.unit}  window asked: {args.since!r} until {args.until!r}")
    if args.bounds and rows:
        first = datetime.fromtimestamp(rows[0][0] / 1_000_000).strftime('%Y-%m-%d %H:%M:%S')
        last = datetime.fromtimestamp(rows[-1][0] / 1_000_000).strftime('%Y-%m-%d %H:%M:%S')
        print(f"window read: {first} .. {last}")
    print(f"handover pattern: {args.handover}")
    print(f"boundary pattern:  {args.boundary}")
    matched = sum(1 for _, message in rows if handover.search(message))
    print(f"lines read: {len(rows)}  hand-overs matched: {matched}  paired to a boundary: {len(waits)}")
    if not waits:
        print('no hand-over was paired to a boundary in this window')
        return 1
    median, p90, maximum = percentiles(waits)
    print(f"seconds from hand-over to the turn that read it: median {median:.1f}  p90 {p90:.1f}  max {maximum:.1f}")
    if args.samples:
        for seconds, first, second in pairs:
            print(f"  {seconds:8.1f}s  {first}  =>  {second}")
    return 0


if __name__ == '__main__':
    sys.exit(main())
