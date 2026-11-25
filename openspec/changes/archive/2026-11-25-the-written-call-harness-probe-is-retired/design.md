# Design

## 1. Retire rather than repair the resolution

The alternative was to teach the probe to find pi through PATH and skip when it cannot find it. That keeps a test
whose value is a duplicate: the same question is answered by `written-call-boundary.test.mjs` through the message
shape the bridge already recognizes, with no import of pi's internals. Keeping the probe would mean keeping a
dependency on file paths of a package this repository does not own - the kind of coupling that broke on the first
machine whose pi was installed differently.

Rejected: making it an opt-in probe behind an environment flag. A duplicate question is not made valuable by
running it less often.

## 2. What stays as the guarantee

The guarantee is not lost: the requirement stands in `run-interruption`, the fixture test asks the boundary, and
the bridge's own side is covered by its Go tests over the whole-message call rule. What is given up is a check of
pi's internal dispatch - and that was never a property of this repository to hold.