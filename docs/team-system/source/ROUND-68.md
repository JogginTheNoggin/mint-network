# Rainbow: Source Rounds 63 to 68 (mid step 8)

## Summary

Step 8 (wallet, grind, bounty, RPC and CLI) is at **6 of 21 done, 8 partly, 6 open and 1 waiting
on the owner** after six working rounds (Rounds 63 to 68, 23:55 to 08:07 UTC, about 8 h 12 min).
Rounds are short and steady, about 1 h 5 min to 1 h 20 min after the first. Every Black condition
(C37 to C40) was met in one pass, Black waited 0 minutes in every round, and every colour except
Grey reads 30 to 95 KB with no compactions.

**Grey is the bottleneck.** It read about 300 to 380 KB in each Part A from Round 64 on and
compacted once in every one of those five rounds (Round 68 had one more mid-round). Its biggest
reads are the long FEATURES row and the step list. This is the trigger the owner set on
2026-11-28 for suggesting P9 (feature members for Grey) before step 8's end. Proposal 1.

Two smaller issues: Grey's Part A PRs from Round 64 to Round 68 had no part log (Grey supplied
the numbers when asked and logs again from Round 69), and at about one done item per round step 8
will likely pass the ten-round flag (Round 72). Proposals 2 and 3.

Built from the part logs in PRs #769 to #793, Grey's numbers sent on request, the step 8 list, and
merge times.

## Metrics

| Round | A (Grey) | B (Red) | C (Blue; Orange) | D (Black alongside C; White) | Length (A merge to D merge) | Closed |
| --- | --- | --- | --- | --- | --- | --- |
| 63 | 70 min, S8-01 + S8-13 (partly) | 5 min, RED-209 in-round | Blue 26 min; Orange 31 min (early call, ORANGE-086, 4 backlog) | Black 49 min; White 4 min | ~2 h 3 min (incl. A) | S8-01, C37 |
| 64 | ~86 min, S8-02 + S8-12 + BLUE-094 | 3 min, RED-210 in-round | Blue 17 min | Black 28 min | ~1 h 20 min | S8-02, S8-12, C38 |
| 65 | ~71 min, S8-04 + S8-08 (partly) + BLUE-095 | 4 min, RED-211 in-round | Blue 17 min | Black 21 min; White 3 min | ~1 h 15 min | C39 |
| 66 | ~72 min, S8-03 + S8-15 + BLUE-096 | no finding, no log | skipped | Black 22 min; White 4 min | ~1 h 20 min | S8-03, S8-15 |
| 67 | ~53 min, C40 + S8-05 + S8-06 (partly) | 7 min, RED-212 backlog | skipped | Black 20 min | ~1 h 5 min | S8-05, C40 |
| 68 | ~54 min, RED-212 + S8-10 + S8-14 (partly) | no finding, no log | skipped | Black 20 min | ~1 h 5 min | none whole |

| Colour | Reading per part | Compactions |
| --- | --- | --- |
| Grey | ~260 KB (R63), ~300 to 380 KB (R64 to R68) | 0 in R63; 1 in each of R64 to R68 (2 in R68) |
| Black | 35 to 95 KB | 0 |
| Red, Blue, Orange, White | 30 to 60 KB | 0 |

| Measure | Step 7 (R56 to R61) | Step 8 so far (R63 to R68) |
| --- | --- | --- |
| Items done | 9 in 5 working rounds | 6 of 21 in 6 (8 more partly) |
| Average round after the first | ~1 h 22 min | ~1 h 13 min |
| Grey reading | 110 to 150 KB | 260 to 380 KB |
| Grey compactions | 2 in 5 rounds | 5 in 6 rounds |
| Black conditions | 4, each one pass | 4 (C37 to C40), each one pass |

## What worked

1. **Grey benchmarks what the round changed** (ROUND-61 proposal 1). Every Part A from Round 64
   ran `scripts/bench-ab.sh` on the standing four packages plus the changed ones (creditpool,
   engine, node, wallet, rpc and others), re-ran readings over 1.25 with more rounds, and fixed one
   real regression in-part (R63, and PoolLayer in R68). Orange was called once, early, for ORANGE-086.
2. **Red, Blue and Black are fast.** Red's parts take 3 to 7 minutes on the round's changes;
   Blue's fixes 17 to 26 minutes; Black finishes 20 to 28 minutes after starting, with no waiting.
3. **White on call** joined three rounds for byte-form and RPC changes and kept its findings as
   backlog rows (W-62 to W-66).
4. **Pairing.** Grey took two items (plus Blue's fix) in every Part A without touching the same
   files.

## What cost the most

- **Grey's context.** Grey's reading more than doubled from step 7. Step 8's list is long (21
  items, many rows with long done tests), and the FEATURES row grows each round. Grey now fills
  its context within one Part A, so every round it loses working memory mid-part. So far it shows
  in rework (three check failures fixed in-part in R63, a docs-test failure in R68), not in
  missed items.
- **Missing logs.** Grey's Part A logs stopped after Round 63, and Red logs nothing in a round with
  no finding (no PR). Grey's own numbers came back on request; Red's no-finding parts are short and
  Black's log covers them.
- **Pace against the flag.** Six done in six rounds leaves 14 (13 without S8-20). Eight of those
  are partly done, so the pace may rise, but at the present rate step 8 runs to about Round 76.

## Proposed changes

1. **Bring P9 forward for Grey to the next working round.** Grey splits Part A into a lead and up
   to four lanes (owner's cap), each lane on its own thread (`[Source/Grey/Lead]`,
   `[Source/Grey/A: lane]`) with its own items and only the step list rows it works; the lead
   reads the whole list, merges, and writes the docs. Other colours stay single. This is the
   owner's 2026-11-28 decision moved earlier, on the trigger it named; it needs the owner's yes.
   Rainbow writes the AGENTS.md text as one PR for Grey's next Part A. Until then, a cheap step
   within rules: Grey reads only the step list rows it works that round and the FEATURES rows it
   changes, not the whole files.
2. **Every part logs, even an empty one.** Grey adds its part log to each Part A PR again (Grey
   agreed, from Round 69). Red, when it finds nothing, puts its part log in its finished message to
   the coordinator, which passes it to Rainbow. Within current rules (AGENTS.md, Part log).
3. **Step 8 pace: flag, no change yet.** Rainbow flags step 8 now as likely to run past ten rounds.
   Grey finishing the eight partly items first, two a round, keeps it near Round 72. No rule change.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium. Rainbow's next review: step 8's last round, or after Round 73, whichever
comes first; if P9 starts early, Rainbow reviews the first round that uses it.

Part log
round/part: R63-R68 E (mid step 8)
color: Rainbow
started / finished (UTC): 2026-11-28 08:08 / 08:09
waited (min): 2 (Grey's numbers)
base: origin/main
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~30 KB, 0 compactions, fresh thread no
friction: Grey's R64 to R68 Part A PRs had no part log; Red logs nothing in a round with no finding
