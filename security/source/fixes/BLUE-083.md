# BLUE-083: pendingOf is linear, and peerFollows works it out before the peer lock

| Field | Value |
| --- | --- |
| Fixes | RED-193 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `8e4cd55` (Credit series round 42 Part A) |
| Code | `129e1eb` |
| Decisions | D326 |
| Review | No consensus change. Discovery only. No depth limit. |

## Summary

- **`pendingOf(ss, s5)`** puts the batch ids of `s5`'s batch scopes in a set, then walks `ss` once, keeping each stand-in whose pool id is in the set. Cost: `len(s5) + len(ss)`, not the product. Same result.
- **`peerFollows`** calls it before `p.mu.Lock()`. `ping` already called it outside the lock.
- **Not built:** returning the pending set from `splitBatches` (see D326).

## Tests

- `TestBlue083PendingOfIsLinear` (`pkg/p2p/blue083_internal_test.go`):
  - 8 batch scopes, 4 of them with stand-ins among 20 parts, give exactly those 4;
  - no batch scopes, or no parts, give nil;
  - 4,000 batch scopes over 65,536 parts take at most 64× (plus 50 ms) what 250 over 4,096 take. Seen: 2.7 ms against 0.13 ms (7.3 ms under `-race`).

Putting the old nested loop back makes the test fail: 2.27 s against 7.2 ms.
