# BLUE-115: grind auto picks what the engine runs; a GPU plan uses the CPU's cores; bench measures the jobs' path

| Field | Value |
| --- | --- |
| Fixes | RED-237 (in-round guard) |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `87f7db1` (Source round 104 Part A, CO-12e, D625) |
| Decisions | D626 |

## Summary

With a working OpenCL GPU, `grind` device `auto` picked the GPU, but leveled grinding (`engine.GrindLeveled` through `Plan.Engine`) runs only the plan's hasher, which for the OpenCL grinder is the CPU's, on `Plan.Threads` workers, which for a GPU defaulted to 1. Default jobs ran on one CPU core while the plan's reason named the GPU and `poon grind bench` reported the GPU search's rate.

1. **`Grinder.HostNew`** marks a grinder whose `New` hashes on the CPU; the OpenCL grinder sets it.
2. **Auto** ranks: a non-CPU fast grinder hashing on its device, then the CPU's fast grinder, then a `HostNew` grinder, then a generic one. With a GPU, auto picks the CPU (and `auto_for` moves to the CPU).
3. **Asking for the GPU** gives a plan whose threads default to the CPU's (the listed CPU's every core but one, else the machine's), capped by the CPU's cores, and whose reason adds "its search does not reach leveled grinding yet, so the CPU runs its hasher on N threads".
4. **Bench** always grinds with the plan's hasher on its threads (`layer.GrindWith`), never the grinder's search.
5. **Stale comment:** `pkg/poolentry`'s package comment stops saying the engine keeps pool-wide entries (gone with CO-12e, D625).
6. Docs: `grind.md` (GPU grinder, auto order, threads, bench, tests), the `Grinder` and `Plan` comments.

Not done: the GPU search on the leveled path, which is Orange's backlog. `Plan.search` and `chunk` stay for it.

## Tests

- `grind.TestBlue115AutoPicksWhatTheEngineRuns` (new): a CPU with 8 cores and a GPU with a `HostNew` grinder. `auto_for` is on the CPU only; auto picks `cpu`/`cpu-midstate` on 7 threads; asking for `gpu:0` gives 7 threads, `Engine(nil).Workers` 7 and the reason names the CPU fallback; 20 threads are capped at the CPU's 8; with no CPU listed, a 5-core machine gives 4. With `HostNew` ignored in auto it fails (auto picks the GPU); with the CPU fallback off it fails (1 thread).
- `grind.TestBlue115BenchMeasuresTheEnginePath` (new): bench on the GPU plan calls the GPU search 0 times and the plan's hasher many times. With the old search branch back it fails.
- `TestAnotherDevice` (a device whose grinder hashes on the device) still picks that device.
