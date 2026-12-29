#!/usr/bin/env bash
# checks.sh runs the steps of .github/workflows/ci.yml on this machine, in
# the same order and with the same commands, and writes one summary line per
# step. It is the local mirror of CI that Grey, the lanes and Black use
# before merging (CU-05).
#
# Usage: scripts/checks.sh [-skip-long] [-only-long] <logdir>
#
#   (no flag)    every step, the long step included (heavier history set,
#                C43_BARE=100000, S924_ALL=1), as CI runs them
#   -skip-long   every step but the long one (a lane's quick pass)
#   -only-long   only the long step (Black's Part D run)
#
# Each step's output goes to <logdir>/<step>.log and one line per step
# (name, ok or FAIL, seconds) to <logdir>/summary. Every step runs even
# after an earlier one fails; the script exits non-zero if any failed.
#
# Each step's commands are copied line for line from ci.yml; the test
# TestDocsChecksScriptMirrorsCI in pkg/cli fails when ci.yml gains a run
# step, or a line in one, that this script lacks. The one local change: the
# browser step uses an already installed Playwright when there is one
# (linked into $RUNNER_TEMP/node_modules) and runs CI's install otherwise.
#
# $RUNNER_TEMP is a fresh directory from mktemp -d, removed at the end.
set -u

long=both
while [ $# -gt 0 ]; do
	case "$1" in
	-skip-long) long=skip ;;
	-only-long) long=only ;;
	-h | -help | --help)
		sed -n '2,23p' "$0" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	-*)
		echo "checks.sh: unknown flag $1" >&2
		exit 2
		;;
	*) break ;;
	esac
	shift
done
if [ $# -ne 1 ]; then
	echo "usage: scripts/checks.sh [-skip-long] [-only-long] <logdir>" >&2
	exit 2
fi

mkdir -p "$1" || exit 2
logdir=$(cd "$1" && pwd)
repo=$(cd "$(dirname "$0")/.." && pwd)
RUNNER_TEMP=$(mktemp -d)
export RUNNER_TEMP
trap 'rm -rf "$RUNNER_TEMP"' EXIT
: >"$logdir/summary"
failed=0

# step NAME [long] runs the commands on its standard input from the repo
# root with bash -e, as a ci.yml run step does.
step() {
	local name=$1 kind=${2:-} script start result file
	script=$(cat)
	if [ "$kind" = long ] && [ "$long" = skip ]; then return; fi
	if [ "$kind" != long ] && [ "$long" = only ]; then return; fi
	file=$(printf '%s' "$name" | tr -c 'A-Za-z0-9\n' '-' | tr -s '-')
	start=$(date +%s)
	echo "== $name" >&2
	if (cd "$repo" && bash -e -c "$script") >"$logdir/$file.log" 2>&1; then
		result=ok
	else
		result=FAIL
		failed=1
	fi
	printf '%-45s %-4s %6ss\n' "$name" "$result" "$(($(date +%s) - start))" | tee -a "$logdir/summary" >&2
}

# Job "test".

step gofmt <<'EOF'
out=$(gofmt -l .)
if [ -n "$out" ]; then echo "Run gofmt on:"; echo "$out"; exit 1; fi
EOF

step vet <<'EOF'
go vet ./...
EOF

step build <<'EOF'
go build ./...
EOF

step cross-build <<'EOF'
GOOS=windows GOARCH=amd64 go build ./...
GOOS=darwin GOARCH=arm64 go build ./...
EOF

step test <<'EOF'
go test -race -count=1 -timeout 20m ./...
EOF

step gui <<'EOF'
go -C gui vet ./...
go -C gui test -race -count=1 ./...
GOOS=windows GOARCH=amd64 go -C gui build ./...
GOOS=darwin GOARCH=arm64 go -C gui build ./...
EOF

step "heavier history, large items and long runs" long <<'EOF'
C43_BARE=100000 go test -count=1 -timeout 30m -run 'TestC43EmptyNodeTakesAHundredThousandBareRun$' ./pkg/p2p
S924_ALL=1 go test -count=1 -timeout 40m -run 'TestS924WholeStep$' ./pkg/cli
EOF

step demo <<'EOF'
go run ./cmd/poon demo -quiet
EOF

step fuzz <<'EOF'
FUZZTIME=5s ./scripts/fuzz.sh
EOF

step "release build" <<'EOF'
DIST="$RUNNER_TEMP/dist" ./scripts/release.sh 0.0.0-ci
EOF

# Job "gui-e2e".

step browser <<'EOF'
global=$(npm root -g 2>/dev/null || true)
if [ -n "$global" ] && NODE_PATH="$global" node -e "require('playwright')" 2>/dev/null; then
  ln -sfn "$global" "$RUNNER_TEMP/node_modules"
  echo "using the installed Playwright in $global"
else
cd "$RUNNER_TEMP" && npm init -y >/dev/null && npm install playwright@1.63.0
npx playwright install --with-deps chromium
fi
EOF

step "end to end" <<'EOF'
go -C gui build -o "$RUNNER_TEMP/poon-gui" ./cmd/poon-gui
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/terminal.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/views.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/qol.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/watch.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/viewonly.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/bounds.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/work.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/streams.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/parity.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/variable.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/network.mjs "$RUNNER_TEMP/poon-gui"
NODE_PATH="$RUNNER_TEMP/node_modules" node gui/e2e/history.mjs "$RUNNER_TEMP/poon-gui"
EOF

if [ "$failed" -ne 0 ]; then
	echo "checks.sh: some steps failed; see $logdir/summary" >&2
	exit 1
fi
echo "checks.sh: every step passed" >&2
