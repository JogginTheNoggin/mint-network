# Credit-series Round 52, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 52. Part D ran alongside Part C:
first Grey's base, then Blue's fix as it landed.

- `main` at `e44368c`, from #705 to #708:
  - Merged: Blue's BLUE-088 (#706, D341), White's R51 note (#705) and
    Black's CREDIT-ROUND-51D (#707).
  - **D342 (S6-21, C29).** The regular check (`creditCheck`,
    `pkg/p2p/creditcheck.go`):
    - weighs the held pools of peers that answer weight asks, 64 asks a
      round, in rotation;
    - keeps a chase per (peer, pool) while the peer states more than this
      node computes. The chase asks for an extension when due, then
      doubles its wait up to 64 checks. A page that brings what it names
      resets the wait (`ccProgress`);
    - ends a chase only on catch-up or when the peer goes. At most 4,096
      chases. Past that, a weight reply above this node's own still asks
      for an extension at once.
  - **D342 (RED-199).** A page whose `Last` is not the last pool entry
    it brought stops paging that peer for the pool (`extraLast`). The
    first pool entry of an extension answer must build on the anchor, or
    it's charged as a push.
  - **D342 (near fallback).** A "not heavier" answer from a peer whose
    stated weight is within a sixteenth of this node's own, and not equal,
    is asked once more per check, with a zero beat (`ccNear`).
  - **D342 (W-56).** An item that its stat would take past one frame goes
    plain (`statedPlain`).
  - **D342 (late answers).** What a slower peer sends under a dropped ask,
    within `askTTL`, is a late answer (`peer.late`, `lateAnswer`), not a
    push. It's never charged or passed on. At most 64 items an ask.
- **Red** found RED-200 (in-round) and RED-201 (backlog).
  - RED-200: a liar answers "not from" at the tip, then re-sends the
    held tip from the entry before. The paging never ends, and each page
    resets the chase's wait.
  - RED-201: the 4,096-chase table is node-wide, so one peer can fill it.
- **Blue's PR #709 (BLUE-089, D343)** fixes RED-200 and builds C30, which
  Black made from RED-201 early in Part C.
- There's no wire change, so White wasn't called.

**Result: 6 clear, 0 with a condition, 0 blocked. C29 and C30 are met.
Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** Stated
  weights still only order asks. Selection reads only the weight the node
  computes (TE 5.3). No depth limit, no size cap.
- **C29 is met on every path Black listed in CREDIT-ROUND-51D.** No ask's
  failure is final, because the chase asks again when next due:

  | Path (C29) | What happens now |
  | --- | --- |
  | Retries spent (2) | Only that ask stops. The chase asks again when due, at a doubling gap, while the peer states more. `TestC29ARegularCheckOutlastsDroppedReplies` |
  | `Last` not held at the reply (inbox drop, C19 hold-again, order-held) | Only that ask stops. The next due ask starts from this node's leading pool entry, so it picks up once the item settles |
  | RED-199, alternating `Last`s | `extraLast` stops the paging. A first entry off the anchor is a push. Pools and peers go in rotation, so an honest peer's chase still runs. `TestC29ALiarAlternatingLastsDoesNotBlockAnHonestPeer` |
  | RED-200, a held tip re-sent from the entry before (found this round) | #709: the paging ends at a repeated anchor, and only new entries reset the wait |
  | A step back meets a pool entry not held, or the root | Only that ask stops. Next due |
  | A liar states a heavier weight | Paced asks per (peer, pool), doubling. Never blocks another peer's chase. #709 bounds its share of the table |
  | Top K tips not delivered | Only that ask stops. Next due |
  | Whole-history weight (CREDIT-ROUND-50D note) | A rival heavier through earlier layers is reached through the step back from this node's leading entry. A close figure gets the near fallback. Unfollowed pools are C3 and C13.2, next round |

- **RED-201 was a delay, not a loss, so it doesn't break C29 or C12.1.**
  A full table still asks for the extension at once, and the rotation
  comes back round. But a liar could stretch that delay four ways. Black
  made it C30, in-round, with every path listed. #709 covers them:

  | Path (C30) | What #709 does |
  | --- | --- |
  | One peer or range fills the 4,096 chases | At most 512 a range (`ccRangeShare` 8). With the table full, a new chase takes the place of the chase due last in the range holding the most, if that range holds more than the new range would (`ccEvictLocked`) |
  | Many due chases from one peer crowd out the 64 asks | `ccDue` takes due chases one peer at a time, oldest first, from a start that moves each round |
  | Pages of held entries reset the wait | `ccProgress` runs only when the page brought something new (`extAsk.fresh`) |
  | Extra tips list a pool more than once in the rotation | Can't happen today: `creditpool.Series.Tips()` returns one tip per pool, and a pool id routes to one held version. #709's `seen` check is a guard if that changes |

  Not a condition (backlog): many peers from many ranges can still dilute
  the rotation. That's bounded by the node's connections, and each honest
  peer still gets its turn. A later fix could rotate by range.
- **The anchors check is safe for honest peers.** An honest paging moves
  on from a further entry each time, held or new, so a heavier history is
  still reached in one paging. If an honest peer switches history
  mid-paging and repeats an anchor, only that paging stops, and the chase
  starts again from fresh anchors when due.
- **Late answers fix the near-miss.** `TestALateHostLeavesASlowPeerForAQuickerOne`
  passed 20 of 20 under `-race`, on `main` and on #709. A late answer is
  only not passed on or charged. When it's new, it's still taken as
  requested data, so nothing a node needs is refused.
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.09 s at 8 KiB and 1.97 s at 32 KiB, and
    2.10 s on #709.
  - Fan3 used 2.27 MB at 8 KiB and 1.60 MB at 64 KiB (2.27 MB on #709).
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.28 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, and `-race` on all 17
    listed packages passes.
  - The C20 tests pass 20 runs under `-race`. The order, follower, D304,
    C17 and step 6e/6f tests pass 10.
  - The new and related tests ran 5 times under `-race` while the fuzzers
    ran beside them. Two BLUE-087 tests failed once each:
    `TestBlue087AtTheReserveTheRangeHoldingMostDiskGoesFirst` (timed out
    waiting for the honest item) and
    `TestBlue087AHalfRateSenderFinishesOnItsNextTry`. Alone, all BLUE-087
    tests pass 20 runs under `-race` on `main` and on #709. They're
    timing tests under load, about slots for large items, not what is
    valid or heavier. Backlog for Grey: make them robust to load, don't
    skip them.
  - Eight fuzzers ran with no failures.
  - On #709 at `e0c08d8` (it already holds `main`): `go vet` and the full
    suite pass, and `-race` passes on `p2p` and `node`. The BLUE-089,
    C29, D342, W-56, BLUE-088, C28 and extension tests pass 10 runs
    under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #705, #706, #707 merged | clear | As reviewed in CREDIT-ROUND-51D and White's R51 note |
| 2 | #708, D342: the regular check and chases (S6-21) | clear, **C29 met** | Every failure stops only one ask. A chase ends only on catch-up or when the peer goes. Paced and doubling, never final |
| 3 | #708, D342: RED-199 (`extraLast`, first entry on the anchor) | clear | Stops a paging, never the chase. A heavier history is still reached when next due |
| 4 | #708, D342: near fallback, W-56, late answers | clear | The near fallback only adds asks. W-56 only drops a hint. A late answer is still taken when new, and fixes the byte near-miss |
| 5 | #708: RED-201, the node-wide chase table | was C30 | A delay a liar could stretch, not a loss. Made in-round |
| 6 | #709 at `e0c08d8`, BLUE-089, D343: anchors once a paging, only new entries as progress, share per range, due in turn, each pool once | clear, **C30 met**, RED-200 fixed | Every C30 path covered. Honest pagings aren't stopped, and a stopped paging comes back when due |

## Notes

- **Backlog:**
  - many ranges diluting the rotation (rotate by range);
  - the two BLUE-087 timing tests under load (fix, don't skip).
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs the
  head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come (R53):** S6-21's rest (C3, C12.1's dropped
  version stated heavier, C13.2) and S6-02's rest. The whole-step
  order-independence test is still required before Black confirms
  step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1, C14 to C25, C25.1, C24.1, C26, C27, C27.1,
    C27.2, C28, C29 and C30: met.
  - C3 and C13.2: next round.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths. C12.3: holds.

  All still hold.

## How Black checked

- Read #708 on `main` at `e44368c`:
  - D342;
  - `pkg/p2p/creditcheck.go` (`creditCheck`, `ccStated`, `ccProgress`,
    `ccNear`), the `extension.go` changes (`extraLast`, `chainAnswer`),
    the late answer (`peer.late`, `lateAnswer`, `takeOthersWaiting`) and
    W-56 in `writeLoop`;
  - the C29, D342 and W-56 tests;
  - RED-200 and RED-201.
- Read #709 at `e0c08d8`: D343, the `extension.go` changes (`anchors`,
  `fresh`, `extFresh`), `creditcheck.go` (`ccRangeShare`,
  `ccEvictLocked`, `ccDropLocked`, `ccDue`, the rotation), the BLUE-089
  tests, and `creditpool.Series.Tips()`.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Also:
  - the new and related tests, 5 times under `-race`;
  - the BLUE-087 tests, 20 times under `-race` alone;
  - `TestALateHostLeavesASlowPeerForAQuickerOne`, 20 times under
    `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times, and
    `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times, under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - eight fuzzers, 30 to 60 s each.
- On #709 at `e0c08d8`: `go vet ./...`, `go test -count=1 ./...`,
  `-race` on `p2p` and `node`, the related tests 10 times under `-race`,
  `TestALateHostLeavesASlowPeerForAQuickerOne` and the BLUE-087 tests
  20 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.09 s | 1.97 s | 2.10 s, 2.27 MB | 1.98 s, 1.60 MB |
  | #709 | 2.10 s | — | 2.08 s, 2.27 MB | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.28 s |
