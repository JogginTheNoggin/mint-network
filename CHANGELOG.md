# Changelog

## Unreleased (0.1.0)

The first release: a full node for Proof of Ownership, with its wallet and
simulator. See [docs/roadmap.md](docs/roadmap.md) for what each milestone
built.

- **Consensus core:** credit series, batches and pools, threshold
  policies, transactions, credit entries and pool entries with the head
  root, leveled layers and weight, selection and switching of pool
  histories and batch versions, and the pending transactions per credit.
- **Node:** an append-only, checksummed store replayed on start-up, node
  policies, and a local RPC on loopback with a token.
- **Network:** a framed binary wire protocol, forwarding, catch-up, peer
  discovery and relaying, address registries, peer categories, ranking,
  tracking and chasing.
- **Wallet:** keys from one sealed seed, claims, payments with coin
  selection, payment requests, co-signing and light mode.
- **Simulator:** many real engines over a modelled network on the credit
  path, with load, partition and churn scenarios (`poon sim`).
- **Hardening:** fuzzing of every decoder, benchmarks, a security review
  ([docs/security.md](docs/security.md)), a separate cap on inbound
  connections, byte form v1 and wire version 1 declared stable, a
  supported Go toolchain, and reproducible release builds.
- **GUI:** `poon-gui`, a local web app over the same `poon` commands
  (`pkg/cli`), with a terminal that is `poon` itself, a job list, and a
  locked-down loopback server ([docs/gui.md](docs/gui.md)). `poon-gui
  -view-only` runs every command in poon's view-only mode, and the GUI
  masks a passphrase or seed exactly when poon reads one (D89). Its Work view
  runs and follows `poon grind` jobs: devices, plan, rate and finds. The
  header shows the release it runs, the same version `poon version` prints
  (GUI-GREEN-058). A ledger export shown in the page is said in
  one line with Save as file, offered only for one whole ledger file, and
  poon's output is folded under Output as printed (GUI-GREEN-059). A long
  view's Jump to list is a row across the view, not a narrow column
  (GUI-GREEN-060). The Wallet view lists the seven steps of a key kept
  off the machine, and Pay warns before it runs with no co-signing file
  (GUI-GREEN-061). A Bounty market view runs `poon bounty`: offers, claims
  to pay, peers' offers to work, post, pay and cancel (GUI-GREEN-062). It
  offers Cancel only on an open offer and shows each time in the reader's
  own words (GUI-GREEN-063). With no offers it offers only the steps the
  node takes, and a switch reads on or off where node.json sets it
  (GUI-GREEN-064). Ask says its strongest offer can only narrow
  `bounty.max_strength`, and to ask again after a reload (GUI-GREEN-065).
  Ask gives the number of peers asked only when there were some, as
  poon's note covers none, and the page's request header is `X-Poon-GUI`
  (GUI-GREEN-066). In the Ledger view a mint's number opens who holds it
  and in which pool, and Find takes a mint number; an entry built with no
  layer offers Add a layer to it, filled in (GUI-GREEN-067).
  A finished step on Getting started keeps only an outline button, so the
  next step stands out (GUI-GREEN-068); on a narrow window a long view's
  jump list is one menu, the Wallet picker links to Create or restore a
  wallet, and Bounty says how to turn the market on before the refusal.
  Batches of a series reads the credit-series range names (D531); Add a
  layer offers the batch level (D535); a credit whose pending read failed
  says so and offers no Claim it (D534).
  The History view's Pools screen reads the followed series and then the
  credit path a page at a time (D548); the Bounty view names each offer's
  level (D549); the network badge reads `poon policy export -network`
  (D552); at level batch, Add a layer asks only for a batch version id,
  which Batches of a series copies whole (D550, D551).
  The Pools screen reads at most four pages with no followed pool per
  press and says how far it read (D553); Build a rival claim builds on
  the credit path and offers Add a layer to it (D555).
  The GUI keeps nothing of the old version (D612): the history file
  forms, Submit an entry or layer, the hex print, the grind `tx:` and
  entry targets with Until from reaches, the Watch view's pool-wide
  kinds and the old Explore link are gone, and no read sends
  `-credit-path`. Build an entry no longer sends `-for` (W-77, D614);
  its Device and Threads apply to the layer that Layer tries adds.
  The Watch view drops its weight column and `(void)` mark (D619).
  The Node view drops the pool-wide status (entry cache, snapshots,
  replay, Each pool, `-counts`, `-reverify`), and the Work view drops the
  layer floor and rate (D612 G25, G26).
  Simulate offers load, partition and churn on the credit path, and its
  verdict says whether a partition ended on the heavier side (D623).
  The Work view shows a node.json grind job `poon` refuses, with its
  reason, and lists such a job's unknown fields in the Schedule (D630).
  Pool numbers and bounty amounts above 2^53 show digit for digit in
  build replies and the Bounty view (GUI-045).
- **Cryptographic choice:** a series can use SHA-256, SHA-512/256,
  SHA3-256, BLAKE2b-256 or BLAKE3; allow Ed25519, ECDSA (P-256, P-384,
  P-521, secp256k1), BIP-340 Schnorr and ML-DSA-44/65/87 keys; and allow
  hashlock and nested k-of-policies addresses
  ([docs/cryptography.md](docs/cryptography.md)). Wallets choose their key
  algorithm (`poon wallet create -alg`); `poon crypto`, `poon keygen -alg
  -hash` and `poon series new` are new. Requires Go 1.27.
- **Viewing and watching:** one filter (series, pool, mint, address,
  address policy, transaction, event kind) for views of pools, ledger
  pages, pending transactions, unspent portions, a transaction and an
  address, and for a live event stream (`poon pools`, `ledger`, `pending`,
  `unspent`, `tx`, `address`, `watch`; `GET /v1/watch` as NDJSON).
- **Live following:** `poon follow` and `poon unfollow` (and
  `POST /v1/follow`) change what a running node follows and apply it at
  once by reloading the node in place; `poon reload` and SIGHUP do the
  same after a hand edit. `poon wallet follow` applies at once too.
- **Wallet:** new wallets seal the seed with Argon2id (D95); older
  PBKDF2 wallets still open, and `poon wallet passwd` upgrades them.
- **Read-only use:** `rpc.view-token` reads and nothing else (D100), and
  `poon -view-only` / `POON_VIEW_ONLY=1` runs only the commands that read
  (D101). `poon help`, typo suggestions, `poon doctor`, `-o table`, shell
  completion (`poon completion`) and `GET /v1/metrics` are new. A
  passphrase typed at a terminal is no longer echoed.
- **Logs and diagnostics:** levelled, structured node logs (`poon node
  -log-level -log-format`, plain, text or JSON; D104), and `poon version -v`
  with the Go version, platform, commit and dependencies.
- **Performance:** signatures are verified once per witness and before
  the node's lock, items share fsyncs, and branch ranking and hashing
  are cheaper (D105): several times the transactions a second, with no
  rule change.
- **Safer operation:** a reload onto a broken `node.json` is refused and
  the node keeps running (D106); `poon wallet create -restore -` reads
  the seed hidden.
- **Grinding:** `pkg/grind` detects the CPU (and its hashing features)
  and GPUs, picks a grinder for the series' hash on a chosen device or
  auto, and runs jobs in the node on the tip, pending transactions or an
  entry, by hand, within hours or from `node.json` (D109). `poon grind`
  (devices, bench, start, run, jobs, stop), `/v1/grind`, watch kind
  `grind`, and `-device`, `-threads`, `-for` on `poon build` and `poon work`
  are new; grinding uses every core but one, with the same result.
- **Grind jobs, refined (D112, D113):** a `tx:TID` target grinds for one
  payment until it is safe; a job can carry a lease, and `poon grind run`
  keeps one, so a job whose follower dies stops; a hangup stops a `poon`
  command as an interrupt does (but reloads `poon node`); a device that
  cannot grind is refused at start; progress comes at most once a second
  with a steadier rate; one `start` per job, then a `plan` per pool;
  waiting jobs say what would help; job-wide events reach watchers of
  their series. `poon grind schedule` (list, add, remove, set) and
  `/v1/grind/schedule` change the jobs `node.json` starts, applied at once
  with no reload. A native BLAKE3 grinder keeps chaining values (5 times
  faster entry tries), and `-o table` spreads nested objects into columns.
- **For front ends:** `poon doctor -o json|table` and a `fix_args` per
  check, and `cli.ErrorCode` and `cli.SecretOutput` so the GUI handles
  errors and secret output the way `poon` does (D110).
- **Library:** the commands are package `pkg/cli`, so the GUI runs the
  same code as `poon` (D84).
- **Fixed:** a node catching up a heavier ledger one entry at a time could
  prune each entry before its work arrived and never switch (D79).
- **A heavier ledger is always reachable (D115 to D117):** no node policy
  can stop a node reaching a heavier valid ledger. A chase finds a split
  at any depth by halving, takes in any run of entries without layers,
  and yields and resumes past its time slice instead of giving up; only
  hashes shown false are bad-listed. Entries and transactions have no
  size or count cap: an entry larger than a frame travels in parts (new
  wire types: parts request, large, part), and the store splits large
  records. `p2p.depth_limit` and `fast_catch_up` are ignored.
- **Grinding (D118, D119):** `grind.layer_floor` keeps every layer above a
  floor (off by default; several times the credit for the same work);
  SIMD lane grinders in a `GOEXPERIMENT=simd` build; jobs stop at once
  and report progress each second; `poon grind schedule remove -target`
  guards against a stale row number.
- **Held branches and many layers (D121, D122):** a node that holds a
  heavier branch's entries without their layers now switches to it; layers
  added deep in a shared ledger are fetched; an entry with any number of
  layers is counted (wire types 27, 52, 53); budgets count only what they
  let through. Witnesses of large transactions are checked on every core,
  events no longer walk every branch, and `grind.layer_rate` bounds what
  `layer_floor` sends (`poon grind schedule set -layer-rate`).
- **Long chases always go on (D124 to D126):** a chase paces its requests
  under the sender's budget and keeps its progress through a timeout;
  paging one entry's layers yields each page and checks their order; step
  4 moves on only past what it counted; a chase waiting for disk space
  shows in `poon chases`, `poon doctor` and the metrics. Grind schedule
  changes are made on the node (`POST /v1/grind/schedule/edit`, `If-Match`
  on `PUT`), so two at once both apply. Large items are encoded once, and
  large-entry parts live in the data directory; `grind.layer_rate` is at most 50
  a second, so a node's own layers stay inside peers' default budget
  (D127).
- **Slow senders and larger pages (D128 to D130):** kept progress and
  parts files of departed senders are cleaned up, while a stalled chase's
  progress outlasts its sender's backoff and a stall that made progress
  does not double it; chases ask for hashes in pages of 4,096; the grind
  schedule shows its version and limits, and edits take `-if-version`.
