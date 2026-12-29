# RED-147: `poon sim` (the in-memory scenarios) still ignores Ctrl-C and SIGTERM, and at high floors a run never ends

| Field | Value |
| --- | --- |
| Severity | Low (a local tool; it holds a CPU until killed with `kill -9`) |
| Status | fixed |
| Found | Source Round 49 Part B, on `main` @ `5b9e3b0` (D223/D225: `simCmd`, `autoTries`, `attack` in `pkg/cli/sim.go`) |
| Area | `pkg/cli/sim.go`, `pkg/sim` |
| Fixed by | n/a |
| Fixed by | `claude/project-thread-ggo8dt` @ daa962f (BLUE-050) |
| For Black | Not a rule. |

## What is wrong

RED-142's fix gave `poon sim cluster` the command's context. The in-memory scenarios (`load`, `partition`, `attack`, `sizing`, `churn`) still never look at it. The floor flags take up to 256, and `-tries 0` (auto) grows as `2^floor / builders` per work period, ground for real. So from about 30 bits up a run takes hours or never ends, and an interrupt or `timeout`'s SIGTERM is caught by `cmd/poon` and ignored.

Also, `attack`'s automatic threshold is `Builders × Tries × (60 s / WorkEvery)` in `uint64`. With auto tries at floors of 59 and up, or a large `-tries`, it wraps (to 0 at 63 and up with 4 builders). Runs with those settings never finish today, so the wrapped threshold is not seen yet. It would be once runs can be stopped or are faster.

## How I checked it

```
timeout 60 poon sim attack -series testnet-quick -min-layer-strength 40 -runs 1
  -> still running at 5 min 20 s, 99% CPU, after timeout's SIGTERM at 60 s; stopped with kill -9
timeout -s KILL 40 poon sim attack -series testnet-quick -min-layer-strength 64 -runs 1
  -> no result in 40 s (killed)
```

## Suggested fix (Blue's call)

- Pass the command's context into the scenarios (`sim.Load` and the rest take a `context.Context`, and the event loop checks it each step). On cancel, write the partial report with `"interrupted": true`, as the cluster now does.
- Refuse floors a run cannot reach in its duration (or warn), and cap auto tries.
- Compute the threshold with overflow checks (or in `weight` arithmetic), and refuse settings where it wraps.

## Resolution

Fixed in BLUE-050 (D226). `sim.Config.Ctx` and `sim.Net.Ctx` stop the event loop and the build and layer searches; `poon sim` passes the command's context, writes the partial result with `"interrupted": true` and exits 1. `-threshold auto` is overflow-checked and refused past 2^64 credits. Refusing unreachable floors was not done (the interrupt and D224's "vacuous" cover it). `TestBlue050SimInterrupt` and `TestBlue050AttackThresholdWrapRefused` replay the finding.
