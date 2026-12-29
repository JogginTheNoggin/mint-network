# pkg/wire

## Summary

The byte form of the messages full nodes send each other: frames, the
common header with the scope section (no stated weight since W-74,
D604), request ids,
the hello, every push, history request and reply body, and the peer
discovery messages. It only encodes and
decodes; what a node does with a message is in `pkg/p2p`. The full
specification is [../protocol/wire.md](../protocol/wire.md).

## API

- `Message{Header; Body}`, `Header{Type, Section, RequestID, Chunk, Flags,
  Hops}` with `Last()` and `More()`; `Encode`, `Decode`.
- `WriteFrame(w, m)`, `ReadFrame(r, max)`; `MaxFrame` is 16 MiB. A frame
  bounds a message, not an item: a credit item larger than a frame
  travels in parts (`SplitCreditItem`, S6-13, D337). The pool-wide entry
  item's codec went with export and import (RED-231, D614), and
  `pkg/entry` with CO-12e (D625).
- `Type` and its constants, with `String`. The pool-wide types 11 to 13,
  20 to 28 and 40 to 54 are gone (CO-02, D599): unknown types, never
  reused.
- `Section` with `All`, `IssuerSection`, `SeriesSection`, `PoolSection`,
  `CreditSection`; `Covers` (None, Partial, Full) and `Contains`.
- `Section5` (`scope5.go`, S6-01, D306): the five-field section of the
  credit series (issuer, series, batch, pool, serial) with
  `BatchSection5`, `Encode` / `DecodeSection5`, `Covers`, `Text` /
  `ParseSection5`, and the conversions `Section.To5(batch)` and
  `Section5.To4` (a batch section widens to its series). `FeatureScope5`
  (`scope5`) names it, and is in `OwnFeatures` from D307.
- Five-field headers (D307): `Header.Batch` and `Header.Scope5`;
  `Message.EncodeFor`, `DecodeFor`, `WriteFrameFor` and `ReadFrameFor`
  take a `scope5` flag: with it on, the section starts with a form byte
  (4 or 5); with it off, the bytes are the four-field form, whatever
  `Batch` holds. The node always passes it on, since `scope5` is a floor
  (D515, CU-11); the off form stays for the codec's tests and fuzzers.
- Batch asks (`batchask.go`, S6-05, D309): `TypeBatchAsk` (80) and
  `TypeBatchReply` (81), `BatchAsk{Kind, Serial, From, Nonce}` with
  kinds `BatchByNumber`, `BatchNewest`, `BatchVersions`, `BatchReply`
  (at most `MaxBatchReply`, 8, releases), `IsBatchAsk`; sent only to a
  peer at `credit-items` 5.
- Layers asks (`layersask.go`, S6-06, S6-07, D312): `TypeLayersAsk`
  (82) and `TypeLayersReply` (83), `LayersAsk{Pool, Level, Target,
  From, Nonce}` with `Known`, `LayersReply` (at most `MaxLayersReply`,
  256, nonces), `IsLayersAsk`; sent only to a peer at `credit-items` 6.
- Batch pushes (`batch.go`, S6-02, D328): `TypeBatch` (84), `U8` mark
  (`BatchPushed`, `BatchAnswer`) ∥ release; `EncodeBatch`,
  `DecodeBatch`, `AsBatch` (14 or 19 to 84), `FromBatch` (84 back);
  `BatchVersion` (7), the `credit-items` version that takes it. Mark 2,
  `BatchAnswerPools` (S6-11, D329): `PoolRef{Pool, Number}`,
  `EncodeBatchPools`, `DecodeBatchPools`; `FromBatch` returns the refs;
  `BatchPoolsVersion` (8). The weighted versions reply:
  `BatchReply.Weights`, `EncodeFor`, `DecodeBatchReplyFor`.
- Scope lists (`scopelist.go`, S6-12, D314): `FeatureScopeLists`
  (`scope-lists`), `ExtScopeList` (hello extension tag 1),
  `EncodeScopeList` / `DecodeScopeList` (1 to `MaxScopeList`, 64,
  `Section5`), `ScopeListOf(Hello)`, `Section5.CoveredBy`.
