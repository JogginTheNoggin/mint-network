# RED-189: a batch ask copies and scans every release of the chain, so its cost grows with the chain's length

| Field | Value |
| --- | --- |
| Severity | Low. It slows the node and does not fork it. It matters only for a long explicit chain, and it is paced by the request budget |
| Label (triage) | **Backlog** (proposed). It is a speed and hardening issue: at today's chain lengths an attack costs a lot for little effect. Grey decides; Black may override |
| Status | fixed in Credit-series Round 35 Part A (D310) |
| Found | Credit-series Round 34 Part B, on `main` @ `cfaad4b` (#646/#647: D309, S6-05 batch asks, types 80/81) |
| Area | `pkg/p2p/batchask.go`: `batchReleases`, `handleBatchAsk` and `handleBatchReply`. `pkg/seriesver/seriesver.go`: `VersionsOf` |
| For Black | No consensus rule is touched |
| Tested | Partly. The by-number path was timed on a real explicit series. The versions path is from reading the code |

## What is wrong

`handleBatchAsk` builds the full list of what the node holds for the ask on every ask, and only then slices out the page asked for.

1. **By number, explicit chain:** `for _, r := range s.Releases()`. `Releases` copies the whole release list under the series lock (232 B per release) and then scans it for the serial.
2. **Versions:** `hd.VersionsOf(serial)` walks every `ver` the Holder holds, under `hd.mu`, and sorts the matches. The Holder holds every release of the running chain plus the rivals (`seriesver.New` adds each of `base.Releases()`), so this walk is also linear in the chain's length. `hd.mu` is the lock that `BatchOf` and `route` take for every item, so the walk holds up item routing while it runs.
3. **Paging:** each page asks again with a new `From`, and the node rebuilds the full list for each page.

A batch ask is charged to the request budget: 600 a minute per address, 10 a second. A peer, or several peers on different addresses, can ask for batch 1 of a long explicit chain as fast as that budget allows. Each ask copies and scans the whole chain.

## Measured

The throwaway internal test builds a real explicit series (`testutil.OpenChainParams`, one pool a batch) and times `batchReleases` for `BatchByNumber`, serial 1.

| Releases held | One ask | One peer at 10 asks/s |
| --- | --- | --- |
| 1,000 | 68 µs | 0.07% of a core |
| 10,000 | 1.17 ms (and a 2.3 MB allocation) | 1.2% of a core, 23 MB/s of garbage |

At 10,000 releases, 24 peers cost about a quarter of a core and about 550 MB/s of allocation. The code already plans for explicit chains past 4,096 releases (RED-153).

## Suggested fix (not implemented)

1. **By number:** look the release up directly. One way is a `Series.Release(k)` that indexes `st.releases` by serial; the explicit chain holds one release per batch, in order. That makes a by-number ask O(1) with no copy.
2. **Versions:** keep the Holder's versions indexed by batch serial, `map[uint64][]*ver`, updated where `vers` is. Then `VersionsOf` touches only that serial's versions. The order can be kept sorted on insert, or sorted once per call over those few.
3. **Test:** with 10,000 releases held, one by-number ask and one versions ask should each cost about what they cost with 10.

## Also checked this round

- **Request budget:** type 80 is charged as a request (`budgetKind` → `KindRequest`) before it is queued. A reply is one message of at most 8 releases plus a 21 B ask, so the amplification is at most about 8 releases per ask. `From` past the end gives an empty last page. A wrong `RequestID` or section is malformed, and every ask is charged first either way.
- **Paging loop (receiving side):** `askBatch` has no caller yet except the paging in `handleBatchReply`. Nothing opens a batch ask, so a peer has no open ask to answer and an unsolicited reply is ignored. Two notes for when asks are wired in:
  - A reply (type 81) is charged to the *replier's* request budget at this node, because `dispatch` charges every non-release type that is not a reply type. An honest peer answering this node's own paged asks spends its budget here and can be flagged `OverBudget`. Replies to asks this node opened should not be charged, as answers to its batch-of asks already are not (C15).
  - Paging goes on while a page brings a version `hd.Has` did not hold. A version that is checked but not held, for example one waiting on a previous version this node lacks, counts as fresh on every page, so a peer could page this node indefinitely by repeating it. Counting a version as fresh only if it is held after `handleRelease`, or capping the pages per ask chain (for example at `MaxBatchReply` × 16), closes that.
- **Marks:** each reply release adds one mark (capped at `answerCap`) and is taken through `handleRelease` as type 19, so it is checked in full and not rewarded or passed on. A release of another series, or of another batch than the ask named, is malformed.
