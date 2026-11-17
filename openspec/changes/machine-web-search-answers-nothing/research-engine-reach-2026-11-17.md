# Engine reach on this machine, measured 2026-11-17

The numbers below come from one instrument in this repository, `tools/measure/web-engine-sweep.mjs`, run on
this machine between 17:39 and 17:53 UTC. Re-run it with:

```text
node tools/measure/web-engine-sweep.mjs --timeout 12000 "what is a searxng instance"
```

It prints two tables: the sweep the installed search package really runs (its own `autoTextSearch`, with the
package copied out of node_modules because Node will not strip types there), and the same request sent
directly to each engine's endpoint. `web-engine-sweep.test.mjs` beside it pins the readings that were each
confusing alone: an HTTP 200 page the parser finds nothing in, and an HTTP 202 challenge page. The package
under test was pi-unsloth-webtools 0.11.0.

## The sweep the door runs

Two runs, minutes apart, different queries. `results` is what the door would have had to show; `0` with
`EmptySweepError` is what reaches the reader today as the sentence «No results found.».

| engine | run 17:53 results / ms | run 17:54 results / ms | http | bytes | block-lines | signal |
| --- | --- | --- | --- | --- | --- | --- |
| yandex | 5 / 804 | 5 / 846 | 200 | 60509, 58120 | 0 | answered |
| duckduckgo | 0 / 1830 | 0 / 2049 | 202 | 14220, 14218 | 47 | challenge |
| startpage | 0 / 821 | 0 / 675 | 200 | 22085 | 2 | challenge |

The set swept was the one this machine now declares; before the setting was written, the same instrument at
17:39 reported `engine set: none declared in the settings files read; the package would sweep
duckduckgo,startpage` and swept exactly that dead pair.

## The endpoint behind each engine, and the substitutes considered

The probe sends the request the package sends (same URL, same parameters, same method), with one fixed
User-Agent where the package draws a random one per request. `responds` means a healthy page arrived where no
parser was run: the probe never claims what a parser would have made of it.

| engine | role | http | bytes | block-lines | signal |
| --- | --- | --- | --- | --- | --- |
| duckduckgo (html endpoint) | declared | 202 | 14220 | 47 | challenge |
| startpage | declared | 200 | 22085 | 2 | challenge |
| yandex | declared | 200 | 60509 | 0 | responds |
| brave | in the package, render-only | 429 | 79780 | 3 | rate-limited |
| yahoo | in the package, render-only | 500 | 0 | 0 | no-signal |
| ddg-lite | substitute considered | 200 | 23770 | 0 | responds |
| ddg-instant-answer API | substitute considered | 200 | 1252 | 0 | responds, and it is not a web index |
| mojeek | substitute considered | 200 | 5392 | 3 | captcha |
| ecosia | substitute considered | 403 | 4670 | 3 | forbidden |
| marginalia | substitute considered | 200 | 37706 | 0 | responds, no parser written for it here |

## What the readings close

- **DuckDuckGo is closed from this network, and building an own extension on it would inherit the closure.**
  The html endpoint answers the POST the package sends with a 202 challenge page carrying 47 protest lines, in
  every run taken here; `lite.duckduckgo.com/lite/` answers too but its page carries no results this project
  parses; the Instant Answer API answers 200 with 1 252 bytes and is not a web search index. Three of the
  results a later search returned describe the same 202 anomaly challenge from other projects, so this is not
  a quirk of one request.
- **The other public engines measured are not a substitute**: mojeek shows a captcha page, ecosia answers 403
  «not a robot», brave 429, yahoo 500 with an empty body, and marginalia answers but would need a parser this
  repository does not have. A keyed API (Brave Search API, or a self-hosted SearXNG) is the only measured
  route to a second live engine, and buying or hosting one is the reader's decision, not this change's.
- **One live engine is a single point.** yandex answered 5 results in 5 of 5 sweeps across the change
  (478–846 ms), so the reading exists to notice the day it stops: the instrument names the declared set with
  the file and key it came from, and prints per engine what the network said.
- **Keeping the two dead engines in the set costs time, and the cost is visible**: their empty sweeps measured
  1 830 + 821 ms (17:53) and 2 049 + 675 ms (17:54) per query, against 804–846 ms for the sweep that answers.
  They are kept so that a future outage names itself as a dead sweep rather than as an empty internet.

## One correction, recorded because it changed the numbers

The first version of the instrument probed a DuckDuckGo GET and a yandex URL without `web=1` and `searchid`,
which are not the requests the package sends (it POSTs a form to the html endpoint, and sends
`text=<query>&web=1&searchid=<random>` to yandex). Those rows reported DuckDuckGo as `200 / 32 351 bytes /
0 block-lines` — a page that looked merely empty — while the request the door actually sends gets a 202
challenge carrying 47 protest lines. A probe that describes a request the tool never makes describes a tool
that does not exist; `web-engine-sweep.test.mjs` now pins each package engine's probe request against what
`engines.ts` was read to send.
