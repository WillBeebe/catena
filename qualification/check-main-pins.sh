#!/usr/bin/env bash
# Lightweight opt-in pre-merge / pre-push guard verifying that a repository's
# Go modules contain no replace directives, compile cleanly under GOWORK=off
# (catching references to unpublished sibling symbols before merging to main),
# and pass farisite check-gowork.
set -euo pipefail

usage() {
  cat >&2 <<'EOF'
Usage: check-main-pins.sh <repo-dir> [options]

Options:
  --goproxy <val>       GOPROXY value (default: off)
  --include-site        Also check site/ nested go.mod files
  --skip-gowork-lint    Skip farisite check-gowork
  --dry-run             Print modules and checks without running go build/test
  -h, --help            Show this help
EOF
}

if [[ $# -lt 1 ]]; then
  usage
  exit 2
fi
if [[ $1 == -h || $1 == --help ]]; then
  usage
  exit 0
fi

target_arg=$1
shift

goproxy="off"
include_site=0
skip_lint=0
dry_run=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --goproxy)
      [[ $# -ge 2 ]] || { echo "missing value for --goproxy" >&2; exit 2; }
      goproxy=$2; shift 2 ;;
    --goproxy=*)
      goproxy=${1#*=}; shift ;;
    --include-site)
      include_site=1; shift ;;
    --skip-gowork-lint)
      skip_lint=1; shift ;;
    --dry-run)
      dry_run=1; shift ;;
    -h|--help)
      usage; exit 0 ;;
    *)
      echo "unknown option: $1" >&2
      usage
      exit 2 ;;
  esac
done

[[ -d "$target_arg" ]] || { echo "repository directory does not exist: $target_arg" >&2; exit 2; }
target=$(cd "$target_arg" && pwd -P)

script_dir=$(cd "$(dirname "$0")" && pwd -P)
catena_root=$(cd "$script_dir/.." && pwd -P)

export GOWORK=off GOPROXY="$goproxy" GOTOOLCHAIN=local GOENV=off
export GOFLAGS='-mod=readonly -buildvcs=false'

mapfile -t go_mods < <(
  find "$target" -name 'go.mod' \
    -not -path '*/.git/*' \
    -not -path '*/vendor/*' \
    -not -path '*/node_modules/*' \
    -not -path '*/testdata/*' \
    -not -path '*/experiments/*' \
    -not -path '*/examples/*' \
    -not -path '*/tools/*' \
    -not -path '*/claude/*' \
    -not -path '*/apps/*' \
    | sort
)

checked=0
failed=0

for gm in "${go_mods[@]}"; do
  rel="${gm#"$target"/}"
  if [[ $include_site == 0 && "$rel" == site/* || $include_site == 0 && "$rel" == */site/* ]]; then
    continue
  fi
  mod_dir=$(dirname "$gm")
  checked=$((checked + 1))

  if [[ $dry_run == 1 ]]; then
    echo "check $rel: no-replace, GOWORK=off go build ./..., GOWORK=off go test -run='^$' ./..."
    continue
  fi

  echo "[check] $rel"
  if grep -Eq '^[[:space:]]*replace([[:space:]]|\()' "$gm"; then
    echo "FAIL  $rel: committed go.mod contains a replace directive" >&2
    failed=$((failed + 1))
    continue
  fi
  if ! (
    pkg_names=$(go -C "$mod_dir" list -f '{{.Name}}' ./...) || exit 1
    if [[ "$pkg_names" == "main" ]]; then
      b=$(mktemp -d) && trap 'rm -rf "$b"' EXIT && go -C "$mod_dir" build -o "$b/" ./...
    else
      # -o dir/ only links main packages (failing on library-only modules and
      # skipping unimported libraries); -o /dev/null builds all packages
      # without emitting binaries into cwd.
      go -C "$mod_dir" build -o /dev/null ./...
    fi
  ); then
    echo "FAIL  $rel: go build ./... failed with GOWORK=off GOPROXY=$goproxy" >&2
    failed=$((failed + 1))
    continue
  fi
  if ! go -C "$mod_dir" test -run='^$' ./...; then
    echo "FAIL  $rel: go test -run='^$' ./... failed with GOWORK=off GOPROXY=$goproxy" >&2
    failed=$((failed + 1))
    continue
  fi
  echo "PASS  $rel"
done

if [[ $checked == 0 ]]; then
  echo "no go.mod files found under $target" >&2
  exit 0
fi

if [[ $dry_run == 1 ]]; then
  if [[ $skip_lint == 0 ]]; then
    echo "check lint: GOWORK=off go -C $catena_root run -mod=readonly ./cmd/farisite check-gowork -dir $target"
  fi
  echo "Main-pin dry-run complete ($checked module(s))."
  exit 0
fi

if [[ $skip_lint == 0 ]]; then
  echo "[lint] farisite check-gowork -dir $target"
  if ! GOWORK=off GOPROXY=off go -C "$catena_root" run -mod=readonly ./cmd/farisite check-gowork -dir "$target"; then
    echo "FAIL  check-gowork found temp-dir go invocations without GOWORK=off" >&2
    failed=$((failed + 1))
  fi
fi

[[ $failed == 0 ]]
