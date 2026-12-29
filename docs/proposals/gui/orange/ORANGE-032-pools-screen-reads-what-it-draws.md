# ORANGE-032: The History view's Pools screen reads only the pools it draws

| Field | Value |
| --- | --- |
| Status | proposed |
| Based on | main @ e1e284d (GUI R17 Part A, #933); milestone start c804d05 |
| Area | `pools` in gui/web/static/views/history.js (GUI); P3 and P4 are carried GUI halves of ORANGE-030 and ORANGE-029 |
| Effort | small |
| Labels | P1 in-round; P2, P3, P4 backlog |
| Decided by | GUI Grey |

## Summary

The History view opens on the Pools screen. It draws at most 500 rows,
but it reads every pool the node follows (`poon pools`, the whole node),
and since #933 it also reads `poon pools -credit-path` once for every
followed series, all at the same time. A test series follows 1,024 pools,
so the reads grow with the number of followed series:

| Followed series (pools) | Milestone start (c804d05) | Main (e1e284d) |
| --- | --- | --- |
| 64 (65,536) | 1 read, 34.4 MB, 1.90 to 1.94 s | 65 reads, 49.5 MB, 1.88 to 1.93 s |
| 256 (262,144) | 1 read, 137.8 MB, 5.37 to 5.39 s | 257 reads, 198 MB, 6.95 to 7.50 s |

At 256 series #933 makes the screen 1.6 to 2.1 s (30 to 40%) slower and
reads 44% more, to draw the same 500 rows, and its 256 reads push the
person's own finished jobs out of the Jobs view. poon-gui peaks at about
1 GB either way. The fix is in the GUI alone: read the followed series' ids,
then the pools of only the series whose rows are drawn, 500 rows at a
time. At 256 series that is about 0.8 MB in three reads (series ids
267 KB in 18 ms, one series' pools 411 KB in 0.13 to 0.15 s, its credit
path 141 KB in 24 to 32 ms for 500 pools), instead of 198 MB and 7 s.

## Problem

```js
const { r, v } = await read(['pools', ...where.flags(), ...sflag(series)]);
...
const ids = [...new Set(list.map(x => x.series))];
const got = await Promise.all(ids.map(id => read(['pools', '-credit-path', ...where.flags(), '-series', id, '-limit', String(POOLS_MAX)])));
```

- `poon pools` prints every followed pool with its credit range: about
  411 KB per 1,024-pool series, 105 MB at 256 series.
- Each `pools -credit-path` read asks for up to 1,024 pools (288 KB) for
  every series, though only the first 500 rows of the list are drawn.
- `Promise.all` starts all of them at once. They queue on the browser's
  six connections to poon-gui and on the runner's 16 running jobs, and
  each becomes a job in the job list. At 256 series one visit left 128
  jobs, all the screen's reads, and the person's own finished `poon
  version` job (11 s old, past ORANGE-028's 10 s keep-new window) was gone
  from the Jobs view (`evict.mjs`).

## Measurements

Cloud container, 4 cores, Playwright Chromium. Each followed series is a
test series from `poon series new -testnet -alias sN` (pool size 32, 32
batches of 32 pools: 1,024 pools), with nothing claimed, and the node
started with `-p2p off`. The screen time is from setting `#/history` to
the first table row, with the network idle after. Each build was run
twice, alternately, on its own node policy (base binaries on a home made
by base `poon init`).

| Series | Build | Screen | Reads | Bytes | poon-gui peak |
| --- | --- | --- | --- | --- | --- |
| 16 | main | 0.98 s | 17 | 6.6 MB + 16 x 288 KB | not taken |
| 64 | base | 1.94, 1.90 s | 1 | 34.4 MB | not taken |
| 64 | main | 1.93, 1.88 s | 65 | 29.2 + 20.3 MB | not taken |
| 256 | base | 5.39, 5.37 s | 1 | 137.8 MB | 1.34, 1.08 GB |
| 256 | main | 7.50, 6.95 s | 257 | 116.7 + 81.3 MB | 1.01, 1.00 GB |

Bytes are as `/api/run` sends them (`curl` against poon-gui); `poon
pools` alone takes 1.0 s at 64 series and 3.9 s at 256 (4.7 s on base,
which also printed the pool-wide columns). Every read answered with
code 0, and the page drew 500 rows with no error in every run.

The reads the idea needs, at 256 series, `poon` timed directly:

| Read | Time | Bytes |
| --- | --- | --- |
| `series followed` | 17 to 18 ms | 267 KB |
| `pools -series S` (one series) | 131 to 154 ms | 411 KB |
| `pools -credit-path -series S -limit 500` | 24 to 26 ms | 141 KB |
| `pools -credit-path -series S -limit 1024` (today) | 30 to 31 ms | 288 KB |

## Proposals

- **P1 (in-round, GUI).** On the Pools screen, read `poon series
  followed` for the ids (or use the one `-series` the screen names), then
  for the first series `pools -series S` and `pools -credit-path -series
  S -limit 500`; Show more reads the next 500 (`-from`) or the next
  series. Reads go one after another, never one per series at once. Each
  row keeps the same cells (series, pool, credits, height, weight,
  pending). It also keeps the person's jobs in the Jobs view. Expected at 256 series: about 0.8 MB and well under 0.5 s; at
  one series about 550 KB instead of 700 KB.
- **P2 (backlog, Source).** Put each pool's credit range in `pools
  -credit-path` rows, so the GUI needs one read per 500 rows and never
  `poon pools` for this screen. Node output only; no consensus or wire
  change.
- **P3 (backlog, ORANGE-030's GUI half, carried).** `network.js` still
  reads the whole `poon policy export` on each tab return and money
  confirm. `poon policy export -network` (D229) answers the same
  question: at 256 series 24 B in 20 to 21 ms against 275 KB in 39 to
  46 ms (2.35 MB and 0.26 to 0.40 s at 4,096 series in GUI R5).
- **P4 (backlog, low; ORANGE-029's GUI half).** The address screen is
  fine now: with 4,096 holdings it opens in 174 to 183 ms with one 1.3 MB
  read and draws 500 rows. `-holdings 500` would cut the read to 251 KB
  (24 to 32 ms against 58 to 62 ms), but Show more then needs a holdings
  offset from Source. Worth doing only if one address holds many
  portions per credit; otherwise close it.

## Tests

- `node gui/e2e/history.mjs` keeps its Pools checks (columns and the
  pool 1 row equal to `poon pools -credit-path`).
- A new check with two followed series: the screen shows the first
  series' rows, Show more brings the second, and the page ran no more
  than three reads before the first row.

## Harness

`/mnt/project-files/node-testing/gui-orange-r17/`: `pools.mjs` (screen
timer, reads and poon-gui peak), `sizes.mjs` (each read's answer), `addr.mjs`,
`evict.mjs` (the person's job before and after a visit), `wire.sh` (bytes as `/api/run` sends them), `t.py` (one command's time
and bytes) and `mkhome.sh` (N test series, a node policy and a node).

## Compat (White)

No file, wire or stored form changes. P2 adds fields to a JSON reply;
older GUIs ignore them.

## Modularity

No change to the module layout.

## Consensus

None. All four touch what the GUI reads and, for P2, what `poon` prints.
