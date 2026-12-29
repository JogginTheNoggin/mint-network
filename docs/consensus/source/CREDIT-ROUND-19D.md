# Credit-series Round 19, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 19 as it stands for Part D:

- `main` at `a611a24`:
  - #573: Round 18 merged. #570 (ORANGE-074), #571 (BLUE-069, D281,
    merged with #570 in `creditask.go` as Black advised) and Black's
    CREDIT-ROUND-18D.
  - #574: step 6d (D282). It does four things:
    - entries a node asked a peer for are taken but not passed on (G15.2,
      FW 8);
    - rival releases taken while an ask to their peer is fresh are
      treated as answers, so they aren't announced;
    - a walk stopped by the node's own bounds charges nobody (Black's
      Round 18 note);
    - `p2p.wait_mib` and `p2p.wait_total_mib` become node.json settings.
- Red's PR #575 (RED-178: an item handled while its peer disconnects
  leaked its bytes into the node-wide wait total).
- Orange's PR #576 (ORANGE-075). Items waiting on a batch-of ask are
  taken before the ask is forgotten. A copy sent again of an item taken
  from waits isn't a repeat.
- Blue's PR #577 (BLUE-070, D283: a peer that's gone keeps nothing
  waiting).

**Result: 11 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **Requested entries are no longer relayed, as the design says (FW 8).**
  Pushed entries are still relayed by every node that takes them, so
  each entry spreads from its first holder. A node behind catches up
  through asks, one hop at a time (ORANGE-075 measures this). That's a
  delay, not a refusal.
- **Black's Round 18 note is built.** A walk the node stopped by its own
  `walkMax`, `walkBytesMax` or `maxAsked` counts as fresh until its kept
  releases expire, so the peer isn't charged.
  `TestWalkStoppedByOwnBoundIsNotCharged` covers it.
- **Condition C17, for the next wire step.** Every rival release taken
  from a peer while an ask to it is fresh is now treated as an answer,
  so it isn't announced. D282 says an answer can't be told from a push
  by the release alone. But a new rival the peer pushed on its own in
  that window is then never passed on by this node. Other nodes still
  get it from their own peers and on connect, so this delays, it doesn't
  fork. Still, rivals spreading is how every node comes to weigh the
  heavier version (D266, SB 8.3), and a node may be the only path to
  some of its peers. Walk answers can be matched exactly, and batch-of
  answers can be matched by the chain they walk. See C17.
- **BLUE-070 and ORANGE-075 are memory and retry policy.** A peer that's
  gone keeps no waiting bytes and opens no asks. Retaken items go
  through the same checks, and a resent copy of a retaken item isn't
  charged as a repeat (C8, C15.3).
- **The settings are node policy with floors and ceilings.**
  `p2p.wait_mib` is 1 to 64 (default 4) and `p2p.wait_total_mib` is 1
  to 1,024 (default 64). Neither changes what is valid or heavier.
- **#576 and #577 conflict only in `pkg/p2p/peer.go`** (new `peer`
  fields side by side). Keep both. No consensus difference.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #573: #570, #571 and CREDIT-ROUND-18D merged | clear | As reviewed in CREDIT-ROUND-18D, merged as Black advised |
