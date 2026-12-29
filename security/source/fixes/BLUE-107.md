# BLUE-107: the views take only the flags they read; the removed routes leave the docs; creditRef goes

| Field | Value |
| --- | --- |
| Fixes | RED-229 |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `e653346` (Source round 97 Part A, CO-12a, D610) |
| Code | `b5925c8` |
| Decisions | D611 |
| Review | Local flags, docs and dead code only. Black R97 terms: a removed filter flag is a plain unknown flag, with no list of removed names (D597). No consensus, wire or stored-format change. |

## Summary

- **`pkg/filter`:** `ViewFlags(fs, pool, serial)` registers `-series` and, when asked, `-pool` and `-serial`. It replaces `ItemFlags`. `Flags` (every filter flag, with `-kind`) stays for `poon watch`.
- **`pkg/cli/view.go`:** `addView(fs, name)` gives each view the flags its read uses: `pending` `-pool` and `-serial`; `history` and `layers` `-pool`; `unspent`, `tx` and `address` `-serial`; `pools` neither. `addWatch` gives `watch` the whole filter. The hand-written refusals of `-address`, `-address-policy`, `-tid` and an unread `-pool` or `-serial` (in `creditView`, `creditTxView`, `creditHistory`, `levelLayers`, `creditAddress`) are gone: such a flag now fails at parsing with "flag provided but not defined".
- **`pkg/rpc/rpc.go`:** `Handler.creditRef` deleted (only the removed `payment` and `holdings` handlers called it; the build proves no caller is left).
- **Docs:** `docs/modules/rpc.md` drops the removed routes (`GET /payment`, `/holdings`, `/pools`, `/history` page, `/pending`, `/unspent`, `/tx`, `/address`), the outside callers' "pool-wide reads" (the website exporter must move to `/credit/pools` and `/credit/holdings`, W-68) and `NewWalletNode`'s paragraph, and says the views are the credit-path routes. `running-a-node.md` section 4c, `poon.md`'s filter paragraph and `filter.md` describe the views' flags. `roadmap.md`'s milestone 6 line names the payment read without its removed route.
- **Docs test:** `TestDocsNameRealCommands` refuses a removed pool-wide route (`droppedRoute`: `GET /path` or a quoted `/path`, with or without `/v1`) in any page outside the records. The credit-path routes (`/credit/pools`, `/pool/history`, `/history/export`) do not match.
- **Not in this fix:** the GUI's stale LEFT_OUT entries in `gui/e2e/parity.mjs` for these flags (harmless: parity checks only flags poon lists; GUI's CO-08).

## Tests

- `cli.TestBlue107ViewsTakeOnlyTheFlagsTheyRead` (new): each removed flag on each view is "flag provided but not defined", no view's `-h` offers a pool-wide filter, each kept flag parses, and `watch -h` lists the whole filter. With the views given `filter.Flags` again it fails 42 checks.
- `cli.TestDocsNameRealCommands`: with a `GET /payment` row put back in `rpc.md` it fails ("a pool-wide read's route, removed").
- `deadcode ./cmd/...` could not run here (x/tools v0.53.0 reported type errors in the Go 1.27.4 standard library on both base and head); the build after the deletion shows `creditRef` had no caller.
