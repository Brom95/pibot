## Context

The web tools are the third-party package «pi-unsloth-webtools», installed as a pi package. Its search door answers «No results found.» for every query on this machine. The reading that explains it was taken by running the package's own sweep function against each engine it ships, and by probing the engines' endpoints with curl from the same machine in the same minute. The numbers are in the proposal; the shape is: the two default engines are bot-walled from this network, and one shipped-but-opt-in engine answers.

## Goals / Non-Goals

**Goals:**
- The search door answers with results again, by configuration, without forking the third-party code.
- One reading that says, per engine, what this network said back: count, time, status or error.
- The blocked routes are recorded with their measurements, so nobody rebuilds an own extension on a blocked endpoint.

**Non-Goals:**
- Replacing the extension with a project extension.
- Any route around DuckDuckGo's anti-bot response, and any keyed or paid search API: obtaining a key is the reader's decision.
- Changing «web_fetch», which works.

## Decisions

**1. Configure the installed extension; do not fork or replace it.**
The engine set is read from the settings file the extension's own code reads (its «settings.ts» reads the keys «unslothWebTools.engines» or «webSearch.engines» from «~/.pi/agent/settings.json» and from «<cwd>/.pi/settings.json»). Measured through its own sweep: «duckduckgo» EmptySweepError in 1 486 ms, «startpage» EmptySweepError in 918 ms, «yandex» 5 results in 1 131 ms, and the mixed set 5 results in all 5 runs (475–1 061 ms). Alternative rejected: an own extension — it would have to sweep the same endpoints, which are the thing that is blocked.
Consequence: the fix survives upstream updates, and it lands without a restart since the set is read per call; the cost is that an empty sweep of the two dead engines still costs about a second per query before yandex answers.

**2. The instrument drives the extension's own sweep code, not curl.**
Only the package's parser can tell an empty results page from a blocked one, and only its sweep raises the error the door turns into «No results found.». Node refuses type-stripping under node_modules (measured: ERR_UNSUPPORTED_NODE_MODULES_TYPE_STRIPPING), so the instrument copies the installed files to a scratch directory outside node_modules and imports them from there. Alternative rejected: curl probes alone — they returned 200 for startpage and 202 for duckduckgo but could not show that the parser saw no results.
Consequence: the reading measures what the door actually does, and it must re-copy after any extension update; the reading prints the version it copied.

**3. DuckDuckGo is recorded as closed for this network, not worked around.**
Measured from this machine: «html.duckduckgo.com/html/» HTTP 202 with 14 252 bytes and 47 lines matching anomaly/challenge; «lite.duckduckgo.com/lite/» the same 202; «duckduckgo.com/html/» a 302 to the html endpoint; the Instant Answer API answers 200 with 1 252 bytes but is not a web index. Other public engines measured as blocked or unusable: mojeek 200 captcha page, ecosia 403 «not a robot», brave 429, yahoo no connection, google CSE without a key 403. Alternatives rejected: an own DDG-based extension (inherits the block), and scraping engines measured blocked.
Consequence: yandex is the only engine measured to answer from this network, which makes it a single point; the instrument exists so that when it stops answering, the outage is a two-second reading rather than an afternoon of guessing.

## Risks / Trade-offs

[Yandex is one engine] → The declared set keeps the two dead engines in it, so if yandex changes, the instrument still prints the per-engine rows and the outage is visible instead of silent; the note names the keyed APIs that would give a second live engine, as the reader's decision.
[Editing the reader's settings file] → The file is copied aside before the edit, the backup path goes into the note, and the change is one key the extension's own settings command also writes.
[Copying installed code to a scratch dir to measure it] → The copy is made per run and the reading prints what it copied; no build and no edit ever touches the installed package.

## Follow-ups

- A keyed search API (Brave, or a self-hosted SearXNG) would give a second live engine; obtaining or hosting one is the reader's call, and this change deliberately does not decide it.
- Startpage answers 200 with an unparseable page: worth one re-reading after a Lightpanda render, since the extension can render some engines — not built here.
