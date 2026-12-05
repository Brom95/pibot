# Design

## Context

The agent's session store (internal/agent/pi/sessions.go) answers every listing ask by walking the whole
store directory: readFiles reads every .jsonl record file and parseSessionMeta scans each one to its end -
a line-by-line JSON parse - because the newest session name and the last message timestamp are only known
at the file's end. Nothing is cached. The store is wired by value at internal/app/app.go
(SetSessionRecords(agentpi.SessionStore{Dir: ...})), and every screen path pays the walk: the projects
list through MergedProjectDirs, the sessions screen through resolveProjectID and SessionRecords, and the
manage screen through resolveProjectID plus projectIndex - two walks for one press. Measured on the live
store of 2026-12-05 (153 files, 559 MB): one full pass 3.2 s; the journal's press-to-redraw gap 7-11 s
while the Telegram calls themselves return in under a second.

## Decisions

1. **The cache lives in the agent-side store, behind a pointer the value copies share.** SessionStore is a
   value struct, so the cache is a pointer field filled once where the store is constructed; every copy the
   centre and the bridge hold shares the one cache. Rejected: caching at the centre or the bridge - the
   parse is the agent side's knowledge, a reader-side cache still lets every screen's first ask pay the
   full scan, and two readers would hold two caches of one fact.

2. **Invalidation is the record file's own stat: modification time and size.** A record file is appended to
   by the agent and never edited in place, so a file whose mtime and size match the cached parse is the
   file that parse read; a changed file is re-parsed and replaces its entry. Rejected: a time-to-live
   cache - a TTL window is a span in which the menu can list a stale name, and the store holds no clock
   that could reason about one. Rejected: watching the directory - an extra dependency on a fact os.Stat
   already answers.

3. **The manage screen keeps its two reads.** resolveProjectID and projectIndex each read the merged
   project set; with the cache in, the second read is a hit and the measured manage-screen gap falls with
   the first. Rejected: threading one read through both - a wider change through the bridge's resolution
   paths for no measured gain once the cache answers.

4. **The cache holds parsed metas, not file content, and needs no eviction.** A meta is a handful of
   strings and timestamps; the 559 MB is file content the parse discards. The store holds a few hundred
   records at most, so the cache's bound is the store's own size and a record leaves it only by being
   replaced or removed from the store.
