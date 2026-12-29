# Credit-series Round 60, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 60, step 7's fifth round. There
was no Part C: Red's sweep was clean, and Red verified RED-207 fixed.

- `main` at `cf50ca1`, from #746 to #749:
  - Merged: White's R59 compatibility review (#746), Black's
    CREDIT-ROUND-59D (#747) and Rainbow's Part E (#748), all docs.
  - **D354 (S7-09).** `p2p.Host.LoadBatches` reads, on its own timer
    (`p2p.registry_seconds`, an hour by default), the batch file each
    registry names when `batch_sources.registry` is on, and every
    `batch_sources.issuer_sites` file. Each release goes to
    `node.AddReleaseContext`, the path a peer's release takes, in batch
    order. A new batch of the running chain is indexed and announced. A
    rival goes to the batch versions, is announced, and is weighed with
    no regard to where it came from. After 8 bad releases, the rest of
    that file is left until the next read.
  - **D354 (RED-207).** Every batch file is read through the public-
    address dialer built for its own location, with no redirect, a 30 s
    limit, and a regular-file check opened without blocking.
    `issuer_sites` takes only http, https, `file://` or plain paths.
  - **D354 (W-59, W-60).** `registry.Fetch` no longer looks at
    `batches`, so a refused batch location costs no address
    (`Registry.BatchErr`). The batch file has its own format number,
    `registry.BatchFormat`.
  - **D354 (S7-05).** `p2p.top_k` and `p2p.arrival_max` are tested at
    floor and ceiling through `policy limits` and a bundle round trip.
- No Blue fix, no Orange proposal, no wire or stored-format change.

**Result: 3 clear, 0 with a condition, 0 blocked. Every point of
Black's R59 checklist for S7-09 is met, except the bundle and the
whole-step test, which are S7-07's (next round). Nothing needs the
owner. White isn't needed this round.**

- **Nothing here changes what is taken, judged or weighed.** An outside
  release takes exactly the path a peer's does. No depth limit, no size
  cap on anything from peers.
- **Black's R59 checklist for S7-09:**

  | Point (CREDIT-ROUND-59D) | What D354 does | Shown by |
  | --- | --- | --- |
  | Checked in full as from a peer, no shortcut | `node.AddReleaseContext` for every release: witness, chain and fields. The only skip is a release whose batch is already held exactly (`Series.Holds` compares the whole batch, so a rival with the same number is never skipped) | `TestS709RegistryBatchesAreCheckedAndTaken` |
  | Held and passed on like a peer's | `Released` for the running chain, `Announce` and the batch versions for a rival, with a reload if selected, as for a peer's | `TestS709RegistryBatchesAreCheckedAndTaken`, `TestS709AnOutsideRivalIsWeighedAsAPeersIs` |
  | Never preferred to a heavier version from peers | The batch versions weigh a rival from a registry like any other; selection reads no source. The node selects what a twin selects from a peer | `TestS709AnOutsideRivalIsWeighedAsAPeersIs` |
  | A registry offline or lying changes nothing from peers | Every failure only logs and moves on. A peer's release is still taken | `TestS709RegistryBatchesAreCheckedAndTaken` |
  | Bad batches charged like a peer's bad data | Each refused and logged; 8 bad stop that file until the next read. No peer is charged, as none sent it | as above |
  | RED-207: dialer, time limit, scheme check | `batchClient`, `outsideTimeout`, `openRegular`, the `issuer_sites` check | `TestS709BatchFilesUseThePublicDialerAndNeverBlock`, `TestRED207AFileLocationMustBeARegularFile` |
  | S7-05: `top_k` off or at its floor keeps a heavier rival | Already met by `TestS609KOrdersWhatIsFetchedNeverWhatIsSelected` at `top_k` 1; floor and ceiling now round-trip | `TestS705KPerPoolAndTheArrivalCap` |
  | S7-07: the bundle, `policy limits`, `no_import` on a bundle import | Not in this round | next round |
  | The whole-step test at every floor and ceiling | Not in this round | next round |

- **A batch whose previous batch is held nowhere is left for peers.**
  That's a delay at most: the next read tries again, and peers bring the
  chain. Nothing is refused for good.
- **White.** W-59 and W-60, White's R59 conditions, are met by reading:
  `Fetch` ignores `batches` entirely, and `BatchFormat` moves on its own.
  There's no new stored or wire format this round, so Black doesn't call
  White. White can confirm W-59 and W-60 at its next call.
- **C18.2 holds, unchanged.**

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | #746 to #748 merged | clear | Docs |
| 2 | #749, D354: S7-09, RED-207, W-59, W-60 | clear | Outside batches take the peer path in full and are weighed like any; reads are bounded and can't reach local addresses |
| 3 | #749, D354: S7-05 | clear | Bounds round-trip; the floor keeps a heavier rival (S6-09 test) |

## Notes

- **For S7-07 and the whole-step test (step 7's last round, R61):**
  - every step 7 setting, `batch_sources` included, in `policy limits`
    and the bundle, exported and imported, with out-of-bound values
    refused (RED-043 rules);
  - `no_import` also holds back a bundle import's releases;
  - the whole-step test: every step 7 setting at its floor, then at its
    ceiling, and a connected peer's heavier history and heavier batch
    version still fetched by the chase (C29) and selected. Neither end
    may stop it, and no setting limits by depth (G17.4);
  - `TestStep6OrderIndependence` passing with each new setting at its
    floor.

  Black confirms step 7 in that round's Part D if the whole-step test
  passes and no condition is open.
- **Carried conditions:**
  - C1, C3, C4, C6, C13.1, C13.2, C14 to C25, C25.1, C24.1, C26, C27,
    C27.1, C27.2, C28 to C33, C33.1, C34, C35: met.
  - C5, C7, C9 and C12.3: hold.
  - C8, C10 and C11: met on the push, ask and walk paths.
  - C12.1: met on all paths.

  All still hold.

## How Black checked

- Read #749 on `main` at `cf50ca1`: D354; `p2p/outsidebatch.go`
  (`LoadBatches`, `takeOutside`, `batchClient`), the timer in
  `discovery.go`, `policy.go`; `registry.go` and `open.go`
  (`openRegular`, `BatchErr`, `BatchFormat`); `series.Holds`; the S7-09,
  W-59, RED-207 and S7-05 tests.
- On `main`: `go vet ./...` and `go test -count=1 ./...` pass; `-race`
  passes on `node`, `nodepolicy`, `store`, `tracking`, `wire`, `daemon`,
  `batchver`, `seriesver`, `series`, `poolentry`, `creditpool`,
  `creditchain`, `poolhist`, `tally`, `credit`, `engine` and `p2p`, plus
  `registry` and `cli`. The S7-0x (S7-09 included), S7-10, BLUE-093,
  C24, C9, order-independence and limits tests pass 8 runs under
  `-race`.
- Eight wire fuzzers (`FuzzScopeList`, `FuzzScope5Header`,
  `FuzzSection5`, `FuzzExtension`, `FuzzLayersReply`, `FuzzCreditPart`,
  `FuzzBatch`, `FuzzDecode`), 30 s each, with no failures.
- C18.2: Orange's `TestOrange079Catchup` and `TestOrange079Fan`
  (`ORANGE079=1`, a chain of 1,000 at 8 KiB, 25 ms each way): 2.10 s,
  2.27 MB with one peer; 2.09 s, 2.28 MB with three.
- Deep histories: Orange's `TestOrange083Adoption` (`ORANGE083=1`,
  revert budget 1, a first history of 1,000, then a heavier rival of
  1,258 from the pool root): selected in 1.23 s.
