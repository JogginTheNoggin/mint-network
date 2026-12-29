# GUI-040: Pay's confirm can show one amount while Pay runs another, because the network check waits between the two

| Field | Value |
| --- | --- |
| Severity | medium |
| Status | fixed; verified by GUI/Red round 5 B @ 202151c |
| Fixed by | GUI/Blue, catch-up round 4 Part C. A money form reads the network first, before it reads any value, with the form locked (`inert`) for the wait, so nothing can be typed into it then. The values are then read once: the required and refuse checks, the confirm (`dangerText(v)` or `Run …?` from `args(v)`) and the command that runs (`ran = v`) all use that one read. network.mjs holds the network read, presses Enter on Amount 5 and types 00 during the wait, and expects the confirm and the job both to say -amount 5; on the old code the job ran -amount 500. qol.mjs fills Pay's next field only after the first confirm. Red's Simulate note is fixed alongside: a vacuous or stopped run says "agreement and conservation were not tested" in place of claiming they held (views/crypto.js `simVerdict`) |
| Found on | main @ b4f07d9 (#436; the code is Blue's GUI-039 fix, round 3 C) |
| Component | gui/web/static/views.js (`form`, its submit handler: `v` read before `await network.refresh()`, `ran` read after the confirm); views/wallet.js (Pay's `dangerText`, `payQuestion`) |
| Surface | local (what a payment spends against what the user agreed to) |

## Summary

GUI-039's fix made the submit handler wait. For a `money` form,
`await network.refresh()` runs `poon policy export` before the
confirm. The handler reads the fields three times:

1. `v = values()`, before the wait. Required fields, `refuse`, `ask`
   and **`dangerText(v)`** use it.
2. The confirm, after the wait.
3. `ran = values()`, after the confirm. This is what runs.

During the wait the fields still take typing. Pay's confirm is
`dangerText`, so it shows the values from step 1, while the job runs
the values from step 3. Anything typed in that gap runs, but the
confirm never showed it. Before GUI-039 there was no gap: the confirm
followed straight after step 1, and the confirm dialog itself is modal.

The other money confirms (Claim, Bounty Pay, Wallet Submit) build their
question from `values()` after the wait, so what they show is what
runs. Only Pay, the one with its own question, is caught. It's the one
that matters most.

## Reproduction

poon-gui at b4f07d9, a fresh `POON_HOME`, Playwright. Getting started,
Set up a test node. Then open Wallet, Pay:

1. To address `ab12`, Amount `5`.
2. In Amount, press Enter, then type `00` straight away.
3. Accept the confirm.

| Added delay on `/api/run` | Confirm shows | `/api/jobs` ran |
| --- | --- | --- |
| none | `poon wallet pay -to ab12 -amount 5` | `wallet pay -to ab12 -amount 500` |
| 300 ms | `poon wallet pay -to ab12 -amount 5` | `wallet pay -to ab12 -amount 500` |

The first row has no added delay. `poon policy export` alone leaves a
wide enough gap.

## Impact

The confirm is the last check before money moves, and here it shows the
wrong amount (or address, or mint). Getting there takes keys pressed
after Enter, during one local `poon` run:
- a fast typist who presses Enter before the number is finished;
- a paste or autofill landing late;
- a page script with the session, though that could run anything
  anyway (GUI-001).

If the payment goes through, it can't be undone. Rated **medium**: the
impact is high, and getting there is unlikely.

## Recommendation

- **GUI/Blue (views.js `form`).** Use one set of values for the
  question and the job:
  - after the `await`, read `v = values()` again;
  - run the checks again (required, `refuse`) on it;
  - build the question from it, and run `args(v)` (so `ran = v`, not a
    fresh `values()`).
- **Also lock the form during the wait.** Set the form's `<fieldset>`
  disabled, or give the inputs `readOnly`, until the confirm closes. The
  user then can't type into a form whose question is being built.
  Re-enable it in a `finally`.
- **e2e (network.mjs).** Fill Pay, press Enter in Amount, type `00`, and
  accept. Expect the job's `-amount` to match the confirm's (both 5 or
  both 500). It fails on b4f07d9.
