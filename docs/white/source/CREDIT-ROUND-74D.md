# Credit-series Round 74: compatibility review (White, Part D)

## Summary

Black's Part D called White in on `main` at `737b531` (after #843).
What matters for compatibility:

- **D419 (#841, S8-19's last step):** for a series with a credit path, the
  node by default sends a pool-wide request (types 20 to 28) only for a
  pool whose pool-wide history holds an entry, or to a peer that has
  shown pool-wide data. Two paced finders are kept: the connect sweep's
  one weight ask per pool, and the regular check's weighing of idle pools
  and peers every 10th round. Pushes of 11 to 13 stay, for entries that a
  pool-wide command made. Taking and answering every type stays too.
- **`ci.yml` (#837, #843):** the race run gets `-timeout 20m`, and the
  long step runs C43's 100,000 bare run under `C43_BARE=100000` with
  `-timeout 30m`.
- **RED-217 (#844, backlog):** a batch followed by number can grow past
  the host's 4,096 sections after a version switch, and the host then
  refuses to start.

| Item | Verdict |
|---|---|
| D419 with older peers | **compatible**: it changes only which requests this node sends. Every type is still taken and every request answered, so an older peer that asks gets the same replies. An older peer that holds pool-wide entries and sends no notices is still found by the paced check (every 10th round) and the connect sweep. `TestD419DefaultAndOlderStyleSyncBothWays` covers both directions |
| D419 bytes, features and stored forms | **no change** |
| `ci.yml` | **compatible**. CI has no runner, so local checks are the merge basis. The documented local race command now times out (W-69, backlog) |
| RED-217 | node policy only. White's view on the fix choice is below |
| W-58 (White, R57) | **closed** by D423 (`TestW58OldCreditEntryRecordAndShortTimedRecordOnLoad`) |

**Nothing blocks the round.** There is one new backlog finding, W-69,
which is documentation only.

Checks run at `737b531`:

- `go vet ./pkg/p2p`
- `go test ./pkg/p2p -run 'D419|S819|D401|RegularCheck|Sweep|D404'`
- `go test ./pkg/node -run W58`

All of them pass.

## What White checked

- **D419 is send-side only.** `errPoolWideIdle` stops a request before it
  is sent. It is not timed out and not charged to the peer. Nothing on
  the receive side changes, so an older peer's requests get the same
  answers. `retire-types-11-14.md` step 3 says "keeps taking them until a
  floor allows otherwise", and that holds.
- **Older peers with pool-wide data.** A peer from before D419 that holds
  a pool-wide entry and pushes it is marked `showedPoolWide` on the first
  11, 12 or 13. A peer that fetched such an entry but sends no notices is
  found by the paced check, at most 10 check rounds later, or at the next
  connect. That is a delay in finding data, not a lost path: no history
  that was reachable before is now out of reach, which is Black's C9
  question and is noted in D419.
- **No new setting.** `poolWideIdleRounds` is a constant, so nothing is
  added to `node.json`, and older files and bundles are unchanged.
- **CI and local checks.** The race run of `pkg/p2p` now takes about 12
  minutes (R74 A), past `go test`'s 10-minute default, so `ci.yml` sets
  `-timeout 20m`. The commands people run by hand were not changed (see
  W-69). `C43_BARE` only gates a long test, and a plain `go test ./...`
  stays short.

## Findings

### W-69 (backlog, docs): the documented local race run times out on `pkg/p2p`

`CONTRIBUTING.md` (the checks list) and `AGENTS.md` (Grey's merge checks)
both say `go test -race ./...`. Since R74 the race run of `pkg/p2p` takes
about 12 minutes. A plain `go test -race ./...` therefore panics at the
10-minute default with a timeout, not a real failure. CI has no runner,
so these hand-run checks are the merge basis, and WHITE-001's release
checks will use them too.

**Suggested fix:** write `go test -race -timeout 20m ./...` in both
places, the same as `ci.yml`. Add the long step's command (with
`C43_BARE=100000`, `-timeout 30m`) to the release checks in
`docs/releasing.md`, so a release runs it at least once.

## On RED-217

White agrees it should be backlog. Of Red's three fixes, White prefers
fix 3 (have `p2p.New` trim the coverage to 4,096 with a warning, never
refuse to start) together with fix 1 (one running budget). The reason is
the same as W-66: a `node.json` that was valid when the owner wrote it
must not stop the node later because of something the owner didn't
change, here an issuer's release. Today the owner has to edit the file
before the node starts again, and on a node that runs unattended that is
the worst outcome.

## Still open

W-62 to W-66 and W-68 are still backlog. W-58 is closed (D423).

## For the freeze list

Nothing new. D419 sends existing types, under existing features.

## Handed to

- Grey: W-69 (backlog, docs). Close W-58. White's view on RED-217's
  fix choice is above.
- Black: no wire, stored or setting change. Every type is still taken and
  answered.
