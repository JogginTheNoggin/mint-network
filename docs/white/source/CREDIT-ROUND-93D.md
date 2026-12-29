# Credit-series only Round 93: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black on `main` at
`a0f91c0` (#1058, D605), to read the rewritten `docs/protocol/wire.md`,
including the four header-weight lines and the `pkg/p2p/peer.go` comment
from White's R92 D review. #1058 changes no byte form: code changes are
tests and doctor's notes split into `chasesNotes` (same output).

| Item | Verdict |
|---|---|
| R92 D's four `wire.md` lines | **done**: line 386's "like the header's weight" and line 611's weight-check row went with the pool-wide tables; Catching up describes the credit path; line 66's "Stated weight is never weight" now points at a Catching up that names 87, 89, the weighted versions reply and 90 |
| `peer.go:810` comment | **done**: names scope5, discovery5 and scope-lists, and says layers-by-arrival was retired (D604) |
| Message types table | **compatible**: one row for 11 to 13, 20 to 28, 40 to 54 (retired, ignored as unknown, never reused), with type 47 |
| Header, hello, floors in `wire.md` | **match the code** at `a0f91c0` (D604) |
| `entry-weights` text in the hello section | **note N1 (optional)**: still gives version 1's pool-wide meaning first |
| Forwarding, release paragraph | **note N2 (optional)**: still says "a node that does not know the type ignores it", from type 14's days |
| Stored formats, `node.json`, RPC | **no change** |

**Nothing blocks the round.** No new finding; two optional wording notes.

Checks run at `a0f91c0`:

- `go test ./pkg/cli -run 'TestDocs|TestModulePages|C50'`
- `git grep` for "header's weight" and "stated weight in the header" in
  `docs/` outside the archives and records: none left.
- a read of `wire.md`'s Header, Message types, Hello, Forwarding,
  Replies and Catching up against `pkg/wire` and `pkg/p2p`.

All of them pass.

## What White checked

### The header and the four lines

- The header table lists version, type, section, request id, chunk,
  flags, hops; `wire.EncodeFor` and `DecodeFor` write and read the same.
- "The header carries no stated weight" follows the table. The next
  paragraph ("Stated weight is never weight ... see Catching up") now
  reads as a rule about the bodies' stated weights, which Catching up
  lists. It could sit under Catching up instead of Header; not needed.
- Forwarding names type 13 and the `no_notices` setting as gone (CO-02,
  RED-225), and says how the credit path passes a raised tip on (D518)
  and weighs peers (88).
- Replies and Catching up describe only the credit path's asks and say
  which pool-wide forms went with CO-02.

### N1: `entry-weights` in the hello section

The registered-features line still opens `entry-weights` with "D211,
D213: every reply that names entries, and every forwarded entry or
layer, may carry entry stats to this node", then "at version 2, credit
and pool entries go as message 90". The first half is version 1's
pool-wide meaning; no such reply or forwarded item exists now.
`pkg/wire/hello.go` already says it right (D604). Suggested text:
"`entry-weights` (at version 2, D340: credit and pool entries sent to
this node may go as message 90 with their stat; version 1's meaning went
with the pool-wide path, D604; not listed by a node whose
`p2p.no_entry_weights` is set, GREEN-067)". Any Part A, or CO-07's
milestone 2 part.

### N2: the release paragraph in Forwarding

"A node that does not know the type ignores it, as it ignores every
unknown type, so the protocol version stays 1" was written for type 14.
Releases now go only as 84 to peers at the credit-items floor (D498,
D516), and the paragraph does not name a type. Suggested: name 84, and
drop the sentence about not knowing the type. Wording only.

## For the freeze list

No change from R92 D: the header (no stated weight), the hello features
and floors as listed there. `wire.md` now matches them.

## Handed to

- Grey: R92 D's doc items done. N1 and N2 are optional wording for any
  Part A.
- Black: no wire, stored-format or consensus change from White's side.
