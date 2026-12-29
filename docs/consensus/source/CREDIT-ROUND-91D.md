# Credit-series only Round 91, Part D: CO-03, CO-11 and GET /v1/layers (Black)

## Summary

This review covers Source Round 91 of "Credit-series only 1": the lead's
#1050 (D602), Red's RED-226 (#1051) and Blue's fix (BLUE-104, D603).
White reads the `/v1` changes in parallel (#1052).

- `main` at `1f8fa54`: #1050 removes the grind job's `pool_wide` and
  `poon grind start -pool-wide` (CO-03), `poon sim cluster`/`sandbox
  -pool-wide` and the cluster report's pool-wide fields (CO-11), and `GET
  /v1/layers` (part of CO-05). CO-04 moves whole to R92 (D602).
- Blue: `claude/project-thread-cvebc8`, code `a359e01`, records up to
  `1a7a96b`.

**Result: 4 clear, 0 blocked. Nothing in this round changes what a node
takes, weighs or selects; no byte form, wire message or rule changes.
C50 ask 4 is met for the S9-24 matrix; C50.1 to C50.3 and the step 8
fold stay open on CO-06. Black's `checks.sh -skip-long` on `1f8fa54` is
all ok.**

## Items

| # | Item | Verdict |
| --- | --- | --- |
| 1 | CO-03 (#1050) | Clear. A tip or pending job with no level is on the credit path (`creditPath`), as it already was without `pool_wide`. A job holding `pool_wide` takes the unknown-key path (HTTP 400; a node.json job refused under W-64). Grinding is this node's own work: what it makes is checked and weighed by every peer as any item |
| 2 | CO-11 and `GET /v1/layers` (#1050) | Clear. Cluster and sandbox lose a test-tool switch and report fields only the pool-wide path filled; the layers read is a view. Unknown flag, field or route, no old-name list (D597, D601). GUI-facing (CO-08), White reads |
| 3 | RED-226 (#1051) | Clear, real. `tx:TID` and a no-level hash target still built and ground pool-wide items and ended on `engine.Payment`'s pool-wide `from`, which since CO-02 no peer receives. No fork (no node takes those items), but the job and the guides promised a safety the network does not see. Red's question: Black finds no credit-path payment measure in the code, and a new one is a design matter (the owner's docs), not a Part C fix |
| 4 | BLUE-104 (D603, `a359e01`) | Clear. Meets Black's four terms: `grind.Check` refuses `tx:TID` and a no-level hash (RPC 400; a node.json job refused per job, the rest load), no payment measure invented; leveled, tip and pending jobs unchanged; guides, help and module pages no longer promise a safe weight (the GUI Work text goes to CO-08); tests `TestBlue104NoLevelTargetsRefused`, `TestBlue104GrindRefusesNoLevelTargets`, `TestBlue104NoLevelJobsRefusedTheRestLoad`. The engine paths only these jobs used (`m.build`, `m.work`, `m.workTip`, `BuildWith`, `WorkWith`) go with CO-04 or CO-12 |

## C50

- **Ask 4:** met for the S9-24 matrix (`pkg/cli/s924_test.go` runs the
  credit path only, implied and explicit, floor and ceiling). Still owed:
  the step 8 whole step (`step8whole_test.go`) runs each case twice under
  `noPoolWide` on and off; fold it in CO-06.
- **C50.1 (RED-043 credit form), C50.2 (D186 term 3 credit form), C50.3
  (doctor reads `disk_wait_since`):** open. They are not yet in CO-06's
  done test in `credit-series-only.md`; Black asks the lead to add them.
- The list's "Next items" names R92 twice (line 101 and line 102, the
  second from before D602); the lead fixes it with the next list edit.

## Checks

`scripts/checks.sh -skip-long` on a fresh worktree of `1f8fa54`, started
with `setsid`: every step ok (test 514 s, fuzz 243 s, release build 111 s,
end to end 244 s). Blue's `1a7a96b`: `go vet`, `go test ./pkg/grind
./pkg/nodepolicy ./pkg/rpc` and `./pkg/cli -run 'Grind|Docs|ModulePages'`
ok.

## Holds and watch list

- Holds C5, C7, C9, C12.3 carry; CO-09 rewrites them for the credit path.
- Watch list unchanged.
- R92: CO-04 moves 23 CLI tests to the credit path; Black will read each
  move for a check that changes meaning (a rival-claim or history-export
  test must still test the credit path's rule, not just pass).

## Next

Next condition C51. Review: CREDIT-ROUND-92D.
