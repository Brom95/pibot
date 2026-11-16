# Design

1. Where the holder's name comes from. The extension asks pi's own session manager for the id of the session it is
   running in, and falls back to the environment only as the second name. The environment variable is what pi hands
   a tool's subprocess, so the process that was restarted mid-session had nothing in it - measured 2026-11-16 in
   the goal of `render-agent-markdown-whole-in-telegram`, which stayed `paused` across two restarts for that reason
   alone. The session manager is asked where the extension is wired, not inside the core: the core stays a pure
   document reader with no knowledge of pi.

2. An active goal with no name is written, not refused. The refusal made an unreachable state out of a transport
   detail, so the goal now goes active with an empty holder and the answer states that plainly: "held by an unnamed
   session". A later call that can name the session fills the holder in, because the holder of a live active goal is
   rewritten by every goal write.

3. Who moves the goal, and when. Only the calls that advance a change's work move it: closing a row and lifting a
   block. Reading the next row does not write. A change with open rows still declared blocked keeps its goal where
   it is, because a row nobody can close is a real end to the work from this side, and the answer names those rows
   so the caller sees why the state did not move.
