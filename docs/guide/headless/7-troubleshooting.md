# Troubleshooting and FAQ

## Summary

Start with `poon doctor -o table`: it checks the setup and says what to
fix on each line. This page explains each of its lines, the common error
messages and what to do about them, and answers frequent questions. For
a bug report, include `poon version -v` and the `poon doctor -json`
output.

## Contents

- [What each doctor line means](#what-each-doctor-line-means)
- [Error messages](#error-messages)
- [Money and payments](#money-and-payments)
- [Grinding and GPUs](#grinding-and-gpus)
- [Peers and the network](#peers-and-the-network)
- [FAQ](#faq)
- [Reporting a problem](#reporting-a-problem)

## What each doctor line means

| Line | What it checks | If it is not ok |
| --- | --- | --- |
| `policy` | `node.json` reads and is valid | the detail names the bad setting; fix it and `poon reload` |
| `files` | only your user can read the data folder and tokens | the `FIX` column gives the `chmod` to run |
| `series` | the series it knows are accepted | a series above `series_ceiling` or from an issuer not accepted |
| `open-files` | the open file limit fits the batch versions the node holds | raise it: `ulimit -n 65536`, or `LimitNOFILE=` in a service |
| `old-pools` | the data folder still has a `pools/` folder from an older build, which the node no longer reads | remove that folder to free the space (the `FIX` column names it) |
| `grind` | which devices grind, and the jobs in the policy | a device listed "found but no grinder" has a note saying why: `poon grind devices` |
| `rpc` | the node answers commands | start the node (`poon node`) |
| `release` | the node and this `poon` are the same release | restart the node with the new binary |
| `p2p` | the node has a way to reach peers | add a peer or registry ([peers](4-how-to-manage-peers.md#give-the-node-somewhere-to-start)) |
| `port-map` | the router mapping, when `port_map` is on | see [inbound peers](5-how-to-accept-inbound-peers.md#did-it-work) |

A `warn` is advice; a `fail` needs fixing.

## Error messages

**`rpc: is the node running?`** The command needs the node and could not
reach it. Start `poon node` in another terminal. If it is running, check
that both use the same node policy and data folder (`-policy`, `-root`,
`POON_HOME`).

**`data directory in use by another node`** A node is already running on
this node policy. Use that one, or stop it first. Two nodes need two node
policies ([several nodes](5-how-to-run-several-nodes.md)).

**`pool N has no selected entry; name one with -entry`** The pool has no
selected entry yet, so `poon work` has no tip to add to. A new entry
has no weight until a layer lands on it: run `poon work -target HASH`
with the pool entry hash `poon build` printed.

**`-work must be at most N for this series`** `-work` on `build` takes a
number of tries and has a ceiling. Build first, then `poon work -target
HASH -for 2m`.

**`-work N is too few for this series`** Layers below the series' layer
floor are ignored, so `build` refuses a `-work` too small to find one
before it builds the entry. Give `-work auto` (enough for about a 98%
chance at the floor) or a larger number.

**`address already in use` when starting** Another program (or another
node) uses port 7733 or 7732. Stop it, or choose other ports with
`poon init -force -listen 127.0.0.1:7742 -p2p :7743` (keeps the data;
rewrites the other settings) or by editing `rpc.listen` and `p2p.listen`
in `node.json`.

**A node from an earlier build refuses to start.** Builds from before
the rename to `poon` used other file kinds and series ids. Nothing was
released under the old name, so there is no migration: run `poon init`
in a new data folder and make a new wallet.

**`view-only: poon X changes things`** `POON_VIEW_ONLY` is set (or
`-view-only`). Unset it to make changes.

## Money and payments

**My balance is 0 or too low.** See
[Why is my balance 0?](3-how-to-check-your-balance.md#why-is-my-balance-0):
usually the wallet does not watch the credit, or the payment is still
pending.

**My payment is stuck as pending.** Nobody has built an entry with it yet.
Build one yourself:
[Get it into the history](3-how-to-send.md#get-it-into-the-history).

**My payment went from selected back to pending or void.** A heavier
history replaced the one holding it. `pending` means it is still valid and
will be built in again. `void` means another transaction spending the
same money won. Look at it with `poon tx TID`.

**A leg is `dropped`.** Run `poon wallet resend`.

**I forgot my passphrase.** Restore from the seed into a new wallet file
with a new passphrase: `poon wallet create -restore - -wallet new.json`.
Without the seed or the passphrase the wallet cannot be opened.

## Grinding and GPUs

**My GPU is not listed, or listed with a note.** The note says why:
- "no OpenCL library": install your GPU vendor's driver (it includes
  OpenCL). On Debian or Ubuntu also try `sudo apt install
  ocl-icd-libopencl1 clinfo` and run `clinfo` to see if the system finds
  the GPU.
- the GPU is found but no OpenCL driver lists it: the driver is missing or
  not loaded; restart after installing it.
- in a virtual machine or container, the GPU is usually not passed
  through.
- the FreeBSD build has no GPU grinder.

**The GPU is listed but not used.** `auto` uses the GPU only for layers
of SHA-256 and SHA-512/256 series. Entries always use the CPU. Check
`poon grind schedule` for a `device` default set to `cpu`, and that
`POON_OPENCL` is not `off` in the node's environment.

**Grinding makes the computer slow.** Use fewer threads
(`-threads 2`, or `poon grind schedule set -threads 2`), or limit jobs to
night hours (`-hours 22-06`).

## Peers and the network

**The node has no peers.** Add one, or a registry:
`poon peer add HOST:7733 -keep`. Check your firewall lets the node dial
out. `poon peers -o table` shows what it knows.

**Two nodes on one machine or home network do not find each other.** Set
`"allow_local_peers": true` in both node policies' `p2p` sections, and
list each other with `-peer`.

**My node's pools stay at height 0.** It has no peers following the same
series, or it is still catching up. `poon peers` shows
what is happening.

## FAQ

**Do I need to run a node to have a wallet?** The wallet asks a node for
balances and sends payments through it, so a node must run somewhere you
trust: yours. It can follow only the pools you need
([light mode](4-how-to-follow-credits.md#follow-only-what-your-wallet-needs-light-mode)).

**Is it safe to leave the node running?** Yes. It takes commands only
from this machine (with the token in `rpc.token`), checks everything
peers send, and nothing a peer sends can change its settings.

**Are connections encrypted?** No. Everything on the network is public
by design (payments are signed, not hidden). Use a VPN if you need
privacy about which node you run.

**Does my node policy affect what is true?** No. It changes what your
node keeps and does. Two nodes with the same information always pick
the same history.

**How much disk and memory does it use?** It depends on how many pools
you follow and how busy they are. Following fewer pools uses less; see
[memory and disk](4-how-to-run-stop-and-update.md#memory-disk-and-open-files).

**Can I use the GUI and the command line together?** Yes. They are the
same program underneath and use the same data folder and node.

## Reporting a problem

Open an issue on the project's GitHub page with:

- what you ran and what you expected;
- `poon version -v`;
- `poon doctor -json`;
- the node's log around the problem (`poon node -log-level debug` for
  more).

Check that none of it holds your seed, passphrase or `rpc.token`.
