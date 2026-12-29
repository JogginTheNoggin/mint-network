# Decisions archive: the GUI team's entries D454 to D572, D630 and D631

## Summary

This file holds the GUI team's decisions, moved unchanged from
[`docs/decisions.md`](../../decisions.md) by GUI/Grey in GUI Round 25
Part A (GO-07), at the end of the GUI "Credit-series only" milestone. It
covers GUI Credit-series step 9 (GUI rounds 8 to 17: D454 to D508, with
the numbers it reserved and did not use marked Unused), the GUI clean-up
(GUI rounds 19 to 21: D531 to D535 and D548 to D556; D557 to D572 were
reserved and released unused, D596), and the GUI Credit-series only
milestone (GUI round 24: D630, refused grind jobs in the Work view, and
D631, GB-22 closed). D612 (the GUI drops its old-version forms first)
stays in `docs/decisions.md` as a standing rule. Entries are moved whole,
in the order they had: no entry is cut, reworded or renumbered.
`docs/decisions.md` keeps one index line per entry here, and
`scripts/check-decisions.sh` checks that every number appears exactly once
with unchanged text and that every link resolves.

## Entries

### D454. GUI round 8: the views read only the credit-series JSON names, and the checks strip the old ones (G9-01)

- **Decision:**
  - Every view reads the names `poon` prints since S8-16 (D382, D406): `start_credit_serial_id` and `end_credit_serial_id` for a pool's credits, `inactive_histories`, `previous`, `credit_serial_id` and `portion`. No view reads a `watch.OldNames` key any more (History's pools, entry, transaction, address and credit screens; the Node view's Followed pools totals; the history picture shared with Watch).
  - `gui/e2e/lib.mjs` routes every check's `/api/run` replies through `dropOldNames`: an old name printed beside its new one in the same object is taken out, the rule `pkg/cli/table.go` uses for tables. So all twelve e2e scripts run against replies shaped as `poon` will print them once S9-03 drops the old names, and a view that reads one fails its check. `history.mjs` asserts the strip took names out. A field with no new name beside it (the wallet's `serial`, a peers import's `applied`) is kept.
  - The list in `lib.mjs` copies `watch.OldNames`; the GUI may import only `pkg/cli` (D86), so it cannot read the map itself. It becomes a no-op when S9-03 lands.
- **Why:** S9-03 waits on the GUI being off the old names. Testing against stripped replies proves it on real nodes, without a test hook in the product.
- **Not changed:** `series batches` still prints `first_serial` and `last_serial` with no new name beside them; the Crypto view reads them until the batch forms move to `poon batch` (G9-09).
- **Consensus:** none. The GUI reads output only.

### D455. GUI round 8: screens in the credit-series words (G9-03)

- **Decision:** no screen calls a current object branch, parent, mint or ledger. History shows "Other histories", "Previous entry", "rival histories"; Followed pools says "inactive histories"; Build and Claim name their `-parent` field "Previous entry" (the flag is unchanged); a history import says it switched to the imported history. A few uses of "part" that meant a batch-like piece go too ("the transactions of payments", "Each panel is a poon grind command").
- **Test:** `history.mjs` reads every view's text on a running node with a history (old JSON names stripped, D454) and fails on mint, ledger, branch or parent.
- **Consensus:** none.

### D456. GUI round 8: Watch shows the credit path's kinds (G9-02)

- **Decision:**
  - Watch's kind boxes list all of `poon watch`'s kinds (`pkg/filter`), adding `credit-entry`, `pool-entry`, `history-switch`, `batch`, `batch-switch`, `carried` and `void`. Each box has a tooltip saying what the kind means. `choices()` takes `{value, label, title}` options for this.
  - A row says what each credit-path event is from the fields `poon` printed (`eventWhat`, exported): the credit entry and its credit, a pool entry's credit entries and outcome, how many pool entries a history switch took out and in, a batch release and whether it is another version, the batch version now run, and a carried or void transaction with the credit entry it left.
- **Test:** `watch.mjs` builds a credit entry and a pool entry with `poon build credit` and `build pool` and sees both rows. It checks the other five kinds' wording from events shaped as `pkg/watch` prints them, since a lone node makes no rival.
- **Consensus:** none.

### D457. Unused (GUI Round 8 Part A)

Reserved for GUI round 8 by the Source lead; not needed.

### D458. Unused (GUI Round 8 Part A)

Reserved for GUI round 8 by the Source lead; not needed.

### D459. GUI round 9: the batch forms run `poon batch` (G9-09)

- **Decision:**
  - Release a batch previews `poon batch new FILE -batch K` and shows the credits and pools the release brings into being, with Save as file for the batch. `poon batch sign` reads the batch from a file or the input, and the seed also comes on the input (`-seed-file -`, D98), so the form asks for the path the batch was saved to. Sign first reads that file back with `poon batch info` and refuses it, before any seed is asked, unless it is the batch previewed (series, batch, start and end credit, start and end pool) and unsigned. It then confirms and runs `poon batch sign FILE PATH [-alg] -seed-file -`, holds the release to the preview by the same six fields (GUI-027, GUI/Red R8 note 2, GB-02), and has `poon batch check FILE -` check it from the input.
  - Check a release runs `poon batch check FILE RELEASE|- [-releases F]`. A new form, Batch or release info, runs `poon batch info FILE BATCH|-`. Add a release (Node view) runs `poon batch add`.
  - No form runs `series release`, `series batches` or `series add-release`. In `parity.mjs` they stay in `LEFT_OUT_SUBS` only as old names that no form runs, until S9-03 drops them. `batch sign` is there because only Sign runs it, under the preview. `batch new`'s `-next`, `-pools`, `-new-issuer`, `-claim` and `-releases` stay terminal only. The `batch` entry leaves `qol.mjs`'s `TERMINAL_ONLY`.
