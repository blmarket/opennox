#!/usr/bin/env bash
set -e
cd "$(dirname "$0")"
go run ./internal/noxbuild
go run ./internal/noxbuild opennox-replay
