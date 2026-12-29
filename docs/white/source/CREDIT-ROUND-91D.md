# Credit-series only Round 91: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black on `main` at
`1f8fa54` (#1050, D602): the grind job's `pool_wide` field removed
(`POST /v1/grind` refuses it with HTTP 400), `poon grind start
-pool-wide` removed, `poon sim cluster` and `sandbox` lose `-pool-wide`
and five report fields, and `GET /v1/layers` removed. Blue is fixing
RED-226 (the `tx:TID` and entry-hash grind targets) in Part C.

Under D596 and the R90 lead ruling (D601), removed names take the
generic unknown path with no list of old names. White checks that one
build has no caller left, that stored jobs fail as one job and never stop
the node, and what the first tag must settle.

| Item | Verdict |
|---|---|
| `POST /v1/grind` with `pool_wide` | **compatible**: HTTP 400 `body: json: unknown field "pool_wide"`, nothing started (live) |
| `GET /v1/layers` | **compatible**: 404 (live). No GUI, CLI or Website caller; `GET /v1/layers/level` stays |
| `poon grind start -pool-wide` | **compatible**: unknown flag |
| `node.json` `grind.jobs` entry holding `pool_wide` | **compatible**: that job is refused, the others start, and it is kept byte for byte on save (live, W-64 and W-72's path) |
| `poon sim cluster` report fields | **compatible**: terminal only; no GUI view reads the cluster report (the GUI's `settled` is `poon sim`'s, unchanged) |
| Grind job refusal wording | **W-76 (new, small)**: still says "a newer poon?" and "run the newer poon", against D601's wording |
| GUI parity excuses | **note for CO-08**: `gui/e2e/parity.mjs` still excuses `-pool-wide` on `grind`, `sim cluster` and `sim sandbox`; it does not fail (stale excuses are only checked against flags a form sends) |
| RED-226 (Blue, Part C) | **pending**: White checks the fix when it lands and adds a note to this PR |
| Wire, stored file formats | **no change** in #1050 |

**Nothing blocks the round.** W-76 is one wording change in the same
family as W-75.

Checks run at `1f8fa54`:

- `go vet ./pkg/grind ./pkg/rpc ./pkg/cli`
- `go test ./pkg/grind ./pkg/rpc`
- `go test ./pkg/cli -run 'TestDocs|Grind|Cluster|Sandbox|D602|CO03|Layers'`
- a live node on the quick test series (not committed): a scratch
  `node.json` with two `grind.jobs`, one holding `pool_wide`; then
  `poon doctor`, `POST /v1/grind` with `pool_wide`, `GET /v1/layers`,
  `poon grind start -pool-wide`, and `poon grind schedule add` (a save
  through the running node).

All of them pass.

## What White checked

### `POST /v1/grind` and the job's form

- The RPC decoder refuses unknown fields (`pkg/rpc/rpc.go`), so a body
  with `pool_wide` gets HTTP 400 naming the field and starts no job.
- `grind.Spec` lost only `pool_wide` (`omitempty` before, so a job
  without it is byte for byte as before). `creditPath` now treats every
  tip or pending job with no level as the credit path.
- `runner.pools` lost the pool-wide pending build and tip branches; its
  default (`m.work` on an entry) is RED-226's subject.
- The GUI's grind forms never sent `pool_wide` (`parity.mjs` excused
  the flag as terminal only).

### Stored jobs

`node.json` jobs never had `pool_wide` (the old comment said so), so
only a hand-written key reaches this path. Live: the node started, logged
one warning naming `grind.jobs[0]`, started job 1, and `poon doctor`
warned. After `poon grind schedule add` through the running node, the
file held the refused job exactly as written, then the other two.

### W-76: the grind job refusal still points at a newer build

The job refusal reads `refused: unknown key pool_wide (a newer poon?)`,
and doctor's fix tells the operator to run the newer build that wrote
it, or remove it with `poon grind schedule`. D601 (the R90 lead ruling) reworded the same
message for `node.json` settings and bundles: "from another release, or
misspelt: remove it". The job path should match.

- Reachable today: yes, for any unknown job key, level, target keyword
  or hours form (W-64, W-72, W-73), and now for a removed key.
- Fix: the job refusal says "unknown key K (from another release, or
  misspelt)", and doctor's fix says "remove it with poon grind schedule,
  or run the release that wrote it". The R87 D optional wording N1 and N2
  fold into this. No list of old names.

