# Credit-series Round 43: compatibility review (White, Part D)

## Summary

This is White's on-call review for Part D, alongside Black. It covers
D328 on `main` @ `7b899ea` (#680): new type 84 (batch = `U8` mark ∥ the
release's byte form), sent behind `credit-items` 7. A v7 peer no longer
gets types 14 or 19. Retiring type 11 is deferred. D327 (slots and tips)
was also checked, because it rides in the same PR. It is behaviour only.

| Decision | What it changes | Verdict |
|---|---|---|
| D328 | type 84 in place of 14/19 between two v7 nodes | **compatible** |
| D327 | slots for batch followers; only a pool entry holds back a tip | **compatible** (behaviour only) |

**Older nodes keep working, and nothing blocks the release.** A peer
below version 7 gets releases as 14 and 19, byte for byte as before, and
is never sent 84. One item needs a choice before the first tag: the
version floor the tag sets (W-51). It is a release decision, not a code
fault.

Checks White ran at `7b899ea`: `go build ./...`; `go test ./pkg/wire`;
`go test ./pkg/p2p -run 'Batch|Release|Scope5|Answer|S629|Tip'`. All pass.

## D328: what White checked

- **Both sides must list v7.** `batch84` is set in `handshake` only when
  both hellos list `credit-items` ≥ 7, at the same point as `scope5` and
  `discovery5`.
- **Every send path is covered.** All messages to a peer go through
  `send` → `writeLoop`. The only frames written outside it are the two
  hellos. `AsBatch` runs in `writeLoop` just before the frame is
  written, so anything queued as 14 or 19 (a push, an answer, a release
  passed on, a release held in the later queue) leaves as 84 on a v7
  link. `AsBatch` changes only the type and body. `Header.Batch` and the
  section stay, so the `scope5` header form is unchanged.
- **Code that runs before `writeLoop` still sees 14 and 19.** The
  later-queue batch count (`laterBatch`, D317) and the send order (D316)
  look at the message before the conversion, so they work as before.
- **On receipt, 84 becomes 14 or 19 first thing.** `FromBatch` runs at
  the top of `dispatch`, before the budget and before the release rules
  (`takeAnswerCredit`, marked answers, scoping). Only the tracker's
  per-type count sees "batch". A release taken as 84 and passed on to a
  v6 peer leaves as 14. An answer (19) is not passed on, as before.
- **The receiver is lenient.** A v7 node still takes 14 and 19 from any
  peer, including a v7 peer. No honest build is cut off by the switch.
- **Strict form.** An empty release, or a mark above 1, is malformed.
  `wire.md` already says a new mark or field needs a higher
  `credit-items` version, which is the W-40/W-42 rule.
- **Size.** The mark adds one byte to a release, far under `MaxFrame`.

## D327

Behaviour only, with no message or form change. A node following batches
keeps no series slots, and only a pool entry passed on holds back a
tip. Both change what a node sends and when, not how anything reads.
Older peers see the same message types.

## W-51: set the version floor at the first tag (choice, before the tag)

D328 keeps 14 and 19 for peers below `credit-items` 7 "until there is a
public tag to set a floor from". No build below version 7 has ever been
released (there are no tags). After the first tag, every code path the
tag ships becomes a promise to later builds. So the tag is the cheapest
point to drop the pre-tag paths, not a later one.

**Suggested choice (Grey proposes, the owner decides at the tag):**

- (a) Preferred: the first public tag lists `credit-items` at its then
  current version. It sends releases on the credit-series path only as
  84, and drops the branches for versions below it (the 14/19 sends to
  peers below v7, and the like for other features). Write in `WHITE-001-first-public-release.md`: "a
  feature's lowest supported version at the tag is the version the tag
  lists".
- (b) Or keep every pre-tag version path in the tag. Then each must stay
  tested in every later build, and 14 can't retire until a later floor
  is set by a plan.

Either way, write the floor down before the tag so it isn't decided by
accident. The same choice applies to type 11 when the pool-wide path is
retired (BC4.6).

## For the freeze list

Add to the bytes that freeze at the first public tag
(`WHITE-001-first-public-release.md`):

- type 84 under `credit-items` 7: `U8 mark (0 pushed, 1 answer) ∥
  release byte form`, in the release's section;
- the rule that a node sends no release as 14 or 19 to a peer listing
  `credit-items` 7 or more, and still takes 14 and 19 from any peer.

## Handed to

Grey: W-51 is a choice to put in front of the owner before the tag. Nothing
else is asked. Black: no consensus change.
