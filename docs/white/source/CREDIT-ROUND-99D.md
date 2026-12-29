# Credit-series only Round 99: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black, on `main` at
`176a5dd` (#1099, D615: CO-05b, bounty kind 1 goes). Red's RED-232
(#1100) asked White whether kind 2 offers should drop the `U64` pool field
from their bytes. White settled that with Blue before the fix was built.

| Item | Verdict |
|---|---|
| Kind 1 refused (`Check`, post, peer receive, `bounties.json`) | **compatible**: an unknown kind, as any later kind would be; its number is not reused |
| `bounties.json` holding a kind 1 offer | **compatible**: dropped at load and reported (`offer 0: its id is not its offer's`, through the daemon's dropped log); the node starts and new offers post (scratch test, below) |
| `POST /v1/bounty/post`: `entry` and `find_pool` unknown fields; reply has no `note` | **compatible**: no Source, GUI or Website caller sends them or reads `note` |
| Kind 2 offer bytes at `176a5dd` | **unchanged** (fields, then level and pool id after the salt; 129 bytes) |
| RED-232: drop kind 1's `U64` pool from the offer | **White's call: drop it**, on terms T1 to T6 (below) |
| RED-232 fix (Blue, #1101 at `a189fbd`, head `4763c6b`, BLUE-110, D616) | **compatible**; T1 to T6 met; W-78 (found in `c58c210`) met in `a189fbd` |

## Checks run at `176a5dd`

- `go vet` on `pkg/bounty`, `pkg/rpc`, `pkg/p2p`, `pkg/cli`; `go test
  ./pkg/bounty ./pkg/rpc`; `go test -short ./pkg/p2p -run
  'Blue106|S809|Bounty|Blue037'`; `go test ./pkg/cli -run
  'TestDocs|Bounty|CU18|White034|Blue040'`. All pass.
- A scratch test (not committed): post a kind 2 offer, then replace its
  raw bytes in `bounties.json` with a kind 1 encoding of the same fields,
  and `Open` the book again. The load succeeds, `Dropped()` lists the
  offer once, and a new kind 2 offer posts.
- `git grep` of `entry`, `find_pool` and `note` on the bounty routes in
  `gui/web/static`, `gui/e2e` and the Website repository: no caller.

## RED-232: the offer's pool number

The offer's common prefix still carries kind 1's `U64` pool. Kind 2 names
its pool by `pool_id` after the salt, and nothing reads or checks the
number. White's call: drop it now, before the first tag. Nothing is
tagged, D596 owes no reader for the old form, and a field nobody checks
should not freeze at the tag. Terms sent to Blue:

- **T1.** Drop the `U64` pool from the common prefix for every kind, so no
  later kind inherits it: kind ∥ series ∥ entry ∥ strength ∥ amount ∥
  count ∥ open seconds ∥ salt, then for kind 2 level ∥ pool id. Kind 2
  goes from 129 to 121 bytes, and its id changes once. A test pins the
  size and one fixed offer's id.
- **T2.** No bump to the `bounty` hello version: nodes run the same build
  before the tag, and the form freezes at the tag.
- **T3.** `bounties.json` (and the done file, if it holds raw offers): an
  old-form offer is dropped and reported, never stopping the node or
  failing the load. A test covers it. No conversion (D596).
- **T4.** A peer's old-form offer is ignored as any malformed offer is.
  No special case.
- **T5.** The GUI Bounty view reads `pool` (`gui/web/static/views/bounty.js`
  lines 95 and 111). White prefers a reply-only `pool` derived from
  `pool_id` and the series, like `LevelName`: never in the bytes or files,
  and left out for a batch layer. Otherwise, the change is GUI-facing.
  `POST /v1/bounty/post`'s `pool` input stays.
- **T6.** Rewrite `docs/protocol/wire.md` row 70 (it still says "kind (1
  layer)" and "`U64` pool", and doesn't show kind 2's level and pool id)
  to T1's form, along with `docs/modules/bounty.md` and the `Offer`
  comment.

## RED-232 fix (Blue, #1101)

White read `c58c210` and then `a189fbd`. The PR's final head, `4763c6b`,
changes only one line of wording in `docs/decisions.md` (D616) after
`a189fbd`, so the verdict stands for it.

- **T1:** the pool number is gone from every kind. A kind 2 offer is 121
  bytes, and `TestKindOneIsUnknown` pins the size and one fixed id.
- **T2:** no hello version bump.
- **T4:** no special case. A peer's old-form offer is malformed or
  unknown, as before.
- **T5:** `Offer.Pool` is `*uint64`, set only on reply copies (`shown`,
  from `PoolIndexOf`), absent for a batch layer, and never in the bytes or
  files. The GUI Bounty view's pool column is unchanged.
- **T6:** wire.md row 70, `bounty.md` and the `Offer` comment show the
  new form.
- **T3, as first built (`c58c210`):** an `exactForm` check dropped any
  stored offer whose raw bytes carried anything after this release's
  fields. That caught the old form only because it is 8 bytes longer. It
  would also drop a later release's own offers (row 70 keeps room for
  "fields a later bounty v1 adds"), so going back one release after the
  tag would lose accepted claims still owed payment. White raised it as
  W-78, below.
- **T3, as fixed (`a189fbd`):** `bounties.json` is format 2. A format 1
  file loads with its offers left out and reported in one line, the node
  starts, new offers post, and the next save writes format 2. Trailing
  bytes are allowed again. `TestBlue110FormatOneOffersAreDroppedAtLoad`
  covers both: a format 2 offer with extra bytes loads and keeps them,
  and the same file marked format 1 is dropped and reported. The done
  file stays format 1, since it is history and is not decoded from raw.
- **Checks at `a189fbd`:** `go vet` on `pkg/bounty`, `pkg/rpc`, `pkg/cli`;
  `go test ./pkg/bounty ./pkg/rpc ./pkg/vectors ./pkg/wire`; `go test
  ./pkg/cli -run 'TestDocs|Bounty|S809|CU18|White034|Blue040'`; `go test
  -short ./pkg/p2p -run 'Blue106|S809|Bounty|Blue037'`. All pass.

### W-78 (condition, met): a stored offer with later fields must not be dropped

- **Where:** `pkg/bounty/book.go`, `Open` (`exactForm`, `c58c210`).
- **What broke:** a later release's own offers, with appended fields,
  would be dropped by the release before it, along with their unpaid
  claims. That breaks "going back one release loses nothing that cannot
  be fetched again".
- **Reachable:** only after the first tag, and fixed before merge.
- **Fix (done in `a189fbd`):** a file format bump (1 to 2) marks the old
  offer form. Trailing bytes stay allowed.

## Freeze list

The bounty offer form (type 70 and the offers in 72) freezes at the first
tag with `bounty` version 1, in T1's form. `bounties.json` is format 2;
the done file stays format 1.

## Handed to

Grey (R100 A: #1101 may merge). Blue's T1 to T6 and W-78 are met.
