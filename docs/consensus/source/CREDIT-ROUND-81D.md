# Credit-series Round 81, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 81. Part C was Blue's fix of
Red's RED-222 (BLUE-101, #954). White is in this Part D too.

- `main` at `8031813`, from the lead's lanes:
  - **#948 (sim lane, D512 to D514):** S9-04. At the default, the
    pool-wide pushes and finders stop, except for what only that path
    carries.
  - **#950 (suite lane, D515, D516):** W-71's feature floors are refused
    at the hello. Retire plan step 3, first part: 14 and 19 are ignored.
  - **#949 (follows lane, D517, D518):** a rival pushed during catch-up
    is taken after the chain; the tip is passed on again after a
    catch-up raises its weight; D510's mark changes to once per pool per
    10 s.
  - **#947 (pins lane, D519, D520):** superseded marks and docs.
  - **#951:** records, and the proposed S9-28.
- **Red's #952:** RED-222, in-round. **Blue's #954:** BLUE-101 (D521).

**Result: 8 clear, 0 blocked. S9-04 and S9-24 are done, and D512's
rival-claim exception keeps C9. RED-222 is fixed by BLUE-101 on Black's
terms. S9-28's done test is agreed below. Nothing needs the owner.**

- **Nothing in this round changes what is valid, weighed or selected.**
  D512 changes what a node pushes and asks. D515 and D516 change which
  peers and message numbers a node keeps. D517 and D518 add takes
  through the existing rival path, and pushes. D521 changes when a
  layered search repeats.
- **Wire:** D515 adds floors at the hello, as D498 did. D516 stops
  taking 14 and 19, whose numbers are never reused. Both follow the
  owner's W-51 answer (D495). White reviews both. No byte form or stored
  format changes.

## S9-04 (D512 to D514): clear, done

At the default, a node pushes no pool-wide notice and no pool-wide
entry or layer. The two D419 finders are held to `poolWideAsk`, which
lets a pool-wide request go where the node holds pool-wide weight in
that pool or the peer has shown pool-wide data. Taking 11 to 13 and
answering 20 to 28 are unchanged (the floor rule).

**The exception (C9).** A rival claim is still a pool-wide entry, and
nothing on the credit path builds on an earlier credit head. So the
default still pushes, and passes on:

- what it built itself;
- a pushed entry that is not a plain extension of its selected history,
  or the first entry of a pool's pool-wide history;
- layers on entries carried that way.

The carried set is bounded at 4,096. Past it, a layer waits for the
peers' own asks, and a peer holding the entry has pool-wide weight, so
it does ask.

**How a node that joins later learns an old rival claim.** No finder
runs for it, and no push carries it. The holder has pool-wide weight in
the pool, so its connect sweep asks the newcomer. That request states
the holder's weight, which marks the holder as showing pool-wide data
(`notePoolWide`). From then on the newcomer's regular check and chase
ask it. Black checked this with scratch tests on `8031813`, not
committed:

1. a builds a rival claim of credit 4 from the pool root, with 40
   layers, so a selects it. A fresh default node b connects to a. Then
   a fresh c connects to b only, a relay that holds the claim by
   asking, not by building it. Both take it, and all three agree.
2. The same with a rival claim lighter than the held history: b takes
   the history but not the lighter claim. That changes nothing b
   selects, and any gain on the claim is carried and pushed (it is
   Local at a, and so are its layers).

The S6-02 done test passes at the default, and so does
`TestS904PrunedIsFetchedAgainWithItsLayers`: something pruned is
fetched again, with its layers, from a peer on the credit path only.
C5 and C7 hold (Black R76 D, amendment 2). S9-24's last clause is
checked on a host counter (D513). **Clear. S9-04 and S9-24 are done.**

D514 keeps `GET /v1/layers` and bounty's RPC `entry` while D512's
exception lasts. That is right: they are the only read and the only
grind of a pool-wide rival claim's layers.

## D515, D516: clear

- **Floors.** `scope5`, `discovery5`, `scope-lists` and
  `layers-by-arrival` at 1 join credit-items 11. A peer missing any of
  them is refused at the hello, with no mark and no flag. D186 term 3's
  narrowing covers the floor list. Which peers a node keeps changes;
  what is valid or heavier does not.
- **Step 3, first part.** A 14 or 19 is ignored like an unknown type,
  with no offence. Every kept peer sends 84 (D499), so nothing is lost.
  The credit-items checks at or below the floor are gone. A release
  that holds a pool the node asked about but comes unmarked is now
  always a push, since every kept peer marks its answers (C17). **Clear.**

## D517, D518, D510's mark, BLUE-101 (D521)

- **D517** does what R80 D's backlog note asked. The chain worker keeps
  up to 64 releases held below the batch it is taking, and once the
  chain is in, takes each one it does not hold through `takeRival`, with
  the full checks. An `ErrOtherVersion` found mid-take is taken as a
  rival on an explicit chain, never an offence. Past 64 in a run, a
  rival waits for C47's check or the next connect. Those are unselected
  versions, so it is a delay. **Clear.**
