# Credit-series Round 70: compatibility review (White, Part D)

## Summary

Black's Part D called White in for the R70 wallet lane on `main` at
`b52c09b` (#803, merged through #805), and for the format question in
Red's RED-215 (#806). What matters for compatibility:

- **D378 (S8-07, RK5.5):** wallet file format 2. Key derivation and the
  sealed seed use the `PO-` tags (`PO-wallet-<alg>-v1`,
  `PO-wallet-seed-v1`). A format 1 file with a sealed seed or derived keys
  is refused (`ErrOldWallet`). A format 1 watch-only file (no seed, no
  keys) is read as format 2 and written as format 2 at its next save.
- **D377 (S8-07, W-67):** proof files get a kind and a format. A head
  proof is `format: 1` with no kind. A new credit proof is `kind:
  "poon-credit-proof"` (`brand.KindPrefix` + `credit-proof`), `format: 1`, carrying the head proof, the pool entries
  below it back to an anchor, and the credit chain from the credit root.
  `DecodeProof` reads the kind and format first, then the rest strictly.
- **D379 (RK5.4):** an unsigned payment leg gains an optional
  `credit_id`, and a leg's signatures are checked against its own
  transaction before submit.
- **RED-215 (#806, backlog):** a credit proof always carries the whole
  credit chain from the credit root, so it grows without limit.

| Item | Verdict |
|---|---|
| Format 1 wallet with a seed or keys | **refused, as the design says** (S8-07's RK5.5): no key reuse across tags, and the message names the way out and holds no secret |
| Format 1 watch-only wallet | **compatible**: read as format 2. Once saved, an older build can't open it (see the note) |
| Format 2 wallet read by an older build | **refused** with `unknown format 2`. Nothing is half read |
| Unsigned payment file with `credit_id`, across versions | **compatible** both ways: older readers keep the unknown key (`keepjson`), and newer readers skip the check when it is missing |
| Proof files (W-67) | **done** as White suggested: the format is read first, with a clear message, then strict. **W-67 is closed** |
| Credit proof form and RED-215 | **compatible today**. White's advice on the format choice is below |
| Wire and stored node formats | **no change** |

**Nothing blocks the round.** No new finding: W-67 is closed, and there
are two notes, on the watch-only one-way move and on RED-215.

Checks run at `b52c09b`:

- `go vet ./pkg/wallet ./pkg/rpc ./pkg/cli ./pkg/creditpool`
- `go test ./pkg/wallet ./pkg/creditchain`
- `go test ./pkg/rpc -run 'S807|Blue097|S817|Proof'`
- `go test ./pkg/cli -run 'S807|Blue097|Proof|Sign|Wallet'`

All of them pass. The RK5.5 test in `pkg/wallet/s807_test.go` covers a
seeded format 1 file, a format 1 file with keys, and a watch-only
format 1 file.

## What White checked

- **The refusal of format 1 is right.** A seed sealed under
  `PoON-wallet-seed-v1` can't be opened under the new AAD. Converting it
  would derive new keys and leave the holdings at the old addresses.
  Keeping both derivations would reuse a seed across tags. Refusing it
  with instructions (pay the holdings out with the release that made the
  wallet, then retire it) is the only choice with no key reuse, and the
  message holds no secret. No release has shipped a format 1 wallet, so
  only in-house test wallets are affected (see "Handed to").
- **Watch-only conversion.** A watch-only file holds no seed and no
  `keys`, so nothing in it was made under a tag. `Open` reads it as
  format 2, and `Hold` accepts either format while a file is held. Its
  `policies` may name public keys of another wallet that was format 1.
  Those keys are still valid to watch, but that wallet now needs the
  older release to sign.
- **Downgrade.** An older build refuses any format 2 file with
  `wallet: <path>: unknown format 2`. It refuses the whole file and never
  half reads it. The message doesn't say that a newer release made the file.
  That is the same pattern as W-62, which is optional to fix here as
  well.
- **Payment files between a watch-only wallet and a cold signer.**
  `UnsignedLeg` keeps unknown keys (`keepjson.Kept`), so an older cold
  signer passes a newer `credit_id` through unchanged. A newer submitter
  checks `credit_id` only when it is set, so an older unsigned file still
  submits. The new signature check refuses only signatures that don't
  verify on the leg's own transaction. Nothing changes in the
  transaction bytes or the TID.
- **Proof files.** `DecodeProof` peeks `kind` and `format` and refuses a
  missing or other format with a message naming both formats, before the
  strict decode. A head proof nested in a credit proof carries its own
  `format`. Kept proofs live beside the wallet in `<wallet>.proofs/`, so
  the wallet file's form doesn't change, and an older build ignores the
  folder.

## Notes

### The watch-only move is one way (no new number)

A format 1 watch-only wallet becomes format 2 at its first save on the
new build. After that, an older build refuses it, although nothing in it
needs format 2. This is acceptable before the tag, since no release
shipped format 1, but it is the pattern to avoid after the tag. A
release that bumps a file's format should write the new format only when
the file uses something the old format can't hold, or should say at
start that the file will move to the new format.

### RED-215 and the credit proof format

White agrees with Red that this has to be decided before the tag.
Because a proof is handed to other people, every checker that is out
there reads only the formats it knew when it shipped. With the format
number from W-67, a later `since` field (a proof that starts at a credit
entry the receiver already trusts) can come in credit proof format 2
without breaking anyone. But every format 1 checker would refuse such a
proof with "a newer release made it", so receivers would have to upgrade to
check a trimmed proof.

White's suggestion for Grey's triage:

- **Preferred:** add `since` to credit proof format 1 before the tag
  (Red's fix 1). Every tagged checker can then read both a full proof
  and a trimmed one.
- **Otherwise:** keep format 1 as the full chain only, and write in the
  freeze list that a trimmed proof is format 2.

Red's fixes 2 and 3 (a size warning, and a page on `GET
/v1/credit/chain`) are local and need no format decision.

## Still open from earlier

W-62 to W-66 are still backlog. W-67 is closed by D377.

## For the freeze list

- Wallet file format 2. The tags `PO-wallet-<alg>-v1` and
  `PO-wallet-seed-v1` fix every key, and they never follow a rename.
  Format 1 is refused unless it is watch-only.
- Head proof `format: 1`. Credit proof `kind: "poon-credit-proof"`,
  `format: 1`. The kind follows `brand.KindPrefix`, so after a rename it
  needs W-26 (readers accept the old prefix too), like every other shared
  file kind. Its fields are `series`, `head_proof`,
  `pool_entries_below`, `anchor` and `credit_chain`. Both are strict
  within their format, and a new field means a new format. Whether
  `since` joins format 1 is Grey's call on RED-215.
- `UnsignedLeg.credit_id` is optional and is `pool_id/serial` in
  decimal.

## Handed to

- Grey: close W-67. Decide the RED-215 format question before the tag
  (White prefers `since` in format 1).
- The coordinator, for the owner: wallets made on the owner's test
  machine before this round (format 1) no longer open with this build.
  The message explains what to do: with the build that made the wallet,
  pay its test coins to a wallet made with this build. Only testnet coins
  are affected.
- Black: no wire or stored node change. The wallet tags are local.
