# Credit-series Round 59, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 59, step 7's fourth round (Round
58 was the warm-up). There was no Part C: Red left only a backlog
finding, RED-207 (#745).

- `main` at `9bf268c`, from #741 to #744:
  - Merged: Black's CREDIT-ROUND-57D (#741), Blue's BLUE-093 (#740) and
    White's #739, all as reviewed in CREDIT-ROUND-57D; Rainbow's Part E
    and the warm-up handover notes (#742, #743), which are docs only.
  - **D353 (S7-10).** The registry's address format is kept at
    `format` 1. A new optional `batches` key names a separate batch file,
    `{"format": 1, "releases": [...]}`, read only from that file. A
    registry on the web may name only an http or https batch file.
    Everything read is unchecked; taking it is S7-09.
  - **D353 (S7-02).** A `batch_sources` section of node.json:
    `no_import` (manual `add-release` refused), `registry` (off by
    default) and `issuer_sites` (none by default). The network is always
    on. Working out implied batches is not a setting.
- **Red** found RED-207 (batch file reads take any client and ignore the
  context on files). It is dormant until S7-09, and labelled backlog.
- No Blue fix, no Orange proposal, no wire change.
- **White is called** for the registry format addition (see below).

**Result: 3 clear, 0 with a condition, 0 blocked. Black agrees Grey's
question: working out implied batches stays always on. Nothing needs
the owner.**

- **Nothing here changes what is taken, judged or weighed.** No depth
  limit, no size cap on anything from peers. A peer's release goes to
  `node.AddReleaseContext` and never reads `batch_sources`
  (`TestS702APeerReleaseIsTakenWithImportOff`).
- **Grey's question: agreed, implied batches stay on.** An implied batch
  has no release, and a release of one is refused (`series.AddRelease`,
  SB 4.2). What G15.8 (D304) carries over the network is the newest
  release, which proves the batches before it. Working implied batches
  out from the series is the only way any node knows them. A switch that
  turned it off would make every history in an implied batch
  unacceptable to that node, against G17.4 and the owner's rule that no
  policy may make a heavier history unacceptable. So it isn't a setting,
  and S7-02's "each on or off" covers the three sources that can be off:
  import, registry and issuer sites.
- **S7-02's amendment is carried to S7-09.** "A batch from an outside
  source is never preferred to a heavier one from peers" can only be
  tested once outside batches are taken, which is S7-09. Its done test
  must also show the registry offline or lying changing nothing the node
  gets from peers (CREDIT-ROUND-55D), and that every outside batch is
  checked in full as a peer's, with no shortcut (owner rule: every
  import fully verified).
- **The batch file's bounds are paces, not refusals.** 4 MiB and 4,096
  releases per file bound only what one outside source gives. Peers
  still bring every batch, so nothing is lost for good.
- **White.** The registry is a published format, read by nodes of every
  version and hosted by the Website team, so Black treats it like a
  stored format and calls White. Black's own read: an older node reads
  every address, since Go's JSON reader ignores the unknown `batches`
  key, and `TestS710TheBatchFileIsSeparateAndOptional` checks the old
  `Parse` and `Fetch`. White confirms compatibility and notes the batch
  file's own `format` number for later changes. This review doesn't wait
  on White's file.
- **RED-207, backlog: agreed.** It's no consensus matter. S7-09 must use
  the public-address dialer and a time limit for every batch file read,
  and check `issuer_sites` schemes.
- **C18.2 holds, unchanged.**

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #739 to #743 merged | clear | As reviewed in CREDIT-ROUND-57D; the rest are docs |
| 2 | #744, D353: S7-10 registry batch file | clear (White called) | Optional key, old readers keep their addresses; batches unchecked until S7-09 |
| 3 | #744, D353: S7-02 `batch_sources` | clear; **Grey's question agreed** | The network is always on; implied batches stay on; each switch only withholds an outside source |

## Notes

- **For S7-09 (next pair, with S7-05 and S7-07):**
  - outside batches checked in full as from a peer, held and passed on
    like one, and never preferred to a heavier version from peers;
  - a registry offline or lying changes nothing the node gets from
    peers; its bad batches are charged like a peer's bad data;
  - RED-207's dialer, time limit and scheme check;
  - `batch_sources` and the S7-05 settings in the bundle and
    `policy limits` (S7-07), with `no_import` also holding back a bundle
    import's releases (Grey's backlog row);
  - the whole-step test: every step 7 setting at its floor and at its
    ceiling, and a connected peer's heavier history still fetched by the
    chase and selected. `p2p.top_k` off or at its floor must keep a
    heavier rival (Prune keep rules, C9.3).
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28 to C33, C33.1, C34, C35: met.
  - C5, C7, C9 and C12.3: hold. C12.3 touches S7-09.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths.

  All still hold.

## How Black checked

- Read #744 on `main` at `9bf268c`: D353; `registry.go` (`FetchRegistry`,
  `Resolve`, `read`, `parse`, `ParseBatches`, `EncodeWithBatches`);
  `nodepolicy.BatchSources`, `CheckImport`, `Validate`; the `add-release`
  gates in `cli/seriesbatches.go` and `rpc/release.go`; the S7-10 and
  S7-02 tests. Read RED-207 (#745).
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass; `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`, plus
  `registry` and `cli`. The S7-0x, S7-10, BLUE-093, C24, C9,
  order-independence and limits tests pass 8 runs under `-race`.
- Eight wire fuzzers (`FuzzScopeList`, `FuzzScope5Header`,
  `FuzzSection5`, `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`,
  `FuzzBatch`, `FuzzDecode`), 30 s each, with no failures.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000 at 8 KiB, 25 ms each way): 2.08 s,
  2.27 MB with one peer; 2.10 s, 2.28 MB with three.
- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): selected in 1.23 s.
