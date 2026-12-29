# Credit-series Round 51, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 51. Part D ran alongside Part C:
first Grey's base, then Blue's fix as it landed.

- `main` at `7820535`, from #703 to #704:
  - Merged: Black's CREDIT-ROUND-50D (#703).
  - **D340 (C28).** A page's first pool entry and its credit entries
    always go, whatever the caps. `Last` names only a pool entry that
    was sent, and the asker pages on only from a `Last` it holds.
  - **D340 (W-55).** An unknown extension variant is answered "not
    held", with no offence.
  - **D340 (S6-09, wire change).** Weight and top K asks, types 88 and
    89, between nodes at `credit-items` 11:
    - `p2p.top_k` is off by default;
    - `Host.Weigh` chases a heavier stated weight by extension, and fetches
      listed tips stated heavier;
    - an unanswered extension ask is asked again twice at most;
    - a step back goes twice as far each time, never capped.
  - **D340 (S6-10, wire change).** Stated entry weights ride on credit
    items as type 90 (`entry-weights` 2). They have cheap checks, are
    kept only as hints, and are never counted.
  - White is reviewing the wire changes.
- **Blue's PR #706 (BLUE-088, D341)** fixes RED-198 (type 90 stats cost
  CPU before any gate). Stats are kept only once the item passes its own
  gate, from a verified peer, for a pool held, and they're evicted oldest
  first in O(1). Black reviewed it twice:
  1. **First head (`1e5942c`).**
     `TestALateHostLeavesASlowPeerForAQuickerOne` failed under `-race` in
     9 or 10 of 20 runs, against 0 or 1 on `main`. Black sent that to
     Blue.
  2. **Rework (`9612be1`).** The cause was a pool-held lookup taking the
     holder's lock on every read loop. The stat now goes with its item to
     the inbox, and is kept once the item is taken. That test now passes
     20 of 20 under `-race`.

**Result: 5 clear, 1 of them with a condition (C29, due with S6-21), 0
blocked. C28 is met. Nothing needs the owner.**

- **No consensus change, and no hard-fork risk.**
  - Selection is unchanged.
  - Weight replies, top K tips and stated entry weights are hints. None
    is part of any hash, decides a verdict, or is added to a weight
    (B1.7).
  - What a weight reply or tip brings is taken and weighed like any other
    item.
- **S6-09 is node policy within the design (HD 5.10, 5.11, HD 6, HD 8).**
  - The weight check, top K and chasing a stated weight are all in the
    design docs as optional requests and node policy.
  - A contradictory tip list is ignored, with no offence. A tip stated
    heavier than its entries weigh here is counted, never punished.
- **Top K can't make a heavier ledger unacceptable.**
  - It only adds fetches, in the order listed, and never touches
    selection.
  - The peer's selected history, which no top K lists, still comes by
    extension or step back.
  - A tip stated lighter than this node's weight isn't fetched by this
    path, but it's still reachable by every other path (pushes,
    catch-up, extensions, walks).
- **The retry limit: "an unanswered extension ask is retried twice at
  most".**
  - Today it loses nothing. No production code calls `Weigh` or `Extend`
    (S6-21 will), so no history depends on these asks yet, and pushes,
    catch-up and walks are unchanged.
  - But the doc leaves the rest "to the next check", and no next check
    exists yet. So the limit is only a pace if S6-21's regular check
    comes back. The same holds for paging that stops at a `Last` not yet
    held, and for RED-199.

  See C29.
- **C28 is met.**
  - The first pool entry goes whole, whatever the caps (item cap, byte
    cap, or one credit entry over 4 MiB).
  - `Last` is only ever a sent pool entry.
  - The asker never builds on a gap.
- **#706 is clear at `9612be1`.**
  - Stats are policy only.
  - The item's path is unchanged.
  - Nothing in the read loop does stat work past the unwrap.
- **C18.2 holds.**
  - Catch-up is unchanged at about 2.09 s.
  - S6-10 adds about 15 bytes an item: fan3 went from 2.18 to 2.27 MB
    at 8 KiB, and from 1.54 to 1.60 MB at 64 KiB.
