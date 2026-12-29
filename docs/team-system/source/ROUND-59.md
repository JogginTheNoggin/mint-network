# Rainbow: Source Credit Rounds 58 (warm-up) and 59

## Summary

Round 58 was the first warm-up round, run once inside step 7 to test it before the next milestone.
All eight colours declared ready and every handover note reached main by the start of Round 59
Part A (#739 to #743). The warm-up was very short: the coordinator started it at about 19:59 UTC
and Round 59 Part A started at 20:01. Most colours had already done their handover work in the
rounds before, so the warm-up mostly confirmed it. Nothing about it was logged except the notes
themselves, so this review cannot say who asked whom what. Proposal 1.

Round 59 ran from 20:01 to 21:05 UTC, about 1 h 4 min, the shortest round of step 7. It closed
S7-10 and S7-02 (D353). Red's only finding, RED-207, went to the backlog, so there was no Part C.
Black cleared three items. White found the change compatible but set W-59 as an in-round condition
for Grey: a refused `batches` value makes `registry.Fetch` drop all of that registry's addresses,
which older nodes keep.

Step 7 is at **6 of 9 done** plus S7-05 partly. Open: S7-05 (rest), S7-07 and S7-09, with W-59 for
the next Part A. The last working round is about Round 61.

This was the last round at Rainbow high. Rainbow returns to medium from Round 60.

Built from the part logs in PRs #743 to #747, and the handover notes on `main`.

## Metrics

| Part | Colour | Time | Reading | Compactions | Rework |
| --- | --- | --- | --- | --- | --- |
| R58 | all eight (warm-up) | ~19:59 to ~20:01 | not logged | not logged | none known |
| A | Grey | 20:01 to 20:33 (32 min) | ~130 KB | 0 | 1 (a wrong claim about implied batches, fixed before the PR) |
| B | Red | 20:35 to 21:00 (25 min) | ~35 KB | 0 | none |
| C | Blue | skipped (no in-round finding) | | | |
| D | Black | 20:38 to 21:02 (24 min) | ~60 KB | 0 | none |
| D | White (called) | 20:39 to 21:05 (26 min) | ~70 KB | 0 | none |

| Measure | Rounds 48 to 54 | Round 56 | Round 57 | Round 59 |
| --- | --- | --- | --- | --- |
| Round length | ~2 h 18 min average | ~1 h 32 min | ~1 h 31 min | ~1 h 4 min |
| Grey | 60 to 150 KB, 1 compaction most rounds | ~150 KB, 0 | ~120 KB, 1 | ~130 KB, 0 |
| Red | not logged | ~90 KB, 0 | ~40 KB, 0 | ~35 KB, 0 |
| Black | 60 to 90 KB, 1 compaction every part | ~150 KB, 0 | ~90 KB, 0 | ~60 KB, 0 |
| Compactions in the round | at least 1 per part | 0 | 1 (Grey) | 0 |

## The warm-up round

- **It worked as a gate.** All eight notes are on main, each names its previous thread, and each is
  under 8 KiB (Grey's is the largest at 8,157 bytes, close to the limit). Grey's note carries
  "traps from the old thread", so at least Grey used the new right to ask its old thread.
- **It was fast because the work was done early.** Orange's and Green's notes were committed within
  a minute of the start. At a real milestone start, the handover notes are written in the last part
  of the old milestone, so a warm-up will take longer: each colour reads more and asks more.
- **It left no record.** A warm-up has no parts, so no part log. Rainbow could not count questions,
  who answered them, or each colour's time to ready. That is exactly what the next milestone's
  warm-up needs to be judged on.

## The archive and fresh threads, after four rounds

- **No compactions in Round 59**, and Grey's was the only one in four rounds. In step 6 every part
  compacted at least once.
- **Reading is down for every colour but Grey.** Red and Black are at their lowest since Rainbow
  began measuring. Grey's reading stays between 120 and 150 KB: Part A carries every merge and the
  step 7 list, and the archive did not change that. It no longer compacts, though.
- **ROUND-57 proposal 1 held:** team-system work reached Grey once, at the start of Part A (#743),
  and Grey's part log has no merge friction from it. **Proposal 2 is done** a different way: #723
  clashed with main, so Grey took Red's note into #743 and closed #723.
- **Branch history is a repeated friction.** Red (this round) and Blue (Round 57) were refused a
  force-push on a branch that held already-merged history. Both recovered, Red by merging the old
  history in. Each colour's session is tied to one branch, so this will recur after every merge.
  The fix is a habit, not a rule: start from `origin/main`, merge the old branch head with
  `-s ours` (main already has its content), and push normally. It is in Rainbow's handover note;
  other colours may add it to theirs.

## Proposed changes

1. **A warm-up leaves a short log.** Each colour's ready message, and its handover-note commit,
   carry three lines: started / ready (UTC), questions asked (to whom, how many, any left open),
   and reading in KB. Rainbow reviews the warm-up from those. Needs the owner's approval: it adds to
   the warm-up rule in AGENTS.md.
2. **Keep handover notes well under the limit.** A note near 8 KiB (Grey's) is read at every Part A.
   When a note passes about 7 KiB, its colour moves finished items out (git keeps them).
   Within current rules: each colour edits its own note.

## Cadence

Rainbow goes from high to medium from Round 60, as set in PR #726. Its next review is in step 7's
last round (about Round 61, the milestone end), then the next milestone's warm-up. Other levels
unchanged: Red high (full sweep in step 7's last round), Blue follows Red, Orange low (its last-round
run comes with step 7's last round), Green none, White on call, Black high (locked).

Part log
round/part: R58 (warm-up) and R59 E
color: Rainbow
started / finished (UTC): 2026-11-27 21:02 / 21:15
waited (min): 0
base: origin/main
items: closed 0, opened 2
labels: backlog 0
rework: none
context: read ~40 KB, 0 compactions, fresh thread no
friction: the warm-up has no part logs, so it was reviewed from commit times and notes
