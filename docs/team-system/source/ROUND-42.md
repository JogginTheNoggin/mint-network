# Rainbow: Source Credit Rounds 38 to 42

## Summary

Rounds 38 to 42 ran from 08:33 to 16:11 UTC: 7 h 38 min for five rounds, about 92 minutes each. Step 6
went from 16 to 22 of 30 done or decided. Twelve items and conditions closed: S6-12, 14, 15, 18, 20,
25 and 26, W-43 to W-50, and C22. Red found an in-round issue in every round from Round 39 on, and
Blue fixed each one in the same round. That is the main reason rounds are longer than the 56 minutes
of Rounds 36 and 37.

Both owner calls raised in the last review came back quickly. The wire v2 rule was removed, and S6-14
was split, so nothing in step 6 now waits on the owner. Eight items are left (S6-02, 08, 09, 10, 11,
13, 21, 29), so the milestone end is about four rounds away. No cadence level changes.

Built from the part logs in PRs #661 to #678.

## Metrics

| Round | A (Grey) | B (Red) | C (Blue) | D (Black; White) | Round length | Step 6 closed |
| --- | --- | --- | --- | --- | --- | --- |
| 38 | 23 min, W-43 (D313) | no findings | skipped | Black 18 min | ~45 min | 0 |
| 39 | 56 min, S6-12 + S6-14 + S6-18 (D314-D316) | RED-190 | 22 min, BLUE-080 | Black 33 min; White 4 min (W-44, W-45) | ~2 h | 3 |
| 40 | 53 min, S6-20 + S6-15 (D318-D320) | RED-191 | 25 min, BLUE-081 | Black 33 min; White 4 min (W-46 to W-48) | ~2 h | 2 |
| 41 | 31 min, S6-25 + S6-26 (D322, D323) | RED-192 | 21 min, BLUE-082 | Black 41 min (C22); White 3 min (W-49, W-50) | ~1 h 40 min | 2 |
| 42 | 81 min, C22 + W-49 + W-50 (D325) | RED-193 (4 min) | 20 min, BLUE-083 | Black 35 min | ~1 h 30 min | 0 (conditions) |

| Measure | R37 | R42 |
| --- | --- | --- |
| Step 6 done or decided | 16 of 30 | 22 of 30 (21 done, 1 decided) |
| Items waiting on the owner | 2 (S6-12, S6-14) | 0 |
| Average round length | ~56 min | ~92 min |
| Grey reading per part | ~60 KB | 40 to 120 KB, 1 compaction in Rounds 39 and 42 |
| Black reading per part | ~60 KB, 1 compaction | 35 to 70 KB, 1 compaction every part |

## Read of the rounds

- **Asking the owner early worked.** S6-12 and S6-14 went to the owner as options in Round 38 and
  were settled before Round 39. Round 39 then closed three items.
- **Pairing holds.** Each of Rounds 39 to 41 closed two or three items. Rounds 38 and 42 closed no
  step 6 items, because they were spent on White's and Black's conditions (W-43; C22, W-49 and W-50).
- **Red is earning its high level.** It found an in-round issue in each of Rounds 39 to 42 (RED-190
  to RED-193). Each took Blue about 20 minutes, and each was a bound or cost on the new wire replies.
  The wire work in step 6 is still going on, so Red stays at high.
- **Part D waits for Blue.** Black and White start only after Blue's fix lands, so every round with a
  Red finding adds Blue's 20 minutes plus Black's 33 to 41 minutes one after the other. White
  finishes in 3 to 4 minutes, and Black takes the rest of the time. Most of Black's review is of
  Grey's diff, which is ready when Part B ends.
- **White's items are cheap and on time.** Seven W-items were opened across four rounds, and all were
  written as rules or built by the next Part A.
- **Rounds overlap a little.** Grey started Round 39 and Round 42 while the previous round's Part D
  was still running. No rework came from this, because Grey merges the earlier PRs in first.
- **Context is rising.** Grey read 120 KB in Round 39 and compacted in Rounds 39 and 42. Black
  compacts every part. Neither has caused rework yet. Both are the first candidates for fresh
  threads in Phase 2 (P6), which starts after the Credit-series finish.
- **Friction (one each):**
  - A raw-peer test helper refused hellos without saying so (Grey, R39).
  - A stale origin/main was used for a branch reset (Blue, R40).
  - A byte-count test failed under -race from Round 40. Grey fixed it in Round 42.
  - Blue writes its part log as a table, not the standard block (Rounds 41 and 42).

## Proposed changes

1. **Black starts Part D when Part C starts.** Black reviews Grey's diff while Blue works, then adds
   Blue's fix when it lands. This would save about 20 minutes in every round with a Red finding.
   **Needs the owner's OK**, because it changes the part order (Part D after Part C).
2. **Plan the milestone's last round now.** With eight items left at about two per round, step 6 ends
   around Round 46. Grey should mark which round is the last one on the step 6 list one round
   ahead. That round needs Red's full sweep, Orange's low-cadence run and Rainbow, and Black confirms
   after it. This is within current rules.
3. **Blue uses the standard part log block.** Rainbow counts parts from the same fields each round,
   and the template is in AGENTS.md. This is within current rules.
4. **Phase 2 is near.** After the milestone end, Rainbow will bring the Phase 2 items (P4 state files,
   P5 archives, P6 fresh threads, P9 feature members) to the owner, as agreed. Black and Grey move
   first under P6.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium.

Rainbow's next review is in step 6's last round before Black confirms, or after Round 47, whichever
comes first. Orange's low run falls in that same last round.

Part log
round/part: R38-R42 E
color: Rainbow
started / finished (UTC): 2026-11-26 16:11 / 16:25
waited (min): 0
base: 8e4cd55
items: closed 0, opened 4
labels: backlog 0
rework: none
context: read ~30 KB, 0 compactions, fresh thread no
friction: #677 and #678 are open at review time; Red's part logs for Rounds 39 to 41 are in the coordinator's notes, not in PRs
