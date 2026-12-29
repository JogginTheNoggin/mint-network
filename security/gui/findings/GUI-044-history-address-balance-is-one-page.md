# GUI-044: The History's address screen shows one page's sum as the address's Balance

| Field | Value |
| --- | --- |
| Severity | low |
| Label | in-round |
| Status | fixed; verified round 17 B @ e1e284d (one `-limit 4096` read, D508) |
| Fixed by | GUI/Blue, round 16 Part C. The address screen with no `from` follows poon's `next` up to 16 pages (4096 credits at poon's 256 a page), adding up `balance`, `holdings_count` and `credits_read` (as BigInt) and joining credits, holdings and pending, so its bold Balance is the whole address's. When the screen has a `from`, or the walk stops at its bound or on a failed read, the figures are labelled "Balance in the credits read" and "Unspent portions in the credits read", and a note says which credits are not counted, with links to the whole address or the next credits. Find takes the same walk. history.mjs: `?from=6` shows no "Balance" label and says credits before 6 are not counted; a first page with `next` is followed (`-from 7` is read) and the Balance stands unqualified; pages that never end stop at 16 reads with the note. The old code fails at the first; with the walk turned off (one page) the second fails |
| Found | GUI round 16 Part B, main @ cbede24 (#922, G9-14, D492) |
| Component | gui/web/static/views/history.js (`addrScreen`: the "Balance" fact; `addrArgs`: `poon address -credit-path [-from N] ADDRESS`) |
| Surface | local (how much the person believes an address holds) |
| Tested | Playwright against poon-gui built from cbede24, with a node Red ran itself |

## What is wrong

The History's address screen now reads `poon address -credit-path`
(D390). That read goes a page of credits at a time: 256 by default,
from `-from` on. Its `balance` sums only the holdings in the credits it
read (`CreditAddressReply` in `pkg/rpc/creditaddress.go`: "Balance
sums every holding read"). When there are more credits, `next` says
where the next page starts.

`addrScreen` shows that sum as **Balance**, in bold, as the first
figure under the address. It does not say the sum covers only the
credits read. Two cases go wrong:

- **An address with holdings in more than 256 credits.** The first
  screen's Balance leaves out every credit after the first page. The
  only sign is a line at the bottom: "poon read the credits up to N.
  Read the next credits".
- **The next page** (its link, or any `?from=` address). Balance shows
  only that page's sum. "Unspent portions" and "By credit" are also
  that page's alone.

A person checking an address on the History (theirs, or one they are
about to trust as paid) sees a balance lower than what it holds. Before
this round the screen read `poon address`, whose balance covers the
whole address.

## How to reproduce

1. Start poon-gui in a fresh home. Run
   `poon init -example -listen 127.0.0.1:0 -p2p off` and start the node.
2. Claim credits 5 and 6 with the same seed. Build a credit entry for
   each, then a pool entry for pool 1. The address holds 100 in each:
   200 in all.
3. History → find the address: Balance 200, Credits read 2.
4. Open `#/history?address=<that address>&from=6`, the address the next
   page link takes when a page ends at 5. The screen shows
   **Balance 100**, Unspent portions 1, Credits read 1, and no sign that
   credit 5's 100 is left out.

`poon address -credit-path -limit 1 <address>` shows the same thing in
poon's own output: `"balance": 100`, `"credits": {"5": 100}`, plus a
`next`. With the GUI's default of 256, the first screen goes wrong the
same way once the address holds more than 256 credits.

The PoC is `/tmp/claude-0/r16/poc/g044.mjs`.

## Suggested fix (Red does not implement)

Label the figure by what it covers whenever the page is not the whole
address, that is when `next` is set or the screen has a `from`. For
example: "Balance in the credits read" with the range, and a line by it
saying more credits remain or that earlier ones are not counted.
Better, for the address screen with no `from`: follow `next` (as
`findEntry` walks a pool's pages, up to a bound) and add the pages'
balances. Then the bold Balance is the whole address's. If the walk
stops at its bound, say so. Do the same for "Unspent portions". Either
way the GUI only adds poon's own figures.

## Test to keep

In `history.mjs`, with two credits held by one address, open
`#/history?address=A&from=<second credit>`. The screen must not show an
unqualified "Balance" of the one page. Its label or note says it covers
only the credits read.
