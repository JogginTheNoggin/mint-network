# Credit-series Round 22, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 22 as it stands for Part D:

- `main` at `9c8013f`:
  - #591: Round 21 merged. #587 (RED-180), #588 (ORANGE-077), #589
    (BLUE-072, D287) and Black's CREDIT-ROUND-21D.
  - #592: step 6g (D288). A node answers an ask for credit or pool
    entries from a peer at `credit-items` version 4 with the entry and
    the chain before it (at most 64 messages and 1 MiB). Each message
    names the asked hash as its `RequestID`. The asker takes those
    extras as requested data. Answers are sent as fast as the peer's
    send queue takes them, not paced.
- Red's PR #593 (RED-181: answers waiting for a slow reader each hold a
  goroutine and up to 1 MiB, so one peer pins about 600 MiB a minute).
- Orange's PR #594 (ORANGE-078). It measures step 6g. It also raises
  `maxAsked` to 4,096 and counts 256 bytes of overhead for each kept
  item, so a late host can catch up a long chain.
- Blue's PR #595 (BLUE-073, D289). Answers waiting for a slow reader go
  in one 4 MiB queue per peer, and a chain answer's extras must follow
  the chain.

**Result: 9 clear, 2 with a condition, 0 blocked. Nothing needs the
owner.**

- **Nothing here changes what is taken, judged or weighed.** Every
  entry, asked for or not, goes through `AddCreditEntry` or
  `AddPoolPage` as before. Only rewards, charging, forwarding and what
  a node sends in answer depend on the new code. Nodes with the same
  entries hold the same pools and weigh them the same way.
- **Step 6g makes catch-up 26 times faster** (ORANGE-078: a new entry
  reached the fourth late host in 0.96 s, against 25.1 s). That's FW 8's
  one-hop-at-a-time cost, measured in Round 19, largely gone.
- **RED-181 is memory, and #595 bounds it.** All waiting answers for a
  peer now share one queue of 4 MiB, drained by one goroutine, in
  order. What doesn't fit is dropped and asked for again (C8).
- **Condition C18, for the next wire step.** There are two parts:
  - **C18.1, extras that don't answer the ask.** An entry naming an open
    ask as its `RequestID` is taken as requested, so it is never passed
    on. With #595 the extras must form a chain, but the chain need not
    lead to the entry asked for. So a peer with an entry ask open can
    send up to 64 entries of some other chain marked this way. This
    node takes them and doesn't pass them on. When an honest peer
    pushes them later, they're `Known` and dropped. That's RED-179 and
    RED-180 again, for entries, where D285 and D287 don't reach.
    Entries spreading is how every node comes to count every pool's
    weight (SB 7.2, 8.1). It's a delay, not a fork.
  - **C18.2, catch-up past the wait bounds.** ORANGE-078 found that a
    host about 250 or more pool entries behind never caught up. The
    deepest entries of the walk were neither asked for nor kept, and
    the host before it passes on nothing it was answered (FW 8). #594
    moves the bound from a count (256) to bytes (`p2p.wait_mib`, 4 MiB
    by default, up to 64). Orange's P3 says a walk past the bytes still
    stalls. A pool history a node can't fetch at any depth is weight it
    can't count. The owner's rule is no depth limits, and no policy may
    make a heavier history unreachable. A node short of memory may fetch
    more slowly, but it must still get there.

  See C18.
- **#594 and #595 merge with no conflict** (`git merge-tree`).
- **Tests.** `go vet` passes on both code PR branches. The full suite
  passes on #594. On #595 it passes too, except that
  `TestBlue073AnswersToASlowReaderAreBounded` sometimes panics in
  `drainLater` (index out of range at `sendlater.go:95`). It failed once
  in 30 runs alone, and once in 5 full runs. The cause is the test, not
  the node: the test calls `p.dropLater()` while that peer's sender is
  still running, then starts a second sender. The node calls
  `dropLater` only from the sender itself, once the peer is gone. Fix
  the test before #595 merges (see Notes). With `-race`, `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p` pass on both. Black's step 2 id tests pass on both.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #591: #587, #588, #589 and CREDIT-ROUND-21D merged | clear | As reviewed in CREDIT-ROUND-21D |
