# RED-143: The simulator and the cluster report agreement and conservation, and exit 0, when nothing was built or settled

| Field | Value |
| --- | --- |
| Severity | Low (a test passes without testing anything; someone reading `"agree": true` trusts a run that never ran) |
| Status | fixed |
| Found | Source Round 48 Part B, on `main` @ `3887505` (D223: `agree`, `conserve` in `pkg/cli/cluster.go`; `Load` in `pkg/sim/scenario.go`) |
| Area | `pkg/cli/cluster.go`, `pkg/sim` |
| Fixed by | n/a |
| Fixed by | `claude/project-thread-ggo8dt` @ 8147b82 (BLUE-049) |
| For Black | Not a rule. |

## What is wrong

`conserve` skips every mint with no holdings, and `agree` only compares tips. When no entry is ever built (floors too high for the run's length, a build that always fails), every node stays at the pool's root, all agree, no mint has a holding, and the run reports `"agree": true, "conserve": true` and exits 0. `poon sim load` does the same: with floors out of reach it reports agreement and conservation with nothing settled. D223 makes this easy to hit, because the default series' floors take minutes per layer and the floor flags take up to 256.

## How I checked it

```
poon sim cluster -nodes 2 -for 5s -settle 3s -kill-every 0 -junk 0 -min-entry-strength 40
  -> exit 0; "agree": true, "conserve": true, claims 32, entries 0, layers 0, settled 0,
     tips {"0": {"fa982b52 0": 2}}   (the pool root, weight 0)
poon sim load -series testnet-quick -min-layer-strength 256 -nodes 4 -builders 1 -duration 1000
  -> "agree": true, "conserve": true, sent 64, settled 0 ("tries": 4611686018427387904)
```

A healthy cluster run on `testnet-quick` with kills and junk did pass for real (4 nodes, 8 kills and restarts, 494 junk connections, 131 entries, 132 of 132 payments settled, agree after 1 s).

## Suggested fix (Blue's call)

- Fail, or report `"vacuous": true` and exit non-zero, when no entry was built or no claim was selected in some pool used.
- In `conserve`, require every claim the cluster submitted and saw accepted to be held at every node with exactly the supply, instead of skipping mints with no holdings.
- Optional: refuse floors that a run cannot reach in its `-for` (for example over 40 bits), or warn.

## Resolution

Fixed in BLUE-049 (D224). The cluster reports `"vacuous": true` and exits 1 when a pool used never moved past its root; `conserve` fails a mint whose claim was taken but holds nothing (the cluster now waits for its ring before claiming and builds again at the end while a taken claim is not yet held, so timing does not trip it). `poon sim load` and `churn` report `"vacuous": true` and exit 1 when nothing was settled. Refusing unreachable floors was not done: "vacuous" covers it without guessing a machine's speed. `TestBlue049VacuousRunsFail` replays the finding.
