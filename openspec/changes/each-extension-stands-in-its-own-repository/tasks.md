# Tasks

## 1. The separated repositories exist and stand on their own

- [ ] 1.1 pi-workbench holds the workbench unit, the OpenSpec and review skills, the measures and their tests
  Verify: bun test --timeout 30000 over the new repository's own suite goes red first against a tree that still holds the unit inside pibot (the suite path does not exist) and green after the move, with the same number of cases it had before minus the cases that merged; a grep over the moved sources names neither pibot nor the bridge.

- [ ] 1.2 pi-translator holds the service installer, its unit file, a door over the service and its test
  Verify: bun test tools/../pi-translator/installer.test.mjs and the door's test go red first on the missing repository and green after it; the door answers a translation asked of the installed service and names the service state, and no file of the repository names pibot.

- [ ] 1.3 Each separated repository is its own OpenSpec root and a registered store
  Verify: openspec_project { action: "stores" } names both new stores, and openspec_query { action: "changes", args: { store: <id> } } reads each repository's own changes; before the row the same answer names no store.

## 2. The install is the harness's own

- [ ] 2.1 pibot installs the bridge and the bridge's own unit, and nothing else
  Verify: bash tools/agent-extensions/install.sh --check answers a line for the bridge unit and no line for the units that left, and bash install.sh --check exits 0 with no step writing a workbench file; red first: the same check today answers eight lines over two units.

- [ ] 2.2 The separated packages are declared with the harness's own package command
  Verify: pi list names pi-workbench and pi-translator beside the bridge package, and the harness's extension-discovery directory holds no unit either installer wrote; red first: pi list names four packages and neither name is among them (measured 2026-11-26).

- [ ] 2.3 The retired copy-installers go away and the surface map reads the declared packages
  Verify: tools/agent-skills/install.sh and the workbench half of tools/agent-extensions/install.sh are gone with their installer-test cases, and the surface map answers the declared package of each unit instead of a copy line - red first: installer.test.mjs still asserts the eight copy lines of two units.

## 3. The surface reads what stands apart
- [ ] 3.1 The mode message counts the doors of every declared unit
  Verify: tools/agent-extensions' surface test gains the case that fails while the composition counts only the doors of the unit that composes it, over a machine whose listing names three packages; green after the composition reads the declared units.