# Credit-series Round 59: compatibility review (White, Part D)

## Summary

Black called White into Part D for S7-10 (with S7-02), D353, on `main`
@ `9bf268c` (#744). It brings:

- an optional `batches` key in the registry document, naming a separate
  batch file (registry format still 1);
- a new **batch file, format 1**: `{"format": 1, "releases": [...]}`, each
  release in the JSON form `poon series release` prints; at most 4 MiB,
  at most 4,096 releases read;
- a new `node.json` block, `batch_sources` (`no_import`, `registry`,
  `issuer_sites`), all off or empty by default except import, which stays
  on.

| Item | Verdict |
|---|---|
| Older node reading a registry with `batches` | **compatible** |
| Newer node reading a registry with a `batches` value it will not open | **compatible, with a condition: W-59 (in-round)** |
| Batch file format 1 | **compatible** (new file, nothing older reads it); own format number suggested (W-60, backlog) |
| `node.json` `batch_sources` (upgrade and downgrade) | **compatible** |
| The Website team's hosted registry | **compatible today**; its tools must accept `batches` before it names a batch file (W-61, backlog, for the Website team) |

**Older nodes keep working, and nothing blocks the release once W-59 is
fixed.** The batch file format number is recorded below and in the
freeze list.

Checks White ran at `9bf268c`: `go vet ./pkg/registry ./pkg/nodepolicy
./pkg/rpc`; `go test ./pkg/registry ./pkg/nodepolicy`; `go test ./pkg/cli
./pkg/node -run 'S702|S710|Registry'`; `go test ./pkg/p2p -run Registr`.
All pass. White also ran a scratch test (not committed) for W-59; its
result is quoted there.

## What White checked

- **Older nodes and the `batches` key.** The reader before D353 decodes the
  registry with plain `json.Unmarshal` into `{format, nodes}`, so an
  unknown key is ignored. The registry format stays 1. An older node
  therefore reads every address from a registry that names a batch file.
  `TestS710TheBatchFileIsSeparateAndOptional` covers this, and White's own
  scratch run agrees (`Parse` returns the entry with any `batches` value).
- **The batch file is a new file.** No older binary reads it, so it can't
  break one. Its form:

  ```
  {"format": 1, "releases": [<release JSON>, ...]}
  ```

  Each release is the JSON that `poon series release` prints and
  `series.Release.UnmarshalJSON` reads. That reader is strict (an unknown
  key is refused, RED-074), and `ParseBatches` skips a release that does
  not decode. So a release with a field added later is skipped by an older
  node, never misread, and the node still gets it from peers. That is the
  right way round. A batch file whose `format` is not 1 is refused whole.
- **Bounds.** A batch file over 4 MiB is refused whole, not read in part.
  Past 4,096 releases the rest are ignored. Both are reader limits, so a
  publisher must keep a file under them for every release to read it (see
  the freeze list).
- **Everything read is unchecked.** A release from the file is checked in
  full, as one from a peer, before it is taken (S7-09, not yet built).
  Nothing from the file is trusted, so it is not a consensus path. That
  one is Black's.
- **Location rules.** A web registry may name only an http(s) batch file.
  A file registry may also name a path or a `file://` URL. Other schemes
  are refused (`ErrBatchLocation`). That is sound for safety. W-59 is about
  what a refusal does to the addresses.
- **`node.json`.** `nodepolicy.Load` uses plain `json.Unmarshal`, so an
  older node ignores `batch_sources`. On a downgrade, `no_import` is
  ignored, so the older node allows hand import again. That is the
  operator's own action, so it is harmless. `registry` and
  `issuer_sites` do nothing in this build yet (S7-09 reads them). An
  upgrade from a `node.json` without the block gives the defaults. The
  RPC reads `node.json` on each add, so turning import off needs no
  reload.
- **The bundle.** `batch_sources` is not in the policy bundle yet. S7-07
  adds it. The bundle reader is strict (`strictJSON`), so White checks then
  that an older node refuses a newer bundle with a clear message, not a
  silent half import.

## Findings

### W-59 (condition, in-round): a `batches` value this node won't open drops all of that registry's addresses

`registry.Fetch`, which `p2p.LoadRegistries` uses for addresses, now goes
through `FetchRegistry`. That resolves the `batches` value and returns
an error if `Resolve` refuses it. `LoadRegistries` then logs "registry
failed" and skips the whole registry. This happens even with
`batch_sources.registry` off, the default, when the node will never
read the batch file.

White's scratch test, at `9bf268c` (a web registry with one valid
entry):

