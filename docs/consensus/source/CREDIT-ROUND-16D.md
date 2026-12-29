# Credit-series Round 16, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 16 as it stands for Part D:

- `main` at `1e2dfa9`:
  - #555: Round 15 merged. #552 (ORANGE-071), #553 (BLUE-066, D275) and
    Black's CREDIT-ROUND-15D.
  - #556: step 6a (D276). Peers push credit-series pool items to each
    other: wire types 15 (credit entry), 16 (pool entry) and 17 (leveled
    layer), sent only to peers that list the hello feature
    `credit-items`. Each item goes to the node's one home of that
    series' pools. Taken items are relayed. Only an item invalid in
    itself is an offence.
- Red's PR #557 (RED-174, RED-175). There are two findings:
  - a pushed minimum-strength layer flips close versions, and every
    flip reloads every node it reaches and overwrites earlier
    set-asides;
  - a failed switch write is charged to the peer as an invalid item.
- Orange's PR #558 (ORANGE-072). A pushed pool item spends its sender's
  budget only when it wasn't news. The inbox takes jobs from the front
  of the queue.
- Blue's PR #559 (BLUE-067, D277). It does three things:
  - a switch waits a fixed settle time first;
  - set-aside stores are never replaced;
  - a failed switch write is the node's own failure, not the item's.

**Result: 11 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **This is the first Credit-series code an outside peer can reach. It
  adds no rule.** The items' rules and weights are the design's (TE 4,
  SB 7). The node decodes them, routes them by pool id, and judges them
  with the checks already cleared in Rounds 8 to 15. The types are new
  wire messages under the approved design (G14.2), sent only to peers
  that list the feature. Older nodes ignore them as unknown types.
- **What only waits is never an offence (C8, C10, C11 on the push
  path).** An item that is `Unknown`, `Indexing`, `Missing` or
  `Deferred` is dropped. It gets no offence and no repeat count, and
  nothing is kept as seen. The node has no seen list for these items:
  the versions answer `Known` for what they hold, so the same item sent
  again once its batch or entries arrive is taken. Only
  `creditpool.Invalid` is an offence, and it judges the item's own
  bytes. A weak entry or layer fails on its own hash in every version.
- **RED-175 is a real bug on `main`, and #559 fixes it.** On `main` a
  local write failure during a switch comes back as the item's error.
  `handleCreditItem` then treats it as invalid and charges an offence to
  an honest peer that sent a valid, heavier item. That only happens on a
  broken node (full disk, read-only mount). But it penalises the peers
  with the heavier chain and blocks the switch until a restart. With
  #559 the switch error is kept apart, the item is judged alone, and
  the switch is retried. #559 should merge before any multi-node test of
  step 6a.
- **BLUE-067's settle time is a bounded delay.** The deadline is fixed
  when the first change is seen and is never pushed back, so a strictly
  heavier chain is run at most one settle time late: 10 s by default,
  with a 10-minute ceiling. It is not a depth limit or a refusal.
  Selection is unchanged. A start still switches at once.
