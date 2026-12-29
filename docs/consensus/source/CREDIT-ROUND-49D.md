# Credit-series Round 49, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 49. Part D ran alongside Part C:
first Grey's base, then Blue's fix as it landed.

- `main` at `aaf88e9`, from #696 to #697 (with Blue's #695 merged):
  - Merged: Black's CREDIT-ROUND-48D (#696).
  - **D337 (C24.1).** `doneVersions` keeps a want dated in the future,
    and `versionsLater` keeps a sooner one already set. So a later page
    no longer ends a re-ask kept for a refused retake.
  - **D337 (S6-13, wire change).** A credit or pool entry over one frame
    goes as type 85 parts, between two nodes at `credit-items` 9. They
    are written back to back and joined before dispatch. White is
    reviewing the wire side.
- **Blue's PR #699 (BLUE-087, D338)** fixes RED-197 (type 85 parts were
  uncharged, not paced, taken from unverified peers, and could fill the
  disk to the reserve). Black reviewed it four times while Part C was
  open:
  1. **C26 (Black's early note).** Every way a let-go item comes again:
     an answer stays unanswered so its ask retries; a pushed item notes
     its peer, which is reconnected for its tips once there is room;
     stalled joins are bounded; joins in memory count node-wide.
  2. **First head (`6290a29`): blocked (C27).** The new bounds limited
     item size: a legal item over a range's share (128 MiB) or
     `PartsPushed` (1 GiB) was always let go, and re-sent into the same
     wall. Also, answers counted against the push bound. A sender over
     its entry budget was let go and never re-sent. A slow sender was cut
     on every reconnect. And an inbound pusher might never come back.
  3. **C27 (`91d6d45`).** One over-share slot, answers outside the push
     bounds, back-pressure on the budget, a rate that halves per cut,
     and a redial. One path was still open (C27.1): one liar holding the
     only slot with an endless trickle.
  4. **C27.1 (`8a8681f`).**
     - One over-share slot per address range, read in turns (slices of
       2 s, so none waits past about 20 s).
     - At the reserve, the join whose range holds the most disk is let
       go first, and noted for a resend.

**Result: 5 clear, 1 of them with a condition (C27.2), 0 blocked. C24.1,
C26, C27 and C27.1 are met. Nothing needs the owner.**

- **No consensus change, and no hard-fork risk.** An item's bytes, hash
  and checks are the same whether it comes whole or in parts. Parts are
  transport only. A node at version 8 is sent items whole, as before, and
  a part from it is refused.
- **S6-13 removes a way to make a heavier ledger unsendable.** Before
  it, a legal credit-path item over one frame could not be sent at all.
- **C24.1 is met** on every page (first, middle, last), whether or not
  the pace has room when the timer fires.
- **#699 at `8a8681f` keeps no honest large legal item out for good.**
  Black checked every path:

  | Path | What happens now |
  | --- | --- |
  | An answer to this node's ask, let go for room | Never dispatched, so the ask times out and is asked again |
  | An answer over the push bounds | Outside them: only memory and the disk's reserve apply |
  | A pushed item over the range's share or `PartsPushed` | Takes its range's over-share slot. Then only the disk's reserve bounds it, so no size cap (D117) |
  | Many over-share joins | Read in turns across ranges, so none waits on another's total. Waiting is back-pressure |
  | A sender over its entry budget | Reads pause until the window has room. Never let go, and the pause isn't counted against its rate |
  | A sender below `PartsMinRate` | Cut with no offence. Its next try needs half the rate and twice the grace, up to ten times (about 16 B/s and 8.5 h), so a sender that keeps going finishes |
  | A pushed item let go for room, or cut | The peer is noted. Once there is room and a slot, it's reconnected (outbound) or redialed at its contact (inbound), and catch-up sends the tips again |
  | The disk at its reserve | The join whose range holds the most disk goes first. The one that needs room waits up to 30 s |
  | An unverified peer past memory | Let go, not put on disk. Its whole items are taken as before, and once it's verified, catch-up resends |

- **A path still open (C27.2, next Part A, not blocking).** The disk
  hog is picked by the most disk per range. An attacker with several
  ranges, each holding less than the honest item's partial file, can
  keep the honest join the hog and get it evicted every time. Together
  they hold more than the free disk minus the honest item, and they keep
  trickling at the minimum rate. That lasts as long as the attacker keeps
  sending from about D/S ranges (D the free disk, S the item). It's
  costly, but it has no set end. See C27.2 in the Notes. #699 may merge
  first, since main has RED-197 with no bound at all.
- **Known limits (backlog).**
  - A liar in the same address range as the only honest pusher holds
    that range's slot. The honest item waits for it, as in Round 48's
    same-range note.
  - `js.cuts` is forgotten all at once past 4,096. A liar who makes many
    cuts resets an honest sender's halvings. Forget the oldest, or count
    per range.
- **C18.2 holds, unchanged.** See How Black checked.
- **Tests.** See How Black checked.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #696: CREDIT-ROUND-48D merged; #695 BLUE-086 merged as reviewed | clear | As reviewed in CREDIT-ROUND-48D |
| 2 | #697, D337: a want dated ahead survives `doneVersions`, and a sooner re-ask stands | clear, **C24.1 met** | Every page, with the pace full or not |
| 3 | #697, D337 (S6-13): type 85 parts at `credit-items` 9, joined before dispatch | clear | Transport only. Item bytes and checks unchanged. Old peers get items whole, as before. Lets a legal item over a frame cross. Wire side with White |
| 4 | #699 first head: size-bounded joins | **was blocked** (C27) | Legal items over 128 MiB were always let go, and re-sent into the same wall. Fixed on the same PR |
| 5 | #699 at `8a8681f`, D338 with C26, C27 and C27.1 | **clear with a condition (C27.2)**, **C26, C27, C27.1 met** | Every path in the table ends in a take, a turn or a resend. Paces only. But a multi-range attacker can keep the honest join the disk hog |
| 6 | #699: parts charged as they come; disk only for verified peers; memory bound node-wide | clear | RED-197 closed. No item size refused |

## Notes

- **C27.2: the disk hog can't be chosen so that an honest join is
  always the one to go.** A Black condition for Blue or Grey, labelled
  in-round, for the next Part A.
  1. When the disk is at its reserve, let go the over-share join with the
     lowest average rate first: its bytes over the time it has been
     coming, leaving out its paused time. Break ties by the most disk.
     A long-held trickle then goes first, whatever range it's in. An
     honest sender at full speed goes last.
  2. **Paths to cover:**
     - one liar range holding the most disk;
     - several liar ranges, each smaller than the honest join;
     - a fast liar that fills the disk and then trickles;
     - two honest joins that don't both fit (the faster finishes first,
       and the other is resent);
     - an answer (unchanged).
  3. **Test:** four liar ranges each trickle at the minimum rate,
     together holding the free disk minus half the honest item. An honest
     verified peer pushes an item at full speed. It's taken, with no new
     push.