- Five-field discovery replies (`discovery.go`, S6-15, D319):
  `FeatureDiscovery5` (`discovery5`); `FollowReply`, `PongReply`,
  `PeerListChunk` and `PeerInfo` carry `Policies5` beside `Policies`:
  a form byte (4 or 5) before each scope list on a link where both
  hellos list the feature. `FollowReply` keeps `EncodeFor(five)` and
  `DecodeFollowReplyFor` / `DecodeFollowReplyIn(b, five, bud)`, since
  relayed and broadcast follow replies stay four-field. A pong and a
  peer list always go direct to a kept peer (`discovery5` is a floor),
  so `PongReply` and `PeerListChunk` have only the five-field form
  (`Encode`, `DecodePongReply`, `DecodePeerListChunk`,
  `DecodePeerListChunkIn(b, bud)`; C48 term 4, D588).
- Reply budgets (`discovery.go`, RED-191, D321): `ReplyBudget{Peers,
  Sections}`, spent by `DecodeFollowReplyIn` and `DecodePeerListChunkIn`
  across a request's chunks: more peers listed than asked fails before
  any is decoded; a listed peer whose scopes do not fit what is left is
  read past and left out.
- `RequestID(type, section, body)`.
- Hello (`hello.go`, D186): `Hello{Version, NodeID, Agent, Release,
  Features, Ext}` with `Check`; `Feature{Name, Ver}`, `Ext{Tag, Value}`,
  the registered feature names (`FeatureBounty`, `FeatureEntryWeights`;
  `layers-from`, `many-layers`, `parts`, `release` and
  `layers-by-arrival` were retired, W-74, D604), `OwnFeatures`, `Has`,
  `ValidRelease`, `ErrBadExtras` (a failure inside those lists, which a node closes for without an offence, D190), and the limits `MaxRelease`, `MaxFeatures`,
  `MaxFeatureName`, `MaxExt`, `MaxExtValue`. `Ping` and `PongReply` carry
  `Ext` too, at most `MaxSmallExt` (64 KiB) in all (W-18, D192).
  `Floors` and `BelowFloor` (`credititems.go`): the features a peer is
  kept only at, credit-items at `CreditItemsFloor` (D498) and `scope5`,
  `discovery5` and `scope-lists` at version 1 (W-71, D515;
  `layers-by-arrival` left it, D604). Changing the list is a wire change (White).
- Bodies: `Hello`, `DecodeTx`, and `DecodeEmpty` for replies without a
  body. `Limits` went too: only `chunk_size` was still read, by peer discovery, and it is now `p2p.Config.ChunkSize` (RED-225, D601).