| `batches` | `Fetch` | `Parse` (and every node before D353) |
|---|---|---|
| none | 1 entry | 1 entry |
| `b.json` | 1 entry | 1 entry |
| `file:///etc/passwd` | 0 entries, `ErrBatchLocation` | 1 entry |
| `ftp://x/b.json` | 0 entries, `ErrBatchLocation` | 1 entry |

So a newer node gets fewer peers from a registry than an older node does.
It would also lose every address from a future registry that names a
batch file by a scheme this build does not know. Step 7's S7-10 done test
says "an old node reading a new registry still gets its addresses". S7-09's
test says "a bad one is refused and the registry's other data still
used". Both point the same way. Today this can only happen if a registry
names a bad location, since the hosted registry names none. But it is a
step backwards in the build that adds the key, and the fix is small.

Suggested fix (Grey): `Fetch` reads only the entries and does not resolve
`batches`. `FetchRegistry` returns the entries with `Batches` empty plus a
separate batch error, never discarding the entries for a bad batch
location. Add a test: a web registry naming `file:///…` or `ftp://…`
still yields its addresses through `Fetch` and `LoadRegistries`.

### W-60 (backlog): the batch file shares the registry's format constant

`ParseBatches` and `EncodeBatches` use `registry.Format`, the registry
document's number. If the registry document ever moves to format 2, the
batch file would silently move with it, and every format 1 batch file
would be refused by that build. Suggested fix: a constant of its own,
`BatchFormat = 1`, and a line in `docs/modules/registry.md` that the two
numbers move separately.

### W-61 (backlog, for the Website team): the hosted registry's tools refuse any key but `format` and `nodes`

The Website repository checks the registry with an exact key list in three
places: the build (`internal/site/feeds.go`, `registryKeys`), the
`cmd/registry` tool and the Peers page (`site/static/js/feeds.js`,
`REGISTRY`). The hosted `registry.json` today is `{"format": 1, "nodes":
[]}`, so nodes read it as before and nothing breaks now. Before the hosted
registry names a batch file, the Website team must:
- add `batches` to those lists;
- host the batch file in the registry bucket beside it;
- check the batch file with the same rules as the node (format 1, 4 MiB,
  4,096 releases).

Source must not change the Website, so this goes to the coordinator for
the Website team.

## Batch file format number (recorded)

- **Batch file: format 1**, `{"format": 1, "releases": [...]}`, from
  D353. Release entries use the `poon series release` JSON form.
- **Registry document: still format 1**, with the optional `batches` key
  (a string: an http(s) URL, or a path or `file://` URL for a file
  registry, relative to the registry's own location or absolute).

## For the freeze list

- The batch file form above, and the `batches` key, freeze at the first
  tag. A new top-level key in either is ignored by readers. A change in
  meaning needs a new format number.
- The release JSON form is now a published file form, not only CLI
  output. A new release key makes older nodes skip that release (lenient),
  so it needs no format bump. Renaming or changing a key does.
- Publishers keep a batch file under 4 MiB and 4,096 releases, the
  readers' limits from D353. A larger file is refused whole by every
  reader at this version.

## Handed to

- Grey, for the next Part A: W-59 (in-round condition), W-60 (backlog).
- Coordinator, for the Website team: W-61 (backlog; not reachable until
  the hosted registry names a batch file).
- Black: the downgrade and location notes above, for its review.
