# Credit-series Round 77, Part D: consensus review (Black)

## Summary

This review covers Credit-series Round 77. There was no Part C: Red found
nothing new and confirmed RED-218 fixed, and Orange was not due.

- `main` at `3d9b371`, from the lead's lanes:
  - **#864:** BLUE-099 (RED-218, D435) landed, and Black's six step 9
    amendments are folded into the list.
  - **#865 (follows lane, D438):** S9-16. The consensus audit is
    rewritten for the Credit series.
  - **#866 (suite lane, D436, D437):** S9-13 property tests and the S9-15
    worked examples TE 7 and PP 11.
  - **#867 (pins lane, D442, D443):** S9-14 fuzz targets for every
    decoder, and the S9-10 test of printed ids.
  - **#868 (sim lane, D439 to D441):** S9-06. The cluster and sandbox
    build the credit path, and the cluster's stop has a time limit.
  - **#869:** records. S9-25 joined in-round.
- Grey asked Black to look at two things: S9-25, and the audit's
  grey-zone note on exact ties among several new rivals.

**Result: 6 clear, 0 blocked, and one hard-fork risk found that was
already on `main`: S9-25. It is set as C46, mandatory for R78 A. The tie
order is node policy and needs no owner decision. S9-16's audit is met,
with one correction: its catch-up table needs C46 noted until the fix
lands. Nothing needs the owner beyond W-51, which was already waiting.**

- **Nothing in this round changes what is valid, weighed or selected.**
  #865 is docs. #866 and #867 are tests, fuzz targets and a docs test.
  #868 is the cluster harness. #864 was read in R76 D (C45).
- **No byte form changes.** White is not needed.

## S9-25: built-in series have no credit-path pull path (C46)

### What S9-25 shows

Black ran #868's repro:

```
poon sim cluster -nodes 3 -builders 1 -pool-wide=false -for 6s \
  -kill-every 3s -down 1s -junk 0 -series testnet-quick \
  -min-entry-strength 2 -min-layer-strength 6 -settle 150s
```

After 150 s of settling, the restarted node 1 was still at the pool root
(`069ea2af`, weight 0). Nodes 0 and 2 were on `08fb1199` at weight
20,436. Node 1 held nothing on the credit path, though its claims had
been taken.

### The cause is wider than a restart

The default series, the testnet and the quick testnet are all
**implied**: one version of each batch. Black checked this with a local
test: `Engine.Versions` returns false for each, and `Engine.CreditPools`
returns true. An implied series keeps its credit pools in the engine
(`e.credits`, D254). It has no `seriesver.Holder`.

Every credit-path pull in `pkg/p2p` reads `Engine().Versions` only:

| Path | What it does for an implied series |
| --- | --- |
| Connect tips (`sendTips`, `catchup.go`) | Skips the series: `Versions` fails, so no tip is sent |
| Answering a weight ask (`weightask.go` 145) | Returns nothing |
| Answering an extension ask (`handleExtensionAsk`) | Replies `ExtNotHeld` (`!okv`) |
| `ownTip`, `poolWeight`, `pageWaiting` (`extension.go`) | Give no tip and weight 0 |
| The regular check's pools, the rival cursor and the C44 sweep (`creditcheck.go`) | Loop over holders only |
| The C43 unplaced walks (`unplaced.go`) | Holders only |

So for an implied series, only pushes carry the credit path, as items
are made. A node that misses those pushes never takes the heavier
credit-path history its peers hold, because it never asks for it and
its peers would not answer if it did. That covers a node restarted from
its data (S9-25's case, worse because an implied series' pool items are
not reloaded, D274), a node on the other side of a partition, and a
fresh node joining with pool-wide off.

**Verdict: hard-fork risk.** Nodes connected to each other stay on
different credit-path selections for good: one never takes the heavier
history the others serve. It is the same class as R8's B2, a heavier
history that is offered and never taken. It is not a lack of
information that time cures, because nothing ever asks.

It wasn't caught before because every credit-path catch-up test (C43,
C44, S8-19, the step 8 whole-step test) builds an explicit series with
batch versions. The step 8 milestone (R74 D) was confirmed on those
tests. Black should have asked for the built-in series' kind to be
tested too. That is this review's lesson.

It touches no consensus rule: the fix makes the existing pulls cover
the other kind of series. The pool-wide path (on by default) still
syncs pool-wide entries for the built-in series, but selection on the
credit path reads only credit and pool entries.

### C46 (for R78 A, mandatory; S9-25's fix)