### `GET /v1/layers`

The route and the client's `Layers` are gone; `GET /v1/layers/level`
(`pkg/rpc/batchread.go`) stays. No GUI file, CLI command or Website
exporter file calls `/v1/layers`.

### `poon sim cluster` and `sandbox`

The report loses `pool_wide`, `tips`, `settled`, `entries` and `layers`.
Both commands are terminal only (`parity.mjs`). The GUI's Simulate form
reads `poon sim`'s report, whose `settled` is unchanged
(`pkg/sim/scenario.go`).

### RED-226 (pending Blue's fix)

What White will check, whichever fix Blue builds:

- If `tx:TID` or an entry hash with no level is refused: a `node.json`
  job with that target must be refused as one job and kept, through the
  W-64, W-72 and W-73 path, not through `nodepolicy.Validate`. Today a
  job error in `Validate` stops the node: live, a job `{"target":
  "tx:zz"}` gives `poon: E/node.json: nodepolicy: invalid: grind: job 0:
  tx:TID: ...` and the node does not start. A refusal added to
  `grind.Check` alone would do the same to every node.json holding a
  valid `tx:` job (RED-217). `POST /v1/grind` answers 400, and the freeze
  list's "`tx:` value form frozen at the tag" line goes or changes with
  it.
- If they move to the credit path: the job's stored form stays the same
  bytes, and `done` measures what peers weigh.
- The GUI's Work form (`work.js`) offers `tx:TID` as a credit-path job;
  that goes to CO-08 with the fix.

## For the freeze list

- No new entry from #1050: the grind job form loses a field, and the
  rest of the job form is as listed in R87 D.
- Pending RED-226: the `tx:` target line.
- Still pending R93: the header form (W-74) and the hello's features.

## Handed to

- Grey: W-76 (wording, any Part A). RED-226's note follows here.
- GUI (CO-08, through the coordinator): `parity.mjs`'s stale
  `-pool-wide` excuses.
- Black: no wire, stored-format or consensus change from White's side.

## Note: Blue's RED-226 fix (BLUE-104, D603)

Checked at `a359e01` (branch `claude/project-thread-cvebc8`, records on
top): **compatible; the condition above is met.**

- `node.json`: a job with `tx:TID` (valid or malformed) or an entry hash
  and no level is refused as one job through the per-job path
  (`GrindJob.UnmarshalJSON`). Live: three such jobs and one `pending`
  job; the node started, ran `pending`, warned once naming the three,
  and after `poon grind schedule add` all three were still in the file
  as written. Before the fix `tx:zz` stopped the node.
- `POST /v1/grind` with `tx:TID` and no level: HTTP 400 with a clear
  reason.
- The job refusal names the cause ("the pool-wide path it ground on is
  gone; give a level and pool_id"). A known cause beats D601's generic
  wording here; White agrees.
- Still open under W-76: doctor's fix line for refused jobs says to run
  the newer build that wrote them, which is wrong for these jobs too.
- `go vet` and `go test` on `pkg/nodepolicy`, `pkg/grind`, `pkg/rpc`, and
  `go test ./pkg/cli -run 'TestDocs|Grind|Doctor|Policy'` pass.
- For the freeze list: the "`tx:` value form frozen at the tag" line
  goes. A `tx:` target is refused with no level; a later release that
  gives it a meaning again needs it to be refused as one job, as now.

## Note: W-76 closed

Blue changed both lines in R91 C (#1054, #1055): a refused job's reason
ends "(from another release, or misspelt)", and doctor's fix says to
remove it with `poon grind schedule`, or run the release that wrote it.
The `rivals` and bundle-format lines keep "a newer poon": only a later
release can write those.
