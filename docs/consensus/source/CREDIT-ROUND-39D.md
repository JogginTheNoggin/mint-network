# Credit-series Round 39, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 39 as it stands for Part D:

- `main` at `ac504c2`, from #662 and #663:
  - Black's CREDIT-ROUND-38D merged.
  - **D314 (S6-12): scope lists.** A peer states the `scope-lists` v1
    feature and sends its coverage in the hello, under extension tag 1.
    That's at most 64 five-field scopes. Its pool items are then sent
    only when one of its scopes covers that pool.
    - Releases aren't narrowed.
    - A peer with no list is served as before.
  - **The owner's decision (D314).** The earlier "wire v2: build
    nothing unless asked" rule is removed. Black checked this against
    the owner's own messages: "I dont remember saying that" and
    "Remove it" (2026-11-26).
  - **D315 (S6-14, split): bounties on a target with a level.** This is
    bounty offer kind 2. Posting and taking such an offer is built, and
    paying for it moves to the payments step.
  - **D316 (S6-18): previous before next on the wire.**
    - An item of a pool whose batch is in a run the release worker
      hasn't announced is held until the run is announced (at most
      4,096 items). An item to a peer with releases waiting in its
      background queue goes behind them.
    - Asks are now held to half the chase's pace, as Black's Round 38
      note asked.
- **Blue's PR #665 (BLUE-080, D317)** fixes RED-190. A pool item now
  waits behind a peer's background queue only while a release of its
  own batch is waiting there.
- Red's RED-190 is in #665. White is reviewing compatibility in this
  round, since there are two byte changes: hello extension tag 1 and
  bounty offer kind 2. Orange wasn't called.

**Result: 6 clear, 0 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.**
  - **Scope lists** only narrow which pool items are sent to the peer
    that stated the list. That's the peer's own choice, and every check
    on what it does receive is unchanged.
    - Releases go to every follower of the series, so a pool follower
      can still check every batch (G16.2).
    - Answers to a peer's own asks aren't narrowed.
  - **D316 and D317** change only the order and timing of sends.
  - **D315** is market data. No bounty is part of the history.
    - A layer claimed under a kind 2 offer is taken through
      `node.AddLayer` like any pushed layer.
    - It's passed on when it counts.
    - Only a layer under the series' floor is an offence.
  - `tally.Counted`, `Holder.Leveled` and `Engine.Leveled` only read.
- **Matching by batch can't hide a pool from its follower.** A pool id
  is worked out from its batch id (`PoolIDIn`). So a pool belongs to
  exactly one batch version, and a scope naming a pool with its batch
  can't miss that pool's items on a rival version. Rival versions have
  other pool ids, which the follower states once it follows them.
- **Held items always go out.** `workChain` notes each batch it takes
  and calls `flush` through `defer` on every way out. `flush` sends the
  held items right after the run is announced. Past 4,096 held items,
  an item goes at once, as before.
- **BLUE-080 removes the long wait RED-190 found.** A new peer no
  longer waits behind every release sent on connect. An item whose
  batch isn't known still waits behind everything, as before. Nothing
  more is dropped.
- **Asks keep a share for the chase.** `askRoom` holds asks to half the
  chase's pace to the peer, whether set or learned, whatever
  `p2p.asks_per_minute` says. Black's Round 38 note is closed.
- **C18.2 holds, and there is still no depth limit, measured on `main`
  and #665.**
  - A chain of 1,000 took about 2 to 2.1 s, at every wait size and peer
    count tried.
  - A heavier rival of 1,258 from the pool root was selected in 1.23 s,
    and in 2.26 s with the chase's step budget cut to 1,000 a second.
- **Tests.**
  - On `main`: `go vet` and the full suite pass, `-race` on all 17
    listed packages passes, and Black's step 2 id tests pass.
  - Under `-race`, 10 runs each pass for the new scope-list,
    bounty-level and order tests, `TestItemsArePassedOnPreviousBeforeNext`,
    and the layers-ask and batch-ask tests. `pkg/bounty` passes 5 runs.
  - The C20 tests pass 20 runs under `-race`. The D304, C17 and step
    6e/6f tests pass 10.
  - `FuzzScopeList` and `FuzzSection5` ran 60 s each, and
    `FuzzBatchReply` 30 s, with no failures.
  - On #665: `go vet` and the full suite pass, and `-race` passes on
    `p2p`, `engine` and `wire`. `TestBlue080AnItemWaitsOnlyBehindItsOwnBatch`
    and the order and step 6 tests pass 10 runs under `-race`.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #662: CREDIT-ROUND-38D merged | clear | Docs |
