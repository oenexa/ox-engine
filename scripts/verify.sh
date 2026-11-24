#!/usr/bin/env bash
set -euo pipefail

echo "==> [OX Engine] Running hermetic verification..."
go vet ./...
go test -v -race ./...
go build -o bin/ox ./cmd/ox
./bin/ox status
echo "==> [OX Engine] All checks PASSED."
