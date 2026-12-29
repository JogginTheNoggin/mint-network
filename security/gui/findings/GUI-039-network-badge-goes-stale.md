# GUI-039: The network badge and the money confirms keep an old answer after the node policy changes elsewhere, and some spending confirms don't name the network

| Field | Value |
| --- | --- |
| Severity | low |
| Status | fixed; verified by GUI/Red catch-up round 4 B @ b4f07d9 (see GUI-040 for a gap the refresh opens) |
| Fixed by | GUI/Blue, round 3 Part C. A money form (`money: true`) reads the network again (`network.refresh()`) before it builds its confirm, so the line names the node policy as it is when Pay is pressed, whatever changed in another tab or a shell; the badge follows. The page also reads it again on `visibilitychange` (shown) and window `focus`. Wallet Submit, which sends a co-signed payment, is now a money form. Bounty Post an offer stays as it was: posting spends nothing, and Pay a claim already names the network. gui/e2e/network.mjs changes the policy from a shell (`poon policy use`) under an open page, checks that Pay's and Submit's confirms name the new network and that a focus event turns the badge, and fails on the old code |
| Found on | main @ f0178e5 (#422, Blue's GUI-038 fix; #423) |
| Component | gui/web/static/network.js (`refresh`, `confirmText`, `after`); views.js (`form`, `money`); views/wallet.js (Submit), views/bounty.js (Post an offer) |
| Surface | local (what the user believes a payment spends) |

## Summary

GUI-038's fix reads the network once and keeps the answer. network.js
asks `poon policy export` again only:

- when the page loads;
- when Settings' root or node policy changes;
- after a job in this page with `init` or `policy` in its words;
- on each Health check.

`confirmText` then uses that kept answer. Nothing reads it again when a
confirm opens, when a view opens, or when the page comes back into view.
So a change made anywhere but this page isn't seen:

- in a second poon-gui tab or window (the same cookie, the same home);
- in a shell (`poon init`, `poon policy use`, or `poon-gui poon …`).

The badge and the confirms keep the old network. The dangerous way
round is a page that still says test while the real network is
current. Pay's confirm then starts "On the test network: these coins
are worth nothing." and Pay spends real coins from the one shared
wallet.

Separately, two forms that pay have no `money: true`, so their confirms
don't name the network at all:

- Wallet **Submit** (`poon wallet submit`), which sends a co-signed
  payment, the last step of a shared payment;
- Bounty **Post an offer**, which promises a payment (smaller: nothing is
  spent until Pay).

## Reproduction

poon-gui at f0178e5, a fresh `POON_HOME`, Playwright.

1. Tab A: Getting started, Set up a test node. The badge reads "Test
   network: coins are worth nothing".
2. Open a second tab on the same poon-gui (`window.open` from tab A, so
   it shares the sign-in). Getting started, Set up this node. Tab B's
   badge reads "Real network". poon's current policy is now `default`.
3. Back in tab A, open Wallet. The badge still reads "Test network:
   coins are worth nothing".
4. Fill Pay (to `ab12`, amount 5) and press Pay. The confirm reads:
   "On the test network: these coins are worth nothing. Run poon wallet
   pay -to ab12 -amount 5?" With Settings empty, that command runs on
   poon's current policy, which is the real one.
5. Wallet Submit (`x.json`) confirms "Run poon wallet submit x.json?",
   and Bounty Post an offer confirms "Run poon bounty post …?", with no
   network line on either page.

Reloading tab A, or a Health check, puts the badge right.

## Impact

It's the GUI-038 mistake again, only narrower: someone who believes
they're on the test network spends real coins. Getting there needs the
policy to change outside the page (a second tab or a shell), and the
user still sees the command and has to agree to it. Rated **low**.

## Recommendation

- **GUI/Blue (network.js, views.js).** Read the network again when it
  matters:
  - In `form`, for a `money` form, `await network.refresh()` before
    building the question, so the confirm always names the network poon
    reads now.
  - Refresh on `visibilitychange` (the page shown again) and `focus`, so
    a tab that's come back corrects its badge.
  - Optional: refresh when a view opens. It costs one `poon policy
    export` a view, which is a local file read.
- **GUI/Blue (views).** Add `money: true` to Wallet Submit. Bounty Post
  an offer is optional.
- **Optional, honest wording.** When the answer is old or missing, say
  so in the confirm ("Which network: not known") rather than nothing.
- **e2e (network.mjs).** Two tabs from one sign-in:
  - make tab A test;
  - in tab B, run Set up this node;
  - in tab A, expect Pay's confirm to say "On the real network.";
  - expect Wallet Submit's confirm to name the network.
