# Credit-series Round 53, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 53. Part D ran alongside Part C:
first Grey's base, then Blue's fix as it landed.

- `main` at `927d72c`, from #709 to #711:
  - Merged: Blue's BLUE-089 (#709, D343) and Black's CREDIT-ROUND-52D
    (#710).
  - **D344 (C13.2, C3).** While some batch number is held in more than
    one version (`contestedVersions`), the regular check also weighs
    every pool of each version from that number on, held or followed or
    not. A pool stated heavier is chased from this node's leading pool
    entry, or from the pool root when it holds none (`chaseAnchor`), and
    fetched whole, each entry checked and counted as any.
  - **D344 (order independence).** `TestStep6OrderIndependence`: three
    nodes, each given the same items by its own peer, as built, reversed
    and shuffled, end on the same selected versions, pool tips and
    weights.
  - **D344 (the reserve, C27.2).** A join's rate is over its last one to
    two 10 s windows (`rateMark`), and the time a join waits for room is
    left out of its own rate. The two BLUE-087 tests also send parts
    with the peer silent.
  - **D344 (S6-02).** Grey proposes that retiring type 11 moves to
    step 8, since nothing in the node builds credit or pool entries yet.
- **Red** found RED-202 (medium, in-round). D344 listed rival pools from
  pool 0 each round up to 65,536, shared over all versions and series.
  So pools past the cap, and every version after one that filled it,
  were never weighed. Black made it C31 early in Part C, with every path
  listed.
- **Blue's PR #712 (BLUE-090, D345)** fixes RED-202 and builds C31.
- There's no wire change, so White wasn't called.

**Result: 6 clear, 0 with a condition, 0 blocked. C3, C13.2 and C31 are
met. Black agrees S6-02's last part moves to step 8. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** Stated
  weights still only order asks. The node selects only on the weight it
  computes. No depth limit, no size cap.
- **C13.2 and C3 are met, with C31.** A rival heavier only through a
  pool this node doesn't follow is now weighed, chased from the root and
  fetched whole. Each entry is counted as any, paged with no cap, and
  asked again while the chase lasts (C29). So no entry that makes a
  history heavier is left uncounted by a bound of this node's.
- **RED-202 was a loss, not a delay, so it was C31.** These paths had to
  be covered, and #712 covers each one:

  | Path (C31) | What #712 does |
  | --- | --- |
  | Pools past 65,536 of one version | Each version keeps its own cursor across rounds, and wraps after its last pool. The cap is gone |
  | A second or later rival version, or a later number's version | Versions take turns, one ask each, from the one after the version served last |
  | Other series | Series are walked by id, inside the same turns |
  | The 64-ask rotation needs a stable list | The followed list is built in the same order each round (series by id, versions by number, tips by pool) |
  | A new version mid-walk | It starts at its own first pool and joins the turns. No other cursor moves. A version that goes drops its cursor |
  | Pools with a tip held slowed by the rival list | While there are rivals, followed pools take at most half of the 64 asks, and rival pools the rest (`ccShares`). Neither starves the other |
  | Fewer peers mid-pool (found in review) | The cursor's peer index is cut to the peers there are, so no pool is skipped |

- **The delay that's left is a pace.**
  - Every pool of every rival version comes up within count × peers ×
    versions / 32 checks.
  - For a version of many pools, that can be days at the default
    one-minute check. `p2p.check_seconds` is settable.
  - Each pool is asked of every peer in turn, so a peer that lies about
    a pool delays the honest one by only one ask.
  - A peer pushing more rival versions only adds turns. The versions a
    node keeps are bounded by its probation slots (C24), so the stretch
    is bounded too.
  - Backlog: find a heavier rival pool faster (see Notes).
- **The order-independence test meets the step's rule as written in
  CREDIT-ROUND-27D:** two or more nodes, the same items, different peers
  and orders, the same selected versions, tips and weights. It covers a
  rival version, two rival histories of one pool, and a history that
  makes the rival heavier. Backlog: also split one node's items over two
  peers at once, and add layers, so the weights differ by more than entry
  count.
- **S6-02: Black agrees the last part moves to step 8.**
  - Retiring a type is transport. Holding it changes nothing that is
    valid or heavier, so there's no hard-fork risk in waiting.
  - Retiring 11 now would cut the only path that every entry a node makes
    travels by. That breaks Black's rule from the retire plan: a path is
    retired only once another carries what it does.
  - So S6-02 counts as decided for step 6, on these terms:
    - the step 8 item keeps S6-02's done test unchanged;
    - 11 is sent and taken as now until then;
    - Black and White are in that Part D;
    - 14 and 19 still wait on W-51.
- **Step 6.** Nothing is left to build. Black will confirm step 6 in R54's
  Part D, if Red's full sweep leaves no in-round finding and the
  carried conditions still hold.
- **C18.2 holds, unchanged.**
  - A chain of 1,000 took 2.08 s at 8 KiB and 1.97 s at 32 KiB, and
    2.08 s on #712.
  - Fan3 used 2.28 MB at 8 KiB and 1.60 MB at 64 KiB (2.28 MB on #712).
  - The heavier rival of 1,258 from the pool root was selected in
    1.23 s, and in 2.27 s with the chase's step budget cut to 1,000 a
    second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, and `-race` on all 17
    listed packages passes.
  - The C20 tests pass 20 runs under `-race`. The order, follower, D304,
    C17 and step 6e/6f tests pass 10.
  - The new and related tests ran 5 times under `-race`, with the fuzzers
    running beside them. Two older tests failed once each:
    - `TestS608ANodeOnAnotherBranchStepsBackAndTakesTheHistory` timed
      out;
    - `TestABatchScopeOfMillionsOfPoolsSplitsCheaply` failed in 0.16 s.
      It bounds `TotalAlloc`, which counts the whole process, so other
      tests' hosts working in the background count against it.

    Alone, both pass 20 runs under `-race` on `main` and on #712. They
    test timing and memory, not what is valid or heavier. Backlog for
    Grey: make them robust to load, don't skip them.
  - The two BLUE-087 tests now pass 20 runs under `-race` on #712.
  - Eight fuzzers ran with no failures.
  - On #712 at `66de6d2` (it already holds `main`): `go vet` and the
    full suite pass, and `-race` passes on `p2p` and `node`. The
    BLUE-090, BLUE-089, C13.2, contested-versions, order-independence,
    C29, D342, BLUE-087 and reserve tests pass 10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #709 and #710 merged | clear | As reviewed in CREDIT-ROUND-52D |
| 2 | #711, D344: every pool of rival versions weighed, chased from the root and fetched whole | clear, **C3 and C13.2 met** (with C31) | Weighing only orders asks. Every entry fetched is checked and counted as any. Nothing is capped |
| 3 | #711, D344: `TestStep6OrderIndependence` | clear | Meets the step's order-independence rule as written. Backlog: split items over two peers, and add layers |
| 4 | #711, D344: the reserve's recent rate, and its own wait left out | clear | Node policy for slots. A join let go is resent (C27), so it only delays |
| 5 | #711, D344: S6-02's last part to step 8 | clear, **agreed** | Transport only. Retiring 11 now would cut the only path for entries a node makes. Done test kept for step 8 |
| 6 | #711: RED-202, rival pools past the cap and later versions never weighed | was C31 | A rival heavier only there was never seen, so it was a loss, not a delay |
| 7 | #712 at `66de6d2`, BLUE-090, D345: a cursor per rival version across rounds, turns, stable order, shares | clear, **C31 met** | Every path in the table above covered. Every pool comes up within a bounded number of checks |

## Notes

- **Backlog:**
  - find a heavier rival pool faster than a full walk. For example,
    stride peers per pass in the followed rotation (D345 records it), or
    ask a peer which pools of a version are heavier than this node's;
  - the order-independence test: one node fed by two peers at once, and
    layers;
  - the S6-08 and memory-bound tests under load (fix, don't skip);
  - the weigh rotation by address range (from R52).
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs the
  head-root test from CREDIT-ROUND-27D before Part D.
- **Step 8:** retiring 11 (S6-02's last part), with its done test, the
  test inventory, and Black and White in that Part D.
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28, C29, C30 and C31: met.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths. C12.3: holds.

  All still hold.

## How Black checked

- Read #711 on `main` at `927d72c`:
  - D344;
  - `pkg/p2p/creditcheck.go` (`contestedVersions`, `chaseAnchor`, the
    rotation), the `weightask.go` change, and the reserve changes in
    `creditpart.go` (`rateMark`, `slowest`, `joinRateLess`);
  - `TestStep6OrderIndependence`, the C13.2 tests and the BLUE-087 test
    changes;
  - the step 6 list, `retire-types-11-14.md`, and RED-202.
- Read #712 at `66de6d2`: D345, `creditcheck.go` (`rivalCursors`,
  `picks`, `ccShares`), and the BLUE-090 tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Also:
  - the new and related tests, 5 times under `-race`;
  - the two tests that failed under load, 20 times under `-race` alone;
  - `TestALateHostLeavesASlowPeerForAQuickerOne` and
    `TestANodeWithOnlyBatchPeersFillsItsSlots`, 20 times, and
    `TestALateHostWithLittleRoomWalksWithOnePeer`, 5 times, under
    `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the order, follower,
    D304, C17 and step 6e/6f tests, 10 times;
  - eight fuzzers, 30 to 60 s each.
- On #712 at `66de6d2`: `go vet ./...`, `go test -count=1 ./...`,
  `-race` on `p2p` and `node`, the related tests 10 times under `-race`,
  and `TestALateHostLeavesASlowPeerForAQuickerOne`, the BLUE-087 tests
  and the two tests that failed under load, 20 times under `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way). Bytes count from
  the connect since D318:

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.08 s | 1.97 s | 2.09 s, 2.28 MB | 1.97 s, 1.60 MB |
  | #712 | 2.08 s | — | 2.09 s, 2.28 MB | — |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.27 s |