- **Source notes (sent to the Source lead, who takes both into S9-03):** a `-batch K` form of `batch sign` (as the old `series release` took) would let a form sign without a saved file; `batch list` and `batch check` still print `first_serial`, `last_serial`, `first_pool` and `last_pool`, while `batch new` prints the new names.
- **Test:** `views.mjs` previews batch 2, refuses Sign with no file and with a saved batch 3 (no confirm, no seed), signs the saved batch 2, sees `batch info` and `batch check` run, and checks a release by path and picked. `variable.mjs` builds its release with `poon batch sign` and adds releases through `poon batch add -`. `parity.mjs` and `qol.mjs` pass.
- **Consensus:** none. The forms run commands `poon` already has.

### D460. GUI round 9: the batch chain and rival versions (G9-04)

- **Decision:** Batches of a series runs `poon batch list` and draws the batch chain: one row a batch, with its credits and pools as ranges (ORANGE-018), units, batch id, issuer and whether it exists in the tool's copy of the series. A Versions box adds `-versions` and the Settings `-root` and `-policy`. It draws every version the running node holds of each batch, with its previous, whether it is selected or a rival, its weight, from and batch layers, as `poon` prints them. The GUI decides nothing about which version wins. The output as printed stays one click away.
- **Test:** `variable.mjs` makes a series whose batches name their own pools, signs two releases of batch 0 (one pool and two), gives both to a node under another node policy through Add a release, and sees the chain row and the versions table with one selected version and one rival, matching `poon batch list -versions`. `views.mjs` checks the chain rows against `poon batch list`.
- **Consensus:** none.

### D461. Unused (GUI Round 9 Part A)

Reserved for GUI round 9 by the Source lead; not needed.

### D462. GUI round 10: New series parameters takes every field (G9-10, GB-01)

- **Decision:**
  - New series parameters adds Least entry strength (`-min-entry-strength`) and Least layer strength (`-min-layer-strength`), so every flag of `poon series new` has a field. Empty fields still take `poon`'s defaults, and `poon` checks the values.
  - In every form, a field with `only` is shown, and sent, only while the field it depends on is shown too. Before this, No open batches stayed ticked under a hidden Allow closed batches once Issuer was cleared, and the form sent `-open=false` without `-closed`, which `poon` refuses (GUI/Red R8 note 1, GB-01).
  - `parity.mjs` reads a flag sent as `-flag=value` as that flag, so `-open=false` counts as `-open`. `series new` has no `LEFT_OUT` entry left.
- **Test:** `views.mjs` ticks both boxes, clears Issuer and sees neither box nor flag. It makes a series with both floors and reads them back from `poon`'s output. `parity.mjs` passes with no `series new` entry.
- **Consensus:** none. The floors are series rules `poon` already takes; the GUI only passes them on.

### D463. GUI round 10: follow and unfollow by batch (G9-12)

- **Decision:** Follow more and Follow less have a Batches field (`-batch`, repeated). A batch is followed whole, every pool of it (D349). What the node follows draws the `batches` `poon follow` prints with the other rules. `follow` and `unfollow` have no `LEFT_OUT` entry left.
- **Test:** `views.mjs` checks both lines. `variable.mjs` follows batch 0 of a series whose batches name their own pools with Replace on a running node, then reads `poon follow` back (`batches: [0]`) and sees it in the panel.
- **Consensus:** none. Node policy only, through `poon follow`.

### D464. GUI round 10: Release a batch holds the batch id and takes a path only (GUI/Red R9 notes)

- **Decision:**
  - Sign also compares the batch id. `batch new`, `batch info` and `batch sign` all print it, and it covers every field of the batch, including previous, pool count, issuer and claim address (note 1).
  - The Saved batch file field refuses `-` before anything runs, since `-` would have `poon` read the batch from the input ahead of the masked seed (note 2).
  - Batches of a series and Release a batch read `poon`'s output with `parseJSON`, so a serial above 2^53 shows digit for digit (note 3).
- **Test:** `views.mjs` refuses `-` and clears it; the batch 3 refusal and the signed batch 2 still pass.
- **Consensus:** none.

### D465. GUI round 11: the Credits view, a credit's chain, head and proofs (G9-05)

- **Decision:**
  - A new Credits view sits under Your node, after History. It has three forms, all running `poon proof` (D375, D377).
  - **A credit and its proof** runs `poon proof credit -serial N` with `-series`, `-back`, `-since`, `-tid` and `-out`.
    - Printed: the proof is folded with Save as file, and `poon proof check -` checks it from the input.
    - Written to a file: the check `poon` prints is drawn.
  - **A credit's head proof** runs `poon proof head -serial N [-at P]`, folds the proof with Save as file, and has it checked the same way.
  - **Check a proof** runs `poon proof check FILE|-` with `-anchor`, `-tid`, `-kept` and `-max-mib`. The file can be given by path or picked in the browser.
  - The check is drawn in words: whether it checks, the credit, the head, the pool entry and its head root, the credit entries replayed, the holdings the chain leaves, the anchor, and the work above it. What `poon` says it did not check, and its note, are shown as printed.
  - The GUI decodes nothing: the credit chain is raw bytes in the proof, so the view shows what `poon`'s check says of it.
