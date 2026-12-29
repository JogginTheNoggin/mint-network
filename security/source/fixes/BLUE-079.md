# BLUE-079: whether an item waits under an ask already is a lookup, not a scan

| Field | Value |
| --- | --- |
| Fixes | RED-187 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `9c93bd2` (Credit series round 28 Part A) |
| Code | `57764ab2` |
| Decisions | D300 |
| Review | No consensus change. What waits and what is charged are unchanged; only the cost of the ORANGE-083 check changes. |

## Summary

- **Wait set (suggestion 1).** `peer.waitSet` (`map[askKey]map[[32]byte]int`) counts the items under each ask by `retookKey` (SHA-256 of type and body). `waitsOnLocked` is now a lookup.
- **In step with `waits`.** `keepLocked` adds, `evictLocked` takes out what it pushes out, and `dropWaiting` drops the ask's set. Every other path that lets waits go goes through `dropWaiting`.
- **Not built:** suggestion 2 (see D300).

## Tests

`TestBlue079AResendDoesNotScanWhatWaits` (`pkg/p2p/blue079_internal_test.go`), with default bounds:

- A peer fills its 4 MiB of waits under one ask with 10,922 128-byte entries that differ only in their last 8 bytes. 1,000 resends of the last one must take at most 5× (plus 5 ms) what they take with 10 kept. Seen: 0.34 ms against 0.34 ms, and 2.4 ms against 1.8 ms under `-race`. With the scan it was 2.8 s.
- No resend is kept twice.
- After `takeWaiting` the set is empty, and the entry sent again waits once.
- A chain answer pushed out by `evictLocked` leaves the set, and sent again it waits.

Each of these reverts makes a test fail:

- the scan put back;
- `evictLocked` not taking out what it pushes out;
- `dropWaiting` not dropping the set;
- the lookup always saying no (also fails ORANGE-083's test).
