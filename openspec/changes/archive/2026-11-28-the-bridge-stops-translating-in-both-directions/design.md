# Design

## Decision 1: the translator leaves the codebase rather than staying switched off

The reader's word on 2026-11-28 was to cancel it and remove it. A service that is installed and switched off keeps
its unit file, its package, its configuration section and its specification alive, and every later run has to
learn again that it does not run. The repository was moved to /home/brom/archive/pi-translator-2026-11-28 rather
than deleted, so the removal is reversible while the project root describes only what the machine has.

Rejected: leaving the translator configured with its service disabled - that is the state this run started from,
and it is what the reader ended.

## Decision 2: six requirements are removed, not reworded into conditionals

The bridge's translation promises all begin from a configuration that names a translator. Rewriting them as
'when a translator is configured, nothing happens' would keep six requirements whose subject cannot occur, and
the archived spec would describe a capability nobody owns. They are removed with a Reason and a Migration line
each, the shape the bridge used on 2026-11-26 when those requirements moved to their own root.

## Decision 3: the configuration-authority requirement keeps its scenario name and changes its body

The paragraph loses the two sentences that treat a translator's settings as a configuration of their own. The
validator requires a MODIFIED block to carry every scenario the current spec holds, under the names it holds
them under, so the scenario named `Moving the translator settings out of the bridge's file is a change, not a
rewrite` keeps its name and its behaviour is restated: a leftover translator section is taken out of the bridge's
own file once, nothing is written anywhere else, and the journal names the file and the removal. Renaming or
dropping it would be refused, and a scenario that promises to write a second file describes a service this
machine no longer has.

Rejected: leaving the requirement untouched - the spec would keep asserting that a translator's settings are read
from a file of their own, which is false from this change on.

## Decision 4: the reader's language stays where it never named a translator

The bridge still knows which language the chat is conducted in, and the reader's own words stay in the chat. Only
the step that rewrote text between the reader and the agent is removed; requirements that speak of the reader's
language without naming a translator are left alone, and a row checks that none of them survived as a hidden call
to a service.