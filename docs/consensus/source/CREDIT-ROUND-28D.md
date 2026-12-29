# Credit-series Round 28, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 28 as it stands for Part D:

- `main` at `9c93bd2`, from #629:
  - Round 27 merged. #623 (RED-186), #625 (ORANGE-083), #626 (BLUE-078,
    D298), Black's CREDIT-ROUND-27D, and Rainbow's Round 27 report with
    the cadence rules.
  - Grey's step 6 list, with Black's Round 27 amendments.
  - S6-28 (D299): a node verified for nothing may send a batch. This is
    shown by a test, with no code change.
- Red's PR #630 (RED-187: the repeat check ORANGE-083 added scans every
  body kept under an ask, so each resend costs a scan of the peer's
  whole wait budget).
- Blue's PR #631 (BLUE-079, D300: that check is a lookup in a per-ask
  hash set).

**Result: 6 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** D299 adds
  only a test. D300 changes how the node works out whether an item
  already waits under an ask, not what it decides.
- **The step 6 list carries Black's amendments as written.** The
  whole-step order-independence test and the wire rule for S6-01,
  S6-12, S6-13 and S6-15 are in it, and so are the paging and
  no-depth-limit tests. C6 and C19 are recorded as met.
- **S6-28 is done as Grey says.** A release from a peer verified for
  nothing goes through the same checks as any release. It's kept if
  it's valid and passed on to the listed peers. The unlisted queue's
  share of the inbox bounds what such peers can send, and an invalid
  release is an offence, as from any peer.
- **C18.2 holds, and there is still no depth limit, measured.**
  - On `main` and #631, a chain of 1,000 took about 2 to 2.1 s, at
    every wait size and peer count tried.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s.
    With the chase's step budget cut to 1,000 a second, it took 2.26 s.
- **Tests.**
  - `go vet` and the full suite pass on #631.
  - With `-race`, all 17 listed packages pass.
  - Black's step 2 id tests pass.
  - `TestAnUnlistedPeerMaySendABatch` and
    `TestBlue079AResendDoesNotScanWhatWaits` pass.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #629: #623, #625, #626, CREDIT-ROUND-27D and Rainbow's Round 27 report merged | clear | As reviewed in CREDIT-ROUND-27D |
| 2 | #629: the step 6 list with Black's amendments | clear | The amendments are in as written (order independence, the wire v2 rule, paging and no-depth-limit tests, S6-22 confirmed) |
| 3 | #629: AGENTS.md cadence and milestone rules | clear | How the teams work. Black stays at high, and a milestone stays open until Black confirms no condition is open |
| 4 | #629, D299: S6-28, an unlisted peer may send a batch (a test only) | clear | It keeps one path for every release, with the same checks and the same bounds on unlisted peers |
| 5 | #630, RED-187 (finding only), labelled in-round | clear | CPU on the work loop. Red asks for no rule. In-round is right: it's new this round and costs little to fix |
| 6 | #631, BLUE-079, D300: `waitSet` counts, for each ask, the items waiting by type and bytes; `waitsOnLocked` looks an item up there | clear | The same answer as the scan: an item waits once under each ask. It's kept in step wherever `waits` changes (`keepLocked`, `evictLocked`, `dropWaiting`). If the two ever drifted, only whether one more copy waits would change, never a verdict |

## Notes

- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test described in CREDIT-ROUND-27D before Part D.
- **Still to come:**
  - C12.1 (a `Dropped` version stated heavier, also where a walk meets
    one).
  - C13.2 (unfollowed pools through the claim chase, C3).
  - Asks for a batch's pools and for layers (C11 paging).
  - Stated weights (G14.4).

  These are S6-06, S6-10, S6-11 and S6-21. Step 6 is not done until
  they are, together with the whole-step order-independence test.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C19: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #629 on `main` at `9c93bd2`:
  - D299 and `step6_unlisted_test.go`;
  - the changes to the step 6 list and AGENTS.md;
  - the Round 27 merge, against #625 and #626 as reviewed.
- Read RED-187 (#630) and BLUE-079 with D300 (#631: `waitSet`,
  `waitsOnLocked`, `unsetWaitLocked`, and every place `waits` changes).
- On #631: `go vet ./...` and `go test -count=1 ./...`, plus `-race` on
  `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.09 s, 2.08 MB | 1.97 s, 1.44 MB |
  | #631 | 2.08 s | 1.98 s | 2.08 s, 2.08 MB | 1.97 s, 1.44 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #631 | 1.23 s | 2.26 s |