| 2 | #592, D288: entry asks answered with the chain before the entry (64 messages, 1 MiB), `RequestID` set, `credit-items` version 4 | clear | Same entry byte forms, each checked at the asker as any pushed entry is. Peers at version 3 or lower still get the single entry. Unknown fields don't change validity |
| 3 | #592: an entry naming an open entry ask as its `RequestID` taken as requested (not rewarded, not passed on, not charged), at most 64 an ask | clear, with C18.1 | FW 8 for real answers. But nothing ties the extras to the entry asked for, so a peer can withhold entries from being passed on through this node. #595 narrows it (row 10). See C18.1 |
| 4 | #592: answers not paced (`sendRoomy`) | clear | Requested data spends none of the asker's budget. The memory a slow reader could pin (RED-181) is bounded by #595 |
| 5 | #592: one ask per chain (`chainSeen`, bounded, 2 minutes) | clear | An extra waiting on an earlier extra of the same answer is kept under a noted ask, not asked again. A dropped extra is still asked for |
| 6 | #593, RED-181 (finding only) | clear | Memory. Red asks for no rule |
| 7 | #594, ORANGE-078 P1: `maxAsked` 4,096; kept items bounded by bytes with 256 bytes of overhead each | clear, with C18.2 | Memory policy, and it lets a host catch up a chain of 1,000 in 3.4 s. But past the wait bytes the catch-up still stalls (P3). See C18.2 |
| 8 | #594: P2 (stop an answer at what the asker holds) and P3 (a walk past the wait bounds) as notes | clear | P2 is traffic. P3 is C18.2 |
| 9 | #595, BLUE-073, D289: one waiting queue per peer (4 MiB, one goroutine, in order); what doesn't fit is dropped | clear | Memory. A dropped answer is asked for again (C8). Nothing is judged on a peer's link speed |
| 10 | #595: a chain answer's extras of the asked kind must each name the one before as `Previous`; otherwise a push, charged | clear | Closes RED-181's uncharged repeats. It doesn't tie the chain to the asked entry, which D289 leaves open and C18.1 asks for |
| 11 | #594 and #595 merge cleanly | clear | Both touch `creditask.go` in different places |

## Condition C18: entries that don't answer the ask are still passed on, and catch-up reaches any depth (next wire step)

### C18.1: extras that don't answer the ask

**What happens now.** `chainAnswer` takes an entry as requested when
it names an open entry ask as its `RequestID`, up to 64 an ask. With
D289, entries of the asked kind must each build on the one before. But
the first is free, and the chain doesn't have to end at the entry asked
for. A requested entry is taken and not passed on (FW 8). If an honest
peer pushes the same entry later, it is `Known`, which is nothing and
not passed on either.

**Why it matters.** Credit and pool entries spreading is how every node
comes to count the weight of every pool (SB 7.2, 8.1). A peer this node
has an entry ask open to can hold up to 64 fresh entries back from this
node's other peers, and asks are common during catch-up. Those peers
still get the entries from their own links, so this is a delay, not a
fork. But it's the stall C17, RED-179 and RED-180 closed for releases,
now for entries.

**Condition.** In the next wire step, either:

1. **Hold the extras to the asked chain.** An extra is requested only if
   the answer's chain reaches the entry asked for: each entry of the
   asked kind names the one before as `Previous`, the asked entry is the
   last, and a pool ask's credit entries are named in the `Credits` of a
   pool entry on that chain. Extras the asked entry doesn't reach are
   pushes, and are announced (FW 4 to 7). Or:
2. **Withhold them the way releases are.** Note the entries taken as
   chain extras, with their sender, as D285 and D287 do. Another peer's
   unmarked push of one then announces it once.

**Test.** With an entry ask open to peer `r`, `r` sends a short chain of
entries unrelated to the asked one, each naming the ask as its
`RequestID`. They're taken, and peer `other` is sent them, either at
once (option 1) or once a third peer pushes them (option 2). A real
chain answer to the ask is taken and not passed on.

### C18.2: catch-up past the wait bounds