- Discovery (`discovery.go`): `FollowReq`, `PeerListReq`, `Ping`,
  `MissingChunksReq`, `FollowReply`, `PongReply`, `PeerListChunk`, with
  `Contact`, `DiscoveryLimits`, `PeerVariant` and `PeerInfo`;
  `SortSections` / `LessSection` (the design's order), `Section.Text` and
  `ParseSection` (the text form used by registries), `CheckAddr`.
- Credit-series pool items (`credititems.go`, step 6a, D276): pushed
  types `TypeCreditEntry` (15), `TypePoolEntry` (16) and `TypeLeveled`
  (17) with `IsCreditItem`, `FeatureCreditItems` (`credit-items`, in
  `OwnFeatures`), and `EncodeLeveled` / `DecodeLeveled` (pool id ∥
  leveled layer; a batch layer is malformed there). Step 6b (D278):
  `TypeCreditAsk` (18) with `IsCreditAsk`, `CreditAsk` and
  `DecodeCreditAsk` (kinds `AskBatchOf`, `AskCreditEntries`,
  `AskPoolEntries`, `AskReleases` (D280), 1 to `MaxAskHashes` hashes); `credit-items` is
  listed at version 2. Step 6e (D284): `TypeAnswerRelease` (19), a
  release sent in answer to an ask, and `IsRelease` (14 or 19);
  `credit-items` is listed at version 3. Since D516 (the retire plan's
  step 3, first part) a message 14 or 19 is no longer taken: it is
  ignored like an unknown type, and 14 and 19 remain only the in-memory
  forms of a batch push's (84) marks 0 and 1. Step 6g (D288): version 4,
  chain answers to entry asks. Version 5 (D309): batch asks. Version 6
  (D312): layers asks.
- `ErrMalformed` wraps every decoding failure; a peer that sends one is
  disconnected.

## Tests

`wire_test.go` and `discovery_test.go`: section coverage cases, round trips of the header and
every body, malformed inputs (bad version, flags, depth, trailing bytes,
oversized frames), request id stability, section text and order, and two fuzz targets:
`FuzzDecode` (a message that decodes encodes back to the same bytes) and
`FuzzBodies` (no body decoder panics on any input).

`scope5_test.go`: the five-field section round-trips in bytes and text at
every depth, refuses depth 6 and trailing bytes, covers at the batch level,
and converts to and from four fields; `FuzzSection5`.

`hello_test.go`: the hello's release, features and extensions round
trip, and malformed ones (unsorted, repeated, too long, the old layout,
trailing bytes) are refused (D186).

## Extending

- A new hello feature or extension tag is registered in `hello.go` and
  never reused. What a peer claims there never changes a verdict or the
  peer's standing (D186).

A new message is a new type number (never reuse one) and a body type with
`Encode` and a `Decode` function; add it to the round-trip and fuzz tests
and to the protocol document. Receivers ignore unknown types, so new
messages need no version change; a change to an existing body does.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `BatchAsk` | BatchAsk is the body of TypeBatchAsk. |
| `BatchReply` | BatchReply is the body of TypeBatchReply: releases in their byte form. |
| `Contact` | Contact is where a node accepts connections, or nothing when it is not reachable. |
| `Coverage` | Coverage is how much of a section a followed scope covers. |
| `CreditAsk` | CreditAsk is the body of TypeCreditAsk. |
| `CreditPart` | CreditPart is one part of a credit item too large for one frame. |
| `DiscoveryLimits` | DiscoveryLimits are the asker's reply limits on a follow or peer list request; 0 means none set (the replier applies its own cap), except the peer list limit, where 0 asks for no peers. |
| `EntryStat` | EntryStat is what a sender says about one entry of its active history (D211): its stated entry weight (the weight of the layers it holds on the entry, plus the entry hash weight where the series counts it) and Total, how many layers it holds there. |
| `Ext` | Ext is one extension field: a registered tag and its value. |
| `ExtensionAsk` | ExtensionAsk is the body of TypeExtensionAsk. |
| `ExtensionReply` | ExtensionReply is the body of TypeExtensionReply. |
| `Feature` | Feature is one optional ability a node says it supports, with the version of it. |
| `FollowReply` | FollowReply is the body of a yes or partial yes: the replier's contact details, for a partial yes the scopes it follows within the one asked about (sorted), a marker that the list was cut short, and the peers the variant asks for. |
| `FollowReq` | FollowReq asks "do you follow this scope?" (the header's section). |
| `Header` | Header is the part of every message before the body. |
| `Hello` | Hello opens a connection. |
| `LayersAsk` | LayersAsk is the body of TypeLayersAsk. |
| `LayersReply` | LayersReply is the body of TypeLayersReply: the nonces of the layers on the asked target, in the replier's order. |
| `Message` | Message is a header and its raw body. |
| `MissingChunksReq` | MissingChunksReq asks again for chunks of a reply lost when a connection broke. |
| `PeerInfo` | PeerInfo is one listed peer: its contact details and, for the all peers variant, the scopes it follows within the one asked about. |
| `PeerListChunk` | PeerListChunk is one chunk of a peer list reply. |
| `PeerListReq` | PeerListReq asks a node directly for its peers for the section. |
| `PeerVariant` | PeerVariant says which peers a follow or peer list reply adds. |
| `Ping` | Ping checks that a peer runs and still follows the section. |
| `PongReply` | PongReply is the body of a pong or partial pong. |
| `PoolRef` | PoolRef names a pool of a batch by its number (the series' pool index). |
| `ReplyBudget` | ReplyBudget bounds what decoding a discovery reply may build, for one request across all its chunks (RED-191, D321). |
| `Section` | Section is the scope section: issuer, series id, pool id and credit serial, where Depth says how many of them are set, from the left. |
| `Section5` | Section5 is the five-field scope section of the credit series design (G14.1): issuer, series id, batch id, pool id and credit serial, where Depth says how many are set, from the left; the rest are wildcards. |
| `StatedItem` | StatedItem is the body of TypeStatedItem: a credit or pool entry with the sender's stated entry weight for it. |
| `TopTip` | TopTip is one inactive history a weight reply lists. |
| `Type` | Type is a message type. |
| `WeightAsk` | WeightAsk is the body of TypeWeightAsk. |
| `WeightReply` | WeightReply is the body of TypeWeightReply. |
