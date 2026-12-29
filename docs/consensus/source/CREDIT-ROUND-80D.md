# Credit-series Round 80, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 80. Part C was Blue's fix of
Red's RED-221 (BLUE-100, #944). White reviewed the wire change in this
Part D (#943).

- `main` at `d63b3c8`, from the lead's lanes:
  - **#930 (follows lane, D496, D497):** C47. A paced versions check,
    and batch layer asks that are never dropped.
  - **#936 (suite lane, D498, D499):** S9-23. The credit-items floor
    is 11, a peer below it is refused at the hello, and releases go
    only as type 84. **A wire change.**
  - **#935 (follows lane, D509):** a chase's wait resets on any gain of
    the pool's weight.
  - **#932 (sim lane, D503 to D505):** S9-27. The default build, work
    and grind are on the credit path.
  - **#940 (sim lane, D510):** a restarted node is weighed into its
    peers' layers at once.
  - **#929, #931 (pins lane, D500 to D502):** credit-path forms of the
    pools, unspent, tx and pending reads; `poon address` on the credit
    path; `layers -entry` dropped.
  - **#941:** records.
- **Red's #942:** RED-221, in-round. **Blue's #944:** BLUE-100 (D511).

**Result: 9 clear, 0 blocked. C47 is met. S9-23 and S9-27 are done.
RED-221 is fixed by BLUE-100 on Black's terms. The lead's question about
a rival pushed during catch-up is a backlog note, not a loss. Nothing
needs the owner.**

- **Nothing in this round changes what is valid, weighed or selected.**
  D496, D497, D509, D510 and D511 change what a node asks for and when.
  D498 changes which peers a node keeps. S9-27 changes what the CLI and
  RPC build by default; what a node takes is unchanged.
- **Wire:** S9-23 is the owner's W-51 option A (D495). White finds it
  compatible as the owner chose (#943, W-52 met, W-71 backlog). No byte
  form or stored format changes.

## C47 (R79 D): met

| Term | Round 80 |
| --- | --- |
| C47.1 A paced check that never stops | D496 `versionsCheck`: each round of the weight check, every peer following a series with batch versions is asked, through `askDropped` (one open per peer and batch number, under the ask pace), for the versions of one forked batch number, in rotation per peer. It goes on while the batch is forked here. The reply's stated weights start D488's layer asks again |
| C47.2 A stale or refused ask is retried, never dropped | D497 `retryBatchLayers`: a batch layers ask that goes stale, is refused or finds the wants queue full is asked again after 1 s, doubling to 16 × `askTTL` and staying there, while the version is held and the peer is here. A sent ask schedules a pump at `askTTL` + `askRetry`, so a stale ask is found with nothing else pumping. An answer resets the wait |
| C47.3 A lost-push test | `TestC47ALostPushIsFoundByTheVersionsCheck` (the push never comes; the check finds B heavier and the node ends on B), and the C47.2 test (the layer asks are never answered, and the retry still brings them) |
| C47.4 Asks only | Yes. Selection reads no stated weight |

**C47 is met.** RED-220 grows with it: the check runs the stated-heavier
search every round per forked batch per peer. That stays backlog on
R79 D's terms, because it is cost, not a fork.

## S9-23 (D498, D499): clear, done

- **The floor.** `wire.CreditItemsFloor` = 11, this build's own version.
  The handshake refuses a hello below it, both inbound and outbound,
  before the tracker hears of the link. It logs one line and adds no bad
  mark or flag. The peer is never kept or half served (CREDIT-ROUND-44D
  retire plan note 1).
- **D186 term 3 narrowed for the floor only.** A hello that claims the
  floor still gains nothing beyond it. Everything is weighed and checked
  as before (`TestHeavierWhateverTheHelloClaims` still passes).
- **Every release reaches every peer at the floor.** The write loop
  turns every release into type 84 for every kept peer.
  `TestS923EveryReleaseReachesEveryPeerAtTheFloorAs84` shows all four
  releases on the wire as 84, a node taking the chain, and a node taking
  the rival. Taking 14 and 19 stays until the retire plan's step 3.
- Which peers a node talks to changes. What is valid or heavier does
  not. **Clear. S9-23 is done.**

### The lead's question: a rival pushed while a node takes the chain

#936 noted that a node still taking chain batch k does not keep a rival
k sent on connect. Black probed it with scratch tests on `d63b3c8`, not
committed:

1. b holds batch 0 and takes a's chain while a also holds a rival of
   batch 1 at the same weight. b takes the chain and **never takes the
   rival** in 150 s. C47's check does not reach it, because b holds one
   version of batch 1.
2. a selects the rival, heavier by batch layers. b's catch-up takes the
   **rival**, because a's chain is the version a selects. b ends on it in
   about 1 s.
3. a runs A while c holds B heavier, and a fresh b connects to both at
   once. b (and then a) end on B in 0 to 1 s, three runs out of three.

So the version left out is one the sender does not select, and it
changes nothing b selects. Any gain on it is pushed again: D487 for a
batch layer, and for a pool item, the batch-of ask that an unknown pool
starts. **A backlog note, not a loss.** C9's "every version is
reachable" holds through those pushes and on reconnect. If it is ever
built, keep a rival offered during catch-up and take it after the chain
is in.

## D509, D510, BLUE-100 (D511): paces, not stops

- **D509:** a chase whose pool gained weight since its last ask resets
  its doubling wait. A chase with no gain still doubles to `ccGapMax`.
  RED-200's reset is kept. This means more asks, never fewer. **Clear.**
- **D510:** a held pool entry pushed by a peer weighs that peer once per
  pool per connection. A heavier answer starts the chase and D447 at
  once. On the node's own tip at another weight, the peer's layers are
  asked with no weight to beat. Data taken by asking is still not passed
  on (FW 8), so the peers' regular check finds a node that ends up
  heaviest: a delay. **Clear.**
- **RED-221 and BLUE-100 (#944, D511).** Both layered pagings (D447's
  refetch and D510's beat0) now search from 64 pool entries before the
  node's tip, then twice as far back each segment. Black's terms:

| Term | BLUE-100 |
| --- | --- |
| B1 A pace, never an end | A segment with nothing new never ends the search. It ends at the root, when the node counts D447's stated weight, or when the peer answers not heavier. D510's search has no goal and always reaches the root. A pool entry not held on the step back gives the root |
| B2 The mark | Per (address range, series, pool). It skips only a search for the same stated bytes whose last run finished clean (no fresh pool entry, weight unchanged), and only for 8 × `ccEvery`. Every other ending leaves it open. At 4,096 marks a search is not marked, so it is never skipped |
| B3 Asks only | Same take paths, every layer checked in full; no wire change |
| B4 Tests | The C46, D447, D510 and S9-26 tests pass. New: a layer 100 back, the beat0 search reaching a layer 140 back, a reconnect after an unfinished search searching again, and a layer on the tip taken from the first segment |

  The search is still one per trigger, as the root paging was: D447
  runs again at each chase due and D510 once per connection, with the
  regular check behind both. The range-keyed mark can make an honest
  peer wait up to 8 × `ccEvery` behind a liar in the same range: a pace.
  **Clear.**

### The lead's open question: re-send the tip after a catch-up?

Not needed for consensus. A node that catches up by asking and ends
heaviest is found by its peers' regular check within a check interval
(D510's note): a delay. Re-sending is node policy and fine to build,
paced once per pool per raise of its weight. Backlog, Black's view
recorded.

## The other lanes

- **S9-27 (D503 to D505, #932):** the default `build`, `work` and
  grind jobs are on the credit path; `-pool-wide` keeps the older
  style. These are what a node makes, not what it takes. White notes
  the upgrade meaning in the release notes. **Clear. S9-27 is done.**
- **D500 to D502 (#929, #931):** read-only GETs over checked state,
  bounded pages; `poon address` defaults to the credit path;
  `layers -entry` dropped (`GET /v1/layers` stays until S9-04).
  **Clear.**

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #930, C47 (D496, D497) | clear, **C47 met** | A versions check that never stops; retries that never drop; lost-push tests |
| 2 | #936, S9-23 (D498, D499) | clear, **done** | Peers below 11 refused at the hello; every release reaches every peer at the floor as 84 |
| 3 | #936's note: rival during catch-up | clear (backlog note) | Only a version the sender does not select is left out; the heavier one arrives; gains are pushed |
| 4 | #935, D509 | clear | More asks, never fewer |
| 5 | #940, D510 | clear | Asks only; the regular check is the backstop |
| 6 | #942/#944, RED-221, BLUE-100 (D511) | clear, **fixed** | B1 to B4 met |
| 7 | #932, S9-27 (D503 to D505) | clear, **done** | Defaults of what a node makes |
| 8 | #929, #931 (D500 to D502) | clear | Read-only |
| 9 | Re-send tip after catch-up | clear (backlog) | A delay without it; node policy if built |

## Notes

- **For Grey (R81 A):**
  - C47 met; RED-220 backlog (it now runs per check round).
  - Backlog notes: the rival pushed during catch-up (keep it and take
    it after the chain, if built); re-send tip after a catch-up (paced).
  - S9-04 comes next. Its done test re-checks C5 and C7 on the credit
    path only, with Black and White in that Part D.
- **Next ids:** C48.

## How Black checked

All on `main` at `d63b3c8`, and BLUE-100 at #944's head `60be259`.

- **Code read:** C47's `versionscheck.go` and the `layersask.go` retry;
  S9-23's handshake refusal, the write loop's type 84 and
  `CreditItemsFloor`; D510's `catchup.go` and `weightask.go`; BLUE-100's
  `layersearch.go` and its `extension.go` and `weightask.go` changes.
- **The catch-up rival:** three scratch tests (not committed), results
  above.
- `go vet ./...` passes.
- Plain `go test -count=1 ./...` at Go's default timeout passes
  (`pkg/p2p` 368 s, `pkg/cli` 149 s, `pkg/sim` 64 s).
- `go test -race -count=1 -timeout 20m ./pkg/p2p ./pkg/wire ./pkg/node`
  passes (`pkg/p2p` 475 s).
- On #944: `go test -race` of `TestBlue100*`, `TestD510*`,
  `TestC46LayersOnAHeldTip*`, `TestS926*` and `TestC47*` passes (12
  tests).
