# Tasks

## 1. The rules text every process of this machine reads

- [ ] 1.1 1.1 Rule 3 of the machine rules names what an analysis must do with what the session already used.
  Verify: `./install.sh --check` answers for the machine-wide rules file the same verdict it gives when source and copy agree, and the installed rule 3 carries the five words - kept, reworked, narrowed, widened, retired. This is a measurement read from a command, not a test, and the evidence quotes the verdict.
## 2. The checklist a tool review is worked through

- [ ] 2.1 2.1 The review-agent-tools checklist examines what the session already used before it proposes anything new.
  Verify: Reading the skill's own file rather than a test: the five words kept, reworked, narrowed, widened, retired appear in tools/agent-skills/review-agent-tools/SKILL.md (grep counts at least one), and the installed copy under ~/.pi/agent/skills/review-agent-tools/ is byte-identical to the source (md5 of both quoted). A measurement, not a test.