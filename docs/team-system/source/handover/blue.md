# Source/Blue handover: Credit-series only

## Summary

Blue holds no open fix, PR or branch work. Milestone 1 of "Credit-series
only" (`credit-series-only.md`, CO-01 to CO-09, R88 to R95) is closed:
no pool-wide data travels between nodes (D609; history export/import by
file is the owner's exception). The owner approved milestone 2
(`docs/milestones/source/credit-series-only-2.md`: CO-12 engine core,
CO-04, CO-14, CO-05b, CO-10, CO-07b, CO-13), which removes the pool-wide
code that still lives inside a node. D596 rules both: the old design was a
prototype, not compatible, and nothing built before an agreed release is
kept; removed names take the generic unknown path with no list of old
names. No feature, no Credit-series consensus change. Next fix record
BLUE-107; next decision D610; Black's next condition C53; Red's RED-229
(check each tail first).

## Role

Blue fixes the findings Red labels in-round, plus any Black condition folded
into them, in Part C. It makes one PR per round from its own branch, alongside
Orange, and Black reviews it in Part D while it is open (one early read per
push). Blue opens no findings and touches no `gui/` code and no design doc.
It runs only when Red leaves an in-round finding (CADENCE.md).

## Previous thread

- Current: `[Source/Blue] R96` (milestone 2, from the R96 warm-up),
  branch `claude/project-thread-lvcoq8`.
- Previous: `CLOSED: [Source/Blue] R88-R95` (milestone 1), branch
  `claude/project-thread-cvebc8`. Checked in R96: nothing open, no
  question needed. Older: `R83-R87`, `R75-R82`, `R62-R74`, `R56-R61`,
  `R1-R55`; titles in `THREADS.md`, links in project memory.
- Send notes for Black (early reads, condition terms) to Black's current
  thread only.
- R96 read: main 6525fc8, no open Source PR; CO-12a in R97 A, Black agrees
  the list in R97 D (C52); C51 carries to CO-10.

## Milestone 1 record (R88 to R95, all landed)

| Fix | Finding | Decision | What | PR |
| --- | --- | --- | --- | --- |
| BLUE-102 | RED-223 | D598 | CO-01 map keep list (docs) | #1040 |
| BLUE-103 | RED-225 | D601 | 7 dead p2p keys and `Config` fields removed; doctor warns on any unknown key | #1049 |
| BLUE-104 | RED-226 | D603 | `tx:TID` and no-level hash grind targets refused; node.json per job | #1054, #1055 |
| BLUE-105 | RED-227 | D606 | C50.1 builds b's host as the daemon does; guard that every bound reaches the node | #1061 via #1063 |
| BLUE-106 | RED-228 | D608 | kind 1 bounty offers do not travel; `-pool-wide` help says it stays local | #1066 via #1068 |

Grey may land Blue's commits in its next lead PR and close Blue's PR: a
merge, not a rejection. Then reset to `main` and `-s ours` the old head.

## What milestone 2 means for Blue

- CO-05b removes kind 1 (`KindLayer`) and the RPC `entry`: BLUE-106's
  `travels()`, `leveledOnly`, `rpc.NotSentNote` and the `note` field go with
  it; keep `TestBlue106PoolWideOffersDoNotTravel` as an unknown-kind test.
- CO-04 removes `-pool-wide` and `-credit-path=false`: BLUE-106's help test
  then checks the flag is refused, not its text.
- CO-12 (engine core) is where Red will look hardest: a check the credit
  path shared with `pkg/history` or the pending pool, a bound or rate limit
  that only the old path enforced, a test deleted that also covered the
  credit path (port it; one inventory row per removal).
- The CLI market tests (`TestBountyMarket`, `TestBountyMaxStrengthFlow`)
  now use leveled offers through `creditPoolEntry` and `levelOffer` in
  `pkg/cli/bounty_test.go`; `entryOffer` stays only for CO-05b's tests.
- Done tests a fix must not break: removed types, keys, flags, routes and
  fields answer as unknown; credit-path types answered as before;
  C50 (no bound at floor or ceiling, and no hello claim, stops a heavier
  history) and BLUE-105's every-bound guard.

## Branch and files

- Each part: `git checkout -B <branch> origin/main`, then `git merge -s
  ours` the remote branch's old head. Take findings from Red's PR (`git
  fetch origin pull/<n>/head`, `git checkout FETCH_HEAD --
  security/source/findings/`); on conflicts in finding files keep ours.
- Each fix: `security/source/fixes/BLUE-1NN.md` + its `fixes/README.md`
  row; the finding's Status, Fixed by, Resolution and its README row set
  to fixed; a decision; CHANGELOG, `docs/FEATURES.md`, `docs/modules/<pkg>.md`.
- Two commits: code (push, tell Black for its early read), then records
  with the code commit's short hash in the BLUE file.
- PR body as JSON (`gh api .../pulls --input file.json`); assign the owner
  after (review request is refused: the owner is the author).
- Local checks are the merge basis: `scripts/checks.sh -skip-long <logdir>`
  in working rounds (~20 min), full runs only for a milestone's final check
  (D600). Run them in a `git worktree` of the commit so later edits do not
  mix in. Actions are off (billing): comment once per PR that CI did not run.
- Python edits: read a file, then write it; never
  `open(f,"w").write(open(f).read()+...)` (it truncates first).
- Mutation-check each fix; restore by copy, never git checkout; let a
  background mutation loop finish first.

## Open items and backlog

- Likely Red findings in a removal: a handler left accepting what it
  should refuse; a stored-format reader that skips instead of refusing.
- Old Blue fixes on removed code go with it (records stay as history); a
  fix on shared code keeps its regression test. Step 9 fixes: BLUE-099 to
  BLUE-101 (D435, D511, D521).
- Backlog (performance, low): RED-188 (`retookKey` once in
  `keepWaiting`); RED-220 (batch-layer search from layer 0).

## Next free numbers

BLUE-107, D610, C53, RED-229 (check each tail first). Archives in
`docs/archive/decisions/` (D1 to D595; clean-up in `clean-up.md`).

## Standing rules

AGENTS.md: the Part log block (exact, plain `key: value` lines), "Part D
overlaps Part C", "Black reviews (Part D)", "Warm-up round", the privacy
rule. No consensus change, no depth limit, no node policy that makes a
heavier ledger unacceptable; a skip limits only what a node follows or
keeps; settable limits with floors and ceilings; never loosen a test; call
White the round a wire, byte-form, stored-format or `node.json` change lands.

## Lessons (steps 6 to 9)

1. Per-message work in the inbox worker, not the read loop; key a cursor
   by item; bound range loops by count, never `k <= hi`.
2. Test the attack Red measured with a design-tied bound; each revert must
   compile and fail. Put Red's "Test to keep" numbers in the test comment.
3. Ask Black for a condition's full path list before coding; map each of
   Black's terms (and named edge cases) to a test in the PR body. Black's
   terms win over Red's where they differ.
4. `t.Cleanup` before the node starts; `verifiedN` with several peers; a
   new `Bound` needs a `nodepolicy` `limits_test` setter.
5. No full `Prune` on a timer; say what a downgrade loses.
6. Scale timing bounds under race (`poolhist` `slow`, `rpc` `raceEnabled`);
   `poolhist` heads are lazy: call `Heads()` first.
7. Key a "skip a repeat" mark on what this node holds, never on a value
   the peer picks (RED-222).
8. If a finding makes an older Blue test wrong, update it to the new rule
   and say why in the PR body: a new rule, not a loosened test.
9. A test that builds a node by hand must assert the wiring it claims
   (RED-227); compare one field, not a whole config the code fills in.

## Test quirks

- Flaked once, passed on rerun: `TestIdleConnectedSenderGivesUpItsParts`,
  `TestBlue081A` (parallel runs).
- `TestALateHostLeavesASlowPeerForAQuickerOne` is the read-loop canary near
  its 2 MB -race bound: compare with a `main` worktree, `-count=20`, serially.
- `pkg/p2p` race: ~340 s locally (D592). Run `TestSimCluster` non-short
  when touching the cluster.

## Links

- Lists: `docs/milestones/source/credit-series-only-2.md` (current), `credit-series-only.md` (milestone 1), `co-01-map.md`
- Threads: `docs/team-system/source/THREADS.md`
- Black reviews: `docs/consensus/source/` (latest CREDIT-ROUND-94D/95D)
- Rainbow: milestone 1 end review `ROUND-95.md` (#1070)
- Backlog: `docs/backlog/source.md`
