# Rainbow: Source Credit Round 28

## Summary

Round 28 took 1 h 19 min (21:42 to 23:01 UTC), down from 5 h 26 min in Round 27. The whole drop is
Orange moving to low: Part B was Red alone for 8 minutes. The new bottleneck is progress per round:
the step 6 list closed about one item this round (S6-28, which needed no code), with 22 not yet done.
At that pace step 6 alone needs about 20 more rounds, so the next gain is Grey taking more list items
per Part A. No cadence change.

Built from the part logs in PRs #629 to #632. Grey's log (#629) used a different layout without a
finish time, waits or context; its finish is taken from the merge time.

## Metrics

| Part | Colour | PR | Start to finish (UTC) | Active | Waited | Read | Compactions |
| --- | --- | --- | --- | --- | --- | --- | --- |
| A | Grey | #629 | 21:42 to 22:17 | 35 min | not logged | not logged | not logged |
| B | Red | #630 | 22:18 to 22:26 | 8 min | 0 | ~60 KB | 1 |
| C | Blue | #631 | 22:26 to 22:48 | 22 min | 0 | ~40 KB | 0 |
| D | Black | #632 | 22:47 to 23:01 | 14 min | 0 | ~60 KB | 0 |

| Measure | Round 27 | Round 28 |
| --- | --- | --- |
| Round length | 5 h 26 min | 1 h 19 min |
| Step 6 list | 7 done, 22 left | 7 done, 1 decided, 7 partly, 14 open (S6-28 shown working, no code) |
| New items | 4 (3 in-round, 1 backlog) | 1 (RED-187, in-round) |
| Closed in round | 3 | 1 (RED-187 by BLUE-079) |
| Black | 10 clear | 6 clear, no conditions |
| Rework | 3 cases | none |
| Colours that ran | Grey, Red, Orange, Blue, Black | Grey, Red, Blue, Black (Orange low, Green none, White low) |

## Read of the round

- **Cadence worked.** Without Orange, every part finished in under 40 minutes and no team waited on
  another. Blue's idle time went from 3 h 11 min to zero, so last round's "Blue starts when Red
  finishes" proposal only matters in a milestone's last round, when Orange runs.
- **Scope is now the limit.** Rounds are short, but each closes about one list item. Pairing (two
  small items per Part A) was allowed from Round 27 and has not been used yet.
- **Red compacted on about 60 KB of reading,** so its thread is carrying old history. That is the case
  fresh threads per milestone (phase 2) are meant for.
- **Friction:** Blue saw a race flake in `pkg/store` during the full test run (not its PR's). A flaky
  test must be fixed, not skipped; it goes to the backlog below.

## Proposed changes

1. **Grey takes 2 to 3 list items per Part A** when they do not touch the same files, starting with the
   7 that are partly done. This is already allowed (pairing); Rainbow recommends using it every round
   while rounds stay under 2 hours.
2. **Every team uses the standard part log block** (AGENTS.md), including finish time, waits and
   context, so the metrics stay comparable. Grey's log this round was the only one without them.
3. **Backlog:** find and fix the `pkg/store` race flake Blue saw in Round 28.

Proposals 1 and 2 are within the current rules; no owner decision is needed.

## Cadence

No change. Rainbow stays high through Round 30 as set in [CADENCE.md](CADENCE.md).

Part log
round/part: R28 E
color: Rainbow
started / finished (UTC): 2026-11-25 22:59 / 23:10
waited (min): 0
base: 9c93bd2
items: closed 0, opened 3
labels: backlog 1
rework: none
context: read ~20 KB, 0 compactions, fresh thread no
friction: none
