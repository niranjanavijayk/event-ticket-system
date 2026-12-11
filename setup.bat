@echo off
REM One-time setup: download dependencies, generate Ent code, run unit tests.
go get entgo.io/ent/cmd/ent@v0.14.4 || exit /b 1
go generate ./ent || exit /b 1
go mod tidy || exit /b 1
go build ./... || exit /b 1
go test ./... || exit /b 1
echo Setup complete. Start the API with: go run ./cmd/server
