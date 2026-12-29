# Credit-series Round 55, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 55, step 7's first round. Part D
ran alongside Part C, with one early read of Blue's fix (Rainbow's
step 6 review).

- `main` at `629271f`, from #715 to #718:
  - Merged: Orange's ORANGE-084 (#715, with P1 and P2) and Black's
    CREDIT-ROUND-54D (#716).
  - **D347 (C32).** A reply whose `Last` isn't yet held, or isn't yet
    seen as brought, keeps its ask open, and the next page waits on
    `extWait`. That's up to `extTTL`, at most `maxExtAsks`.
    - `pageWaiting` asks the next page once `Last` is held and reaches
      the anchor within one page (`chainedFrom`).
    - It runs when any item from the peer is taken, and each second.
    - A `Last` never sent, never held, or not on a chain from the anchor
      stops the paging once the wait passes.
  - **D347 (C33).** A noted Previous ask keeps its walk and section.
    Each second, `flushNoted` sends each noted ask whose walk is no
    longer open while an item still waits on it, and lets the rest go.
  - **D347 (step 7).** Step 7's list is written: 10 items with done
    tests, S7-06 proposed for step 8, and the holds mapped.
- **Red** found RED-203 (the P2 cache had no byte bound) and RED-204
  (limit-0 pagings stopped after one page under C32). Both are in-round.
- **Blue's PR #719 (BLUE-091, D348)** fixes both. Black gave it one early
  read: clear, no rework asked.
- There's no wire change, so White wasn't called.

**Result: 5 clear, 1 with a condition (C33.1), 0 blocked. C32 and C33
are met. Black agrees the step 7 list, with the amendments below.
Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** No depth
  limit, no size cap.
- **C32 is met on every path Black listed.**

  | Path (C32) | What D347 does |
  | --- | --- |
  | The reply before any of the page's entries is taken | Waits, the ask kept open, until `Last` is held and chained from the anchor |
  | The reply after some of its entries, but not the last | The same. Which items were taken as the answer's isn't asked, only the chain |
  | A liar's `Last` it never sends | Stops once the wait passes. The chase asks again (RED-199 kept) |
  | A repeated anchor | Stops at once (RED-200 kept) |
  | The wait list full, or the peer gone | Stops as before. The list is dropped on leave |
  | Limit 0, the regular check's own asks (RED-204, found by Red) | #719: `chainedFrom` checks a page as long as the peer may send (`extLimit`) |

  The S608 test passed 300 runs without `-race` and 100 with. It
  failed about 2 in 100 before. `TestC32AReplyBeforeItsItemsWaitsForThem`
  sends the reply first, and fails without the change.
- **C33 is met on every path Black listed.**

  | Path (C33) | What D347 does |
  | --- | --- |
  | The walk answered in full, without the Previous | `flushNoted` sends it once the walk's ask is no longer open, while an item waits on it |
  | The walk goes stale, or the peer leaves mid-walk | Sent once stale. A peer gone gets nothing, and its noted asks go with it |
  | The walk held up by this node's bounds | Sent (`resumeChains`, as built) |
  | The walk cut short, and a pool entry wants the Previous | Sent (as built) |
  | The pruned case (C7) | The walk stops at the held entry. Its ask closes, and the noted ask is sent instead of expiring |
  | An extension answer | The same, through `poolWalkLocked` |

- **C33.1: yes to Grey's question. Black wants the end-to-end test for
  the pruned case.** The internal test shows `flushNoted` works. But
  whether the noted ask goes out before it would expire depends on when
  the walk's ask stops being "open". A pool walk's ask is keyed by the
  entry it asked for, and lasts until that entry is taken or 4 ×
  `askTTL` passes. Only an end-to-end run shows the whole chain. Under
  Rainbow's rule this is a condition for the next Part A, not rework
  now. P1 can stay on `main` meanwhile: at worst the noted ask goes out
  when the walk's ask expires, which is a delay.
- **#719 is clear.**
  - RED-203: the cache is bounded by 4,096 forms and 16 MiB, never
    keeps an item over 64 KiB, and drops oldest first. It's swept each
    second.
  - RED-204: `extLimit` gives the serving side the same page as before,
    and the waiting side the same length.
- **The step 7 list: agreed, with these amendments for Grey.** Each one
  keeps a setting from making a heavier history unacceptable or
  unreachable:

  | Item | Amendment to the done test |
  | --- | --- |
  | S7-01 | "Takes nothing of another batch's pools" must leave room for C13.2 and C31. A batch-level follower still weighs and fetches every pool of a rival version of its batch's number, and of later numbers (Q8 with B1.2). Test: it still selects the heavier version of its batch when the weight is only in a pool it doesn't follow, or in a later batch |
  | S7-02 | A batch from an outside source is never preferred to a heavier one from peers. Test: the registry or issuer site serves a lighter rival, and the node still selects the heavier one from peers |
  | S7-03 | At the floor, a version dropped over the setting and later stated heavier is still taken again (C12.1, C24). Name the floor, at least 2, so a rival can always be held beside the selected version |
  | S7-04 | A pending entry dropped over a bound and sent again isn't charged as a repeat (C12.3). Dropping never ends a chase (C29) |
  | S7-05 | At `p2p.top_k`'s floor, a heavier rival history is still kept and selected (the `Prune` keep rules, C9.3) |
  | S7-06 | Agreed for step 8, on the same terms as S6-02: done test unchanged, Black in that Part D |
  | S7-09 | A registry offline, or lying, changes nothing a node gets from peers. Its batches are checked as a peer's, and charged like a peer's data where they're bad |
  | Whole step | Add to G17.4's test: with every step 7 setting at its floor and at its ceiling, a connected peer's heavier history is still fetched by the chase (C29) and selected. Neither end may stop it |

  The holds map is right. Add C12.1 to S7-03.
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.09 s at 8 KiB and 1.97 s at 32 KiB.
  - Fan3 used 2.28 MB at 8 KiB, and 1.59 MB at 64 KiB, down from 1.60 MB
    with P1.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.28 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, and `-race` on all 17
    listed packages passes.
  - The new and related tests pass 5 runs under `-race`, with the
    fuzzers running beside them. That includes the C32, C33, D346, D347
    and ORANGE-084 tests.
  - The C20 tests pass 20 runs under `-race`. The order, follower, D304,
    C17 and step 6e/6f tests pass 10.
  - `TestALateHostLeavesASlowPeerForAQuickerOne` and
    `TestANodeWithOnlyBatchPeersFillsItsSlots` pass 20 runs under
    `-race`.
  - Eight fuzzers ran with no failures.
  - On #719 at `a11cce0` (it already holds `main`; `fdd5c0b` adds only Blue's handover note): `go vet` and the full suite pass, and `-race` passes on `p2p` and `node`. The BLUE-091, C32, C33, D346, C28, C29, ORANGE-084, S608 and order-independence tests pass 10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #715 and #716 merged | clear | As reviewed in CREDIT-ROUND-54D (P2 clear; P1 with C33, now built) |
| 2 | #718, D347: C32, a page waits for its items however they come | clear, **C32 met** | Only a wait before an ask C28 allows. Every path listed ends in a page or a stop the chase comes back from |
| 3 | #718, D347: C33, `flushNoted` | **clear with a condition (C33.1)**, **C33 met** | Every path built. The end-to-end pruned case is still to be shown |
| 4 | #718, D347: the step 7 list | **agreed, with amendments** | See the table above |
| 5 | #719 at `a11cce0`, BLUE-091, D348: RED-203 and RED-204 | clear | A bounded cache of ordering hints, and a page length that matches what the peer may send |
| 6 | Holds C5, C7, C9, C12.3 | hold | Mapped to step 7's items. C12.1 added to S7-03 |

## Notes

- **C33.1: an end-to-end test of the pruned case.** A Black condition
  for Grey, labelled in-round, for the next Part A.
  1. **Paths to cover:**
     - the walk's ask answered (the entry asked for taken) while older
       pages are still coming: the noted ask isn't sent early, and is
       sent after the walk if still waited on;
     - the walk's ask left open until it expires: the noted ask goes out
       then, before its own expiry drops what waits on it;
     - an extension paging, which closes at its reply.
  2. **Test:** a node holds pool entry E but has pruned E's credit
     entries. A peer's walk brings the entries after E, whose first
     credit entry's Previous is in E. The node takes the whole history,
     with no new push and the regular check off, before 4 × `askTTL`.
- **Backlog (from the early read):** a stated form kept twice at the
  same instant can drop early, which only costs a recompute.
  `pageWaiting` runs on each item taken while a page waits. That's
  bounded (up to `maxExtAsks` × 64 lookups), but worth an Orange look.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs the
  head-root test from CREDIT-ROUND-27D before Part D.
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28 to C33: met.
  - C5, C7, C9 and C12.3: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths.
  - C33.1: new, next Part A.

  All still hold.

## How Black checked

- Read #718 on `main` at `629271f`:
  - D347;
  - `extension.go` (`handleExtensionReply`, `pageWaiting`,
    `chainedFrom`, `closeExtAsk`), `creditask.go` (`flushNoted`,
    `notedAsk`, `resumeAll`) and `credititems.go`;
  - the C32, C33 and D346 tests;
  - `credit-series-step-7.md`, against the design's sections 17 and 18
    as the list names them, and against the holds.
- Read #719 at `a11cce0`: D348, `statedcache.go` (`dropLocked`,
  `sweep`), `extLimit`, and the BLUE-091 tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Also:
  - the new and related tests, 5 times under `-race`;
  - `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory`, 300
    times without `-race` and 100 with;
  - `TestALateHostLeavesASlowPeerForAQuickerOne` and
    `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times, and
    `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times, under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - eight fuzzers, 30 to 60 s each.
- On #719 at `a11cce0`: `go vet ./...`, `go test -count=1 ./...`, `-race` on `p2p` and `node`, the related tests 10 times under `-race`, and `TestALateHostLeavesASlowPeerForAQuickerOne` 20 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.09 s | 1.97 s | 2.09 s, 2.28 MB | 1.99 s, 1.59 MB |
  | #719 | 2.10 s | — | 2.08 s, 2.27 MB | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.28 s |
