# BLUE-069: items waiting on an ask are bounded by bytes and expire on a timer

| Field | Value |
| --- | --- |
| Fixes | RED-177 |
| Branch | `claude/project-thread-ggo8dt` (PR against `main`) |
| Base | `main` @ `5c660dd` (Credit series round 18 Part C) |
| Code | `dfebb26a` |
| Decisions | D281 |
| Review | No consensus change. Only what a node keeps in memory for a peer changes; a dropped item is sent again. |

## Summary

- **Byte budget (RED-177.1).** `keepWaiting` keeps an item only within `p2p.Config.WaitBytes` per peer (default 4 MiB, ceiling 64 MiB) and `WaitBytesTotal` across peers (default 64 MiB, ceiling 1 GiB). 0 takes the default and below 0 keeps none. Past either, the item is dropped and its sender sends it again (C8).
- **Expiry on a timer (RED-177.2).** `askLoop` runs every 30 s and drops asks older than two minutes, with what waits on them and walk releases that old, even when the peer sends nothing more.
- **Waits go with their ask (RED-177.4).** `unask` drops the waiting items and gives their bytes back, so `forget`, `walkChild` and the expiry all do. `takeCreditItem` takes waiting items before it forgets the answered ask. A disconnecting peer gives back all of its bytes.
- **Not built:** keeping only hashes (RED-177.3). The reason is in D281.

## Tests

`pkg/p2p/blue069_internal_test.go` has two tests:

- `TestBlue069WaitingItemsAreBoundedByBytes`: 4 peers each send 255 orphans of 1 MiB under budgets of 3 MiB a peer and 7 MiB in all. Each keeps at most 3 MiB, and all of them together keep 7 MiB. The settings' default, floor and ceiling are checked too.
- `TestBlue069WaitingItemsGoWithTheirAsk`: asks older than 4 × `askTTL` go with their items on the timer's sweep, fresh ones stay; `forget`, `takeWaiting` and a disconnect give the bytes back; walk releases that old go too.

Each test fails if its fix is reverted. These six reverts were each checked:

- no per-peer byte check;
- no node-wide byte check;
- no expiry on the timer;
- `unask` keeping the waits;
- dropped bytes not given back to the node;
- forgetting the ask before taking its waiting items (`TestCreditAsksBringAChainBack` fails).
