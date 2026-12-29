# BLUE-108: the wallet drops the rival and ahead fields only the removed read filled

| Field | Value |
| --- | --- |
| Fixes | RED-230 |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `e653346` (Source round 97 Part A, CO-12a, D610) |
| Code | `b5925c8` |
| Decisions | D611 |
| Review | Wallet habits only (a holder's display, not a rule). Black R97 terms: fill from `GET /v1/settlement` or remove the dead fields; add no new payment or safety measure (D603); keep the margin to direct conflicts (C42.2); nothing on the node side changes. Red's suggestion 1 (remove) is taken. |

## Summary

- **`pkg/wallet/watch.go`:** `LegStatus.Rival`, `Ahead` and `Rivals` go, and so does the loop in `status` that set them from `Status.Rivals`. `Settled` drops its `!l.Ahead` check, which could no longer be false. It stays "every leg selected, from(e) at least the threshold", which never read the margin (B3.28).
- **`pkg/wallet/node.go`:** `Status.Rivals` and the `Rival` type go. Since D610 the credit read (`rpc.WalletNode.creditPayment`, from `GET /v1/settlement`) is the only `Payment`, and it never filled them, so every leg printed `"ahead": true` with no rival.
- **`pkg/rpc/walletnode.go`:** `creditPayment`'s comment says the wallet takes no margin.
- **Docs:** `docs/modules/wallet.md` (summary, Refresh, Settled, tests, types: no `Rival`) and `docs/modules/rpc.md` (Wallets) say the margin against a known rival is the node's to show, in `poon settlement`.
- **Why not show the margin in the wallet (suggestion 2):** it would add a display the design does not ask of the wallet, and the node already shows it (`GET /v1/settlement`'s `margin`, D393, D394). JSON loses `ahead`, `rival` and `rivals`; no GUI view reads them (none in `gui/web/static`).

## Tests

- `wallet.TestDroppedVoidAndRivals`: with a lighter rival entry held, the leg stays selected and its JSON names no `ahead`, `rival` or `rivals` (`assertNoRivalFields`). The old check of the rival fields went with the fields (a removed field, not a loosened test). The rest (dropped, resend, void once the rival wins) is unchanged. With `Ahead` put back on `LegStatus` it fails: `a leg names "ahead": {..."ahead":true}`.
