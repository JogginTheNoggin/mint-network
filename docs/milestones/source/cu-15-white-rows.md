# CU-15 groundwork: White's before-the-tag rows W-62 to W-66 (R85 A)

## Summary

CU-15 asks that each of White's compatibility rows W-62 to W-66 end
**done with its test**, or **kept for the tag with White's reason**. This
page is the groundwork for White's call in R85 D. For each row it gives
what the code on `main` (833f897) does today, with file and line, whether
a test shows it, and a proposed verdict. Nothing in the code changes in
this round. The rows come from White's R63 D, R65 D and R66 D reviews
(`docs/white/source/CREDIT-ROUND-63D.md`, `-65D.md`, `-66D.md`), White's
handover note (`docs/team-system/source/handover/white.md`, "Clean-up
items where White is likely called"), and the backlog rows
(`docs/backlog/source.md`, lines 42 to 46).

**All five rows are still open in the code.** None is a consensus, wire
or stored-format question: they are about how this build reads a
`node.json` or bundle written by another build. Black already called W-64
local format only (R65 D, item 4), and W-65 and W-66 compatibility and
robustness only (R66 D, item 6). No build has been published yet, so
whatever the first tag does is what every tagged build does.

| Row | What it asks | Today | Test today | Proposed verdict |
| --- | --- | --- | --- | --- |
| W-62 | Say why an older node refuses a newer bundle; record that bundles stay strict | Plain `json: unknown field` | Refusal yes, hint no | Do before the tag (message plus test), and add the freeze-list line |
| W-63 | The bundle round trip walks every bound | Walks a hand list of 7 | No | Do (test only) |
| W-64 | An unknown key in a `grind.jobs` entry refuses the job, never drops the key | Key dropped and named; job loads changed | Names it, doesn't refuse | Do before the tag (Grey's choice: refuse the job and log it, as White's handover asks) |
| W-65 | Bound the `build` section under 64 KiB | Count bounds only (can reach MiBs) | No | Do before the tag (size bound in `Build.validate`) |
| W-66 | A later `rivals` value must not stop the node | `Load` refuses, node does not start | No | Do before the tag (lenient: load the default, warn, `poon doctor` names it) |

## W-62: an older node's refusal of a newer bundle

**What it asks.** When a bundle sets a key this build does not know, the
refusal should say why (a setting from a newer poon), as the format check
already does. Before the tag, record that bundles stay strict: a new
policy key makes older nodes refuse a bundle that sets it, unlike
`node.json`, which keeps the key.

**Today.**
- `strictJSON` (`pkg/nodepolicy/bundle.go:362`) decodes with
  `DisallowUnknownFields` and passes the error to `retiredErr`
  (`pkg/nodepolicy/retired.go:79`). That adds a note only when the key is
  a retired one (`series.RetiredKey`). Any other unknown key comes out as
  the bare `json: unknown field "<key>"`.
- The format check just above it says a newer build made it (`format N; this node reads format 1`, then the hint)
  (`bundle.go:352`).
- The bundle is refused as a whole, so nothing is half imported (White
  R63 D, R65 D, R66 D).

**Test today.** `TestReadBundleRefuses` (`pkg/nodepolicy/bundle_test.go:96`,
case "unknown field") shows the refusal (`ErrBundle`). No test shows a
hint, because there is none.

**Proposed verdict: do before the tag.** Add the hint in `retiredErr`'s
non-retired branch (or in `strictJSON`): "a setting this release does not
know (from a newer poon? upgrade, or export from the newer node without
it)". Extend the "unknown field" case, or add one with an unknown
`credit` key, to check for the hint. This changes a message only. Add the
freeze-list line: "the policy bundle stays format 1 and strict; a new key
needs no format bump, only this refusal".

## W-63: the bundle round trip over every bound

**What it asks.** `TestS707EveryStep7SettingInLimitsAndTheBundle` should
walk `nodepolicy.Bounds()`, not a hand list, so every bounded setting gets
the floor-and-ceiling round trip through a bundle.

**Today.**
- The test (`pkg/nodepolicy/s707_test.go:52`) walks `step7Bounds`
  (`s707_test.go:19`), which lists 7 bounds:
  `credit.keep_versions`, `credit.max_pending`, `credit.pending_per_credit`,
  `credit.pending_age_seconds`, `p2p.top_k`, `p2p.arrival_max` and
  `series_ceiling`.
- `nodepolicy.Bounds()` (`pkg/nodepolicy/limits.go:289`) lists 47,
  including `credit.pending_tx_per_credit`, the one White named.
- Other tests walk `Bounds()` for other checks: `limits_test.go:23`,
  `:122`, `:239` (defaults, bounds, what zero means),
  `pkg/p2p/step8whole_test.go:123`, and `pkg/cli/s924_test.go:87` (the
  whole-step tests, for `credit.*` only). None of them round-trips the
  values through a bundle (`roundTrip`, `s707_test.go:26`).

**Test today.** No. White's R63 scratch run showed
`credit.pending_tx_per_credit` round-trips, but no test pins it.

**Proposed verdict: do (test only, any round before the tag).** Make the
test walk `nodepolicy.Bounds()`, or add a second loop over it with the
same `roundTrip` at floor and ceiling. Whether every bound can sit at its
floor or ceiling together has to be checked when it runs: some pairs
(such as `bounty.lease_floor_seconds` and `bounty.lease_ceiling_seconds`) may need
setting one at a time. What the test checks stays the same, over more
settings.

## W-64: an unknown key in a grind job entry

**What it asks.** An older build drops an unknown key inside a
`grind.jobs` entry, so a leveled job becomes a pool-wide job on the same
hash. Treat job entries like `follow`: refuse the job (or the file) and
name the key. For the freeze list: a new grind job key must be safe to
refuse, never safe to drop. White's handover adds that a job with a level
this build does not know should get a clear error (White's R80 scratch run
saw an unclear hex error, while the node still started and ran its other
jobs).

**Today.**
- `Load` (`pkg/nodepolicy/nodepolicy.go:1241`) runs `followUnknown`
  (`pkg/nodepolicy/retired.go:21`, called at `nodepolicy.go:1250`) for
  the `follow` list only.
- An unknown key in a `grind.jobs` entry (`Grind.Jobs`,
  `nodepolicy.go:183`) is dropped by the decoder. `droppedSettings` and
  `collectDropped` (`pkg/nodepolicy/unknown.go:218`, `:225`, any key
  inside a list entry) name it, `node.go:269` logs it at start, and
  `poon doctor` names it (`pkg/cli/doctor.go:256`).
- The job itself loads without the key, so it is a different job.

**Test today.** Naming a key dropped from a list entry is covered by the
unknown-settings tests (`pkg/cli/green057_test.go`, `pkg/nodepolicy/blue033_test.go`). No test shows a job refused.

**Proposed verdict: do before the tag.** Grey's choice per White's
handover: refuse **that job** with a log line naming the job and the key,
and load the rest of `node.json`, so the other jobs still start. (The
alternative is to refuse the file, as `follow` does.) Give an unknown
`level` a clear message. Add a test where a job with an unknown key is
refused and the other jobs start. Freeze-list line: "a new grind job key
must be safe to refuse". This must be in the first tag, since builds
before it cannot be changed.

## W-65: the `build` section's size

**What it asks.** An older build keeps an unknown top-level setting only
up to `MaxKeptBytes` (64 KiB, RED-094). A bigger `build` section is
dropped whole on its next save. Then `off` and the scopes are gone, and
after the upgrade the node builds for everything it follows. Bound the
section's encoded size, or lower the list bounds. For the freeze list:
every new top-level section stays within 64 KiB.

**Today.**
- `MaxKeptBytes = 64 << 10` (`pkg/nodepolicy/unknown.go:36`). Past it, a
  value is named in `UnknownDropped` and not kept (`unknown.go:99`).
- `Build.validate` (`pkg/nodepolicy/nodepolicy.go:546`) bounds counts
  only: at most `MaxBuildScopes` (256) series in `for`, and at most
  `MaxBuildList` (4,096) pools and 4,096 credits each
  (`nodepolicy.go:482`, `:483`). That allows a section of many MiB.
  White measured 196,949 bytes with three scopes (R66 D).
- It has been reachable with one command since R79
  (`poon policy build -for`, White's handover).

**Test today.** No size test.

**Proposed verdict: do before the tag.** In `Build.validate`, refuse a
section whose compact encoding is over `MaxKeptBytes`, with a message
saying an older build would drop it. Keep the count bounds as they are.
Add a test at just under and just over the bound. Add the freeze-list
line. This changes no default and refuses only sections over 64 KiB. A
refused setting is no new depth limit or consensus rule: it is about the
local `node.json`.

## W-66: a later `rivals` value

**What it asks.** If a later release adds a `rivals` rule and the owner
sets it, then on a rollback this build refuses `node.json` and the node
does not start. White's handover prefers the lenient way: load the
default with a warning, and have `poon doctor` name it. Never refuse to
start (as RED-217).

**Today.**
- `Build.validate` (`pkg/nodepolicy/nodepolicy.go:547`) refuses any name
  `creditpool.ParseRule` does not know: `rivals "x": it takes
  transactions, weight or first-seen`. So `Load` fails and the node does
  not start.
- `Build.Rule` (`nodepolicy.go:491`) already falls back to
  `RuleTransactions` for an unknown name, but `validate` refuses the name
  before that can happen.
- It has been reachable with one command since R79
  (`poon policy build -rivals`).

**Test today.** No. No test shows a later rule loading.

**Proposed verdict: do before the tag, lenient.** `validate` takes an
unknown name when it is well formed (for example lower-case letters and
dashes, bounded length). `Rule` falls back to the default, as it already
does. The node logs a warning at start naming the rule and the default
used, and `poon doctor` names it. Setting a rule this build doesn't know
through `poon policy build -rivals` is still refused, since a person
typing it should hear at once. Add a test where a `node.json` with
`rivals: "later-rule"` loads, uses the default and is named by doctor.
The rule only orders rival credit entries when building (local policy).
What is valid or heavier does not change (Black R66 D: fine for
consensus).

## What White decides in R85 D

For each row, White confirms the verdict ("do before the tag" with the
test named here) or records a reason to keep it for the tag in the
backlog row. If all five are "do", they make one small code-lane item
for a later Part A (nodepolicy only, with a test each). White is called
into that round's Part D, because a `node.json` reading rule changes.

## TLDR

- W-62 to W-66 are all still open in the code: no hint on a bundle
  refusal, a hand-listed bounds walk, grind job keys dropped, no size
  bound on `build`, and an unknown `rivals` that stops the node.
- Proposed verdict for all five: do before the tag, each with a named
  test. None is consensus, wire or stored format.
- White confirms or keeps each in R85 D. The work fits one nodepolicy
  item in a later Part A.
