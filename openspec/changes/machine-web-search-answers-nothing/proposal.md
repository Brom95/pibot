# Proposal

## Why

Rule 4 of this machine's rules says a research step goes beyond the checkout, and the session of 2026-11-17
found out the hard way that the search half of that step does not work here. Four queries were asked in a row and
every one answered `No results found.`:

- "tool description length budget model context MCP tool definitions too many tokens guidance"
- "Anthropic write effective tool descriptions for agents guidance"
- "model context protocol tool description best practices concise"
- "OpenSpec" - a one-word query that cannot honestly return nothing

The same session fetched two pages successfully in the same minutes:
`https://www.anthropic.com/engineering/writing-tools-for-agents` (22 405 characters, dated 2025-09-11) and
`https://platform.claude.com/docs/en/agents-and-tools/tool-use/implement-tool-use` (15 531 characters). So the
network and the fetch half are alive, and the search half is dead. A shell read of the environment named no search
provider variable at all: `env | grep -iE 'search|brave|perplexity|serper|tavily|bing'` returned nothing.

The cost is not an idle tool. "No results found." is the same sentence for two very different facts - the provider
is not configured on this machine, and the world contains nothing about my question. An agent that cannot tell them
apart writes down a negative finding it never measured, and the session proceeds on a research step that did not
happen.

## What Changes

- The dead search path is diagnosed on this machine: which provider `web_search` reaches, what it was configured
  with, and why it returns an empty answer list rather than an error. The diagnosis is quoted from the machine (a
  run of the tool, the provider configuration read, and what the provider itself answers), not inferred.
- The machine is given a working search path: the provider configured and its key supplied by the reader's hand, or
  the search step declared absent, with the machine's own guidance saying so where the guidance is read (the rules
  file and, if the harness allows it, the skill that carries rule 4).
- A failed search is answered as a failure. Whatever this machine ends up offering, an empty result set and a
  refused or unconfigured search are distinguishable in the answer an agent reads, with the reason named. A
  one-word query returning nothing is treated as evidence of a dead path, not as a finding.

## Capabilities

### New Capabilities

- `machine-research-step`: a session on this machine can ask the internet a question and get an answer it can trust,
  and when the internet cannot be asked, the answer says so in words that cannot be mistaken for an empty result.
  The delta file for this capability is written when the diagnosis says which of the two repairs - a configured
  provider or a declared absence - the machine actually gets.

### Modified Capabilities

None. The search tool itself belongs to the harness, which this repository does not patch; what this change owns is
the machine's configuration of it and the honesty of what a session reads back.

## Impact

- The machine's harness configuration for the search provider, including any key: supplying it is the reader's act,
  not this repository's, and the change records that boundary rather than crossing it.
- `tools/agent-rules/AGENTS.md` (and its installed copy): rule 4 promises a research step; if the search path is
  absent on this machine, the rule must say how to satisfy it (fetch a named source, or state that the search was
  not available), so a later session does not report an unsearched question as searched.
- No Go code in the bridge. No claim about the harness's own source: the repository ships no code that runs inside
  the harness process, and the `harness-boundary` capability guards exactly that seam.
