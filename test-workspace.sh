#!/bin/bash
# Runs the tests of every module of the Go workspace (go.work).
# Arguments are passed on to go test, for example: ./test-workspace.sh -race
# pipefail makes a failing "go list" fail the script
# instead of silently testing nothing.
set -euo pipefail

go list -f '{{.Dir}}' -m | while read -r dir; do
	go test "$@" "$dir/..."
done
