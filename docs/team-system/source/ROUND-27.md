# Rainbow: Source Credit Round 27

## Summary

Round 27 took 5 h 26 min (16:16 to 21:42 UTC). Orange's Part B was the critical path: for 3 h 11 min
only Orange was working, while Blue waited on Part B to close. The new triage held: 3 of 4 new items
were in-round and each is a real defect; 1 went to the backlog. No cadence change: Orange's move to
low from Round 28 (already set) is what this round's numbers argue for.

Built from the part logs in PRs #621 to #627. Times are each team's own estimates.

## Metrics

| Part | Colour | PR | Start to finish (UTC) | Active | Waited | Read | Compactions |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A | Grey | #622 | 16:16 to 17:35 | 48 min | 31 min (on #621) | ~250 KB | 1 |
| B | Red | #623 | 17:32 to 17:37 | 5 min | 0 | ~90 KB | 0 |
| B | Orange | #625 | 17:15 to 20:50 | 3 h 35 min | 0 | ~400 KB | 1 |
| C | Blue | #626 | 20:48 to 21:15 | 27 min | 3 h 11 min idle (Part B open) | ~90 KB | 0 |
| D | Black | #627 | 21:13 to 21:42 | 29 min | 0 | ~150 KB | 0 |

| Measure | Round 27 |
| --- | --- |
| Step 6 remaining list | 29 items written, 7 closed, 22 left (Grey) |
| New items | 4: RED-186, ORANGE-083 P1, P2, P3 |
| Triage | in-round 3 (RED-186, ORANGE-083 P1, P2), backlog 1 (ORANGE-083 P3); Black agreed every label |
| Closed in round | RED-185 verified, RED-186 fixed by BLUE-078, C19 met |
| Rework | Orange ~30 min on a harness error; Blue extended its fix once; Grey corrected its rounds-left estimate |
| Black | 10 clear, no conditions |
| Idle colours | Green, White (as set) |

## Read of the round

- **Orange sets the pace.** Its part ran 43x longer than Red's and read the most (about 400 KB with a
  compaction). Its P1 was a real defect (a pool entry's copies doubled with each credit entry that came
  in), so the work was not wasted, but most of the 3 h 35 min was measurement. Low cadence from Round 28
  removes this from most rounds.
- **Blue waits on Orange for nothing.** Blue only needs Red's findings, yet Part C cannot start until
  Part B closes. This round that cost about 3 hours.
- **Context is fine except Grey and Orange,** the two threads that compacted. Phase 2 state files (P4)
  are aimed at exactly these two.
- **Tooling friction:** the container ran low on disk from a 22 GB Go build cache (Grey); the raw test
  peer never resends, so Orange had to model resends by hand; GitHub returned 500 on PR bodies sent with
  `-F body=@file` (Black; JSON input works).

## Proposed changes (for the owner)

1. **Part C starts when Red finishes**, not when all of Part B does. Blue only depends on Red. Orange's
   proposals still go to Black in Part D as today. Would have saved about 3 hours this round.
2. **Clean the Go build cache before the last check step** when it passes 10 GB (`go clean -cache`), and
   send PR bodies as JSON. Both are one-line habits; Grey adds them to the checklist in AGENTS.md.
3. **Backlog item for the test kit:** a raw test peer that can resend what the node drops, so Red and
   Orange stop rebuilding it per round. Labelled backlog, not in-round.

## Cadence

No change. Levels for Round 28 stay as in [CADENCE.md](CADENCE.md).

Part log
round/part: R27 E
color: Rainbow
started / finished (UTC): 2026-11-25 21:42 / 21:55
waited (min): 0
base: 45afc66
items: closed 0, opened 3 (proposals above)
labels: backlog 1 (test peer), owner decision 2
rework: none
context: read ~40 KB, 0 compactions, fresh thread no
friction: none
