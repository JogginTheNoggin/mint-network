# GUI-038: The screens never say whether they act on the real network or the test network, and a later set-up switches them without a sign

| Field | Value |
| --- | --- |
| Severity | low |
| Status | fixed; verified by GUI/Red round 3 B @ f0178e5 (see GUI-039 for a gap the fix leaves) |
| Fixed by | GUI/Blue, catch-up round 2 Part C. network.js reads the network from the node policy the screens use, as `poon policy export` prints it (it reads the file, so no node needs to run): every series a test series (`params.test`) is the test network, any other series the real one. The header shows a badge beside the node policy, "Test network: coins are worth nothing" (drawn so it cannot be missed) or "Real network", read again when Settings changes, after any job with `init` or `policy` in it (views and terminal), and on each Health check. Pay, Claim a mint and Bounty Pay (a form's `money: true`) start their confirm with "On the test network: these coins are worth nothing." or "On the real network."; other confirms are as they were. Getting started's Set up this node says when it made the real network current in place of a test node. gui/e2e/network.mjs (in CI's list) checks each on a fresh home and fails on the old code. The optional Source point (`init -testnet` and `init -policy NAME -testnet` making a different policy current) is left to Source |
| Found on | main @ 5c015e2 (#420: test node set-up, D219 to D221) |
| Component | gui/web/static/app.js (`showWhere`: the header shows Settings' flags, else "default node policy"); start.js (Set up this node, Set up a test node); views/wallet.js (`payQuestion`); poon init (which policy becomes current) |
| Surface | local (what the user believes a payment spends) |

## Summary

Round 2A added a test network that sits beside the real one. Its coins are
worth nothing. But the GUI shows which network a screen acts on only
through the node policy's name, and only when Settings names one. With
Settings empty, the header reads **"default node policy"**, whichever
policy is current.

poon's `current` pointer moves on set-up:

1. On a fresh home, **Set up a test node** (`init -testnet`) writes the
   `testnet` policy and makes it current. No other policy is current, so
   `testnetNote` offers no switch. The header reads "default node policy".
2. Later, **Set up this node** (`init`) writes the real `default` policy
   and makes *it* current. The header still reads "default node policy".
   From then on, the Wallet, Pools and Bounty screens, and Getting
   started's buttons, all act on the real network. Nothing on the page
   changed.

The wallet is one file under the root (`wallet.json`), shared by every
node policy. It keeps one sequence of keys for both networks: an address
given out on the test node was key 0, and the next one on the real node
was key 1. Pay's confirm is
"Run poon wallet pay …?" (with Show commands off, only the button), and
it doesn't name the series or the network either.

So a user who learned on the test node, then set up the real one, can
press Pay believing they are still spending test coins. This is the
mistake the test network exists to prevent.

A related case: Getting started passes Settings' `-policy`. If Settings
names a policy that doesn't exist yet, `init -policy foo -testnet` writes
a test node named `foo` and makes it current. poon's output then doesn't
contain "node -policy testnet", so no note is shown. From then on, the
header's `-policy foo` doesn't say it is a test node.

## Reproduction

poon-gui at 5c015e2, a fresh `POON_HOME`, Playwright.

1. Getting started → Set up a test node. `poon doctor` says the policy
   is `policies/testnet`. The header `#where` reads "default node
   policy", and no `.testnet-note` is shown.
2. Getting started → Set up this node. `poon doctor` now says
   `policies/default`, the real network. The header still reads "default
   node policy".
3. Wallet → Pay: the line is `poon wallet pay …`, with no series or
   network named.

## Impact

Nothing is spent without the user pressing Pay and confirming it. But
the user's belief about *which money* the button spends can be wrong,
with nothing on screen to correct it. Real coins sent to a "test"
address the user typed are gone. Nothing leaks, and no rule of the
network is involved. This is about what the page says. Rated **low**,
because it takes the test-then-real order, and the user then has to act
on the wrong belief.

## Recommendation

- **GUI/Blue (app.js).** Show the network beside the node policy in the
  header, from poon's own answer. The policy's series and their
  `builtin` names are what `seriesName` already reads. For example:
  - "Test network: coins are worth nothing" when every followed series
    is a test series (`testnet`, `testnet-quick`, or a series made with
    `-testnet`);
  - "Real network" otherwise.

  Re-read it on `where.onChange`, after any `init` job ends, and when
  the Node view's Health check runs. Style the test badge so it can't be
  missed.
- **Pay, Claim and Bounty Pay confirms.** Add one line: "On the test
  network: these coins are worth nothing", or "On the real network". Use
  the same answer as the header.
- **Getting started.** After Set up this node, when a test policy was
  current before, say so: "The screens now use the real network (the test
  node is still under Settings, Node policy testnet)". This is the
  reverse of `testnetNote`.
- **Optional, Source's call.** `init -policy NAME -testnet` makes NAME
  current, while `init -testnet` leaves the current policy alone. One
  rule for both would let the GUI's note work in either case.
- **e2e (qol.mjs).** On a fresh home: Set up a test node, and expect the
  test badge. Then Set up this node, and expect the real badge. Pay's
  confirm text names the network.