- **D518** re-sends the tip once per pool per raise of its weight
  through the push budget, which answers R80 D's open question. D510's
  weigh mark becomes once per pool per 10 s (`tipWeighAgain`), so a
  re-sent tip is weighed. Asks and pushes only. **Clear.** RED-222 is
  its cost (below).
- **RED-222 (#952) and BLUE-101 (#954, D521).** BLUE-100's mark was
  keyed on the stated weight, which the peer picks, so a peer
  re-pushing every 10 s with a new weight bought a whole-history search
  each time. Black's terms, and how BLUE-101 meets them:

| Term | BLUE-101 |
| --- | --- |
| R1 Keyed on what the node holds | One mark per (range, series, pool, branch). A skip needs a finished search, this node's selected tip and own weight as that search left them, and the bound. A stated weight only reopens |
| R2 Lighter (D510) | Skips only after a clean finish |
| R3 Heavier (D447) | After reaching its goal, runs again only for a higher stated weight. After not reaching it (to the root, or `ExtNotHeavier` below the goal), skips any stated weight within the bound. An unfinished search always runs again. A search number stops an old search closing a newer mark |
| R4 A skip never extends | Only `begin` sets the time. Past `layerSearchFor` the mark lapses |
| R5 Only the layered search | The chase, extension and weight asks, the regular check, the C44 sweep and B1 are untouched |
| R6 Tests | `TestBlue101SearchMarkRules` (R1 to R4, a skip not extending the mark), `TestBlue101AnUnbackedHeavierWeightIsSearchedOncePerBound`, `TestBlue100AReconnect…` (a new lighter stated weight not searched inside the bound, a raise of own weight searched at once); the BLUE-100, D510, D517, D518 and C46 tests pass under race |

  **Clear. RED-222 is fixed.**

## S9-28: done test agreed

S9-28 builds a rival claim on the credit path: a credit entry on an
earlier credit head, without the pool-wide path. Its done test:

1. **No new consensus rule.** The credit path's checks (PO and the
   credit entry design) must already accept a credit entry built on an
   earlier head as a rival. If a rule beyond the design documents is
   needed, it goes to the owner before any code.
2. **Reaches every node.** In a line a, b, c at the default with no
   regular check, a rival claim made at a reaches b and c by push. A
   fresh node that joins later takes it by asking when it is heavier.
   No pool-wide type is sent (the D513 counter stays at 0).
3. **Selected when heavier, kept when not.** Every node selects it once
   its weight (layers at its credit entry or the pool entries naming it)
   passes the held head, and keeps the held head while it is lighter.
   Ties follow D248 and D257.
4. **Both kinds, every end.** On an implied series and an explicit
   chain (`creditKinds`), at the step 8 floors and ceilings in
   `step8Joins`' pattern, with the pool-wide path on and off.
5. **C5, C7, C9.** A pruned rival claim is fetched again, with its
   layers, on the credit path only.
6. **What leaves.** D512's exception, `-parent`'s pool-wide form,
   `GET /v1/layers` and bounty's `entry` are dropped, or kept with a
   recorded reason. The exception stays while nodes still take 11 to 13
   (until the tag's floor), so an older-style rival claim still reaches
   every node.
7. Black and White are in that Part D.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #948, S9-04 (D512 to D514) | clear, **done** (S9-24 done) | Pushes and finders stop; rival claims still carried; a late node and a relay take a heavier old rival claim (probed) |
| 2 | #950, D515 | clear | Floors at the hello; nothing valid or heavier changes |
| 3 | #950, D516 | clear | 14/19 ignored; every kept peer sends 84 |
| 4 | #949, D517 | clear | R80 D's note done; rivals through the full path |
| 5 | #949, D518 and D510's mark | clear | Pushes and asks; RED-222 is its cost |
| 6 | #952/#954, RED-222, BLUE-101 (D521) | clear, **fixed** | R1 to R6 met |
| 7 | #947 (D519, D520) | clear | Docs |
| 8 | S9-28 | done test agreed | Above |

## Notes

- **For Grey (R82 A):**
  - S9-28 has a done test. Its first term may need the owner.
  - Step 3's second part (the gates the floors made always true) and
    W-71's leftovers stay backlog.
- **Next ids:** C48.

## How Black checked

All on `main` at `8031813`, and BLUE-101 at #954's head `7bb1614`.

- **Code read:** `nopoolwide.go` (`carried`, `poolWideAsk`,
  `notePoolWide`) and the `forward.go` and `peer.go` changes; the
  hello floors; D517's `releasechain.go` and `release.go`; D518's
  `tipresend.go`; BLUE-101's `layersearch.go`.
- **The old rival claim:** two scratch tests (not committed), results
  above.
- `go vet ./...` passes.
- Plain `go test -count=1 ./...` at Go's default timeout passes
  (`pkg/p2p` 372 s, `pkg/cli` 112 s, `pkg/sim` 69 s).
- `go test -race -count=1 -timeout 20m ./pkg/p2p ./pkg/wire ./pkg/node`
  passes (`pkg/p2p` 490 s).
- On #954: `go test -race` of `TestBlue101*`, `TestBlue100*`,
  `TestD510*`, `TestD517*`, `TestD518*` and `TestC46LayersOnAHeldTip*`
  passes (11 tests).