- **Condition C15, for step 6b.** Every pushed item still goes through
  the per-peer message budget, and the first message over it in each
  window adds an `over-budget` offence. ORANGE-072 now charges only
  items that weren't news, and those are exactly the items that only
  wait. Until the asks of step 6b exist, a peer ahead of this node (one
  holding a batch it doesn't have yet) sends nothing but `Unknown`
  items. It can collect offences for that, so the node could cut off
  the peers best placed to bring it up to date. See C15.
- **Tests.** `go vet` and the full suite pass on both code PR branches.
  With `-race`, `node`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p` pass
  on both. Black's step 2 id tests pass on both, so the series, batch
  and pool ids are unchanged. #558 and #559 merge with no conflict.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #555: #552, #553 and CREDIT-ROUND-15D merged | clear | As reviewed in CREDIT-ROUND-15D |
| 2 | #556, D276: wire types 15 to 17, feature `credit-items` | clear | Bodies are the items' own byte forms, plus pool id ∥ layer for type 17. A batch layer sent as type 17 is malformed (a batch has no pool id). Sent only to peers that list the feature, in the series section. Unknown types are still ignored, so older nodes are unaffected |
| 3 | #556: a taken item is a first delivery and relayed to every other feature peer; a known one is nothing and not a repeat | clear | Relaying only what was taken spreads valid items. Not counting a known item as a repeat keeps peers that pass on the same history from being charged (C12.3) |
| 4 | #556: only `creditpool.Invalid` is an offence | clear (with #559 for local errors) | `Invalid` covers errors in the item itself, which are invalid in every version (Round 10, rows 6 to 8). On `main`, a local switch write error also reaches this path (RED-175). #559 fixes it (row 12) |
| 5 | #556: `Unknown`, `Indexing`, `Missing`, `Deferred`, or of a series not followed: dropped, no offence, no repeat, nothing seen-listed | clear (C8, C10.3, C11 met for pushes) | Taken when sent again once its batch or entries arrive. Without the asks (6b), a node waits on previous-before-next pushes and releases (FW 9.5, D266). That's a delay, not a refusal |
| 6 | #556: every pushed item spends the sender's message budget; the first over it in a window is an `over-budget` offence | clear, with C15 for 6b | A rate limit that drops over budget is node policy (D116, D121). But the offence also lands on a peer sending items that only wait, before the node has asked it for the batch they need. See C15 |
| 7 | #556: decode failures are `ErrMalformed` | clear | Byte forms are deterministic, so every node agrees which bodies are malformed |
| 8 | #557, RED-174 and RED-175 (findings only) | clear | Red asks for no rule and agrees that strictly heavier wins |
| 9 | #558, ORANGE-072: a pushed item spends budget only when not news; dispatch drops over budget without spending | clear (C15 applies) | A peer that relays what it took is never over the budget. One that sends repeats, unknown pool ids or layers on nothing held is held to it. No peer is charged more than on `main`, and peers passing news are charged less. The inbox change only changes how jobs leave the queue, not which or in what order |
| 10 | #559, D277: settle time before a switch (default 10 s, ceiling 10 min, deadline never pushed back) | clear | A strictly heavier chain is run at most one settle time late, whatever the selection does in the window. A start switches at once. No refusal, switch limit or depth limit. A delay is not a hard fork |
| 11 | #559: set-aside stores go to `void/BATCH/2/`, `3/` and so on, never over an earlier one | clear | Restores D271's promise that nothing is deleted. Void pools are fetched again as before (C7) |
| 12 | #559: a failed switch write goes in `SwitchErr`, not the item's error; the switch is retried by the next item | clear | The item is judged alone, so honest peers with the heavier chain are never charged for the node's disk. The series doesn't stay switching until a restart, so the heavier chain is run once the disk recovers |

## Condition C15: items that only wait don't count against the peer before the node asks (step 6b)

**What happens now.** Pushed pool items share the per-peer `entry` and
`layer` budgets. Over budget an item is dropped, and the first drop in
each budget window adds an `over-budget` offence (severity 1, kept an
hour). With ORANGE-072, only items that weren't news spend the budget.
Those are repeats, but also `Unknown`, `Indexing`, `Missing` and
`Deferred` items. The node has no way yet to ask for what an `Unknown`
item needs (`WantBatchOf` comes in 6b).

**Why it matters.** A node that is behind, missing the newest batch or a
rival version the network is weighing, receives that batch's pool items
as `Unknown`. They come from exactly the peers that hold it. Those
peers' items are all "not news" to this node, so they spend its budget.
Once over, the peers collect `over-budget` offences. Enough offences
cut a peer off. Then a lack of information would lead the node to drop
the peers that could repair it. SB 8.2 says a missing batch is only a
delay. C10 said a junk count may apply only after the sender's batch
chain has been asked for and taken in. C12.3 said no count may cut off
a peer stated heavier before the chase has asked it.

**Condition.** In step 6b (the asks):

1. **Ask before counting.** An `Unknown` item makes the node ask its
   sender (`WantBatchOf`, C10.1) before the item can count toward any
   offence. `Indexing` never counts. `Missing` asks for the entries in
   `Want`. `Deferred` goes to the chase (C6).
2. **Drop freely, offend only after asking.** Over budget, items that
   only wait may still be dropped. But they add no `over-budget` (or
   other) offence until the sender has been asked and its answer taken
   in, and the pool id is still unknown (C10.2).
3. **Same for repeats.** An item sent again only because the node
   dropped it while waiting is not a repeat offence.
4. **Test.** A node holding batches 0 to n gets a stream of pool items
   of batch n + 1 from a peer, past the budget. The node asks that peer
   for batch n + 1, takes it, takes the items when sent again, and
   charges the peer no offence.

Until 6b, a node behind can still catch up through pushed releases and
the items pushed after them. The over-budget offence is mild (severity
1, one per window, an hour). So this is a condition for 6b, not a
blocker now.

## Notes

- **Merge order.** #559 should go in before any multi-node test of step
  6a (row 12). #558 and #559 merge cleanly, in either order.
- **RED-174.2 (swap without a reload)** is speed. The settle time
  already bounds reloads to one per window and series.
- **Carried conditions:**
  - C1, C4, C13.1 and C14: met.
  - C3 and C13.2: unfollowed pools through the claim chase, step 6b and
    after.
  - C5 to C7 and C9: hold.
  - C8, C10 and C11: met on the push path, with C15 for the budget.
    Their ask parts (C10.1, C11 paging) come in 6b.
  - C12's wire parts: step 6b and after.

  All still hold.

## How Black checked

- Read #555 and #556 on `main` at `1e2dfa9`: D276,
  `pkg/wire/credititems.go`, `hello.go`, `pkg/p2p/credititems.go`, and
  `peer.go` (dispatch, `budgetKind`, handle). Checked them against TE 4,
  SB 7.2 to 7.4 and 8.1 to 8.4, FW 4 to 9, and C1 to C14. Checked the
  tracker's `Spend` and over-budget offence (`OverBudget`, severity 1,
  an hour).
- Read RED-174 and RED-175 (#557), ORANGE-072 (#558: `handleCreditItem`,
  `Tracker.Within`, the inbox), and BLUE-067 with D277 (#559:
  `switchVersions`, `settleLater`, `doSwitch`, `retrySwitch`,
  `setAsideDir`, `SwitchErr`).
- On #558 and #559: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `store`, `tracking`, `wire`, `daemon`, `batchver`,
  `seriesver`, `series`, `poolentry`, `creditpool`, `creditchain`,
  `poolhist`, `tally`, `credit`, `engine` and `p2p`. Black's step 2 id
  tests ran again on both. `git merge-tree` of the two branches is
  clean.
