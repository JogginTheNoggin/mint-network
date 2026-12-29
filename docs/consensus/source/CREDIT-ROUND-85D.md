# Clean-up Round 85, Part D: consensus review (Black)

## Summary

This review covers Source Round 85, the clean-up milestone's second
working round. There was no Part C: Red found nothing and Orange was not
due. White is in this Part D for CU-15 (W-62 to W-66), in its own review.

- `main` at `e1dc9f1`, from the lead's lanes:
  - **#1006 (code lane, D573 to D575):** CU-11's removals on C48: the
    nine unreachable functions and the four D515 gates.
  - **#1007 (ci lane, D576, D577):** a pool walk that reached held
    history lets its noted credit asks go (C33.1), and the serving raw
    test peer.
  - **#1004 (records lane):** CU-08's second pass and CU-10's FEATURES
    cells.
  - **#1005 (docs lane, D580, D581):** stale code comments and CU-15's
    groundwork.
  - **#1008:** records.

**Result: 6 clear, 0 blocked. C48 is met for terms 1, 2, 3 and 5; term
4 (the four-field codec forms) is still open and waits for a round with
White. Nothing in this round changes what is valid, weighed or selected.
Nothing needs the owner.**

- **D574 keeps only each gate's true branch.** On every kept peer the
  removed tests were true (the hello floor refuses a peer without the
  features, and our hello lists them under every setting, now pinned by
  a test), so every link behaves exactly as before.
- **D576 sends noted asks sooner, never fewer.** A walk that reached held
  history no longer holds its noted credit asks until its own ask
  expires (about 150 s). What it can cost is bytes (asks sent while the
  walk's later pages might have brought the item), which is cost, not a
  fork.

## C48 and D574 (#1006): met (terms 1, 2, 3, 5); term 4 open

| Term (R84 D) | Round 85 |
| --- | --- |
| 1 Floor unchanged | `wire.Floors` and `BelowFloor`'s refusal in `handshake` are untouched; `TestCU11OwnHelloListsEveryFloorUnderEverySetting` pins `Floors` as it is |
| 2 Own hello lists every floor feature under every setting | The same test: `Host.features()` with bounty on and off and `no_entry_weights` on and off holds every `Floors` feature and is not below the floor; the settings still add `bounty` and drop only `entry-weights` |
| 3 True branch only; nothing stops being taken or answered | Read line by line. `scope5`: `WriteFrameFor`/`ReadFrameFor`/`EncodeFor` with `true`. `disc5`: direct follow replies, pongs and peer lists five-field; relayed and broadcast follow replies stay four-field (`m.Hops == 0 && !q.Broadcast`), as before. Scope lists: our hello sends one whenever `scopeList` has one, and `ScopeListOf(theirs)` is read on every hello; `ScopeListOf` still returns not scoped for no list or one over `MaxScopeList`, so `p.scoped` and `wantsPool` are as before. `layers-by-arrival`: `topUpGaps` and `topUpBatch` keep the arrival branch. No type handler is removed; 11 to 13 are taken and 20 to 28 answered (D516, D524) |
| 4 Four-field codecs only with White | Not done this round (D574 says so). **Open**: the four-field forms (CU-11 report section 2, wire) stay until a Part A with White called |
| 5 S924_ALL and S9-28 unchanged | Both pass on `e1dc9f1` with the long step (below) |

The nine functions of D573 were unreachable even from tests; their
removal touches no rule, the wire or a stored format. **Clear.**

D575 is flag help text. **Clear.**

## D576 (#1007): clear

C33's noted credit asks (a Previous named in a pool walk's answer, held
back while the walk is open) went only when the walk's own ask closed.
In the pruned case (C7) with no other path for the Previous, the walk's
pool entry could not be taken while its credit entries waited on the
noted Previous, so the two waited on each other until the 4×askTTL
expiry.

- **Delay or loss?** Before: a delay of about 150 s, not a loss (the
  expiry flushed the asks). After: the asks go once a pool entry of the
  walk's answer has its Previous held (`endWalk`, `walkEnded`). C7 and
  C9 hold: the pruned Previous is fetched again with its layers
  (`TestC331AWalkOnlyPeerBringsThePrunedPreviousAfterTheWalk`, which
  fails without the change).
- **What it never does:** the walk's own ask keeps its expiry, dedupe and
  caps; the mark is only for flushNoted; only an open walk of that peer
  can be marked (`poolWalkLocked`), the marks go when the walk's ask
  closes or the peer leaves, and a repeated last page marks nothing new
  (`TestD576AWalkThatReachedHeldHistorySendsItsNotedAsksOnce`). Each
  noted ask still goes once.