- **The disk reserve and paced askers (D131 to D135):** kept progress
  holds nothing per layer, and a fetch at the disk reserve reclaims the
  parts of an idle sender, a departed one, or one with more still to come,
  so a sender trickling a huge claim never holds the room an honest entry
  needs; an asker learns a sender's request budget from dropped requests
  and stays under it; catch-up checks signatures on every core; a full
  grind schedule leaves room for four user jobs, an edit restarts only the
  jobs it changes, and offline edits take the data directory's lock; `poon
  doctor` offers a command for a lowered value.
- **Turns at the disk reserve and faster restarts (D136 to D138):** a
  learned pace is probed back up; a slow fetch waiting for disk gets its
  turn, so one lost request or a slow honest link never leaves an entry
  of the heavier ledger waiting for good behind a trickler; `node.json`
  writes from the CLI take the data directory's lock; restart checks the
  store's signatures on every core; `poon doctor`'s fixes name the policy
  they checked, and floor or rate changes restart no grinding job.
- **Paid cuts at the disk reserve (D139 to D141):** a fetch waiting for
  disk takes room only for the bytes that arrive, cut from the end of a
  file whose sender left, stalled, or delivers at least 1.5 times more
  slowly over a whole chase, so neither a trickler nor colluders cutting
  each other in bursts can hold the room against an honest sender;
  `poon wallet follow` replaces the series' rule in one change; status and
  `poon doctor` say when `node.json` waits for a reload.
- **Headless and GUI level (D143):** `poon follow -replace` sets a
  series' followed pools in one change, as the GUI does; `poon submit
  entry|layer` hands the node an entry or layer made elsewhere;
  `poon grind jobs ID` shows one job; a test fails when an RPC call has no
  `poon` command.
- **Safer wallet writes (D144, D145):** a `poon wallet` command never undoes
  another's change, a new passphrase included (it saves only over the file
  it read, under a short lock); a typed new passphrase is asked for twice;
  `poon submit` reads a file or standard input, `build`/`work -bytes` print
  what it reads, and the node's own RPC takes an entry of any size with the
  full token.
- **Round 16 (D146, D147):** a payment holds the wallet from before it is
  sent until it is saved, and every wallet command that saves reads the
  file again after its prompts, so nothing saved meanwhile is lost;
  `poon submit` reads a `-bytes` reply as printed and sends a large entry's
  hex as read; the node reads an entry body once, setting aside at most
  64 MiB before the bytes arrive; Windows locks a data directory as Unix
  does.
- **Sharing node policies (D148, D149):** `poon policy export` writes one
  JSON file with a series, a node policy or every saved node policy, without
  this machine's own settings unless `-full`; `poon policy import` shows what
  it would add, change or keep and applies it only with `-apply`, live on a
  running node; a wallet command waiting since before a passphrase change
  is refused; wallet, peer and node files are written durably; help lists
  only the flags a command takes; a large entry's buffer ends at its size.
- **Safer imports (D150, D151):** a default import takes only what to
  follow, `-settings` the node's settings with the lines that switch off
  defences listed first; a node bundle is planned whole before anything is saved;
  `-if-digest` applies only the file that was previewed; plans show
  values; and a wallet command opened before a passphrase change, `seed`
  and `cosign` included, no longer unlocks with the old one.
- **Round 19 (D152, D153):** plans count the pools a follow takes on and
  list every node setting first under `-settings`; `-if-digest` needs
  `-apply` and a full digest; a node finds its stores from disk; and the
  weight check of priority peers can no longer be turned off (at most an
  hour apart).
- **Settings export and import (D154, D155):** `poon settings export` and
  `poon settings import` carry a node's settings, without what it follows
  or anything personal, to another machine. The preview lists what may
  not fit there, and `-map-path` remaps file paths. The weight check asks
  within each peer's budget. A whole-series follow of a huge series costs
  little in p2p. Taking a pool off a large follow writes `except`. The
  import digest covers the options too.
- **Peer book (D156, D157):** `poon peer add|remove|label|connect` edit the
  peer book by hand; `poon peers` filters by category, mint policy, label
  or address and `poon tracking` by blocked or timed-out; `poon peers
  export|import` carry the book or chosen categories, landing unlisted,
  with blocks only on `-blocks`. The manager dials imported addresses when
  short of peers, unless `p2p.no_dial_imported`. A plain export leaves out
  personal registries and grind jobs (D156).
- **Settable limits (D158, D159):** node.json sets the peer book's size
  (`p2p.max_book`, 256 to 65536) and per-range share, verified peers per
  range, retry and registry pacing, and the tracker's address count and
  memory, each with a floor and a ceiling. Imports take at most a quarter
  of the book, and `poon peer remove -imported` forgets them (D158).
- **Rival claims and settable limits (D160, D161):** `poon claim -parent
  before-claim` claims a mint the selected ledger has claimed on a branch
  from before that claim, to grind until it outweighs the other; `poon
  build -parent` builds on any held entry. `poon policy limits` lists the
  bounded settings and `-set` changes them, live in a running node.
  `seen_size`, `max_pending` and `ties` have bounds, and a full book makes
  room by the oldest unreached candidate (D160).
- **Variable supply series, phase 1 (D163):** a series can be variable.
  Its issuer releases more parts of M mints later, in order, and each
  release proves every part before it (PoON section 16.8). This round
  builds the definition (format version 2), part ranges and ids, release
  records and checks, the issuer tools `poon series new -variable`,
  `poon series sign`, `poon series release` and `poon series parts`, and
  test vectors. A node does not follow a variable series yet: it reports
  it unreadable until phase 2 builds its transactions
  ([docs/variable-supply.md](docs/variable-supply.md)). Fixed series keep
  their bytes and ids exactly.
- **Variable supply series, phase 2 (D166):** nodes follow variable
  series. A variable mint names its part, which its transaction's body
  and tid cover; fixed transactions keep their bytes and tids. A node
  keeps the newest release of each series in node.json, and a
  transaction on a part it has no release for waits (409 `waiting`):
  it is never invalid and is taken once the release arrives. New:
  `poon series add-release`, `POST /v1/series/release`, `poon series
  followed`, and `variable` in `GET /v1/series`. `poon series sign`
  prints a signed series file that `poon init -series` reads.
- **Variable supply series, phase 3 (D168):** nodes pass releases on. A
  node sends a peer the newest release of each variable series it
  follows when they connect (wire message type 14, ignored by nodes that
  do not know it) and passes on each new one; the receiver checks it in
  full, keeps it in node.json and opens the new part's pools with no
  reload. `poon series add-release` takes a release in place too
  (`in_place` in the reply). `poon series parts` adds `mints_released`,
  and a command refused only because its part is not released yet exits
  with code 3.
- **Round 37 fixes (D199):**
  - A bounty offer is at most 1,024 bytes, alone or in a list.
  - Offers held from one network address are bounded as one peer's
    are; an IPv6 /64 counts as one address for offers and leases; an
    offer this node has a lease on is kept when the held list is full.
  - The bounty done file is read a line's start at a time, and an offer
    left out for being done is reported.
- **Round 40 fixes (D207):**
  - `POON_VIEW_ONLY` is on for any value but empty, `0`, `false`, `no`
    or `off`, so a value it does not read leaves view-only mode on.
  - Data from builds before the rename is not read; a node pointed at it
    refuses to start. The guide says to start fresh.
  - A grinder's held offer of more than 16 layers reads filled once the
    payer accepted every layer.
- **Round 45 fixes (D218):**
  - A seed or key you give needs `-alg` when the series' key option 0
    is not Ed25519, so the same seed cannot become another key and
    address because of the node policy; `wallet create -restore` says
    which algorithm it uses before it writes the wallet.
  - A `node.json` that exists but does not load is an error, not the
    built-in default series' key options.
  - With several series and no `-series`, an algorithm name must be one
    at least one series allows.
- **Round 50 fixes (D231):**
  - A payment taken while the node had no peer is sent to three peers
    (one per address) as they connect, or until another peer pushes it
    back, not only to the first, which could drop it.
  - A held learned pace waits twice as long before each re-probe that
    finds the same budget (up to 30 windows), so a peer with a low
    request budget no longer flags this node often enough to time it
    out.
- **Credit series round 42 fixes (D326, BLUE-083):**
  - A peer naming many batches the node does not know can no longer
    cost it seconds of work on each connection or ping. Finding which
    batches are still awaited now takes time in step with the reply.
- **Credit series round 49 fixes (D338, BLUE-087):**
  - A large item sent in parts now costs its sender as each part comes,
    so an endless item can no longer fill the disk for free.
  - A peer the node has not checked can no longer put parts on disk.
    Pushed parts have settable limits apart from the room the node's own
    downloads need. Past them, large items from different networks take
    turns, so no legal item is kept out for its size and no slow sender
    can hold the others up. When the disk is nearly full, the sender
    holding the most disk is dropped first.
  - A sender over its budget is slowed, not dropped. An item whose parts
    stall ends its connection, and each retry needs half the speed. A
    pushed item dropped for lack of room is fetched again once there is
    room.
- **Credit series round 52 fixes (D343, BLUE-089):**
  - A peer that keeps re-sending what the node already holds can no
    longer keep it asking for more forever, and such answers no longer
    make the node ask that peer again sooner.
  - One peer that claims to hold heavier histories of every pool can
    no longer crowd out other peers' catch-ups: they are shared out by
    network range and taken in turn.
- **Credit series round 53 fixes (D345, BLUE-090):**
  - When versions of a batch compete, the node now checks every pool of
    every competing version in turn over time, however large the
    batches, instead of the same first pools every time.
  - The pools a node already holds are still checked as often as
    before while that goes on.
- **Credit series round 54 (D346):**
  - A node catching up a pool's history from a busy peer no longer
    pauses for about a minute when an answer arrives before the node has
    stored what came with it: it waits for it and asks on.
  - Step 6 of the Credit-series update (wire and P2P) is complete, for
    the consensus review to confirm.
- **Credit series round 57 fixes (D352, BLUE-093):**
  - The pending age setting (`credit.pending_age_seconds`) now works on
    a running node: pending entries past their age are let go within a
    minute. A restart no longer makes every pending entry young again.
    Pool item logs written by this version store each credit entry's
    arrival time. An older version reading them leaves those credit
    entries out and fetches them again from peers.
- **Clean-up round 87 (D589 to D595):**
  - A grind job with a target keyword or hours form from a newer release
    no longer stops the node: it is refused alone, listed by
    `poon grind jobs` and `poon doctor`, and kept as written (D589). A
    schedule write that types such a job is refused as invalid (D590).
  - Check times re-measured on a local 4-core container; every timeout
    keeps a third of margin (D591). Tests: the `pkg/p2p` race run is
    about 30% faster (480 s to 339 s locally) and `pkg/sim` 379 s to
    273 s; tests that lowered process-wide limits now set them per test
    host and run in parallel; real nodes' limits are unchanged (D592,
    D593).
  - Fixed: a node whose peer answers weight asks slowly could take a
    heavier rival batch version minutes late, because the regular check
    skipped rival pools it had no room to ask; it now asks them as soon
    as there is room (D594). Tests: the S9-04 tests wait for each link
    to be verified before pushing (D595).
- **Credit-series only round 105, milestone 2 (D627):**
  - A node no longer hangs on shutdown when the pending age timer runs at
    the same moment: it stops the timer before it takes its own lock.
  - The docs describe the credit path as the node's only path (CO-07b);
    the old entry form stays in the byte formats as a record, for the test
    vectors. Tests: the p2p tests that slept after connecting now wait for
    both sides to verify each other before they push (CO-15).
- **Credit-series only round 104, milestone 2 (D625):**
  - CO-12e: the last pool-wide packages are gone (`pkg/history`,
    `pkg/entry`, `pkg/chase` and the pool-wide pending pool). `poon
    chases` (`GET /v1/chases`) now says only whether a large item waits
    for disk space; its `groups` are gone. The test vectors file is
    unchanged.
  - `poon sim load` and `churn` report `tied`: a pool whose nodes hold
    different tips of exactly the same weight is a tie, not a
    disagreement, and no longer makes `agree` false.
  - Fixed (D626): on a machine with a working OpenCL GPU, `auto` picked
    the GPU, but grind jobs cannot use its search yet, so they ran on one
    CPU core. `auto` now picks the CPU; asking for the GPU runs the CPU's
    hasher on every core but one, and the plan's reason says so. `poon
    grind bench` measures what jobs run, not the GPU search.
- **Credit-series only round 103, milestone 2 (D623):**
  - CO-10: `poon sim load`, `partition` and `churn` run on the credit
    path alone (credit entries, pool entries and leveled layers), with
    each node at the default node policy's limits. `load` and `churn`
    report `included` in place of `settled`, and `ties` is gone;
    `partition` reports which side weighs more (`heavier_side`,
    `weights`) and which side every node ended on (`winner`). `poon sim
    attack` and `sizing` are gone, with `-share`, `-threshold`,
    `-head-start`, `-give-up`, `-sizes` and `-k`. The engine's pool-wide
    core went with them.
  - Fixed (D624): grind jobs on a series of 65,536 pools or more followed
    whole work the pools in use on the credit path again (a pool with a
    pending transaction, a credit entry or a pool entry), and when none
    is in use the job says so instead of telling you to follow the pool.

- **Credit-series only round 102, milestone 2 (D621):**
  - CO-12d: the node no longer keeps pool-wide logs, snapshots or a body
    cache; a `pools/` directory an older build left is ignored, and the
    credit path's data is read as before. `poon node -reverify`,
    `poon status -counts`, `poon grind schedule set -layer-floor` and
    `-layer-rate` are gone, and the node.json keys `k`, `ties`,
    `entry_cache_mib`, `recent_window`, `snapshot_every`, `no_snapshots`,
    `grind.layer_floor`, `grind.layer_rate`, `p2p.fast_catch_up` and
    `p2p.depth_limit` load as unknown settings.
    `poon status` lists each followed series with its pending count, and
    the metrics have `poon_series_pending` in place of the pool and entry
    gauges. `poon watch` sends `dropped` again, from the pending set per
    credit, and its events no longer carry `weight`.
  - Fixed (D622): `poon doctor`'s open file check counts the batch
    versions' logs as the node does, not one file per followed pool; a
    batch-version switch no longer moves files under an older build's
    `pools/`, and `versions.json` no longer has a `void` list. When
    `pools/` is still there, the node's start log and `poon doctor`
    (`old-pools`) say so and how much space it holds; remove it to free
    the space.

- **Credit-series only round 101, milestone 2 (D619):**
  - CO-12c: the node no longer takes in, builds or grinds pool-wide
    entries and layers, and a pool-wide switch no longer changes the
    pending transactions per credit. `poon watch` no longer has the kinds
    `entry`, `layer`, `switch`, `selected` and `reverted` (unknown kinds
    now); `tx` and the credit path's kinds are unchanged.
  - Fixed (D620): `poon -h` and the docs no longer offer the removed
    watch kinds.
- **Credit-series only round 100, milestone 2 (D617):**
  - CO-12b: every transaction is taken on the credit path alone, checked
    in full at its credit's head, with nothing pool-wide asked first; a
    transaction is refused only by the pending set per credit's own rules
    and bounds. `creditpending.log` keeps every pending transaction. The
    `POST /v1/tx` reply no longer has `credit_only`.
  - Fixed (D618): a claim on a credit already claimed has its signatures
    checked before the node's lock again, as before CO-12b, instead of
    under it.
- **Credit-series only round 99, milestone 2 (D615):**
  - CO-05b: the pool-wide bounty offer (kind 1) is gone. It is an unknown
    kind that a node does not post, keep or load; `poon bounty list` no
    longer names a `pool-wide` level; `POST /v1/bounty/post` refuses
    `entry` and `find_pool` as unknown fields, and its reply has no
    `note`. Offers at a level (kind 2) are unchanged.
  - Fixed (D616): an offer's bytes no longer carry kind 1's pool number
    (kind 2 is 121 bytes, and its id changes once); `poon bounty list`
    shows the pool from the offer's pool id, by this node's series.
    `bounties.json` is format 2: a format 1 file's offers, in the old
    form, are left out at start and reported (RED-232).
- **Credit-series only round 98, milestone 2 (D613):**
  - CO-04: `-pool-wide` on `poon build`, `claim` and `work`, build's
    `-parent` and work's `-entry` are gone, and `pool_wide` on
    `/v1/build` and `/v1/work` is an unknown field. Every build and layer
    is on the credit path; `poon claim -parent` still builds a rival
    claim there. Grind jobs no longer list `from` or `entry`, and
    node.json's `until_from` is an unknown key (the job is listed as
    refused).
  - Also gone, since nothing makes pool-wide items now: `poon submit`
    with `/v1/entry` and `/v1/layer` (CO-14), `-bytes` on `build` and
    `work`, `poon history export` and `import` with their routes, and the
    true-only `-credit-path` on the reads.
  - Fixed (D614): `poon build` has no `-for`, and `-device` and
    `-threads` go with `-work` only; `device`, `threads` and `for` on
    `/v1/build` are unknown fields (the build never used them since
    CO-04). The history file's entry item codec left `pkg/wire`
    (RED-231).
- **Credit-series only round 97, milestone 2 (D610):**
  - CO-12a: the pool-wide history's readers are removed. `poon payment`
    and `poon holdings` are gone (use `poon settlement` and
    `poon unspent -serial N`); `poon pools`, `history`, `pending`,
    `unspent`, `tx` and `address` read only the credit path, and
    `-below`, `-in-serial` and `-credit-path` on `pay`, `address` and the
    wallet are gone. The pool-wide `/v1` read routes answer 404 or 405.
  - Black's map of every pool-wide use for the rest of CO-12
    (`docs/milestones/source/credit-series-only-2-map.md`).
  - Fixed (D611): the view commands take only the filter flags their
    credit-path read uses (`-series`, and `-pool` or `-serial`);
    `-address`, `-address-policy` and `-tid` are unknown flags there
    (`poon watch` keeps them). The RPC docs no longer list the removed
    routes, and the docs check refuses them. The wallet's legs no longer
    print `ahead` or a rival, which only the removed read filled, so
    every leg had said `ahead: true`; the margin against a rival is
    `poon settlement`'s (RED-229, RED-230).
- **Credit-series only round 95 and milestone 1's end (D609):**
  - Milestone 1 is confirmed: no pool-wide data travels between nodes by
    their own messages. `poon history export` and import, run by the
    owner, are the one exception, and go in milestone 2 (D609).
  - Milestone 2's final list (`docs/milestones/source/credit-series-only-2.md`)
    splits the engine core's removal into five round-sized parts.
    Decisions D597 to D599 and D601 to D608 are archived in
    `docs/archive/decisions/credit-series-only-1.md`.
- **Credit-series only round 94 (D607, D608):**
  - The first milestone's final check: two full local check runs on the
    same commit.
  - A bounty offer for a pool-wide layer on an entry is no longer sent to
    peers, kept from them, worked or claimed, and the `-pool-wide` help of
    `poon build`, `claim` and `work` says the item stays on this node
    (D608).
- **Credit-series only round 93 (D605):**
  - Tests: the network tests that ran twice, with the old pool-wide path
    on and off, run once; new tests show that no bounded setting at its
    floor or ceiling, and no hello claim, stops a node taking a heavier
    history, and that `poon doctor` warns while the node waits for disk
    space.
  - Tests: that bounded-settings test now applies every setting the way
    a node does, and a new test fails if a bounded setting reaches no
    part of the node (D606).
  - Docs: the wire spec, network and RPC pages, consensus audit and
    guides describe the Credit-series node.
- **Credit-series only round 92 (D604):**
  - The wire header no longer carries a stated weight, and the hello no
    longer lists `layers-from`, `many-layers`, `parts`, `release` or
    `layers-by-arrival`; peers are no longer refused for leaving out
    `layers-by-arrival`. A pre-Credit-series build can no longer talk
    to a new one (D596).
  - Plan: the local pool-wide build, work and submit paths and the
    pool-wide bounty offer move to the second Credit-series-only list,
    with the engine core that still reads what they build.
- **Credit-series only round 91 (D602):**
  - A grind job has no `pool_wide`, and `poon grind start` no longer
    takes `-pool-wide`: tip and pending jobs are on the credit path.
    `/v1/grind` refuses `pool_wide` as an unknown field.
  - `GET /v1/layers` is gone (`GET /v1/layers/level` reads layers on the
    credit path).
  - `poon sim cluster` and `poon sim sandbox` no longer take
    `-pool-wide`; the cluster report drops `pool_wide`, `tips`,
    `settled`, `entries` and `layers`.
  - Fixed: `poon grind start tx:TID -until-from W` and a job on a hash
    with no level are refused (RED-226, BLUE-104, D603). They ground on
    the pool-wide path, which peers no longer take, so a payment job
    could end "done" at W while the network held none of that weight. A
    node.json job with one is refused alone; the node still starts.
- **Credit-series only round 90 (D599):**
  - The pool-wide path's message types (11 to 13, 20 to 28, 40 to 54)
    are no longer sent, taken or answered: a node ignores them as
    unknown types. Only pending transactions are pushed outside the
    credit path's own types.
  - `poon doctor` warns, and `chases_waiting_disk` counts, while an item
    sent in parts waits for disk space (`/v1/chases` gains
    `disk_wait_since`).
  - Removed node.json keys that nothing read after the pool-wide path
    went: `p2p.no_confirm`, `no_notices`, `gap_order`, `arrival_max`,
    `entry_limit`, `hash_limit` and `layer_limit` (RED-225, BLUE-103,
    D601). A node.json that still holds one loads, and `poon doctor`
    warns about it (now a warning for any setting this release does not
    know, with the fix to remove it; a bundle's refusal no longer says
    to upgrade). The node
    does not confirm a stated weight with a second peer.
- **Credit-series only round 89 (D597):**
  - No code change. CO-01's map of every pre-Credit-series path
    (`docs/milestones/source/co-01-map.md`). The "Credit-series only"
    milestone is split in two: the wire, builds, RPC and CLI first, then
    the engine's pool-wide history, entries and pending pool.
- **Clean-up round 86 (D582 to D588):**
  - A grind job in node.json with a setting this release does not know
    is no longer run changed: it is refused alone, listed by
    `poon grind jobs` (state `refused`) and `poon doctor`, and kept as
    written on every save (D584).
  - `poon policy build` refuses a build section over 64 KiB, which an
    older release would drop; a hand-edited one loads with a warning
    (D585). An unknown rivals rule from a newer release loads as the
    default with a warning (D586). A bundle with an unknown key says a
    newer release made it (D582).
  - Removed the unused four-field forms of the pong and peer-list codecs;
    the bytes on the wire are unchanged (D588). Tests: every bound
    round-trips through a bundle (D583); the wallet planning check is a
    ratio in CPU time (D587).
- **Clean-up round 85 (D573 to D581):**
  - A credit entry's pruned Previous, noted during a pool walk, is asked
    for as soon as the walk reaches history the node holds, not when the
    walk's ask expires about 150 s later (D576).
  - Removed nine unused functions (`layer.GrindSearch`,
    `layer.GrindSearchKeep`, `testutil.Must` and six internal ones) and
    the per-peer feature checks the D515 floors made always true;
    behaviour unchanged (D573, D574). The `-credit-path` help says the
    pool-wide path stays for older-style data until the tag's floor
    (D575).
  - Tests: a serving raw test peer that answers asks and resends what the
    node drops (D577). Records: stale code comments brought to the
    present (D580); White's before-the-tag rows prepared (D581); a second
    backlog pass and the features list checked.
- **Clean-up round 84 (D536 to D547):**
  - A release a node takes while a new peer is being verified now
    reaches that peer once it is verified (D536). Before, it reached the
    peer by neither the connect's releases nor the push to verified
    peers, and nothing sent it later while the link stayed up.
  - Pruning many rival pool entries that share a credit entry is linear,
    not quadratic (D538).
  - `poon pools -credit-path` rows carry `start_credit_serial_id` and
    `end_credit_serial_id` (D540). `poon bounty list` offers carry
    `level_name` (`batch`, `pool-entry`, `credit-entry`, `transaction`,
    `pool-wide`) beside the numeric `level` (D541).
  - `poon batch list`, `batch check` and `series info` no longer print
    the old `first_serial`, `last_serial`, `first_pool` and `last_pool`
    beside the new range names (D546, D547).
  - Tooling: `scripts/checks.sh` runs CI's steps locally (`-skip-long`,
    `-only-long`; D539); `scripts/check-decisions.sh` checks the decision
    record and its archives. Records: step 9's Source decisions are
    archived in `docs/archive/decisions/credit-step-9.md`; the backlog
    had a first triage pass. Docs: a sweep of the living pages (D544) and
    a dead-code report, with nothing removed yet (D545).
  - Tests: the p2p tests that failed on the CI runner wait for the right
    peer (D537), and Blue098's linear-time check compares two sizes in
    the same run (D537).
- **Credit series round 82 (D521 to D530):**
  - `poon claim -parent HASH|root|before-claim` builds a rival claim on
    the credit path (a credit entry on the credit's root and a pool entry
    on the parent); it is pushed, passed on and asked for like any
    credit-path item, and selected once heavier; `-pool-wide` keeps the
    older form. `POST /v1/build` without `pool_wide` takes `previous` and
    `txs` for it (S9-28, D522 to D524).
  - `poon work -level batch -target ID` grinds a batch layer on a batch
    version in the node, through `POST /v1/work/leveled` at level
    `batch`; the reply's new `reloading` tells a switch that reloads the
    node (D527, D528).
  - Fixed: the layered search mark is keyed on what this node holds, not
    on the weight a peer states (RED-222, BLUE-101, D521); RED-219 is
    met by D511 and D521 (D525).
  - Docs: a rival claim is built on the credit path; the pool-wide path
    stays for older-style data until a tag sets a floor (D529); where
    each whole-step term is shown (D530).
- **Credit series round 81 fixes (D521, BLUE-101):**
  - A peer can no longer make a node search a pool's whole history every
    10 seconds by stating a new weight each time: a finished search is
    repeated only once this node's own tip or weight changes, or after a
    few minutes (RED-222).
- **Credit series round 81 (D512 to D520):**
  - At the default a node no longer pushes pool-wide notices or the
    plain extensions of a pool-wide history, and no longer runs the two
    pool-wide finders; it still sends its own older-style builds,
    pool-wide rivals and a pool's first entry, with their layers, so a
    rival claim reaches every node. It still takes everything an
    older-style node pushes (S9-04, D512). The whole-step joins check
    that no default node sends a pool-wide type (S9-24, D513).
  - Wire: a node refuses at the hello a peer that leaves out `scope5`,
    `discovery5`, `scope-lists` or `layers-by-arrival` (as below the
    credit-items floor: log `peer below <feature> 1: upgrade`, no bad
    mark, no flag), and no longer takes messages 14 or 19; the feature
    checks the credit-items floor made dead are removed (W-71, D515,
    D516).
  - A rival batch version pushed while a node is still taking the chain
    is kept (up to 64) and taken after it (D517); after a catch-up raises
    a pool's weight the node passes its tip on again, once per raise
    (D518).
  - Docs: the pool-wide path pushes only rival claims at the default;
    superseded marks for D17, D79, D114 and D211 to D216 (D519, D520).
- **Credit series round 80 fixes (D511, BLUE-100):**
  - Two nodes on the same tip with different layers no longer page each
    pool's whole history on every connection. The search for layers
    starts near the tip and goes back only as far as it must, and a
    search that found nothing is not repeated on a reconnect for a while
    (RED-221).
- **Credit series round 80 (D496 to D505, D509, D510):**
  - Wire: a node refuses a peer below credit-items 11 at the hello (log
    `peer below credit-items 11: upgrade`; no bad mark, no flag), and
    sends every release as type 84, never 14 or 19; 14 and 19 are still
    taken (S9-23, D498, D499).
  - Fixed: a rival batch version heavier by batch layers is asked for
    again until it is taken, after a lost push or a stale or refused ask
    (C47, D496, D497); a chase whose pool gains weight keeps asking each
    check (D509); a node back from a restart catches up on the credit
    path at once, not at the next check (D510).
  - `poon build`, `poon work` and grind tip and pending jobs build and
    grind on the credit path by default; the pool-wide form is behind
    `-pool-wide`; no `-target`, or `tip`, is the selected tip at a level;
    `poon sim cluster` and `sandbox` default to `-pool-wide=false`
    (S9-27, D503 to D505).
  - New reads: `poon pools|unspent|tx|pending -credit-path`; `poon tx
    -credit-path` decodes the transaction and finds its credit without
    `-serial`. `poon address` reads by credit by default. Removed: `poon
    layers -entry` (S9-03, D500 to D502).
- **Credit series round 79 (D474 to D483, D487, D488, D495):**
  - Fixed: a rival batch version made heavier only by batch layers now
    wins on every node, not only where the layers were added (S9-26,
    D487, D488).
  - New reads for the GUI, each printing the node's reply as JSON:
    `poon history -credit-path`, `poon layers -level`, `poon settlement`,
    `poon credit chain` and `poon credit batch` (a credit's batch and
    whether it is open or closed) (D478, D479). `poon policy build` reads
    and sets what this node builds (D480).
  - Removed (S9-03, D481): the old JSON names in views, status, layers
    and the watch stream; `series release|batches|add-release` (use
    `poon batch`); `-entry` on `bounty post`. Added `poon batch sign FILE
    -batch K`. Batch rows print the new range names beside the old ones.
  - `poon sim cluster` nodes keep their RPC port over a reload (D476).
  - Tests: the whole-step test on a cluster (S9-24, `S924_ALL` for the
    full matrix, D476, D477); plain `go test ./pkg/p2p` 353 s, was 653 s
    (D474, D475).
  - Docs in the Credit-series words: overview pages, both guides,
    FEATURES and README; format version 2 folded into encoding.md and the
    variable supply pages into docs/batches.md as records (D482, D483).
  - The owner's W-51 answer: the first tag keeps no pre-tag compatibility
    path (D495).
- **Credit series round 78 (D445 to D453):**
  - Fixed: on the default and testnet series, a node that missed pushes
    (a restart, a partition, or a fresh node with the pool-wide path off)
    now catches up the credit path from its peers, and an implied series'
    credit and pool entries and layers survive a restart (S9-25, C46,
    D445, D448). The regular check's sweep asks each pool of each peer at
    most once a round (D446), and layers missing on a held tip are asked
    again (D447). A host stopping no longer races a connect-tips send
    still in flight.
  - Fixed: after the batch versions select another chain, a transaction
    displaced or pending in a pool of the replaced batch version is void,
    not carried back into the pending set (PP 6.2, D451).
  - `poon sim cluster`'s default verdict includes the credit path (D449).
  - Tests and docs: the cross-version witness vectors re-baselined under
    the step 3 tags from a real build, no verdict changed (D450);
    superseded notes in the step 6 decisions archive (D452); every module
    page names its package's types, checked by a test (D453).
- **Credit series round 77 (D435 to D443):**
  - A node following many batches by number answers follow checks from a
    cache, and a batch dropped after a switch shows in `skipped` at once
    (RED-218, BLUE-099, D435).
  - `poon sim cluster` and `poon sim sandbox` build credit entries, pool
    entries and leveled layers (`-pool-wide=false` for the credit path
    alone), and `-stop-limit` bounds a node's stop (S9-06, ORANGE-061 P5,
    D439 to D441).
  - The consensus audit (`docs/consensus-audit.md`) now covers the
    Credit-series rules, with the owner's rulings, the hard-fork
    definition and the conditions still in force (D438).
  - Tests: property tests on the credit path (selection in any order, head
    root order independence, empty pool entry, PP 6.2 sorting), each shown
    to catch a broken copy (D436); the TE 7 and PP 11 worked examples
    (D437); fuzz targets for every Credit-series decoder (D442); a test
    that every id the docs and GUI print is one a build makes (D443).
- **GUI round 17 (D506 to D508):**
  - The GUI's last pool-wide reads move to the credit path: Followed pools,
    Holdings of a credit, Where a payment stands, Search with filters, and
    the History view's pools, pending, credit holders and transactions
    (G9-14).
  - Build an entry, Add a layer and the Work view's `tip` and `pending`
    jobs work on the credit path; a level's Target may be left empty for
    its tip (S9-27).
  - The address screen's balance is poon's own over up to 4,096 credits
    (GUI-044); the e2e suites and parity list cover every screen (G9-15).
- **GUI round 16 (D492 to D494):**
  - The History view reads the credit path: a pool's history of pool
    entries, oldest first, each with its credit entries; a pool entry with
    its head root and the layers on it (no more `layers -entry`); a credit
    with its batch and chain; a transaction with what protects it, from
    `poon settlement`; and an address read by credit (G9-14, in part).
  - The Credits view fills in a credit's number from a History link
    (`#/credits?serial=N`).
