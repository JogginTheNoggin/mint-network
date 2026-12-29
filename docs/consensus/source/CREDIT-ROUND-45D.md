# Credit-series Round 45, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 45 as it stands for Part D:

- `main` at `7dc21b8`, from #684 to #686:
  - Merged: White's Round 44 review (#684) and Black's CREDIT-ROUND-44D
    (#685).
  - **D330 (C12.1).** When a versions reply states a release heavier
    than this node's heaviest held version of that batch, and a Prune
    dropped that version, the node forgets the drop (`Holder.Undrop`).
    It takes the release through `AddRelease`, then asks the peer for
    its batch layers (`wantBatchLayers`).
    - The retake is paced at 64 versions per peer per `askTTL` window
      (`retakeRoom`).
    - `IndexPoolAt` now works out pool ids outside the `Holder` lock
      (Black's R44 note).
  - **The retirement plan** now includes Black's two R44 notes and
    White's W-52.
- Red found nothing, so there's no Blue fix. There's no wire change, so
  White wasn't called.

**Result: 4 clear, 0 blocked. C12.1 is built and correct, but it isn't
met yet, because no running node can reach it. It stays open, narrowed
to one missing trigger. Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.**
- **The D330 retake is correct where it runs.**
  - The stated weight is compared with this node's own weight of its
    heaviest held version of that batch number, from that batch on
    (`HeaviestAt`). That's the same measure the peer states.
  - Only a `Dropped` version is undropped. It's then taken through
    `AddRelease` and every release check, as the marked answer it is,
    so it isn't a repeat (C12.3, C15.3).
  - Selection still reads no stated weight. If the version isn't
    heavier by what the node holds, a later Prune drops it again. A
    lying peer costs one release check and one paced layers ask.
  - The pace is per window, so a later window takes the next. It isn't
    a cap that ends anything. If the release then waits on a previous
    batch, the drop stays forgotten, so a later send takes it. That
    only delays.
  - `TestADroppedVersionStatedHeavierIsTakenAgain` shows the node
    ending on B, where without the retake it stays on A.
- **But no running node can reach it (Red's note, confirmed).**
  - `askBatch` has no production caller. The only call is the paging
    in `handleBatchReply`, which itself needs a first ask. The C12 test
    starts its versions ask through `export_test.go` (`AskBatch`).
  - So in a running node, no versions ask goes out, no stated weight
    arrives, and the retake never runs.
  - A version a Prune dropped, sent again by a peer that holds it as
    the heavier one, is still answered `Dropped` (`node.TakeRival`).
    So it's still not taken until it leaves the `RememberDropped`
    window.
  - So C12's disagreement is still possible in a running node: one node
    stays on a lighter version while its peers select the heavier one.
    It isn't new; it's been open since Round 12. But C12.1 can't be
    called met until a running node gets there.
- **C12.1 stays open, narrowed to the trigger (C12.1b).** The retake
  and its pace are done. What's left is that a running node starts a
  versions ask when the case arises. See the Notes.
- **`IndexPoolAt`** now finds candidates under the lock, works out ids
  outside it, and indexes only a version still held. That's the same
  result with less time under the lock.
- **The retirement plan** now has peers below the floor refused at the
  hello, with a reason and no bad mark. Its done test also adopts a
  heavier rival using the credit path only, with C18.2 met. Black's
  notes are taken in.
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.08 s at 8 KiB and 1.97 s at 32 KiB.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for:
    - the new C12.1 test;
    - the S6-11, type 84, batch-slot and catch-up tests;
    - the C22, W-49 and BLUE-080 to BLUE-083 tests;
    - the discovery, scope-list and order tests;
    - the layers-ask and batch-ask tests.

    The run is now reported per package, with failure lines kept.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzBatch`, `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and
    `FuzzSection5` ran 60 s each, and `FuzzBatchReply` 30 s, with no
    failures.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #684, #685: White's Round 44 review and CREDIT-ROUND-44D merged | clear | As reviewed in CREDIT-ROUND-44D |
| 2 | #686, D330: a dropped version stated heavier in a versions reply is undropped, taken through `AddRelease`, and its batch layers asked; paced 64 per peer per window | clear; **C12.1 not met yet (C12.1b)** | Correct where it runs: own weight compared, every check applied, selection reads no stated weight, a pace not a cap. But no running node starts a versions ask, so it can't run outside the test, and a dropped heavier version is still answered `Dropped` |
| 3 | #686: `IndexPoolAt` works out pool ids outside the `Holder` lock, and indexes only a version still held | clear | Same result. Black's R44 note |
| 4 | #686: the plan to retire types 11 and 14 updated with Black's two notes and W-52 | clear | Notes taken in as asked |

## Notes

- **C12.1b: a running node asks for versions when C12's case arises.**
  A Black condition for Grey, labelled in-round, for the next Part A.
  It must land before Black confirms step 6.
  1. **The trigger.** When a release from a peer is answered `Dropped`
     (`node.TakeRival`), ask that peer for the versions of that batch
     number (kind 3), paced by the ask pace (W-43) and at most one ask
     open per peer and batch number. Peers send their releases on
     connect and push new ones, so a peer that holds a dropped version
     as the heavier one will send it. The reply's stated weight then
     decides the retake (D330).
  2. **Optional, the same rule for layers:** a batch layer from a peer
     on a `Dropped` version may start the same ask. That's the other
     sign that a peer weighs a version this node dropped.
  3. **No cap that ends it, and no depth limit.** A later send of the
     same version can start a new ask once the earlier one is answered
     or stale.
  4. **Test, with no `export_test.go` call to start the ask:** a node
     holds A and drops B in a Prune. A peer holding B with layers
     (heavier) connects, or pushes B again. The node ends on B. Without
     the trigger, it stays on A.
  5. **D329's asking side is reached by the same trigger.** Red's note
     that the stated weights can't be reached by a running node closes
     with it.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-02 (the rest), S6-08, S6-09, S6-10 and S6-21. These carry C3,
    C11 paging, C12.1b, C12.3 and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C22: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: the retake is built (D330). C12.1b, the trigger, is next
    Part A.
  - C12.3: holds on the retake path.

  All still hold.

## How Black checked

- Read #686 on `main` at `7dc21b8`:
  - D330 and the plan's changes;
  - `pkg/p2p/batchask.go` (`handleBatchReply`, `retakeRoom`,
    `askBatch`, `askBatchPage`), `layersask.go` (`wantBatchLayers`),
    `release.go` (`takeRivalOne`) and `peer.go`;
  - `pkg/seriesver` (`Undrop`, `HeaviestAt`, `IndexPoolAt`, `Dropped`,
    `remember`);
  - `pkg/node/versions.go` (`TakeRival`);
  - `pkg/p2p/c12_test.go` and `export_test.go` (`AskBatch`).
- Searched every caller of `askBatch`, `askBatchPage` and
  `wire.BatchVersions` outside tests. The only caller is the paging in
  `handleBatchReply`.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 10 times under `-race`;
  - `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzBatch`, `FuzzWeightedBatchReply`, `FuzzDiscovery5Reply` and
    `FuzzSection5`, for 60 s each, and `FuzzBatchReply`, for 30 s.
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
  | `main` | 1.23 s | 2.26 s |
