# RED-230: the wallet still reports rivals and "ahead", which only the removed pool-wide payment read filled, so every leg says ahead: true

| Field | Value |
| --- | --- |
| Severity | Low. The wallet's settled verdict matches the Credit-series rule (B3.28: settled never reads the margin), so no payment settles that should not. But `wallet status` and `receive` print `"ahead": true` and no `rival` for every leg, even when the node knows a rival history with a conflicting spend that is ahead (`GET /v1/settlement` shows `margin.behind`). A receiver reading `ahead` is told something the node does not say |
| Label (triage) | **In-round** (proposed): a leftover of the read CO-12a removed (D596, D610). Grey decides |
| Status | fixed |
| Fixed by | BLUE-108 (D611) |
| Found | Source Round 97 Part B, on `main` e653346 (CO-12a, #1086, D610) |
| Area | `pkg/wallet/node.go` (`Status.Rivals`, `Rival`); `pkg/wallet/watch.go` (`LegStatus.Rival`, `Ahead`, `Rivals`; `status`; `Settled`'s `!l.Ahead`); `pkg/rpc/walletnode.go` `creditPayment`; `docs/modules/wallet.md` (lines 245 to 257) |
| For Black | Wallet habits only, not a rule (AGENTS.md: `pkg/wallet` is a holder's habits). Settled already follows B3.28 in effect |
| Tested | By reading. `creditPayment` (the only `Payment` since D610) builds `wallet.Status` from `GET /v1/settlement` and never sets `Rivals`, though the reply carries `Margin` (D394). The removed pool-wide `Payment` was the only code that filled `Rivals` |

## What is wrong

`wallet.status` sets `ls.Ahead = true`, then lowers it only if `st.Rivals` names a heavier rival. Before D610, only the pool-wide `WalletNode.Payment` filled `st.Rivals` (from `PaymentReply.Rivals`). The credit read never did, and it is now the only read. So on every leg:

- `rival` and `rivals` are always absent, and `ahead` is always `true`.
- `Settled` still checks `!l.Ahead`, which can never be false. That check is dead.
- `docs/modules/wallet.md` still says `Refresh` reads "the rivals the node keeps on inactive branches" and that a leg settles only when "ahead of every known rival".

The node does know rivals on the credit path. `GET /v1/settlement` returns `margin` (rival tip, rival weight, `behind`) when the transaction is selected and a held history spends one of its inputs (D393, D394). So the wallet prints `ahead: true` in exactly the case where the node says it is behind.

## Suggested fix (Red does not implement)

Either way, settled keeps not reading the margin (B3.28).

1. **Drop the leftovers:** remove `Status.Rivals`, `wallet.Rival`, `LegStatus.Rival`, `Ahead` and `Rivals`, and `Settled`'s `Ahead` check. Fix `wallet.md` to match. GUI-facing only if a GUI view reads `ahead` (none found in `gui/web/static`), but tell the coordinator, since the JSON loses fields.
2. **Or show the credit path's margin:** fill a leg's margin from `SettlementReply.Margin` as a display field (rival weight, behind). Keep it out of `Settled`, and say so in `wallet.md`.

## Test to keep

- A selected payment with a held rival that conflicts and is ahead. `wallet status -o json` does not print `"ahead": true` for it: either no `ahead` field (fix 1), or the margin shows `behind` (fix 2). The settled verdict at the same threshold is unchanged.

## Resolution

Fixed in R97 Part C by BLUE-108 (D611), by suggestion 1 (drop the leftovers), on Black's terms. `LegStatus.Rival`, `Ahead` and `Rivals`, `wallet.Rival`, `Status.Rivals` and `Settled`'s ahead check are gone; `wallet.md` and `rpc.md` say the margin is the node's to show (`poon settlement`, `GET /v1/settlement`). No new measure; settled is unchanged (B3.28). Test: `wallet.TestDroppedVoidAndRivals` checks a leg with a held rival names no `ahead`, `rival` or `rivals`, and fails with `Ahead` put back.
