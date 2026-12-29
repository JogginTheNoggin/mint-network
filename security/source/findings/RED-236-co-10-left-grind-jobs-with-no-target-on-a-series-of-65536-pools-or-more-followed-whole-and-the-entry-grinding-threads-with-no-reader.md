# RED-236: CO-10 left grind jobs with no target on a series of 65,536 pools or more followed whole, and the entry-grinding threads with no reader

| Field | Value |
| --- | --- |
| Severity | Low. No fork, and no payment or claim goes wrong. A node that follows a series of `engine.ListAll` (65,536) pools or more whole gets no build or tip work from its grind jobs, because `ListedPools` lists none of that series' pools. The job sits idle with a wrong hint ("no followed pool matches ... follow the pool"). The other items are leftovers of the removed pool-wide entry grinding, against D596 |
| Label (triage) | **In-round** (proposed) for item 1, since this round's change (#1122, D623) made the gap permanent, though in practice it began when the pool-wide state stopped filling (CO-04, D613). In-round for item 2, as a leftover of this round. Item 3 is a note for CO-12e. Grey decides |
| Status | fixed |
| Fixed by | items 1 and 2 by BLUE-114 (#1125, D624); item 3 in R104 A (D625) |
| Found | Source Round 103 Part B, on `main` 47e0ee2 (#1122, D623) |
| Area | `pkg/engine/engine.go` `ListedPools` (lines 719 to 756); `pkg/grind/jobs.go` `targets` (line 958), `runner.pools` and `idle`; `pkg/p2p/host.go` lines 758 to 775; `docs/modules/p2p.md` lines 296 to 300; `pkg/engine/engine.go` `Grind.EntryWorkers` and `entryWorkers` (lines 1044 to 1056), `Origin.checksSeen` (line 76); `pkg/grind/grind.go` `Plan.entryThreads` (lines 246 to 248, 338 to 340, 354) |
| For Black | Nothing: which pools local grind jobs work on, and dead code. No verdict, weight or byte form. No policy refuses a heavier ledger |
| Tested | By reading and running tools. deadcode (v0.53.0) against 1e7c695: new unreachable `Grind.entryWorkers`, `Origin.checksSeen`, `layer.GrindSearchChunk`, `weight.OfHashes`, `sim.Sim.Pool` and `nodepolicy.Tightest` (used only by tests), plus all of `pkg/history`, `pkg/entry`, pool-wide `mempool.Pool` and `layer.Layer` (item 3). `git grep` finds `EntryWorkers` and `entryThreads` set but never read |

## What is wrong

1. **Grind jobs find no pools on a large series followed whole.**
   - `ListedPools` lists a whole series' pools only when it has fewer than `ListAll` pools. Above that it lists only pools followed by index or by batch. Before D623 it also listed "the pools in use", from the pool-wide state. D623 removed that clause and put nothing from the credit path in its place.
   - `grind.Manager.targets` walks `ListedPools()`. So a `pending` or `tip` job (`poon grind` build or work) on such a series has zero targets. `runner.pools` sets `noPools`, and `idle` says "no followed pool matches", "follow the pool (poon follow), or change -series and -pool", though the pool is followed.
   - The node's pending credit transactions in those pools are never built by its own jobs. Peers may still build them, so nothing is lost, but the node's own grind does nothing, and the hint sends the operator the wrong way.
   - `engine.md` says the same: "of a larger one only the pools followed by index or batch". Nothing says grind jobs then skip that series.
   - p2p's host has the same gap at start (`host.go` 771: "A large series followed whole is indexed by the pools in use, here those with state"). There it is filled later, when an item is kept or chased. `p2p.md` still says "pools with state at start".
2. **The entry-grinding threads are left over.** `engine.Grind.EntryWorkers` and its `entryWorkers()` were read only by the pool-wide `BuildEntryWith` (D208: "a GPU searches layers, and entries are ground on the CPU"). That function went this round. `grind.Plan.entryThreads` still sets `EntryWorkers` for every GPU plan, and nothing reads it. `Origin.checksSeen` ("entries and layers of this origin are dropped when already on the seen list") is also unreachable now.
3. **Note for CO-12e (R104).** deadcode now lists every function in `pkg/history`, `pkg/entry`, the pool-wide `mempool.Pool` and `layer.Layer`, beside `layer.GrindSearchChunk` and `weight.OfHashes`. These are S10 and S15, planned for CO-12e. `nodepolicy.Tightest` is production code reached only from tests (C51's sim test). Grey may keep it there on purpose, or move it beside the test.

## Suggested fix (Red does not implement)

1. **Large series.** Give `ListedPools`, or a grind-only list, a credit-path "in use" set for a series of `ListAll` pools or more followed whole: the pools whose credit pools hold a credit entry, a pool entry or a pending transaction (`CreditPools` and the set per credit know this). Or let `grind.targets` walk `EachFollowedPoolOf` for such a series and skip pools with nothing pending. Either way, make `idle`'s hint say the series is too large to list when that is the reason. Update `engine.md`, `p2p.md` and the host comment.
2. **Leftovers.** Remove `Grind.EntryWorkers`, `entryWorkers`, `Plan.entryThreads` and `Origin.checksSeen`, and the D208 comments that describe entry grinding.
3. **CO-12e.** Name `layer.GrindSearchChunk`, `weight.OfHashes` and `sim.Sim.Pool` in S10 or S15's row, so they go with the packages.

## Test to keep

- A node following whole a series of 65,536 pools, with one pending claim in pool 70,000: a `pending` grind job builds it, or says the series is too large to list.
- After the fix, deadcode lists none of `entryWorkers`, `checksSeen` or the `Plan.entryThreads` path.

## Resolution

Items 1 and 2 fixed in R103 Part C by BLUE-114 (D624): `engine.PoolsInUse` lists a large whole-followed series' pools in use on the credit path for grind jobs, status and p2p's start-up index, and the entry-grinding leftovers go. Item 3 went with CO-12e in R104 A (D625). The file's status was set with RED-238's records fix.
