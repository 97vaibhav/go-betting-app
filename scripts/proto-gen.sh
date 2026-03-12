#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$PROJECT_ROOT"

if ! command -v buf &> /dev/null; then
  echo "Error: buf is not installed. Install it from https://buf.build/docs/installation"
  exit 1
fi

echo "Cleaning generated code..."
rm -rf gen/go

echo "Linting proto files..."
buf lint

echo "Generating Go code from proto definitions..."
buf generate

echo "Proto generation complete. Output in gen/go/"
