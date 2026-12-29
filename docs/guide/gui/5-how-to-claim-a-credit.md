# How to claim a credit

## Summary

A credit is a fixed amount of units that nobody owns until someone claims
it. Claiming writes a claim transaction paying the credit to your wallet;
once it is in the history with weight behind it, the units are yours.
**Wallet**, **Claim a credit** does it in one step.

## Claim a credit to your wallet

1. Find an unclaimed credit. On **History**, the pools' **Credits**
   column is the range of credit numbers each pool holds. **Find** a credit
   number to see whether it already has holders or a pending claim; one
   with neither links **Claim it**.
2. On **Wallet**, in **Claim a credit**, fill in **Credit serial**. A line
   under it says whether the credit is in an open batch, which anyone can
   claim, or a closed one, whose claims pay only the batch's claim
   address. Press **Claim**, then confirm and type the passphrase.
3. The claim is pending until it goes into an entry. To speed that up,
   give it weight yourself: on **Pools and payments**, **Build a credit
   entry** for the credit, then **Build a pool entry** for its pool. Press
   **Add a layer to it** under either to add weight. Or start a grinding
   job ([How to grind](5-how-to-grind.md)).
4. Once it is selected, **Balance** shows the credit's units. Claiming also
   watches the credit for you.

Who owns a credit is decided like everything else: by the heaviest history.
If someone else claimed the same credit in a heavier history, theirs wins.

## Claim to a cold key

With a watch-only wallet, fill in **To a wallet policy** (the policy's
name) and **Claim file**. The claim is written to the file unsigned; sign
it on the key's machine and submit it, as in
[How to use cold keys](3-how-to-use-cold-keys.md).

## Compete for a claimed credit (rival claims)

If a credit was claimed in a pool entry you think should not win, you can
claim it in a rival history from before that claim and add weight until
your history is heavier. This costs real grinding work, and only wins if
your history ends up heavier.

1. **Pools and payments**, **Build a rival claim**: **Credit serial**, and
   **Previous pool entry**, the pool entry to build on (`before-claim` is
   the one before the pool entry holding the claim now). Type the seed of
   the key that should own it into the masked field when asked.
2. It builds, on the credit path, a credit entry holding your claim and a
   pool entry naming it, and offers **Add a layer to it**, filled with
   that pool entry's hash. Or fill in **Layer tries** when you build it,
   to add a layer as it is built.
3. **History** shows when the node switches to your history.

In the terminal: [How to claim a credit (headless)](../headless/5-how-to-claim-a-credit.md).
