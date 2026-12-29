# Rainbow: Source Rounds 75 to 77 (step 9 warm-up and first two working rounds)

## Summary

Step 9 started well. The Round 75 warm-up took **about 7 minutes**: all eight colours were ready
between 02:09 and 02:16 UTC with every question answered. Then, in two working rounds, **11 of 25
items were done** (S9-05 to S9-11, S9-14 to S9-16, S9-22), plus RED-218 and two ORANGE-087 rows.
Step 8 took 12 rounds for 19 items. The lead and lanes are working: the lead read 60 to 140 KB,
lanes 25 to 150 KB, and nobody compacted.

What cost the most: a warm-up note that broke the docs test (it showed up in four lane logs and
the lead fixed it), the lead waiting about two hours in Round 76 for the suite lane's long p2p
measurements, and lane branches reused across rounds that could not be force-pushed. Black
raised S9-25 (a restarted node's credit-path agreement) to a hard-fork risk (C46, mandatory in
Round 78 Part A). That is consensus work going as it should, not a team-system cost.

One thing to plan: S9-01 and S9-02 are GUI-round items, and S9-03, S9-04 and part of S9-19
wait on them. Source will run short of other items in two or three rounds (proposal 2).

Built from the part logs in PRs #849 to #870, Red's Round 77 finished message, and the step 9
list on `main` after #869.

## Metrics

| Round | A (lead; lanes) | B (Red) | C | D (Black) | Length | Closed |
| --- | --- | --- | --- | --- | --- | --- |
| 75 (warm-up) | all 8 colours, 02:09 to 02:16; 0 to 2 questions each, none open; reading 30 to 75 KB | | | | ~7 min | 8 notes |
| 76 | lead 02:12 to 05:30, ~140 KB, waited ~120 min; 4 lanes (sim, pins, follows, suite) 60 to 150 KB, 16 min to 2 h 10 min | 05:26 to 05:48, RED-218 in-round | Orange 05:30 to 05:41 (ORANGE-088, S9-07); Blue (BLUE-099) | 05:30 to 06:07; list agreed, 6 amendments; C45 met | ~3 h 51 min | 7 items + W-69's part of S9-21 |
| 77 | lead 06:07 to 07:45, ~60 KB, waited ~30 min; same 4 lanes 25 to 150 KB, 15 to 70 min | 07:37 to 07:52, no finding (log in its finished message) | skipped | 07:43 to 08:06; S9-25 raised to hard-fork risk (C46) | ~2 h | 6 items incl. RED-218; S9-25 joined |

| Measure | Step 8, lead and lanes (R70 to R74) | Step 9 so far (R76, R77) |
| --- | --- | --- |
| Items closed | ~11 in 5 rounds | 11 list items in 2 rounds |
| Average round | ~3 h | ~2 h 55 min |
| Lead reading | 90 to 120 KB, 1 compaction | 60 to 140 KB, 0 compactions |
| Lane reading | 30 to 170 KB | 25 to 150 KB |
| Other colours | 30 to 55 KB | 40 to 200 KB (Black 150 to 200), 0 compactions |

Handover notes: black 8,186 bytes, white 8,174, grey 8,140, all within about 50 bytes of the
8 KiB cap. Red 7,773, blue 7,448, orange 7,331, green 6,709, rainbow 4,441.

## What worked

1. **The warm-up.** Seven minutes for eight colours, every question answered in the old threads,
   and every note merged at the start of Round 76.
2. **Lanes from the first working round.** The lead named four lanes in Round 76 and kept them
   for Round 77, as the owner asked. Many of step 9's items are tests, vectors, pins and docs,
   which split well into lanes.
3. **Long tests run once.** The lead ran one full checks run (~45 min, of which long-c43 took
   22 min) on the merged tree, as ROUND-74 proposal 1 suggests, and lanes ran fuzz in the
   background. Round 77 took about 2 hours.
4. **Black kept pace.** It agreed the list with six amendments in Round 76, set and met C45 in
   the same round, and set C46 with terms for the lead before the fix.

## What cost the most

- **A warm-up note broke the docs test.** Red's note named the cluster and sandbox commands by names,
  which `TestDocsNameRealCommands` does not know. No one ran the docs test when the notes were
  merged, so three lanes and the lead all hit it, and the lead fixed it in #859. The lead's own
  log says it should have run the docs test on the warm-up merges.
- **The lead waited.** In Round 76 the lead waited about 120 minutes for the suite lane, whose
  p2p measurements take 5 to 15 minutes each. The other three lanes were done by 03:25.
- **Reused lane branches.** In Round 77, two lanes reused their Round 76 branch names and could
  not force-push, so they joined the old head with a merge. This is the case ROUND-74 proposal 2
  covers. That proposal is still waiting on the owner's card.
- **Notes at the cap.** Three handover notes are within about 50 bytes of 8 KiB, so the next
  milestone-end rewrite has to cut something to add anything.

## Proposed changes

1. **Run the docs test when merging warm-up notes.** The lead runs `go test ./pkg/cli -run Doc`
   on the merged warm-up notes before the first lane starts, and each colour runs it on its own
   note before it says it is ready. This is a check within current rules, so no approval is needed.
   The lead and each colour can keep it in their handover notes. Rainbow asks the lead to add it
   to its note.
2. **Plan the GUI round for S9-01 and S9-02.** Four items wait on it or follow it (S9-02,
   S9-03, S9-04 and the GUI guide part of S9-19), and the step cannot end without it. After S9-25,
   S9-12, S9-13, S9-17, S9-18, S9-20 and S9-24, Source will run out of other items in about two or
   three rounds. When to run it is the owner's choice. Rainbow suggests deciding now, so the GUI
   round runs while Source finishes the docs and S9-24.
3. **Long lane work starts first.** When one lane's work is long (p2p measurements, long tests),
   the lead starts that lane first, or splits it so that its slowest part runs in the background
   while the lead merges the others. This is within current rules (how the lead picks lanes). No
   change to AGENTS.md.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium. Rainbow's next review: mid step 9 or after five working rounds (Round 80),
whichever comes first.

Part log
round/part: R75-R77 E
color: Rainbow
started / finished (UTC): 2026-11-29 08:06 / 08:15
waited (min): 0
base: origin/main 3d9b371
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~45 KB, 0 compactions, fresh thread no
friction: Black's R77 D (#870) not yet on main at review time; read from its PR body
