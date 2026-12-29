# RED-188: a resend of an item waiting under many asks hashes its body once per ask

| Field | Value |
| --- | --- |
| Severity | Low. It slows the node but does not fork it, and the attacker has to send about 33 MB/s to fill one core |
| Label (triage) | **Backlog** (proposed): a speed and hardening item at a high cost to the attacker. Grey decides; Black may override |
| Status | open |
| Found | Credit-series Round 29 Part B, on `main` @ `6635cac` (#634: D300, the RED-187 fix) |
| Area | `pkg/p2p/creditask.go`: `keepWaiting` calls `waitsOnLocked(k, m)` for each ask in `Want`, and `keepLocked(k, m)` for each one kept. Each of those calls computes `retookKey(m)`, a SHA-256 of the whole body |
| For Black | No consensus rule is touched |
| Tested | Yes: a throwaway internal test runs the real `waitOn` and `keepWaiting` with the default bounds |

## What is wrong

D300 fixes RED-187. Before keeping an item, `waitsOnLocked` now looks it up in `waitSet` by `retookKey(m)`, so a resend no longer scans every waiting body. With the default bounds, a resend measured 464 ns at 128 B bodies and 2.96 µs at 3,840 B, down from 109 µs and 161 µs.

The cost now grows with the number of asks the item waits under, because `retookKey(m)` is computed again for each ask:

1. `keepWaiting` loops over `r.Pool.Want` and calls `waitsOnLocked` once per ask.
2. `keepLocked` hashes the body once more for each ask it keeps the item under.

A pool entry of a pool of 32 credits that is missing its previous and all its credit entries waits under 33 asks.

A peer can do this cheaply:

- It sends such a pool entry once. The entry needs its work once.
- It never answers the asks.
- It resends the entry while the asks are younger than `askTTL`. Those resends are not charged.

Each resend reaches `keepWaiting` and hashes the body 33 times.

## Measured

The throwaway test used a 1,200 B pool entry waiting under 33 asks. Each resend cost 36 µs, so about 33 MB/s of resends fills one core of the work loop.

## Suggested fix (not implemented)

1. Compute `retookKey(m)` once at the top of `keepWaiting` and pass it to `waitsOnLocked` and `keepLocked`. That is one hash per item, however many asks it waits under.
2. The same key could also serve `noteRetookLocked`/`retookLately` in that call, which hash the same bytes.
3. Add a test: an item waiting under 33 asks should cost about as much to resend as one waiting under 1, for example within 3×.

## Also checked this round (no finding)

- **RED-187 (D300):** fixed. A resend no longer reads what waits under the ask (numbers above). `waitSet` is kept in step with `waits`:
  - `keepLocked` adds to it;
  - `evictLocked` takes out each item it pushes out;
  - `dropWaiting` clears the ask, and `takeWaiting`, `takeBatchWaits`, expiry and `leaveLocked` all go through `dropWaiting`.

  The counts are per copy, so two copies kept under one ask before an evict leave the right count. SHA-256 over type and body has no collisions a peer could use.
- **D301 (log compaction waits for a sync):**
  - `Durable`, `RewriteFunc` and `Close` take `syncMu` before `fmu`, so there is no lock-order inversion.
  - `fileSync` runs with only `syncMu` held, and nothing that holds `syncMu` waits on a caller's lock, so there is no deadlock.
  - A `Durable` that waited through a Rewrite or Close finds `synced` past its ticket and returns.
  - A failed rename reopens the old file while still holding `syncMu`.
- **D302 (items by kind, flag kinds):**
  - The kinds are fixed strings from the code, and `Item` is called only for an item held already, whose section is real, so memory stays bounded.
  - A chase or wait re-take of an item that has since become known (`requested` false) is counted as an item from that peer even though the peer did not send it again. That only affects the report, not any action, so it is not filed.
  - A pass-on through the withheld branch returns before it is counted. That is a small gap in the report.
