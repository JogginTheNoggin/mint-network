# Credit-series Round 66: compatibility review (White, Part D)

## Summary

Black's Part D called White in for R66 A on `main` at `ee860f8` (#786).
What matters for compatibility:

- **S8-03 (D367):** a new top-level `node.json` section, `build`. It has
  `off`, `no_credit_entries`, `no_pool_entries`, `for` and `rivals`. The
  `for` list takes at most 256 entries of `{series, pools, credits}`,
  each list at most 4,096 long. `rivals` takes `transactions` (the
  default), `weight` or `first-seen`.
- **S8-15 (D368):** three new RPC writes, `POST /v1/build/credit`,
  `POST /v1/build/pool` and `POST /v1/work/leveled`, and the commands
  `poon build credit|pool` and `poon work -level` that call them.
- **D366 and BLUE-096:** how the builder ranks rival credit entries.
  These are in-memory choices, with no file, stored or wire form.

| Item | Verdict |
|---|---|
| `node.json` without `build`, read by the new build (upgrade) | **compatible**: `omitzero`, so it means "build everything followed, rule transactions" |
| `node.json` with `build`, read and saved by an older build (downgrade) | **compatible**: kept whole as an unknown setting and written back (W-1), **up to 64 KiB**. A larger section is dropped on save (W-65, backlog) |
| A later `rivals` value read by this build | **refuses to start** (`build: rivals "x"`): W-66, backlog, Grey's choice before the tag |
| Policy bundle with `build`, read by an older build | **compatible**: refused whole (`json: unknown field "build"`), another case for W-62 |
| New RPC writes, from a newer CLI to an older node | **compatible**: the older node answers 404, and the CLI prints `rpc: POST /v1/build/credit: HTTP 404`. Nothing runs |
| Wire and stored formats | **no change**: `pkg/p2p` and `pkg/wire` change only in tests. What a node builds still goes out as types 15 and 16 (S8-02) |

**Older nodes keep working, and nothing blocks the round.** Two new
backlog findings, W-65 and W-66, are about the `build` section's form,
and both should be settled before the tag.

Checks run at `ee860f8`:

- `go vet ./pkg/nodepolicy ./pkg/rpc ./pkg/cli ./pkg/engine ./pkg/creditpool ./pkg/node`
- `go test ./pkg/nodepolicy ./pkg/creditpool`
- `go test ./pkg/rpc -run 'S815|S803'`
- `go test ./pkg/cli -run 'S815|S803'`
- `go test ./pkg/engine -run 'S803|Blue096'`
- `go test ./pkg/p2p -run S803`

All of them pass. White also ran two scratch tests, not committed, in a
worktree at `3bd4d23a` (the build before R66). Their results are quoted
below.

## What White checked

- **Upgrade.** `Build` is `omitzero`, and each field is `omitempty`. A
  file without the section loads with every build allowed and the
  transactions rule, which is what the builder did in R64 and R65.
  `TestS803BuildSettings` covers a save and load round trip.
- **Downgrade, `node.json`.** The build before R66 loaded
  `{"build":{"off":true,"rivals":"weight","for":[...]}}` without error.
  It named `build` in `UnknownSettings` and wrote the whole section back
  on `Save`, with 2 pools (163 bytes) and with 4,096 pools (32,915 bytes).
  The section is a top-level object, so the older build keeps it as one
  value and its inner `for` list is never split up.
  The R65 build also has the builder (S8-02) but no `build` settings. On
  a rollback, `build.off` and `build.for` stop applying until the next
  upgrade. A build only starts when the owner asks (`poon build credit|pool`,
  D367: "the protocol sets no timer"), so an older node builds nothing
  the owner didn't ask for. The node logs at start that it holds settings
  it doesn't know.
- **Downgrade, large section.** With three `for` entries, each listing
  4,096 pools and 4,096 credits (196,949 bytes), the older build named
  `build (over 64 KiB)` in `UnknownDropped`, and after `Save` the section
  was gone. This is within the new bounds (256 × 2 × 4,096 entries). See
  W-65.
- **Bundle.** The older build refuses the whole bundle with
  `json: unknown field "build"`. Nothing is half imported (W-62).
- **RPC.** The three routes are new on the server mux, and each decodes
  its body with the strict `decodeBody`. An older node has no route, so
  it answers 404, and the client prints the bare status (see the W-62
  note below). A newer node refuses unknown fields from a future CLI.
- **Rivals.** `Build.Rule()` falls back to the default for an unknown
  name, but `validate` refuses one first, so a file naming a rule this
  build doesn't know fails `Load`, and the node doesn't start. See W-66.

## Findings

### W-65 (backlog, before the tag): a large `build` section is lost on a rollback

An older build keeps an unknown setting only up to `MaxKeptBytes`
(64 KiB, RED-094). The new bounds allow a `build` section of many
megabytes. Above 64 KiB, an older build drops the whole section on its
next save, and then `off` and the scopes are gone after the upgrade
too. A node set to build nothing, or only a few pools, would build for
everything it follows when the owner next asks it to build.

**Suggested fix:** bound the section's encoded size in `Build.validate`
to `MaxKeptBytes`, with a message that says why. Or lower the bounds so
the largest section fits, for example at most 64 scopes and 512 pools
or credits each with 20-digit numbers. Note the rule in the freeze list:
every new top-level section stays within 64 KiB, so older builds keep it.
Not reachable for an owner who lists a few pools.

### W-66 (backlog, before the tag, Grey's choice): a later rival rule stops an older node from starting

`rivals` is checked against the three rules this build knows. If a
later release adds a rule and the owner sets it, then on a rollback this
build refuses `node.json` and the node doesn't start. The setting only
chooses which pending credit entry the node's own pool entry names, and
`Rule()` already falls back to the default.

**Suggested fix, one of:**

- **(a) Lenient, recommended:** load an unknown `rivals` value as the
  default, log a start warning naming it, and keep it in the file. Have
  `poon doctor` name the unknown value too, so a typo is still caught.
- **(b) Strict:** keep refusing it, and write in the freeze list that a
  new rule needs owners to drop it before they roll back.

Either way, decide before the tag, because tagged builds can't change
afterwards.

### Note on W-62 (still backlog)

A newer CLI against an older node prints `rpc: POST /v1/build/credit:
HTTP 404`. When fixing W-62, the client could turn a 404 with no JSON
error body into "the node does not have this request (an older poon?)".
This is optional, since the CLI and the node usually ship together.

## Still open from earlier

W-62, W-63 and W-64 are still backlog. W-64's rule (an unknown key in a
list entry must refuse that entry, never be dropped) also applies to
`build.for` entries from the tag on. A later key in a `BuildFor` entry,
such as an exclusion, would otherwise be dropped by an older build and
widen the scope.

## For the freeze list

- The `build` section's keys and the meaning of an empty `for`
  ("everything followed") freeze at the tag. The `rivals` names
  `transactions`, `weight` and `first-seen` freeze too, and how a new
  name is read depends on W-66.
- Every new top-level section stays within 64 KiB (W-65).
- The three RPC routes and their JSON bodies are local formats. Renaming
  one later follows S8-10's rule (Q2: old names not kept).

## Handed to

- Grey, for a later Part A: W-65 and W-66 (backlog, before the tag).
- Black: no wire or stored change. Building stays the owner's ask, with
  no timer, so an older node never builds on its own.