- **Backlog:**
  - the same-range limit above;
  - `js.cuts` reset all at once;
  - rerank and recategorize without `placeMu` (from Round 48).
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-08, S6-09, S6-10 and S6-21. These carry C3,
    C11 paging and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1, C14 to C25, C25.1, C24.1, C26, C27 and C27.1:
    met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths. C12.3: holds.
  - C27.2: new, next Part A.

  All still hold.

## How Black checked

- Read #697 on `main` at `aaf88e9`:
  - D337;
  - `pkg/p2p/batchask.go` (`doneVersions`, `versionsLater`);
  - `creditpart.go` (`partsPer`, `joinPart`, `keepPart`);
  - `peer.go` (`writeLoop`, `readLoop`, `handshake`);
  - `chase.go` (`partsRoom`);
  - `pkg/wire/creditpart.go` (`Partable`, `SplitCreditItem`,
    `DecodeCreditPart`);
  - the C24.1 and S6-13 tests.
- Read #699 at each head (`6290a29`, `91d6d45`, `8a8681f`):
  - D338;
  - `creditpart.go` (`takeJoin`, `endJoin`, `letPartGo`,
    `recheckParts`, `readBy`, `diskHog`, `waitTurn`, the cuts);
  - `pkg/tracking` (`Budget`, `Spend`, `Within`, the default budgets);
  - the BLUE-087 tests;
  - RED-197.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests (with C24.1, S6-13, the credit-part tests
    and BLUE-086), 5 times under `-race`;
  - `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times under `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - `FuzzCreditPart`, `FuzzBatch`, `FuzzWeightedBatchReply`,
    `FuzzDiscovery5Reply` and `FuzzSection5`, for 60 s each, and
    `FuzzBatchReply`, for 30 s.

  All pass.
- On #699 at `8a8681f` (it already holds `main`): `go vet ./...` and
  `go test -count=1 ./...` pass. `-race` passes on `p2p`, `node`,
  `wire` and `tracking`. The BLUE-087, S6-13, credit-part and C24.1
  tests pass 10 runs under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.07 s | 1.97 s | 2.08 s, 2.18 MB | 1.96 s, 1.54 MB |
  | #699 | 2.08 s | — | — | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #699 | 1.23 s | — |
