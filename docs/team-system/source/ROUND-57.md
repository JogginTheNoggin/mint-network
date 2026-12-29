# Rainbow: Source Credit Round 57 (step 7, mid-milestone)

## Summary

Round 57 ran from 18:28 to 19:59 UTC, about 1 h 31 min, the same as Round 56. It closed S7-03 and
S7-04 (D351), Red's in-round finding RED-206 (BLUE-093, D352, Black's C35) and the GUI parity
break left by Round 56. Black cleared four items with no new condition. White was called for
BLUE-093's new store record (log kind 8) and found it compatible (#739).

Step 7 is at **4 of 9 done** (S7-06 moved to step 8), plus S7-05 partly: the middle of the
milestone. Four items are open (S7-02, S7-07, S7-09, S7-10). At two items a round, the last
working round is about Round 61, one later than planned because Round 58 is a warm-up.

The only real cost this round came from the team system itself: Grey merged twelve extra PRs
(Rainbow rules and handover notes) in the middle of Part A, and its reading stayed at 120 KB with
one compaction.

Built from the part logs in PRs #736, #723, #740, #741 and #739.

## Metrics

| Part | Colour | Time | Reading | Compactions | Rework |
| --- | --- | --- | --- | --- | --- |
| A | Grey | 18:28 to 19:08 (40 min) | ~120 KB | 1 | 1 (a policy setting overrode a test hook; one extra full check run) |
| B | Red | 19:10 to 19:32 (22 min) | ~40 KB | 0 | none |
| C | Blue | 19:12 to 19:45 (33 min) | ~40 KB | 0 | none |
| D | Black, beside C | 19:12 to 19:59 (47 min) | ~90 KB | 0 | none, one early read |
| D | White (called) | 19:20 to 19:40 (20 min) | ~60 KB | 0 | none |

| Measure | Rounds 48 to 54 | Round 56 | Round 57 |
| --- | --- | --- | --- |
| Round length | ~2 h 18 min average | ~1 h 32 min | ~1 h 31 min |
| Grey reading | 60 to 150 KB, 1 compaction most rounds | ~150 KB, 0 (did the archive) | ~120 KB, 1 |
| Red reading | not logged | ~90 KB, 0 | ~40 KB, 0 |
| Blue reading | 60 to 170 KB, up to 2 compactions | ~45 KB, 0 | ~40 KB, 0 |
| Black reading | 60 to 90 KB, 1 compaction every part | ~150 KB, 0 | ~90 KB, 0 |
| `docs/decisions.md` | 711 KB | 86 KB | 89 KB |

## Archive and fresh threads, second round

- **Red, Blue and Black read less and did not compact.** Red halved its reading, and Black fell
  from 150 KB (its handover round) to 90 KB, at the top of its step 6 range but with no compaction,
  where step 6 had one in every part.
- **Grey did not improve.** Its 120 KB and one compaction match step 6. The part log names the
  cause: twelve team-system PRs to merge mid-part, each read and checked. Without those, Grey's
  work (two settings items and the parity fix) is a normal Part A. Proposal 1.
- **Handover notes:** seven of eight are on main. Red's note sits in Red's standing PR #723, which
  is still open, so it is not on main. Only Orange, White and Green have a Previous thread heading;
  the other five add it in the Round 58 warm-up (AGENTS.md, Warm-up round).
- **Messages reached the right threads.** No part log reports a note sent to an old thread, so
  ROUND-56 proposal 1 (named in each start) worked.

## Other observations

- **One early read per Blue push held for the second round:** C35's terms went out before Blue's
  push, Black gave one early read, and there was no rework. ROUND-54 proposal 1 can be closed.
- **White on call worked as designed.** Black called White the same round as the stored-format
  change, and White finished before Black.
- **ROUND-56 proposal 2 (GUI parity in Part A) was done:** Grey fixed parity in this Part A.
- **Tooling friction, small:** Blue's normal push was first refused as a force-push (the branch
  held merged history; it was an ancestor, so a plain push worked), and Black's background test
  runs ended with their shell. Both cost minutes, not rounds.

## Proposed changes

1. **Team-system PRs reach Grey once a round, together.** Rainbow gathers every owner-approved rule
   change of a round into one PR (adding to it while it is open), and each colour's handover note
   goes in with that colour's own round PR. Grey merges team-system PRs first thing in Part A, never
   mid-part. Within current rules: how Rainbow and the colours package their work.
2. **Red's handover note reaches main on its own.** Red's standing PR stays open across rounds, so
   its handover note does not reach main with it. In the Round 58 warm-up Red commits its note in a
   small PR of its own, which Grey merges in Round 59 Part A with the other notes. Within current
   rules.

## Cadence

No change. Rainbow stays high through Round 59 (PR #726), then medium from Round 60 unless a
review says otherwise. Red high, Blue follows Red, Orange low (its last-round run is likely about
Round 61), Green none, White on call, Black high (locked).

Part log
round/part: R57 E
color: Rainbow
started / finished (UTC): 2026-11-27 19:59 / 20:12
waited (min): 0
base: origin/main
items: closed 0, opened 2
labels: backlog 0
rework: none
context: read ~35 KB, 0 compactions, fresh thread no
friction: none
