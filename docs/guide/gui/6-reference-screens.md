# Every screen

## Summary

Every screen of `poon-gui`, with its panels and forms and the page of
this guide that explains it. The menu sorts the screens into groups:
Getting started first, then **Your node** (Node, History, Credits, Watch, Peers),
**Money** (Wallet, Pools and payments, Bounty market, Work) and
**Advanced** (Node policies, Series and keys, Jobs, Terminal, Settings). Panels show information (most
refresh by themselves); forms act when you press their button.

| Screen | What it is for | Guide |
| --- | --- | --- |
| Getting started | The first steps, one at a time | [Start here](1-start-here.md) |
| Node | Run the node and see what it follows | [Run, stop and update](4-how-to-run-stop-and-update.md), [Follow credits](4-how-to-follow-credits.md) |
| History | Browse pools, pool entries, credits, transactions and addresses by clicking | [Browse the history](4-how-to-browse-the-history.md) |
| Credits | One credit, its head and the proofs anyone can check; a pool's pool entries, layers at a level, what protects a payment | [Browse the history](4-how-to-browse-the-history.md#prove-a-credit) |
| Watch | What the node does, live | [Browse the history](4-how-to-browse-the-history.md#watch-it-live) |
| Work | Grinding on CPU and GPU | [Grind](5-how-to-grind.md) |
| Bounty market | Pay or be paid for grinding | [Bounty market](5-how-to-use-the-bounty-market.md) |
| Pools and payments | Build credit entries, pool entries and layers, rival claims, history files | [Claim a credit](5-how-to-claim-a-credit.md), [Move or back up](5-how-to-move-or-back-up-a-node.md) |
| Wallet | Your wallet | [Receive](3-how-to-receive.md), [Send](3-how-to-send.md), [Balance](3-how-to-check-your-balance.md) |
| Peers | Other nodes | [Manage peers](4-how-to-manage-peers.md) |
| Node policies | Saved setups, limits, export and import | [Move or back up](5-how-to-move-or-back-up-a-node.md), [Settings](6-reference-settings.md) |
| Series and keys | Keys, and making your own series | [Cold keys](3-how-to-use-cold-keys.md) |
| Jobs | Everything the GUI ran | below |
| Settings | Which node, theme, command lines | [Every setting](6-reference-settings.md) |
| Terminal | The headless tool, typed | below |

## Getting started

The first steps in order, each a button that does it: **Set up this
node**, **Start the node**, **Make a wallet**, **Give out an address**,
**Start grinding**, **Run the demo** and **Open the terminal**, plus
**Set up a test node** ([the testnet](4-how-to-use-the-testnet.md)). A step
shows **done** when the node has it (a node policy, a node answering).
Each links the screen that does the same with every option.

## Node

- **Run the node**: **Start node** and **Stop node**.
- **Followed pools**: each series with its pending transactions,
  refreshed every 5 seconds; the node's version, open file limit and
  router port mapping.
- **Write a node policy**: create a node policy, for the real network or,
  with **A test node**, the testnet.
- **What the node follows**, **Follow more**, **Follow less** (a series,
  its pools, credits or whole batches, or an issuer), **Reload the node
  policy**. **What the node follows** names any batch the running node
  left out because it would pass the 4,096 sections a node can announce.
- **Followed series** and **Series that grow**: the series followed, and
  the batches of series that can grow; **Add a release**.
- **Health check**: problems and their fixes. A fix the GUI can do has a
  button that does it and then checks again.

## History

Pools, then a pool's history of pool entries page by page, a pool entry
and its layers, a credit, a transaction and what protects it, an address
read credit by credit. **Find** takes a credit number, a transaction id or
an address. A credit whose chain has no credit entry yet has **Claim it**,
which opens **Wallet**, **Claim a credit** with its number filled in. **Search with filters** lists the pending transactions in a pool or of a
credit, a credit's unspent portions, or a page of the pools, all on the
credit path.

## Credits

- **A credit and its proof**: a **Credit serial** shows the credit as the
  node holds it: its chain of credit entries, its head (the newest credit
  entry), the pool entry that places the head, and what the chain leaves
  to each address. The proof can be saved as a file to hand on with a
  payment.
- **A credit's head proof**: a smaller proof that a credit entry is the
  credit's head as of one pool entry.
- **Check a proof**: checks a credit proof or head proof, from a path or a
  file you pick, with no node. It says what the proof shows and what it
  does not check.
- **A pool's history**, **A credit's chain**, **Layers at a level** and
  **What protects a payment**: one read each
  ([Browse the history](4-how-to-browse-the-history.md#more-reads-on-the-credits-screen)).

## Watch

**Live events**: filter fields, **Kinds** (including credit entries, pool
entries, batches and history switches on the credit path), **Start
watching**, **Pause**, **Stop**, **Clear**. Click an event to see it whole.

## Work

**Devices**, **Jobs**, **Schedule**, **Schedule a job**, **Schedule
defaults**, **Run a job**, **Start a job in the background**, **Stop a
job**, **Benchmark**. A job can grind at a **Level** (a pool entry, a
credit entry or a transaction), with its hash as the **Target** and the
**Pool id** it is in.

## Bounty market

**Offers**, **Ask peers for offers**, **Post an offer** (on a batch, pool
entry, credit entry or transaction, by **Level** and **Target**), **Work an
offer**, **Pay a claim**, **Cancel an offer**.

## Pools and payments

- **Followed pools** (each pool's tip, height, weight and pending count on
  the credit path), **Holdings of a credit**, **Where a payment stands**
  (a **Transaction id** and its **Credit serial**: the level it rests on
  and the bar a rival must beat).
- **Build a credit entry** (a credit's next credit entry, from its
  pending transactions) and **Build a pool entry** (a pool's next pool
  entry, from the credit entries waiting for one). Either one offers
  **Add a layer to it**.
- **Add a layer**: on a pool entry, credit entry or transaction (**Level**
  and **Target**, empty for the newest at that level), on a batch
  (**Level** batch, with a batch version id from **Batches of a series**
  with **Versions** as **Target**, and no pool), or on the pool's newest
  pool entry.
- **Build an entry** (each credit's next credit entry, then the pool's
  next pool entry), and **Build a rival claim**.

## Wallet

At the top, **Wallet file** and **Series** pick the wallet for every
form. Then: **Keep the key off this machine**, **Balance**, **Addresses**,
**New address**, **Pay**, **Record a shared policy**, **Co-sign a
payment**, **Sign with a key kept elsewhere**, **Submit a co-signed
payment**, **Request a payment**, **What has arrived**, **Payments
sent**, **Send dropped legs again**, **Watch credits**, **Claim a credit**,
**Follow only the watched credits**, **Change the passphrase**, **Show the
seed**, **Create or restore a wallet**. Under **Claim a credit**, a line
says whether the credit is in an open batch (anyone can claim it) or a
closed one (its claims pay only the batch's claim address).

## Peers

**Peers**, **Find peers**, **Add, remove, label or connect a peer**,
**Act on a peer**, **Tracking**, **Tracking records**, **Chases**,
**Export peers**, **Import peers**.

## Node policies

**Policies**, **Use, archive, unarchive or delete**, **Export node
policies**, **Export node settings**, **Import node policies**, **Import
node settings**, **Settable limits**, **Set limits**, **Building
choices** and **Set building choices** (whether the node builds credit
entries and pool entries, for what, and which rival credit entries its
pool entries name).

## Series and keys

**Hashes, key algorithms and policy types**, **Make a key**, **New
series parameters** (with the least entry and layer strength), **Series
file info**, **Sign a series**, **Batches of a series** (with **Versions**,
the versions of each batch the node holds and which one is selected),
**Release a batch**, **Check a release**, **Batch or release info**, **The
worked example's series**, **Simulate the network**. **Simulate the
network** runs many nodes inside the program on the series you pick, with
lower floors if you like (load, partition or churn), and says in a line
whether every node agreed and no coins were made or lost, and for a
partition whether the network ended on the heavier side. Making your own
series is an issuer's task; see the
[headless guide](../headless/6-reference-commands.md).

## Jobs

Every command the GUI ran, with its output, **Stop** while it runs, and
**Run again in terminal**. Output that held a secret (a seed) is shown once and not
kept.

## Terminal

The prompt is `$ poon`: type any command of the headless tool after it,
for example `status`. It runs exactly as in a shell, with history (up and
down arrows), Tab to complete, Ctrl-C to stop, Ctrl-D to end input and
Ctrl-L to clear. Use it for
anything the screens don't cover; the
[headless guide](../headless/index.md) lists every command.

In the terminal: [Every command (headless)](../headless/6-reference-commands.md).