- **GUI round 15 (D489 to D491):**
  - The Credits view reads the credit path: a pool's history of pool
    entries with its credit heads, a credit's chain, the layers at a level
    and what protects a payment, with its bar, margin and settled answer
    (G9-06, G9-07).
  - Claim a credit's open or closed line comes from `poon credit batch`
    (G9-08). Node policies shows and sets the building choices (G9-13).
- **GUI round 14 (D484 to D486):**
  - The GUI guide is in the credit-series words, with the Credits view,
    proofs, work at a level and follow by batch (G9-16).
  - The parity check also fails when a reason says "terminal only" for
    something a form does (G9-15). Add a layer to it keeps the series the
    build ran with.
- **GUI round 13 (D471 to D473):**
  - Layers, builds, grind jobs and bounty offers work at a level on the
    credit path: Build a credit entry and Build a pool entry lead to Add
    a layer, which takes a level and a target hash; grind jobs take a
    level and pool id; Post an offer takes a level and target. No form
    sends `-entry` any more (G9-11).
  - What the node follows names the batches left out of the follow
    budget. The building choices wait on a `poon` read and set Source
    adds next (G9-13).
  - A result that fails to draw is reported instead of lost (GB-10).
- **GUI round 12 (D468, D469):**
  - Claim a credit says whether the credit is in an open batch, which
    anyone can claim, or a closed one, whose claims pay only its claim
    address (G9-08). The Credits view's proof checks use the node chosen
    in Settings (GUI-042). Layers and settlement per level wait on
    `poon` reads Source adds next.
