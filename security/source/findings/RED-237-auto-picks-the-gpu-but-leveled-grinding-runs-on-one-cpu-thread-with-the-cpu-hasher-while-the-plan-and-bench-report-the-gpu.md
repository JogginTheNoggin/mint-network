# RED-237: auto picks the GPU, but leveled grinding runs on one CPU thread with the CPU hasher, while the plan and bench report the GPU

| Field | Value |
| --- | --- |
| Severity | Low to medium. No fork, and no payment or claim goes wrong. But on any machine with a working OpenCL GPU, the default grind device (`auto`) does credit-path work (leveled layers, tip and pending jobs) on a single CPU goroutine with the scalar CPU hasher. That is slower than `-device cpu`, which runs every core but one. The plan says "gpu:0 has an opencl grinder", and `poon grind bench` measures the GPU's range search, so the operator is told the opposite of what happens |
| Label (triage) | **In-round** (proposed) for item 1's guard: this round (#1122 and #1129, D623 and D625) removed `Search`, `SearchContext` and `Chunk` from `engine.Grind`, so a GPU plan can no longer reach any engine grind. Backlog (Orange) for wiring a device's range search into `GrindLeveled`, as D625 already notes. Item 2 is in-round. Grey decides |
| Status | fixed |
| Fixed by | BLUE-115 (#1131, D626), merged in R105 A; the GPU search on the leveled path stays Orange backlog |
| Found | Source Round 104 Part B, on `main` 87f7db1 (#1129, D625) |
| Area | `pkg/grind/grind.go` `autoIndex` (lines 209 to 228), `Choose` and `defaultThreads` (lines 329 to 343), `Plan.Engine` (line 347); `pkg/grind/bench.go` `RunBench` (lines 46 to 50); `pkg/engine/leveled.go` `GrindLeveled`; `pkg/grind/lanes.go` (CPU SIMD `Search`); `pkg/poolentry/poolentry.go` lines 22 to 24 |
| For Black | Nothing: local grinding speed and docs. No verdict, weight or byte form |
| Tested | Scratch PoC in `pkg/grind` (not committed, removed after): a registry with a CPU (16 threads) and a GPU device whose grinder has a `Search`, as `opencl.go` registers it. `Choose(devs, id, "", 0)` gives device `gpu:0`, threads 1, reason "auto: gpu:0 has a opencl grinder for sha256", and `Plan.Engine(nil).Workers` = 1. `Choose(..., "cpu", 0)` gives threads 15, workers 15. By reading: `GrindLeveled` uses only `g.New` (the GPU grinder's `New` is `hash.GrinderFor`, the CPU hasher) and `g.Workers` |

## What is wrong

1. **The default device does credit-path work on one CPU thread.**
   - **Auto picks the GPU.** `autoIndex` ranks a non-fallback, non-CPU grinder highest (rank 3). On a machine where OpenCL lists a GPU, `auto` (the default for every job) chooses it.
   - **The plan gets one thread.** A GPU device has no `Threads`, so `defaultThreads` gives 1. `Plan.Engine` now returns `engine.Grind{New, Workers: 1, Tried}`. Since D625, `engine.Grind` has no `Search`, `SearchContext` or `Chunk`, so the plan's GPU search is dropped there.
   - **The search runs on the CPU.** `GrindLeveled` (tip jobs, `WorkLeveled`, `WorkBatchLayer`, bounty work) runs `g.Workers` goroutines of `g.New`. For the OpenCL grinder, `New` is `hash.GrinderFor(id)`, the CPU hasher. So the job hashes on one CPU core.
   - **The operator is told the GPU works.** `poon grind bench` still runs `p.search` (the GPU's range search) and reports that rate and its minute strength. The job's plan and its reason name the GPU. The real rate, in the job's `progress` events, is one CPU core's.
   - **The guards missed it.** Leveled grinding never used the range search; only the removed pool-wide `GrindLayer` did. So GPU grinding has done nothing for the credit path since the pool-wide work went (CO-04, D613). The R103 and R104 removals made that permanent without changing `auto` or the plan.
   - **The CPU's SIMD lanes are unused too.** `lanes.go` registers `Search` for the CPU, and that never reaches `GrindLeveled` either. That is only slower (Orange), not misleading, since the CPU plan keeps its threads.
2. **A stale comment.** `poolentry.go` lines 22 to 24 still say "The engine keeps pool-wide entries (pkg/entry) for older-style data until the tag's floor". `pkg/entry` went this round.

## Suggested fix (Red does not implement)

1. **Now (small).** Until a device's range search reaches leveled grinding, stop `auto` from choosing a device whose only advantage is a `Search`/`SearchContext` that the engine cannot use. Rank by `New` alone, so the CPU wins. Or make a GPU plan's `Engine()` say it falls back to the CPU and use the CPU's default threads. Make the plan's reason say so ("gpu:0's search does not reach leveled grinding; the CPU runs"), and have `bench` measure what the job will run, not the search.
2. **Backlog (Orange).** Give `GrindLeveled` a range-search path (the leveled prefix is `TagLayer ∥ level ∥ target`, so a search over nonces fits), and bring back `Search`/`Chunk` in `engine.Grind` for it. Measure GPU and lanes against the scalar hasher. Test on the owner's GPU machine only, as the project rules say.
3. **Comment.** Change `poolentry.go`'s package comment to say the pool-wide entries went with CO-12e (D625).

## Test to keep

- With a CPU and a GPU device whose grinder has only a `Search` the engine cannot use, `Choose(auto)` picks the CPU, or gives a plan whose `Engine().Workers` equals the CPU default and whose reason names the fallback.
- `RunBench` for a plan measures the path `GrindLeveled` runs.
