# How to run, stop and update the node

## Summary

Start the node with `poon node` and stop it with Ctrl-C. Run it in the
background or at boot with a service (systemd on Linux, launchd on macOS,
Task Scheduler on Windows). Apply changes to `node.json` with
`poon reload`. To update, stop the node, replace the `poon` binary and
start it again.

## Contents

- [Start and stop](#start-and-stop)
- [Run it in the background (Linux, systemd)](#run-it-in-the-background-linux-systemd)
- [Run it at login (macOS, Windows)](#run-it-at-login-macos-windows)
- [Logs](#logs)
- [Apply changes without a restart](#apply-changes-without-a-restart)
- [What happens on a restart](#what-happens-on-a-restart)
- [Update to a new release](#update-to-a-new-release)
- [View-only mode](#view-only-mode)
- [Memory, disk and open files](#memory-disk-and-open-files)

## Start and stop

```sh
poon node
```

runs the node until you press Ctrl-C (or send it SIGTERM). It saves its
state and exits. Only one node can use a data folder at
a time; a second one stops with "data directory in use".

## Run it in the background (Linux, systemd)

Save this as `~/.config/systemd/user/poon.service` (change the path to
where `poon` is):

```ini
[Unit]
Description=poon node
After=network-online.target

[Service]
ExecStart=%h/.local/bin/poon node
ExecReload=/bin/kill -HUP $MAINPID
Restart=on-failure
LimitNOFILE=65536

[Install]
WantedBy=default.target
```

then:

```sh
systemctl --user daemon-reload
systemctl --user enable --now poon     # start now and at login
loginctl enable-linger "$USER"         # keep it running when you log out
journalctl --user -u poon -f           # its log
systemctl --user stop poon
```

`LimitNOFILE` matters when you follow many pools: each pool keeps a file
open.

## Run it at login (macOS, Windows)

**macOS.** Save as `~/Library/LaunchAgents/org.poon.node.plist` (with
your user name in the paths), then `launchctl load
~/Library/LaunchAgents/org.poon.node.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>Label</key><string>org.poon.node</string>
  <key>ProgramArguments</key><array>
    <string>/Users/YOU/.local/bin/poon</string><string>node</string>
  </array>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>StandardErrorPath</key><string>/Users/YOU/.poon/node.log</string>
</dict></plist>
```

**Windows.** In Task Scheduler, create a task that runs at log on, with
the program `C:\Users\YOU\bin\poon.exe` and the argument `node`. Or keep a
PowerShell window open with `poon node` in it.

## Logs

The node logs to standard error. Choose how much and in what form in
`node.json` (`log.level`: `debug`, `info`, `warn`, `error`; `log.format`:
`plain`, `text`, `json`), or for one run:

```sh
poon node -log-level debug -log-format json
```

## Apply changes without a restart

Most changes apply at once:

- `poon follow`, `poon unfollow`, `poon peer ...` and `poon grind
  schedule ...` act on the running node.
- `poon policy limits -set NAME=VALUE` changes a limit; some apply in
  place, the others by a reload the command does for you.
- After editing `node.json` by hand, run `poon reload` (or send the node
  SIGHUP). A file with a mistake is refused and the node keeps running on
  the old one; `poon doctor` says what is wrong.

## What happens on a restart

The node reads its histories back from disk, checking every record again.
Then it catches up from its peers. `poon pools` shows the same tips and
weights as before. A file damaged by a crash loses at most its last
record.

## Update to a new release

1. Download and check the new archive ([Start here](1-start-here.md#1-download)).
2. Stop the node.
3. Replace the `poon` binary with the new one.
4. Start the node and run `poon doctor`.

`poon version` shows the release; `poon doctor`'s `release` line warns
when the running node and the `poon` command are different releases.
Read the release notes first: they say when a release changes anything
you must act on.

Settings files keep fields that a newer release added, so you can go
back one release and forward again without losing them.

## View-only mode

Set `POON_VIEW_ONLY=1` in the environment of the commands (not the node)
to allow only reading: views work, and nothing can pay, change the node
policy or start grinding. `rpc.view-token` in the data folder gives the
same read-only access to tools you don't fully trust.

## Memory, disk and open files

- Following fewer pools is the best way to use less of everything:
  [How to choose what your node follows](4-how-to-follow-credits.md).
- `poon doctor` warns when the open file limit is too low for the pools
  you follow. Raise it with `ulimit -n 65536` before `poon node`, or
  `LimitNOFILE=` in a systemd service.
