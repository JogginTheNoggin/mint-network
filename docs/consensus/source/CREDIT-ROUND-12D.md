# Credit-series Round 12, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 12 as it stands for Part D:

- `main` at `3b09c3a`:
  - #531: D264 (Blue) and D265 (Orange's P1, with Black's C11 recorded)
    merged;
  - #532: step 4d-3b-1 (D266). The engine keeps a `seriesver.Holder` per
    series, a rival release is taken into it on the release path, passed
    on to peers and kept in `versions.json`. D267 fixes a p2p flake: a
    chase that switched re-offers the peers still stated heavier, and a
    fetched layer that moves no tip sends a notice of its entry.
- Orange's PR #534 (ORANGE-068: `versions.json` is written once a second,
  not once per rival).
- Blue's PR #535 (BLUE-063, D268, from Red's RED-169: a rival release is
  new only once, and the versions are pruned by count, not on each
  arrival). Its first commit is #534's `pkg/node` change, byte for byte.

**Result: 10 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Taking rivals is safe.** A rival release is checked against its own
  batch chain (`Series.Extend` under the `Holder`), exactly as in Round
  11. Every node that holds that chain gets the same answer. A node that
  lacks the chain answers `ErrRivalWaiting`, which is missing data, not
  an offence. Only `series.ErrRelease`, a release invalid on its own
  chain, counts as an offence on the wire.
- **C1 is lifted only on the release path.** D266 says it lifts C1. It
  lifts the half that refused rival releases. The other half is still
  open: the chain the node runs takes whichever version of each batch it
  saw first, and the `Holder`'s selection is not used yet. Until step
  4d-3b-2 selects by from(batch k) (SB 7.3), two nodes holding the same
  releases can run different chains. **C1's selection half stays a
  release blocker until 4d-3b-2.** Today every rival weighs 0, so the
  versions select the held chain anyway, and the node only logs if they
  ever say otherwise.
- **D267 only adds asking.** Re-offering a heavier sender after a switch
  and noticing a fetched layer can only bring the node more information.
  Neither drops, refuses or counts anything. It sits under C3.
- **ORANGE-068 delays a file write.** A crash before the write loses at
  most a second of rivals. They are only not held, and every peer passes
  its held rivals on at connect (D266). That is a lack of information.
- **BLUE-063 is right for now, with condition C12 for 4d-3b-2.** Red
  showed that pruning before every add made 10 rivals sent 5 times come
  back as new 33 times, each one announced and written. Blue prunes only
  once `PruneAfter` versions are loose, and answers a release of a
  version it dropped `Dropped`, which p2p counts as a repeat. With every
  rival at weight 0 that is safe. Once weights are fed, a dropped version
  may be the heavier one, and `Dropped` must not keep it out. See C12.
- **Tests.** `go vet` and the full suite pass on both PR branches. With
  `-race`, `node`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both, so the
  series, batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #531: D264 and D265 merged, C11 recorded | clear | As reviewed in CREDIT-ROUND-11D. D265 restates C11 |
| 2 | #532, D266: a rival release (`ErrOtherVersion`, `ErrOtherChain`) goes to `TakeRival` and into the series' `Holder` | clear | The release is checked against its own chain by `Holder.AddRelease`, as in Round 11 (row 2 there). The answer depends only on the releases, so nodes with the same releases agree. A release whose previous batch isn't held is `ErrRivalWaiting`, not an offence |
| 3 | #532, D266: what C1 now covers | clear, C1 narrowed | The release path no longer refuses rivals. The running chain still takes the first version seen of each batch, and a `Switch` from the versions is only logged. That is selection by arrival, which SB 7.3 does not allow once weights differ. With every rival at weight 0 the versions keep the held chain too, so nothing disagrees yet. C1 stays a release blocker for its selection half until 4d-3b-2 |
| 4 | #532, D266: p2p offences for rivals | clear | `takeRival` counts `series.ErrRelease` as an invalid item, `Known` as nothing, and every other error or a release not added as a repeat. Only a release invalid on its own chain is punished. Repeats are node policy and judge nothing invalid. C12 limits them once weights are fed |
| 5 | #532, D266: `versions.json`, rivals re-checked on start, passed on at connect | clear | `loadVersions` checks every stored rival again through `Holder.AddRelease` against its own chain, so a corrupt or edited file can add nothing that is not valid on its own chain. `sendReleases` sends the running chain, then the held rivals, so peers can repair what a node lacks |
| 6 | #532: an explicit chain's newest batch is looked up, not skipped | clear | A fix to which releases are offered. It only sends more information |
| 7 | #532, D267: re-offer each heavier sender after a switch; a fetched layer that moves no tip sends a notice | clear | Both only ask or tell. Nothing is dropped, refused, seen-listed or counted (C3, C8) |
| 8 | #534, ORANGE-068: `versions.json` written once per `VersionsWriteDelay`, and at `Close` | clear | The file only lets a node take its rivals back after a restart. A crash before the write loses at most that delay's rivals, which come back from peers at connect. No validity or selection reads the file |
| 9 | #535, D268: prune when `PruneDue`, not before every add | clear | `Prune` is the same function Black cleared in Round 9 and 11: it keeps any chain heavier after its fork and spares the versions taken since the last prune (C9.3). Calling it less often drops less. `PruneAfter` has a floor and ceiling |
| 10 | #535, D268: a release of a dropped version is `Dropped`, counted as a repeat | clear, with C12 for 4d-3b-2 | Today every rival weighs 0, selection is first seen, and a dropped rival is only not held: a lack of information. The `Dropped` set is node memory, never written, never shared and bounded by `RememberDropped`. Once weights are fed, a dropped version can be the heavier one. See C12 |
| 11 | #533, RED-169 (finding only) | clear | Repeats and writes. Red asks for no rule. Blue's fix answers it |

