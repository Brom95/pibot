# Tasks

## 1. The skill holds the shape once

- [ ] 1.1 The skill names the four artifacts, the naming rule, the Verify rule and the copy rule.
      Verify: the installed `SKILL.md` carries all four artifact files with their sections, and each of the
      three rules under a heading of its own; it goes red the moment a rule is cut, because a pointer that
      points at a missing rule points at nothing.
- [ ] 1.2 A rule asked about from anywhere else names the skill instead of repeating the rule.
      Verify: the pointer lines and the pipeline skill's new line carry the skill's name and no copy of the
      rule; it goes red when a second copy of a rule is written down.

## 2. The pointer knows which artifact it is looking at

- [ ] 2.1 An artifact file is told from every other file, and one kind of artifact earns one kind of line.
      Verify: `tasks.md`, `proposal.md` and a `specs/` delta of a live change come back as their kinds; a
      source file, a main spec under `openspec/specs/`, a file of `changes/archive/` and a file outside any
      change come back as nothing; it goes red when a non-artifact earns a line.
- [ ] 2.2 The line is a pointer, not a second copy of the rule.
      Verify: every line names the skill and stays under four hundred characters, and the line for a file
      with no rule of its own is empty; it goes red when the line starts restating the rule it points at.
- [ ] 2.3 One change earns each line once, and the set of what was said is capped.
      Verify: a second touch of the same file of the same change answers nothing while another change and
      another artifact of the same change still answer; past the cap the oldest changes are forgotten and
      the newest stay; it goes red when the reminder repeats or grows without bound.

## 3. The pointer rides on the result that earned it

- [ ] 3.1 The result of the call that touched the file keeps its own content first, and the line comes after.
      Verify: a fake pi fires the call - reading or writing a change's `tasks.md` comes back with its own
      text and one line naming the skill; a read of `bot.go`, an errored call and a call of a tool that
      carries no path come back untouched; structured content of the result survives; it goes red when the
      line lands on a file that did not earn it or displaces what the tool returned.
- [ ] 3.2 A host without an event bus says so once and installs nothing.
      Verify: the activation against a fake host with no subscription method logs one honest line and
      registers nothing; it goes red when the extension fails silently.

## 4. Both travel by the installer

- [ ] 4.1 The skill installs into pi's skills directory, and only when it is asked to.
      Verify: the installer run into a scratch directory leaves `skills/openspec-artifact-writing/` with its
      three files; the skip switch writes nothing; a second run says so without rewriting; a destination file
      that differs is refused without the reader's word and replaced with it; it goes red when the installer
      writes nothing or overwrites the reader's edit.
- [ ] 4.2 The extension installs in the layout pi loads, and never as a file at the top of the directory.
      Verify: the installer's own test names `artifact-hints/index.ts` and its core file in the installed
      tree; it goes red when a module file lands at the top of the extensions directory, which is what makes
      pi refuse to start.
- [ ] 4.3 The daemon installer runs both installers behind its existing skip switch.
      Verify: `install.sh` with `--no-agent-extensions` reaches neither skill nor extension, and the ordinary
      run reaches both; it goes red when a fresh machine gets the tools and not the rules.

## 5. The battery

- [ ] 5.1 The JavaScript suites and the battery pass on the tree this change leaves.
      Verify: `node --test` over the extension and installer tests, the Go battery (gofmt, vet, vet with the
      live tag, `go test ./...`, the architecture guard) and the binary built from a clean tree; each named
      with the count it came back as.
