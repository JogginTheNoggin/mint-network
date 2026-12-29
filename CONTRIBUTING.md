# Contributing

## Summary

Changes come in as pull requests against `main`, one milestone or one focused
change at a time. Every change keeps the build, `go vet`, `gofmt` and the full
test suite (with the race detector) green, adds tests for what it changes, and
updates the documentation it affects. Anything that touches consensus (what is
valid, how weight is computed, which history is selected, or any byte form)
must also be recorded in [docs/decisions.md](docs/decisions.md) and must keep
the test vectors stable unless the change is meant to alter them.

## Setting up

- Install Go 1.27 or later (the `go` command fetches the toolchain `go.mod` names). The few module dependencies are pinned in `go.sum` (decision D83).
- `go build ./...` builds everything; `go test ./...` runs the tests.

## Before you open a pull request

```sh
gofmt -l .                 # must print nothing
go vet ./...
go test -race -timeout 20m ./...   # as CI runs it; pkg/p2p is past the 10-minute default under -race
go test ./pkg/vectors      # must pass unless you meant to change a byte form
```

CI runs the same steps on every push and pull request.

`scripts/checks.sh` runs every step of `.github/workflows/ci.yml` on your
machine, with the same commands, and writes one line per step (name, ok or
FAIL, seconds) to `<logdir>/summary`, each step's output beside it:

```sh
scripts/checks.sh /tmp/checks              # every step, the long one included
scripts/checks.sh -skip-long /tmp/checks   # all but the long step (heavier history, C43_BARE, S924_ALL)
scripts/checks.sh -only-long /tmp/checks   # only the long step
```

It exits non-zero when any step fails, and needs Node.js and Playwright
for the GUI end-to-end step (it uses an installed Playwright, or installs
it as CI does). `TestDocsChecksScriptMirrorsCI` in `pkg/cli` fails when
`ci.yml` gains a step, or a line in one, that the script lacks, so a
change to `ci.yml` comes with the same change to the script.

### Check times (local 4-core container, 2026-12-02)

Two full `scripts/checks.sh` runs on `main` at 8acc5e2 (R87 A, CU-04),
in the 4-core container class Grey and Black run the checks on. GitHub
Actions were off for the clean-up milestone; re-time on the runner once
they run again (backlog).

| Step or test | Run 1 | Run 2 | Timeout | Margin over the slower run |
| --- | --- | --- | --- | --- |
| test (`go test -race ./...`, whole step) | 622 s | 581 s | 20 min a package | |
| race `pkg/p2p` (the slowest package) | 491 s | 478 s | 20 min | 2.4x (about 340 s after D592: 3.5x) |
| race `pkg/sim` | 397 s | 371 s | 20 min | 3.0x |
| race `pkg/cli` | 195 s | 204 s | 20 min | 5.9x |
| long step, whole | 1146 s | 1134 s | | |
| heavier history set (3 tests, plain) | 29 s | 30 s | 20 min | 40x |
| `C43_BARE=100000` | 974 s | 912 s | 30 min | 1.8x |
| `S924_ALL=1` | 135 s | 190 s | 40 min | 12.6x |
| fuzz (5 s a target) | 244 s | 208 s | go test default, 10 min a target | 120x a target |
| release build | 152 s | 18 s | | |
| end to end (GUI) | 245 s | 244 s | | |
| gofmt, vet, build, cross-build, gui, demo | under 35 s each | | | |

Every timeout has at least a third of margin over the slower run.

## How the code is organized

Read [docs/architecture.md](docs/architecture.md) first. In short, packages
form layers, and a package only imports packages below it:

```
cmd/poon (only calls cli)  cli
  sim
  rpc
    wallet
    p2p
      tracking  chase
      peers  registry
        wire
    node
      engine    store    nodepolicy
    history      mempool
      entry  layer  state
        tx
          series  policy
            hash  weight  encoding
```

Keep it that way. A new feature usually belongs in a new package rather than
in a larger existing one. Network and storage code must never be imported by
the consensus packages (`tx`, `entry`, `layer`, `state`, `history`) or by the
engine; the engine is the boundary, `node` is where storage meets it, and
`p2p` is where the network meets the node.

## Where a rule belongs

The design sorts every rule into three tiers, and the code follows it:

- **Consensus**: the same for every series and every node (validity, weight,
  selection). Lives in `tx`, `entry`, `layer`, `state`, `history`.
- **Series**: fixed per series (hash, supply, pool size, minimums, allowed
  types). Lives in `series` and is read through `*series.Series`.
- **Node policy**: may differ between nodes without anyone disagreeing about
  ownership (K, limits, what to follow, forwarding choices, storage). Lives
  in the node policy file (`pkg/nodepolicy`) and the configuration structs it
  fills (`history.Config`, `engine.Config`), with documented defaults.
- **Wallet habits** are none of the three: how a holder derives keys,
  chooses coins and decides a payment is settled. The network never sees
  them. They live in `pkg/wallet`, each recorded as a decision.

When adding a rule, ask the design's two questions. If two nodes following the
same series disagreed on it, could they select different histories? If not, it
is node policy. If they could, is it the same for every series? If so, it is
consensus; otherwise it belongs to the series.

## Tests

- Unit tests sit next to the code (`*_test.go`). Prefer external test
  packages (`package foo_test`) so tests use the public API.
- Use `pkg/testutil` for keys, the example series and signed transactions.
- If you change selection or switching, test it with rival histories in
  `pkg/poolhist` and `pkg/creditpool`, not only the straight case.
- Tests must be deterministic: seed any randomness.
- Every decoder has a fuzz target that checks it never panics and that
  whatever it accepts re-encodes to the same bytes. A new decoder gets one.
  `./scripts/fuzz.sh` runs them all (`FUZZTIME=1m` for longer); CI runs
  each for 5 s. A failing input lands in the package's `testdata/fuzz`:
  commit it with the fix.
- Benchmarks sit next to the code (`go test -bench . ./pkg/poolhist`).
  Quote before and after numbers in a pull request that changes a hot
  path.
- A change to how nodes agree (selection, switching, pending
  transactions, catch-up) should also pass `go test ./pkg/sim` and, for
  confidence, a few hundred seeds of `poon sim partition -runs 200`.

## Style

- Standard Go style; run `gofmt`.
- Every package has a package comment saying what it is and which part of the
  design it implements. Exported names have doc comments.
- Use the design's terms (see [docs/glossary.md](docs/glossary.md)): series,
  credit, pool, portion, entry, layer, weight, selected history, claim,
  stated weight, scope, node policy. Avoid inventing new terms; when one
  is unavoidable, define it in the glossary.
- Errors are sentinel values wrapped with context, so callers can use
  `errors.Is`.

## Documentation

- Update the module guide in `docs/modules/` for any package you change.
- Every document starts with a **Summary** section that says what it covers
  and what it decides. When you change a document significantly, update its
  summary.
- Record design decisions and deviations in `docs/decisions.md`, one entry
  each, with the reason.

## Commits and pull requests

- Small, focused commits with messages that say what and why.
- Fill in the pull request template: what changed, why, how it was tested, and
  whether it touches consensus.
- Never commit secrets, real keys or credentials.