| 2 | #574, D282: requested credit and pool entries taken, not rewarded, not passed on | clear | FW 8 and G15.2: requested data is never forwarded. Pushed entries, and pushed items kept waiting and taken again, are still passed on, so every entry spreads from the nodes that were pushed it |
| 3 | #574: rival releases from a peer with a fresh batch-of or walk ask, and releases kept by a walk, taken as answers and not announced | clear, with C17 | Taking them is unchanged: each is checked against its own chain. Not announcing a release that was asked for follows FW 8. But a rival pushed in the same window isn't announced either. See C17 |
| 4 | #574: a walk stopped by the node's own bounds counts as fresh until its kept releases expire | clear (Round 18 note 1 met) | An honest peer isn't charged for what this node chose not to keep. A walk the peer leaves unanswered is still charged after 30 s, as C16.2 says |
| 5 | #574: `p2p.wait_mib` (1 to 64) and `p2p.wait_total_mib` (1 to 1,024) | clear | BLUE-069's budgets as settings with a floor and ceiling. Memory only |
| 6 | #574: ORANGE-074 P4, answers encoded once | clear | Same bytes, encoded once |
| 7 | #575, RED-178 (finding only) | clear | Memory. Red asks for no rule |
| 8 | #576, ORANGE-075: waits under a batch-of ask taken before the ask is forgotten | clear | Otherwise BLUE-069's drop-with-ask would drop them first. They go through the same checks and are never charged |
| 9 | #576: a resent copy of an item taken from waits isn't charged | clear | It's what C8 asks a sender to do. It's not a repeat (C15.3) |
| 10 | #576: one-hop-at-a-time catch-up measured | clear | The cost of FW 8, a delay. Nothing is refused or judged |
| 11 | #577, BLUE-070, D283: a peer marked `gone` under its lock on disconnect; nothing kept or asked for it after | clear | Memory only. Other peers' waiting items are no longer squeezed out by bytes nothing gives back |
| 12 | #576 and #577 conflict in `pkg/p2p/peer.go` | clear | Both add `peer` fields: keep both |

## Condition C17: a rival pushed during an ask window is still passed on (next wire step)

**What happens now.** `takeRivalOne` treats every rival release from a
peer as requested when a batch-of or walk ask to that peer is under
30 s old, or when a walk kept the release. A requested release is taken
but not announced. A rival the peer pushed on its own in that window,
because it just took it, is taken here but not passed on.

**Why it matters.** Rival releases spreading is how every node comes to
hold, and weigh, the versions the network is building (D266, SB 8.3).
The peer that pushed it also pushes it to its other peers, and every
peer sends its held rivals on connect, so most nodes still get it. But
a node that is the only link to some of its peers holds the version
back from them until they reconnect. During a busy catch-up, a node may
have asks open to its best peers most of the time, so many fresh
rivals could stall at it. That's a delay, not a fork. But it's the kind
of delay that keeps nodes weighing different versions for longer than
they need to.

**Condition.** In the next wire step:

1. **Answer means asked for.** A release is requested only if:
   - it is the batch a walk asked for by id, or a release kept by a
     walk; or
   - it lies on the chain from the batch holding a pool id this node
     asked for back to a batch it held (a batch-of answer); or
   - it is one of the answer releases already counted against the ask
     (`answerCredit`).

   Any other rival taken from that peer is a push. It is a first
   delivery and is announced to other peers (FW 4 to 7).
2. **Don't charge a push either way.** A rival pushed during the window
   still spends no entry budget and isn't a repeat, as now (C15.3).
   Only its forwarding changes.
3. **Test.** A peer has a batch-of ask open from this node and pushes an
   unrelated new rival release. This node takes it and announces it to
   its other peers. A release that answers the ask isn't announced.

## Notes

- **Merging #576 and #577.** The only conflict is the `peer` struct in
  `pkg/p2p/peer.go`. Keep both sets of fields.
- **Still to come:** C12.1 (a `Dropped` version stated heavier, also
  where a walk meets one), the chase of `Deferred` items and C13.2,
  asks for a batch's pools and for layers, and stated weights (G14.4).
- **Carried conditions:**
  - C1, C4, C13.1 and C14 to C16: met.
  - C3 and C13.2: next steps.
  - C5 to C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.

  All still hold.

## How Black checked

- Read #573 and #574 on `main` at `a611a24`: D282,
  `pkg/p2p/credititems.go`, `release.go` (`takeRival`, `takeRivalOne`
  with `requested`), `rivalwalk.go` (`walkingLocked`, `walkStopped`),
  `creditask.go`, `policy.go`, and `pkg/nodepolicy` (`BoundWaitMiB`,
  `BoundWaitTotalMiB`). Checked them against FW 4 to 8, G15.2, SB 8.2 to
  8.4, D266, and C1 to C16.
- Read RED-178 (#575), ORANGE-075 (#576: `retake`, `retookLately`) and
  BLUE-070 with D283 (#577: `leaveLocked`, `gone`).
- On #576 and #577: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both. `git merge-tree`
  shows the one conflict in `pkg/p2p/peer.go`.