- **Test:** `watch.mjs` builds a credit entry and a pool entry for credit 7. The view's card matches `poon proof check` of the same proof (credit entries, head, pool entry, holdings, the not-checked list). It writes the proof to a file, makes a head proof that shows its head root, and checks the saved proof. A proof with its head changed, picked in the browser, fails with `poon`'s reason and draws no card. `proof head|credit|check` leave `parity.mjs` `LEFT_OUT_SUBS`, and `proof` leaves `qol.mjs` `TERMINAL_ONLY`.
- **Consensus:** none. `poon` makes and checks every proof.

### D466. GUI round 11: the pool view waits on a `poon` read of the pool history (G9-06)

- **Decision:** G9-06, the pool view, waits. The pool history read with its pool entries and head roots is only the RPC `GET /v1/pool/history` (D384). No `poon` command prints it, and the GUI runs only `poon` (D86). The Source lead takes a CLI read into Source R79 Part A with S9-03: a credit-path form of the history read (`-credit-path -pool K`) with the RPC's paging flags, printing the reply as is. It lands before the pool-wide `poon history` goes empty. The pool view, and the History view's pool screens on the credit path, follow in the GUI round after it lands. Meanwhile, the Credits view's head proof shows a pool entry's head root.
- **Consensus:** none.

### D467. Unused (GUI Round 11 Part A)

Reserved for GUI round 11 by the Source lead; not needed.

### D468. GUI round 12: Claim a credit says whether the batch is open or closed (G9-08)

- **Decision:**
  - Under the Wallet view's Claim a credit form, a line says which kind of batch the credit is in, once the serial is typed. It is read from the releases `poon series followed` prints for the running node (Settings' node):
    - "an open batch: anyone can claim it, and the claim pays this wallet's address";
    - or "a closed batch: every claim in it pays its claim address …, so only the wallet holding that address's key can claim it".
  - A credit in no printed release (an implied batch, or a node that does not answer) gets no line.
  - The line only finds the release whose credit range holds the serial. `poon` still decides every claim, and its refusal of a claim on a closed batch is shown as it prints it.
  - The serial is read with `parseJSON` and compared as a whole number, so a serial above 2^53 is placed right.
  - The line answers only when one followed series fits the Wallet's Series field (empty: any). With several, it would be guessing which series `poon` claims in, so it says nothing.
- **Test:** `variable.mjs` builds a series that allows closed batches, with batch 0 closed to another key's address and batch 1 open, and runs a node on it under its own node policy. The line names credit 1 as closed and credit 5 as open. A wallet's claim of credit 5 goes through, and its claim of credit 1 shows `poon`'s refusal.
- **Consensus:** none. `poon` decides every claim.

### D469. GUI round 12: layers and settlement per level wait on `poon` reads (G9-07)

- **Decision:** G9-07 waits.
  - The reads it shows are only RPCs: the layers counted on a target at a level (`GET /v1/layers/level`, D385) and a payment's settlement with its bar and margin (`GET /v1/settlement`). The credit chain read (`GET /v1/credit/chain`) is RPC only too.
  - `poon layers` and `poon tx` are the pool-wide reads, so the GUI, which runs only `poon` (D86), cannot show them.
  - The Source lead adds CLI reads of all three, each printing the RPC reply as is, in the Source R79 Part A brief with the pool history read (D466). Each gets a parity entry pointing at G9-07.
  - G9-07 and G9-06 follow in the GUI round after those land.
- **Consensus:** none.

### D470. Unused (GUI Round 12 Part A)

Reserved for GUI round 12 by the Source lead; not needed.

### D471. GUI round 13: build, grind, work and bounty at a level (G9-11)

