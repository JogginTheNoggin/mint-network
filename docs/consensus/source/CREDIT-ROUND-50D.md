# Credit-series Round 50, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 50 as it stands for Part D:

- `main` at `82c469a`, from #700 to #701 (with Blue's #699 merged):
  - Merged: Black's CREDIT-ROUND-49D (#700).
  - **D339 (C27.2).** At the disk's reserve, the join on disk with the
    lowest average rate goes first (`slowest`, `joinRate`). The rate is
    its bytes over the time since its first part, less this node's own
    pauses. Ties go to the one holding the most disk.
  - **D339 (W-53, W-54).**
    - An item too large for a frame is left out for a peer below
      `credit-items` 9, instead of closing the link.
    - Parts are charged with `Tracker.Charge`, which never flags.
  - **D339 (settings).** `p2p.parts_pushed_mib`, `p2p.parts_memory_mib`
    and `p2p.parts_min_rate_kib` go in node.json, each with a floor and
    a ceiling.
  - **D339 (S6-08, wire change).** Extension asks, between nodes at
    `credit-items` 10:
    - the ask, type 86, carries variant, pool, anchor, limit and the
      weight to beat;
    - the answer is chain answers, then the reply, type 87 (status,
      more, pool, anchor, last, stated weight);
    - a page holds at most 64 pool entries, 4,096 items and 4 MiB;
    - `Host.Extend` pages forward, and steps back on "heavier, not from
      this entry".

    No node asks on its own yet (S6-09). White is reviewing the wire
    side.
- Red found nothing, so there's no Blue fix. Red left three backlog
  notes for when S6-09 makes these asks automatic.

**Result: 4 clear, 1 of them with a condition (C28), 0 blocked. C27.2
is met. Nothing needs the owner.**

- **No consensus change, and no hard-fork risk.**
  - Selection is unchanged: it switches only on strictly more weight
    after the fork, with ties broken by the lower hash among rivals
    (pkg/poolhist).
  - An extension's items are taken as chain answers, and a stated weight
    decides only whether a peer sends. So "strictly heavier than the
    weight to beat" matches selection: a tie wouldn't switch anyway.
  - No depth limit: paging and step-back go on to the pool root.
- **C27.2 is met for the paths it names.**
  - A trickling liar, from any number of ranges, goes before an item sent
    at the link's speed, whatever disk each holds.
  - A fast liar that fills the disk and then trickles falls behind as its
    average drops.
  - Of two honest items that don't both fit, the faster finishes, and
    the other is resent on reconnect.
  - Answers are unchanged.
- **A remaining delay (backlog, not a condition).** The rate is a
  lifetime average. A liar who bursts (say 100 GB at 1 GB/s) and then
  trickles keeps an average above a slow honest link (20 KiB/s) for weeks.
  While the disk is at the reserve, that honest join goes first. It's
  bounded, and costs the liar a fresh burst for each cycle, but it's
  long. A recent-window rate (the last minute, less pauses) would take
  away a burst's lasting edge.
- **S6-08 skips a pool entry whose credit entries don't fit a page
  (C28).** In `handleExtensionAsk`, for variants 1 and 2, the credit
  entries of a pool entry go before it. If they hit the item cap (4,095)
  or the byte cap (4 MiB) on the first pool entry of a page, the pool
  entry itself isn't added (`ok && add(...)` short-circuits). Yet
  `rep.Last` is set to its hash and `More` to true. The asker then asks
  from `rep.Last`, a pool entry it doesn't hold, and the peer serves what
  follows. The skipped pool entry never comes by extension, and the
  asker's chain has a gap. A single credit entry over 4 MiB (sendable
  since S6-13) is enough to trigger it. That's a pool history that can't
  come by its own request (D117, G3), whatever other path might bring
  it. It needs a fix before S6-09 makes these asks automatic. See C28.
- **A design note for S6-09 (not a condition).** The peer compares its
  whole history's weight with the asker's whole history's weight
  (HD 5.1). The two nodes may hold different layers on their shared
  prefix. So a peer whose part after the fork is heavier can still answer
  "nothing heavier" when the asker holds more prefix layers. That's the
  design's rule, and only a delay, since pushes and layers still spread.
  But S6-09's policy should fall back (to the hash chain request, or a
  versions-style ask) when a peer's stated weight is near the asker's,
  rather than end there.
