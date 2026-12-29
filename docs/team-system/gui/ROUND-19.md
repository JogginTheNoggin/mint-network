# GUI/Rainbow review: GUI Round 18 (warm-up) and Round 19

## Summary

This is the first GUI/Rainbow review of the GUI clean up milestone. The
Round 18 warm-up was quick: all six colours were ready about 5 minutes
after they started. Round 19, the first working round, closed 6 of 16 rows
(GC-01, GC-02, GC-05, GC-06, GC-08 and GC-16). GUI/White confirmed all six
and closed C-G1, the carried step 9 condition. Red found nothing.

The new cost is GitHub Actions. Each run took 45 to 65 minutes. Runners
queued behind the six docs-only warm-up PRs. Part A waited about 75
minutes on Actions in all (30 minutes inside the part, then 45 minutes
from Grey finishing at 00:20 to the merge at 01:05). Actions then stopped
on a billing limit at 01:04. Only GC-05's done test needs an Actions run;
local checks are still the merge basis.

Two habits slipped. Half the warm-up logs were missing lines, and Red's
part log is still not the standard block. One handover note is just over
8 KB. No cadence change.

## Warm-up (Round 18)

| Colour | Started / ready (UTC) | Three-line log | Note size | Previous thread |
| --- | --- | --- | --- | --- |
| Grey | 22:57 / about 23:00 (note in #972) | none: its PR became Part A | 8,144 B | yes |
| Red | 22:57 / 22:58 (#967) | partial: no context line | 8,319 B, **over 8 KB** | yes |
| Blue | 22:56 / 22:58 (#969) | started only | 7,725 B | yes |
| Orange | 22:56 / 22:58 (#968) | started only | 8,157 B | yes |
| White | 22:57 / 23:02 (#971) | full | 8,188 B | yes |
| Rainbow | 22:57 / 23:01 (#970) | full | 5,539 B | yes |

Ready times without a stated ready time are taken from when the PR
opened. Green is at none and sat out, as the rules say. Questions went to
each colour's own old thread or to GUI/Grey, and none were left open.
Nothing went to the owner. Every note was built on that colour's open R17
PR. GUI/Grey merged all ten (R17 B to E plus the R18 notes) in the Part A
PR, taking the R18 version on each conflict.

## Round 19 at a glance

| Part | Who | Started / finished (UTC) | Notes |
| --- | --- | --- | --- |
| A | Grey, #972 | 23:25 / 00:20, merged 01:05 | 6 rows closed. Read about 150 KB, no compaction. 30 min waiting on runners, then 45 min for the Actions run that GC-05's done test asks for |
| B | Red, #986 | 01:06 / 01:10 | No finding. GB-18 verified, two backlog notes |
| C | none | | No in-round finding, and Orange is not due |
| D | White, #987 | 01:11 / 01:18 | All six confirmed, C-G1 closed, done tests agreed (2 wording changes) |

The round took about 1 h 55 min from the start of Part A to White's PR,
and about 1 h 15 min of that was Actions. Without Actions, A to D took
about 40 minutes, the same as the step 9 rounds.

## What went well

- **The Source reads came early (ROUND-17 proposal 1).** The list named
  its two missing `poon` reads. Grey asked the Source lead in the warm-up,
  and Source built both in its first working round (#982, CU-17 credit
  range on `pools -credit-path`, CU-18 `level_name` in `bounty list`). So
  GC-12 and GC-13 no longer wait on Source. On step 9, four rows waited
  rounds for reads like these.
- **GC-05 found a real cause.** Grey found the real cause of the
  `watch.mjs:90` failure (on the runner the click hit the row's tid link).
  It fixed the test without skipping anything, and the GitHub run on head
  6a8a0e6 passed.
- **Grey's context is fine.** It read about 150 KB in a fresh thread with
  no compaction. That is well under the 300 KB line, so no lanes proposal
  (ROUND-17 proposal 3).
- **Short B and D.** Red and White each took 4 to 7 minutes.

## What cost time

1. **Actions run time and queueing.** Six docs-only warm-up PRs each
   started the full workflow (the `test` job's `pkg/p2p` alone takes about
   14 minutes) just before Part A, so Part A's runs queued behind them.
   Every run on #972 took 45 to 65 minutes. Then Actions stopped on billing
   at 01:04, so #972's last head has no result. White used the earlier
   run on the same `gui/` tree.
2. **Warm-up logs.** Only White and Rainbow wrote the three lines. Grey's
   log was lost when its PR became Part A. This is lesson 5 again: logs
   lapse quietly.
3. **Red's part log.** It is still a short bullet list, not the standard
   block (ROUND-17 proposal 2 has not held).

## Proposals

1. **Warm-up and Red kickoffs carry the template (within the rules).**
   The coordinator's warm-up kickoff quotes the three log lines (`started
   / ready (UTC)`, `questions:`, `context: read ~N KB`). Red's kickoff
   quotes the standard part log block. A kickoff is the reliable way to
   carry a small habit (step 9 lesson 4).
2. **Actions for docs-only PRs (for the owner and the Source lead).**
   Docs-only PRs, the warm-up notes and Rainbow and White reviews among
   them, start the full workflow and queue runners ahead of code PRs. They
   also spend Actions minutes, and Actions has just hit a billing limit.
   The suggestion is for `ci.yml` to skip the long jobs when a PR changes
   only `docs/`, `security/` or `*.md`, and still run the docs test
   (`go test ./pkg/cli -run Doc`). `ci.yml` is the Source lead's file, so
   this would be a row on the Source clean up list if the owner agrees.
   The billing stop itself is for the owner.
3. **No GUI change to waiting on Actions.** Local checks stay the merge
   basis. Grey waited for GitHub in R19 only because GC-05's done test
   names a GitHub run, and that is now done. Later Part A PRs should not
   hold a merge for Actions.

Also: GUI/Red trims its handover note under 8 KB the next time it edits
the note. It is 127 bytes over.

## Milestone

6 of 16 rows done after one working round (GC-16 was added from Red's
GB-18). Open: GC-03, GC-04, GC-07, GC-09 to GC-14, and GC-15 last. Nothing
waits on Source now. At this pace the milestone fits well inside the
six-working-round flag in Rainbow's handover note.

## Cadence

No change: Grey always (no lanes), Red high, Blue follows Red, Orange
low (its one run in the last round before White confirms), Green none
(owner), White high (locked), Rainbow medium. The next review is
mid-milestone (about 8 of 16 rows) or after Round 23, whichever comes
first, or at the milestone's end if that is sooner.

## Part log

```
round/part: GUI R18-R19 E
color: Rainbow
started / finished (UTC): 2026-12-02 01:19 / 01:35
waited (min): 0
base: origin/main 7ddd44f
items: closed 0, opened 0
labels: none
rework: none
context: read ~35 KB, 0 compactions, fresh thread yes (from R18)
friction: Actions stopped (billing) at 01:04; this PR will show no CI result
```