| 2 | #663, D314: scope lists in the hello behind `scope-lists` v1; pool items narrowed by a peer's list; releases and answers not narrowed | clear | Narrows only what the stating peer gets, by its choice. A pool id is unique to its batch version (`PoolIDIn`). A peer with no list, or a bad one, is served as before. White reviewing bytes |
| 3 | #663, D314: the wire v2 rule removed from the current docs | clear | The owner's decision, checked against the owner's own messages. New wire items still go behind a feature both peers state, and White still joins the Part D that changes bytes |
| 4 | #663, D315: bounty offer kind 2 (a target with a level); posting and taking | clear | Market only. A claimed layer goes through `AddLayer` as a pushed one, and only one under the floor is an offence. White reviewing bytes |
| 5 | #663, D316: items held behind an unannounced run, and behind a peer's queued releases; asks at half the chase's pace | clear | Order and timing only. Held items go out at the flush, which `defer` guarantees, and past 4,096 an item goes at once. Black's Round 38 note met |
| 6 | #665, BLUE-080, D317: an item waits only behind its own batch's queued release | clear | Order and timing only. Items reach a new peer sooner, and nothing more is dropped. RED-190 fixed |

## Notes

- **The wire v2 rule is gone, by the owner's choice.** What stays:
  - a new wire item goes behind a feature both peers state;
  - an old peer gets the same bytes;
  - White reviews in the same round.
- **A scope list is fixed for the connection.** If a node starts
  following another pool, a peer keeps sending by the old list until
  the two reconnect. That's a delay, and S6-25 can revisit it.
- **ORANGE-083 P3** is still on the backlog. If it's built, it needs
  the head-root test from CREDIT-ROUND-27D before Part D.
- **Step 6, still to come:**
  - S6-10, S6-11, S6-15, S6-20, S6-21 and S6-25. These carry C3, C11
    paging, C12.1, C12.3 and C13.2.
  - The whole-step order-independence test is still required before
    Black confirms step 6.
- **Carried conditions:**
  - C1, C4, C6, C13.1 and C14 to C21: met.
  - C3 and C13.2: next steps.
  - C5, C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #663 on `main` at `ac504c2`:
  - D314 to D316;
  - `pkg/wire/scopelist.go` and `hello.go`;
  - `pkg/p2p/peer.go` (`scopeList`, `wantsPool`, the handshake),
    `credititems.go` (`passCreditItem`), `order.go`, `releasechain.go`
    (`workChain`, `flush`), `askpace.go` and `bounty.go`
    (`claimLeveled`);
  - `pkg/bounty`, `pkg/engine`, `pkg/seriesver` and `pkg/tally`
    (`Counted`, `Leveled`), and `PoolIDIn`;
  - the new tests.
- Read #665 (D317, `sendlater.go`, `order.go`, `credititems.go`) and
  RED-190.
- Checked the owner's wire v2 decision against the owner's own messages
  in the project.
- On `main`: `go vet ./...` and `go test -count=1 ./...`, plus `-race`
  on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`.
  Black's step 2 id tests ran again. Also:
  - the new and related tests, 10 times under `-race`;
  - `pkg/bounty`, 5 times under `-race`;
  - Black's Round 31 release-queue test, run again;
  - the C20 tests, 20 times under `-race`, and the D304, C17 and step
    6e/6f tests, 10 times;
  - `FuzzScopeList` and `FuzzSection5`, for 60 s each, and
    `FuzzBatchReply`, for 30 s.
- On #665: `go vet ./...`, `go test -count=1 ./...`, `-race` on `p2p`,
  `engine` and `wire`, and the new and order tests, 10 times under
  `-race`.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000, 25 ms each way):

  | Build | 1 peer, 8 KiB | 1 peer, 32 KiB | 3 peers, 8 KiB | 3 peers, 64 KiB |
  | --- | --- | --- | --- | --- |
  | `main` | 2.11 s | 1.97 s | 2.08 s, 2.17 MB | 1.97 s, 1.52 MB |
  | #665 | 2.08 s | — | 2.08 s, 2.17 MB | 1.98 s, 1.52 MB |

- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root):

  | Build | Chase steps 200,000 (default) | Chase steps 1,000 |
  | --- | --- | --- |
  | `main` | 1.23 s | 2.26 s |
  | #665 | 1.23 s | — |
