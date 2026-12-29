# GUI-045: Add a layer after a build, and the Work view's pools, round pool numbers above 2^53

| Field | Value |
| --- | --- |
| Severity | low |
| Label | in-round |
| Status | fixed (round 24 Part C); verified round 25 B @ 0314d2e: after Build a credit entry in pool 9007199254740993, Add a layer reads 9007199254740993; the Schedule shows that pool and an unknown key 12345678901234567890 exactly; Remove of a job with no target sends no -target |
| Fixed by | GUI/Blue, round 24 Part C. `pools.js` reads every build reply (Build an entry, Build a credit entry, Build a pool entry, Build a rival claim) through one `builtReply` with `parseJSON`, and passes the parsed object to `offerLayer` instead of stringifying it again, so Add a layer's Pool is `String` of the exact number. `work.js` reads `grind jobs`, `grind schedule` and `grind devices` (`tableResult`) and the Run and follow lines (a plan's `pool`, the start's `pools`) with `parseJSON`; `otherFields` also shows a BigInt as printed. Found while fixing, same class: the History's Search with filters read `poon pools`' `next` with `JSON.parse`, so "Next pools" started from a rounded pool; it now uses `parseJSON`. Tests: `variable.mjs` builds a credit entry in pool 9007199254740993 and expects Add a layer's Pool and command line to name it, and Search with filters' Next pools to start from it; `work.mjs` puts a node.json job with `pools: [9007199254740993]` and expects that number in Jobs and in the Schedule's pools column. The old code fails both (Add a layer reads 9007199254740992; Jobs shows `pools 9007199254740992`) |
| Found | GUI round 24 Part B, main @ d8c858f (GO-03 sweep; lead from GUI/Blue's R23 warm-up) |
| Component | gui/web/static/views/pools.js (Build an entry `onResult`, `builtNext`, Build a rival claim `onResult`: `JSON.parse(r.out)`); gui/web/static/views/work.js (`tableResult`: `JSON.parse(r.out)` for `grind jobs` and `grind schedule`) |
| Surface | local (which pool a layer is asked for; which pools a job shows) |
| Tested | Playwright against poon-gui built from d8c858f, on a node following a series with a pool 9007199254740993 |

## What is wrong

Pool numbers are `uint64` (`BuiltReply.Pool` in `pkg/rpc/creditbuild.go`;
the grind job and schedule `pools` lists). A series whose batches name
their own pool counts, with `max_pools_per_batch` set to none, can have
pools above 2^53 (pools are numbered from 0 across batches).

`pools.js` reads the replies of Build an entry, Build a credit entry,
Build a pool entry and Build a rival claim with `JSON.parse`, which rounds
any whole number above 2^53. `toLayer` then fills Add a layer's Pool from
that rounded `o.pool`. The rest of the GUI reads poon's output with
`parseJSON` (render.js), which keeps such numbers exact as BigInt (as the
GUI-043 fix does). Where a payment stands, in the same file, already does.

What happens:
- After building a credit entry in pool 9007199254740993, "Add a layer to
  it" fills Pool with 9007199254740992 and shows
  `poon work -pool 9007199254740992 -level credit-entry -target <hash>`.
  Pressing Work makes poon refuse: "the built item was not taken in (a
  target must be an item of that pool the node holds)". No wrong layer is
  added, because the target hash must be in that pool, but the button the
  GUI offers fails with an error that points away from the cause.
- The Work view's Jobs ("works on: pools …") and Schedule (pools column)
  show 9007199254740992 for a job whose node.json says 9007199254740993.
  #1150 took care to show only exact numbers for the Schedule's other
  fields (`otherFields`, `Number.isSafeInteger`), but the pools column
  still rounds. Remove is not affected (it goes by row number, target and
  version).

## How to reproduce

1. Issuer seed, then `poon series new -pool-size 4 -min-pools 1
   -max-pools none -max-batches none -issuer A`, sign it.
2. `poon batch new S -next -pools 9007199254740993`, sign it (batch 0:
   pools 0 to 2^53); `poon batch new S -next -pools 1 -releases R0`, sign
   it (batch 1: pool 9007199254740993, credits 36028797018963972 to
   ...975).
3. `poon init -series SIGNED`, start the node, `poon batch add -` both
   releases, `poon claim -serial 36028797018963974`.
4. In poon-gui, Pools and payments, Build a credit entry with that serial
   and no Layer tries. poon prints `"pool": 9007199254740993`. Press "Add
   a layer to it": Pool reads 9007199254740992.
5. For the Work view: put `{"target":"tip","pools":[9007199254740993]}`
   in node.json's `grind.jobs` and open Schedule: the pools column reads
   9007199254740992.

The PoCs are `g045.mjs` and `sched.mjs` in Red's scratchpad.

Side note for the Source teams (not this finding): on that node, `poon
build pool -pool 9007199254740993` and `poon work -pool 9007199254740992`
made the node's memory grow to 3 to 11 GB until the kernel killed it.
Reported to the coordinator for Source Red.

## Suggested fix (Red does not implement)

- `pools.js`: read the three build replies with `parseJSON` (already
  imported). In `builtNext`, the re-serialised `{kind, ...o.pool_entry}`
  goes through `JSON.stringify`, which throws on BigInt: pass the object
  itself to `builtNext` (or a shared `offerLayer(o, area, v)`) instead of
  stringifying. `String(o.pool)` then prints the exact number.
- `work.js`: read `grind jobs` and `grind schedule` with `parseJSON` in
  `tableResult`, and print pools with `String`, so both tables show the
  numbers as poon printed them. `otherFields`' "(see the output as
  printed)" case can then go, since BigInt values print exactly.

## Test to keep

- `views.mjs` (or `variable.mjs`, which already builds own-pool-count
  series): build a credit entry in a pool above 2^53, press "Add a layer
  to it", and expect Pool and the command line to name the exact pool.
- `work.mjs`: a node.json job with `pools: [9007199254740993]` shows that
  number in the Schedule and Jobs tables.
