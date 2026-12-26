#!/usr/bin/env bash
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."

if (( $# > 1 )) || [[ $# == 1 && ! $1 =~ ^--repeat-each=[1-9][0-9]*$ ]]; then
    echo "Usage: bash scripts/check-ci.sh [--repeat-each=N] (N must be a positive integer)" >&2
    exit 2
fi

export GOWORK=off GOFLAGS=-mod=readonly
go version
go mod tidy -diff
go mod verify
go test -race ./...
go vet ./...
go build ./...

bash scripts/test-e2e.sh "$@"
