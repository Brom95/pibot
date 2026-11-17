## 1. The instrument that reads prose the way an editor does

- [ ] 1.1 A hand instrument reads prose the way an editor marks it
  Verify: node --test over the instrument's own test file answers `fail 0` after a red run naming the missing instrument; then the instrument run over the report pair of this change prints, for each text, the sentence count, the longest sentence in words, the share of sentences above 25 words, and one line per tell family with its count and the lines it matched; the character count comes last under a line saying it is context, not a score

## 2. What the research gave and what the pair proves

- [ ] 2.1 A dated research note names the sources and what each contributed
  Verify: a measurement rather than a test: the note names four sources with the date they were read and one line each on what they contributed, and every tell family the instrument counts traces back to a line in that note or to this machine's own vocabulary

- [ ] 2.2 One real report kept as a pair, drafted and edited, with the instrument's figures
  Verify: the note prints the instrument's readings for both texts side by side: sentences, longest sentence in words, the share above 25 words, and the tell-family counts; the improvement claimed is the tell counts, and a final text with fewer tells is accepted when it is longer than the draft

## 3. The rule and the skill the next session reads

- [ ] 3.1 Rule 2 stops capping the passes and stops chasing shortness
  Verify: grep counts the added sentences once in tools/agent-rules/AGENTS.md and once in the installed copy; the machine-parts installer's check answers `installed` for the rules file after the re-copy; and the rule text neither caps the passes at three nor makes a shorter report a goal

- [ ] 3.2 A skill the next session actually reads, declared in the installer
  Verify: the machine-parts installer's check names the new skill file and answers `installed`; the file exists under ~/.pi/agent/skills/; and node --test tools/agent-extensions/ answers `fail 0` after the re-copy
