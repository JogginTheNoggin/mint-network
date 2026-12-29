# RED-144: `init -force` keeps only one backup, which the next `-force` overwrites, and it writes through a symlink at `node.json.bak`

| Field | Value |
| --- | --- |
| Severity | Low (the symlink needs write access to the policy folder; the overwrite needs two `-force` in a row, which is how a typo gets fixed) |
| Status | fixed |
| Found | Source Round 48 Part B, on `main` @ `3887505` (D222: `keepOld` in `pkg/cli/node.go`) |
| Area | `pkg/cli/node.go` |
| Fixed by | n/a |
| Fixed by | `claude/project-thread-ggo8dt` @ 8147b82 (BLUE-049) |
| For Black | Not a rule. |

## What is wrong

`keepOld` writes the old `node.json` to `node.json.bak` with `os.WriteFile`:

1. There is one slot. A second `init -force` copies the first one's result over the backup, so the settings that the backup was made to save are gone. For example, `init -force -peer X` by mistake, then `init -force -peer Y` to fix it.
2. `os.WriteFile` follows a symlink at `node.json.bak` and truncates its target, which can be anywhere the user can write. It also keeps an existing file's mode.

## How I checked it

```
poon init -root R -peer 10.9.9.9:7733
poon init -root R -force -peer 10.0.0.1:7733   -> .bak holds 10.9.9.9 (1)
poon init -root R -force                       -> .bak holds 10.0.0.1's file; 10.9.9.9 gone (0)

ln -s OUTSIDE/target.txt R/policies/default/node.json.bak
poon init -root R -force                       -> OUTSIDE/target.txt now holds the old node.json
```

## Suggested fix (Blue's call)

- Do not overwrite an existing backup: write `node.json.bak.<time>` (or `.bak.1`, `.bak.2`, keeping a few), or keep the first `.bak` and say it was kept.
- Refuse a symlink or other non-regular file at the backup path (`Lstat`), and write through a temporary file in the same folder with `O_EXCL` and 0600, then rename.

## Resolution

Fixed in BLUE-049 (D224). `init -force` writes the copy to the first free name of `node.json.bak`, `node.json.bak.1` ... `node.json.bak.99`, created with `O_EXCL` and 0600, so a backup is never overwritten and a symlink (or anything else) at a name is taken as used and never written through. `TestBlue049BackupsKept` replays the finding.
