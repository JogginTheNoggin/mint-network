# Credit-series Round 2, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 2 as it stands for Part D:

- `main` at `d3ea39c`: step 2 as merged (D235), with Grey's handling of
  Black's conditions C1 and C2 and the entry-hash chase rule;
- Blue's PR #475 (D236, BLUE-053, fixing RED-152 to RED-155);
- Orange's PR #474 (ORANGE-058: measurements, the prototyped weight
  tree fix, and three proposals not built).

**Result: 9 clear, 1 with a condition, 0 blocked. Nothing needs the
owner.**

- **C1 and C2 are handled as Black asked** in its pre-merge review
  ([CREDIT-ROUND-2.md](CREDIT-ROUND-2.md)). A rival batch version is
  refused and listed as a release blocker until step 4. A series that
  allows closed batches is not followed until step 3: it is unreadable
  to this build, not invalid, so no node rejects a ledger another node
  with the same rules accepts.
- **Blue's PR #475 is clear.** RED-155 now reads `max_witness_size`
  exactly as the definition states. A release on another chain is a
  repeat, not an offence. `p2p.held_releases` is a bounded node setting
  that only delays a release, never refuses one.
- **Orange's PR #474 is clear.** The in-place weight tree sums add the
  same weights in the same order. Proposals P2 and P3 change only what
  a node asks for, never what it accepts, and are clear if built, with
  one condition on P3 (see C3).
- **One condition, C3, on the chase rule.** Claimed entry hashes that
  aren't verified in the one claim request (past the reply's entry
  limit, or a large entry sent in parts) are dropped and count at the
  floor only. If the page's weight then doesn't beat the node's, the
  chase ends as "not heavier". A history that is heavier only by those
  claims stays unreached from that peer on every retry. That is node
  policy making a heavier history unreachable, which the owner's rules
  forbid. It is not a hard fork: two nodes with the same information
  still pick the same ledger. Orange's measurements confirm the cut
  (512 of 2,034 claims verified for a 4,100-entry run).
- **Tests.** `go vet` and the full suite pass on both PR branches. With
  `-race`, `series`, `node`, `p2p` and `nodepolicy` pass on PR #475, and
  `history` and `weight` pass on PR #474. Black's step 2 tests
  (`TestBlackCR2DefaultSeries`, `TestBlackCR2IssuerReuseAndWitnessTag`,
  `TestBlackCR2SerialEdge`) still pass on PR #475, so the default,
  testnet, batch and pool ids are unchanged.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | C1 on `main`: `ErrOtherVersion` | clear | A rival version of a batch is refused until step 4 builds versions (SB 3.5). It is listed as a release blocker, as Black asked, so no build that refuses versions is released |
| 2 | C2 on `main`: `nodepolicy.ErrClosedBatches` | clear | A series that allows closed batches is refused at follow time and wraps `series.ErrUnreadable`. This build reads no such ledger at all, so it can't disagree with a step 3 node about one. That is a lack of rules, not a split |
| 3 | Every entry hash weighs (G3.6) | clear | As in the pre-merge review. Orange measured it: harsh churn clusters agree sooner (median 33 s against 54 s), and the 64-node simulation settles payments in a third of the time |
| 4 | The chase's claim check (`verifyClaims`) | clear with condition C3 | Counting a listed hash at the floor until its entry hashes to it is node policy, and a lie is shown false. But claims that the one request leaves unverified are dropped, which can leave a heavier history unreached (C3) |
| 5 | PR #475: RED-155, `MaxWitnessSize` | clear | Before, any limit past 2^31 − 1 was read as no limit, so a witness the definition refuses could pass. Now only `2^64 − 1` or a limit past `math.MaxInt` reads as none. A witness's size is an `int`, so no witness can reach a limit past `math.MaxInt` on any platform, and the reading is the definition's on 32-bit and 64-bit builds alike. This makes builds agree with the definition. No release had the old reading |
| 6 | PR #475: `ErrOtherChain` | clear | A release whose previous batch isn't the one this node holds is counted as a repeat, not an offence. The sender may hold a chain this node doesn't have yet. Refusing to punish it keeps the node open to that chain (no node may punish what it can't yet judge) |
| 7 | PR #475: `p2p.held_releases` and the release queue | clear | `BoundHeldReleases` is 64 to 1,048,576 (default 4,096), with 4 per batch number, 64 MiB and a run of 1,024. A release dropped to make room is sent again on the next connect, so the bound only delays. No release is ever refused for it. Note for Red below |
| 8 | PR #475: `TakeReleaseContext`, `SaveReleases`, the witness check count | clear | Node files and counters. Each release still goes through the full batch check (SB 3.3) before it counts |
| 9 | PR #474 P1: in-place weight tree sums (`fenwick`, `Sum.AddSum`) | clear | Each tree node owns its `weight.Sum`, and `AddSum` adds into it without sharing the other's digits. The tree's total is still an immutable `weight.Weight`. The same weights are added in the same order, so every total is exactly the one before. `history` and `weight` pass with `-race` |
| 10 | PR #474 P2, P3, P4 (not built) | clear, with C3 on P3 | P2 (keep the entries the claim check fetched) and P3 (ask for no more claims than can come back, heaviest few first) change only what a node asks a peer for. P4 is a benchmark. Whoever builds P3 must keep asking while unverified claims could still beat, which is C3 |

