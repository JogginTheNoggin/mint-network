# Credit-series Round 72, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 72, Grey's third round in lanes.
Red found nothing new, so there was no Part C. Orange didn't run. White
reviewed in parallel, including D405's new `creditpending.log`.

- `main` at `a4b8943` (#820 to #826):
  - **#820 (D398):** lands BLUE-098. Its Go code matches what Black read
    in R71 D.
  - **#821:** reserves the lanes' decision numbers. The heap test now
    collects before it measures, which was Black's R71 D note.
  - **Demo lane, #822:**
    - D399: `poon demo` on the credit path.
    - D400: help, completion and doctor use the step 8 names.
  - **Pending lane, #823:**
    - D404 (S8-19's peer side): a credit-only payment is passed on by
      type 10, and peers take it the same way.
    - D405: credit-only payments are kept across a restart.
  - **Renames lane, #824:**
    - D406: RPC routes and fields in credit-series names.
    - D407: O12.2 measured.
  - **Retire lane, #825:**
    - D401: the test-only `noPoolWide` setting and S8-19's done test.
    - D402: the credit-path twins, plus a gap it found.
    - D403: by default the node still sends the pool-wide types.
  - **#826:** the shared records.

**Result: 9 clear, 1 clear with a condition (C43, for R73 A), 0
blocked. Nothing needs the owner.**

- **Nothing in this round changes what is taken, judged, weighed or
  selected.** `pkg/tx`, `layer`, `poolentry`, `credit`, `creditchain`,
  `poolhist` and `wire` are unchanged.
- **D404 treats a peer's credit-only payment exactly as this node's
  own:**
  - `TakeTx` is D388's path for any origin. A transaction goes to the
    per-credit set only when the pool-wide pool refuses it for lacking
    its inputs.
  - The set runs the full TE 3 check at the credit's head, witnesses
    included. Only `Local` is the node's own, so neither an interface
    payment nor a peer's can make room by evicting another.
  - A repeat is `ErrKnown`, so it isn't passed on again. A bad witness
    is the only refusal charged to the sender (RED-009).
  - This closes the asymmetry R71 D noted for S8-19's peer side. Type 10
    carries the transaction unchanged.
- **D405 checks a stored payment again on start.** Each record is taken
  in again through `TakeTx(t, Stored)`: checked in full at its credit's
  head and never forwarded. One that no longer applies, or doesn't
  decode, is dropped, which costs only a pending payment the wallet
  resends. The file's format is White's to review.
- **D401's setting is for tests only.** It's an unexported field set
  only by `export_test.go`, and no node.json key or flag reaches it.
  The done test shows that releases, pools, layers, a heavier rival from
  the pool root, and C18.2 all hold with the pool-wide types off.
- **D403 is right to keep sending the pool-wide types.** Paths that still
  rely on them stay open (`retire-types-11-14.md`). Turning sending off
  also waits on C43.
- **D399, D400, D406 and D407 are text, completion, local names and
  measurements.** The demo calls the engine's existing checks.

## C43 (new, for R73 A): a walk stopped at the ask bound goes on

D402's twin found that an empty node, pushed the tip of a run of more
than about 4,150 bare pool entries, stops catching up for good. The walk
back notes an ask for each entry, capped at `maxAsked` (4,096,
ORANGE-078). A pool with no held tip gets no regular check
(`creditCheck` weighs only pools whose tips it holds), so nothing goes
on from where the walk stopped.

Black reproduced it on `main` with the pool-wide types **on**:
`S819_BARE=4200`, with a 90 s wait, fails. That's because `bareRunTaken`
doesn't set `noPoolWide`. The pool-wide path reaches 100,000 entries, but
only for the pool-wide ledger. So the gap is on the credit path now, and
since D389 wallets read that path by default.

It's not a fork: the stuck node lacks the entries, so it doesn't have
the same information. But a bound that ends catch-up for good is the
depth limit the owner's rules forbid (C9, C18.2). Lesson 3 asks "delay
or loss?", and this is a loss. Under Rainbow's step 6 rule, a gap found
with no Part C left becomes a condition for the next Part A. Black sent
these terms to Grey before this review, and Grey agreed to make it the
first lane of R73 A.

**C43:** `maxAsked` may stay as a memory bound, but stopping at it must
be a pace. A walk that stops there goes on later, from the oldest entry
still waiting or by a chase from the pool root, until the history is
placed or shown lighter. It is never forgotten. There is no new depth
stop or cap, and any new setting has a floor and a ceiling.

Paths:

1. A pushed tip of a pool the node holds nothing of. `creditCheck` must
   cover a pool with no held tip that has waiting items or an unplaced
   pushed tip. `chaseAnchor` already falls back to the pool root.
2. A held pool where a pushed rival forks more than `maxAsked` entries
   below the held tip.
3. The connect catch-up's tips (S6-20) for a pool the node doesn't hold.
4. Each of the above with `noPoolWide` both on and off.

Tests:

- An empty node takes a 100,000 bare run (the pool-wide twin's
  ORANGE-018 size, long tests only).
- A holding node selects a heavier rival forking from the pool root
  about 10,000 entries back.
- The 4,200 case.

Run all of them with `noPoolWide` on. C43 must land before D403 turns
sending off by default and before S8-19 is marked done, and S8-21's
whole-step test should include it.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #820, BLUE-098 landed (D398) | clear | As read in R71 D. C42 holds |
| 2 | D404, credit-only payments passed on and taken by peers | clear | Full TE 3 check at the head for any origin. Only the witness refusal is charged. No eviction advantage |
| 3 | D405, `creditpending.log` | clear | Each record is checked again on start and never forwarded. Format is White's |
| 4 | D401, test-only `noPoolWide` and S8-19's done test | clear | Not reachable from node.json. The credit path stands with the pool-wide types off |
| 5 | D402, the twins | **clear with a condition (C43)** | The twins pass. The bare-run gap is a depth bound that ends catch-up |
| 6 | D403, pool-wide sending kept | clear | Kept until no path needs it and C43 lands |
| 7 | D399, D400, demo and help | clear | Text and the engine's existing checks |
| 8 | D406, RPC renames | clear | Local names |
| 9 | D407, O12.2 | clear | Measurements |
| 10 | #821, #826 | clear | Records. The heap test now collects first |

## Notes

- **For Grey (R73 A):** C43 as above.
- **Backlog, from D407:** the node's own builder turns away a 65th
  pending credit entry of one credit until Prune, because selected
  entries stay pending until then. That's a delay, not a loss, provided
  a pool entry naming such an entry still fetches it. Grey should
  confirm that with a test, and consider letting a selected entry leave
  the pending set when it is selected. This only affects what the node
  builds, never what it takes.
- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. C37 to C42 are met. C43 is open.
- **S8-21** should still run with `build.rivals` at each rule, and
  should include C43.

## How Black checked

- Read #820 to #826 on `main` at `a4b8943`: D398 to D407;
  `Engine.TakeTx`, `Node.HandleTxFrom` and `takeTx`; the
  `creditpending.log` replay; `p2p` `noPoolWide`, `creditCheck`,
  `chaseAnchor` and the `maxAsked` paths in `creditask.go`; the S819
  done test and twins, and the D404, D405, S804 and S814 tests.
- Reproduced D402's gap: `S819_BARE=4200 S819_WAIT_S=90 go test
  ./pkg/p2p -run TestS819ALongRunOfBarePoolEntriesIsTaken` fails, with
  the pool-wide types on.
- On `main`, `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`.
- These pass 5 runs under `-race`:
  - the S819 done test and twins (the long ones skip under `-race`);
  - the D404, D405, S804, S806, S810, S814 and S818 tests;
  - the RK and BLUE-098 tests;
  - `TestStep6OrderIndependence*` and
    `TestStep7WholeStepAtEveryFloorAndCeiling`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `poolentry`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way). With one peer: 2.09 s and
  2.27 MB. With three peers: 2.08 s and 2.28 MB.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
