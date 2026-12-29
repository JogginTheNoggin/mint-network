# Credit-series Round 69: compatibility review (White, Part D)

## Summary

Black called White into Part D for BLUE-097 (branch
`claude/project-thread-h0luti` at `1b590ed4`, which fixes RED-213 and
RED-214) on Grey's R69 base, `main` at `d8fb7f7` (#795, S8-17 head
proofs, D375). What matters for compatibility:

- **A new `node.json` key, `credit.proof_window`:** floor 1, ceiling
  1,024, default 64, and 0 or left out means the default. The view token
  is served a head proof only as of the selected tip or one of the last
  `proof_window` pool entries. The full token is served as of any held
  pool entry.
- **The `poon proof check` output** gains `head_matches_pool_entry`,
  `not_checked` (a list) and `note`. A proof whose pool entry fails
  `poolentry.CheckForm` (under the minimum entry strength) is now
  refused.
- **The head proof file itself** (from #795): `poon proof head` writes
  it, and `poon proof check` reads it with no node.

| Item | Verdict |
|---|---|
| `credit.proof_window`: upgrade, downgrade, bundle | **compatible**: the same path as R63's `credit.pending_tx_per_credit`. It is `omitempty` inside the `credit` object, so an older build keeps it (W-1), and an older build refuses a bundle that sets it, as a whole (W-62) |
| `poon proof check` output fields | **compatible**: fields are only added, and the command is new this round (#795), so no release has printed the old form |
| `CheckForm` in the check | **compatible**: a proof made by an honest node names a pool entry that passed the same check when the node took it, so no honest proof is refused |
| The view token's 403 past the window | **compatible**: a read limit with a clear message naming `credit.proof_window` and the full token file |
| Head proof file form | **compatible today**. It has no format number and a strict reader: W-67 (backlog, before the tag) |
| Wire and stored formats | **no change** |

**Older nodes and files keep working, and nothing blocks the round.**
There is one new backlog finding, W-67, about the proof file, and it
should be settled before the tag.

Checks run at `1b590ed4`:

- `go vet ./pkg/nodepolicy ./pkg/rpc ./pkg/cli ./pkg/poolhist ./pkg/creditpool ./pkg/engine`
- `go test ./pkg/nodepolicy ./pkg/poolhist`
- `go test ./pkg/rpc -run 'Blue097|S817|Proof|Route'`
- `go test ./pkg/cli -run 'Blue097|S817|Proof'`

All of them pass, including the four `TestBlue097*` tests.

## What White checked

- **`credit.proof_window`.** It is in `Bounds()` and in `TestLimitsBounds`,
  with `CreditConfig` taking it as for the other credit limits. The key
  sits in the `credit` object like R63's `pending_tx_per_credit`. In R63
  White ran the older build on that exact shape: the key was kept and
  written back, and a bundle that set it was refused whole. Nothing in
  this round changes either path. The key only limits what this node
  serves to the view token, never what it takes, keeps or selects.
- **The head table goes back to the tip.** `poolhist.Pool.Proof` now
  defers `moveTo(p.tip)`. This is in memory only, and the next reader
  starts at the tip. No stored form is involved.
- **The `poon proof check` output.** The output is JSON on stdout, a local
  form. The GUI parity list does not use it. The new fields are only
  added, and `ok` still means "every listed check passed". The
  `not_checked` items and `note` are prose, so a script should key on
  `ok` and `head_matches_pool_entry`, not on the wording.
- **Who reads a head proof.** Unlike the other files White has reviewed,
  a head proof is made to leave the node. The owner of a credit hands it
  to someone with no node, who checks it offline (S8-17, and S8-07 later
  keeps such proofs in the wallet). So the reader may be a different,
  older or newer release than the writer.

## Findings

### W-67 (backlog, before the tag): give the head proof file a format number

The proof file, `{"series", "proof": {...}, "pool_entry_bytes"}`, has no
version, and `poon proof check` decodes it with
`DisallowUnknownFields`. Strict is right: a proof with a field the
checker doesn't know must never be read as more checked than it is. But
if a later release adds a field (for example, the pool entries and
weight above it, which `not_checked` says a verifier needs), every older
checker answers with a bare `json: unknown field` error. Nothing tells
the person that a newer release made the proof. Once proofs are kept in
wallets and passed between people, that form is frozen.

**Suggested fix:** add `"format": 1` to `rpc.HeadProof` now. `proof head`
writes it. `proof check` refuses a missing or different format with
"this release reads head proof format 1: a newer release made it", before the
strict decode, as `ReadBundle` does. Keep the strict decode within
format 1. Add a test with a format 2 proof and one with no format. The
proof is new this round, so no released file lacks the field. Freeze
list: a new proof field needs a new format.

## Still open from earlier

W-62 to W-66 are still backlog. This round's bundle case is another
case for W-62.

## For the freeze list

- The head proof file: `format` (after W-67), `series`, `proof`
  (`pool_id`, `credit_serial_id`, `pool_entry`, `head`, `siblings`) and
  `pool_entry_bytes`. Strict within a format.
- `credit.proof_window`'s name and its "0 or left out means the default"
  rule freeze. Its default, floor and ceiling are local.
- `poon proof check` output: `ok` and `head_matches_pool_entry` are the
  fields to rely on. `not_checked` and `note` are prose and may be
  reworded.

## Handed to

- Grey, for a later Part A: W-67 (backlog, before the tag).
- Black: no wire or stored change. The proof window limits only what is
  served to the view token.
