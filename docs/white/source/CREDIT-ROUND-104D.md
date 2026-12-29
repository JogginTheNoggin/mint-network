# Credit-series only Round 104: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black for an RPC reply
change: Grey's #1129 (`87f7db1`, D625, CO-12e: `pkg/history`,
`pkg/entry`, `pkg/chase` and the pool-wide mempool go). GUI matched it
in #1128 (`06f6994`). White also read Blue's fix for RED-237 (#1131).

| Item | Verdict |
|---|---|
| `GET /v1/chases` keeps `disk_wait_since` and loses `groups` (always empty since CO-02); `poon chases` and doctor read only the wait | **compatible**: the GUI Peers view reads `disk_wait_since` only (#1128); the Website does not read it; with nothing waiting the reply is `{}` |
| Metric `poon_chases_waiting_disk` counts only the disk wait | **compatible**: same name and type; the help text changes |
| `layer.Layer` byte codec (`Encode`, `Decode`, `Size`) and `GrindSearchChunk` removed | **compatible**: no message, stored file or reply carries a plain layer; the credit path's leveled layer is unchanged |
| `testdata/vectors.json` | **no change**: byte for byte the same; the two entry hashes are frozen literals and the layer values are still computed (C52.7) |
| `poon sim load`/`churn` add `tied`; a tie no longer makes `agree` false; `partition` stays strict | **compatible**: closes White's R103 D note; GUI's Simulate form shows tied pools (#1128) |
| Wire, hello, stored files, `node.json` keys | **no change** |
| RED-237 fix (Blue, #1131 at `30b2e29`, BLUE-115, D626) | **compatible**: values and reason text change in `grind devices`, plans and `bench`; no field, flag, key or stored form changes |

**Nothing blocks the round.** No new finding.

## Checks run at `87f7db1`

- `go vet` on `pkg/rpc`, `pkg/p2p`, `pkg/layer`, `pkg/vectors`,
  `pkg/mempool`, `pkg/sim`, `pkg/wire`; `go test ./pkg/vectors ./pkg/rpc
  ./pkg/wire ./pkg/layer ./pkg/mempool`; `go test ./pkg/cli -run
  'TestDocs|Sim|Chase|Doctor'`. All pass.
- Live, on the R100 to R103 test directory (an older build's `pools/`,
  three pending claims, ten removed `node.json` keys): the node starts
  with the unknown-settings warning, `records=3 held=3`, the old-pools
  warning and `pending=3`. `GET /v1/chases` gives `{}`;
  `poon_chases_waiting_disk 0`. `poon doctor` shows only the expected
  warns (unknown settings, `old-pools`, no peers).
- `poon sim load -series testnet-quick` (seed 1, the R103 D case):
  `agree` true, `tied` 1, `conserve` true, 193 included.
- `git grep` of `groups` and `chases` in `gui/web/static` and `gui/e2e`:
  only the Peers view's `disk_wait_since` panel. Website `internal`: no
  reader.

## RED-237 fix (Blue, #1131)

Read at `30b2e29`.

- **Auto device:** a grinder whose hasher runs on the CPU while only its
  range search runs on the device (`HostNew`, set by the OpenCL grinder)
  now ranks below the CPU's own fast grinder. On a machine with an
  OpenCL GPU, `poon grind devices` lists `auto_for` on the CPU instead
  of the GPU. The field is the same; the GUI Work view prints the list
  as given.
- **A plan for `gpu:N`:** still accepted with the same device name, so a
  grind schedule saved in `node.json` with `device` `gpu:0` loads and
  runs as before, now with the CPU's default threads (an explicit
  `threads` is capped at the CPU's). The reason adds "its search does
  not reach leveled grinding yet, so the CPU runs its hasher on N
  threads". Text only; no reader matches on it.
- **`poon grind bench`:** measures the hasher jobs run on the plan's
  threads, not the device search. Same JSON form; the rate is the true
  one for the path jobs take.
- **No change** to wire, hello, stored files, `node.json` keys or RPC
  fields.
- **Checks:** `go vet ./pkg/grind ./pkg/poolentry`; `go test ./pkg/grind
  ./pkg/poolentry`; `go test ./pkg/cli -run 'TestDocs|Grind'`; `poon
  grind bench` on the test directory gives the same JSON keys. All pass.
  No OpenCL device here, so the GPU ranking is read from the code and
  `TestBlue115*`.

## Freeze list

`GET /v1/chases` is `{disk_wait_since?}` as of D625. `vectors.json` is
unchanged. `poon sim` output stays a terminal report.

## Handed to

Grey (R105 A: #1131 may merge).
