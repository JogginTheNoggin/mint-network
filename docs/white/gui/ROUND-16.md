# GUI White review, Round 16

## Summary

Base reviewed: `main` @ `cbede24` (#922, GUI R16 A: G9-14 in part,
D492 to D494). Also read: GUI/Red's #916 (GUI-044, low, in-round;
GUI-043 verified) and GUI/Blue's fix #923 (Part C). Part D ran beside
Part C.

Items: 3. Suggest change: 0. Release blockers: 0 new. **What #922
delivers is confirmed** (the History view on the credit path), together
with Blue's GUI-044 fix (#923), which must merge with it. G9-14 is
**partly** done and G9-15 stays open (D493): both wait on Source R80 A's
credit-path `pools`, `unspent`, `tx` and `pending`. The milestone is not
confirmed this round.

**For Source:**

- **`poon address` may now default to the credit path.** The GUI's only
  `poon address` call (History's address screen) passes `-credit-path`
  itself, so the flip changes nothing it reads. Condition: `poon address`
  keeps accepting `-credit-path` (as a no-op, or with a deprecation
  warning) until GUI/White confirms the GUI has dropped it; removing the
  flag in the same change would break that screen.
- **`poon layers -entry` may now be retired.** No GUI screen runs it
  (History's pool entry reads `poon layers -level pool-entry`); parity
  keeps it only as a terminal-only entry naming S9-04.
- **Not yet:** the pool-wide `poon pools`, `unspent`, `tx` and `pending`
  stay in GUI use (Pools view's Holdings of a credit, Where a payment
  stands, Search with filters) until G9-14's rest in GUI R17 A, after
  Source R80 A.

| Item | Verdict |
| --- | --- |
| #922 G9-14 in part (History view on the credit path) | clear, with #923 |
| #916 Red, GUI-044 | agreed |
| #923 Blue, GUI-044 fix | clear with notes (S9) |

## What White checked

- GUI checks, local (Actions have no runner), on `main` and again on
  `main` with #923 merged: `go -C gui vet ./...` and `go -C gui test
  -count=1 ./...` pass; Windows and macOS builds and `go test ./pkg/cli
  -run Doc` pass (on `main`); all twelve gui-e2e scripts pass against a
  build both times (`history.mjs` rewritten for the credit path).
- `poon address` callers: only `history.js` (`address -credit-path`);
  `wallet address` is a different command. `-entry`: no form or read in
  `gui/web/static` sends it.
- No divergence (#922): each History screen runs one `poon` read
  (`history -credit-path`, `layers -level pool-entry`, `credit batch`,
  `credit chain`, `settlement`, `address -credit-path`) and lays it out.
  Link parameters go in as single arguments after the GUI's own flags
  (Red).
- Compatibility: History links (`#/history?...`) change shape; they are
  in-page addresses, not stored, so an old bookmark shows a screen or a
  "not found", never an error (line 8). The Credits view gains
  `?serial=`. No storage key, `/api/` path, server or packaging change.
  Page bytes +14% (397 KB against 348 KB), under Orange's 25%.

## Items

### #922 G9-14 in part (D492 to D494)

Verdict: clear, with #923. **Confirmed for what it delivers**: Pools, a
pool, a pool entry, a credit and an address read the credit path, and no
screen runs `layers -entry`. A transaction is still decoded with `poon
tx` (pool-wide) and its standing comes from `poon settlement`.

### #916 Red, GUI-044

Agreed: low, in-round. The address screen showed one page's sum as
Balance.

### #923 Blue, GUI-044 fix

Verdict: clear with notes. The screen now follows `next` for up to 16
pages (4,096 credits) and adds them up (as BigInt), and labels any
partial figure "in the credits read" with where counting stopped; `?from=`
pages say what they leave out. `history.mjs` covers both.

**S9 (backlog, for Source through GUI/Grey):** the sum is GUI
arithmetic over separate reads, which can straddle a change on the node
between pages. Ask Source for `poon address -credit-path` to print the
address's whole balance and holdings count (or an `-all` that walks the
pages itself), so the GUI adds nothing; then the screen shows that field
and keeps paging only for the per-credit table. Not wrong today: the
labels say exactly what was counted.

Merge note: #923 carries Red's GUI-044 file, as #898 and #918 did, so
merge it alone rather than after #916.

## GUI list and milestone

14 of 16 done (G9-14 in part). Next: GUI R17 A takes G9-14's rest on
Source R80 A's reads and closes G9-15; that round is the milestone's
last, with GUI/Orange in Part C and White's milestone confirmation in
Part D (all e2e scripts, the parity list with no step 8 `LEFT_OUT` entry
that has a form).

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `cbede24` with #923 |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (merge #923 alone; S9); the coordinator (Source may flip `poon
address` keeping `-credit-path` accepted, and retire `layers -entry`;
the pool-wide `pools`, `unspent`, `tx`, `pending` stay until GUI R17).
