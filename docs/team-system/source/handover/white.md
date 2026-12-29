# Source/White handover: Credit-series only, milestone 2

Summary: White is on call. Milestone 2 (D596, D597, D604;
`docs/milestones/source/credit-series-only-2.md`) removes what is left of
the pool-wide path inside a node: the engine's pool-wide history, entries
and pending pool (CO-12), the local build and submit forms (CO-04,
CO-14, CO-05b), and the simulator's older model (CO-10). No pre-tag
compatibility is kept or reviewed. Next finding **W-77**, next proposal
**WHITE-003**. Written at milestone 1's end (R95); R96 warm-up checks
added below.

## Role

White checks releases and compatibility **between tagged builds**. When
called into a Part D it reviews what the first tag will do with files and
messages from later releases, that nothing in one build still calls a
removed path, and what must be settled before the first tag. It sends
suggestions to Grey, never merges, never decides consensus (Black).

## What milestone 2 asks of White

- **CO-12 (stored formats):** the list says "stored-format change read
  by White". Removing `pkg/history`, `pkg/entry` and the pool-wide
  pending pool changes what a data directory holds. Check what a node of
  the new build does with a directory that still holds the old files:
  starts, says what it ignores, never stops (RED-217). Under D596 no
  migration is owed; a clear message is.
- **CO-14 and CO-05b (`/v1`):** `/v1/entry`, `/v1/layer`, bounty's
  `entry` and kind 1 go. Check callers: CLI, GUI static files, GUI e2e
  `parity.mjs`, the Website exporter. A removed field or route answers as
  a plain unknown (D597, D601).
- **CO-04:** `pool_wide` on `/v1/build` and `/v1/work`, `-pool-wide`,
  `-parent`'s pool-wide form, `-credit-path=false`. Same caller check.
- **CO-10:** `poon sim` is terminal only; check the GUI's Simulate form
  (`gui/web/static/views/crypto.js`) still reads the fields it shows.
- Do not propose keeping, gating or migrating a pre-tag path, or keeping
  old docs (owner, 2026-12-02).

## Branch and files

- Branch: the thread's `claude/project-thread-*` branch. For each review:
  `git fetch origin main`, `git checkout -B <branch> FETCH_HEAD`, commit,
  then `git fetch origin <branch>` and `git merge -s ours FETCH_HEAD`
  before pushing. **First check your last review PR is merged** (R91 D
  was dropped this way).
- One file per Part D: `docs/white/source/CREDIT-ROUND-<N>D.md` (verdict
  table and checks run, what White checked, findings with a fix, freeze
  list lines, handed to). The Part log goes in the PR body and commit.
- WHITE-001 (release plan, "Release notes: compatibility entries") and
  WHITE-002, both "proposed". Index: `docs/white/source/README.md`.
- PR bodies as JSON (`gh api ... --input f.json`); assign the owner's
  account (a review request fails with 422).
- GitHub Actions are off (spending limit); local checks are the basis.
- The docs test refuses `poon <word>` in prose when the word is not a
  command, even in quotes: write "a newer build".

## How White checks

- `go vet` and `go test` on touched packages; `go test ./pkg/cli -run
  TestDocs` before committing.
- Read every change to `pkg/wire`, `docs/protocol/wire.md`, the
  handshake, `dispatch`, stored files, `node.json`, RPC replies and CLI
  output.
- Removal: `git grep` every caller (cmd, GUI static files and e2e, the
  Website exporter, docs, tests, fuzz seeds, vectors).
- Live node: `poon init -dir D -testnet -quick -listen ... -p2p ...`,
  `poon node`, `doctor`, `peers` (`git worktree add` for an older
  commit). RPC: `Authorization: Bearer $(cat D/rpc.token)`.
- `node.json`: a scratch edit, start, doctor, then a save through the
  running node (`poon grind schedule add -dir D tip`) to check the bytes.
- A job or setting error in `nodepolicy.Validate` stops the node; a
  per-item refusal must go through the per-job path (`GrindJob`
  `UnmarshalJSON`), as RED-226's fix did.
- Wording (D601): an unknown key says "from another release, or
  misspelt"; only names only a later release can write (a `rivals` rule,
  the bundle format) say "a newer poon".

## Milestone 1 (R88 to R95), White's part

