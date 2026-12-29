# How to browse the history

## Summary

The **History** screen lets you look through everything your node holds
on the credit path by clicking: the pools, each pool's history page by
page, every pool entry, every credit, transaction and address. **Find**
jumps to a credit number, a transaction id or an address. **Watch** shows
what happens live.

## Start at the pools

Open **History**. The table lists every pool the node follows: its
credits, its height (how many pool entries its history has), its weight,
and how many transactions wait in its credits. Click a row to open that
pool. A node that follows many pools shows the first 500; **Show more**
reads the next ones, one series after another. When many pools in a row
are ones the node does not follow, one press stops after reading 2000 of
them and says how far it got; press **Show more** to read on.

## A pool's history

- A pool's history is a chain of **pool entries**, oldest first from the
  pool root, 25 to a page. **Next** shows the following page, and **From
  the pool root** goes back to the start.
- Each row shows a pool entry, the credit entries it names (click a credit
  to open it), its own weight, its layers and its weight.
- The **Selected tip** is the newest pool entry. Click a row to open that
  pool entry.
- **Pending** at the bottom lists the transactions waiting in the pool's
  credits, with the credit each moves.

## A pool entry

A pool entry's page shows its hash, the pool entry before it (or the pool
root), its **head root**, its own weight, its layers and its weight, then
the credit entries it names: for each, the credit, the credit entry's hash
and how many transactions it holds. **Previous pool entry** and **Next
pool entry** step one at a time.

Under it, **Layers on it** lists the proof of work counted on the pool
entry itself, strongest first, with their weight. The credit entries it
names carry layers of their own. The first 256 show; a link under the
table shows the rest, up to 4,096.

## A credit

Click a credit number anywhere in **History**, or **Find** one, to see its
pool, its batch, how many credit entries its chain has and its **head**
(the newest credit entry), then who holds it (each address and amount,
linked to the transaction that paid it) and anything pending in it. **Its chain and proofs on the Credits view**
opens the **Credits** screen with the credit filled in. A credit whose
chain has no credit entry yet and nothing pending links **Claim it**, which opens the
Wallet's **Claim a credit** with its number filled in. If your node holds
no batch with the credit, the page says what `poon` said.

## Prove a credit

On a credit series, each credit has its own chain of **credit entries**.
The newest is the credit's **head**. Each pool's history is a chain of
**pool entries**, and a pool entry names the head of every credit in the
pool. The **Credits** screen shows one credit this way, and makes proofs
that anyone can check without a node.

1. **Credits**, **A credit and its proof**: type the **Credit serial** and
   press **Show credit**. Below the proof, a card shows what was checked:
   whether the proof checks, the credit, its head, the pool entry that
   places the head, the credit entries replayed, and the holdings the
   chain leaves to each address.
2. Press **Save as file** to keep the proof, for example to hand it on with
   a payment. **Must hold transaction** makes the proof only if the
   credit's chain holds that payment.
3. Someone who kept an earlier full proof of the same credit can take a
   shorter one: fill in **Only the chain after** with a credit entry hash
   from that proof.

**A credit's head proof** is smaller. It proves which credit entry is the
credit's head as of one pool entry, and says nothing of whether that pool
entry is the selected one.

**Check a proof** checks either kind, from a path or a file you pick. It
needs no running node, but it reads the series from the node policy
**Settings** names, so that policy must list the proof's series. A changed
proof fails. If you are checking a payment to you, fill in **Must hold
transaction** with the payment's transaction id: without it, any valid
proof of that credit checks, even one that holds no payment to you. **Pool entry you trust** (an anchor you
know is real) or **Full proof kept before** makes the check stronger. The
card always lists what the proof does not check, which you must learn
elsewhere.

## More reads on the Credits screen

The **Credits** screen also reads:

- **A pool's history**: a pool's selected pool entries,
  oldest first, each with its head root, the credit entries it names, its
  weight and layers. **Credit heads** also lists each credit's head at the
  tip. When there is more, **Next pool entries** shows it.
- **A credit's chain**: a credit's credit entries from its root to its
  head, a page at a time.
- **Layers at a level**: the layers counted on a batch version, pool
  entry, credit entry or transaction, and their weight.
- **What protects a payment**: the highest level a payment rests on, the
  weight at each level, the bar a rival must beat, and its margin against
  a rival the node knows of. Pick a **Settled at level** and a
  **Threshold** to be told whether it is settled there. "No rival known"
  never means safe: the bar is the safe bound.

## A transaction

A transaction's page says where it stands: in a pool entry of the selected
history (click it to open the pool entry), in a credit entry no selected
pool entry holds yet, or pending in its credit. It shows the credit, the
amount, what it spent (each linked to the transaction that made it) and
what it paid (each address linked). **What protects it** shows the
highest level holding it, the weight at each level and the **bar** a
rival history must beat to reverse it, as on **What protects a payment**.
The raw bytes are in a fold at the bottom.

## An address

An address's page reads the address credit by credit. It shows its
balance, what it holds of each credit, every holding (each linked to the
transaction that made it) and anything pending. On a series with many
credits, **Read the next credits** reads the rest. It works for any
address; no wallet is needed.

## Find

Type a credit number, a transaction id or an address in the box at the top
and press **Find**. Links to transactions and addresses on every other
screen also open here.

## Moving around

The trail under the search box (Pools › Pool 1 › Pool entry …) links
back up. The browser's Back button works, and you
can bookmark the address of any page to come back to it.

## Watch it live

**Watch**, **Start watching** shows events as they happen: transactions
arriving, entries and layers kept, credit entries and pool entries, new
batches, the history switching to a heavier one. Tick **Kinds** or fill in the filter fields to narrow it. It keeps
running while you use other screens; **Stop** ends it.

**Search with filters**, at the bottom of **History**, lists what clicking
does not reach in one go: the pending transactions in a pool or of a
credit, the unspent portions of a credit, or a page of the pools (**Next
pools** shows the following page). Pick one under **Show**, fill in the
pool or credit it asks for, and press **Search**. Ids and addresses in the
results open in the History.

In the terminal: [How to browse the history (headless)](../headless/4-how-to-browse-the-history.md).
