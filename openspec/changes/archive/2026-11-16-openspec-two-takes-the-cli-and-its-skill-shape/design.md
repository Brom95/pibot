# Design

## 1. The upgrade comes before the door that reads the CLI

The artifact-writing door of `artifacts-are-written-through-the-tool` feeds itself the CLI's own guidance for an
artifact kind, and 2.0.0 changes what that guidance returns for a wrapped task row. Rejected: build the door on 1.16.1
and upgrade afterwards - the door would have been measured against answers that stop being true the week it ships, and
its rows' evidence would quote an old CLI's numbers. Rejected too: upgrading mid-row - the version pair is what a row
of this change quotes, and a pair quoted around a partially built door says nothing about either.

## 2. The shared-skill shape is declined, not ignored

2.0 writes one copy of its skills into `.agents/skills/` and links it for each tool. This project's rules already say
the opposite: the tool surface is the surface, a root opened through the door configures no agent instruction files,
and the repository's own skills (`openspec-pipeline`, `openspec-artifact-writing`, `review-agent-tools`) carry this
machine's rules, which the CLI's skills do not. Rejected: take the CLI's skills as well - two surfaces answering the
same question is how an agent ends up at a hand-written recipe while a door holds the same rule, and this repository
has already removed such duplicates once. Rejected: treat the CLI's skill files as a threat to be deleted - they are
the CLI's own files, and where they exist they stay the CLI's to manage.

## 3. Every remembered path is re-read from the new install

The artifact templates live under `~/.local/share/openspec/binary-schemas/<build-hash>/spec-driven/templates/`. The
hash is a property of the installed build, so a path quoted into an answer, a test or a script before the upgrade
resolves to nothing after it. The rows of this change ask the door for those paths again and read them from disk.
Rejected: patching the remembered hash in place - it makes a wrong path look valid until the next build changes it
again.

## 4. The reader's config is not this project's to rewrite

`delivery: "both"` and the `workflows` list live in the machine's own config file; 2.0 retires the effect of
`delivery` but still accepts the key. The rows quote it as it stands. Rejected: editing the config to "clean up" -
the file records how this machine was set up, and the CLI's own upgrade path for it is `openspec update`, which this
project does not run in the reader's home directory.

## 5. The upgrade is quoted as a pair of versions, never as "updated"

Every answer about the install carries the installed version, its build date, the newest upstream release and the age
of those facts. A row's evidence quotes the pair before and after. Rejected: a row that says "openspec was updated to
2.0.0" - the pair and the dates are what let the next session tell whether a remembered behaviour belongs to the old
CLI or the new one, which is exactly the confusion this change exists to prevent.