- **GUI round 11 (D465, D466):**
  - A new Credits view shows one credit on the credit path: its chain
    replayed, its head and the pool entry that places it, and the
    holdings it leaves, from the credit proof `poon` makes. It also makes
    head proofs and checks any proof, saying what a proof does not check
    (G9-05). The pool view waits on a `poon` read of the pool history.
- **GUI round 10 (D462 to D464):**
  - New series parameters takes the series' strength floors (least
    entry and least layer strength), so it has every field of `series
    new`; a box under a hidden box now hides and sends nothing (G9-10).
  - Follow more and Follow less follow a batch whole, by its number
    (G9-12).
  - Release a batch also holds the saved batch to the previewed batch id,
    takes only a path for it, and shows serials above 2^53 exactly.
- **GUI round 9 (D459, D460):**
  - The Series and keys view's batch forms run `poon batch`: Release a
    batch previews the batch with `batch new`, signs a saved batch file
    only once `batch info` shows it is the batch previewed (credits and
    pools as well as series and batch), and checks the release with
    `batch check`. Check a release, a new Batch or release info form and
    the Node view's Add a release run `batch check`, `info` and `add`
    (G9-09).
  - Batches of a series draws the batch chain as a table and, with
    Versions, the versions of each batch the running node holds: the
    selected one and its rivals with their weights (G9-04).
- **GUI round 8 (D454 to D456):**
  - The GUI reads only the credit-series names `poon` prints, so it no
    longer needs the old names kept beside them (G9-01).
  - Screens say "other histories" and "previous entry" where they said
    branches and parent (G9-03).
  - Watch lists the credit path's event kinds (credit entry, pool entry,
    history switch, batch, batch switch, carried, void) with a tooltip
    for each, and says what each such event is about (G9-02).
- **Credit series round 76 fixes (D435, BLUE-099):**
  - A node following many batches by number answers status, metrics and
    follow checks quickly again (4,096 batches: status over every pool
    8 ms rather than 0.9 s). A batch that stops being followed after a
    batch version switch, or is followed again, now shows in the log and
    in `poon follow`'s skipped without a restart (RED-218).
