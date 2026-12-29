# How to use the testnet

## Summary

The testnet is a network for trying `poon` with coins that are worth
nothing. It runs the same software as the real network and, by
default, the same rules: the testnet series is the built-in default
series' rules marked as a test series. The mark is part of the series
id, so the testnet's id can never equal a real series' id and nothing
you do there touches real coins. Alpha releases run on it. The real
network follows the built-in default series.

## 1. Set up a test node

```sh
poon init -testnet
poon node
```

`-testnet` writes a node policy named `testnet` (so a real node's policy
is left alone) that follows only the testnet series, with its own ports:
`127.0.0.1:7734` for local commands and `7735` for peers. The real
network uses 7732 and 7733, so a test node and a real node can run on
one machine at the same time.

On a fresh machine `poon init -testnet` makes the new policy the
current one, so later commands talk to the test node. Where another
node's policy is current already (a real node), it stays current, so a
plain `poon node` still starts the real node, and `init` says so: run
the test node with `poon node -policy testnet`. `-testnet` never
replaces a real node's policy, even with `-force` and `-policy`, and it
follows only test series (`poon series new -testnet`). With the test
node's policy current, a plain `poon init -force` is refused, as it
would replace the real node's: give `-policy default -force` for that.
Every `init -force` keeps the settings it replaces in `node.json.bak`
beside the new file (then `node.json.bak.1` and up: a backup is never
overwritten) and says what they held. Switch
with `poon policy use default` and back with
`poon policy use testnet`, or give `-policy testnet` on a command (after
the command's name: `poon status -policy testnet`).

To set up a real node beside it, run plain `poon init`: it writes the
`default` policy and makes it current, and leaves the test node's alone.
`poon doctor` says which one a policy is for: its `series` line names
"the built-in testnet series" or "the built-in default series".

For fast experiments, add `-quick`: `poon init -testnet -quick` also
follows the quick testnet series, a test series with low floors (12 and
16 bits, so a laptop claims and pays in seconds), every policy type and
every key algorithm. With two series followed, give `-series` on
commands: `-series testnet-quick` or `-series testnet` (a built-in
series' name), or the first 8 or more digits of any series' id, as
`poon series followed -o table` prints it. A command that needs one and
has none says which names it takes.

A new node knows no other node. To reach other test nodes, name one
with `-peer HOST:7735` (or a registry with `-registry URL`) when you run
`poon init -testnet`, or add one later with `poon peer add HOST:7735`.
On your own you can still claim, build and pay: your node's history is
the whole testnet until it meets a peer.

## 2. Claim and pay test coins

```sh
poon keygen -out test.key            # note "alg" and "series_addresses"
poon claim -seed-file test.key -serial 5
poon build -serial 5                 # a credit entry with the claim, and a pool entry
poon work -serial 5 -target ENTRY    # ENTRY is the pool entry's "hash" build printed
poon address ADDRESS                 # the address in series_addresses
poon pay -seed-file test.key -serial 5 -to OTHER -amount 1000
poon build -serial 5                 # a credit entry with the payment, and a pool entry
poon work -serial 5 -target ENTRY2   # ENTRY2 is that build's pool entry "hash"
```

The testnet series has the real network's floors (20-bit entries,
24-bit layers), so `build` and `work` take as long as they would on the
real network: minutes on a laptop's processor, less on a GPU
(`-device gpu:0`). `poon build -work auto` adds a layer right after the
entry with enough tries for about a 98% chance at the floor; a smaller
`-work` than one layer at the floor is likely to find is refused before
the entry is built. On the quick testnet series each step takes a
second or so. With `-quick`, add `-series testnet-quick` to each of
these commands to use the quick series (and `-alg`, below). Two things
trip new users:

- **`-alg`.** A new key takes the series' first key algorithm in
  alphabetical order (`poon keygen -alg list`). On the testnet that is
  `ed25519`, as on the real network, so a seed needs no `-alg`. On the
  quick testnet series it is `ecdsa-p256-sha256`, and a seed makes a
  different key under each algorithm, so `claim`, `pay` and `sign` ask
  for `-alg` with the one the key was made with; keygen's `alg_note`
  says which. A wallet (`poon wallet create`) remembers its algorithm,
  so its commands need no `-alg`.
- **`-serial`.** A payment spends from one credit. Give `-serial` with the
  credit you claimed; with none, `pay` uses credit 0 and says which credits the
  key holds.

## 3. What is different

| | Testnet | Quick testnet (`-quick`) | Real network |
| --- | --- | --- | --- |
| Series | the built-in testnet series | the quick testnet series | the built-in default series |
| Rules | the default series' | low floors, everything allowed | the default series' |
| Coins | worth nothing | worth nothing | real |
| Ports | 7734 (local), 7735 (peers) | same as the testnet | 7732 (local), 7733 (peers) |
| Entry and layer floors | 20 and 24 bits | 12 and 16 bits | 20 and 24 bits |
| Key algorithms | five | all eleven | five |
| Policy types | threshold | threshold, hashlock and k-of-policies | threshold |

All three have 32,768 credits of 10^14 units, pools of 32, SHA-512/256 and
a 128 KiB witness ceiling. The testnet's rules are the real network's,
so what works there works on the real network.

## 4. Try your own series

The testnet can carry any test series, not only the built-in ones. Make
one with `poon series new -testnet`: flags you give change a rule, and
the rest take the quick testnet series' values.

```sh
poon series new -testnet -pool-size 16 -min-pools 64 -max-pools 64 -algs ml-dsa-44,ed25519 > my.json
poon series info my.json              # its id, "test": true, pools, key options
poon init -testnet -series my.json -policy mytest -listen 127.0.0.1:7740 -p2p :7741
poon node -policy mytest
```

`-series` adds your series beside the testnet series (the built-in
testnet series is always followed with `-testnet`), and `init` prints
your series' id. Give it on commands with `-series` and its first 8
digits, for example `poon keygen -policy mytest -series b4a68c45 -out
my.key`; with `-policy mytest` the commands talk to that node. Others join it by following the same file:
send them `my.json`, and they run the same `init` line. A test series'
id is made with the test mark, so it can never be a real series, and
its coins are only worth what the people following it agree they are:
nothing, on the testnet.

Without `-testnet`, `poon series new` makes a series without the test
mark, meant for real use (`poon series new -h` lists every rule).

## 5. Test and real nodes stay apart

A node keeps a peer as a contact only for the series both follow. A
test node and a real node follow none in common, so neither uses the
other: a real node that dials a test node closes the connection once it
learns what the test node follows. Every address a registry or a peer
offers is checked the same way, so one registry can list both networks.
A real node may still accept a few inbound connections that follow
nothing it does (as it does for wallets), up to its limit for those
(`unlisted_conns` in its node policy, 8 by default): a crowd of test
nodes can hold those few, but a real peer still gets in, and nothing is
served to them. A node that serves no wallets can lower the limit.

## 6. Starting over

If the testnet ever needs a clean slate, a release ships a new testnet
series with a new id. Nodes on the old one simply stop seeing traffic;
nothing of value is lost. Run `poon init -testnet -force` after updating
to follow the new one (the node's data folder is kept). It writes the
testnet's default settings: give `-quick`, `-peer`, `-registry` and
extra `-series` again, or copy them from `node.json.bak`.

## 7. Practice against a sandbox

`poon sim sandbox` runs a small test network on your own computer and
keeps it running until you press Ctrl-C. Its nodes pay each other, build
and add layers, so there is always traffic. Your own node can join them,
and you can claim, pay and grind beside them.

```sh
poon keygen -out me.key                   # note your address for the series
poon sim sandbox -pay-to ADDRESS          # leave it running
```

When its nodes are up, the sandbox prints JSON with what you need:

- `series_file` is the series the sandbox runs on;
- `nodes` lists each node's peer address;
- `unclaimed` lists the credits left for you to claim;
- `join` is the command that sets up your node;
- `run` is the command that starts it.

In another terminal, run the `join` command with your own folder in
place of `YOUR_FOLDER`, then the `run` command. Your node catches up with
the sandbox's history and gets every new entry as the sandbox nodes build
it. Your node follows the testnet series too, so give the sandbox
series' id (`series.id` in the JSON, or its first 8 hex digits) as
`-series` on commands:

```sh
poon address -root DIR -policy testnet -series ID ADDRESS
poon claim -root DIR -policy testnet -series ID -seed-file me.key -serial N
```

With `-pay-to ADDRESS`, one sandbox payment in every `-pay-to-every`
pays part of a holding to your address, so coins arrive on their own.

- **What the sandbox nodes do.**
  - `-nodes N` sets how many there are (6 by default).
  - `-builders K` sets how many of them build (half by default).
  - `-pay-every` sets how often they pay each other.
  - `-kill-every` and `-down` stop and restart a node now and then.
  - `-junk` adds strangers sending garbage to the nodes.
  - Every sandbox node is an ordinary, honest node. No node is
    preferred: the heavier history wins, as anywhere else.
- **Your computer's share.**
  - The sandbox runs in one process at a lower scheduling priority
    (`-nice`, 10 by default), so your node and the GUI come first when
    the processor is busy.
  - `-rate` caps how many hashes a second each sandbox builder may use
    (100000 by default; 0 lifts the cap).
- **The series.**
  - It is a test copy of the default series, with the floors lowered to
    12 and 16 bits so building is quick.
  - Give `-min-entry-strength ""` and `-min-layer-strength ""` for the
    real floors, or `-series` for another series.
  - Nothing made in the sandbox is valid on a real series.

The sandbox's folder is temporary and removed when it stops, unless you
give `-dir`. Your own node's folder is yours to keep or delete.
