import sys, collections, datetime

# Read journalctl -o export from stdin, keep the lines that mark agent activity,
# and report the largest gap between consecutive activity marks, grouped by the
# pair of shapes that bordered the gap. This is the measurement the silence bound
# in the pi adapter has to sit above.

stamps = []
cur = None
for line in sys.stdin:
    if line.startswith("__REALTIME_TIMESTAMP="):
        try:
            cur = int(line.split("=", 1)[1]) / 1_000_000.0
        except ValueError:
            cur = None
    elif line.startswith("MESSAGE=") and cur is not None:
        m = line[8:].strip()
        if (" agent event chat=" in m) or ("emit run_block" in m) or ("emit run_start" in m) or ("emit run_end" in m):
            stamps.append((cur, m))

def shape(s):
    if 'type="' in s:
        return s.split('type="', 1)[1].split('"', 1)[0]
    if "emit run_block" in s:
        kind = s.split("kind=", 1)[1].split()[0] if "kind=" in s else "?"
        return "run_block:" + kind
    if "emit run_start" in s:
        return "run_start"
    return "run_end"

count = collections.Counter()
worst = {}
for a, b in zip(stamps, stamps[1:]):
    dt = b[0] - a[0]
    if dt < 0 or dt > 3600:
        continue
    edge = shape(a[1]) + " -> " + shape(b[1])
    count[edge] += 1
    if dt > worst.get(edge, (0, ""))[0]:
        worst[edge] = (dt, a[1][:70] + "  ||  " + b[1][:70])

print("activity marks:", len(stamps))
if stamps:
    t0 = datetime.datetime.fromtimestamp(stamps[0][0]).strftime("%Y-%m-%d %H:%M")
    t1 = datetime.datetime.fromtimestamp(stamps[-1][0]).strftime("%Y-%m-%d %H:%M")
    print("window:", t0, "..", t1)
print()
for edge, (dt, sample) in sorted(worst.items(), key=lambda kv: -kv[1][0])[:15]:
    print("%6.0fs  n=%4d  %s" % (dt, count[edge], edge))
    print("         " + sample)

# The single most useful figure for the bound: the largest gap that begins at a
# turn or run opening (that is a model thinking) and ends at real content.
opens = ("agent_start", "turn_start", "run_start", "message_start")
big = [(dt, e) for e, (dt, _) in worst.items() if e.split(" -> ")[0] in opens]
big.sort(reverse=True)
print("\nlargest wait that begins at an opening event:")
for dt, e in big[:8]:
    print("%6.0fs  %s" % (dt, e))
