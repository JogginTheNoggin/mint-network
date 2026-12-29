# ORANGE-033: The Node view's 5 s refresh and the Health check read every pool's status

| Field | Value |
| --- | --- |
| Status | closed as moot: CO-12d (D621) removed `-counts` and the per-pool status rows. Re-checked in GUI R24 C on d8c858f: at 256 series `status` 10 to 19 ms and 30 KB, `doctor` 22 to 31 ms; the open Node view 1.9 to 2.5 CPU-s per 30 s. What is left is `poon follow` (ORANGE-034) |
| Based on | main @ ebccacb (GUI R22 Part A, #996); clean up milestone start 5db4abe |
| Area | Source: `poon status -counts` and `poon doctor` (pkg/cli/node.go, pkg/cli/doctor.go), `GET /v1/status` (pkg/rpc). No GUI change |
| Effort | small (Source) |
| Labels | backlog (Source); found in the GUI clean up milestone's last round |
| Decided by | GUI Grey, then the Source lead (a Source cost, as ORANGE-017, 021, 029 and 030) |

## Summary

The Node view's Followed pools panel runs `poon status -counts` every
5 s, and Getting started and the Node view's Health check run `poon
doctor`. Both print a few KB, but both get there by asking the node for
its whole status, one row per followed pool (`GET /v1/status`), and
adding it up in `poon`. The GUI runs `poon` in its own process, so the
cost lands in poon-gui. A test series follows 1,024 pools; at 256 followed
series (262,144 pools) the whole status is 92.8 MB:

| Read, 256 followed series | Time | Prints | Memory of the `poon` run |
| --- | --- | --- | --- |
| `poon status -counts` | 1.56 to 1.73 s | 61 KB | 350 MB |
| `poon doctor -o json` (asks for the status twice) | 2.33 to 2.92 s | 2.1 KB | 462 to 513 MB |
| `poon status` (every pool, for comparison) | 2.65 s | 92.8 MB | 605 MB |

With the Node view open for 30 s at 256 series, poon-gui used 9.2 to 9.8
s of CPU and peaked at 1.06 to 1.45 GB, and the node used 10.5 s of CPU
answering: together about two thirds of one core, all the time, for a
view that shows one row per series. At one followed series it is 0.08 s
and 28 MB. The fix is in Source alone: let the node add up its own
status and send the per-series totals, so `status -counts` and `doctor`
never move every pool's row.

## Problem

```go
// pkg/cli/node.go, statusCmd
st, err := cl.Status()            // GET /v1/status: every followed pool's row
if *bySeries {
	return o.write(out, statusBySeries(st))   // added up here, in poon
}
```

- `-counts` (ORANGE-021, D177) made the printed answer small, but the
  reply from the node is still every pool's row. On the credit path a
  test series is 1,024 pools, so the reply grows by about 362 KB a
  series: 64 series 2.3 s of CPU in poon-gui per 30 s (355 MB peak), 256
  series 9.2 to 9.8 s (1.06 to 1.45 GB).
- `poon doctor` asks for the status twice: once in `rpcCheck` (for
  `len(st.Pools)` and `PolicyChanged`) and again in `nodeStatus` (for
  release, bodies, snapshots and the port map). It uses no per-pool field
  besides the count. Getting started runs it once each time it opens
  (UNREVIEWED #402) and the Node view's Health check once per opening.
- The panel already waits for one run to end before the next (`busy` in
  `panel()`), and a hidden tab does not refresh (ORANGE-004), so the GUI
  side is as lean as it can be; the bytes come from the node's reply.

## Measurements

Cloud container, 4 cores, Playwright Chromium, main ebccacb (base 5db4abe
gives the same numbers: no change to these reads in the milestone). Each
followed series is a test series (`poon series new -testnet`, 1,024
pools), nothing claimed, node started with `-p2p off`.

`poon doctor -o json` by followed series (twice each):

| Series (pools) | Time | `poon` memory |
| --- | --- | --- |
| 1 (1,024) | 22 to 26 ms | 21 to 22 MB |
| 16 (16,384) | 231 to 284 ms | 44 to 45 MB |
| 64 (65,536) | 898 to 976 ms | 136 MB |
| 256 (262,144) | 2.33 to 2.92 s | 462 to 513 MB |

The Node view open for 30 s (`nodeview.mjs`; the view ran `status
-counts` 6 times, `doctor` once, `series followed` twice, `follow` once):

| Series | poon-gui CPU | poon-gui peak | node CPU |
| --- | --- | --- | --- |
| 1 | 0.08 s | 28 MB | not taken |
| 64 | 2.25 to 2.34 s | 336 to 355 MB | 3.28 s |
| 256 | 9.21 to 9.83 s | 1.06 to 1.45 GB | 10.48 s |

Opening the start page alone (Getting started: `policy export -network`
and `doctor`) peaks poon-gui at 475 MB (head) and 511 MB (base) at 256
series; poon-gui itself idles at 19.7 MB.

## Proposals

- **P1 (Source).** Let the node serve the per-series totals itself, for
  example `GET /v1/status?counts=1` answering `poon status -counts`'s
  `statusSummary` (release, per-series totals, replay, policy changed,
  bodies, file limit, snapshots, port map, bounty), and let `status
  -counts` ask for that. Same output, byte for byte. Expected at 256
  series: a 61 KB reply instead of 92.8 MB, and the Node view's refresh
  in the tens of milliseconds.
- **P2 (Source).** Let `poon doctor` ask the node once, for the totals of
  P1: it reads only the pool count, `policy_changed`, release, bodies,
  snapshots and the port map. Same checks and words. Expected: Getting
  started and the Health check open in tens of milliseconds at 256 series
  instead of 2.3 to 2.9 s, and without the 0.5 GB peak.
- No GUI change: the views already read `status -counts` and `doctor`.

## Tests

- A `pkg/cli` test that `status -counts` prints the same JSON from the new
  reply as from adding up `/v1/status` (the existing `statusBySeries`
  test cases).
- `poon doctor` keeps its checks and words; `go test ./pkg/cli -run
  Doctor` passes.
- `node gui/e2e/views.mjs` and `qol.mjs` (Node view, Getting started)
  pass unchanged.

## Harness

`/mnt/project-files/node-testing/gui-orange-r22/`: `nodeview.mjs`
(poon-gui CPU, peak and reads while a view stays open), `idle.mjs` (the
start page alone), with the R17 probes (`mkhome.sh`, `pools.mjs`,
`wire.sh`, `evict.mjs`, `t.py`), paths taken from `$W`.

## Compat (White)

P1 adds a query to `GET /v1/status`; a newer `poon` against an older node
gets the whole status (no `counts` support) and can fall back to adding
it up as today. The printed JSON does not change. No file, wire or stored
form changes.

## Modularity

No change to the module layout.

## Consensus

None. Node output and a local RPC reply only.
