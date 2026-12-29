# BLUE-105: C50.1 runs every bound on b's host, and a guard checks that every bound reaches the node

| Field | Value |
| --- | --- |
| Fixes | RED-227 |
| Branch | `claude/project-thread-cvebc8` (PR against `main`) |
| Base | `main` @ `a0f91c0` (Source round 93 Part A, D605) |
| Code | `fd09cb3` |
| Decisions | D606 |
| Review | Test only. Black R93 terms: (1) b's host built as the daemon builds it; (2) only a test host's needs overridden, each named in a comment, and the `check_seconds` gap said; (3) Red's guard; (4) shown to fail without the book or tracker wiring, then pass, at floor and ceiling, a few runs under `-race`. No node, wire or consensus change. |

## Summary

- **C50.1** (`p2p.TestC50BundleSettingsCannotRefuseAHeavierCreditHistory`): b's host is the whole `p2p.FromPolicy(bpol)`, with a peer book from `peers.Open(…, bpol.BookLimits())` and a tracker from `tracking.New(bpol.TrackingConfig(), "")`, as `pkg/daemon` builds them. So the peer book (`max_book`, `book_per_range`, `verified_per_range`, `retry_seconds`, `candidate_seconds`), tracker and `discovery_sections`, `registry_seconds`, `port_map_seconds` bounds now run at their floor and ceiling.
- **Overrides** (each named in the test's comment): `Listen`, `Advertise`, `AllowLocalPeers` (test addresses on loopback); `ManageEvery`, `PingEvery`, `FollowTimeout` (test timings; these are not bounded settings); `Log`; `Registries` nil (no outside registry); `CheckEvery` 300 ms. The comment says that this means `check_seconds` is not run at its ends: a check interval is a pace, never an end (D153).
- **Asserts** before feeding b: its book's limits equal `bpol.BookLimits()`, and its tracker's retention equals `bpol.TrackingConfig()`'s, so dropping the wiring fails the test rather than passing quietly.
- **Guard** (`p2p.TestBlue105EveryBoundReachesTheNode`, new): for each `nodepolicy.Bounds()` entry, set at Min and then Max, the result must differ in at least one of `FromPolicy`, `BookLimits`, `TrackingConfig`, or the node's own config (`EntryCacheBytes`, `HistoryConfig`, `CreditConfig`, `VersionsConfig`, `BountyConfig`). A bound that reaches none of them must be in a short list of fields the node reads directly (`switch_settle_seconds`, `seen_size`, `max_pending`, `credit.pending_tx_per_credit`, `snapshot_every`, `series_ceiling`, `pool_ceiling`), and the test checks the source that each is read in `pkg/node` or `pkg/nodepolicy` outside `limits.go`. A new bound wired nowhere fails it.

## Tests

Mutation checks (term 4), each at floor and ceiling:

| Change | Result |
| --- | --- |
| Drop both the book and tracker wiring | C50.1 fails on the book-limits assert |
| Drop only the tracker wiring | C50.1 fails on the tracker retention assert |
| Remove `seen_size` from the direct list | the guard fails |
| All restored | `go test -race -run 'TestC50\|TestBlue105' -count=3 ./pkg/p2p` passes |

Short checks (`scripts/checks.sh -skip-long`) on `fd09cb3`: all 11 steps ok (test 671 s, fuzz 250 s).
