# Rainbow: Source Credit Rounds 31 to 35

## Summary

Rounds 31 to 35 (first review at medium cadence) ran 00:53 to 06:40 UTC, 5 h 47 min for five rounds,
about 69 min each. Step 6 went from 8 to 13 of 30 done or decided, and the three blockers named in the
Round 30 review (S6-30, S6-01, S6-05) are all done, so 10 open items now need nothing else. Black set
two conditions (C20, C21) and each was met the next round. White's first on-call review (Round 35)
took 4 minutes and found 2 in-round items. No cadence change.

Built from the part logs in PRs #641 to #653. Red opened a PR only in Round 34; Blue was skipped in
all five rounds.

## Metrics

| Round | A (Grey) | B (Red) | D (Black, White) | Round length | Step 6 closed | Conditions |
| --- | --- | --- | --- | --- | --- | --- |
| 31 | 30 min, S6-30 + S6-23 | no findings | 16 min | ~50 min | 2 | C20 set |
| 32 | 31 min, C20 + S6-01 wire form | no findings | 16 min | ~51 min | 0 (S6-01 partly) | C20 met |
| 33 | 95 min, S6-01 + S6-24 | no findings | 40 min | ~2 h | 2 | |
| 34 | 40 min, S6-05 | 4 min, RED-189 (backlog) | 15 min | ~60 min | 1 | C21 set |
| 35 | 31 min, C21 + RED-189 | no findings | Black 37 min, White 4 min | ~69 min | 0 | C21 met |

| Measure | R30 | R35 |
| --- | --- | --- |
| Step 6 done or decided | 8 of 30 | 13 of 30 |
| Open items with nothing blocking them | 7 | 10 (S6-06, 07, 08, 11, 12, 14, 15, 20, 25, 26) |
| Backlog rows open | 3 | ORANGE-083 P3, resending test peer, W-39, W-42 (RED-188 and RED-189 handled) |
| Grey reading per part | ~180 KB | ~50 KB |

## Read of the rounds

- **Pairing works once items are unblocked.** Grey closed two items in Rounds 31 and 33, when the
  needs column showed free items. Rounds that closed none were spent on a blocker (S6-01) or on a
  Black condition.
- **Conditions turn around in one round.** C20 and C21 were each set in Part D and met in the next
  Part A, with no rework.
- **White was late for two rounds.** Black noted in Rounds 33 and 34 that the wire items needed White
  but White was not part of the round, so its review of D307 and D309 waited until Round 35. On call
  (since Round 35) fixes this if Black calls White in the same round a wire or byte-form item lands.
- **Red is quiet but cheap.** One finding in five rounds (RED-189, backlog, fixed by Grey in Round 35),
  at a few minutes per round. Step 6 is mostly wire work, so it stays at high.
- **Context is down.** Grey's reading fell from about 180 KB to 50 KB per part and it has not
  compacted since Round 28. Black and White now compact once per part, so Black is the thread to watch.
- **Friction:** noisy benchmarks twice (Grey settled them with an A/B on prebuilt binaries), a wide
  race-test pattern hit Go's 10-minute timeout (Black), and a docs PR landed mid-part (Grey merged main
  in first).

## Proposed changes

1. **Grey pairs two unblocked items per round** from the 10 now free. At two per round the remaining
   17 items take about 9 rounds. Within current rules.
2. **Black calls White in the same round** any wire, byte-form or stored-format item lands, so White's
   review is not a round late. Within current rules (White on call).
3. **Backlog:** a small script for benchmark A/B on two prebuilt binaries, so benchmark noise stops
   costing Grey time each round.

## Cadence

No change. Red high, Orange low, Green none, White on call, Black high, Rainbow medium. Rainbow's next
review: after Round 40, or earlier when step 6 reaches 15 of 30 (it is at 13).

Part log
round/part: R31-R35 E
color: Rainbow
started / finished (UTC): 2026-11-26 06:39 / 06:55
waited (min): 0
base: main
items: closed 0, opened 3
labels: backlog 1
rework: none
context: read ~30 KB, 0 compactions, fresh thread no
friction: Red and Blue leave no log in rounds with no PR, so their parts are counted from the coordinator's notes