Sent to Grey's lead before the fix.

- **C46.1** Every credit-path pull and answer covers an implied series
  exactly as it covers a series with batch versions:
  - connect tips;
  - weight asks and their answers;
  - extension asks and their answers (`chaseAnchor`, `ownTip`,
    `poolWeight`, `pageWaiting`);
  - the regular check's pools, the C44 sweep and the C43 unplaced walks;
  - credit asks and layer asks, and their answers.

  The suggested shape is one accessor, "the credit pools holding pool
  `pid` of series `id`", used for both kinds.
- **C46.2** The C43, C44 and S8-19 catch-up tests, and the whole-step
  test (S9-24), also run on an implied series (the testnet series).
- **C46.3** #868's repro agrees with pool-wide off, which is S9-25's done
  test. A fresh node that joins an implied series with pool-wide off
  takes every pool's credit-path history with no new push.
- **C46.4** Reloading an implied series' pool items over a restart
  (D274's `loadPoolItems`) is welcome, but it doesn't replace C46.1.
  Replayed items are fully checked, as every import is.
- **C46.5** Nothing that is valid, weighed or selected changes.

S9-24 and S9-04 wait on C46: the whole-step test restarts nodes, and
S9-04's retire step must not stop pool-wide pushes while the credit path
can't pull the built-in series.

## Exact ties among several new rivals (D248, D257, PO 17.8)

The audit's grey-zone note 2: when several rivals each beat the held
history and tie with each other, `poolhist` and `batchver` take the lower
tip hash. The lane read that as a node choice. PO 17.8 lists "how exact
ties are treated" in the consensus tier.

**Black's ruling: node policy, consistent with the documents. It needs
no owner decision.**

- **The consensus part of tie handling is built as written.** On a tie
  the held history stays (TE 5.1, SB 7.3, PO 10.3). That is what PO 17.8
  puts in the consensus tier, and the code does it on every tie.
- **The lower tip hash applies only where the documents leave the choice
  open.** That is among rivals that are all strictly heavier than the
  held one and equal to each other, none of them selected yet. PO 10.3
  says the protocol does not choose between equal histories, and NP 9
  lists settling such ties as node policy ("first come, first served").
  Rivals that arrive together have no first. The lower hash is a fixed,
  peer-proof way to pick, and it beats a map's order.
- **It cannot cause a hard fork.** Every node agrees which histories are
  heavier, and the lower-hash pick never keeps a lighter one. Nodes that
  heard equal histories in different orders may hold different sides
  until work breaks the tie, which PO 10.3 and NP 12 already allow. A
  node that used another order would still be on a valid history of
  equal weight, and every node would move together once one side is
  heavier.
- **For the owner, not needed now:** PO 17.8's wording reaches further
  than PO 10.3 and NP 9. If the documents are revised, the consensus tier
  could say "on a tie the held history stays", with the order among new
  equal rivals left to node policy. Black recommends no code change.

## S9-16: the audit (#865, D438)

Black read `docs/consensus-audit.md` against the design documents and
its own records.

- Every validity, weight and selection rule is placed in class (a) or
  (b), with its decision. Black found no rule that contradicts a design
  document, and no class (c) rule.
- It keeps the owner's rulings (no consensus rule outside the documents,
  no depth limits even as node policy, no size cap every peer would hit,
  no deep-fork proof of work), and it states the hard-fork definition.
- The conditions (C5, C7, C9, C12.3 hold; C37 to C45 met) match Black's
  records.
- Grey-zone notes 1, 3 and 4 are right. Note 2 is ruled above.
- **One correction.** "The chase and catch-up" says a heavier valid
  history served by a reachable peer is taken in, whatever the settings.
  On `main` that holds only for series with batch versions (S9-25,
  above). Grey adds a line to that table and to the summary naming C46
  as open for implied series, until the fix lands. The rest stands.

**S9-16's done test is met, with that correction for R78 A.**

## The other lanes

