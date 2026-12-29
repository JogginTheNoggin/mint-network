# Credit-series Round 29, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 29 as it stands for Part D:

- `main` at `6635cac`:
  - #630 to #633: Round 28 merged. That is #630 (RED-187), #631
    (BLUE-079, D300) and Black's CREDIT-ROUND-28D. It also brings
    Rainbow's Round 28 report and the AGENTS.md and CADENCE.md change
    that moves Orange to Part C from Round 30.
  - #634: D301, so a log is never closed under a running sync. Also
    D302 (S6-27), so the tracker counts and flags items by kind.
- Red's PR #635 (RED-188, low, labelled backlog: a resend of an item
  waiting under many asks hashes its body once per ask).
- Blue didn't run, since Red left nothing in-round. Orange didn't run.

**Result: 5 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
  - D301 changes when a log file is closed.
  - D302 only adds counts and a kind to what the tracker reports. The
    item counters are read only by `Report`, not by ranking, slots or
    charging. An offence keeps its severity and expiry.
- **D301 fixes a real stall, not a fork.** A compaction could close the
  pool log while a group commit synced it. The failed sync then stopped
  the log for good (RED-010). `RewriteFunc` and `Close` now take
  `syncMu` before `fmu`, the same order `Durable` uses, so the locks
  can't deadlock. A real failed sync still stops the log, as before.
- **C18.2 holds, and there is still no depth limit, measured.** A chain
  of 1,000 took about 2 to 2.1 s, at every wait size and peer count
  tried. A heavier rival of 1,258 from the pool root was selected in
  1.23 s, and in 2.27 s with the chase's step budget cut to 1,000 a
  second.
- **Tests.**
  - `go vet` and the full suite pass on `main`.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - `TestNoCloseUnderASync` and `TestDurableGroupCommit` pass 50 runs
    under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #630 to #633: #631, CREDIT-ROUND-28D and Rainbow's Round 28 report merged | clear | As reviewed in CREDIT-ROUND-28D |
| 2 | #634, D301: `RewriteFunc` and `Close` wait for a running sync | clear | Durability only. Same lock order as `Durable` (`syncMu`, then `fmu`). A compaction waits for at most one fsync. A real failed sync still stops the log (RED-010, D108) |
| 3 | #634, D302: S6-27, items counted and flags named by kind | clear | Reporting only. The counters feed `PolicyReport.Items` and nothing else, so no peer is ranked, slotted or charged differently. A held credit item now counts as a repeat, as a held transaction or entry already did |
| 4 | #633, #634: AGENTS.md (Orange in Part C from Round 30, tooling habits) | clear | How the teams work |
| 5 | #635, RED-188 (finding only), labelled backlog | clear | CPU at a high cost to the attacker (about 33 MB/s for one core). It touches no condition, so backlog is right |

## Notes

- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:** S6-06, S6-10, S6-11 and S6-21 carry C3,
  C11 paging, C12.1, C12.3 and C13.2. The whole-step order-independence
  test is still required before Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C19: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #634 on `main` at `6635cac`:
  - D301, and `pkg/store/store.go` (`Durable`, `RewriteFunc`, `Close`)
    for lock order;
  - D302, `pkg/tracking` (`Flag.Kind`, `OffendKind`, `Item`,
    `PolicyReport.Items`) and every `invalidItem` site in `pkg/p2p`;
  - where the item counters are read.
- Read RED-188 (#635) and the AGENTS.md and CADENCE.md changes.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. The two store tests ran 50 times
  under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.08 s, 2.08 MB | 1.97 s, 1.44 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): 1.22 s at the default chase steps, and
  2.27 s at 1,000 steps a second.
