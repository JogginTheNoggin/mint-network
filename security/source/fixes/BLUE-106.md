# BLUE-106: a kind 1 bounty offer does not travel; the -pool-wide help says it stays on this node

| Field | Value |
| --- | --- |
| Fixes | RED-228 |
| Branch | `claude/project-thread-cvebc8` (PR against `main`) |
| Base | `main` @ `e4d6c80` (Source round 94 Part A, D607) |
| Code | `7a49dc1` |
| Decisions | D608 |
| Review | Node behaviour only. Black R94 terms: (1) receive side: a peer's kind 1 offer ignored as an unknown kind, no offence, link kept; `bountyWork` refuses kind 1; a type 75 claim's pool-wide layer never reaches `HandleLayerFrom`; leveled offers unchanged; (2) a local kind 1 post may stay until CO-05 but says no peer takes it and is not sent; (3) the help strings; (4) tests, with the receive test shown to fail without the fix. No wire or consensus change. |

## Summary

- **`pkg/p2p/bounty.go`:** `travels(o)` is true only for `KindLeveled`. A peer's kind 1 offer (type 70, or in a type 72 list) is not passed to `ReceiveFrom`. A list this node sends holds only leveled offers. A take (type 73) on a kind 1 offer gets a grant with no lease ("no such open offer"). A claim (type 75) on anything but a leveled offer is answered `Closed` and its layer is dropped, with no offence: the pool-wide branch of `handleBountyClaim` (and the now-unused `holdsLayer`) is gone. `PostBounty` sends a kind 1 offer to no peer and reports 0 sent. Term 2: it is not sent, and the receiver rule makes it inert anyway.
- **`pkg/rpc/bounty.go`:** `bountyWork` refuses a held kind 1 offer with a 400 ("a pool-wide layer on an entry, which no node takes from a peer (D599)"), and its `layer.GrindHash` branch is gone. `BountyPostReply` gains `note` (omitted when empty); a post with `entry` sets it to `rpc.NotSentNote`.
- **Help:** `poon build -pool-wide`, `poon claim -parent … -pool-wide` and `poon work -pool-wide` say "it stays on this node, since no peer takes pool-wide data (D599)". `-credit-path=false` (`poon address`, `poon wallet`) says it reads "this node's own pool-wide history, which no peer sends (D599)". The `poon build credit` file comment no longer says "until the tag's floor".
- **Docs:** `docs/modules/bounty.md` (step 1: post) and the `BountyPostReply` row in `docs/modules/rpc.md`.
- **Not in this fix:** removing kind 1 and the RPC's `entry` (milestone 2, CO-05, D604); the "until the tag's floor (D512, D524)" code comments in `pkg/engine`, `credit`, `creditpool`, `poolentry` and `layer` (they go with the code in milestone 2); history export/import by file (CO-12).

## Tests

- `p2p.TestBlue106PoolWideOffersDoNotTravel` (new): a raw peer sends a kind 1 offer alone and in a list with a leveled one; only the leveled one is kept. This node's own kind 1 offer is not in its list, a take on it gets no lease, and a claim on it is answered `Closed` with no claim recorded. The same peer then takes and claims a leveled offer, and its layer is counted: no offence, link kept. With `travels` returning true it fails: "a peer's pool-wide offer (salt 3) was kept". Passes three runs under `-race` with `TestBountyOnALeveledTargetIsPostedAndTaken`.
- `rpc.TestBlue106WorkRefusesAPoolWideOffer` (new): `POST /v1/bounty/work` on a held kind 1 offer is a 400 and grinds nothing.
- `cli.TestBlue106PoolWideHelpSaysItStaysOnThisNode` (new): `build`, `claim`, `work`, `address` and `wallet balance` `-h`.
- `cli.TestBountyMarket` (Red's two-node test): the market (post, take, work, pay, two-layer offer) runs on a leveled pool-entry offer, built on the credit path; at the end a pool-wide post reports `sent` 0 with the note, and the grinder, asking again, does not hold it.
- `cli.TestBountyMaxStrengthFlow`: its two offers are leveled pool-entry offers.

Short checks (`scripts/checks.sh -skip-long`) on `7a49dc1`: all 11 steps ok (test 594 s, fuzz 234 s).
