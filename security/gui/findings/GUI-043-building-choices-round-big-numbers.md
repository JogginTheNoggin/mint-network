# GUI-043: Building choices shows the wrong pool and credit numbers in the for list once they pass 2^53

| Field | Value |
| --- | --- |
| Severity | low |
| Label | in-round |
| Status | fixed; verified round 16 B @ cbede24 |
| Fixed by | GUI/Blue, round 15 Part C. `buildParts`' `onResult` reads `poon policy build` with `parseJSON` (render.js), so the for list's pools and credits stay exact as BigInt and `render` draws them as printed; `buildView`'s checks are unchanged. watch.mjs sets `-for <series>/credits=9007199254740993,18446744073709551615` from a shell, reopens Node policies, and expects the card to show both numbers and neither rounded value; on the old code it fails at the first |
| Found | GUI round 15 Part B, main @ 42d5543 (#915, G9-13, D490) |
| Component | gui/web/static/views/policies.js (`buildParts`, the Building choices panel's `onResult`: `JSON.parse(r.out)`) |
| Surface | local (whether the person sees which pools and credits the node builds for) |
| Tested | Playwright against poon-gui built from 42d5543, with a node policy written by `poon policy build` |

## What is wrong

`poon policy build` prints the node's `build.for` list. Each entry's
`pools` and `credits` are `uint64` (`BuildFor` in
`pkg/nodepolicy/nodepolicy.go`), and `-for` takes any `uint64`
(`parseBuildFors` in `pkg/cli/policybuild.go`).

The new Building choices panel reads that output with `JSON.parse`. It
then draws the for list with `render(b.for)`. `JSON.parse` rounds every
whole number above 2^53 to the nearest double, so the card shows other
numbers than the ones the node holds. The rest of the GUI reads poon's
output with `parseJSON` (render.js), which keeps these numbers exact as
BigInt. The Credits view's new reads (`drawRead`) and the claim line
(`poon credit batch`) also use `parseJSON`. Only this panel does not.

What can go wrong:
- The card tells the person the node builds for credits it does not
  name, and hides the ones it does.
- `-for` replaces the whole list. A person who adds one credit by
  copying the card's numbers into Set building choices saves the rounded
  numbers. The node then stops building for the credits it had.

The output as printed, folded under the card, is right. The card is
what the person reads, though.

## How to reproduce

1. In a fresh home, run `poon init`, then
   `poon policy build -for <any series id>/credits=9007199254740993,18446744073709551615`.
   poon prints both numbers exactly.
2. Start poon-gui and open Node policies. Look at Building choices.
3. "Builds only for" shows credits `9007199254740992` and
   `18446744073709552000`.

The PoC is `/tmp/claude-0/r15/poc/g043.mjs`. It prints the card's text.

## Suggested fix (Red does not implement)

In `buildParts`' `onResult`, read the output with `parseJSON` (import
it from `../render.js`) in place of `JSON.parse`. `render` already
draws BigInt values. The checks `buildView` makes (`b.off`,
`b.max_for`, `b.max_list`) work the same on what `parseJSON` returns.

## Test to keep

In `watch.mjs`, after `poon policy build -for <series>/credits=9007199254740993`,
the Building choices card shows `9007199254740993`.
