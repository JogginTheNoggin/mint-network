# GUI White review, Round 10

## Summary

Base reviewed: `main` @ `1a8212a` (#891, GUI R10 A: G9-10 D462, G9-12
D463, GB-06 to GB-08 D464). Also read: GUI/Red's #892 (docs only, no
finding; GB-01 and GB-06 to GB-08 verified). No Part C this round.

Items: 4. Suggest change: 0. Release blockers: 0 new. **G9-10 and G9-12
are confirmed.**

| Item | Verdict |
| --- | --- |
| #891 G9-10 (series new with every field, GB-01) | clear |
| #891 G9-12 (follow by batch) | clear |
| #891 GB-06 to GB-08 (batch id, refuse `-`, exact serials) | clear |
| #892 Red (docs) | clear |

## What White checked

- GUI checks on `1a8212a`, local (Actions have no runner): `go -C gui
  vet ./...` and `go -C gui test -count=1 ./...` pass; Windows and macOS
  builds pass; all twelve gui-e2e scripts pass against a build
  (terminal, views, qol, watch, viewonly, bounds, work, streams, parity,
  variable, network, history).
- No divergence: both strength floors and `-batch` go to `poon` as flag
  values and `poon` checks them; the GUI decides no series rule. The
  `shown()` change only hides fields whose parent is hidden, so a form
  never sends a flag the person cannot see; it sends nothing new.
- Parity: `flagsOf` now reads `-flag=value` as that flag. That makes the
  check stricter, not looser (`-open=false` used to count as an unknown
  token and needed a `LEFT_OUT` entry). `series new`, `follow` and
  `unfollow` have no `LEFT_OUT` entry left.
- Compatibility: browser storage, `/api/` paths and shapes, the server
  and packaging are unchanged (checklist lines 8 to 13). Follows by
  batch are written to `node.json` by `poon`, so their file
  compatibility is Source/White's (line 17); `poon follow -batch` is
  from Source Round 56 (D349). CHANGELOG and FEATURES are updated.

## Items

### G9-10 (#891, D462): new series with every field

Verdict: clear. **Confirmed.** Done test met: `series new` has no
`LEFT_OUT` entry in `parity.mjs`. GB-01 (Red R8 note 1) is fixed for
every form, not only New series: clearing Issuer drops both `-closed`
and `-open=false` (`views.mjs`).

### G9-12 (#891, D463): follow by batch

Verdict: clear. **Confirmed.** Done test met: `follow` and `unfollow`
have no `LEFT_OUT` entry; `variable.mjs` follows batch 0 with Replace on
a running node and reads `batches: [0]` back.

### GB-06 to GB-08 (#891, D464)

Verdict: clear. Sign holds the saved batch and the release to the
previewed `batch_id`, which covers every field; Saved batch file
refuses `-`; batch reads use `parseJSON`, so serials above 2^53 compare
exactly. Red's new note (`/dev/stdin` gets round the `-` refusal) is
agreed as a backlog item at most: only the person at the keyboard can
do it to themselves.

### #892 GUI/Red, Part B

Verdict: clear. Docs only (Red's handover note).

## GUI list

7 of 16 done (G9-01 to G9-04, G9-09, G9-10, G9-12). For Source: nothing
new unlocks this round. S9-03's old `series` subcommands were unlocked
by G9-09 (R9 D); `-entry` still waits on G9-11.

## Open release items (GUI)

| Item | State |
| --- | --- |
| S6 / W-37: Linux poon-gui is dynamic (glibc) | Before the tag; follows Source's pick |
| W-38: third-party licences in poon-gui archives | At tag time, with Source |
| G8: GUI check set run on the tagged commit | At tag time; all twelve scripts pass on `1a8212a` |
| G7: GUI group under the version in CHANGELOG | At tag time |

## Handed to

GUI/Grey (Red's `/dev/stdin` note, if wanted); the coordinator (G9-10
and G9-12 confirmed).
