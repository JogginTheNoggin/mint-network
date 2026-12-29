# Credit-series Round 66, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 66. Red found nothing new and
verified RED-211 fixed, so there was no Part C. Orange didn't run. White
was called for the new node.json `build` section and reviewed it in
#787.

- `main` at `ee860f8` (#783 to #786):
  - **D366 (BLUE-096) merged** as Black read it in R65 D (C39 met).
  - **D367 (S8-03):** the building choices. A node.json `build`
    section (`off`, `no_credit_entries`, `no_pool_entries`, `for`
    with `pools` and `credits`, and `rivals`: `transactions` by
    default, or `weight` or `first-seen`). Every rule ranks first by
    the node's held pending payments and ends on first seen.
  - **D368 (S8-15):** `poon build credit|pool` and `poon work -level
    -target`, with the RPC writes `POST /v1/build/credit`,
    `/v1/build/pool` and `/v1/work/leveled`.
  - Rainbow's handover notes (#784, #785), docs only.
- No wire or stored-format change beyond node.json (White, #787).

**Result: 5 clear, 1 clear with a condition (C40, for R67 A), 0
blocked. Nothing needs the owner.**

- **S8-03 meets its done test (S7-06's, unchanged).**

  | Done test | Shown by |
  | --- | --- |
  | A node set to build for pool P builds only for P | `TestS803ANodeSetToBuildForPoolPBuildsOnlyForP` (pools, credits, another series, `off`) |
  | Given two rival credit entries for one head, it builds on the one the rule picks | `TestS803RivalRulesRankHeldFirst` |
  | A peer's heavier history still wins (C9) | `TestS803ARuleNeverOutweighsAHeavierPeerHistory`; with building off, a peer's pool entry for an unbuilt pool is still taken and selected |
  | A peer can't steer the choice with stated weights (RK6.3) | `weight` reads `own(m)`, the weight the node counts from layers it holds and checked; nothing stated is read |
  | No advantage for the node's own items (R63 D amendment 3) | No rule reads the sender |

- **The settings choose only what this node builds and names (G17.4).**
  Taking, keeping, passing on and selection are unchanged. No setting
  refuses a heavier history, and none limits by depth. There is no build
  timer: the owner builds on request.
- **C39's first key holds under every rule.** A payment this node holds
  pending outranks any rival that leaves it out, whatever the rule.
- **The RPC writes go through the same paths.** `Node.BuildCredit` and
  `BuildPool` pick the credit or pool under the series' selected batch
  version, then run the build settings, the builder and the full checks a
  peer's item has. `/v1/work/leveled` is `WorkLeveled` (R65 D). Inputs
  are bounded and unknown fields refused (RK13.2). The view token opens
  GET only, so these POSTs need the full token.

## C40 (new, for R67 A): an empty entry never beats a paying one, under every rule

C39 kept C38's property, that an empty credit entry never beats a paying
one. Under two of D367's rules it no longer holds when no rival includes
a payment this node holds:

- **`first-seen`** sets the transaction count to 0. A stranger's empty
  entry (no key needed) that arrives first is named over a paying one.
  That is RED-210's case, for payments this node doesn't hold.
- **`weight`** ranks `own(m)` before the transaction count. A few layers
  ground on an empty entry beat a paying entry with less counted weight.

It's node policy, not a fork: the default rule (`transactions`) keeps the
property, and a heavier history is selected whatever this node names.
But S8-03 had to keep C39 with its properties. Under Rainbow's step 6
rule, a gap found with no Part C left becomes a condition for the next
Part A.

**C40:** in `PlanPoolEntryBy`, after the held count, rank a paying entry
over an empty one (`worth`) under every rule. Then apply the rule's own
key (weight, transaction count, or nothing for `first-seen`), then
`pendSeq`. Paths: `PlanPoolEntryBy`, under all three rules. The held-first,
owner-blind and nothing-stated properties stay. Test: under each rule,
an empty entry seen first, or carrying more counted weight, against a
paying entry with no held payment, and the paying one is named.
`TestS803RivalRulesRankHeldFirst` and the BLUE-095 and BLUE-096 tests
still pass. Black told Grey before this review.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | D366, BLUE-096 merged | clear | As read in R65 D; C39 met |
| 2 | D367, the `build` settings and scope | clear | Only what this node builds; with building off, a peer's items are still taken and selected |
| 3 | D367, the rival rules | **clear with a condition (C40)** | Held first under every rule; an empty entry can beat a paying one under `first-seen` and `weight` |
| 4 | D368, S8-15 commands and RPC writes | clear | Same build settings, builder and full checks; inputs bounded; POST needs the full token |
| 5 | #784, #785 | clear | Docs |
| 6 | White's #787 (W-65, W-66) | noted | Compatibility and robustness. W-66's fallback to the default rule is fine for consensus |

## Notes

- **For Grey (R67 A):** C40 as above. Also S8-03's whole-step part goes
  in S8-21, with `build.rivals` set to each rule.
- **Carried:** C5, C7, C9 and C12.3 hold. C36 applies only if ORANGE-085
  P2 is adopted. C40 is open. Every other condition is met.

## How Black checked

- Read #786 on `main` at `ee860f8`: D366 to D368;
  `creditpool.PlanPoolEntryBy` and `rank`, `pkg/engine/builder.go`,
  `pkg/node/builder.go`, `nodepolicy.Build`, `pkg/rpc/creditbuild.go` and
  the RPC token check; the S8-03 and S8-15 tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass. `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine`, `p2p`,
  `mempool`, `cli`, `registry`, `grind`, `wallet` and `rpc`. The S803,
  S815, S802, BLUE-095 and BLUE-096 tests pass 5 runs under `-race`.
- Eight fuzzers (`FuzzScopeList`, `FuzzScope5Header`, `FuzzSection5`,
  `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`, `FuzzBatch`, and
  `credit`'s `FuzzDecode`) ran 30 s each with no failures.
- C18.2: `TestOrange079Catchup` and `TestOrange079Fan` (`ORANGE079=1`, a
  chain of 1,000 at 8 KiB, 25 ms each way) took 2.10 s and 2.27 MB with
  one peer, and 2.09 s and 2.28 MB with three.
- Deep histories: in `TestOrange083Adoption` (`ORANGE083=1`,
  `O83_LIGHT=1000`, `O83_N=1258`, revert budget 1), the heavier rival
  from the pool root was selected in 1.23 s.