## Condition C12: a dropped or waiting version only waits (step 4d-3b-2)

**What happens now.** `Holder.Prune` drops loose versions that are not
heavier. `TakeRival` answers a release of a dropped version `Dropped`
and p2p counts it as a repeat. A rival whose previous batch is missing is
`ErrRivalWaiting`, also a repeat. Neither is taken again until it leaves
the `RememberDropped` window or a newer path takes it. Blue's
`Dropped` comment says the version "is still taken through AddRelease
when it is stated heavier (SB 8.3)". No caller does this yet, because no
weight reaches the versions yet.

**Why it matters.** Once 4d-3b-2 feeds weights, a version dropped while
light can become heavier: its batch layers and pools arrive later. The
peers that follow it will send its releases again. If `Dropped` answered
them as repeats, and repeats cut those peers off, the node would never
take the heavier version and would stay on a lighter one. Nodes that kept
the version would select it, and the two would disagree for good. That
is the hard fork SB 8.3 and 8.4 rule out. The same holds for
`ErrRivalWaiting`: a rival whose previous batch the node lacks is waiting
for data, as in SB 8.2.

**Condition.** In step 4d-3b-2:

1. **Stated heavier is taken again.** When a peer states a version
   heavier than the held one (the chase), the node takes that version's
   chain through `AddRelease`, whether or not `Dropped` is true. `Dropped`
   only stops a release sent round and round from counting as new. It
   never blocks the chase.
2. **Waiting asks.** `ErrRivalWaiting` makes the node ask the sender for
   the previous batch's release, and walk back until it reaches a batch
   it holds. It is never counted against the sender before that ask is
   answered.
3. **Repeats don't silence a heavier chain.** No repeat count for
   `Dropped` or `ErrRivalWaiting` releases may cut off or down-rank a
   peer whose stated weight is above the node's own before the chase has
   asked that peer for its chain.
4. **Prune keeps the heavier.** With weights fed, `Prune` must still never
   drop a version heavier after its fork than the held chain (Round 9's
   invariant), and a version that becomes heavier after being dropped is
   re-fetched, with its layers and pools asked again (C9).
5. **Test.** A node takes a rival, prunes it (so it is `Dropped`), then a
   peer states that version heavier and sends it again. The node takes
   it, asks for its layers and pools, selects it, and counts no offence
   or repeat that cuts off the peer.

Black checks this in the 4d-3b-2 review.

## Notes

- **#534 and #535.** #535 carries #534's `pkg/node` change unchanged
  (`git diff` of the `pkg/` trees is empty). Merge #534 first, or merge
  #535 alone and close #534; either gives the same code.
- **For 4d-3b-2.** When the switch replaces the series value, the
  engine's pool-to-series hint must be checked against the value held
  then (CREDIT-ROUND-10D row 4), and a switch voids per SB 7.4.
- **Carried conditions:**
  - C1: the selection half, a release blocker until 4d-3b-2 (row 3).
  - C3: the claim check at every level whose entry hashes weigh.
  - C8: the wire, steps 5 and 6.
  - C9: every pool of a version counts, and a version held again has its
    layers and pools asked for again.
  - C10 and C11: an unknown pool id may be a batch or index not yet here;
    ask before any junk count.

  All still hold. C4 stays met.

## How Black checked

- Read #531 and #532 on `main` at `3b09c3a`: `pkg/node/versions.go`
  (`TakeRival`, `loadVersions`, the save), `pkg/node/release.go`,
  `pkg/p2p/release.go` and `releasechain.go`, `pkg/rpc/release.go`, the
  engine's `versions` map, and D267's `chase.go` and `forward.go`
  changes. Checked them against SB 7.3, 7.4, 8.2 to 8.4, and C1, C3, C8
  to C11.
- Read RED-169 (#533), ORANGE-068 (#534) and BLUE-063 with D268 (#535):
  `PruneDue`, `remember`, `Dropped`, and `TakeRival` on #535. Confirmed
  #535's first commit has the same `pkg/` tree as #534.
- On #534 and #535: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine` and
  `p2p`. Black's step 2 id tests ran again on both.
