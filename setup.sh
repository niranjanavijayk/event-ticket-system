#!/usr/bin/env sh
# One-time setup: download dependencies, generate Ent code, run unit tests.
set -e
go get entgo.io/ent/cmd/ent@v0.14.4
go generate ./ent
go mod tidy
go build ./...
go test ./...
echo "Setup complete. Start the API with: go run ./cmd/server"
