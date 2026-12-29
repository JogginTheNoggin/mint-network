# GREEN-069: the testnet as a new user

| Field | Value |
| --- | --- |
| Status | proposed (prototyped) |
| Based on | `main` @ `8c675bf` |
| Area | `pkg/cli` (`poon init` after `-testnet`, `pay`'s mint hint, keygen's `alg_note`, doctor's series line), docs (the testnet guide page, modules/poon) |
| Effort | small |
| Consensus | none. The series, ids, ports and what a node accepts are unchanged. Only which node policy a plain `poon init` writes, and some messages, change |
| Decided by | Grey; nothing for Black or White (neither runs this round) |

## Summary

BASE.md asked Green to try the testnet as a new user from the guide page
(docs/guide/headless/4-how-to-use-the-testnet.md): set up, claim, pay,
and switch between a test node and a real node.

Green started from an empty data folder and did each step, using only
what the guide and the commands' own messages said. Setting up worked at
once: `poon init -testnet`, then `poon node`, on ports 7734 and 7735.
Claiming and paying took about a second each at the testnet's floors.
Four things stopped or misled a new user:

1. **A real node could not be set up after a test node.** The guide says
   test and real nodes can run side by side. But after
   `poon init -testnet`, a plain `poon init` refused with
   "policies/testnet/node.json exists; use -force to replace its
   settings". Init writes the current policy, which is now `testnet`.
   Following that hint, `poon init -force` would have replaced the test
   node's settings with the default series.
2. **On the testnet, a key from `poon keygen` could not claim.**
   - A new key takes the series' key option 0, the first algorithm in
     alphabetical order (D217). On the testnet that is
     `ecdsa-p256-sha256`, not `ed25519`.
   - A seed given without `-alg` is read only as Ed25519 (RED-132).
   - So `poon keygen -out k` then `poon claim -seed-file k -serial 5`
     failed with "give -alg with the algorithm the key was made with".
     Nothing the user had seen said which algorithm that was until they
     scrolled back to keygen's `alg`. The guide gave no claim or pay
     steps at all.
3. **`poon pay` with no `-serial` gave a puzzling error.** The usage shows
   `-serial N`, but the flag defaults to 0, so a pay with it left out
   said "the key holds 0 units of mint 0 at the selected tip, fewer than
   1000". It did not say that no mint was named, or that the key holds
   mint 5.
4. **Test and real nodes look alike.** With both set up, nothing in
   `poon status` or `poon doctor` said which network a policy was for,
   only series ids.

The guide also did not say how a test node finds other test nodes: a
new node has no peers and no registry.

## The change

- **`poon init` with no `-testnet`, `-policy` or `-dir`, while the
  current policy is `testnet`, writes the `default` policy.** It makes
  that policy current, as init always does. So `poon init -testnet` then
  `poon init` gives a test node and a real node side by side, and
  `-force` with no `-policy` never touches the test node's settings. A
  current policy with any other name behaves as before.
- **Keygen adds `alg_note` for a key that is not Ed25519.** This applies
  only when there is a seed or key file. It says "give -alg
  ecdsa-p256-sha256 whenever you use this seed (poon claim, poon pay,
  poon sign, poon keygen -seed-file)...". D217's default and RED-132's
  refusal are unchanged; only the advice is new.
- **When the key holds too little, `poon pay` names the other mints it
  holds.** For example, "(no -serial was given, so mint 0); it holds
  mint 5 (100000000000000 units): pay with -serial 5". It shows at most
  five mints, then points to `poon address`. The lookup is one address
  query, made only when the pay already failed.
- **Doctor's series line names a built-in series.** It reads "1
  accepted, the built-in testnet series (its coins are worth nothing)"
  or "1 accepted, the built-in default series".
- **The guide page:**
  - how to set up a real node beside a test node;
  - which network `poon doctor` says each one is for;
  - where `-policy` goes;
  - how to reach other test nodes (`-peer HOST:7735`, `poon peer add`),
    and that a lone node can still claim and pay;
  - a new "Claim and pay test coins" section with the exact commands,
    run start to finish on a fresh node, and the two things that trip
    users (`-alg` and `-serial`).
- **modules/poon.md:** `poon init` lists `-testnet`, which it lacked
  since D219. The init, pay, keygen and doctor rows say the above.

## How it was tested

These tests in `pkg/cli` fail on main:

- `TestInitAfterTestnet`. A plain init after `-testnet` writes the
  `default` policy with the default series, and the test node keeps the
  testnet series. `init -force` with `testnet` current leaves it alone.
  Doctor names each network. On main, plain init refuses because
  testnet/node.json exists.
- `TestTestnetClaimAndPayHints`. On a testnet node, keygen gives
  `ecdsa-p256-sha256` with `alg_note`. A claim with `-alg` is built and
  worked. A pay with no `-serial` names mint 0 and "pay with -serial 5",
  then pays with it. An `ed25519` key gets no note. On main there is no
  `alg_note`.

Green also ran the guide's claim and pay steps on a fresh testnet node:
the payee's balance reached 1000. A test node and a real node ran from
one data folder at the same time.

The usual checks passed: gofmt, go vet, staticcheck,
`go test -race ./...`, and GUI parity.

## Not done (ideas for later)

- **A testnet registry or seed peers.** A new test node is alone until
  someone names a peer. When the website's peer registry exists, a
  testnet list in it, read by `init -testnet` by default, would let a
  new user meet others. That needs the registry's address, so it is for
  Grey.
- **`build -work N` can fall short of the layer floor.** On the testnet,
  `poon build -serial 5 -work 65536` built the entry, then failed to add
  a layer ("layer below the minimum layer strength") about a third of
  the time, because 2^16 tries is near the 16-bit floor. `poon work`
  defaults to 2^(floor+2) tries. The guide now uses `poon work`, but
  `build -work` could warn when N is below 2^(floor+2).
- **Which network `poon status` is on.** Status shows only series ids.
  Doctor now names the network. Status could add the built-in name too,
  as `poon series followed` already does in its `builtin` column.
