## MODIFIED Requirements

### Requirement: Every arrow a package may cross is stated in this spec

The packages of this module and what each one may import SHALL be stated in this capability's spec, edge by edge,
each with the reason the guard carries for it. The table below is that statement: an import a package declares and
the table does not name fails the arrow check, and an edge the table names that the package no longer declares fails
the audit beside it.

```
| package | may import | the reason this edge is signed for |
| --- | --- | --- |
| internal/contract | nothing in this module | the shared vocabulary is a leaf: it names no layer, so it reaches none |
| internal/agent | internal/contract | 2.1: the generalized agent speaks only the shared vocabulary |
| internal/agent/pi | internal/agent, internal/contract | 3.4: an adapter answers its own abstraction and speaks the shared vocabulary, and names no other side of the boundary |
| internal/ui | internal/contract | 4.1: the presentation abstraction speaks only the shared vocabulary |
| internal/manager | internal/agent, internal/contract, internal/ui | 5.1 and 16.13: the centre drives the agent port, answers the presentation port and speaks the shared vocabulary - and names no implementation (14.5) |
| internal/ui/telegram | internal/agent, internal/contract, internal/manager, internal/telegram, internal/ui | 16.14: internal/telegram is the transport client this side's words travel on, signed by Decision 18; internal/manager is the centre whose ports carry the capabilities this side renders; internal/agent is the generalized agent's vocabulary (16.5, 16.8, 14.3); internal/contract is the shared events and identities; internal/ui is the presentation port whose notices this side draws No concrete agent side, and no settings package - Decision 18 hands the settings in from the wiring |
| internal/config | nothing in this module | configuration is a leaf: it reads a settings file and knows nothing about the layers |
| internal/openspec | nothing in this module | 7.1: the planning reader is a leaf - it reads a project's openspec/ files, names no layer and reaches no package of this module |
| internal/telegram | nothing in this module | the transport client is a leaf: it speaks Telegram's HTTP shapes and nothing else |
| (the module root, the launcher) | internal/app, internal/config | 7.2 reduced the launcher to configuration plus one call; the decisions it used to make live in internal/app |
| internal/app | internal/agent, internal/agent/pi, internal/config, internal/contract, internal/manager, internal/openspec, internal/telegram, internal/ui/telegram | the composition root wires what it is given; 5.5 and 9.3 give it the adapters and the centre to wire. 14.5 opened the first half of that: the root names internal/agent/pi because it is the place that builds the concrete agent side and hands the centre its reading of the agent session records - the shape 14.1 says the wiring holds. 16.10 adds internal/telegram: the root raises the transport client the interface side runs on, because a side that constructs its own transport decides what its own layers are, which is a root's decision and not a side's. 16.14 names internal/ui/telegram in place of the bridge package: the interface side is an adapter now, and naming it is exactly what this row exists for. 8.3 of agent-works-until-the-change-closes adds internal/openspec: the root is the only place allowed to name the planning reader, because it is the only place that maps that reading into the centre's own projection and hands it across the seam - the centre and the bridge name no planning file, and the leaf still reaches nothing |
```

#### Scenario: A package imports past its row

- **WHEN** a production file of a package imports a package this table gives it no row for
- **THEN** the arrow check fails naming the package pair and the reason the table carries for the row it lacks

#### Scenario: A signed edge leaves the tree

- **WHEN** a package stops declaring an import this table names in its row
- **THEN** the audit beside the arrow check fails naming that stale edge together with the reason written beside it,
  and the table is corrected in the same step rather than tidied later

#### Scenario: A package arrives with no row

- **WHEN** a package of this module stands in neither this table nor the transitional half the guard carries
- **THEN** the guard refuses the run naming the package as one nobody has signed for

#### Scenario: The check runs with nothing extra to remember

- **WHEN** the repository's ordinary test command runs over the tree
- **THEN** the arrow checks run with it, because the guard is an ordinary test file at the module root and this
  repository holds no separate build target to invoke
