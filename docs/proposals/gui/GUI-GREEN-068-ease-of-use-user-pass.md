# GUI-GREEN-068: Ease of use after the new look, a user pass (Round 5 B)

| Field | Value |
| --- | --- |
| Status | partly accepted |
| Based on | main @ 202151c |
| Area | gui/web/static/style.css (done-step buttons); views.js (jump bar), views/bounty.js, views/settings.js, views/policies.js, views/pools.js |
| Effort | small (built) + medium (proposed) |
| Decided by | Grey, round 6 Part A: 1 (as one menu when narrow), 2 (as a link on the picker, since an empty Wallet file field means wallet.json, not no wallet), 3 and 5 built; 6 was already so (the command sits under Show commands); 4 and 7 not built (7: the owner keeps the look as it is) |

## Summary

I used all 14 views of poon-gui at 1280 px, in light and dark, and again at phone width (390 px). The grouped menu, the step cards and the filled marks read well. Nothing overflows sideways and every text passes WCAG AA (the lowest ratio is about 5.1).

## Built here

- **A finished step's buttons are quiet.** On Getting started a done step kept its filled primary button, so it competed with the next step. Done steps now show an outline button; the next step stays the loud one. One CSS rule.

## Proposed (not built here)

1. **The jump bars are heavy.** Wallet has 18 chips; on a phone the bar fills a screen and each chip is about 26 px high. Offer a single "Jump to" select below 700 px, or group the chips.
2. **Wallet leads with what is rare.** Create a wallet sits last, yet it is the first thing a new person needs. Put Create first while no wallet file is chosen.
3. **Settings controls do not line up**, and the theme select is unstyled next to the other fields.
4. **Pools and payments duplicates Ledger** (see GUI-GREEN-067, item 4): turn its mint and payment lookups into links to the Ledger.
5. **Bounty shows poon's raw refusal before the friendly line.** Show the line ("In Node policies, Set limits: bounty.post on") first and poon's words under it.
6. **Node policies show raw text** in places; **fix lines in Health check still show a command**. The fix buttons exist, so show the command only under Show commands.
7. **Dark mode: panel and page are close in tone.** Panels read as one slab. Look B or C in GUI-GREEN-069 separates them better; otherwise lighten `--panel` by a step.

## White's checklist, for this change

| Line | Answer |
| --- | --- |
| 2. CHANGELOG and FEATURES | A sentence on the GUI bullet |
| 6. Only through pkg/cli | Unchanged |
| 8. Browser storage | Unchanged |
| 9. `/api/` shapes | Unchanged |
| 14. e2e | See the PR |

## Cost and risk

One CSS rule. No rule, consensus, policy or `/api/` change.
