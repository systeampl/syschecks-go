#!/usr/bin/env bash
# Regenerate the Syschecks Go SDK from the curated OpenAPI spec (the source of
# truth in healtchecks/tools/openapi/syschecks-openapi.json).
#
#   1. oapi-codegen -> models/models.gen.go            (typed HTTP core + models)
#   2. genfacade    -> resources_gen.go, client_gen.go (fluent resource facade)
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SPEC="${1:-$ROOT/../healtchecks/tools/openapi/syschecks-openapi.json}"

if [[ ! -f "$SPEC" ]]; then
    echo "spec not found: $SPEC" >&2
    exit 1
fi

cd "$ROOT"

echo ">> core: oapi-codegen -> models/models.gen.go"
go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0 \
    -config scripts/oapi-config.yaml "$SPEC"

echo ">> facade: genfacade -> resources_gen.go, client_gen.go"
go run ./internal/cmd/genfacade "$SPEC" models/models.gen.go .

echo ">> done"
