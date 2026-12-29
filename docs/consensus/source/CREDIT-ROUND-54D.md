# Credit-series Round 54, Part D: consensus review and step 6 confirmation (Black)

## Summary

This review covers Credit-series Round 54, step 6's last round. Part D
ran alongside Part C.

- `main` at `e3798b4`, from #712 to #714:
  - Merged: Blue's BLUE-090 (#712, D345) and Black's CREDIT-ROUND-53D
    (#713).
  - **D346 (step 6's list is final).** 28 items done, 2 decided (S6-02
    on Black's R53 D terms, and S6-22). None are open or partly done.
  - **D346 (a page waits for the last pool entry it brought).** When an
    extension reply names as `Last` a pool entry this answer brought but
    not yet taken, the next page waits for it, up to `extTTL`
    (`extWait`). A `Last` the answer didn't bring still stops at once.
  - **D346 (the batch split test).** It waits for background indexing,
    then takes the best of three tries. The bounds are unchanged.
- **Red's full sweep** left nothing in-round. All fixes from R46 to R53
  were re-verified, and only RED-188 stays on the backlog. Blue sat out.
- **Orange's PR #715 (ORANGE-084)** is the low run for step 6's end.
  - C18.2 holds at 2.085 s, and no benchmark is 25% slower.
  - Two proposals are prototyped. P1 notes, instead of sending, the asks
    for a credit entry's Previous while a pool walk is open. P2 works out
    type 90's stated form once per message.
- There's no wire change, so White wasn't called.

**Result: 6 clear, 2 with a condition (C32; C33 if P1 is adopted), 0
blocked. Black confirms step 6. The holds C5, C7, C9 and C12.3 are met
through step 6 and carry into step 7. Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** Stated
  weights still only order asks. The node selects only on the weight it
  computes. No depth limit, no size cap.
- **Step 6 is confirmed.** Black checked:
  - **Every item.** Each of the 30 rows in
    `docs/milestones/source/credit-series-step-6.md` is done, with its
    done test named, or decided:
    - S6-22 by D276, confirmed in R27 D;
    - S6-02 on Black's R53 D terms: its last part, retiring 11, moves to
      step 8 with its done test unchanged.
  - **Order independence (the hard-fork check).**
    `TestStep6OrderIndependence` passes under `-race`: 5 runs on this `main`, and 10 on #712 in R53.
  - **Wire compatibility.** Every step 6 wire change is behind a feature
    both peers state:
    - S6-01, S6-05, S6-06, S6-08 to S6-10, S6-12, S6-13 and S6-15, and
      the batch type 84;
    - White reviewed them in R35, R37, R39 to R41, R43, R44 and R49 to
      R51.
  - **Every condition set during step 6** is met, or carried below.
  - **Red's full sweep** left nothing in-round.
  - One doc nit for Grey: S6-21's status cell still starts "partly:",
    although it ends "Done". Make it "done".
- **The S608 test still fails about 2 times in 100, with no load and no
  `-race`.** Black found why. It's a delay, so it's C32, not a block.
  - It failed once in Black's plain full-suite run. Alone, it failed 1
    in 30 and 2 in 100.
  - Black added a print at the failure. Every failure is in the 1-a-page
    part: two asks were sent, one paging stopped, and 1 of 21 entries was
    held.
  - **The cause.** `brought` is read from `p.extraLast`, which the inbox
    worker sets as it takes each pool entry (`chainAnswer`). The reply
    is handled on the read loop. So when the reply is handled before the
    worker has taken any of the page's entries, `sent` is false, and the
    reply stops the paging as if its `Last` had never been brought.
    D346 waits only when `Last` was brought but not yet held. It doesn't
    cover the case where nothing has been taken yet.
  - **Why it's not a block.** The chase asks again when due (C29), so
    the history is still reached. But a catch-up of many pages on a busy
    node can stall a check at a time, page by page. Grey's backlog row
    for S608 ("cause not yet found") is this.
- **The holds** are standing rules about what the node may forget, prune,
  weigh and charge. Each is met through step 6, and step 7 (node policy)
  touches the same places, so they carry:

  | Hold | What it says | Through step 6 |
  | --- | --- | --- |
  | C5 | Forget a target's layers only when nothing held includes it | Holds. The tally's holders are counted per target, and `PruneSome` (D333) forgets only versions on probation |
  | C7 | Anything pruned can always be fetched again, with its layers | Holds. Missing data is asked, never refused. The layers asks (S6-06) and extension asks (S6-08) refetch it. C33 below keeps P1 from breaking it |
  | C9 | A version's weight counts every pool, and every version is reachable | Holds, with C13.2, C3 and C31 (R53). Every pool of every rival version is weighed and fetched whole |
  | C12.3 | A known item isn't a repeat, and no count cuts off a peer stated heavier before the chase has asked it | Holds. Late answers (D342), answers to this node's own asks, and items noted for a walk are never charged |

- **#715 (ORANGE-084) has no consensus change and no hard-fork risk.**
  Neither proposal changes what is valid, taken or weighed.
  - **P1 can make an entry unreachable unless one path is added. That's
    C33, if Grey adopts it.** A noted ask isn't sent. It's sent later
    only if a pool entry that lists it wants it, or if the walk is held
    up by this node's bounds. If the walk ends without bringing the
    Previous, the noted ask isn't sent. It expires after 4 × `askTTL`
    (2 minutes), and the items waiting on it are dropped. That happens
    when the Previous's pool entry is held but its credit entries were
    pruned (C7). Each time the chase brings the entry back, the same
    walk notes the same ask again. So the history can be refetched
    without end and never taken.
  - **P2 is clear.** It's keyed by the body's address and length, and
    holds the body, so the address isn't reused while the entry is kept.
    Frame bodies are freshly allocated (`readGrowing`, no pool), so two
    messages can't share a key. If bodies are ever pooled or reused,
    compare the bytes too. A stat 250 ms old only orders asks (B1.7).
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.09 s at 8 KiB and 1.97 s at 32 KiB.
  - Fan3 used 2.28 MB at 8 KiB and 1.60 MB at 64 KiB.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` passes. The full suite passes except for the one
    S608 failure above. `-race` on all 17 listed packages passes.
  - The new and related tests pass 5 runs under `-race`, with the
    fuzzers running beside them. That includes the order-independence,
    BLUE-090, C13.2, D346, BLUE-087 and S608 tests.
  - The C20 tests pass 20 runs under `-race`. The order, follower, D304,
    C17 and step 6e/6f tests pass 10.
  - `TestALateHostLeavesASlowPeerForAQuickerOne` and
    `TestANodeWithOnlyBatchPeersFillsItsSlots` pass 20 runs under
    `-race`.
  - Eight fuzzers ran with no failures.
  - On #715: `go vet` and the full suite pass, and the related tests pass 5 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #712 and #713 merged | clear | As reviewed in CREDIT-ROUND-53D |
| 2 | #714, D346: a page waits up to `extTTL` for a brought `Last` not yet taken | clear | Only adds a wait before the same ask C28 allows. A `Last` not brought still stops at once (RED-199). Bounded per peer (`maxExtAsks`), and dropped when the peer leaves |
| 3 | #714, D346: the batch split test measures only itself | clear | Same bounds, measured fairly. Not skipped |
| 4 | #714, D346: step 6's list final | **step 6 confirmed** | Every item done or decided, both whole-step checks met, the sweep clean |
| 5 | #714: S608 still fails about 2 in 100 | **clear with a condition (C32)** | A reply handled before its first item is taken stops the paging. A delay, since the chase comes back, but a real ordering gap |
| 6 | Holds C5, C7, C9, C12.3 | met through step 6, **carried into step 7** | Standing rules that step 7's node policy touches |
| 7 | #715, ORANGE-084 P1: Previous asks noted during a pool walk | clear for consensus, **with C33 if adopted** | A walk that ends without the Previous leaves the ask unsent until it expires. The chase can refetch without end in the pruned case (C7) |
| 8 | #715, ORANGE-084 P2: the stated form once per message | clear | Only ordering hints. Safe while bodies aren't pooled |

## Notes

- **C32: a reply that comes before any of its items is taken waits, as
  one whose `Last` isn't held yet does.** A Black condition for Grey,
  labelled in-round, for step 7's first Part A.
  1. **Paths to cover:**
     - the reply is handled before the worker takes any of the page's
       entries (`extraLast` unset): wait, as D346 does;
     - the reply is handled after some of its entries but not the last
       (`extraLast` names an earlier entry than `Last`): wait;
     - a liar's `Last` it never sends: it still stops, once the wait
       passes, and the chase asks again (RED-199 kept);
     - a repeated anchor still stops at once (RED-200 kept);
     - the wait list full, or the peer gone: stop, as now.
  2. **Test:** `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory`
     passes 300 runs without `-race` and 100 with, with the regular check
     off. Also a test that holds the inbox worker until the reply has
     been handled, so the reply comes first every time. It fails without
     the fix.
- **C33: if P1 is adopted, a noted Previous ask is sent when its walk
  ends without it.** A Black condition for Grey, before P1 merges.
  1. **Paths to cover:**
     - the walk's ask closes, answered in full, without the Previous:
       send each noted ask still waited on, at once;
     - the walk's ask goes stale, or the peer leaves mid-walk: send the
       asks, or let them go with their items, as now;
     - the walk is held up by this node's bounds: sent (built);
     - the walk cut short, and a pool entry wants the Previous: sent
       (built);
     - the Previous's pool entry is held but its credit entries were
       pruned (C7): the walk stops at that held entry and never brings
       it, so it must be asked;
     - an extension answer, which also counts as a walk: the same.
  2. **Test:** a node holds pool entry E but has pruned E's credit
     entries. A peer's walk brings the entries after E, whose first
     credit entry's Previous is in E. The node still takes the whole
     history, with no new push, within one `askTTL`.
- **Backlog:** as listed in `docs/backlog/source.md`, plus Orange's
  three ORANGE-084 rows. RED-188 stays.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs the
  head-root test from CREDIT-ROUND-27D before Part D.
- **Step 8:** retiring 11 (S6-02's last part), with its done test, the
  test inventory, and Black and White in that Part D. 14 and 19 wait on
  W-51.
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28, C29, C30 and C31: met.
  - C5, C7, C9 and C12.3: hold, carried into step 7.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths.
  - C32: new, step 7's first Part A.
  - C33: new, only if P1 is adopted.

  All still hold.

## How Black checked

- Read #714 on `main` at `e3798b4`:
  - D346;
  - the `extension.go` changes (`extWait`, `pageWaiting`), the `peer.go`
    and `creditask.go` changes, and the `c22_test.go` and `d346_test.go`
    tests;
  - the step 6 list (every row, "Whole step", "Final list", the count),
    the backlog, and White's Source reviews;
  - for C32: `chainAnswer` and `takeCreditItemFree` (where `extraLast` is
    set) and `handleExtensionReply` (where `brought` is read).
- Ran `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory`:
  - alone, 30 and 100 times without `-race`;
  - with a print on failure (asks, served, stopped, held), 150 times.
  The test file was put back as it was.
- Read the holds' first statements: C5 (CREDIT-ROUND-5D), C7
  (CREDIT-ROUND-7D), C9 (CREDIT-ROUND-9D) and C12.3 (CREDIT-ROUND-16D,
  CREDIT-ROUND-44D).
- Read #715 at `66de0fe`:
  - ORANGE-084;
  - P1 in `creditask.go` (`waitAskFor`, `walkNoted`, `poolWalkLocked`,
    `resumeChains`), `credititems.go`, and `expireLocked`;
  - P2 in `statedcache.go`, and `wire.ReadFrameFor` for how bodies are
    allocated.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Also:
  - the new and related tests, 5 times under `-race`;
  - `TestALateHostLeavesASlowPeerForAQuickerOne` and
    `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times, and
    `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times, under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - eight fuzzers, 30 to 60 s each.
- On #715 at `66de0fe`: `go vet ./...` and `go test -count=1 ./...` pass. The ORANGE-084 tests and the late-host, catch-up, W-56 and order-independence tests pass 5 runs under `-race`. A chain of 1,000 at 8 KiB took 2.09 s.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.09 s | 1.97 s | 2.08 s, 2.28 MB | 1.98 s, 1.60 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
