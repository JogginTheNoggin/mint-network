# RED-142: `poon sim cluster` ignores Ctrl-C and SIGTERM, so the only way out is `kill -9`, which leaves its temporary folder behind

| Field | Value |
| --- | --- |
| Severity | Low (a local tool; the cost is a stuck terminal and a leftover folder with node stores and logs) |
| Status | fixed |
| Found | Source Round 48 Part B, on `main` @ `3887505` (D223: `clusterCmd` in `pkg/cli/cluster.go`) |
| Area | `pkg/cli/cluster.go` |
| Fixed by | n/a |
| Fixed by | `claude/project-thread-ggo8dt` @ 8147b82 (BLUE-049) |
| For Black | Not a rule. |

## What is wrong

`cmd/poon` catches interrupt, SIGTERM and hangup with `signal.NotifyContext` and hands the context to the command. `clusterCmd` never uses it. Its run, its nodes (`start` uses `context.Background()`) and its loops all have their own contexts. So Ctrl-C does nothing: the run goes on for all of `-for` plus up to `-settle` (3 minutes by default, and "minutes" at the default series' floors, as its usage says). A second Ctrl-C does nothing either, because the signals stay caught until `Main` returns. A user who gives up uses `kill -9`, and the deferred `os.RemoveAll` never runs: the `poon-cluster-*` folder stays in the temporary directory, with every node's policy, store and log.

## How I checked it

```
poon sim cluster -nodes 2 -for 20s -settle 5s -kill-every 0 -junk 0 -series testnet-quick &
(3 s later) kill -INT <pid>; (1 s later) kill -INT <pid>
  -> ran on, finished normally 17 s after the first SIGINT, exit 0, "seconds": 20.1
poon sim cluster -nodes 2 -for 30s ... &  (4 s later) kill -9 <pid>
  -> /tmp/poon-cluster-2919467966 left (140K)
```

## Suggested fix (Blue's call)

- Take the command's context (`ctxOf(out)` or whatever `stdio` carries) as the parent of the run's context and of every node's. On cancel, stop the loops, stop the nodes, write the partial report with `"interrupted": true`, and let the deferred removal run.
- Optional: name the folder in the report (or on standard error) at the start when it is temporary, so a leftover can be found.

## Resolution

Fixed in BLUE-049 (D224). The cluster takes the command's context: an interrupt stops the loops and the nodes, writes the partial result with `"interrupted": true`, exits 1 and removes the temporary folder, which is named on standard error at the start. `TestBlue049ClusterInterrupt` replays the finding.