- **Decision:** the GUI's layer forms work at a level on the credit path, and no form sends `-entry`.
  - Pools and payments gains Build a credit entry (`poon build credit -serial N`) and Build a pool entry (`poon build pool -pool K | -serial N`), each with Layer tries (`-work`, a layer at the built item's level), Most entry tries and the hex. A built item with no layer yet offers Add a layer to it, which fills Add a layer with the kind, hash and pool `poon` printed.
  - Add a layer (`poon work`) takes a Level (pool entry, credit entry or transaction) and a Target hash in place of Entry hash. With no level, `poon` adds the layer on the pool's selected tip, as before.
  - The pool-wide Build an entry no longer fills Add a layer with its hash, since that needed `-entry`; its note says Layer tries adds a layer as it is built, and points to the credit-path builds.
  - The grind job forms (Run a job, Start a job in the background, Schedule a job) take a Level and a Pool id (`-level`, `-pool-id`); the target is then the hash at that level. Run a job's own fields follow the same show rule as every form.
  - Post an offer takes a Level (batch, pool entry, credit entry or transaction) and a Target (`-level`, `-target`) in place of Entry.
  - `parity.mjs` drops the `LEFT_OUT` entries for those flags and the `build credit` and `build pool` subcommands, and leaves `work -entry` and `bounty post -entry` as terminal only until S9-03 and S9-04 retire them. `poon layers -entry`, the History view's read of an entry's layers, stays until G9-14.
- **Test:** `work.mjs` claims a credit, builds its credit entry in Pools, follows Add a layer to it and adds a credit-entry layer; then it builds a pool entry and runs a grind job at the pool-entry level with its pool id, to exit 0.
- **Consensus:** none. `poon` builds, grinds and posts; the GUI only names the flags.

### D472. GUI round 13: step 8 node policy settings (G9-13, partly)

- **Decision:**
  - The step 8 numeric settings (`credit.*`, `p2p.held_releases` and the rest) were already in Node policies' Settable limits and Set limits, each with the range, default and value `poon policy limits` prints, so they need no new form.
  - The batch follow budget (D427) is not a setting: it is the wire's 4,096 sections, with no floor or ceiling. The Node view's What the node follows now names the batches the running node left out, from `skipped` in `poon follow`'s reply, above the rest, with why there is no setting.
  - The building choices (D367: node.json's `build` section, `off`, `no_credit_entries`, `no_pool_entries`, `rivals`, `for`) have no `poon` command that prints or sets them, so the GUI cannot show them (D86). The Source lead adds a read and a set in the Source R79 Part A CLI reads lane, with a parity entry pointing at G9-13. G9-13 waits on it, as G9-06 and G9-07 do.
- **Test:** `variable.mjs` checks that a node following batch 0 shows no left-out note, and that a reply shaped as `poon follow`'s with `skipped` names the batch as printed.
- **Consensus:** none.

### D473. GUI round 13: an `onResult` that throws is reported (GB-10)

- **Decision:** a form's or panel's `onResult` that throws is reported as an uncaught page error, so the console and the e2e error lists see it. Before, the form lost it in an unhandled rejection, and a panel stayed busy. The form or panel goes on: the output as printed is drawn and the button comes back.
- **Test:** `work.mjs` submits a form whose `onResult` throws: the error is reported once, the output is drawn and the button is enabled again.
- **Consensus:** none.

### D484. GUI round 14: the GUI guide in the credit-series words (G9-16)

- **Decision:** `docs/guide/gui/` is brought up to the step 9 GUI.
  - The screens reference lists the Credits view in the Your node group. It names the new forms: Build a credit entry and Build a pool entry, Add a layer by level and target, grind jobs at a level with a pool id, Post an offer by level and target, follow by batch, and the batches left out of the follow budget. It also covers the Claim a credit batch line, the series strength floors, Versions of batches, Batch or release info, and the Watch view's credit-path kinds.
  - Browse the history gains Prove a credit: the Credits view's credit proof, head proof and Check a proof, in words.
  - Grind gains grinding on a credit entry, pool entry or transaction. Claim a credit uses Build a credit entry and Build a pool entry, and its rival claim adds weight through a grind job, because Add a layer no longer takes a pool-wide entry. The bounty page posts by level and target. Follow credits covers batches and the follow budget.
  - Every setting adds the credit limits (`credit.proof_window`, `credit.keep_versions`, `credit.max_pending`, `credit.pending_per_credit`). It also says the building choices are only in `node.json` for now (D472).
  - A payment's "parts" are called legs, as the wallet calls them, so no page says part, mint or ledger for a current object.
  - The shared `docs/guide/concepts.md` and the headless guide are Source's (S9-19) and are not changed here.
- **Test:** `TestDocsNameRealCommands` and `TestDocsPrintBuiltIDs` pass. A search of `docs/guide/gui/` for mint, ledger and part, as whole words, finds none.
- **Consensus:** none.

### D485. GUI round 14: parity fails on a stale terminal-only entry (G9-15)

- **Decision:** `parity.mjs` checks its own lists as well as the GUI.
  - A `LEFT_OUT` entry for a flag that a form now sends for that same command fails the check. So does a `LEFT_OUT_SUBS` entry for a subcommand a view runs, and a `LEFT_OUT_CHOICES` value a field offers. A reason can no longer say "terminal only" for something the GUI does.
  - The Watch kinds left to the terminal since Source rounds 69 and 70 are gone: the Watch view has offered all of them since G9-02.
  - `LEFT_OUT` had two `address` keys. The first, with a `holdings` reason, was dead because the second replaced it. It is removed.
- **Test:** `parity.mjs` passes with the new checks, and failed on the Watch kinds before they were removed.
- **Consensus:** none.

### D486. GUI round 14: Add a layer keeps the build's series (Red R13 B note 2)

- **Decision:**
  - Add a layer to it, under Build a credit entry or Build a pool entry, now also fills Add a layer's Series with the series the build ran with. Before, it kept whatever Series held, which could name another series that `poon` then refused.
  - Red's note 1 goes to the backlog as GB-11. Bounty offers from peers show neither level nor target, and `poon` prints an offer's level as a number. The GUI waits for a name from `poon` and won't map the number itself.
- **Test:** `work.mjs` fills Add a layer's Series with another value, builds with the node's series, and checks that Add a layer then names the build's series.
- **Consensus:** none.

### D489. GUI round 15: the credit path's reads in the Credits view (G9-06, G9-07)

- **Decision:** the Credits view runs Source R79's reads (D478) and draws each reply as `poon` printed it, with the output as printed folded under it.
  - **A pool's history on the credit path** (`poon history -credit-path`, G9-06) shows the pool, its root, selected tip, height and weight. Below that is a table of its selected pool entries, oldest first, each with its previous entry, head root, the credit entries it names, its own weight, layers, weight and rivals. With Credit heads, it also lists the credit heads at the tip. A reply that says there is more offers Next pool entries, which runs it again with `-after` set to the last entry.
  - **A credit's chain** (`poon credit chain`) shows the credit, its root, head and length, and which credit entries the page holds. The entries are raw bytes, under Output as printed. Next credit entries runs it with `-from`.
  - **Layers at a level** (`poon layers -level -target`) shows the target, whether the node holds it, the weight and count of its layers, and their nonces, with Next layers.
  - **What protects a payment** (`poon settlement`) shows the highest level the payment rests on and the item and weights at each level. It also shows the bar, the batch version and the margin against a known rival. With Settled at level and Threshold, it shows `poon`'s settled answer. When the node knows no rival, a line says that is not safety: the bar is the safe bound (PP 7.5).
  - The pool history sits in the Credits view rather than the History view's pages, which still read the pool-wide history until G9-14.
  - `parity.mjs` drops the R79 terminal-only entries for these reads. `layers -entry` and the shared filters stay terminal only on the layers form, because the History view's entry screen still reads `-entry`.
- **Test:** `watch.mjs` builds credit 7's credit entry and pool entry and then runs each read in the Credits view. Each is compared with `poon`'s own reply: entries, tip, weight and heads; credit, length and head; layer weight and nonces; level, bar and the settled answer.
- **Consensus:** none. `poon` reads and works out every value.

### D490. GUI round 15: Claim a credit reads `poon credit batch`; the building choices (G9-08, G9-13)

- **Decision:**
  - Claim a credit's batch line now reads `poon credit batch -serial N` (D479), with the Wallet's series. It no longer works the batch out from the releases `poon series followed` prints, which was GUI/White's R12 note S8. The texts stay the same. A batch the node does not hold yet gets `poon`'s note, if it gives one.
  - Node policies gains Building choices (`poon policy build`, D480). It shows whether the node builds at all, whether it builds credit entries and pool entries, its rival rule with the rules `poon` lists, the for list, and the for list's limits as printed.
  - Set building choices changes them: Build at all, Credit entries, Pool entries, Among rival credit entries (the rules `poon` lists) and Build only for (`-for`, which replaces the list). It is confirmed first, and a running node takes the change at once.
  - G9-13 is done: the numeric step 8 limits were already in Set limits (D472), and the follow budget's left-out batches show on the Node view.
- **Test:** `variable.mjs`'s open and closed batch lines pass on `poon credit batch`. `watch.mjs` reads the building choices, sets credit entries off and the weight rule, sees the panel and `poon policy build` agree, and sets them back.
- **Consensus:** none.

### D491. GUI round 15: the guide follows (Red R14 B notes)

- **Decision:**
  - The guide's Check a proof now says that it reads the series from the node policy Settings names, and that a receiver should fill in Must hold transaction with the payment's tid (Red R14 B notes 1 and 2).
  - The guide also covers the new reads ("More of the credit path") and the building choices, in the screens and settings pages.
- **Test:** `TestDocsNameRealCommands` passes.
- **Consensus:** none.

### D492. GUI round 16: the History view reads the credit path (G9-14, in part)

- **Decision:**
  - The History view's screens now read the credit path. Every value is laid out as `poon` printed it:
    - **Pools** shows each pool and its credits. Height, weight, pending and other histories are pool-wide fields that read 0 on a credit-path node, so they are gone.
    - **A pool** reads `poon history -credit-path -pool K [-after H] -limit N`. It shows the pool entries oldest first from the pool root, each with the credit entries it names (each credit linked), own weight, layers and weight. Next pages by `-after`, and the selected tip is linked. A pool entry the selected history does not hold says so.
    - **A pool entry** (`?pool=K&entry=H&after=PREV`) is one `-after PREV -limit 2` read. Without `after`, or with one that no longer comes first, the view walks the history a page of 256 at a time (at most 64 pages). It shows the head root, the weights and the credit entries, with Previous and Next. Its layers come from `poon layers -level pool-entry` (D385), so no screen runs `layers -entry` any more. The pool-wide height pages and the peers' stated weights (D213, which only `-entry` printed) are gone.
    - **A transaction** still decodes with `poon tx`. Where it stands, and What protects it, now come from `poon settlement -serial -tid` (the Credits view's card), with its pool entry linked. The pool-wide pending, selected, from and rivals fields are gone.
    - **An address**, on its own screen and in Find, reads `poon address -credit-path [-from N]` (D390). It shows the balance, what it holds of each credit, the holdings, the pending transactions (received and spends), and Read the next credits when `poon` prints `next`. The pool-wide address history is gone.
    - **A credit** reads `poon credit batch` (its pool, batch and kind, or `poon`'s note when the node holds no batch with it) and `poon credit chain -limit 1` (its id, length and head). It links to its proofs on the Credits view, which now takes `?serial=` (and `series`) to fill in the forms that read one credit. Claim it shows while the chain has no credit entry. `unspent -serial` is no longer read.
  - Search with filters keeps its pool-wide reads, without links to the height pages that are gone.
  - `parity.mjs`: the `layers -entry` reason now says no screen runs it. The `address -credit-path` and `-from` reasons now say the History view reads them with no form line.
- **Open (rest of G9-14):** these reads are still pool-wide only, so on a credit-path node they print empty or zero:
  - In the Pools view: Holdings of a credit (`unspent -serial`), Where a payment stands (`tx`), Search with filters (`pending`, `unspent`, `history`) and the Followed pools panel's heights.
  - Source puts credit-path forms of `pools`, `unspent -serial`, `tx` and `pending` into Source R80 Part A. The GUI moves to them in the next GUI round.
- **Test:** `history.mjs` now builds pool 1 on the credit path: claims, `build credit`, and two pool entries, the second with a layer. It walks pools, a pool page and its paging, an off-path `-after`, both pool entries (with and without `after`), their layers, credit 6 and its link to the Credits view, a transaction and its settlement, the address read by credit with `-from` and a sample next and pending, and Find (a tid, an address, credits 2 and 99, a pending claim, and nothing). Each is compared with `poon`'s own reply.
- **Consensus:** none.

### D493. GUI round 16: G9-15 stays open, and R16 is not the milestone's last GUI round

- **Decision:** G9-15 closes after G9-14, so it stays open. The rest of G9-14 needs Source R80 Part A's credit-path reads (D492). The next GUI round moves the Pools view to them, closes G9-14 and G9-15, and is the milestone's last. GUI/Orange (cadence low) runs in that round's Part C, not in R16.
- **Consensus:** none.

### D494. GUI round 16: the Credits view takes a credit from the address bar

- **Decision:** `#/credits?serial=N[&series=S]` fills in the credit serial, and the series when given, on A credit and its proof, A credit's head proof, A credit's chain and What protects a payment. Nothing runs until a button is pressed, as with `#/wallet?claim=N`. The History view's credit screen links there.
- **Test:** `history.mjs` follows the link and sees the proof form's serial and its command line.
- **Consensus:** none.

### D506. GUI round 17: the GUI's last pool-wide reads move to the credit path (G9-14 done)

- **Decision:** every read the GUI runs is now on the credit path, using Source R80 A's forms (D500, D502). Every value is laid out as `poon` printed it.
  - **Pools view:**
    - Followed pools runs `poon pools -credit-path`: each pool's tip, height, weight and pending count.
    - Holdings of a credit runs `poon unspent -credit-path -serial N`.
    - Where a payment stands runs `poon tx -credit-path [-serial N] TID`. The credit serial is optional because the node finds the credit. It shows the settlement card and the reply.
  - **History view:**
    - The pools list joins `poon pools` (the pools followed and their credits) with each series' `poon pools -credit-path -limit 1024` (height, weight, pending), by pool number.
    - A pool's page lists its pending transactions by credit (`poon pending -credit-path -pool K`).
    - A credit's page lists who holds it (`poon unspent -credit-path`) and what is pending in it (`poon pending -credit-path -serial N`). Claim it shows only when its chain has no credit entry and nothing is pending.
    - The transaction screen is one `poon tx -credit-path` read: the decoded transaction, where it stands and what protects it. Its pool comes from `poon credit batch`, for the trail and the pool entry link. A tid the node does not hold says so. Links that know the credit pass `?serial=`.
    - The address screen runs `poon address` without `-credit-path`, which has read by credit by default since D501.
  - **Search with filters** lists, on the credit path: the pending transactions in a pool (`-pool`) or of a credit (`-serial`), a credit's unspent portions, or a page of the pools (`-from`, `-limit`, with Next pools). The pool-wide history page, its bars and the pool-wide filters are gone, and so is `historyPicture` in `watch.js`, which drew those bars.
  - `parity.mjs` drops the R80 terminal-only entries for these reads. The pool-wide view filters (`-address`, `-address-policy`, `-tid` and the like), `history -below` and `tx -in-serial` are terminal only now, because `poon` refuses them with `-credit-path` or S9-04 retires them.
- **G9-14 is done:** no form or read sends `-credit-path=false` or `-entry`, or reads a pool-wide-only field. Source/Grey can take S9-04 once GUI/White confirms.
- **Test:**
  - `history.mjs` checks the pools' credit-path columns against `poon pools -credit-path`, credit 6's holders against `poon unspent -credit-path`, credit 3's pending claim (and no Claim it), pool 0's pending table and its `serial` link, and the one `tx -credit-path` read with no pool-wide `tx` or separate settlement.
  - `watch.mjs` runs Search with filters (a pool's pending, the pools' pages with Next), Where a payment stands and Holdings of a credit on credit 7. A claim built pool-wide reads as not held.
  - `views.mjs` checks a serial's optional mark on Add a layer.
- **Consensus:** none.

### D507. GUI round 17: the Work and Pools defaults work on the credit path (S9-27)

- **Decision:** this follows Source R80 A's S9-27 (D503 to D505), where `poon build`, `poon work` and the grind jobs `tip` and `pending` work on the credit path by default and every level takes a tip target.
  - **Add a layer** (Pools view): with no level, the layer goes on the pool's selected pool entry, and the label now says so. With a level, Target is optional: left empty, it is the tip at that level (a credit entry's tip needs a credit serial).
  - **Build an entry** (Pools view) builds on the credit path: each credit's next credit entry, then the pool's next pool entry. Its Previous entry field (`-parent`) is gone, because `poon` now takes it only with `-pool-wide`. A pool entry built with no layer leads to Add a layer, as Build a pool entry does. Build a rival claim keeps its own Previous entry.
  - **The Work view's job forms:** `tip` and `pending` now run on the credit path over every followed pool, and their help says so. With a level, `tip` needs no pool id, so Pool id is no longer required.
  - `parity.mjs`: `build -parent` is terminal only with `-pool-wide`. Source added the `-pool-wide` entries on `build`, `work` and `grind`.
- **Test:**
  - `work.mjs` adds a pool-entry layer with no target (`poon work -pool K -level pool-entry`) and runs `poon grind run -level pool-entry -for 2s tip` with no pool id.
  - `views.mjs` checks that Build an entry has no Previous entry.
- **Consensus:** none.

### D508. GUI round 17: G9-15 closes; the address screen leaves the adding up to poon (GUI-044)

- **Decision:**
  - G9-15 is done. Each `gui/e2e/*.mjs` script passes against a build of `poon-gui`, and `parity.mjs` has no `LEFT_OUT` entry for a step 8 command that has a form (its stale checks, D485, pass).
  - The address screen reads `poon address -limit 4096` (poon's most) in one read. Blue's R16 fix (#923) instead read up to 16 pages and added up their balances and counts in the page. Now the Balance is `poon`'s own figure, and the GUI adds nothing up, as the GUI's rule asks. Blue's labels stay: past 4,096 credits, or on a `?from=` screen, the figures read "in the credits read" with where counting stopped, and Read the next credits.
- **Test:** `history.mjs` sees one address read with `-limit 4096`, the partial label on a reply with `next`, and the plain Balance without one.
- **Consensus:** none.

### D531. GUI round 19: the Batches table reads the credit-series names (C-G1, GC-02)

The Crypto view's Batches of a series table (`batchChain` in `views/crypto.js`) draws each batch's credits and pools from `start_credit_serial_id`/`end_credit_serial_id` and `start_pool_serial_id`/`end_pool_serial_id`, the names `series.Batch` and `poon batch new` print, and reads no `first_serial`, `last_serial`, `first_pool` or `last_pool`. `views.mjs` asserts each row against those names, `variable.mjs` asserts a filled row (credits 0 to 3, pool 0), and `lib.mjs`'s `OLD_NAMES` gains `first_pool` and `last_pool`. This meets GUI/White's R17 condition C-G1 once White confirms it; Source may then drop the old `batch list` names (Source CU-09). GUI only; no `poon` change.

### D532. GUI round 19: the watch check clicks a row's number, not its middle (GC-05)

`gui/e2e/watch.mjs:90` ("the watch has a stream") failed on every GitHub run (46756103355, 46770241129) and passed locally. The run's diagnostics showed every event stream closed while the watch job still ran, and a `poon tx -credit-path <tid>` read right after the test clicked the selected event's row: the click landed on the row's middle, which on the runner's fonts is the tid's "look up" link, so the page opened the History view and the Watch view closed its stream, as it should when left (GUI-008). The test now clicks the row's number cell and checks the page stays on Watch; the assertion prints the streams and jobs if it fails again. The GUI is unchanged. Test only.

### D533. GUI round 19: GUI records say Actions run (GC-06)

GitHub Actions run on each PR since 2026-12-01. GUI/White's checklist item 14 now says the `gui-e2e` scripts pass both locally and in the PR's Actions run, local checks still run before every merge, and a red GUI job is a finding to fix, never to skip. Each GUI colour fixed its own handover's line in the R18 warm-up. White's baseline gap G8 (release checks on CI) stays White's to restate. Records only.

### D534. GUI round 19: no Claim it when the pending read failed (GB-18, GC-16)

GUI/Red's R17 B note (#934): the History credit screen counted a failed `poon pending -credit-path -serial` read as an empty list and offered "Claim it ... nothing is pending in it". Now a failed read shows "Could not read what is pending in it." with poon's error under a "Pending (?)" heading, and Claim it is offered only when that read succeeded and was empty. Triage: in-round and taken into the clean up list as GC-16 (a wrong statement on screen, small). `history.mjs` fails the pending read and checks both. GUI only.

### D535. GUI round 19: Add a layer offers the batch level (GC-08)

Add a layer's Level select offers the level batch (`poon work -level batch -target ID`, D527): Target is a batch version id from Batches of a series with Versions, and no pool or serial. The form previews the line and `poon` refuses any other shape (a pool, a serial, no target), with its reason; the GUI checks nothing itself. `parity.mjs`'s `LEFT_OUT_CHOICES` is now empty, and `work.mjs` previews a batch layer line. GUI only.

### D548. GUI round 20: the Pools screen reads the followed series, then the credit path a page at a time (GC-04, GC-12)

The History view's Pools screen reads `poon series followed` for the series ids (or uses the one series the screen names), then `poon pools -credit-path -series S -limit 500`, whose rows carry each pool's credit range since Source CU-17 (#982), with its height, weight, pending count and `followed` mark. It shows the followed pools and reads no plain `poon pools`. Reads go one after another: the first page of the first series draws the table, and Show more reads the next page (`-from`) or the next series, never one read per series at once, so the person's jobs keep their place (ORANGE-032 P1 and P2). The cells are unchanged, with a Series column when two or more series are followed. `history.mjs` checks the two reads and, with two series stubbed, the series column, one credit-path read before the first rows and Show more reading the second series. GUI/Orange checks the numbers with its R17 probes in its low round. GUI only.

### D549. GUI round 20: the Bounty view shows each offer's level by poon's name (GC-13, GB-11, GB-09)

Your offers gains a level column and Offers from peers a level and an "on" (target) column, from each offer's `level_name` (Source CU-18: `batch`, `pool-entry`, `credit-entry`, `transaction`, `pool-wide`). The GUI maps no number: an offer with no `level_name` shows none. `qol.mjs` checks both tables. GB-09 (a release file read from `/dev/stdin`) is closed with no change: only the person at the keyboard can point `poon` at its own input, which it reads as given. GUI only.

### D550. GUI round 20: Add a layer at level batch hides Pool and serial (GC-17, Red R19 B note 1)

At level batch, Add a layer hides Pool and Credit serial (hidden fields are not sent) and the tip Target, and shows "Batch version id" (required; a batch has no tip). Switching back to another level shows Pool again with what it held. `work.mjs` checks the hidden fields and the line. GUI only.

### D551. GUI round 20: a batch version id copies whole (GC-18, Red R19 B note 2)

Batches of a series with Versions shows each version's batch id as other hashes are shown: cut on screen, whole in its title, and copied whole on a click, with a line saying so, so Add a layer at level batch gets an id `poon` takes. No link from the table fills another view's form. `variable.mjs` checks the title and the line. GUI only.

### D552. GUI round 20: the network badge reads `poon policy export -network` (GC-10, GB-16)

`network.js` runs `poon policy export -network` (D229) and shows poon's answer (`test`, `real`; `none` is unknown), instead of reading the whole policy and checking each series' test mark itself (ORANGE-032 P3: 24 B against 275 KB at 256 series). The `policy export` `network` LEFT_OUT entry stays with a true reason: parity sees forms, and the export forms write bundles. `network.mjs` checks that every network read is that line. GUI only.

### D553. GUI round 21: the Pools screen stops after four pages with no followed pool (GC-19, Red R20 B note)

`pools -credit-path` lists every pool of a series, followed or not, so a node that follows a few pools far into a large series could make a long run of reads to find them. One press of the Pools screen (opening it, or Show more) now reads at most four 500-pool pages that add no followed pool, then says how far it read ("No followed pool in the 2000 pools just read", with the series and pool reached), and Show more reads on. Reads still go one after another (D548). A `-followed` filter on `pools -credit-path` is asked of Source (White R20 S11, GB-22); with it the node would answer and the GUI only lay out. `history.mjs` stubs pages with no followed pool and sees four reads, the line, and four more on Show more. GUI only.

### D554. GUI round 21: the e2e old-name strip skips no reply (GC-03, GB-03)

`lib.mjs` held back from the strip any `/api/run` reply holding a whole number of 16 digits or more, since `JSON.parse` would round it. It now holds such numbers as text while the reply is rewritten and puts them back as printed (`rewriteNewNamesOnly`), so no reply is skipped and a view reading an old name in one fails its check. `qol.mjs` checks the rewrite on a reply with a 21-digit number. GB-04 (Watch stream and job output) and GB-05 (the list's twin, now that `watch.OldNames` is gone) close once Source prints no old name beside a new one (CU-09 and the `series info` pool rows): the strip then has nothing to take out. GUI e2e only.

### D555. GUI round 21: Build a rival claim on the credit path (GC-07)

Build a rival claim says what `poon claim -parent` builds since S9-28 (D522): a credit entry holding the claim and a pool entry naming it on the previous pool entry chosen (`before-claim`, `root` or a pool entry hash). Its field is "Previous pool entry", and its reply (a pending build: `credits`, `pool_entry`) leads to Add a layer, filled with the pool entry's hash, as Build an entry does (D507). `work.mjs` builds a rival claim of a claimed credit, types the seed in the masked field, and sees Add a layer filled with the hash the reply shows. The guide's rival claim steps match. GUI only.

### D556. GUI round 21: GB-17 is closed (GC-11)

GB-17 (`poon address -holdings 500`, ORANGE-029's GUI half) is closed with no change: GUI/Orange measured the address screen fine at 4,096 holdings (0.18 s, 1.3 MB, 500 rows drawn), and Show more past 500 would need a holdings offset that `poon` does not give. It reopens only if one address is seen to hold many portions per credit. Records only.

### D557. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D558. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D559. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D560. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D561. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D562. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D563. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D564. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D565. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D566. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D567. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D568. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D569. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D570. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D571. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D572. Unused (reserved for GUI clean-up rounds; released at the clean-up end)

GUI used D553 to D556 of its reservation. The rest is released unused (D596).

### D630. GUI round 24: the Work view shows a refused grind job (GO-04, GB-23)

- **Decision (GUI/Grey, GUI R24 A, 2026-12-04):** a node.json grind job this release refuses (an unknown key, level, target or hours form, D584, D589) already shows in the Work view's Jobs table as `poon grind jobs` prints it: id 0, state `refused` and `poon`'s reason. Its state now has the failed mark, not the ended one, and it has no Stop (it never runs). The Schedule table lists, under each job's target, the fields its columns do not hold, as printed: a level and pool id, or a key the release does not know (`newer_key 7`), so the refused row is told apart; a value JSON.parse could round is named only by its key (GUI-043). Remove works on that row as on any other. The Node view's Health check already drew doctor's `policy` warnings generically, and a schedule write `poon` refuses already showed `poon`'s error; `work.mjs` now checks all of these against a real node. The GUI decides nothing: `poon` names the refusal, its reason and the warning.
- **Consensus:** none. GUI only.

### D631. GUI round 24: GB-22 closes as not needed (GO-05)

- **Decision (GUI/Grey with the Source lead, GUI R23 warm-up, 2026-12-04):** Source plans no `-followed` filter on `poon pools`. `pools -credit-path` is gone and plain `poon pools` is the credit path. The Pools screen keeps D553's stop after four pages with no followed pool, and says how far it read. GB-22 closes with this reason. GO-06 is met too: Source closed ORANGE-033 P1, P2 and White's compat terms in R103 A as moot (D621, D623), so nothing goes to the Source lead.
- **Consensus:** none. Records only.