- **Red's note:** the early flush is triggered only by `p`'s own walk
  answer, and its worst cost is asks sent that the walk's later pages
  would have made needless, bounded (about 38% more bytes in Red's
  measure). That is cost. A peer can trigger it only by answering its
  own walk with history this node holds. **No condition.**

## D577 (#1007): clear

Tests only: `servePeer` answers as a node does and resends what the node
drops (Rainbow's R27 row). C44 path 2's minute-long waits were not
reproduced; they were whole multiples of d's request pace window, as
Black measured in R76 D. A pace, not an end. No node change.

## #1004, #1005, #1008: clear

- **CU-08 second pass:** no row closed as obsolete. The ORANGE-033 rows
  (GUI Orange, node status totals) are kept for a performance milestone
  with White's compatibility terms; they touch RPC replies only.
- **CU-10:** six FEATURES cells match the code and decisions (hello
  floors, type 84 releases, credit-path rival claims).
- **D580:** comments only, no code token changed; each now says the
  pool-wide path is kept for older-style data until the tag's floor
  (D512, D524), which is true.
- **D581:** CU-15's groundwork, no code. White rules on W-62 to W-66 in
  its own review; none is a consensus rule (bundle keys, grind job keys,
  the build section's size, `rivals` values are node settings and files).

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #1006, D574 (C48) | clear; C48 terms 1, 2, 3, 5 met, term 4 open | Every removed test was true on every kept peer |
| 2 | #1006, D573, D575 | clear | Unreachable code; help text |
| 3 | #1007, D576 | clear | Sooner, never fewer; cost bounded |
| 4 | #1007, D577 | clear | Tests only |
| 5 | #1004 (CU-08, CU-10) | clear | No obsolete closure; records |
| 6 | #1005, #1008 (D580, D581) | clear | Comments, records |

## Notes

- **For Grey:** C48 term 4 stays open with CU-11 (the four-field codec
  forms, with White called). CU-16 still waits on GitHub Actions
  starting again (account limit).
- **Open conditions:** C48 term 4. Holds C5, C7, C9, C12.3 carry.
- **Next ids:** C49.

## How Black checked

All on `main` at `e1dc9f1`, with `scripts/checks.sh` (every step, the
long one included) in a fresh worktree on a 4-core container.

- **Code read:** the #1006 diff of `pkg/p2p/peer.go`, `discovery.go`,
  `chase.go` and `release.go` line by line against C48;
  `cu11_floors_test.go`; `wire.ScopeListOf`; the #1007 diff of
  `creditask.go`, `credititems.go` and `peer.go`; #1004, #1005, #1008.
- `gofmt`, `go vet ./...`, `go build ./...` and both cross-builds pass.
- `go test -race -count=1 -timeout 20m ./...` passes in 549 s
  (`pkg/p2p` 462 s, `pkg/sim` 332 s, `pkg/cli` 186 s, `pkg/poolhist`
  163 s, `pkg/wallet` 39 s, `TestS804ChooseAt10kPortions` included).
- **The long step** passes in 1,363 s: the heavier history set 28 s;
  `C43_BARE=100000` 1,210 s (970 s at R84 D on the same code path; no
  change in #1006 or #1007 touches the bare run's path, so this is the
  container, as R82 D's rise was; slowness is not a fork, and CU-04
  re-times it on the runner); `S924_ALL=1`, the whole matrix, 119 s.
- The demo and the fuzz step pass.
- **D576's test fails without the fix:** with the `endWalk` trigger
  turned off, `TestC331AWalkOnlyPeerBringsThePrunedPreviousAfterTheWalk`
  fails at its 60 s wait; with it, `-race -count=5` of the C33.1, D576,
  serving-peer and CU-11 tests pass.
- **Correction to R84 D:** the GUI step's `TestHangupStopsCleanly`
  failure (R84 D and again here) is Black's own setup, not load: Black
  started `checks.sh` under `nohup`, which leaves SIGHUP ignored, and
  poon-gui correctly keeps it ignored (GUI-011). Shown: the test fails
  under `nohup` alone and passes without it (`-race -count=5`), and the
  whole GUI step passes without `nohup`. Not a GUI bug; Black runs
  `checks.sh` without `nohup` from now on.
- **CI:** GitHub Actions still starts no job (account limit).