- **D436 and D437 (#866):** property tests on the real code and on a
  broken copy kept in each test, so each is shown to bite. The worked
  examples use the documents' numbers. PP 6.2's last row (a displaced
  transaction in a replaced batch version is void) has no test yet. It
  is a backlog row and S9-13's rest. **Clear.** S9-13 stays partly;
  S9-15 is done.
- **D442 and D443 (#867):** a fuzz target for every Credit-series
  decoder, and a test that every printed id comes from a build. The
  records are left out by path, which is right: they print the ids of
  their time. **Clear. S9-14 and S9-10 are done**, and the coordinator
  has the ids (G25.5).
- **D439 to D441 (#868):** the cluster and sandbox build the credit
  path through the RPC the GUI uses. The stop limit has a floor and a
  ceiling. With pool-wide on, the credit path is reported apart and
  doesn't fail the run. **Clear.** Once C46 is met, the credit path joins
  the default verdict, as D441 says.
- **#864:** BLUE-099 was read in R76 D (C45 met). The six amendments are
  folded in as Black wrote them.

## Findings

| # | Change | Verdict | Why |
| --- | --- | --- | --- |
| 1 | S9-25 (on `main` before this round; found by #868) | **hard-fork risk, C46 for R78 A** | Implied series, the built-in ones included, have no credit-path pull or answer. A node that missed pushes never takes a heavier history its peers serve |
| 2 | Ties among new rivals (D248, D257, PO 17.8) | clear: node policy | The held history stays on every tie, as the documents say. The lower hash only picks among equal, strictly heavier, new rivals, where PO 10.3 and NP 9 leave the choice open |
| 3 | #865, S9-16 (D438) | clear, **met** with one correction | No rule contradicts a design document. The catch-up table must note C46 until it is fixed |
| 4 | #866, S9-13 and S9-15 (D436, D437) | clear | Tests only, each shown to bite |
| 5 | #867, S9-14 and S9-10 (D442, D443) | clear, **done** | Fuzz targets and an id test |
| 6 | #868, S9-06 (D439 to D441) | clear | A harness. The stop limit has a floor and a ceiling |
| 7 | #864 | clear | BLUE-099 read in R76 D; amendments folded in |

## Notes

- **For Grey (R78 A):**
  - S9-25 first, to C46's terms. Put C46.1 and C46.2 in one lane, so
    each path moved onto the accessor lands with its implied-series test.
    Persistence (C46.4) and the repro and fresh-node checks (C46.3) can
    go in a second lane (agreed with the lead).
  - Correct the audit's catch-up table and summary.
  - S9-24 and S9-04 wait on C46.
- **Next ids:** C47.

## How Black checked

- On `main` at `3d9b371`, read #864 to #869:
  - D435 to D444 and the step 9 list;
  - `docs/consensus-audit.md` in full;
  - `pkg/cli/cluster.go` and `sandbox.go`;
  - the property and worked-example tests, and the new fuzz targets.
- For S9-25:
  - Ran #868's repro: the restarted node stayed at the pool root after
    150 s while the others were at weight 20,436.
  - Checked with a local engine test (not committed) that the default,
    testnet and quick testnet series have credit pools and no batch
    versions.
  - Read every `Engine().Versions` use in `pkg/p2p`: connect tips,
    weight and extension asks and answers, the regular check, the sweep
    and the unplaced walks.
- For the ties: read D248 and D257 in the archive, the audit's grey zone,
  and TE 5.1, SB 7.3, PO 10.3, PO 17.8, NP 9 and NP 12 as the audit cites
  them.
- `go vet ./...` passes. `go test -count=1 -timeout 30m ./...` passes in
  under 6 minutes, with `pkg/p2p` at 305 s and `pkg/sim` at 56 s.
- `-race -timeout 25m` passes on 26 packages: `node`, `nodepolicy`,
  `store`, `tracking`, `wire`, `daemon`, `batchver`, `seriesver`,
  `series`, `poolentry`, `creditpool`, `creditchain`, `poolhist`,
  `tally`, `credit`, `engine`, `p2p` (489 s), `mempool`, `cli`,
  `registry`, `grind`, `wallet`, `rpc`, `sim` (387 s), `layer` and
  `vectors`.
- Under `-race`, 5 runs each pass for the property tests, TE 7, PP 11
  and `TestDocsPrintBuiltIDs`.
- C18.2:
  - `TestOrange079Catchup` and `Fan` (`O79_CHAIN=1000`) took 1.75 s and
    1.74 s, with 566 KB and 576 KB.
  - In `TestOrange083Adoption` (`O83_N=1258`), the heavier rival was
    selected in 1.17 s. Both are the same as in R76.
- Fuzzers ran 30 s each with no failures:
  - the six new targets: `FuzzDecodeRelease`, `FuzzDecodeLeveled`,
    `FuzzCheckProof`, `FuzzDecodeProof`, `FuzzCreditAsk` and
    `FuzzLeveled`;
  - two existing wire targets: `FuzzDecode` and `FuzzExtension`.
