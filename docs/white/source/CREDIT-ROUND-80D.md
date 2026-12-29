# Credit-series Round 80: compatibility review (White, Part D)

## Summary

Black's Part D called White in on `main` at `d63b3c8` (records #941).
The round has one wire change, S9-23 (#936, D498 and D499), and RPC and
CLI changes in #929 and #931 (D500 to D502) and #932 (S9-27, D503 to
D505).

| Item | Verdict |
|---|---|
| S9-23: a peer below `credit-items` 11 refused at the hello (D498) | **compatible as the owner chose** (W-51 = A, D495). Builds at 11 keep talking as before; a pre-tag build below 11 cannot connect either way, with a clear log reason and no bad mark |
| S9-23: no release sent as 14 or 19, only 84 (D499) | **compatible**: every kept peer is at 11 and takes 84 since version 7. 14 and 19 are still taken |
| S9-23: the other features' pre-tag paths | **W-71** (backlog, before the tag): W-51's answer covers every feature, and four still have a live "not listed" path |
| #929, #931: credit-path `pools`, `unspent`, `tx`, `pending`; `address` default; `layers -entry` dropped | **compatible**: three new GET routes, read only. A new `poon` against an older node gets 404 on them. Old routes stay until S9-04 |
| #932: makers default to the credit path; `pool_wide` for the older style | **compatible**; no `node.json` field. The meaning of existing `tip` and `pending` jobs changes on upgrade (release note added) |
| Bytes of any existing message, stored formats, `node.json` form | **no change** |

**Nothing blocks the round.** One new backlog finding, W-71. The
release-note text from #936 and #932 is now in WHITE-001, "Release
notes: compatibility entries".

Checks run at `d63b3c8`:

- `go vet ./pkg/wire ./pkg/p2p ./pkg/grind ./pkg/rpc ./pkg/cli`
- `go test ./pkg/wire ./pkg/grind`
- `go test ./pkg/p2p -run 'S923|Hello|Extras|BatchTravels|BatchOf|W53|S610|S819'`
- `go test ./pkg/cli -run 'S903|S927|Grind|TestDocs'`
- `go test -short ./pkg/rpc`
- a scratch downgrade test (not committed) in a worktree at `42bf964^`

All of them pass.

## What White checked

**S9-23, the floor.**

- **Where it sits.** The check runs in `handshake` after both hellos and
  before the tracker or scope verification, inbound and outbound. A
  refused peer gets a closed connection; this node logs `peer refused at
  the hello` with reason `peer below credit-items 11: upgrade`. Nothing
  is marked or flagged, so the address is taken again once it upgrades.
  A priority peer is redialled with the usual backoff up to
  `MaxRedial`, so an old peer costs one dial and one log line per
  backoff step, no more.
- **Our own hello.** `OwnFeatures` always lists `credit-items` 11, and
  `features()` only adds `bounty` or drops `entry-weights`, so no setting
  can make a node list itself below its own floor.
- **Higher versions.** `wire.Has` is "at least", so a later build that
  lists 12 or more is kept. Raising the floor is a wire change (D498).
- **What a peer at 11 sees.** Every release goes through `wire.AsBatch`
  in `writeLoop`, for every peer, and the batch-of answer always uses
  mark 2. A peer at 11 has taken both since versions 7 and 8. Nothing
  else on the wire changes between two builds at 11.
- **Taking 14 and 19 stays,** as the retire plan's step 3 says. So do the
  version checks at or below 11 that are now always true (listed in
  #936). Dropping them is behaviour-neutral for any kept peer; White has
  no objection to doing it in one later change.
- **W-52 is met:** the below-floor peer is closed at the hello with an
  upgrade reason. **W-53's** left-out path is now dead (no kept peer is
  below 9).
- **D186 term 3** (nothing gated on a hello) is narrowed for the floor
  only. That is Black's call; for compatibility the floor is the one
  gate, and a hello that claims 11 falsely is still weighed and checked
  like any other.

**#929 and #931.** `GET /v1/credit/pools`, `/v1/credit/tx` and
`/v1/credit/pool/pending` are new and read only. `/v1/credit/holdings`
and `/v1/credit/pending` existed. The pool-wide routes (`/v1/pools`,
`/v1/unspent`, `/v1/layers`) stay until S9-04, so the Website exporter's
calls (W-68, W-70) are no worse this round. `poon address` changed its
default reply shape; GUI White cleared the History view against it
(#924). `tx -credit-path` finds a tid in memory (`FindTx`, `Where`),
with no new stored index.

**#932 and `node.json` jobs.**

- No field is added: `pool_wide` lives only in a live grind spec and the
  RPC. The saved form is unchanged.
- **Meaning on upgrade.** A `tip` or `pending` job already in
  `node.json` now runs on the credit path. That is intended (S9-27) and
  is now a release-note line in WHITE-001.
- **Downgrade.** `poon grind schedule add tip -level pool-entry` with no
  `pool_id` saves a job that an older build (scratch test at `42bf964^`)
  refuses with `grind: a job with a level targets a hash at that level:
  hash: encoding/hex: invalid byte`. `grind.Schedule` reports errors per
  job, so the older node starts and runs the other jobs; only that job
  stays off, with an unclear message. This is the same family as W-64
  (job entries freeze at the tag) and needs no new number.
- **Older node, new CLI.** The RPC decoder refuses unknown keys
  (`DisallowUnknownFields`), so `poon build -pool-wide` or `poon work
  -pool-wide` against a step 8 node is refused with a clear `unknown
  field "pool_wide"`. Plain `poon build` sends only keys a step 8 node
  knows, so that node builds a pool-wide entry as before, and the new
  CLI decodes its reply as a credit-path reply with nothing in it. That
  is mixed-version only, and the CLI and node ship together, so it is
  fine before the tag. After the tag a route's default must not change
  meaning (freeze list below).

## Findings

### W-71 (backlog, before the tag): W-51's answer covers features other than credit-items

The owner's W-51 answer (D495) is that the first tag sets each feature's
floor to the version it lists and drops the pre-tag paths. S9-23 does
this for `credit-items`. Four other features still have a live "not
listed" path at `d63b3c8` (one or more `wire.Has` gates each):
`scope5`, `discovery5`, `scope-lists` and `layers-by-arrival`. `parts`,
`release`, `layers-from` and `many-layers` have no gate left.
`entry-weights` is different: `NoEntryWeights` is a node setting, so a
peer may leave it out on purpose, and its gate must stay.

Not reachable today (every build lists all of them). **Fix (Grey):**
before the tag, for each of the four, either refuse a peer that does not
list it at the hello (one check, beside the `credit-items` floor, with
the same log reason form), or drop its gate and record in `wire.md` why
the old path can never be needed. Record that `entry-weights` stays
optional and why.

## For the freeze list

- The `credit-items` floor of 11 and the hello refusal (log reason form
  `peer below <feature> <version>: upgrade`).
- Types 14 and 19 stay registered and taken until the retire plan's
  step 3. Their numbers are never reused.
- `pool_wide` in RPC JSON and grind specs: drop it with S9-04, or it
  freezes as part of `/v1/build`, `/v1/work` and the grind spec.
- After the tag, a route never changes what its default request does
  (as `/v1/build` and `/v1/work` did here). A new meaning gets a new
  route or a field the old node refuses.
- Still open from R79: the batch rows' old range names.

## Handed to

- Grey: W-71 to the backlog (before the tag). The R80 release-note lines
  are in WHITE-001. W-52 and the W-53 path are met by S9-23.
- Black: no stored or consensus change from White's side. D186 term 3's
  narrowing is yours.
