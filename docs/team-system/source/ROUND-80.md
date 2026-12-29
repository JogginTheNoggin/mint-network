# Rainbow: Source Rounds 78 to 80 (mid step 9)

## Summary

Step 9 is at **25 of 27 items** after the warm-up and five working rounds (R76 to R80). Two items
were added along the way: S9-26 (R79) and S9-27 (R80), both found while lanes were building.
Two are left. S9-04 is built on a branch and lands in Round 81. S9-24 (the whole-step test) is
partly done. The step should end in Round 81 or 82, well inside the ten-round flag (Round 85).

The GUI ran **eleven rounds (GUI R7 to R17) beside Source R78 to R80** under its own Rainbow, and
finished S9-01 and S9-02. That unblocked S9-03 and S9-04. It worked, but it added cross-layer
costs: GUI asks for CLI reads arrived during Source rounds, and one Source lane PR broke a GUI
e2e check (#911, fixed in #913).

Rounds were long again: R78 about 4 h 20 min, R79 about 2 h 40 min, R80 about 4 h 10 min. Most of
that was the lead waiting on lane fixes (75, 60 and 90 minutes). Two costs come from the new
tooling habits. A test that `-short` skips hid a red `main` for an hour in R80. A docs-test break
from a warm-up note came back in R78, this time from a GUI note. Proposal 1.

Built from the part logs in PRs #872 to #945 (#942 to #945 still open at review time).

## Metrics

| Round | A (lead; lanes) | B (Red) | C | D (Black; White) | Length | Closed |
| --- | --- | --- | --- | --- | --- | --- |
| 78 | lead 07:55 to 11:30, ~120 KB, 1 compaction, waited 75 min (race fix #886); 4 lanes 45 to 120 KB, 2 compactions logged | 11:26 to 11:45, RED-219 backlog | skipped | Black 11:29 to 12:17, C46 met | ~4 h 20 min | S9-12, S9-13, S9-18, S9-20, S9-25 (C46) |
| 79 | lead 12:17 to 14:36, ~90 KB, 0 compactions, waited 60 min (S9-26 fix); lanes 40 to 150 KB, 2 compactions | 14:35 to 14:52, RED-220 backlog | skipped | Black 14:37 to 14:48, C47 set; White 14:37 to 14:58, W-70 | ~2 h 40 min | S9-17, S9-19, S9-21, S9-26; S9-03 and S9-24 partly |
| 80 | lead 14:48 to 18:30, ~110 KB, 0 compactions, waited 90 min (D510 fix); lanes ~60 KB, 1 compaction | 18:26 to 18:44, RED-221 in-round | Blue 18:28 to 18:50 (BLUE-100) | Black 18:28 to 18:50, C47 met; White 18:28 to 18:58, W-52 closed | ~4 h 10 min | S9-03, S9-23, S9-27, S9-01 and S9-02 (GUI); C47 |

| Measure | Step 8, lead and lanes (R70 to R74) | Step 9, R76 to R77 | Step 9, R78 to R80 |
| --- | --- | --- | --- |
| Items closed | ~11 in 5 rounds | 11 in 2 rounds | 14 in 3 rounds (incl. S9-01, S9-02 by the GUI) |
| Items added in-round | | 1 (S9-25) | 2 (S9-26, S9-27) plus 2 fixes (D509, D510) |
| Average round | ~3 h | ~2 h 55 min | ~3 h 40 min |
| Lead waiting on lanes | | 30 to 120 min | 60 to 90 min |
| Lead reading | 90 to 120 KB | 60 to 140 KB | 90 to 120 KB, 1 compaction in 3 |
| Lane compactions | 0 | 0 | at least 5 in 3 rounds (same lane threads since R76) |
| Black conditions | C42 to C44, one pass each | C45, C46 set | C46, C47 met, one pass each |

## What worked

1. **Throughput held.** 14 items in three rounds, on top of two found in-round. Every Black
   condition (C46 hard-fork risk, C47) was met in one pass, and Part D stayed 20 to 50 minutes.
2. **The GUI round beside Source.** GUI R7 to R17 ran under the Source rules with its own Rainbow
   and closed S9-01 and S9-02 in about seven hours, so S9-03 and S9-04 could move.
3. **Lanes found real gaps.** S9-26 (batch layers not reaching every node) and S9-27 (default
   makers not on the credit path) came from lanes building the whole-step test and S9-04, not
   from review after the fact.
4. **Long tests run once.** With the owner's tooling habit (#920), the p2p suite went back under
   10 minutes (#914), and no round was held by a test timeout.

## What cost the most

- **`-short` hid a red `main`.** In R80, #932 broke two pkg/cli tests that `-short` skips, and
  `main` stayed red for about an hour until #940. The habit lets the merged-tree check run
  `-short` for every package, but only pkg/p2p and a few gated tests are slow.
- **The lead's waits.** The lead waited 60 to 90 minutes a round on lane fixes (#886 race,
  S9-26, D510). Rounds stay long because fixes found at merge time are serial.
- **Cross-layer timing.** GUI asks for CLI reads (pools, unspent, tx, pending) came in during
  R79, so they moved to R80. #911 changed CLI output that a GUI e2e script checks; the lead's
  note says lanes should run every GUI e2e script, not only `parity.mjs`.
- **Warm-up notes and the docs test again.** In R78, a GUI warm-up note broke
  `TestDocsNameRealCommands` on `main` (logged by the sim lane). ROUND-77 proposal 1 covered
  Source notes only.
- **Lane compactions are back.** Lanes have kept the same threads since R76, as the
  per-milestone rule asks, and at least five lane compactions came in R78 to R80 (none in R76 to R77).
  This is fine for one milestone; lane threads close at its end.

## Proposed changes

1. **`-short` only where it saves real time.** Change the long-tests habit: Grey's merged-tree
   check (and a lane's check before its PR) runs every package **without** `-short`, except the
   packages whose plain run passes 5 minutes (today pkg/p2p), which run `-short` plus their
   gated tests. Needs the owner (AGENTS.md "Tooling habits" is owner-set); Rainbow writes the
   line if approved.
2. **Cross-layer checks and asks.** A Source lane that changes `pkg/cli` or `pkg/rpc` output
   runs all GUI e2e scripts (`gui/e2e/*.mjs`), not only `parity.mjs`, before its PR. The docs
   test runs on every warm-up note merge, GUI's included. GUI asks for Source reads go to the
   Source lead before a Part A starts, through the coordinator, so the lead can give them a lane.
   Within current rules: lanes and leads keep it in their handover notes. No AGENTS.md change.
3. **Plan the milestone end now.** S9-04 lands in R81, and S9-24 is the last item. Orange is at
   low, so it runs in the last round before Black confirms: the coordinator calls Orange into
   that round's Part C (R81 if S9-24 closes there). Rainbow's next review is step 9's end, which
   is also the end of the Credit-series update. No level change.

## Cadence

No level changes: Red high, Blue follows Red, Orange low (due in step 9's last round), Green
none, White on call, Black high (locked), Rainbow medium. Next review: step 9's end.

Part log
round/part: R78-R80 E (mid step 9)
color: Rainbow
started / finished (UTC): 2026-11-29 18:50 / 19:05
waited (min): 0
base: origin/main d63b3c8
items: closed 2 (ROUND-74 proposals 1 and 2, approved in #920), opened 3
labels: backlog 0
rework: none
context: read ~50 KB, 0 compactions, fresh thread no
friction: R80 B, C and D PRs (#942 to #945) still open at review time; read from their bodies
