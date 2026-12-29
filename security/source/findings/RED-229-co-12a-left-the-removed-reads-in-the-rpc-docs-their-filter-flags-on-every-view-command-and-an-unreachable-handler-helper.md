# RED-229: CO-12a left the removed reads in the RPC docs, their filter flags on every view command, and an unreachable handler helper

| Field | Value |
| --- | --- |
| Severity | Low. No fork, nothing a node takes or selects changes, and every removed route and flag answers as an unknown (checked on a live node). But the owner's rule (D596) is that nothing from the old version is left, and CO-12a's leftovers still describe or accept the pool-wide reads |
| Label (triage) | **In-round** (proposed): each part is small and sits in CO-12a's own scope (the readers). Grey decides |
| Status | fixed |
| Fixed by | BLUE-107 (D611) |
| Found | Source Round 97 Part B, on `main` e653346 (CO-12a, #1086, D610) |
| Area | `docs/modules/rpc.md` (lines 44, 92, 93, 111 to 114, 179 to 188); `pkg/cli/view.go` `addView` → `filter.ItemFlags` (`pkg/filter/filter.go`); `pkg/rpc/rpc.go` `Handler.creditRef`; `pkg/cli` `TestDocsNameRealCommands` (`droppedCommands`, `droppedFlags`) |
| For Black | Nothing: local reads and docs only |
| Tested | Live node built from e653346: `poon payment`, `holdings`, `history -below`, `tx -in-serial`, `address -credit-path=false`, `wallet balance -credit-path=false` are unknown; `pools -credit-path=false` refused. `deadcode ./cmd/...` (v0.53.0, Go 1.27.4) on 51e04af and e653346. The filter flags by running each view command with them |

## What is wrong

**1. The RPC module page still lists the removed routes as current.** `docs/modules/rpc.md` has table rows for `GET /payment` (with `rivals` and `unreadable`), `GET /holdings`, `GET /pools`, `GET /history` (with `below`), `GET /pending` and `GET /unspent`. Line 44 calls `/pools` and `/unspent` "the pool-wide reads" the view-only token may use. The Wallets section (179 to 188) still starts with `NewWalletNode` and says `Submit` "asks `GET /payment`". D610 removed all of these, and `NewWalletNode` is gone. `TestDocsNameRealCommands` only refuses removed commands and flags, not removed routes, so it passes. CO-07b's done test (`git grep -i 'pool.\?wide'`) would not catch these rows either, since most do not say "pool-wide".

**2. Every view command still takes the pool-wide FILTER flags, only to refuse them.** `poon pools`, `pending`, `unspent`, `tx`, `history`, `address` and `layers` all register `-address`, `-address-policy` and `-tid` through `filter.ItemFlags`, and list them in `-h` ("only items paying or spending these addresses"). No command uses them any more. Each one refuses them at run time ("poon pools takes no -address, -address-policy or -tid filter", "the history is a pool's, named by -pool only", "poon address names credits by -serial only"). These were the pool-wide views' filters. `-address-policy` even parses a policy before the refusal. `pools` also takes `-pool` and `-serial`, only to refuse both.

**3. `Handler.creditRef` is now unreachable.** Only `payment` and `holdings` called it. `deadcode` lists it as new on e653346 against 51e04af. Nothing else is newly dead.

## Suggested fix (Red does not implement)

1. Remove the six route rows, line 44's mention and the old Wallets text from `docs/modules/rpc.md`. Keep `NewCreditWalletNode`'s paragraph. Then let the docs test also refuse the removed routes in living pages (a `droppedRoutes` list beside `droppedCommands`).
2. Give the view commands only the flags they use: `-series` everywhere, and `-pool` or `-serial` where the command reads them. Drop `-address`, `-address-policy` and `-tid` from the views (keep `filter.Flags` for `poon watch`, which still filters a stream). A removed flag then answers as an unknown flag, as D597 asks, instead of a hand-written refusal.
3. Delete `Handler.creditRef`.

## Test to keep

- `poon pools -tid X`, `poon history -pool 1 -address X` and the like fail with "flag provided but not defined".
- The docs test fails when a living page names `GET /payment`, `/holdings`, `/pools`, `/history` (page), `/pending`, `/unspent`, `/tx/{tid}` or `/address/{addr}`.
- `deadcode ./cmd/...` lists nothing new against R97 A's base.

## Resolution

Fixed in R97 Part C by BLUE-107 (D611), by all three suggestions. The view commands register only `-series` and the `-pool` or `-serial` their credit-path read uses (`filter.ViewFlags`), so `-address`, `-address-policy`, `-tid` and an unread `-pool` or `-serial` are unknown flags, with no list of old names; `poon watch` keeps the whole filter. `rpc.md` drops the removed routes, the outside callers' "pool-wide reads" and `NewWalletNode`; `TestDocsNameRealCommands` refuses a removed route in a living page (`droppedRoute`). `Handler.creditRef` is deleted. Tests: `cli.TestBlue107ViewsTakeOnlyTheFlagsTheyRead` and the docs test, each failing with its fix reverted.
