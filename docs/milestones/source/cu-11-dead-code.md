# CU-11 dead-code report (clean-up milestone, R84 A)

## Summary

This is CU-11's report only: what is unreachable on `main` at 31ba2eb,
and a proposed verdict for each symbol. Nothing is removed in this round.
Removals come in a later round, each with its Part D read by Black, and
the always-true gates only once Black agrees (D515, the retire plan's
step 3, second part).

The tool is `golang.org/x/tools/cmd/deadcode@v0.53.0`. The brief named
v0.30.0, but that version is built with Go 1.24 and refuses this module
(`go 1.27`), so v0.53.0 (served by the module proxy) is pinned instead.
It was run three ways, all with `GOTOOLCHAIN=go1.27.4`:

```
go run golang.org/x/tools/cmd/deadcode@v0.53.0 -test ./...      # 9 symbols
go run golang.org/x/tools/cmd/deadcode@v0.53.0 ./...            # 127 symbols
cd gui && go run golang.org/x/tools/cmd/deadcode@v0.53.0 \
  -filter github.com/JogginTheNoggin/crypto-mint-net/pkg ./...  # cross-check
```

- **Section 1** lists the 9 functions that nothing reaches, tests
  included. These are the real removal candidates.
- **Section 2** lists the 116 functions that no program reaches
  (`cmd/poon` or the GUI module's commands), so only tests call them. They
  are marked test-only, as Black asked, and none is proposed for removal:
  removing one would mean changing or deleting a test. Two more
  (`cli.SecretFlags`, `cli.SecretOutput`) are unreachable from `cmd/poon`
  but the GUI module calls them, so they are live and left out.
- **Section 3** covers what `deadcode` cannot see: the gates the D515
  floors made always true. Black's terms for removing them are there.
- **Section 4** lists what stays even though it looks retired: the D419
  finders and everything D524 keeps until the tag's floor.

`deadcode` reports functions and methods only. It does not report unused
types, variables, constants or struct fields, and it reports nothing for
a branch that can never run (such as the gates in section 3).

## 1. Unreachable, tests included (removal candidates)

| Symbol | Package | Verdict |
| --- | --- | --- |
| `GrindSearch` (`layer.go:175`) | `pkg/layer` | Remove. A wrapper of `GrindSearchKeep`. Every caller uses `GrindSearchChunk` or `GrindSearchContext` |
| `GrindSearchKeep` (`layer.go:180`) | `pkg/layer` | Remove, with `GrindSearch`. Update `docs/modules/layer.md` if it names them |
| `peer.askedOf` (`creditask.go:1158`) | `pkg/p2p` | Remove. `peer.asking` replaced it (ORANGE-073) |
| `Node.WorkBatch` (`credit.go:611`) | `pkg/sim` | Remove, or give it a test if the sim lane wants batch layers in a scenario. Nothing calls it, not even a test |
| `Node.Neighbours` (`node.go:63`) | `pkg/sim` | Remove. Nothing calls it |
| `Sim.Series` (`sim.go:210`) | `pkg/sim` | Remove. Nothing calls it |
| `Sim.Now` (`sim.go:213`) | `pkg/sim` | Remove. Nothing calls it |
| `Sim.Rand` (`sim.go:217`) | `pkg/sim` | Remove. Nothing calls it (workloads take the source another way) |
| `Must` (`testutil.go:153`) | `pkg/testutil` | Remove. Nothing calls it |

None of these touches a consensus rule, the wire or a stored format.

## 2. Test-only (no program reaches them)

Each one below is reached only by `_test.go` files. The proposed verdict
is **keep**, with the reason given. "Wrapper" means a short form of a
function that programs do call (for example `Serve` of `ServeWith`), kept
because tests read more clearly with it. A wrapper could move into an
`export_test.go` file if the lead wants a smaller API, but no test changes
what it checks either way.

### Consensus packages (Black reads any change)

| Symbol | Package | Verdict |
| --- | --- | --- |
| `CheckForm`, `Check` | `pkg/credit` | Keep. These are the plain forms of the credit entry checks (TE 4.1). The node calls `CheckFormHashed`. Tests and the vectors check the rule through them |
| `CheckStructure` | `pkg/entry` | Keep. The pool-wide entry check. The pool-wide path stays until the tag's floor (D524) |
| `Build` | `pkg/poolentry` | Keep. Builds a pool entry from heads (TE 4.5) for tests and vectors |
| `descends`, `Pool.settleWalk` | `pkg/poolhist` | Keep. `settleWalk` is the reference that `Settle`'s sums are tested against (D371) |
| `WitnessChecks`, `RetiredKeys`, `DecodeParams`, `decodeAlias` | `pkg/series` | Keep. `WitnessChecks` is RED-154's test counter. `DecodeParams` reads the definition's byte form (B1.8), which tests round-trip. `RetiredKeys` is a test read |
| `HashlockParams.Encode`, `HashlockParams.Policy`, `NewHashlock`, `HashlockData`, `KOfPoliciesParams.Encode`, `KOfPoliciesParams.Policy`, `AllOf`, `AnyOf`, `KOfPoliciesData.Encode`, `DecodeThresholdData` | `pkg/policy` | Keep. These build the composite and threshold policies the series rules define. No command builds them yet, but a wallet or tool needs them to make such a policy |
| `FromUint64` | `pkg/weight` | Keep. A test helper |
| `MustParse` | `pkg/hash` | Keep. Its comment says it is for tests and constants |
| `Grind`, `GrindTo`, `GrindLeveled` | `pkg/layer` | Keep. Simple single-process grinders that tests use. The node grinds through `engine` and `grind` |

### Wire (any change brings White in)

| Symbol | Package | Verdict |
| --- | --- | --- |
| `DecodeFollowReply`, `DecodeFollowReplyFor`, `PongReply.Encode`, `DecodePongReply`, `PeerListChunk.Encode`, `DecodePeerListChunk`, `DecodePeerListChunkFor`, `Decode` (`wire.go:242`) | `pkg/wire` | Keep until the D515 gates go (section 3). These are the four-field (pre-`scope5` and pre-`discovery5`) forms and their wrappers. The node calls the `...In` and `...For` forms. Decide on them in the same Part D as the gates |
| `DecodeLayer` | `pkg/wire` | Keep. Reads a pool-wide layer push (type 12) with no stat. Taking types 11 to 13 stays (D516, D524) |
| `DecodeBatch`, `MissingChunksReq.Encode`, `DecodeSection5`, `ParseSection5`, `IssuerSection`, `CreditSection` | `pkg/wire` | Keep. Codec forms and section builders that tests and fuzzers use. Programs call the bounded `...In` forms |

### Node, network and tools

| Symbol | Package | Verdict |
| --- | --- | --- |
| `Host.sendDeferred` | `pkg/p2p` | Keep (wrapper of `sendDeferredMemo`) |
| `chaseSteps.spend` | `pkg/p2p` | Keep (wrapper of `spendFor`) |
| `chainQueue.heldCount`, `Host.unplacedLen` | `pkg/p2p` | Keep. Test reads (the comment of `heldCount` says so) |
| `retakeProbe.room` | `pkg/p2p` | Keep (wrapper of `roomOr`) |
| `partsCache.get` | `pkg/p2p` | Keep for now. The node uses `peek` and `put`. Removing it is fine once its tests use those, with no change to what they check |
| `Serve`, `ServeHost`, `CountBook` | `pkg/rpc` | Keep (wrappers of `ServeWith` and the book counts) |
| `Open` | `pkg/store` | Keep (wrapper of `OpenFunc`) |
| `Split`, `Join` | `pkg/keepjson` | Keep. The node calls the streaming forms. Tests pin the split and join of unknown keys (ORANGE-046) |
| `Discard` | `pkg/logging` | Keep. A test logger |
| `EncodeBatches`, `Encode`, `EncodeWithBatches` | `pkg/registry` | Keep. They write registry and batch files, which tests use as fixtures. A registry operator's tool would use them too |
| `CheckKDF`, `Wallet.PayRequest`, `Wallet.Expected`, `Wallet.Lock`, `Wallet.Unlocked`, `Wallet.Policies` | `pkg/wallet` | Keep. Library API for the wallet: `PayRequest` wraps `PayRequestWith`, and `Lock`/`Unlocked` and `CheckKDF` are pinned by keystore tests |
| `AddressOf` | `pkg/watch` | Keep (wrapper of `AddressPage` from the tips) |
| `ErrorCode` | `pkg/cli` | Ask GUI Grey. It was written for front ends to match errors by code, but the GUI does not call it yet. Keep if GUI Grey plans to call it, otherwise remove with its test row |

### Test helper packages and the simulator

| Symbol | Package | Verdict |
| --- | --- | --- |
| `MultiBatchSeries`, `WithCredits`, `IssuedParams`, `ExplicitParams`, `IssuerWitness`, `Release`, `OpenChainParams`, `ChainReleases` | `pkg/testutil` | Keep. `testutil` exists for tests |
| `Compute`, `ComputeBatches`, `ComputeEntries`, `headTree` | `pkg/vectors` | Keep. They build the golden vectors that `go test ./pkg/vectors` checks (`-update` writes them) |
| `CreditStats.add`, `Node.CreditStats`, `Sim.CreditStats`, `Sim.SubmitCredit`, `Sim.Release`, `Sim.Versions`, `Node.poolsOf`, `Sim.PoolTip`, `Sim.PoolAgree`, `Sim.CheckCreditConservation`, `Sim.Included`, `CreditBuilder.Stop`, `Sim.StartCreditBuilder`, `Node.BuildCredit`, `Node.WorkCredit`, `Node.creditTarget`, `NewCreditWallets`, `CreditWallets.Keys`, `CreditWallets.randomLabel`, `CreditWallets.Claim`, `CreditWallets.ClaimPools`, `CreditWallets.Pay`, `Net.creditBuilders`, `stopCredit`, `contested`, `CreditLoad`, `CreditSwitch`, `RivalSeries`, `RivalBatch`, `poolsIn`, `Sim.pendingAt`, `Sim.Pools`, `Sim.Credits`, `Sim.Nodes`, `Sim.Node`, `Sim.Stats`, `Sim.Down`, `Sim.Linked`, `Sim.Tips`, `Wallets.RandomPayments` | `pkg/sim` | Keep. This is the simulator's credit-path model (S9-05, D429 to D431). Only `pkg/sim`'s tests run it: `poon sim` still runs the older-style (pool-wide) workload, as D513 kept it. Whether `poon sim` should get a credit-path scenario is a backlog question for the lead, not dead code |

## 3. The D515 gates (removal candidates only with Black's terms)

The D515 floors refuse at the hello any peer that does not list
`scope5`, `discovery5`, `scope-lists` and `layers-by-arrival` at
version 1 (`wire.BelowFloor`, `pkg/p2p/peer.go:833`). Our own hello lists
all four (`wire.OwnFeatures`, `pkg/wire/hello.go:95`, and
`Host.features` keeps them in every case). So every test of these
features on a kept peer is always true:

| Gate | Where | What it gates |
| --- | --- | --- |
| `peer.scope5` | set at `pkg/p2p/peer.go:839`, read at `peer.go:650`, `658`, `919` | The five-field frame form (`wire.WriteFrameFor`, `ReadFrameFor`, `EncodeFor`) |
| `peer.disc5` | set at `peer.go:840`, read at `pkg/p2p/discovery.go:195`, `380`, `485`, `490`, `608`, `892`, `1203` | The five-field discovery replies (follow, pong, peer list) |
| The scope-list check | `wire.Has(h.features(), wire.FeatureScopeLists, 1)` at `peer.go:810`, and `wire.Has(hl.Features, ...)` at `peer.go:575` | Whether a hello's scope list is read and sent. **Only the feature test is always true**: `p.scoped` is still false when the peer sends no list or one longer than `wire.MaxScopeList`, so `wantsPool` and the `p.scoped` checks stay |
| `layers-by-arrival` | `arrival := wire.Has(p.hello.Features, wire.FeatureLayersByArrival, 1)` at `pkg/p2p/chase.go:2364` | Whether `topUpGaps` asks for layers by arrival (types 28 and 54) or falls back to the plain layer ask |

Black's terms (handover, Warm-up R83): only these gates are removal
candidates, and only while

1. the handshake floor still refuses a hello without them, and
2. our own hello still lists them (else it is a wire change, and White is
   called).

Removing a gate means keeping only its "true" branch. The four-field
codec forms in section 2 then lose their last non-test reason and can be
judged in the same Part D. Black's done test for CU-11 also runs S9-24's
whole-step test at every floor and ceiling with the pool-wide path on and
off, and S9-28's rival-claim tests, unchanged.

## 4. What is not dead

- **The D419 finders** (the connect sweep's weight ask and the regular
  check's every `poolWideIdleRounds`-th round, `pkg/p2p/nopoolwide.go`)
  are held to `poolWideAsk` since S9-04 (D512) but still run where the
  pool-wide path carries something. D524 keeps them until the tag's floor
  (C9). They are not candidates.
- **Everything D524 keeps until the tag's floor**: taking types 11 to 13,
  answering 20 to 28, the pool-wide path's history and its rival claims
  (`-pool-wide`), `GET /v1/layers`, and bounty's `entry`. `deadcode` does
  not list any of these, since programs still reach them.
- **The batch rows' old range names** (`first_serial`, `last_serial`,
  `first_pool`, `last_pool`, C-G1) stay until GUI White confirms.

## TLDR

- 9 functions are unreachable even from tests: two `layer` wrappers, one
  `p2p` helper, five `sim` accessors and `testutil.Must`. All are safe to
  remove.
- 116 more are reached only by tests. Each has a reason to keep it. One
  (`cli.ErrorCode`) waits on GUI Grey.
- The D515 gates (`scope5`, `disc5`, the scope-list feature test,
  `layers-by-arrival`) can go only on Black's two terms. The D419 finders
  and D524's kept paths stay.
