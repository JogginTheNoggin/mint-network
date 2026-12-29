# RED-175: a failed switch write is charged to the peer as an invalid item, and leaves the series switching until a restart

| Field | Value |
| --- | --- |
| Severity | Low to medium. If the node cannot write `versions.json` or sync a pool item log during a switch (disk full, a read-only mount, a damaged path), `node.AddLayer`, `AddPoolPage` or `AddCreditEntry` returns that local error. `handleCreditItem` treats it as the item's own invalidity, so the honest peer that pushed a valid, heavier item is charged an offence, and so is each peer that sends it after. The item is held but not relayed. `switchVersions` has already marked the series switching, so the node stays on the lighter chain until a restart, and every later switch and release of that series is refused (`ErrSwitching`) |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 08893f36 (BLUE-067) |
| Found | Credit-series Round 16 Part B, on `main` @ `1e2dfa9` (D276, step 6a) |
| Area | `pkg/node/pools.go` (`poolsAdded`), `pkg/node/switch.go` (`switchVersions`), `pkg/p2p/credititems.go` (`handleCreditItem`), `pkg/creditpool` (`Invalid`) |
| For Black | Not a rule. Which chain is heavier does not change. A local write failure must not count against the sender, and it must not stop the node from switching once the disk recovers |
| Tested | Yes, with a throwaway test in `pkg/node` (`versions.json` made a directory, so its rename fails) |

## What is wrong

1. **A local error is reported as the item's error.** `poolsAdded` returns the error from `switchVersions` when the item itself had none (`if err == nil { err = serr }`). That error wraps an `os` error. `creditpool.Invalid(err)` is true for anything not on its short list, so `handleCreditItem` returns `invalidItem` and the sender gets an offence. Every peer that sends the same heavier item is charged in turn, so a node with a full disk bans its honest peers one by one. The item was taken and counted, but it is not relayed.
2. **The series is left switching.** `switchVersions` sets `n.switched[id] = true` and `n.switchedTo[id] = tip` before it writes `versions.json` and node.json. On a write error it returns without clearing them. From then on:
   - `switchVersions` returns `false, nil` at `if n.switched[id]`, so no later item switches the series, however heavy.
   - Releases of the series are refused with `ErrSwitching`.
   - `runningTip` returns the tip that was never written, so `versions.json` and the wire list their rivals against a chain node.json does not run.

   A restart clears it.

## How I checked it

This was a throwaway test in `pkg/node`, removed after the run. It used the switch fixture with a claim and pool entry in each batch 1, as in RED-174. I replaced `versions.json` with a directory, then pushed a pool-entry layer onto the rival that made it heavier.

| | Result |
| --- | --- |
| `node.AddLayer` | `Counted: true`, `Switched: false`, `err = node: switching batch versions: rename …versions.json.….tmp …versions.json: file exists` |
| `creditpool.Invalid(err)` | `true`, so `handleCreditItem` charges the sender with an invalid item |

Part 2 is from reading `switchVersions`. The flags are set under `versionsMu` before the write, and nothing clears them on the error path.

## Suggested fix

These are suggestions only. Red does not build fixes.

1. **Keep the item's result apart from the switch's.** Have `poolsAdded` return the switch error in its own field (for example, `PoolsAdded.SwitchErr`), not as `err`. `handleCreditItem` then judges only the item, rewards and relays it as taken, and logs the switch failure as the node's own.
2. **Undo the switching mark on failure.** In `switchVersions`, clear `n.switched[id]` and `n.switchedTo[id]` when a write fails, so the next item (or a timer) tries again once the disk recovers. Or set them only after node.json is written.
3. **Narrow `Invalid`.** Make it an allow-list of the item errors (weak, malformed, a failed check) rather than "anything but these". A new local error then cannot become an offence by default.
4. **Regression test:** a failed `versions.json` write during a switch charges no offence, relays the item, and the next heavier item switches once the file is writable.

## Resolution

Fixed by BLUE-067 (D277). Suggestion 1 is built: the switch's error is in `PoolsAdded.SwitchErr` and `RivalAdded.SwitchErr`, not the call's error, so the item is judged alone, taken, rewarded and relayed, with no offence. Suggestion 2 is built: `doSwitch` clears `switched` and `switchedTo` when a write fails, and marks the series so the next item tries the switch again even when it does not move the selection. Suggestion 3 (an allow-list for `Invalid`) is not built, because with the switch error kept apart, no local error reaches it today (recorded in D277). Test: `TestBlue067FailedSwitchWriteIsNotTheItems` (suggestion 4).