- **Tests.** See How Black checked.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #703: CREDIT-ROUND-50D merged | clear | As reviewed in CREDIT-ROUND-50D |
| 2 | #704, D340: C28 and W-55 | clear, **C28 met** | No gap, whatever the caps. A version mismatch costs no offence |
| 3 | #704, D340 (S6-09): weight and top K asks (88/89), the retry limit, the doubling step back | **clear with a condition (C29, due with S6-21)** | Node policy in the design. Top K only orders fetches. Nothing stated is counted. The step back is never capped. The retry limit and stop-on-unheld-`Last` are paces only if the regular check comes back, which S6-21 must build |
| 4 | #704, D340 (S6-10): stated entry weights (type 90) | clear | Hints only, never hashed or counted. Checks drop a stat, never an item |
| 5 | #706 at `9612be1`, BLUE-088, D341: stats kept past the item's gate, oldest first in O(1) | clear | RED-198 closed. The race-only regression of the first head is gone (0 in 20) |

## Notes

- **C29: when S6-21 makes the node call `Weigh` and `Extend` on its
  own, nothing these asks stop may end for good.** A Black condition for
  Grey, due with S6-21. It must be met before that step's Part D.
  1. **Paths to cover:**
     - **retries spent** (2 retries): the regular check asks again, at a
       paced, growing gap, while any peer states a heavier weight. It's
       never forgotten for good;
     - **`Last` not held at the reply**, because an inbox drop, a C19
       hold-again or an order-held item made it late: retry from the
       same anchor once the item settles, or at the next check. Don't
       stop for good;
     - **RED-199**, a peer alternating held `Last`s so paging never
       ends: the asker must not page one peer without end while others
       wait. Rotate peers, or rest a peer whose pages bring no new pool
       entry for a while. Never cap the history's depth: a page that
       brings new entries resets it;
     - **a step back that meets a pool entry not held**, or the root:
       next check;
     - **a heavier stated weight from a liar**: it costs only paced asks,
       and never blocks asking other peers;
     - **top K tips not delivered**: next check;
     - **the whole-history weight note** from CREDIT-ROUND-50D (prefix
       layer differences), with S6-21's per-level chase.
  2. **Test:** a peer that drops every extension reply three times, then
     answers. With the regular check on, the node still ends on the
     peer's heavier history, with no new push. Also, a liar alternating
     `Last`s doesn't keep the node from taking an honest peer's heavier
     history.
- **Backlog:**
  - `TestALateHostLeavesASlowPeerForAQuickerOne` fails about 1 in 20
    under `-race` on `main`. That's a near-miss on its 2 MB bound. Blue
    traced it to a slow peer's late answers, to asks handed to a quicker
    peer, being passed on as pushes (C18.1). Grey: look at whether late
    answers to a handed-over ask should count as answers. Fix, don't
    loosen.
  - Also a recent-window rate for `slowest`, the same-range slot limit,
    the cuts map reset, and rerank without `placeMu`.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest) and S6-21. These carry C3, C11 paging and C13.2,
    plus C29.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1, C14 to C25, C25.1, C24.1, C26, C27, C27.1,
    C27.2 and C28: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths. C12.3: holds.
  - C29: new, due with S6-21.

  All still hold.

## How Black checked

- Read #704 on `main` at `7820535`:
  - D340;
  - `pkg/p2p/extension.go` (`handleExtensionAsk`,
    `handleExtensionReply`, `retryExtAsks`) and `weightask.go`;
  - `peer.go` (`dispatch`, `handle`, `writeLoop`) and `inbox.go`
    (one worker, in order);
  - `pkg/poolhist` (`TopK`, selection and ties);
  - the C28, S6-09 and S6-10 tests.
- Read #706 at `1e5942c` and `9612be1`: D341, the `peer.go` and
  `weightask.go` changes, the BLUE-088 tests, and RED-198 and RED-199.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests (with C28, S6-09, S6-10, the extension
    and weight forms, BLUE-087, S6-13 and C24.1), 5 times under
    `-race`;
  - `TestALateHostLeavesASlowPeerForAQuickerOne`, 20 times under
    `-race`, three times: 1, 0 and 1 failures in 20;
  - `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times under `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - `FuzzWeightAsk`, `FuzzExtension`, `FuzzCreditPart`, `FuzzBatch`,
    `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and `FuzzSection5`,
    for 60 s each, and `FuzzBatchReply`, for 30 s.

  All pass, apart from the near-miss noted.
- On #706 at `9612be1` (merged with `main`): `go vet ./...` and
  `go test -count=1 ./...` pass, and `-race` passes on `p2p` and `wire`.
  The BLUE-088, S6-10, S6-09 and C28 tests pass 10 runs under `-race`.
  `TestALateHostLeavesASlowPeerForAQuickerOne` passes 20 of 20 under
  `-race`. On the first head (`1e5942c`) it failed 10 and then 9 of 20.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.09 s | 1.97 s | 2.13 s, 2.27 MB | 1.97 s, 1.60 MB |
  | #706 | 2.09 s | — | — | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
