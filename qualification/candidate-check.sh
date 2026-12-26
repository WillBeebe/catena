#!/usr/bin/env bash
# Generate and check a separate Catena candidate architecture profile without
# modifying historical QUALIFICATION.md or collection.json.
# Usage: bash qualification/candidate-check.sh <repos-parent-dir> <out-profile.json> [extra farisite flags...]
set -euo pipefail

if [ "$#" -lt 2 ]; then
  echo "usage: $0 <repos-parent-dir> <out-profile.json> [extra flags...]" >&2
  exit 2
fi

REPOS="$(cd "$1" && pwd)"
case "$2" in
  /*) OUT="$2" ;;
  *)  OUT="$(pwd)/$2" ;;
esac
shift 2

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

exec env GOWORK=off go run -C "$REPO_ROOT" -mod=readonly ./cmd/farisite candidate \
  -repo "$REPO_ROOT" \
  -repos "$REPOS" \
  -spec "$REPO_ROOT/qualification/candidate-spec.json" \
  -out "$OUT" \
  -check \
  "$@"