- **Credit series round 76 (D425 to D434):**
  - A node whose followed batches grew past the follow list's 4,096
    sections (after an issuer's larger rival batch is selected) still
    starts: batches share one budget in the order named, a batch past it
    is skipped and named in the log and `poon follow`'s skipped, and a
    follow list past 4,096 sections is announced in part with a warning
    (RED-217, D427, D428).
  - The simulator runs the credit path: credit load, a switch with carried
    transactions, and a rival batch where every node ends on the heavier
    version (S9-05, D429 to D431).
  - The multi-batch example series (SB 9.1 with SB 9.2's three batches):
    `poon series example -batches` and `-releases`. The test vectors are
    built from it and now include the head tree's leaf, node and empty
    hashes and the witness message, each G26.1 hash named by a test; the
    built-in series pins match a build (S9-08, S9-09, S9-11; D432 to D434).
  - Tests: the slow `pkg/p2p` tests that share nothing run in parallel,
    with a guard test; C43's pushed-tip test node uses a 10 s pace window.
    Plain `go test ./pkg/p2p` takes about 300 s (was past the 10-minute
    default), race 6 to 9 minutes (was about 15) (D425, D426). Docs: the
    race command gives `-timeout 20m` (W-69).
- **Credit series round 74 (D417 to D423):**
  - A node now finds and fetches every pool it follows on its own regular
    check, even one that a peer's connect didn't mention and that nobody
    has pushed since (C44, D417, D418).
  - A node no longer asks its peers about pool-wide histories of a credit
    series where neither it nor the peer holds any. It still checks on
    connect and, at a slower pace, in its regular check, so nothing is cut
    (S8-19's last step, D419).
  - A node following a batch now follows the pools of the batch's selected
    version as soon as it switches, without a restart (D421). Fixed a loop
    that would never end for a batch reaching the last pool id (D422).
  - The 100,000-entry catch-up test runs only in the long-runs check (with
    `C43_BARE` set), so the plain test suite stays under ten minutes.
  - Tests: a pool items log from before D352 loads as pending with its age
    from the start, and a short timed record is left out (W-58); three
    nodes fed by two peers at once with layers end on the same versions,
    tips and weights (D423).
- **Credit series round 73 (D408 to D416):**
  - A node catching up a long pool history no longer stops for good at
    about 4,100 entries: the regular check picks the pool up and fetches
    the rest from the pool root, with or without the pool-wide path (C43,
    D408 to D410). Long fetches go faster: layer requests leave room for
    the history pages, and a pool is no longer fetched twice at once from
    one peer.
  - A payment held on the credit path alone that was taken while no peer
    was connected is now sent to the next peers that connect (D413). When
    the node switches to another chain of batch versions, the watch stream
    tells each pending transaction of the batches moved out as `void`
    before the node reloads (D414).
  - A pool entry selected lets the credit entries it names leave the
    pending set at once, so a node's own builder no longer stalls after 64
    entries of one credit between prunes; on a switch the displaced credit
    entries are kept pending again (D415, D416).
  - Tests: a whole-step test runs every step 8 setting at its floor and
    ceiling across two nodes and a peer with a heavier history (D411,
    D412).
- **Credit series round 72 (D399 to D407):**
  - `poon demo` now runs on the credit path: claims and payments go into
    credit entries and pool entries, and the store reads its payment's
    settlement level as a rival history wins and loses (D399). Help names
    `-credit-path` on `pay` and `address`, every `watch` kind and `proof
    -since`; shell completion fills in `-kind`, `-level` and `-work auto`;
    hints and `poon doctor` point to `poon batch add` (D400).
  - A payment taken on the credit path alone is passed on to peers, who
    take it the same way, and is kept across a restart in
    `creditpending.log` (D404, D405).
  - RPC: `POST /v1/series/release` and `/v1/series/batch-layer` are now
    `POST /v1/batch/release` and `/v1/batch/layer`; `serial`, `parent` and
    `branches` are now `credit_serial_id`, `previous` and
    `inactive_histories` in the RPC replies, the watch stream's
    `credit_entry` and the metrics (`poon_pool_inactive_histories`). `poon
    status` and `poon layers` print the old names beside the new ones for
    now (D406). Tip reads and the watch load measured (O12.2, D407).
  - Tests: a test-only setting turns the pool-wide path off; with it two
    nodes still sync a series end to end and adopt a heavier history
    (D401). Credit-path twins of the pool-wide tests (D402).
- **Credit series round 71 fixes (D398, BLUE-098):**
  - Reading a payment's margin no longer slows down as a payer floods
    the node with rival pool entries holding a double spend: with 16,000
    of them a settlement read takes milliseconds, not seconds, and gives
    the same answer. Dropping those rivals is no slower than before the
    margin came in. The docs say that a reply with no margin means no
    rival spending the payment's own inputs is held, not that the payment
    is safe.
- **Credit series round 71 (D388 to D397):**
  - Wallet commands and `poon pay` now read holdings and payments from
    each credit's chain by default; `-credit-path=false` reads the older
    pool-wide ledger (D389). The node takes a payment of portions only the
    credit path holds and builds it in on that path (D388). `poon address
    ADDRESS -credit-path` shows what an address holds and has pending,
    credit by credit (D390).
  - Credit proofs can start after a credit entry the receiver kept:
    `poon proof credit -since`, checked by `poon proof check -kept FILE`
    or `-wallet FILE` (RED-215, D391). `poon proof credit` warns when a
    proof is over half of what a check reads by default, `poon proof check
    -max-mib N` (64 to 4096) raises that limit, and `GET /v1/credit/chain`
    answers a page (D392).
  - `margin` on `GET /v1/settlement`: the margin against a known rival
    with a conflicting spend (D393, D394).
  - `poon build credit` and `poon build pool` take `-work N` or `-work
    auto` to add a layer at the built item's level, sized to the series'
    layer floor (D395); switching a grind job between levels keeps its
    speed (D396). A test inventory lists each pool-wide test as ported or
    retired, ahead of retiring that path (D397).
- **Credit series round 70 (D377 to D387):**
  - A wallet can keep and hand on a credit proof: the credit's chain, its
    head proof and the pool entries that place it, checked offline with
    `poon proof credit` and `poon proof check`. Proof files carry a format
    number (D377).
  - Wallet files move to format 2 with new key tags; older wallet files
    are refused with what to do (D378). A payment file names each leg's
    credit, and a signature made for one credit is refused on another
    (D379).
  - `poon watch` tells batch releases taken in, and which transactions a
    credit-path history switch carried or voided (D380, D381). The views
    and the watch stream print fields under their credit-series names,
    with the old names kept beside them for now (D382).
  - New reads: a series' batch chain and each batch's versions with their
    weights, a pool's selected history with its heads and rival tips, and
    the layers counted on one target at any level. `poon batch list
    -versions` shows a batch's rival versions from the running node (D383
    to D385).
  - Bounty offers at a level on the credit path: `poon bounty post -target
    HASH -level LEVEL`; `poon bounty work` grinds at the offer's level
    (D386, D387).
- **Credit series round 69 fixes (D376, BLUE-097):**
  - `poon proof check` also checks the pool entry's strength against the
    series' minimum, and always says what it could not check offline:
    the pool entry's place in a history, its weight and whether it is
    selected. A head proof binds the head to that pool entry only.
  - With the view token, a head proof is served only as of the selected
    tip or one of the last pool entries below it (node.json
    `credit.proof_window`, 64 by default). The full token still gets
    one as of any held pool entry. A proof read no longer leaves the
    next reader to pay for moving the head table back.
- **Credit series round 69 (D374, D375):**
  - `poon watch` shows credit entries and pool entries as the node takes
    them in, a pool's history switching, and the batch versions
    switching (`-kind credit-entry`, `pool-entry`, `history-switch`,
    `batch-switch`).
  - `poon proof head -serial N` prints a proof of a credit's head as of a
    pool entry, and `poon proof check FILE` checks one with no node.
- **Credit series round 68 (D372, D373):**
  - Reading how well a payment is protected no longer gets slower the
    older the payment is, and gives the same numbers as before.
  - The node's API has three new reads: how well a payment is protected
    at each level (and whether it meets a threshold you give), and a
    credit's holdings and pending transactions on the credit path. The
    view-only token can read them.
  - `poon pay` and the wallet commands that ask the node take
    `-credit-path`, to read holdings and payments from each credit's own
    chain. `poon claim` refuses, before sending, a claim of a credit in
    a closed batch to anything but the batch's claim address.
- **Credit series round 67 (D369 to D371):**
  - However the node is set to choose between rival credit entries, an
    empty one never wins over one that carries a payment.
  - `poon wallet claim` on a credit of a closed batch claims it to the
    batch's claim address when the wallet holds that key, and says
    clearly when it does not.
  - The node can read how well a payment is protected at each level, and
    only calls it settled once the selected history includes it.
- **Credit series round 66 (D367, D368):**
  - node.json has a `build` section: turn building off, or limit it to
    credit entries or pool entries, to some series, pools or credits,
    and choose how the node picks between two rival credit entries for
    one credit (most payments, most counted weight, or first seen).
    Whatever is chosen, an entry with a payment the node holds always
    wins, and a heavier history from a peer is still taken.
  - `poon build credit -serial N` and `poon build pool -pool K` build
    on the credit path and print the new entry's hash;
    `poon work -level L -target HASH` adds a layer at a level there.
- **Credit series round 65 fixes (D366, BLUE-096):**
  - When the node builds a pool entry, it now picks, for each credit,
    the pending credit entry that includes the most of the payments the
    node itself holds pending. Before, someone holding two parts of a
    credit could win by sending an entry that moved both to themselves,
    keeping other people's payments out. The number of payments, then
    which arrived first, only break ties. Whose entry it is still plays
    no part.
- **Credit series round 65 (D364, D365):**
  - A node can read each credit's balance from its credit entries, by
    credit_id, and follows a switch between two rival spends cleanly.
    Wallet payments already make one transaction per credit; they now
    work against these reads. Commands and the RPC still read the old
    way until a later round.
  - `poon grind start` and `poon grind schedule add` take `-level`
    (`pool-entry`, `credit-entry` or `transaction`) and `-pool-id`, to
    add weight to one credit entry, pool entry or payment. The node
    sends each layer it finds to its peers. node.json jobs gain `level`
    and `pool_id`. An older version reading node.json ignores them, and
    would run such a job as an ordinary one on that hash; its settings
    import refuses a bundle that has them.
- **Credit series round 64 fixes (D363, BLUE-095):**
  - When the node builds a pool entry, it now picks, for each credit, the
    pending credit entry that carries the most payments. Before, it
    picked the first one it saw, so anyone could keep a payment out by
    sending an empty entry first. Whose entry it is still plays no part.
- **Credit series round 64 (D360, D361, D362):**
  - A node can now build credit entries and pool entries from its
    pending payments and send them to peers on the credit path. A peer
    checks them as any other item, and nothing built this way travels
    the old way. There is no command for it yet.
  - `poon series new` turns away the old flags (`-mints`, `-supply`,
    `-variable` and others) and says which flag to use instead.
    `poon series info` now shows `supply_ceiling`, the most units the
    series can ever hold, and `implied_batches`, which batches exist
    without a release.
- **Credit series round 63 fixes (D359, BLUE-094):**
  - A credit's list of pending payments no longer keeps payments that
    are already in the history. Before, it filled up and then refused
    new payments from peers. Payments nobody includes now leave it after
    `credit.pending_age_seconds` (default a day), checked every minute.
    When the history switches back, payments it carries back are listed
    again. A full list now turns a peer's payment away before checking
    its signatures.
- **Credit series round 63 (D356, D357, D358):**
  - A node now also keeps each credit's pending payments checked against
    that credit's own latest entry, ready for building credit entries.
    When a credit entry holding one is selected, or the history
    switches, they are checked again. When a credit's list is full, the
    node's own payment still gets in and a peer's newest one makes room.
    The new setting `credit.pending_tx_per_credit` (default 64, 4 to
    4,096) sets the size. Nothing changes yet in which payments a node
    accepts.
  - New `poon batch` command for an issuer's batches: `new` (the
    unsigned batch), `sign` (its release), `info`, `check`, `list` (the
    chain) and `add` (give it to the node). `poon series release`,
    `batches` and `add-release` still work and name the new
    subcommands. They go once the GUI moves to `poon batch`.
- **Credit series round 61 (D355):**
  - With `batch_sources.no_import` set, a policy or settings import no
    longer brings batch releases either. Each series keeps the releases
    the node already had, and the plan says what was held back.
  - `batch_sources.issuer_sites` entries that are local files are
    handled like registry files: a plain export leaves them out and says
    so, and an import takes them only with `-full` or a `-map-path` that
    points them at this machine. `-map-path` also rewrites `file://`
    locations, and the preview names an issuer file that isn't there.
  - The step 7 settings (`credit.*`, `p2p.top_k`, `p2p.arrival_max`,
    `series_ceiling`, `batch_sources`) are tested through
    `poon policy limits`, its table view, and settings export and import.
- **Credit series round 60 (D354):**
  - With `batch_sources.registry` on, or `batch_sources.issuer_sites`
    set, a node now reads those batch files about once an hour and takes
    the batches it lacks. Each is checked in full exactly as one from a
    peer, then kept and passed on. Batch files are fetched only from
    public addresses, never by a redirect, and a file location must be a
    regular file.
  - A registry whose batch file location this node won't open still
    gives all of its addresses.
- **Credit series round 59 (D353):**
  - An address registry may now point to a separate batch file of issuer
    releases (`"batches": "<location>"`), with today's address format
    unchanged; older nodes still read every address. A registry on the
    web can only point to a web location.
  - A new `batch_sources` section in node.json chooses the outside
    sources of batches besides the network, which is always on:
    `no_import` turns off `poon series add-release`; `registry` and
    `issuer_sites` choose registry and issuer batch files, read once that
    part is built.
- **Credit series round 57 (D351):**
  - Four new settings in node.json's `credit` section, shown by
    `poon policy limits`: how many rival batch versions a node keeps
    (`credit.keep_versions`, at least 2), and how many pending credit
    entries it keeps per pool and per credit, and for how long
    (`credit.max_pending`, `credit.pending_per_credit`,
    `credit.pending_age_seconds`). A pending entry nobody has built on
    for a day is now let go; it is taken again if sent again.
- **Credit series round 56 fixes (D350, BLUE-092):**
  - Following or unfollowing a batch with a very large number of pools
    no longer hangs the node: a batch too big for the follow list is
    refused at once with the reason, and one that grew too big after it
    was followed is skipped at start with a warning and shown in
    `poon follows` as skipped.
- **Credit series round 56 (D349):**
  - A node can follow one batch of a series (`poon follow -batch N`,
    `poon unfollow -batch N`), alongside whole series, pools and
    credits. Following a batch still weighs every rival version of it,
    and later batches, so it never keeps a node on a lighter version.
  - A node walking a pool's history back no longer drops a credit entry
    it is waiting for when the walk's own ask runs out at the same
    moment: it asks for it once the walk ends.
  - Older design decisions (D1 to D346) moved, unchanged, to
    `docs/archive/decisions/up-to-credit-step-6.md`.
- **Credit series round 55 fixes (D348, BLUE-091):**
  - A node sending large entries to many peers no longer keeps copies of
    them in memory: what it keeps to save work is now bounded in size
    and cleared within a second or so.
  - A node catching up a pool's history no longer stops after one page
    when the regular check asked for it and the page's answer came
    before its entries.
- **Credit series round 55 (D347):**
  - A node catching up a pool's history no longer stops paging when the
    items of a page are taken after the page's reply, in any order.
  - A node walking a pool's history now asks for a credit entry the
    walk did not bring once the walk ends, so it never refetches that
    history without end.
  - Step 7 of the Credit-series update (node policy and registries) is
    listed with its tests.
- **Credit series round 53 (D344):**
  - When two versions of a batch compete, a node now checks every pool
    of both with its peers, including pools it does not follow or holds
    nothing of, and fetches any that would make a version heavier. A
    rival heavier only through a pool the node doesn't follow is now
    found and picked.
  - When the disk for large items is nearly full, the item let go first
    is now judged on how fast it has come lately, not on an early burst,
    and an item waiting for room is no longer judged slow for that wait.
- **Credit series round 52 (D342):**
  - A node now checks, each check, how heavy its peers say each pool it
    holds is, and keeps asking a peer that says it holds a heavier
    history until it has that history or the peer goes, waiting longer
    between asks each time. A dropped answer or a peer that sends the
    wrong thing no longer stops the catch-up for good, and a peer that
    lies about its weight costs only these spaced-out asks.
  - When a peer's history is only a little different in weight, the
    node still asks for what the peer has past its own.
  - An entry that would go past the message size limit with its stated
    weight added now goes without it instead.
  - A slow peer's late answer to something a quicker peer already sent
    is no longer passed on to every peer as news, so catching up on a
    long history uploads less.
- **Credit series round 51 fixes (D341, BLUE-088):**
  - A peer the node has not checked can no longer make it do extra work
    for each stated weight it sends: a stated weight is kept only after
    its item is taken, and a full list of stated weights no longer costs
    a full scan on every message.
- **Credit series round 51 (D340):**
  - A pool's history asked for a page at a time no longer skips an
    entry whose contents fill a page: the first entry of a page always
    comes whole, and the asker goes on only from an entry it holds.
  - An ask in a form a node does not know is now answered "not held"
    instead of counting against the asker.
  - An ask for the rest of a history that gets no answer is asked again,
    and finding where two histories part takes far fewer round trips.
  - A node can ask a peer how heavy its history of a pool is and, when
    the peer turns it on (`p2p.top_k`, off by default), for its heaviest
    other histories. It fetches only those heavier than its own and
    still picks only on the weight it works out itself.
  - Peers that support it now say how heavy each entry they send is.
    The figure only helps decide what to ask for next; it is checked for
    obvious contradictions and never counted.
- **Credit series round 50 (D339):**
  - When the disk for items coming in parts is nearly full, the slowest
    item is now let go first, so senders trickling from many networks
    can no longer keep an honest large item out.
  - An item too large for one message is no longer sent to an older node
    that cannot take it, so the connection is no longer dropped.
  - A sender is no longer flagged for an item that came in parts faster
    than its budget; the node just waits.
  - The limits on items coming in parts can be set in node.json
    (`p2p.parts_pushed_mib`, `p2p.parts_memory_mib`,
    `p2p.parts_min_rate_kib`), so a node on a slow link can lower the
    least rate.
  - A node can ask a peer for the rest of a pool's history after the
    point it holds, a page at a time, stepping back to find where the two
    histories part, or from the start for the whole history.
- **Credit series round 49 (D337):**
  - A heavier batch version that a node turned away because its own
    limits were full is no longer lost when the peer's answer comes in
    more than one page. It is still asked for again later.
  - A credit entry or pool entry too large for one network message can
    now be sent in parts between nodes that support it. Older nodes are
    sent it whole, as before. Parts that would not fit in memory go to
    disk, and the node lets the item go, without blaming the sender,
    when the disk is nearly full.
- **Credit series round 48 fixes (D336, BLUE-086):**
  - A peer can no longer dodge the limits on reviewed versions by
    reconnecting under a new node id. The wait after an unanswered proof
    request now applies to the peer's whole network range, and the
    per-peer share is counted per range. A peer turned away by the wait
    is asked again once it ends.
  - A peer that answers first and never sends the proof can no longer
    keep a really heavier version out. The node asks the other peers
    that vouched for it for the proof, and asks every one of them again
    after the review, so the version comes back if it was dropped.
- **Credit series round 48 (D335):**
  - A heavier batch version that a node turned away only because its
    own limits were full is now asked for again later, instead of being
    lost until the peer happens to send it again.
  - Two peers connecting at the same moment can no longer both take the
    last priority slot for a pool.
- **Credit series round 47 fixes (D334, BLUE-085):**
  - A peer that claims dropped versions are heavy and never sends their
    proof can no longer keep most of them held. After its proof request
    goes unanswered, that peer cannot bring the same version back for a
    growing wait, and one peer may hold only an eighth of the versions
    under review. Other peers, and peers that do send the proof, are not
    slowed.
- **Credit series round 47 (D333):**
  - A batch version set aside earlier that comes back while the node is
    tracing a rival chain now also makes the node ask how heavy it is,
    not only when a peer pushes it.
  - A version on trial after being taken back no longer cuts short the
    grace time of versions that arrived just before it, and it is not
    dropped while the layers that would prove its weight are still on
    their way.
- **Credit series round 46 fixes (D332, BLUE-084):**
  - A peer that claims dropped batch versions are heavy can no longer
    undo a prune. A version taken back on such a claim is not passed on
    to other peers until the node's own weight bears it out, and it is
    dropped again if that weight never comes. A version that really is
    heavier is still taken back.
- **Credit series round 46 (D331):**
  - When a peer sends a batch version this node set aside, the node now
    asks that peer how heavy its versions of that batch are, so the
    round 45 fix runs in a live node and not only in a test.
- **Credit series round 45 (D330):**
  - A batch version a node set aside earlier is taken back in when a
    peer says it has become heavier, and the node fetches what makes it
    heavy. Nodes can no longer stay stuck on a lighter version because
    they had pruned the heavier one.
- **Credit series round 44 (D329):**
  - A node told which batch a pool is in now also learns the pool's
    place in it, so it can use that pool at once, even in a very large
    batch.
  - When a node asks for every version of a batch, up-to-date peers say
    how heavy each one is, and it fetches the heaviest first. What it
    selects is still decided only by what it checks itself.
- **Credit series round 43 (D327, D328):**
  - A node that follows only a batch fills its peer slots from peers of
    that batch and gets new batches from them; no series-level peers are
    needed.
  - Batches now travel between up-to-date nodes as their own message
    type (84). Older nodes still get the release types as before.
- **Credit series round 42 (D325):**
  - Following or naming a batch of millions of pools is now cheap: only
    the pools actually kept are worked out.
  - A node that is behind no longer drops a peer that follows only a
    batch it has not seen yet. It keeps the peer, asks it for that
    batch, and lists it for the batch's pools once the batch arrives.
  - A node following a few large batches sends its scope list in its
    hello even when their pools are more than the list's limit.
  - A peer that joins while chains are already being pushed to it is no
    longer sent tips that start the same catch-up again.
- **Credit series round 41 fixes (D324, BLUE-082):**
  - A peer list naming whole batches can no longer keep the node busy
    for most of a minute. The pools those batches stand for now count
    against the same bound as everything else in the reply, and the
    peer book adds scopes in linear time.
- **Credit series round 40 fixes (D321, BLUE-081):**
  - A peer can no longer make the node use gigabytes of memory with one
    crafted discovery reply. A reply may list no more peers than were
    asked for, and none at all when a new connection is checked. The
    scopes kept from one reply are bounded too.
  - New node.json setting `p2p.discovery_sections` (default 65,536,
    4,096 to 1,048,576).
- **Credit series round 41 (D322, D323):**
  - A node can follow one batch of a series (`follow` with `batches`).
    Peers see it as following that batch's pools, and it names the
    batch as one scope in its hello and in discovery replies.
  - The smallest `p2p.discovery_sections` is now 8,192, so one peer's
    full five-field list always fits.
- **Credit series round 40 (D318 to D320):**
  - A node that joins late now catches up each pool's history from one
    peer: on connect it is sent every pool's newest entry and fetches
    what comes before it, the credit entries and the layers.
  - Peers that both list the new `discovery5` feature send the scopes
    in follow, ping and peer list replies in the five-field form. Other
    peers are served as before.
- **Credit series round 39 fixes (D317, BLUE-080):**
  - A newly connected peer gets passed-on entries right away again. An
    entry now waits only while its own batch is still queued to that
    peer, not behind every release sent on connect, which took minutes
    on a long chain.
- **Credit series round 39 (D314 to D316):**
  - A node's hello can list the scopes it follows in the five-field
    form (feature `scope-lists`). A peer that lists only some batches or
    pools is sent only those pools' entries and layers; every follower
    of the series still gets its releases. Other peers are served as
    before.
  - Bounties can name a target with a level, such as a credit entry
    (offer kind 2). Posting, taking and claiming work; paying comes with
    the payments step.
  - A batch now goes out to peers before its pools' items.
  - Batch and layers asks are held to half the chase's pace to a peer.
- **Credit series round 38 (D313):**
  - Batch and layers asks to one peer are paced (new node.json setting
    `p2p.asks_per_minute`, default 300, 1 to 6,000) and share the
    chase's request window, so a large fetch never puts an honest peer
    over its request budget. A paced ask waits; it is never dropped.
- **Credit series round 37 (D312):**
  - A node asks a peer for the layers on a target (types 82 and 83,
    `credit-items` version 6) when an entry it fetched makes that
    target held again, and takes every page of them. A peer answers in
    the order it counted its layers.
  - Only the first reply to a batch or layers ask goes uncharged.
- **Credit series round 35 notes (D311):**
  - A batch ask of a kind a node doesn't know now gets an empty answer
    instead of counting against the asker, so later versions can add
    kinds.
- **Credit series round 34 fixes (D310):**
  - Batch-ask paging stops when a page brings nothing the node keeps,
    so a peer repeating an unusable version can't keep it asking.
    Replies to the node's own asks are no longer charged to the peer
    that sends them.
  - A batch ask on a long chain no longer copies the whole chain.
- **Credit series step 6 (D309):**
  - Nodes at `credit-items` version 5 answer asks for a batch by
    number, the newest batch, or every version of a batch number, eight
    at a time, and page through the rest.
- **Credit series step 6 (D307, D308):**
  - Nodes that both list the new `scope5` feature send each release in
    the five-field scope of its batch. Other peers get exactly the
    bytes they got before.
  - An item kept waiting on a batch the node lacked is now taken in and
    passed on as soon as any peer delivers the batch. Before, it waited
    until its own sender sent it again.
- **Credit series round 31 fixes and step 6 (D305, D306):**
  - A batch pushed by one peer while the node was taking the same batch
    as another peer's answer is now passed on, not lost.
  - The five-field scope section (with the batch) has its wire form. No
    message uses it yet.
- **Credit series step 6 (D304):**
  - On a growing series whose batches follow from the one before, a node
    sent an item of a batch it has not seen asks the sender for the
    batch, takes the answer without passing it on, and then takes the
    item. Before, the item was dropped.
- **Credit series step 6 (D303):**
  - A new batch pushed just before its first items now spreads with
    them. Before, the node could take the batch as an answer to its own
    question and not pass it on.
- **Credit series step 6 and store (D301, D302):**
  - A log compaction no longer closes the file while a sync of it runs.
    That could fail the sync and stop the node's log after an ordinary
    compaction.
  - `poon tracking ADDR` shows the items a peer sent by kind (standard
    template and up), and each invalid-item flag names the kind of item.
- **Credit series round 28 fixes (D300, BLUE-079):**
  - Checking whether an entry already waits for a missing one is now a
    quick lookup, so a peer resending the same entry over and over can
    no longer keep the node busy.
- **Credit series round 27 fixes (D298, BLUE-078):**
  - Entries the node takes in again later are now tried one peer at a
    time, in turn, rather than oldest first. A peer that keeps the queue
    full of costly entries can no longer hold back another peer's entry
    for minutes; it gets in within about a second.
- **Credit series round 26 fixes (D297, BLUE-077):**
  - Entries the node takes in again for free after their sender's
    budget ran out now share one budget of state rolling a second, for
    all peers together. A peer flipping between two long branches of its
    own credit can no longer keep the node busy; its entries are still
    all taken, only more slowly.
  - New node.json setting `p2p.chase_steps_per_second` (default
    200,000, 1 to 10,000,000).
  - A long competing history is no longer held back by many small ones:
    an entry whose roll is too big for what is left of a second gets the
    next second to itself.
  - Entries kept for the chase are taken in as they come, at its pace:
    a competing history of 1,000 pool entries now takes about a second,
    not a minute and a half.
- **Credit series step 6k (D296):**
  - A credit or pool entry that would cost its sender more state
    rolling than its budget allows is no longer dropped. The node keeps
    it and takes it in shortly after, at no cost to the sender, so a
    heavier rival far from the node's own tip always gets in, however
    small the sender's budget.
  - Two new node.json settings: `p2p.chase_items_mib` (default 16, 1 to
    256) bounds what is kept, and `p2p.chase_items_per_second` (default
    1024, 1 to 100,000) sets how fast it is taken in.
  - A weak or malformed credit entry is now refused before it is
    charged a roll.
- **Credit series round 25 fixes (D295):**
  - The timer that hands held-back entry asks on to other peers now
    follows each chain of linked asks once a tick, not once for every
    ask held back on it. One peer keeping a deep walk going while
    others held asks back on it could cost a node over a core.
  - A walk held up by the node's own room for waiting items is no
    longer handed to another peer, which then met the same limit and
    fetched the chain again. With three peers and little room, a chain
    of 1,000 now costs 2.1 MB, not 5-6 MB.
- **Credit series step 6j (D294):**
  - When the peer a node is catching up from slows down or stops, the
    node now asks another peer within about an eighth of a second of
    giving up on it, not on the next one-second tick. With three peers
    and a chain of 1,000, a frozen peer now costs 2.3 s, not 2.9 s.
  - A healthy catch-up is no longer handed to a second peer partway
    through a long answer, so the chain is fetched once (0.80 MB, not
    0.92 MB, with three peers).
- **Credit series round 24 fixes (D293):**
  - A peer asked first for a missing entry now keeps other peers from
    being asked for it beyond 4 s only while it sends that entry and
    keeps answering what the node asks of it below. Before, answering
    anything else kept them waiting for up to 30 s, so one peer could
    slow a catch-up to minutes.
  - When a peer's answer needs an older entry, that same peer is asked
    for it straight away, even if another peer was asked first.
- **Credit series step 6i (D292):**
  - A node behind on a chain that several of its peers hold now fetches
    it from one of them, not from all at once. With three peers holding
    a chain of 1,000 entries it fetches about 0.8 MB, the same as from
    one peer, against 2.4 to 2.7 MB before, and just as fast.
  - If that peer leaves or stops answering, the next peer is asked
    within a few seconds (at most 30 s if it answers other things but
    not this).
- **Credit series round 23 fixes (D291):**
  - While a long catch-up is held up by a node's own wait limits, the
    node no longer charges a peer for anything at all. Only items
    waiting on that catch-up's own asks go uncharged; items on other
    asks the peer left unanswered are charged as usual. A peer could
    otherwise bring the held-up state about itself and send items for
    free.
  - A node far behind on a chain with little room for waiting entries
    keeps asking again for the parts it had to drop, however many times
    that takes. A cap of four tries, proposed in this round, stopped a
    chain of 1,000 from ever being taken with 8 to 32 KiB of room, so
    it was dropped before release.
- **Credit series step 6h (D290):**
  - A node far behind on a chain no longer stalls once the room it keeps
    for waiting entries is full. It makes room by dropping the answers
    it kept higher up the chain, takes the lowest part first, then asks
    for the dropped answers again, lowest first. A chain of 300 is taken
    with 64 KiB of room, or even 8 KiB, where before it never was. The
    walk is not charged to the peer.
  - An entry taken as part of an answer to the node's own ask is still
    not passed on. It is now passed on once another peer pushes it, as
    releases already were (D285, D287), so an entry a peer tags as an
    answer still reaches the network.
- **Credit series round 22 fixes (D289):**
  - What a node cannot send a slow peer at once now waits in one queue
    for that peer, at most 4 MiB, sent in order by one sender. Before,
    each answer that did not fit held its own goroutine and copy, so a
    peer that read slowly could grow the node's memory by about 600 MiB
    a minute.
  - An entry sent as part of an answer to the node's ask is taken
    uncharged only while it follows the chain asked for. Another entry
    naming the ask is charged as a push.
- **Credit series step 6g (D288):**
  - A node that asks a peer for a pool or credit entry now gets the
    entries before it in the same answer, oldest first, up to 64 and
    1 MiB. A node far behind on a chain catches up in a few round trips
    rather than one per entry: a 120-entry chain reached the fourth node
    in a line in 0.7 s, against 25 s before.
  - Nodes list the `credit-items` feature at version 4 for it. A peer at
    an earlier version still gets the single entry it asked for.
- **Credit series round 21 fixes (D287):**
  - A release of the running chain that a node took as an answer to its
    own ask, and so did not pass on, is now passed on when another peer
    pushes it, as rivals already were (D285). This holds whether the
    push comes after the release is taken or while it waits for the
    batch before it. Before, a peer could mark the series' next batch
    as an answer and the node kept it to itself.
- **Credit series step 6f (D286):**
  - A release on the node's own chain that a peer sends in answer to
    the node's ask is no longer rewarded or passed on, as the design's
    forwarding rules say. A release the peer pushes on its own is still
    passed on.
  - A node that receives a release checks the asks it has open with
    that peer by the release's pools, which costs a few lookups rather
    than one search per open ask.
- **Credit series round 20 fixes (D285):**
  - A rival release a node took as an answer to its own ask, and so did
    not pass on, is now passed on when another peer pushes it within
    two minutes. Before, a peer could mark any rival it pushed as an
    answer, and the node kept it to itself even after honest peers
    pushed it.
- **Credit series step 6e (D284):**
  - A rival version a peer pushes while this node is waiting on an
    answer from it is now passed on to the node's other peers. Before,
    every release from that peer in the window was taken as an answer
    and kept back.
  - Releases sent in answer to a batch ask now go as their own message
    type (19), so the asker can tell them from pushes. Nodes list the
    `credit-items` feature at version 3 for it; a peer at version 2
    still gets plain releases.
- **Credit series round 19 fixes (D283):**
  - A peer that disconnects while one of its pool items is still being
    handled no longer leaves that item's bytes counted against the
    node's waiting budget. Before, a peer could fill the budget with
    timed disconnects, so no peer's waiting items were kept until a
    restart.
- **Credit series round 18 fixes (D281):**
  - Pool items a node keeps while it waits for a peer to answer an ask
    are now bounded by their size, 4 MiB per peer and 64 MiB in all by
    default, not only by their number. Past that an item is dropped,
    and the peer sends it again.
  - Asks a peer never answers, and the items waiting on them, now go
    after two minutes even when the peer sends nothing more. So do the
    releases kept while walking a version back.
  - Items waiting on an ask are dropped with the ask, and given back
    when the peer disconnects.
- **Credit series round 17 fixes (D279):**
  - A peer asking for credit or pool entries by hash no longer makes
    the node look through every pool it has touched. Each batch version
    keeps an index from hash to pool, so an answer costs the same
    however wide the series is.
  - A pool item the node does not take (one that waits on an ask, is
    over budget or is invalid), a layer on something not held, or a
    read of a pool no longer leaves an empty pool behind.
- **Credit series step 6d (D282):**
  - Entries and releases a node asked a peer for are no longer passed
    on to its other peers, as the design's forwarding rules say.
  - A peer is not charged for items of a rival version the node stopped
    walking back because of its own memory limits.
  - New node.json settings `p2p.wait_mib` (default 4) and
    `p2p.wait_total_mib` (default 64) bound the pool items kept while
    they wait on an ask.
- **Credit series step 6c (D280):**
  - A node told about a rival version that forks further back than one
    answer reaches asks the peer for the batches before it, one answer
    at a time, until it reaches a batch it holds, and then takes the
    whole version. The peer is not charged while it keeps answering.
  - The settle time before a node switches chains is now a node.json
    setting, `switch_settle_seconds` (1 to 600 seconds, default 10).
  - A node answers one ask with at most 1 MiB of releases.
- **Credit series step 6b (D278):**
  - A node that is pushed a pool item it cannot take yet asks the peer
    that sent it for what it waits on: the batch holding its pool, or
    the credit and pool entries it builds on (new message 18, the
    `credit-items` feature at version 2). The peer answers with those
    releases and entries.
  - A peer is charged for such an item only when it was asked for the
    same thing more than 30 seconds ago and it is still not here. A
    peer that pushes the items of a batch the node does not hold yet is
    asked for the batch and charged nothing.
  - Entries a node asked for are taken and passed on, but not counted
    as news the peer brought.
  - A node logs, at most once a minute, how many messages its inbox
    dropped because it was full.
- **Credit series round 16 fixes (D277):**
  - A running node no longer switches chains, and reloads, the moment
    its batch versions select another chain. It waits a settle time
    (10 seconds) and then runs whichever chain is selected. A selection
    pushed back and forth by small layers inside that time costs no
    reload, and a node reloads at most once per settle time.
  - Pool stores set aside when a batch is moved out again no longer
    replace the copy set aside before. Each goes into its own folder
    under that batch's `void` folder.
  - A switch the node cannot write (for example, a full disk) is no
    longer blamed on the peer whose item led to it. The node tries the
    switch again on the next item, instead of refusing that series'
    switches and releases until a restart.
- **Credit series round 15 fixes (D275):**
  - A batch version's pool item log no longer keeps credit entries and
    pool entries the version has let go. Each time the version's pools
    are pruned (after a rival prune, when the pending set has turned
    away too many credit entries, and after a start) the log is written
    again with only what the pools still hold. Sending the same entries
    again after a prune no longer grows the log without bound, and a
    start brings back only what was held.
  - A log of a batch version the node no longer holds is removed on
    start.
- **Credit series round 14 fixes (D273):**
  - A node no longer switches chains on pool weight it holds only in
    memory. The switch needs a reload, and the reload would have
    weighed the chains without that weight, switched straight back and
    set the node's own pools aside, again every time the same items
    were sent. The node now switches only when its batch layers select
    the same chain; pool weight still stops a lighter chain from being
    run.
  - Rival batch versions are kept and passed on as those off the chain
    the node runs, even when the versions select one of them.
  - The pools of the running chain past the first 1,024 of a batch are
    now worked out in the background, so their pool entries and layers
    are weighed instead of dropped, and they no longer ask peers for a
    batch the node already runs.
- **Credit series round 13 fixes (D271):**
  - Setting aside the pools of batch versions a switch moved out now
    works over the pool files on disk, not every pool number a batch
    could hold, so a start no longer takes hours after a switch away
    from a very wide batch.
  - The list of batches to set aside in `versions.json` is checked
    against the batch versions the node holds: an entry naming a batch
    of the running chain, or one the node does not hold, sets nothing
    aside, and the pools set aside are the held release's own.
- **Credit series round 12 fixes (D268):**
  - A node no longer prunes its rival batch versions on every rival that
    arrives, only once 64 have been taken since the last prune, and it
    remembers the rivals a prune dropped. A rival sent again after being
    dropped is not taken, rewarded, passed on or written again, so a
    peer that sends rivals round and round gets each counted as new only
    once.
- **Credit series round 11 fixes (D264):**
  - A batch release with a huge pool count no longer makes the node work
    out every pool id while it holds its lock. At most 1,024 are worked
    out at once, the rest as they are fetched, and the batch's pools are
    asked for in one paged ask.
  - Each batch version is built from its parent's (ORANGE-067), so a
    release costs one signature check however long the chain.
  - An item naming an unknown pool id is checked for its own work first,
    so a weak one is refused, and a pool id is asked about once, not
    once per item.
- **Credit series round 10 fixes (D261):**
  - An item is treated as another batch version's only when its pool id
    is none of this version's pools. A credit entry naming another of
    this version's pool ids is invalid (`ErrOwnPoolID`), and a pool entry
    naming one is taken in by that pool rather than sent back as another
    history.
  - A credit or pool entry below the minimum strength is invalid
    whatever pool id it names, so a zero-work item with a made-up pool id
    is no longer free to send.
- **Credit series round 9 fixes (D258):**
  - Choosing among batch versions no longer re-adds every rival chain
    after each pool change. The selected chain keeps running sums, a
    gain on it looks at nothing, and a gain on a rival looks only at the
    versions built on that rival. Only a loss on the selected chain looks
    at every held chain.
  - `Prune` spares versions held since the last `Prune`, so a version's
    pools can be reported before it is judged lighter, and `Loose` counts
    versions held off the selected chain for the caller's prune trigger.
    Neither refuses or drops a heavier version.
- **Credit series round 8 fixes (D255):**
  - A pool entry or credit entry with too little work, another pool's
    id, too many credit entries or one twice is refused on its own,
    instead of making the node ask the network for what it names.
  - Rival credit entries on one credit's head can no longer fill the
    pending set: each credit and each previous entry has a share, an
    entry that pays takes an empty one's place, and a long run of held
    entries that are not pending asks for a prune.
- **Credit series round 7 fixes (D252):**
  - A credit's chain of entries says how much state work a rival far
    back costs before it is checked, so it can be charged to whoever
    sends it, and lets go of rival entries nothing names; a dropped entry
    is fetched again if a heavier history names it.
- **Credit series round 6 fixes (D249):**
  - Choosing among a pool's histories no longer walks each one back to
    the pool root: weights are kept per branch, so a layer costs the same
    at any height and with many rivals held, and the cost of checking a
    rival deep in the past can be charged to whoever sends it.
- **Credit series round 5 fixes (D246):**
  - The weight tally can forget a target the node no longer holds, which
    frees its layers, so memory follows what is held rather than every
    layer ever taken. A pool entry's own weight is read in one step.
- **Credit series round 4 fixes (D242):**
  - Routing a transaction by its pool id no longer works out pool ids
    under the engine's lock, and the ids of recent far batches of an
    implied chain are kept, so transactions over many pools of a long
    chain no longer cost a walk of thousands of hashes each while every
    other pool waits.
- **Credit series round 3 fixes (D239):**
  - A pool's head table is built with an error, not a crash, when it
    cannot be held (a `pool_size` past 2^40 credits or `int`), and holds
    heads and inner nodes only, about 64 bytes a credit instead of 96.
  - A node follows only series whose `pool_size` is at most
    `pool_ceiling` (1,024 to 2^30, default 1,048,576); a larger one is
    "not followed here", never invalid, and `poon policy limits -set
    pool_ceiling=N` follows it.
  - A payment request file now has a kind and a format. One from before
    the address change (D238), with neither, is refused with "ask for a
    new request", and a request with no policy is refused, so a payer
    never pays an old address no key can spend.
  - Fuzz targets for the credit entry and pool entry decoders.
- **Credit series round 2 fixes (D236):**
  - A release of the next batch built on another version of the batch
    before it is no longer an offence at a node that holds the other
    version, so nodes that took rival versions of a batch no longer time
    out and block each other.
  - A node that joins a series whose batches each name their fields
    takes the whole chain over one connection: releases past its next
    batch are held (at most `p2p.held_releases`, 64 to 1,048,576,
    default 4096) and taken in order, and the sender pages them at 10 a
    second within the peer's budget instead of overflowing its send
    queue.
  - Taking a release checks it against the series the node runs and
    writes node.json once per run of releases, instead of checking every
    earlier release again; 1,000 batches no longer take minutes.
  - A `max_witness_size` above 2^31 − 1 is kept as a limit instead of
    being read as no limit.
- **Credit series round 1 fixes (D234):**
  - A follow entry in node.json with a key this release does not know,
    such as `mints` from before the renames, is refused with a message
    naming the entry and the key, instead of loading as a follow of the
    whole series that the next save would make permanent.
  - A key the renames retired (`mints`, `mints_released`, `mint`,
    `entry_hash_credit`) is named as an old name with its new one in
    series errors, bundle imports, node start warnings and `poon
    doctor`, instead of a message that blames a later release. Other
    unknown keys now say "from another version".
- **Round 51:** `poon sim sandbox` keeps real test nodes running on this
  computer, paying and building, until Ctrl-C, and prints how to join
  them with a node of your own (D232). `poon sim cluster`'s flags are
  now checked in the docs and completed in the shell, as other commands'
  are. After Orange measured it (ORANGE-056): `-nice` lowers every
  thread on Linux, `-rate` defaults to 100000, `join` names three peers,
  peer ports come from below the ephemeral range so 64-node starts no
  longer clash, and a weight request's reply buffer is 4 messages, not
  1,024, which cuts a node's CPU and memory.
- **Round 50:**
  - The default series and the testnet allow threshold addresses only;
    hashlock is removed (owner, D228). Their ids changed: the default
    series is `8c2862e3…c236` and the testnet `962a5a56…f87e`.
  - `poon policy export -network` prints only which network a node
    policy is on (D229).
  - `poon address -holdings N` prints a page of holdings, and every
    address reply has `holdings_count` (D230).
  - The toolchain moves to Go 1.27.4 for GO-2026-6859, a net/http server
    crash that govulncheck reports on the local interface's server.
- **Lag after churn (D227, ORANGE-055):** each round, the weight check
  asks about the pools that hold work, plus 64 idle pools in rotation,
  under its own flag; a chase whose branch is lighter but whose stated
  weight is higher tops up the layers on shared entries; a held learned
  pace probes again after 2 windows of answers.
- **Round 49 fixes (D226):**
  - A newly verified peer is sent only the pending transactions this
    node took while it had no peer to forward them to, and each only
    once, so reconnecting peers that already hold them no longer count
    repeats and flag each other, and a stranger who says hello gets
    nothing.
  - A sender whose chase ends on a tie and shows no more layers on the
    shared entries is counted as having led nowhere, still with no
    backoff.
  - An interrupt (Ctrl-C, SIGTERM) stops every `poon sim` scenario, even
    at floors it cannot reach, with the partial result marked
    `"interrupted": true` and exit 1; `-threshold auto` that would pass
    2^64 credits is refused.
- **Round 49, ORANGE-054 (D225):**
  - A chase that switched a node to a heavier ledger no longer counts
    against the sender's chase budget, and the weight check falls back
    to backup peers, then candidates, when no peer has priority.
  - A chase that only ties a shared entry tops up its layers instead of
    backing the sender off.
  - `poon chases` reads a non-empty queue.
  - A newly verified peer is sent this node's pending transactions.
  - Simulator: `sent`/`refused` count payments only (claims are
    `claims`/`claims_refused`); `ties` reported; the partition's
    `heavier_side` is decided after the heal and its rebuild works until
    a layer; a rejoining node does not reconnect to a node still down;
    `-threshold auto` on a floor series is 60 s of the builders' work.
- **Round 48 fixes (D224):**
  - `poon sim cluster` always runs on a copy of the series marked as a
    test series, so its claims to test keys and its entries are never
    valid on a real series. `-dir` refuses a folder that holds node
    policies, and no cluster node is left current there.
  - An interrupt (Ctrl-C) stops the cluster: the nodes stop, the partial
    result is written with `"interrupted": true`, the command exits 1,
    and its temporary folder (named on standard error) is removed.
  - A cluster whose pools never moved past their roots, or a `poon sim
    load` or `churn` run that settled nothing, is `"vacuous": true` and
    exits 1. The cluster waits for its ring to link before claiming,
    keeps building while a taken claim is not yet held, and counts a
    taken claim that never lands as a conservation failure.
  - `init -force` never overwrites a backup: it writes `node.json.bak`,
    then `node.json.bak.1` and up, owner-only, and never through a
    symlink.
- **Simulator on real series (D223):** `poon sim load -series` (every scenario; default:
  the built-in default series; also `testnet`, `testnet-quick`,
  `example` or a file), `-pools`, and lowered floors on a copy marked as
  a test series; a `churn` scenario; `poon sim cluster`, a real-time
  stress test of real nodes over real sockets with kills, restarts and
  junk peers. `poon sim` results now carry the series used.
- **Test series (D221):** a series can carry a test mark, which is part
  of its id (`H("PoON-series" ∥ "test" ∥ params)`), so a test series can
  never be a real one; real ids are unchanged. The testnet series is now
  the default series' rules with the mark (new id); `poon init -testnet
  -quick` adds the quick testnet series (the earlier low floors and
  every key algorithm); `poon series new -testnet` makes your own test
  series; `build -work auto`, and a `-work` too small for the series'
  layer floor is refused before the entry is built.
- **Round 47 fixes (D222):**
  - With the test node's policy current, a plain `poon init -force` is
    refused, as it would replace the real node's `default` policy; give
    `-policy default -force` for that. A plain `init` there says it wrote
    `default` instead.
  - Every `init -force` keeps the settings it replaces in
    `node.json.bak` and names what they held; `-testnet -force` refuses
    a policy that accepts issuers.
  - `-testnet` takes only test series (`-series` files made with
    `series new -testnet`, no `-example`), and checks the policy named
    `testnet` like any other before replacing it.
- **Round 46 fixes (D220):** `poon init -testnet` leaves another node's
  current policy current (a plain `poon node` still starts the real
  node) and says how to run the test node; `-testnet -force` never
  replaces a policy that follows another series or does not load.
- **Testnet (D219):** a built-in testnet series (worthless coins, low
  floors, every key algorithm and policy type) for trying `poon` and for
  the alpha releases; the built-in default series is kept for the real
  network. `poon init -testnet` writes a `testnet` node policy on ports
  7734 and 7735. Test and real nodes keep each other as no contact, as
  they follow no series in common. `builtin` is `testnet` for it.
- **Key options by position (D217):** every `-alg` that picks a key's
  algorithm takes its id in the series' key options (the algorithms the
  series allows, in alphabetical order, from 0) or its name; no `-alg` is
  option 0; `-alg list` and `-alg info ID` show the options and make no
  key; an id or name the series does not allow is refused before any key
  is made. Algorithm numbers are no longer shown or taken (`poon crypto`,
  `series new -algs`); `poon series info` lists `key_options`.
- **Entry weights, open points (D215):** a sender that falls short of
  the weight it stated for an entry is not punished and not backed off;
  its figure for that entry stops raising the entry's place in the order.
  The defaults of D213 stay.
- **Round 44 fixes (D216):** stated entry weights from replies, like
  those on pushes, are kept as hints only for entries the node holds and
  only when they state more than the node holds there; one peer has
  stats on at most a quarter of the hints table.
- **Round 43 fixes (D214):** a stat on a forwarded entry or layer is kept
  as a hint only for an entry the node holds, from a peer that lists
  `entry-weights`, and not at all on a node with `p2p.no_entry_weights`,
  so pushes for made-up entries cannot fill the hints table.
- **Entry weights everywhere (D213):** every reply that names entries,
  and every forwarded entry or layer, carries the sender's stated entry
  weight and layer count to peers that list `entry-weights`; the chase
  checks them and keeps them as hints. `p2p.gap_order` (`score`, the
  default, or `gap`) ranks gaps by size times the points of the peers that
  state them. On a split, provisional layers are asked for heaviest entry
  first. Entries with few layers are asked about together, so many small
  gaps take a few requests, and after 64 targeted requests the chase walks.
- **Round 42 fixes (D212):**
  - The targeted top-up of D211 cannot be kept paging: a layers by
    arrival page shorter than an honest sender sends, or one that repeats
    a nonce, ends the chase with that sender, and 8 pages in a row with
    nothing new hand the entry to the walk.
  - `poon layers` copies only the entry's nonces under the engine lock
    and keeps just the strongest `limit` layers as it goes, so a small
    limit costs little on an entry with many layers.
- **Layers view (D210):** `poon layers -entry HASH` lists the layers a
  node holds on an entry, strongest first, with each one's nonce, hash,
  strength and credit (`GET /v1/layers`).
- **Entry weights and arrival order (D211):** when a peer holds the same
  entries with more layers, the chase now asks only about the entries
  that peer says carry more weight, and only for the layers that reached
  it last, instead of every layer from the tip back.
  - Hash chain replies carry the sender's stated weight and layer count
    for each entry, to peers that list `entry-weights`. They are hints:
    nothing counts them, and two cheap checks end the chase with a sender
    whose figures contradict themselves.
  - Each entry keeps its layers in the order they arrived, across
    restarts (snapshot version 2). A new request, layers by arrival
    (types 28 and 54, feature `layers-by-arrival`), asks for the newest
    layers of an entry, or a count before or after one of them.
  - `p2p.no_entry_weights` turns the targeted top-up off;
    `p2p.arrival_max` (16 to 65536, 4096) caps one layers by arrival
    reply. If the hints run out before the stated weight is reached, the
    chase walks back through every layer as before.
- **Round 41 fixes (D209):**
  - After a GPU driver error, layers are searched on every CPU core, a
    stop is quick, the GPU is tried again a minute later, and the error
    is logged and shown in `poon grind devices`.
  - `POON_OPENCL_ALL` also takes `true`, `yes` and `on`; on Windows the
    OpenCL library is loaded from System32 only.
  - A reload keeps the node id, so a held offer, a lease and a claim
    made across a reload still match.
- **Round 41 (D208):**
  - GPUs grind: a GPU with an OpenCL driver (NVIDIA, AMD, Intel) searches
    layers of SHA-256 and SHA-512/256 series, in every release build with
    nothing more to install than the GPU's driver; `auto` picks it for
    layers, and entries stay on the CPU.
  - `poon doctor` names the devices that grind apart from those found
    with no grinder; a device with no grinder for a hash says so, not "no
    such device"; `poon grind bench -device gpu:N` measures the hashes the
    GPU grinds.
- **Round 40 (D204):**
  - The tool is now `poon` (proof of ownership network, or node), and the
    GUI `poon-gui`: the data folder is `~/.poon`, environment variables
    start `POON_` (`POON_HOME`, `POON_PASSPHRASE`, `POON_SEED`, ...),
    shared files' kinds start `poon-`, metrics start `poon_`, and the RPC
    hello label is `poon-rpc-hello` (D205). The name is kept in `pkg/brand`.
  - The protocol's labels start `PoON-` (D206, approved by the owner): every
    id, address and wallet key differs from earlier builds, and the
    default series id is `45772e75…f4c5`.
  - Builds from before D206 share no ids or files with this one: set up
    fresh (a new data folder and wallet).
  - `poon bounty list -ask` says how many peers it asked, with a note
    when none could be; a grinder's held offer reads filled once the
    payer accepted every layer it asks for; `poon policy limits` says
    what 0 means for each limit.
  - The bounty memo's offer id is frozen at 16 bytes; a later release
    may write more of it, never less.
- **Round 39 fixes (D203):**
  - `poon bounty pay` sends a dropped earlier payment of the claim again
    instead of making a new one, so a later `poon wallet resend` cannot
    pay the grinder twice.
  - The bounty payment memo names the offer by 16 bytes of its id (32
    hex characters), not 4, so two offers never share a memo by chance.
- **Round 39 (D202):**
  - A grinder states the strongest offer it works (`bounty.max_strength`,
    `-max-strength` on `poon bounty list -ask` and `work`); every bounty
    list request and lease carries it, and a payer lists and leases only
    offers at or under it.
  - `poon bounty list` and `poon status` carry notes when posting cannot
    work yet; `-done N` always returns `done`, empty or not; the
    market-off error says `=on`; amount limits and the on-off switches
    accept 0.
  - The `bounty ` memo start and the wallet's leg state names are frozen;
    a leg state a later release adds counts as sent, never as unpaid.
- **Round 38 fixes (D201):**
  - `poon bounty pay` looks in the wallet first: a payment it sent that
    the node did not record is recorded, never paid twice. A failed save
    of a payment is not kept in memory either.
  - A start reads the bounty done file from where `bounties.json` left
    it only when the line there is the one it named; a done file cut
    short by a stop is reported, and the next record starts a new line.
- **Round 38 (D200):**
  - The bounty done file's layout and the 1,024-byte offer size are
    frozen for this release; a later done file format is refused
    clearly.
  - A start reads only the new end of the done file; offers that
    finished while the node was stopped, or by the clock, move there.
  - A filled offer stays filled after its time runs out; `poon status
    -counts` shows `bounty`; the on-off bounty limits are marked as
    switches.
  - Wallet files are checked once on open and save, with the same bytes.
- **Round 37 (D198):**
  - The bounty market is turned on and tuned with `poon policy limits
    -set bounty.post=1` and the other `bounty.*` limits; `poon status`
    says whether it is on.
  - Offers show their state and closing time, and acks name their
    outcome. Offers that are done move from `bounties.json` to
    `bounties-done.jsonl`.
  - An offer's id is the hash of its bytes as received, so nodes of
    later releases agree on it; `bounties.json` keeps fields a later
    release adds and says when it is from one.
  - A claimed layer that meets the series' floor is kept whatever the
    market answers; only a layer under the floor counts against a peer.
  - Lease saves are batched, and reading wallet and payment files keeps
    unknown fields at about the old cost.
- **Round 36 fixes (D197):**
  - `poon bounty work` grinds from a random nonce, so two grinders find
    different layers and an offer for several layers can be filled.
  - A bounty claim needs a lease, and a layer the payer already holds is
    answered `known` and is not owed.
  - Leases are limited per network address as well as per node id.
  - An offer received again keeps its first sender as payer; only the
    payer answers a take or claim.
  - The market's acks and peer records are bounded, and `bounties.json`
    is checked at start.
- **Round 36 (D195, D196):**
  - **Bounty market (phase 1):** a node can pay peers to grind layers
    on its entries, with no consensus change: `poon bounty post`, `list
    -ask`, `work`, `pay` and `cancel`. One grinder per lease, more
    leases as a grinder hands layers in, the payout address fixed at the
    lease, payment by an ordinary wallet payment. Off unless node.json's
    `bounty` section turns it on.
  - Payment files say `"kind": "poon-payment"` and `"format": 1`, and a
    file from a later release is refused with a clear message; payment
    and wallet files keep fields a later release adds.
- **Round 35 fixes (D194):**
  - `poon sign` shows the series, the hash and each input it spends,
    refuses a file whose series is not its transactions', checks each
    signature before writing it, and reads a variable-supply payment
    with no node (payment files now say `"variable": true`).
  - A raw key whose public half does not match its private key is
    refused.
  - Errors about a key or seed file never print its path or contents.
  - `poon wallet pay` on a watch-only wallet, or for a payment needing
    other signatures, refuses before recording anything when no `-out`
    is given; `poon wallet passwd` refuses a watch-only wallet before
    asking for a passphrase.
  - `poon ledger import` no longer copies entries to a temporary file:
    a file whose entries come first is read twice (a pipe is refused),
    and the dry run checks header keys that come after the entries.
- **Round 35 (D192, D193):**
  - **Cold keys:** `poon keygen -raw` takes a key made by another tool;
    `poon wallet create -watch-only` makes a wallet with no private key
    that follows keys kept elsewhere and prepares payments; `poon sign`
    signs a payment on any machine, with no node; `poon wallet pay
    -change` names the change address.
  - The built-in series is called the built-in default series:
    `poon init -default-series` (was `-reserve`) and `"builtin":
    "default"`.
  - Ping and pong extensions may hold 64 KiB in all; this and the 3 MiB
    hello limit are frozen with wire version 1.
  - `poon ledger import` drops header fields a later release adds.
  - The RPC client refuses an empty token.
  - Release signing steps in docs/releasing.md.
- **Round 34 fixes (D191):**
  - A connection that has not said hello can no longer make the node set
    aside 16 MiB: the hello is read under 3 MiB, frames are read as their
    bytes arrive, and connections still saying hello count against
    `max_inbound`.
  - The message queues are bounded in bytes (32 MiB each) as well as in
    messages.
  - An import call that passes its 8 MiB bound is refused while it is
    read, not after.
  - `poon ledger import` refuses a file with unknown, repeated or
    over-long header keys, and no longer holds entries that come before
    the header.
- **Round 34 (D190):**
  - **Moved defaults again:** the local command port is now
    `127.0.0.1:7732` and the peer port `:7733` (were 7336 and 7337).
  - A ledger file's kind is now `poon-ledger`.
  - Hello extensions may hold up to 64 KiB each and a hello may list up
    to 255 features, so post-quantum keys fit in a later release; these
    limits are frozen with wire version 1 from the first tag.
  - A bad release, features or extensions list ends the connection
    without counting against the peer.
- **Round 33 fixes (D189):**
  - `poon ledger export` fails, rather than ending short, when the node
    switches to a shorter ledger partway, and the file always ends where
    its header says.
  - `poon ledger import` reads the file as it streams (ORANGE-043). When
    it stops partway, from an error or a stop, it prints what the
    batches sent before were kept and whether the node switched.
    `-dry-run` checks a file against itself without a node. One import
    call to the node holds at most one batch.
  - A node that meets a build from before the Round 33 wire change logs
    that the other build must be upgraded. Such builds still cannot
    connect.
- **Round 33 (D186 to D188):**
  - **Moved defaults:** the local command port is now `127.0.0.1:7336`
    and the peer port `:7337` (were 8645 and 8646). `poon init` writes
    both into a new node.json, so an existing node keeps its ports.
  - **Wire change (not compatible with earlier builds, none released):**
    the hello carries the sender's release and the features it supports,
    and hello, ping and pong end with a list of extension fields a later
    release can add. `poon peers` shows each peer's release and features,
    and `p2p.announce_version: "none"` hides the release. Frozen as wire
    version 1 from the first tag.
  - `poon ledger export` writes a stretch of a pool's ledger as raw
    entries anyone can check, and `poon ledger import` hands them to a
    node, which checks every one in full.
  - `poon version` says `0.1.0-alpha.1-dev`; pre-release tags are marked
    as pre-releases.
  - Status lists only the first few unused snapshot names in
    `snapshots_unused`; read `snapshots_unused_count` for the whole
    number.
  - A save by this release, after a newer one, loses unknown settings
    inside list entries (a series, a follow, a grind job) and those over
    the 256 settings, 64 KiB or 64 levels limits; the start warning and
    `poon doctor` name them.
- **Round 32 fixes (D185):**
  - A node.json key that spells a setting in another letter case is now
    that setting, and is saved under its own name. A setting the owner
    turned off no longer comes back.
  - Settings kept for a newer release are written on one line and
    limited to 256, each 64 KiB and 64 levels deep. A crafted file can no
    longer grow node.json to hundreds of MiB.
  - Status reads node.json again only when it changes.
  - An import keeps the kept settings, and the start warning names the
    first ten.
  - Building thousands of variable series no longer copies the whole set
    each time (GUI ORANGE-024). Orange's one-pass save (ORANGE-042) and
    Green's doctor checks for unknown settings and the release
    (GREEN-057) are carried.
- **Round 32 (D184):**
  - `poon status` names the node's release (`release.version` and
    `commit`), so a front end can tell when it talks to another version.
  - After an upgrade, status lists the first 8 snapshots not used and
    their count, not one line per pool; the start log names each.
  - Going back a release no longer loses settings a newer one wrote in
    node.json: they are kept on every save, and the node warns at start.
- **Round 31 fixes (D183):**
  - A router's address is confirmed only when the node's own listener
    receives the dial-back's random token, so an echo or a copied hello
    no longer passes.
  - A mapping request that fails leaves nothing at the router: UPnP asks
    for the address before mapping, and an unusable or unanswered request
    is removed. A PCP lifetime of 0 is no mapping.
  - Renewal comes at half the asked lease when the router states a longer
    lifetime, a lifetime of 30 s or less is refused, and a stop no longer
    waits on a silent dial-back. Green's port-map status (#234) is
    carried.
- **Round 31 (D182):**
  - **Port mapping, opt in.** `p2p.port_map` (`poon init -port-map`) asks
    the router to forward the peer port, by PCP, NAT-PMP or UPnP. The
    router's address is offered to peers only after the node dials it and
    reaches itself. The lease is renewed and removed at a clean stop. It
    is off by default because peers then learn the network's public
    address. `poon status` shows `port_map`, and `poon doctor` has a
    `port-map` check.
  - Snapshots of large pools are taken every tenth of the log rather than
    every `snapshot_every` records, and gathering one walks the ledger
    once rather than twice (ORANGE-040).
- **Round 30 fixes (D181):**
  - Each release's snapshots are its own: the build a snapshot names now
    includes the release version and commit, so an upgrade replays once.
  - A start checks that a snapshot restores the pool it was written from,
    and replays the log if not. `-reverify` says when it compared nothing
    because a snapshot was behind its log.
  - A temporary snapshot file left by a crash is removed at start.
- **Round 30 (D178 to D180):**
  - **Fast starts from pool snapshots.** A node saves each pool's
    skeleton, tip state, pending transactions and the place of every
    entry record in its log beside the log, at a clean stop, after each
    compaction and every `snapshot_every` records (default 50,000). A
    start restores it and replays only what came after, so it no longer
    re-checks the whole history. A snapshot that is torn, damaged, from
    another pool or build, or no longer fits its log is not used, and the
    log is replayed whole as before. `poon node -reverify` replays
    everything and reports whether the snapshot matched; `no_snapshots`
    turns them off.
  - A body that fails to read back, or a node that stopped after an
    internal error, removes the snapshots, so the next start checks the
    logs and cuts a damaged one.
  - `poon status` and `poon doctor` report the snapshots' age and the most
    records a start would replay; `poon status -counts` rows name the
    built-in reserve series (`builtin`).
  - `poon policy import -json` and `poon settings import -json` leave out
    `digest` when nothing would change.
- **Round 29 fixes (D177):**
  - A failed read of a cold entry while checking a pushed entry, a chase
    page or a build on a chosen parent now stops the node cleanly; it used
    to leave the engine locked, so the node hung and could not shut down.
  - A revert's cost counts the older entries it reads back, so a
    transaction with many inputs is charged for them.
  - `poon status -counts` prints one row of totals per followed series.
- **Round 29 (D174 to D176):**
  - **Items and undo on disk too.** Entries of the selected ledger more
    than `recent_window` (default 10,000) below the tip keep only their
    skeleton in memory; a deep switch or view reads their transactions
    back and recomputes their undo, so it is slower, never refused.
  - Ledger replies to peers read entry bodies after the engine lock is
    released.
  - A panic while a pool is being changed now stops the node, which
    rebuilds from its stores on the next start.
  - `poon policy import -replace` honours the node's `series_ceiling` and
    keeps each series once.
- **Round 28 fixes (D173):**
  - An entry body that cannot be read back from a damaged log no longer
    crashes the node when a peer asks for it: it is not held for that
    peer. A panic while handling a peer's message closes that peer only.
  - `GET /payment` says `unreadable`, and ledger and address pages count
    `unreadable` entries, instead of answering as if complete; rivals are
    found from memory and are always complete. `poon doctor` warns
    (`bodies`).
  - `entry_cache_mib` counts bodies as they really take, with a 256 MiB
    default (ORANGE-038).
- **Round 28 (D172):**
  - **Entry bodies on disk.** A node keeps every held entry's skeleton in
    memory and reads entry bodies back from its pool logs when it needs
    them, through one cache bounded by node policy `entry_cache_mib`
    (default 512 MiB, applied in place). Start-up reads the logs one
    window at a time, and compaction copies records from the old file,
    so neither holds the whole history. What a node decides is
    unchanged. `poon status` shows `bodies` and `file_limit`.
  - A node warns at start, and `poon doctor` checks (`open-files`), when
    the open file limit is below the followed pools plus 256.
- **Round 27 (D170):**
  - **Per-series witness size limits.** The network-wide caps (4,096-byte
    keys, 8,192-byte signatures, 64 KiB params and data) are gone: a
    series' witness ceiling, its algorithms' exact sizes and its types'
    bounds decide. Series with a ceiling at or below 64 KiB decide as
    before; looser series now take, for example, 16-of-16 ML-DSA-87. A
    pinned cross-version test, with verdicts from a build of the code
    before the change, shows nothing valid became invalid.
  - A new key algorithm, `slh-dsa-sha2-256s` (FIPS 205, number 11).
  - The default reserve series: `poon init` with no series follows it, and
    tools name it `"builtin": "reserve"` on its full id. Its id is pinned
    (`45772e75…f4c5`).
  - `poon series new` writes a 128 KiB ceiling by default and, like
    `poon init -series`, refuses a series with no ceiling or one above
    4 MiB without `-any-ceiling`. Node policy `series_ceiling` lets a node
    decline such a series on import.
  - An address whose largest witness would not fit its series is refused
    where it is made; `poon crypto -max-witness N` shows each algorithm's
    largest k.
  - `poon policy limits` says for each limit whether a running node
    applies it in place (`in_place`).
  - `poon series release` and `poon series parts` on a part far out can be
    cancelled (a GUI job's Cancel, or Ctrl-C).
- **Round 26 (D168):**
  - `poon policy limits -set` applies the peer book's limits, the
    tracker's retention and `seen_size` in place, with no reload
    (`in_place` in the reply); the other limits still reload.
  - `poon work` with no `-tries` or `-for` tries 2^(floor + 2) nonces for
    a series whose layer floor needs more than the old 2^16, and the
    node's cap on one work call grows with the floor (2^(floor + 4), at
    most 2^40); `poon build -work` gets the same cap.
  - A new key algorithm, `slh-dsa-sha2-128s` (FIPS 205, number 10), for
    series that allow it.
  - The tracker trims records with the same age in address order, so the
    same records and bounds always trim alike.
- **Round 25 tooling (D166):** `poon policy limits -set` during a reload
  waits for the node instead of failing with EOF; `poon series info`
  shows a variable series' supply type, part size and cap and reads
  signed files, and `-h` prints its usage; `poon peers -counts` leaves
  out the empty book list; `poon series parts -o table`;
  `poon series release -check -` reads standard input.
- **Round 24 fixes (D162, D164):**
  - `poon peers import -apply -if-digest` works against a running node
    again.
  - `poon peers -counts` gives the book's size without its records.
  - `poon claim` and `poon build` refuse an empty `-parent`.
  - **Restart after upgrading.** `rpc.Dial` sends the token only after
    `GET /v1/hello` proves the node (D162). A node that was started
    before this upgrade has no `/hello`, so restart it.
