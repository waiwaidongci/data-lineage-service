#!/usr/bin/env sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
exec go run "$ROOT/cmd/lineage-api" -config "$ROOT/configs/config.yaml"
