# Tasks

## 1. A door count that says which reading produced it

- [ ] 1.1 The session reading answers the door question with counts, or says what it cannot see
  Verify: the scanner run over a session record quoted from a live codemode-only run prints, in its planning-pair section, either door counts above zero or a line saying the outer counts cannot see doors and naming the reading that can; read it fail first at today's answer, which printed 0 door calls and 0 shell readings over the window and the whole session.
- [ ] 1.2 The inside reading sends the next reader to a path that exists
  Verify: the path printed in the script's own usage block opens from the repository root and names the file it claims; read it fail first at the usage line that says tools/measure/wrapper-call-scan.py, a directory this repository has not held since the readings moved (commit ada0c43 follows that move).
- [ ] 1.3 The specification says which reading a door count came from
  Verify: the delta's MODIFIED requirement, copied whole from the base, names the reading a door count is taken from, and re-running both readings over one live record prints its two answers side by side, each labelled with the reading that produced it; read it fail first where the base lets a bare door count stand without naming its reader.
- [ ] 1.4 The change measured over a live session, both readings named
  Verify: run against a live record from this machine: the inside reading quotes wrapper-call count, door-call count and dead-script rate in its own words, the outside reading's door line either agrees with those numbers or states what it cannot see, and `node --test tools/agent-measure/` prints its pass counts with no failures; read it fail first where the outside reading still answers zero where the inside one answers thousands.