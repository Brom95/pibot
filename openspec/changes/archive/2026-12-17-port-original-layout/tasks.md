# Tasks

This file is the completion criterion of the run that works it. A row closes with the measurement its Verify
 line asked for. Every code row is red first.

## 1. Love stands green under the simplex ranking

- [x] 1.1 Name the remaining violations: under PIBOT_SIMPLEX list every violating route and the shape it stands in.
      Verify: a test print names each violating route and its shape.
  Measured 2026-12-17: The dump test names them: Tremble->Realise flew through Heart, Invite and Write on the side column whose clearance read an empty span; Together->Quarrel pointed wrong on the tight backward ride; the rank-upward edges rode the forward family they do not belong to.
- [x] 1.2 Fix the shapes that violate under the simplex ranks, without touching the default stand.
      Verify: the gate stands green under PIBOT_SIMPLEX on five fixtures.
      Measured 2026-12-17: the fixes landed (side clearance in the pair's own order, rank-upward edges in the
      backward family with lanes and side entry, and ends snapped to the nearest face) love's violations fell
      from nine to zero and the gate stands green under PIBOT_SIMPLEX on five fixtures; deps under the pillar
      stands at nineteen. The default keeps the approved pictures byte-identical (love 1b3059e6, deps
      5122b1ae, gate green on five).
  Measured 2026-12-17: 2026-12-17, commit 3b8653f5: under PIBOT_SIMPLEX the gate stands green on all five fixtures (chain, fan, cycle, wide, love - each violations 0). The fixes: the side clearance reads the pair's own row order; rank-upward edges ride the backward family (lanes per row, side entry for upward targets); the ride ends snap to the nearest face. Crossings under the pillar: love 4, deps 19. The default stands untouched: gate green, love 1 crossing and deps 8, both pictures byte-identical to the approved (1b3059e6, 5122b1ae).
- [x] 1.3 Measure both schemes under the simplex: crossings and touches on deps and love.
      Verify: the stands table carries the measure beside the row.
  Measured 2026-12-17: Stands table row added (scratch/design/stands.md, commit 3b8653f5): under PIBOT_SIMPLEX love carries 4 crossings and 0 violations, deps 19 crossings and 0 violations; the default row beside it: love 1, deps 8, approved hashes 1b3059e6 / 5122b1ae.

## 2. The BK positioning stands ported whole

- [x] 2.1 Port the four alignments, type-one and type-two compaction and the merge into internal/mermaid behind
      PIBOT_BK, replacing the first sketch.
      Verify: the gate stands green under PIBOT_BK on five fixtures.
  Measured 2026-12-17: Commit cf5e9474: bkPosition in layered_order.go replaces the sketch - four alignments (down/up x left/right) walk each box to its median neighbour's block, crossing pairs of the chosen order stand as conflicts, blocks ride rank cursors, the merge takes the narrowest alignment as ruler, balances the rest to it and averages. Under PIBOT_BK the gate stands green on five fixtures; default byte-identical (1b3059e6 / 5122b1ae).
- [x] 2.2 Measure width and crossings on both schemes under the whole BK.
      Verify: the stands table carries the measure beside the row.
  Measured 2026-12-17: Stands rows in scratch/design/stands.md (commit eb09251a): BK whole - love 3 crossings, deps 20, deps picture 5036x2160 against the shipped 4250x2160 (wider); first sketch beside it: love 0, deps 15; default: love 1, deps 8. Pictures scratch/corridor/bkfull-{love,deps}.png.

## 3. The pillars weigh against the default

- [x] 3.1 Weigh simplex and BK against the current default (deps eight, love one, gate green): a pillar becomes
      the default only where the gate stays green and both schemes improve; the weigh stands recorded.
      Verify: the stands table carries the weigh row and the default follows it.
  Measured 2026-12-17: Weigh rows in stands.md: simplex alone green but deps 19>8; BK whole green but love 3>1 and deps 20>8, wider picture; the pair holds a best-ever deps 3 yet reddens love's gate (one welding, 6 crossings). No pillar improves both schemes with a green gate, so none becomes the default: the shipped default stays love 1 / deps 8, approved pictures byte-identical, pillars kept behind their flags.
- [x] 3.2 Paint the final pictures and look at them through vision before they leave the run.
      Verify: the pictures stand in the record and the reader holds them in his chat.
  Measured 2026-12-17: 2026-12-17: the final pictures were looked at through the eyes before leaving - love's storybook forks and cycles read clean, deps' long app->contract ribbon climbs the outer corridor and enters from above. Both stand in the record (scratch/cyclefix/love-cycles.png 1b3059e6, scratch/deps/pibot-deps.png 5122b1ae at commits through eb09251a) and were sent to the reader's chat. They are byte-identical to the approved pictures, so no new stand crossed the reader's eye uninvited.
