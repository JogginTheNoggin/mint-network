# RED-182: a peer can hold itself "stalled" by answering with an orphan when its own pushes fill its wait bytes, so its items are never charged

| Field | Value |
| --- | --- |
| Severity | Low to medium. It brings back what C15.2 closed: "a peer that does not answer asks is held to the budget." The peer's pushed orphans are never charged, however stale the asks they wait on, so the entry budget (1,200 a minute) no longer limits them. What stays bounded is memory (the wait bytes, `maxAsked`) and the inbox. Each orphan still costs a decode, a hash and a pool lookup. Not consensus |
| Status | fixed |
| Fixed by | `claude/project-thread-ggo8dt` @ 812cd068 (BLUE-074) |
| Found | Credit-series Round 23 Part B, on `main` @ `7bb9068` (D290, step 6h, C18.2) |
| Area | `pkg/p2p/creditask.go` (`waitOn`: `walking = walking \|\| … p.stalledLocked(now)`; `keepWaiting`; `redoLocked`/`redoKindLocked`; `stalledLocked`; `resumeChains`) |
| For Black | Not a rule. It is about C18.2's "no charge while held" and C15.2 |
| Tested | Partly. A throwaway internal test in `pkg/p2p` ran the steps on a real `peer` and `Host`, with a control. That a peer can send the entries the steps need is from reading the code |

## What is wrong

C18.2 stops charging a peer while "a walk of entries is held up by this node's own wait bounds" (`stalledLocked`). That holds while `p.redo` is not empty, or for 4 × `askTTL` after the last `redoKindLocked`. While it holds, `waitOn` treats every kind 2 and 3 ask as `walking`. So an item waiting on an ask the peer left unanswered past `askTTL` doesn't spend, and nor does one dropped unasked at `maxAsked`.

The peer decides whether that state starts and lasts. The bounds count its own waiting items: `WaitBytes` per peer, 4 MiB by default. So the peer can do this:

1. It pushes orphans, each building on an entry this node doesn't hold, until its waiting items fill its 4 MiB. Each one opens an ask to it.
2. It answers one of those asks, for entry `x`, with an `x` that is itself an orphan. As an answered entry, `keepWaiting` is called with `w = x`. There is no room, and `evictLocked` finds no other chain answer to push out, so `redoLocked(x)` runs. `p.stalled` is set and `x` is put in `redo`.
3. The peer leaves every other ask unanswered. Its items on them are never charged.
4. Every `resumeIdle` (2 s), the ask timer asks `x` again (`resumeChains` with `winOrder` empty). The peer answers with the same orphan, which renews the state. Not answering at all keeps `redo` non-empty until the timer drains it, and then for 4 × `askTTL` more.

A few messages a minute keep the state going for as long as the peer is connected. Before D290, its items on stale asks spent the budget once the asks were more than 30 s old, and past the budget `dispatch` dropped them.

## How I checked it

This was a throwaway internal test in `pkg/p2p` (built from `blue069_internal_test.go`), removed after the run (kept in Red's scratchpad). It:

1. filled the peer's 4 MiB with 8 pushed orphans waiting on asks;
2. had the node ask the peer for `x`, and the peer answer `x` as an orphan on `z` (`keepWaiting` with `w = x`);
3. called `waitOn` for a pushed orphan on an ask 31 s old.

| Run | `stalledLocked` | Orphan on a stale ask spends |
| --- | --- | --- |
| Control (no step 2) | false | true |
| Attack | true | false |
| Attack, 3 more rounds 90 s apart (timer asks `x` again, peer answers the same) | true | false, each round |

## Suggested fix

These are suggestions only. Red does not build fixes.

1. **Don't let a peer's own pushes cause its stall.** Count only chain answers against the room an answer needs. For example, evict the peer's pushed waiting items first, which `keepLocked` already drops when it is over the bytes. Or reserve part of `WaitBytes` for answers. Then a stall means another answer is truly in the way.
2. **Exempt only what waits on the redo asks.** Instead of every kind 2 and 3 ask, don't charge items waiting on the asks in `redo` and the answers they replace. An unrelated ask the peer leaves stale is charged as C15.2 says.
3. **An answer that is itself an orphan doesn't start a stall.** If the answered entry's own want isn't part of the same chain answer, drop it as before D290 (C8) rather than calling `redoLocked`. A real chain answer arrives oldest first, so its lowest entry builds on what this node holds or has just been sent.
4. **Bound the re-asks.** Count the times one hash is asked again (`resumeChains`). After a few times with nothing taken, drop it from `redo` and end the stall.
5. **Regression test:** a peer whose own pushes fill its bytes, and that answers with an orphan, is still charged for items on asks it leaves stale for more than `askTTL`.

## Checked with no finding

- **C18.1.** `withheldItems` notes an entry taken as requested, and a push of it from another peer passes it on, once. It is bounded and expired like D285's set, and hashed only while something is withheld.
- **Eviction is per peer.** `evictLocked` pushes out only that peer's own chain answers (`p.wins`), so one peer cannot push out another's waiting items. `redo` is held to `redoMax` (256).
- **The send-later fix (#597).** The generation is bumped under `laterMu` in `dropLater`. A sender that started on an older queue checks it before it reads and again before it sends and pops, so it never pops a queue it didn't drain, and only the newest sender clears `laterBusy`. The queue is held to `laterBytes`.

## Resolution

Fixed by BLUE-074 (D291). Suggestions 2 and 4 are built:

- While a walk is held up, only items waiting on the walk's own asks go uncharged: asks on `redo`, in `wins` or in `chainSeen`. An item on any other ask left stale past `askTTL` is charged, as C15.2 says, however the stall came about.
- One ask goes on `redo` at most 4 times (`redoTries`) with nothing of its answer taken in between. After that its answer is dropped (C8) and the stall is not renewed. Taking any entry of an answer starts the count again, so an honest walk of any depth goes on (C18.2).

Suggestion 1 is not built: pushing out the peer's own pushed items would drop the entry a walk fetches for. Suggestion 3 is not built either: the lowest entry of an honest chain answer deeper than one answer is an orphan too.

Test (suggestion 5): `TestBlue074APeerCannotStallItselfOutOfTheBudget`, which follows the steps above. `TestC18LongChainPastTheWaitBoundsIsTaken` still passes.
