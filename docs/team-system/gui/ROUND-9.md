# GUI/Rainbow review: GUI Round 9

## Summary

Round 9 took about 55 minutes and closed 2 more GUI items (G9-04, G9-09),
both confirmed by GUI/White in the same round. That makes 5 of 16 done
after two working rounds; at this pace the list ends around Round 13 or
14, inside the ten-round flag. Grey's read fell from about 260 KB to about
150 KB, so no lanes proposal is needed. All three ROUND-8 proposals took
effect or are recorded. Two small logging gaps remain. Rainbow moves to
medium from Round 10, as planned.

## Round 9

| Part | Who | Started / finished (UTC) | Read | Result |
| --- | --- | --- | --- | --- |
| A | Grey | 09:54 / 10:36 (merge; log says ~10:55) | ~150 KB | #887: G9-09 (D459), G9-04 (D460); `docs/backlog/gui.md` with GB-01 to GB-05 (GB-02 done); perf check, no regression |
| B | Red | 10:37 / about 10:41 (PR; log says 10:58) | ~40 KB | #888: no finding; GB-02 verified; 3 backlog notes |
| C | none | | | No in-round finding; Orange is low |
| D | White | 10:41 / about 10:47 (PR; log says 11:05) | ~60 KB | #889: G9-04 and G9-09 confirmed; agreed Red's notes as backlog |

- Round time about 55 minutes (Round 8: about 45) for 2 items, against 3
  in Round 8. G9-04 and G9-09 are larger screens than R8's word changes,
  so the pace is as expected.
- Nobody compacted. Red and White each read under 60 KB.
- Grey ran the GUI timings (`gui/perf/measure.mjs`) and found no
  regression over 25%, so Orange stays at low as planned.
- Source notes from the batch forms went to the Source lead for S9-03,
  which is the hand-back the GUI rules ask for.

## ROUND-8 proposals

1. GUI backlog file: done in R9 A (GB-01 to GB-05).
2. Part A waits for every ready: applies at the next GUI milestone.
3. Grey's read: 150 KB, under the 300 KB line; no lanes proposal.

## What still needs care

- **Grey's part log is not in the standard block.** It has times, items
  and reading, but no `round/part`, `waited`, `base`, `labels`, `rework`
  or compaction count, which Rainbow uses to compare rounds. Source saw
  part logs lapse the same way (Source ROUND-68).
- **Finish times are written ahead.** Red's and White's logs give finish
  times 17 to 18 minutes after their PRs opened, and Grey's about 20
  minutes after its merge; in Round 8 White's did the same. Times are
  estimates, but a finish later than the PR makes round lengths look
  longer than they are.

## Proposals (within the current rules; no owner decision needed)

1. **Standard part log for Grey.** GUI/Grey uses the part log block from
   AGENTS.md ("Part log") at the bottom of each Part A PR.
2. **Finish time is the PR time.** Every GUI colour writes its log's
   finish time when it opens its PR (or merges, for Grey), not a guess
   at a later time.

## Cadence

Rainbow high to medium from Round 10, as planned. Next review at
mid-milestone (8 of 16 GUI items done) or after Round 14, whichever is
first; also at the milestone's end. Other levels unchanged.

## Part log

```
round/part: GUI R9 E
color: Rainbow
started / finished (UTC): 2026-11-29 10:47 / 10:55
waited (min): 0
base: 19731ab
items: closed 0, opened 0
labels: none
rework: none
context: read ~25 KB, 0 compactions, fresh thread no
friction: none
```
