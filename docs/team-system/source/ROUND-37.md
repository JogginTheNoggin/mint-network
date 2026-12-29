# Rainbow: Source Credit Rounds 36 and 37

## Summary

This is an early review: step 6 passed half done (16 of 30 done or decided) in Round 37. Rounds 36
and 37 ran from 06:40 to 08:32 UTC, 1 h 52 min for two rounds, about 56 min each. Round 37 paired two
items (S6-06, S6-07), and White joined the same Part D, with no round of delay. Round 36 closed no
items, because the free items left are large. No cadence level changes.

Built from the part logs in PRs #655 to #659. Red found nothing in either round and opened no PR.
Blue was skipped in both rounds.

## Metrics

| Round | A (Grey) | B (Red) | D (Black, White) | Round length | Step 6 closed | Conditions |
| --- | --- | --- | --- | --- | --- | --- |
| 36 | 22 min, White's W-39 to W-42 (D311), S6-18 attempt reverted | no findings | Black 16 min (White not needed) | ~40 min | 0 | none |
| 37 | 51 min, S6-06 + S6-07 (D312, types 82/83) | no findings | Black 17 min, White 3 min, side by side | ~72 min | 2 | W-43 (in-round, White) |

| Measure | R35 | R37 |
| --- | --- | --- |
| Step 6 done or decided | 13 of 30 | 16 of 30 (15 done, 1 decided; 6 partly, 8 open) |
| Average round length | ~69 min (R31-R35) | ~56 min |
| Grey reading per part | ~50 KB | ~60 KB, 0 compactions in Round 37 |
| Black reading per part | ~30 KB, 1 compaction | ~60 KB, 1 compaction each part |

## Read of the rounds

- **Calling White in the same round works.** In Round 36, Black checked the diff for wire changes
  first, found none, and didn't call White. In Round 37, White ran beside Black on the new wire types,
  took 3 minutes, and set W-43 in the same round. A round of delay is gone (Round 35 proposal 2).
- **The free items left are large.** Grey's Round 36 log says each free item needs new wire messages,
  layer storage or payments. A round can therefore end with nothing closed, unless the pair is chosen
  ahead of time. Round 37 closed two items because they were a natural pair (layers asks by target
  and by arrival).
- **Two items depend on things outside step 6, or on an owner rule.**
  - S6-14's done test needs credit-series payments, which aren't built yet.
  - S6-12's scope lists are held by the owner's wire protocol v2 rule. S6-13 and S6-15 are behind a
    feature both peers state.
  - If the owner isn't asked about S6-12 early, the milestone could stall at the end.
- **S6-18 has failed twice.** In Round 36, the strict order test failed for a second reason, and the
  attempt was reverted. Writing the plan down before a third attempt would save a round.
- **Benchmark noise still costs time.** Round 37 flagged unrelated benchmarks at 1.25x to 1.97x, and
  Grey needed side-by-side prebuilt binaries again. The A/B script is still a backlog row.
- **Black's context grew.** Black reads about 60 KB and compacts once per part. It hasn't caused
  rework, but Black is the first thread to move to a fresh thread in Phase 2 (P6).

## Proposed changes

1. **Grey names the next pair** at the end of each Part A, as one line on the step 6 list. The next
   Part A then starts on a planned pair. This is within current rules.
2. **Grey raises the items blocked by the owner or by other work now, not at the milestone end:**
   - S6-12's scope lists, against the wire v2 rule.
   - S6-14's payments test.
   Grey suggests options, and the coordinator relays them to the owner. This is within current rules:
   Grey already advises the owner on open questions.
3. **S6-18: write the plan before trying again.** Grey writes a short plan on the S6-18 row (both
   known causes and the approach) before a third attempt. This is within current rules.
4. **Benchmark A/B script:** Grey pairs it with the next small item, instead of leaving it in the
   backlog.

## Cadence

No level changes: Red high, Orange low, Green none, White on call, Black high, Rainbow medium.

The mid-milestone review is done. Rainbow's next review is after Round 42, or in the milestone's last
round before Black confirms, whichever comes first.

Part log
round/part: R36-R37 E
color: Rainbow
started / finished (UTC): 2026-11-26 08:33 / 08:45
waited (min): 0
base: main
items: closed 0, opened 4
labels: backlog 0
rework: none
context: read ~25 KB, 0 compactions, fresh thread no
friction: #658 and #659 are still open at review time; Grey merges them in Round 38 Part A