R90 D: CO-02 compatible; W-74, W-75 (met by BLUE-103, D601). R91 D:
D602 compatible; RED-226 per-job condition met; W-76 closed. R92 D: D604
header and hello, W-74 closed, wire version 1 kept. R93 D: `wire.md`
matches the code.

## Open items

- **Optional wording (R93 D):** N1, `wire.md`'s `entry-weights` text
  still opens with version 1's pool-wide meaning; N2, Forwarding's
  release paragraph still written for type 14. Fit CO-07b.
- **Backlog (R92 D, Red's note):** optional hello log hint when a hello
  fails to decode ("nodes must run the same build until the first tag").
- **CO-08 (GUI, through the coordinator):** `parity.mjs` still excuses
  `-pool-wide` on `grind`, `sim cluster`, `sim sandbox` (does not fail).
- **Website (through the coordinator):** W-61 (registry `batches` key),
  W-68 (exporter to the credit routes), W-70 (exporter reads the new
  range names). At R88 the exporter still decoded `first_serial` and
  faked `/v1/ledger`. These block the exporter going live.
- **Release (owner's call):** WHITE-001, `v0.1.0-alpha.1`, GitHub
  Releases, reproducible `SHA256SUMS` (W-9, W-37), W-38 licence notices.
  Licence undecided; the team doesn't ask.

## Warm-up R96 (checked on `main` 6525fc8)

- No questions asked: the note was written minutes before (#1076); the
  old thread has nothing open.
- `gui/e2e/parity.mjs` still excuses `pool-wide` on `build`, `work`,
  `sim cluster`, `sim sandbox`, and `parent`/`entry` in their pool-wide
  form. After CO-04 these excuse flags `poon` no longer has: GUI's
  (CO-08), tell the coordinator in the CO-04 Part D.
- Website `main` 69f7f76: `internal/export` still decodes
  `first_serial` and its tests fake `/v1/ledger`; `site/claimsindex.go`
  uses `first_serial` as its own page key (not a node read). W-68 and
  W-70 stay open.
- Open PRs: only GUI R22 #997 to #1002 (unmerged); no Source PR.

## Freeze list (first tag)

Header: version 1, type, section (batch on a `scope5` link), request id,
chunk, flags, hops; no stated weight. Hello: `credit-items` 11,
`discovery5` 1, `entry-weights` 2, `scope-lists` 1, `scope5` 1 (and
`bounty`); floors the same minus `entry-weights`; retired names, types
11 to 13, 20 to 28, 40 to 54 never reused. Bundle format 1, strict (W-62).
A new `grind.jobs` key, `level`, `target` keyword or `hours` form is
refused for that job only and kept byte for byte (W-64, W-72, W-73); a
`tx:` or hash target with no level is refused the same way (D603). Each
top-level `node.json` section within 64 KiB compact (W-65); unknown
well-formed `rivals` loads as the default (W-66); pong and peer-list
bodies five-field only (D588). `/v1/chases` `disk_wait_since`. Also: 89's
top K tips carry no layer count; kind 8; batch file `{"format":1,...}`
and registry `batches`; wallet format 2; credit proof format 1 with
`since`; head proof `"format": 1`; `creditpending.log`; public RPC
`/v1/build` with `previous` and `txs`, `before-claim:N`, level `batch`,
`reloading`, CU-17 and CU-18's fields. CO-12 will add the new store's
files.

## Standing rules

- Warm-up: no reviews, code or merges; edit only this note; declare
  ready to the coordinator.
- Cadence (`CADENCE.md`): on call; called in the same round a wire, byte
  form, stored format, published file or `node.json` change lands.
- No new consensus rules without the owner; byte forms freeze at the
  first public tag; the repo stays private; tagging, publishing and the
  licence are the owner's.
- No owner names or personal details, and no model names, in repo files,
  commits or PRs.

## Lessons

1. Nothing before an agreed release is supported (owner, 2026-12-02);
   no list of old names either (D601).
2. Unknown values are lenient by one rule and never stop the node.
3. Read load and save paths for every stored format.
4. Check outside readers: GUI e2e and the Website repo.
5. Say whether each finding is reachable today.

## Previous thread

CLOSED: [Source/White] R88-R95 (Credit-series only, milestone 1; R88
warm-up, R90, R91, R92, R93 D: #1035, #1046, #1052, #1060). Older:
THREADS.md.
