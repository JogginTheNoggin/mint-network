# GUI-042: The Credits view checks proofs against the default node, not the node the screens use

| Field | Value |
| --- | --- |
| Severity | low |
| Label | in-round |
| Status | fixed; verified round 12 B @ 5e4c3d8 |
| Fixed by | GUI/Blue, round 11 Part C. Both checks now end with `...where.flags()`: `checkPrinted` runs `['proof', 'check', '-', ...where.flags()]` and Check a proof's `args` end with it, so a check reads the node policy Settings names, as the make forms do; with Root and Policy empty the command lines are unchanged. watch.mjs copies the default policy to `copy` (same node), sets Settings to `-root <home> -policy copy`, makes a head proof and expects its check job to run `proof check - -root <home> -policy copy` with an ok card; then sets Root to a root whose policy follows no series (`init -no-series`) and expects Check a proof to show `-root <that root>` and fail with "does not list series". Each half, reverted alone, fails the test |
| Found | GUI round 11 Part B, main @ 141ed78 (#894, G9-05, D465) |
| Component | gui/web/static/views/credits.js (`checkPrinted`: `['proof', 'check', '-']`; the Check a proof form's `args`) |
| Surface | local (whether a payment's proof is checked against the right series) |
| Tested | Playwright against poon-gui built from 141ed78, with a node in a second root |

## What is wrong

`poon proof check` looks up the proof's series in a node policy, the
one `-root` and `-policy` name (`proofSeries` in `pkg/cli/proof.go`
reads `node.json` there). It needs that policy to know the series'
batches, so it can place the credit in its pool.

The Credits view's "A credit and its proof" and "A credit's head proof"
forms send Settings' `-root` and `-policy` (`where.flags()`). Two
commands do not:
- the check each form runs on the proof it has just made
  (`checkPrinted`);
- the Check a proof form.

Both run with poon's default root and policy. A person who chose another
node in Settings, or pressed "Use the test node in these screens" (which
sets the Node policy), makes a proof on that node. The GUI then checks
it against a different node policy:

- If that policy does not list the series, every proof fails. The GUI
  then says "There is no node policy here yet. Write one on the Node
  view, or pick a root and policy in Settings": wrong advice, since
  Settings already names the right node. A test node's proofs always
  end this way in a home whose default node is on the real network.
- If that policy lists the same series with another version of its
  batches (a rival release taken there), the proof is checked against
  that version's pools. Check a proof is how a receiver checks a
  payment's proof, so the result could differ from the node the person
  chose. I did not build this second case.

## How to reproduce

1. Start poon-gui in a fresh home. Make a node in another root `X`:
   `poon init -root X -example -listen 127.0.0.1:0 -p2p off`, then
   `poon node -root X`. Claim credit 7, then `build credit -serial 7` and
   `build pool -pool 1`, each with `-root X`.
2. In Settings, set Root to `X`.
3. Credits → A credit's head proof, serial 7, Make head proof. The form
   runs `poon proof head -serial 7 -root X`, and the proof is made. The
   check under it runs `poon proof check -` and fails:
   `open <home>/policies/default/node.json: no such file or directory`,
   with the hint above. There is no card.
4. Save that proof to `X/head.json`. Check a proof shows
   `poon proof check X/head.json` with no `-root` and fails the same way.
   `poon proof check X/head.json -root X` prints `"ok": true`.

## Suggested fix (Red does not implement)

Add `...where.flags()` to both commands:
`['proof', 'check', '-', ...where.flags()]` in `checkPrinted`, and the
same at the end of the Check a proof form's `args`. Then a check uses
the node policy the screens use, as the make forms already do.

## Test to keep

In `watch.mjs` (or a Credits check), with Settings' Root set to a second
root that holds the node:
- the made proof's check draws an ok card;
- Check a proof's command line ends with `-root <that root>` and checks
  the saved file;
- with Root left empty, the existing checks still pass.
