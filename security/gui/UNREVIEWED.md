# GUI changes not yet reviewed

## Summary

The GUI changes merged to `main` that one or more GUI review teams (Red,
Orange, White) have not looked at yet, with where to start. It is for
those teams to judge, when they are next called in, what needs testing
or review; it does not require any of them to act. GUI/Grey adds a row
with every merge that changes code or behaviour outside a round, and
clears a team's cell when that team's review of it merges. Black does
not review the GUI, so it has no column. The Source list is
`security/source/UNREVIEWED.md`.

## How to read it

- **open**: that team has not reviewed the change. **n/a**: nothing for
  that team (White: no release, compatibility or file form involved; Red
  and Orange: docs only).
- **Start here** names the files and questions most worth a first look.
- When a review merges, its PR goes in the cell. A row whose cells are
  all reviewed or n/a is removed.

## Open

| Change | PR | Merged | Red | Orange | White | Start here |
| --- | --- | --- | --- | --- | --- | --- |
| GUI user guide: `docs/guide/gui/` and the shared `docs/guide/index.md` | #381 | 2026-11-06 | n/a | n/a | dated 2026-12-02: waits on the release milestone (archive names, S6/W-37 Linux build, signatures are not final); White checks it with G7/G8 at the tag | White: do the download, checksum and update steps match what a release ships (archive names, Linux `poon-gui` now dynamic per W-37/S6, signatures)? Docs only; `TestDocsNameRealCommands` checks every command in it |