- **Red's backlog notes** (the 87 reply dropped by `sendLater`, one
  entry per step back, late weight decoding) are paths S6-09 must cover:
  - a dropped reply must leave the ask to time out and be asked again;
  - the step back may be paced (1, 2, 4…, then narrowing), but never
    capped;
  - an ask that never gets its reply is asked again.
- **C18.2 holds, unchanged.** See How Black checked.
- **Tests.** See How Black checked.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #700: CREDIT-ROUND-49D merged; #699 BLUE-087 merged as reviewed | clear | As reviewed in CREDIT-ROUND-49D |
| 2 | #701, D339: slowest join first at the reserve | clear, **C27.2 met** | A trickle from any number of ranges goes first. A burst-then-trickle liar against a slow honest link is a long but bounded delay (backlog) |
| 3 | #701, D339: W-53, W-54, and the parts limits in node.json | clear | Nothing an old peer could take is withheld. No flag for waiting on the budget. Settings have floors and ceilings and never bound an item's size |
| 4 | #701, D339 (S6-08): extension asks, types 86 and 87 at `credit-items` 10 | **clear with a condition (C28)** | No consensus change. Serving on strictly heavier matches selection. Paging and step-back have no depth limit. But a first pool entry whose credit entries pass a page's cap is skipped, and `Last` names it anyway |

## Notes

- **C28: an extension page always carries its first pool entry whole,
  and `Last` names only a pool entry sent.** A Black condition for Grey,
  labelled in-round, for the next Part A.
  1. **Fix:**
     - For the first pool entry of a page, its credit entries (variants
       1 and 2) and the pool entry itself go regardless of the item and
       byte caps, so there's no size cap (D117). Only its layers may stop
       short; those can be asked for (S6-06).
     - `rep.Last` names only a pool entry that was added.
     - On the asker's side, ask from `rep.Last` only once it's held. If
       it's not held after the reply, stop paging from that peer for that
       pool, and leave the next try to the policy.
  2. **Paths to cover:**
     - variant 1 or 2 where the first pool entry's credit entries pass
       the item cap;
     - the same where they pass the byte cap;
     - a single credit entry over 4 MiB;
     - a pool entry over 4 MiB with variant 0 (already goes);
     - a later pool entry on the page that doesn't fit (it waits for the
       next page, as now);
     - variant 2 layers that don't fit (stop short, as now).
  3. **Test:** with test caps, a pool entry whose credit entries pass both
     caps is sent whole as the first of a page. The asker takes it and the
     next page, and ends on the peer's heavier history with no gap.
- **Backlog:**
  - a recent-window rate for `slowest`;
  - the same-range slot limit and the cuts map reset (from Round 49);
  - rerank without `placeMu`;
  - the S6-09 paths above.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-09, S6-10 and S6-21. These carry C3, C11
    paging and C13.2, plus C28 and the S6-09 paths above.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1, C14 to C25, C25.1, C24.1, C26, C27, C27.1 and
    C27.2: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths. C12.3: holds.
  - C28: new, next Part A.

  All still hold.

## How Black checked

- Read #701 on `main` at `82c469a`:
  - D339;
  - `pkg/p2p/creditpart.go` (`slowest`, `joinRate`, `waitTurn`);
  - `extension.go` (`handleExtensionAsk`, `handleExtensionReply`,
    `askExtension`);
  - `pkg/poolhist/branch.go` (`After`) and `poolhist.go` (selection
    and ties);
  - `pkg/creditpool` (`Extension`);
  - `pkg/tracking` (`Charge`) and `pkg/nodepolicy` (the three bounds);
  - the C27.2, W-53, W-54 and S6-08 tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests (with BLUE-087, C27.2, W-53, W-54, S6-08,
    the extension forms, S6-13 and C24.1), 5 times under `-race`;
  - `TestAfter`, `TestCharge`, `TestFromPolicy` and `TestSetLimits`, 5
    times under `-race`;
  - `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times under `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - `FuzzExtension`, `FuzzCreditPart`, `FuzzBatch`,
    `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and `FuzzSection5`,
    for 60 s each, and `FuzzBatchReply`, for 30 s.

  All pass.
- C28 is from reading `handleExtensionAsk`'s `add` and its first-entry
  branch. No throwaway test was run.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.08 s, 2.18 MB | 1.97 s, 1.54 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.27 s |
