# Clean-up Round 87: compatibility review (White, Part D)

## Summary

The coordinator called White into Part D beside Black on `main` at
`a2e1501` (records #1021) for W-73 as built (#1017, D589 and D590).

| Item | Verdict |
|---|---|
| A later grind job `target` keyword refuses that job (D589) | **as asked** in R86 D: the node starts, the entry is kept byte for byte |
| An `hours` value this release cannot read refuses that job (D589) | **as asked** |
| Malformed known forms (`tx:` with a bad TID or no `until_from`, an empty target) stay whole-file errors | **as asked** |
| Writes that type a refused job get 422 `invalid` (D590) | **compatible**: same code as before, new message text (GUI-facing, in #1017's body) |
| Wire, stored formats, `node.json` form | **no change** |

**Nothing blocks the round. W-73 is closed.** Two optional notes on
wording (N1, N2) for any later Part A; neither needs a round.

Checks run at `a2e1501`:

- `go vet ./pkg/nodepolicy ./pkg/rpc ./pkg/cli`
- `go test ./pkg/nodepolicy ./pkg/rpc -run 'W6|W73|Grind|Bundle|S803'`
- `go test ./pkg/cli -run 'W64|W73|TestDocs|Grind'`
- a scratch `node.json` (not committed) on the `a2e1501` build: one good
  job with no `hours`, one with target `batch:later` (written with extra
  spaces inside the entry), one with hours `mon-fri 22-06`, and one with
  target `tips`.

All of them pass.

## What White checked

- **The node starts.** On the scratch file, the node logged "node.json
  holds grind jobs this release refuses; the other jobs start" with all
  three refused jobs and their reasons, and the grind manager logged
  each. The good job (no `hours`) loaded and waited for pending
  transactions as usual.
- **Kept byte for byte.** `poon grind schedule set -threads 1` through
  the running node saved `node.json`. The `batch:later` entry kept its
  extra spaces and the `mon-fri 22-06` entry was unchanged, so Save
  writes back the file's own bytes (the W-72 placeholder path).
- **Listed.** `poon grind jobs` lists the refused jobs, and
  `poon doctor` warns under `policy`, naming each with
  "(a newer poon?)".
- **Which targets are refused alone.** `laterTarget` leaves out `tip`,
  `pending`, any `tx:` prefix, a valid hash and anything over 64 bytes,
  then takes `[a-z0-9-]+` with an optional `:` and printable ASCII. So a
  bad TID after `tx:` stays a whole-file error, as R86 D asked. That
  freezes the `tx:` value form: a later release cannot extend `tx:`
  without it stopping a tagged node, so a new form needs a new keyword.
  This goes on the freeze list.
- **Hours.** Any value `ParseHours` cannot read refuses the job alone.
  The reason quotes the value with `strconv.Quote`, so control bytes
  cannot reach a log or the terminal raw.
- **Writes.** `CheckReplaced` and `GrindEdit.Apply` wrap `ErrInvalid`,
  and `changeSchedule` maps it to 422 `invalid`, the code these writes
  got from the section check before. Only the message text changes.
  The GUI's Work view shows the error text it gets, so nothing breaks.
- **Bundles.** A bundle holding such a job is still refused whole
  (`strictJobs`), so bundles stay strict.

## Notes (optional, no round needed)

- **N1.** The `poon doctor` and start-up lines still say a job "holds a
  key or level this release does not know". With W-73 it can also be a
  target or hours form. "a setting this release does not know" would
  cover all four.
- **N2.** A typo such as `"target": "tips"` is now refused alone with
  "(a newer poon?)" instead of stopping the node. That is the lenient
  choice White asked for, but the hint could read "(a newer poon, or a
  typo?)" so a person who edited the file by hand looks there first.

## For the freeze list

- A new grind job `target` keyword (lower-case letters, digits and
  dashes, optionally `:` and a value, at most 64 bytes) or `hours` form
  is safe to refuse: a tagged build refuses that job only and keeps it
  byte for byte (W-73, D589).
- The `tx:` target's value form is frozen at the tag: anything else
  after `tx:` stops a tagged node, so a later form needs a new keyword.
- Unchanged from R86: the bundle stays format 1 and strict; a new
  `grind.jobs` key or `level` is safe to refuse; every top-level
  `node.json` section stays within 64 KiB compact; an unknown
  well-formed `rivals` name loads as the default; pong and peer-list
  bodies are five-field only.

## Handed to

- Grey: W-73 closed (#1017). N1 and N2 are optional wording, for any
  later Part A or the backlog.
- Black: no wire, stored-format or consensus change from White's side.