## Condition C3: a heavier history must stay reachable through the claim check

**What happens now.** `verifyClaims` sorts the page's claims heaviest
first, caps them at the hash limit (4,096) and sends one `EntriesReq`.
The reply holds at most the entry limit (512). Large entries are sent
in parts and skipped. Every claim not verified in that one reply is
dropped (`st.claims = nil`) and counts at the floor only. When the
listing is complete and the total still doesn't beat the node's work,
the chase ends with `nowhere("provisional work … does not beat …")`.

**Why it matters.** Suppose a peer holds a history heavier than the
node's only because of entry hashes past the first 512 claims on a page,
or because of large entries. The node never checks them, so it never
sees that weight. Every later chase of that peer does the same thing,
so the history is never reached from it. The node has every means to
get the information and policy stops it. The owner's rules say no node
policy may make a heavier history unacceptable or unreachable, so this
needs fixing.

It is not a hard fork in the owner's sense. Two nodes with the same
information still decide the same heavier ledger. And with the default
series the gap is narrow. The heaviest claims are checked first, and
hash strengths have a heavy tail, so the first 512 hold most of the
claimed weight. But the rule must hold for every series and every
margin.

**Condition.** When the listing is complete (or the chase would
otherwise end as not heavier), and the claims not yet verified, counted
at what they claim, would make the work beat the node's, the chase must
not end there. It must do one of these:

- keep the unverified claims and ask for them in further requests,
  heaviest first, until the work beats or no claims are left. Large
  entries go through the large-entry path. Progress still holds at most
  a page of claims, so the memory bound doesn't change;
- or fall back to fetching those entries in order, as the history fetch
  does, where each entry is checked whole.

Pacing, time slices and the request budget may make this slower. That
is fine: slowness is not a fork, and a yielded chase comes back. What
must not happen is a final "not heavier" while claims that could beat
are still unchecked.

A falsely claimed hash still shows the listing false, as now, so the
fix gives a liar nothing: each further request costs the sender the
entries it claimed.

**When.** Before the tag, and best built together with Orange's P2 and
P3. Grey may fold it into step 3 or a Blue fix. Black checks it in the
next Part D. Orange's harness (`orange-cs-r2`) already has a run that
shows the cut (4,100 bare entries: 2,034 claims asked, 512 verified). A
test like it should reach a rival heavier only by the claims past
the first 512.

## Notes

- **For Red (PR #475).** A peer that lies can fill the 4 slots for one
  batch number with releases that later fail, and delay an honest
  release of that number until the next connect. That costs time only,
  and a release with a false witness counts against its sender. Red may
  want a test that an honest release still arrives after a flood.
- **For step 3 and G14.3.** When batch requests are built, a node must
  be able to ask any peer for any missing batch release by number. Then
  a dropped or delayed release never depends on one peer resending it.
- **For step 4 (Orange's P4).** `BenchmarkSwitch` at depth 10 and 100
  fails its own setup now that entry hashes weigh. O4.1 needs it, so
  P4 should land before step 4.
- **Orange's measurements.** A layer on an old entry cost 38% more after
  step 2 (every entry now has a non-zero weight). P1 brings it back to
  1.33 µs. The new step 2 costs (series id 2.3 µs, batch check 63 µs,
  all implied batches 0.51 ms) are well inside O11.1 and O11.3.

## How Black checked

- Read `main` at `d3ea39c` for C1, C2 and the claim check (`list`,
  `verifyClaims` and the work loop in `pkg/p2p/chase.go`).
- Read the diffs of PR #475 (`pkg/series`, `pkg/nodepolicy`,
  `pkg/p2p/releasechain.go`, `pkg/node/release.go`) and PR #474
  (`pkg/history/fenwick.go`, `pkg/weight`), and Orange's proposals
  document.
- On each PR branch: `go vet ./pkg/...` and `go test -count=1 ./...`.
  With `-race`: `series`, `node`, `p2p`, `nodepolicy` (PR #475) and
  `history`, `weight` (PR #474). All pass.
- Black's step 2 tests run again on PR #475. All pass.