**What happens now.** A late host asks for the entry a pushed item
waits on. Each answer's oldest entry waits on the one before it and asks
again, and the others are kept under noted asks. The asks and kept items
are bounded per peer: on `main` by count (256), and with #594 by bytes
(`p2p.wait_mib`, default 4 MiB, ceiling 64). Once the bound is reached,
deeper entries are dropped. The chain's bottom then arrives, but what
was dropped above it isn't asked for again. The host before this one
passes on nothing it was answered (FW 8), and peers don't push old
entries again. ORANGE-078 measured a chain of 300 not arriving in 120 s
on `main`. With #594, the bound is the wait bytes, and P3 says the walk
past them still stalls.

**Why it matters.** A pool history this node can't fetch is weight it
can't count. Its selection may then differ from nodes that hold it,
until something new is pushed on top of that chain. That's a lack of
information, not a hard fork. But the owner's rule is no depth limits,
and no node policy may make a heavier history unreachable. A memory
bound may make catch-up slower, but it must not stop it.

**Condition.** In the next wire step:

1. **No stall at the bound.** When a walk of entries is stopped by this
   node's wait bounds, the node finishes the chain in later rounds. For
   example, it takes in the part it holds from the bottom up, then asks
   again from the lowest entry still missing, until the chain is taken.
   A forward ask (Orange's P3), pool paging (`WantPools`, C11), or any
   other way that reaches the whole chain, works too.
2. **Not charged.** As C16.2 says for releases, a walk the node stopped
   by its own bound charges the peer nothing.
3. **Test.** A late host whose `p2p.wait_mib` is 1 is pushed the newest
   entry of a pool chain whose entries total more than 1 MiB. It takes
   the whole chain and the pushed entry, and charges the peer nothing.

## Notes

- **Merging #594 and #595.** They merge cleanly, in either order.
- **#595's test flake.** In `TestBlue073AnswersToASlowReaderAreBounded`,
  wait for the first sender to end before the next part. For example,
  use a fresh `slowPeer` for each part, or close the first peer's `done`
  and wait until `laterBusy` is false. It would also be safer for
  `drainLater` to pop only if the message it sent is still at the front,
  so that a second sender can never index an empty queue. Neither is
  consensus.
- **Still to come:** C12.1 (a `Dropped` version stated heavier, also
  where a walk meets one), the chase of `Deferred` items and C13.2,
  asks for a batch's pools and for layers (C11 paging, which may also
  meet C18.2), and stated weights (G14.4).
- **Carried conditions:**
  - C1, C4, C13.1 and C14 to C17: met.
  - C3 and C13.2: next steps.
  - C5 to C7 and C9: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1 and C12.3: with stated weights.
  - C18: next wire step.

  All still hold.

## How Black checked

- Read #591 and #592 on `main` at `9c8013f`: D288, `pkg/wire`
  (`credit-items` version 4), `pkg/p2p/creditask.go` (`entryChains`,
  `chainAnswer`, `sawChainEntry`, `waitOn`, `unask`), `credititems.go`
  (`takeCreditItem`, the relay of requested items), `releasechain.go`
  (`sendRoomy`) and `peer.go`. Checked them against FW 4 to 8, G15.2,
  SB 7.2 and 8.1 to 8.4, D282, D285, D287, and C1 to C17.
- Read RED-181 (#593), ORANGE-078 (#594: `maxAsked`, `waitSize`,
  `maxWaiting`, and the stall it measured) and BLUE-073 with D289 (#595:
  `sendlater.go`, `chainAnswer` with `extraLast`).
- On #594 and #595: `go vet ./...` and `go test -count=1 ./...`, plus
  `-race` on `node`, `nodepolicy`, `store`, `tracking`, `wire`,
  `daemon`, `batchver`, `seriesver`, `series`, `poolentry`,
  `creditpool`, `creditchain`, `poolhist`, `tally`, `credit`, `engine`
  and `p2p`. Black's step 2 id tests ran again on both. `git merge-tree`
  of the two branches is clean. The #595 flake was run again: 4 more
  full `pkg/p2p` runs (one failed the same way) and
  `-count=30 -run TestBlue073AnswersToASlowReaderAreBounded` (one
  failure).
