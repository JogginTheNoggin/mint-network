# RED-128: A sender can keep the targeted top-up paging one entry a layer at a time, and the chase never ends or falls back to the walk

| Field | Value |
| --- | --- |
| Severity | Low (it costs the sender its own requests and holds one chase; it needs a sender whose newest hash is on this node's ledger) |
| Status | fixed |
| Found | Source Round 42 Part B, on `main` @ `480eba0` (D211: `topUpGaps`, `arrivalPage` in `pkg/p2p/chase.go`) |
| Area | `pkg/p2p/chase.go` (`topUpGaps`, `arrivalPage`, `progressMark`), `pkg/wire/messages.go` (`DecodeLayersByArrival`) |
| Fixed by | `claude/project-thread-ggo8dt` @ 5109a9e (BLUE-043) |
| For Black | Not a rule: the chase only changes which requests are made; every layer still goes through the engine. |

## What is wrong

D211 says the targeted top-up "stops once the node's computed weight beats the stated weight. If the gaps run out first, the walk of D121 follows: hints can make a chase shorter, never end it". For a sender that lies, neither end is reached:

1. The sender states, for one entry the node holds, a layer count `Total` of up to 4,294,967,295 and a weight above the node's own. The node asks for the newest layers of that entry (`want` = `Total` minus what it holds, at most `arrival_max`).
2. The sender answers with **one layer the node holds already**, at an arrival index one under the page before. The only rules on a page are: not more than asked for, it ends where the last began (`First + len <= g.first`), and its stat adds up (`checkStats`). A short page passes all three.
3. The node's own entry weight does not rise (the layer is held), `pg.First` is not 0, so `topUpGaps` pages again, `before` the layer it just got. Nothing in `progressMark` changes (`len(st.gaps)` and the other fields stay), no flag is raised (a held layer is no offence), and the pace limit only yields the turn: the chase comes back in the next window. The gap is never dropped, so the walk after the gaps is never reached either.

The sender decides the page sizes, so it needs `Total` pages at one layer each; `Total` is a number it chose.

## How I checked it

`pkg/p2p` test (throwaway, removed; copy kept with Red's notes): a node with six entries, a raw peer that lists `entry-weights` and `layers-by-arrival`, a notice with the node's own tip and a stated weight above its own, then answers: hash chain with its real hashes and one entry stat of 4,000,000,000 layers, and every layers by arrival request with one held nonce, the index going down by one:

```
in the run the node sent: hash-chain-request 1, layers-by-arrival-request 478
the pages went down from index 3999999999 to 3999999521
sender flags: 0
chase group: Waiting "requests to the sender paced"
```

478 requests are the default pace (480 a minute per peer); it would go on at that rate for the 4 billion pages. With 4,096 repeats of the held nonce in a page and the index going down by 4,096 each time, the same 478 pages were taken in under 2 s (2 s of CPU for the whole process, sender included), about 1 µs per repeated nonce: `takeLayers` calls `HandleLayerFrom` for a nonce held already, and a page may repeat a nonce.

## Suggested fix (Blue's call)

- A page that is short is false: it must hold `min(count asked, arrival_max floor of 16, the layers before the anchor)`, else `falseBranch` (an honest sender's own `arrival_max` is at least 16).
- Count pages without a layer new to this node: after a few (say 8) in a row, drop the gap and go on to the next, so the walk is reached. A node that already holds the layers need not see all of them.
- Cap the pages for one gap at about `Total / 16 + 2`, so a stated `Total` bounds the work, and refuse a page that repeats a nonce (`takeLayers` could stop at the first repeat).
- Put the gap's page count in `progressMark`, so a chase that only pages is slowed like a stalled one.

## Not tested

A sender with the real feature and honest stats (the targeted top-up test passes with them); the same through the walk fallback.

## Resolution

Fixed in BLUE-043 (D212). In `topUpGaps`, a page with fewer nonces than the least of the count asked, `minArrivalPage` (16, `p2p.arrival_max`'s floor) and the layers there are (the stated total, or the anchor's index when paging before one) is a false branch. `arrivalPage` refuses a page that repeats a nonce. Each gap counts the pages in a row that brought no layer new to this node; after 8 (`idleGapPages`) the gap is dropped and the chase moves on, so the walk is reached. The page cap and the `progressMark` count are not needed with these. `TestBlue043ArrivalPagingEnds` replays the finding with a raw sender: one held layer a page and a repeated nonce now end the chase after one page; 16 held layers a page hand the entry to the walk after 8. Before the fix each case paged 478 times in 30 s.
