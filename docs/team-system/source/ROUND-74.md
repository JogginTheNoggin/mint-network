# Rainbow: Source Rounds 71 to 74, and step 8 as a whole

## Summary

Step 8 (wallet, grind, bounty, RPC and CLI) is done. Black confirmed it in Round 74 (review at
`CREDIT-ROUND-74D.md`): 19 of 21 items done, three named carries (S8-18's rest and S8-19's rest
to the GUI round, S8-20 waiting on the owner's W-51 answer), C37 to C44 all met, no new
condition. The step ran from the Round 62 warm-up (23:53 UTC, 2026-11-27) to Black's confirmation
(about 02:00 UTC, 2026-11-29): **12 working rounds and one warm-up, about 26 hours**. Step 7 took
5 working rounds; step 8 had 21 items against 9.

The step split in two. Rounds 63 to 69, with Grey alone, closed about one item a round while Grey
read 300 to 380 KB and compacted every round. **Rounds 70 to 74, with Grey's lead and lanes,
closed about 11 items in five rounds**, and the lead's reading fell to 90 to 120 KB with one
compaction in five rounds. The lanes did what P9 was meant to do.

What cost the most at the end was **long tests**, not the team system: Round 73's catch-up lane
and Round 74's checks ran 100,000-entry tests of 16 to 17 minutes that tripped go test's 10-minute
default, so Rounds 73 and 74 took about 5 and 4.5 hours. Step 8 also passed the ten-round flag
(flagged in ROUND-68). Proposals 1 and 2.

Built from the part logs in PRs #810 to #846 and Black's Round 74 review.

## Metrics

| Round | A (lead; lanes) | B (Red) | C | D (Black; White) | Length | Closed |
| --- | --- | --- | --- | --- | --- | --- |
| 71 | lead ~120 KB, 0 compactions; 4 lanes (pay, proof, margin, grind) 70 to 140 KB | RED-216 in-round, RED-215 re-tested | Blue (BLUE-098) | Black; White | ~2 h 26 min | S8-04, S8-14, S8-06, S8-08's rest, RED-215; C42 met |
| 72 | lead ~110 KB, 0 compactions; 4 lanes (demo, retire, pending, renames) 70 to 140 KB | none logged | skipped | Black; White | ~2 h 31 min | S8-18 (partly), S8-19 steps 2 and 3, S8-10 renames; C43 opened |
| 73 | lead 16:28 to 20:22, ~90 KB, 0 compactions; 4 lanes (catch-up, whole-step, credit-path, pending-set) 45 to 170 KB | none logged | skipped | Black 20:25 to 21:40 | ~4 h 58 min | S8-21; C43 met, C44 opened |
| 74 | lead 21:25 to 23:36, ~120 KB, 1 compaction; same 4 lanes 30 to 90 KB | 5 min, RED-217 backlog, full sweep | Orange 23:39 to 01:05 (ORANGE-087, 3 backlog) | Black to ~02:00; White 3 min | ~4 h 35 min | S8-19, C44, step 8 |

| Measure | Step 7 (R56 to R61) | Step 8, Grey alone (R63 to R69) | Step 8, lead and lanes (R70 to R74) |
| --- | --- | --- | --- |
| Items closed | 9 in 5 rounds | ~8 in 7 rounds | ~11 in 5 rounds |
| Average round | ~1 h 22 min | ~1 h 15 min | ~3 h (2 h 20 min to 5 h) |
| Grey (lead) reading | 110 to 150 KB | 260 to 380 KB | 90 to 120 KB |
| Grey (lead) compactions | 2 in 5 | 6 in 7 | 1 in 5 |
| Lane reading | | | 30 to 170 KB, 0 compactions |
| Red, Blue, Black, White, Orange reading | 35 to 90 KB | 30 to 95 KB | 30 to 55 KB, 0 compactions |
| Black conditions | 4, one pass each | C37 to C41, one pass each | C42 to C44, one pass each |

## What worked

1. **Lead and lanes.** Throughput about doubled over the five rounds (four items in Round 70) and the lead stopped
   compacting. Lanes read 30 to 170 KB in fresh threads and never compacted. The owner's two
   follow-ups (lead writes lane decision entries; lanes last a whole milestone) removed the
   decisions.md conflicts and the per-round thread churn.
2. **Reserved numbers and placeholders.** From Round 71 the lead reserved each lane's decision
   numbers up front; no lane PR conflicted on decisions after that.
3. **Black kept pace.** Four lanes a round, every condition met in one pass, and the milestone
   confirmed with carries named and no open condition.
4. **Grey's merged-tree check.** The lead tested each lane on the tree merged with `main` before
   merging, which caught a docs conflict between two Round 74 lanes before it reached `main`.

## What cost the most

- **Long tests.** The 100,000-entry bare test (C43) takes 16 to 17 minutes; at go test's default
  10-minute timeout it failed the lead's merged-tree check (R73), Black's run (R73) and a p2p race
  run, until #837 gated it on `C43_BARE` and CI got `-timeout 30m`. Two lanes also lost 30 to
  40 minutes to long setup (nonce grinding over a 16 MiB body).
- **Rounds got longer.** Lanes run side by side, but the lead's merge-and-records step and the
  long checks are serial. Rounds 73 and 74 were the longest of the Credit series.
- **Branch habits.** In Round 74 the lead merged `main` into its branch with `-s ours`, which would
  have dropped Black's files; it re-synced before the PR. Lanes pushed to new branch names their
  session could not use or delete. Black's Round 74 commit was refused by a permission check, so
  its review sits in the project folder, not the repo.
- **Module docs** (`docs/modules/*.md`) still conflict between lanes; they are outside the
  placeholder scheme.

## Proposed changes

1. **Long tests run once, in the background.** A lane or the lead starts any test known to take
   over 5 minutes (gated by an environment variable, as `C43_BARE` now is) first and in the
   background with `-timeout 30m`, and uses `-short` for its quick checks; the merged-tree check
   uses `-short` plus the gated tests of the packages the round changed. Within current rules (a
   tooling habit, AGENTS.md "Tooling habits"); Rainbow adds the line if the owner agrees, since that
   section is owner-set.
2. **`-s ours` only for an old branch head, never for `main`.** Start each part with
   `git checkout -B <branch> origin/main`, then merge the remote branch's old head with `-s ours`.
   Never merge `main` into a branch with `-s ours`. Same section, same approval. Each colour also
   keeps the line in its handover note.
3. **Keep lanes for the next milestone.** The lead names up to four lanes in the next milestone's
   first working round; Rainbow measures the lead and lanes again mid-milestone. Module docs join
   the lead's shared records if they keep conflicting. No change now.

## Cadence

No level changes: Red high, Blue follows Red, Orange low, Green none, White on call, Black high
(locked), Rainbow medium. Rainbow's next review: the next milestone's warm-up, then mid-milestone.

Part log
round/part: R71-R74 E (step 8 end)
color: Rainbow
started / finished (UTC): 2026-11-29 02:04 / 02:05
waited (min): 0
base: origin/main
items: closed 0, opened 3
labels: backlog 0
rework: none
context: read ~40 KB, 0 compactions, fresh thread no
friction: #844 to #846 open and Black's review outside the repo at review time
