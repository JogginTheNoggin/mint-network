# BLUE-080: a pool item waits only behind its own batch's release

| Field | Value |
| --- | --- |
| Fixes | RED-190 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `ac504c2` (Credit series round 39 Part A) |
| Code | `540b054b` |
| Decisions | D317 |
| Review | No consensus change. Items reach a peer sooner, and a batch still goes before its pools' items (S6-18). No depth limit, and nothing more is dropped. |

## Summary

- **Batch count (suggestion 1).** `peer.laterBatches` counts the releases waiting in the peer's background queue by batch id: `sendLater` adds, `drainLater` takes out as each is sent, and `dropLater` and an emptied queue clear it.
- **`sendItem`** puts a pool item behind the queue only while a release of its own batch waits (`waitsBehind`). Any other item goes at once. An item whose batch isn't known goes behind everything, as before.
- **`passCreditItem`** works out the item's batch once for all peers, and only when needed (shared with the D314 scope check).
- **Not built:** suggestion 2 (see D317).

## Tests

`TestBlue080AnItemWaitsOnlyBehindItsOwnBatch` (`pkg/p2p/blue080_internal_test.go`):

- With 1,000 releases queued through `sendPaced`, as on connect, an item of a batch not waiting reaches the send queue within one pace tick (100 ms). Before the fix it would wait about 100 s.
- An item of the 500th batch goes behind that batch's release.
- An item of a batch not known goes behind everything.
- Once batch b's release is sent, an item of b goes at once while c's release still waits.
- Drained or dropped, no batch is counted.

Each of these reverts makes the test fail:

- every item behind the queue (D316 as it was);
- `drainLater` not taking a sent release out;
- `dropLater` not clearing the count;
- an item of an unknown batch going at once;
- `sendLater` not counting releases.
