# Credit-series Round 41, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 41 as it stands for Part D:

- `main` at `deadb20`, from #669 to #672:
  - Merged: Blue's BLUE-081 (#669), White's Round 40 review (#670) and
    Black's CREDIT-ROUND-40D (#671).
  - **D322: White's Round 40 notes.** W-46 and W-47 are written into
    the wire doc, and the floor of `p2p.discovery_sections` is now
    8,192 (W-48).
  - **D323 (S6-25, S6-26): following a batch, and batch scopes on the
    wire.**
    - A `follow` rule may name `batches`. The node follows each pool
      of each batch released when it starts.
    - Inside a node a batch is still its pools.
    - In a five-field list (the hello's scope list and direct
      discovery replies), the pools that make up a whole batch of two
      or more go as one batch scope. A batch scope read from a peer is
      taken as that batch's pools known here.
- **Blue's PR #673 (BLUE-082, D324)** fixes RED-192.
  - Batch scopes in a peer list are split from the request's shared
    scope budget, not from a fresh limit for each listed peer.
  - A batch named twice in one list is split once.
  - The peer book looks scopes up in a set.
- White is reviewing compatibility alongside this review, because R39
  and R40 builds read a batch scope in a discovery reply as nothing.

**Result: 5 clear, 1 of them with a condition (C22), 0 blocked.
Nothing needs the owner.**

- **Nothing here changes what is taken, judged or weighed.** Following,
  scope lists, discovery and the peer book choose whom to ask and what
  to send. Every item still goes through the same checks.
- **A batch scope means the same pools on both sides.** It names a
  batch version id, and both nodes work out that version's pools from
  the release they hold (`PoolsOf`). Pool ids are unique per batch
  version (`PoolIDIn`, D314), so there's no room for the two sides to
  read different pools.
- **Batch scopes only widen what a peer is sent.** In a scope list, a
  batch scope gets the stating peer every pool item of the batch, where
  the same pools named one by one got the same items. Releases are
  still not narrowed by any scope (W-45). So no history becomes
  unreachable.
- **Following a batch follows its pools by serial number**
  (`FollowPool`). After a heavier rival version of that batch is
  adopted, the same serials are still followed, so the rival's pools
  are tracked. A batch not released yet at start is followed from the
  next start after it is, with a warning. That's the operator's own
  choice of what to follow, not a limit on any history.
- **Old builds (R39, R40) read a batch scope in a discovery reply as
  nothing.** That changes only whom they list or ask, not what they
  accept. There's no public tag yet. White is reviewing the bytes.
- **The gap: a large batch costs work in proportion to its pool count
  (C22).**
  - Splitting a peer's batch scope, and joining this node's own pools
    into batch scopes, both work out every pool id of the batch version
    first (`PoolsOf`). Only then does the budget cut the list.
  - A series may allow large batches, because `MaxPools` is a series
    parameter. RED-166 (D264) set the rule that one call's work is
    bounded whatever a release's pool count.
  - Black's test: a listed peer naming one batch scope of a batch of
    2,097,152 pools, with no budget left, cost about 2.9 s and 1.9 GiB
    each. Eight listed peers took 23 s and allocated 15 GiB to keep 8
    scopes. BLUE-082's split-once rule helps only when one list names
    the same batch twice.
  - This is a liveness and resource cost, not a hard fork. Nodes with
    the same information still agree. But a node held on such a reply
    is slower to reach a heavier history, so it should be fixed in the
    next Part A. See C22 in the Notes.
- **C18.2 holds, unchanged from Round 40.**
  - A chain of 1,000 took 2.35 s at 8 KiB and 2.31 s at 32 KiB.
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.26 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, and Black's step 2 id
    tests pass. Under `-race`, 16 of the 17 listed packages passed the
    first time.
  - `p2p` under `-race` passed on a re-run. The first run failed
    `TestALateHostWithLittleRoomWalksWithOnePeer` (Orange's
    byte-count test: about 2.03 MB fetched against 1.44 MB wanted).
    That test also fails alone under `-race` on Round 40's `main`
    (`00ae01c`), so it isn't new this round, and it passes without
    `-race`. See the Notes.
  - Under `-race`, 10 runs each pass for the new batch-scope,
    follow-a-batch and discovery-floor tests, the BLUE-080 and BLUE-081
    tests, the scope-list and order tests, and the layers-ask and
    batch-ask tests.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzDiscovery5Reply` and `FuzzSection5` ran 60 s each, and
    `FuzzBatchReply` 30 s, with no failures.
  - On #673 merged with `main`: `go vet` and the full suite pass.
    `-race` passes on `peers`, `nodepolicy` and `wire`. `p2p` hit the
    same race-only byte-count failure as above. The BLUE-082, BLUE-081,
    batch-scope, discovery and catch-up tests pass 10 runs under
    `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #669 to #671: BLUE-081, White's Round 40 review and CREDIT-ROUND-40D merged | clear | As reviewed in CREDIT-ROUND-40D |
| 2 | #672, D322: W-46 and W-47 written into the wire doc; `p2p.discovery_sections` floor raised to 8,192 (W-48) | clear | Docs, and a floor on a settable limit. Discovery only |
| 3 | #672, D323: a `follow` rule may name `batches`, followed as each pool of the batch released at start | clear | Operator's choice of what to follow. Pools are followed by serial, so a heavier rival version's pools are tracked too |
| 4 | #672, D323: a whole batch sent as one batch scope in the hello's scope list and direct discovery replies, and read back as that batch's pools known here | **clear with a condition (C22)** | Both sides read the same pools from the batch version id. Only widens what a peer is sent; releases not narrowed. But the split and join work out every pool id of the batch first, so a large batch costs work in proportion to its pool count (Black's test: about 2.9 s and 1.9 GiB for one batch scope of 2,097,152 pools). Fix in the next Part A |
| 5 | #673, BLUE-082, D324: batch scopes split from the request's shared budget, a batch split once per list, the book looks scopes up by set | clear | Discovery and the peer book only. Bounds what one reply keeps. RED-192 fixed. Doesn't cover C22 |

## Notes

- **C22: a batch scope's work is bounded by the budget, not by the
  batch's pool count.** A Black condition for Grey, labelled in-round.
  It should land in the next Part A, and must land before Black
  confirms step 6.
  1. **Split by pages.** In `splitBatches`, take a batch's pool ids
     with `PoolIDs(id, from, n)`, with n no more than the budget left,
     and stop when the budget is spent. Don't call `PoolsOf` there.
  2. **Join by count first.** In `joinBatches`, compare how many pools
     of the batch version this node has against the release's pool
     count (`Release(id).Batch.PoolCount`) before working out any ids.
     A batch with fewer of its pools here than its count isn't whole,
     so it needs no ids at all. Pool ids are unique per batch version
     (D314), so equal counts of distinct pools of that version are the
     whole batch.
  3. **Test:** a batch of at least 2^20 pools. Splitting one batch
     scope with a small budget, and building this node's own list
     while it follows one pool of that batch, should each take
     milliseconds, not seconds.
  4. **Don't fix this with a cap on pool count or batch size.** A
     large batch is valid under its series' parameters.
- **`TestALateHostWithLittleRoomWalksWithOnePeer` fails under `-race`**
  on Round 40's `main` as well as this round's. It passes without
  `-race`, and the full `p2p` run under `-race` passed on a re-run. The
  byte count runs about 40% over the test's limit under the race
  detector's slowdown. It isn't a consensus issue. Grey or Orange may
  want to give it a race-build allowance, or find what it re-fetches
  when the walk is slow. It must not be skipped.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-10, S6-11 and S6-21. These carry C3, C11 paging, C12.1, C12.3
    and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C21: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.
  - C22: new, next Part A.

  All still hold.

## How Black checked

- Read #672 on `main` at `deadb20`:
  - D322 and D323;
  - `pkg/p2p/batchscope.go` (`joinBatches`, `splitBatches`),
    `discovery.go` (`policies5`, `split5`, `askFollow`, `ping`,
    `askPeerList`) and `peer.go` (`scopeList`);
  - `pkg/node/node.go` (the batch follow);
  - `pkg/nodepolicy` (`Follow.Batches`, the floor);
  - `pkg/seriesver` (`PoolsOf`, `PoolIDs`) and `pkg/series` (the batch
    checks);
  - the wire doc changes, and the new tests.
- Read #673 (D324, `pkg/p2p/batchscope.go`, `discovery.go`
  (`splitListed`), `pkg/peers/peers.go` (`Book.add`)) and RED-192.
- Black's throwaway test, `TestBlack41BigBatchSplit`, on #673 merged
  with `main`: one release of 2,097,152 pools, a pool size of 4, then
  eight listed peers each naming that batch's scope, each split with a
  budget of 0. It took 23.1 s and allocated 15,137 MiB, keeping 8
  scopes. It was not committed.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`
  (`p2p` again after the byte-count failure). Black's step 2 id tests
  ran again. Also:
  - `TestALateHostWithLittleRoomWalksWithOnePeer` 5 times with and
    without `-race` on `main`, and under `-race` on Round 40's `main`;
  - the new and related tests, 10 times under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzDiscovery5Reply` and `FuzzSection5`, for 60 s each, and
    `FuzzBatchReply`, for 30 s.
- On #673 merged with `main`: `go vet ./...`, `go test -count=1 ./...`,
  `-race` on `p2p`, `peers`, `nodepolicy` and `wire`, and the new
  tests, 10 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.35 s | 2.31 s | 2.37 s, 3.32 MB | 2.11 s, 1.99 MB |
  | #673 | 2.36 s | — | 2.36 s, 3.32 MB | 2.20 s, 1.95 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #673 | 1.23 s | — |
