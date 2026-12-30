#!/usr/bin/env bash
# Read-only, strictly GOWORK=off verifier for one or all Catena release waves.
# Computes wave order dynamically via farisite waves; never tags, commits, or pushes.
set -euo pipefail
umask 077

usage() {
  cat >&2 <<'EOF'
Usage: verify-wave.sh REPOS NEW_OUT <wave-num|all> [options]

Options:
  --module <rel-dir>        Restrict to a single module relative dir (e.g. fari/wire)
  --mode <compile|vet|test> Verification depth per module (default: vet)
  --goproxy <val>           GOPROXY value (default: off)
  --allow-dirty             Do not fail when a module's repo has uncommitted changes
  --allow-replace <csv>     Pass through to farisite waves -allow-replace
  --include-site            Include site/ modules (e.g. mater/site)
  --strict-pins             Pass -strict-pins to farisite waves
  --dry-run                 Print wave plan and exact commands without executing
  -h, --help                Show this help
EOF
}

if [[ $# -lt 3 ]]; then
  if [[ ${1:-} == -h || ${1:-} == --help ]]; then usage; exit 0; fi
  usage
  exit 2
fi

repos_arg=$1
out_arg=$2
wave_arg=$3
shift 3

if [[ "$wave_arg" != "all" && ! "$wave_arg" =~ ^[0-9]+$ ]]; then
  echo "invalid wave selector: $wave_arg (want integer or 'all')" >&2
  exit 2
fi

module_filter=""
mode="vet"
goproxy="off"
allow_dirty=0
allow_replace=""
include_site=0
strict_pins=0
dry_run=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --module)
      [[ $# -ge 2 ]] || { echo "missing value for --module" >&2; exit 2; }
      module_filter=$2; shift 2 ;;
    --module=*)
      module_filter=${1#*=}; shift ;;
    --mode)
      [[ $# -ge 2 ]] || { echo "missing value for --mode" >&2; exit 2; }
      mode=$2; shift 2 ;;
    --mode=*)
      mode=${1#*=}; shift ;;
    --goproxy)
      [[ $# -ge 2 ]] || { echo "missing value for --goproxy" >&2; exit 2; }
      goproxy=$2; shift 2 ;;
    --goproxy=*)
      goproxy=${1#*=}; shift ;;
    --allow-dirty)
      allow_dirty=1; shift ;;
    --allow-replace)
      [[ $# -ge 2 ]] || { echo "missing value for --allow-replace" >&2; exit 2; }
      allow_replace=$2; shift 2 ;;
    --allow-replace=*)
      allow_replace=${1#*=}; shift ;;
    --include-site)
      include_site=1; shift ;;
    --strict-pins)
      strict_pins=1; shift ;;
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

case "$mode" in
  compile|vet|test) ;;
  *) echo "unsupported --mode $mode (want compile, vet, or test)" >&2; exit 2 ;;
esac

[[ -d "$repos_arg" ]] || { echo "repos directory does not exist: $repos_arg" >&2; exit 2; }
repos=$(cd "$repos_arg" && pwd -P)
[[ ! -e "$out_arg" ]] || { echo "output path already exists: $out_arg" >&2; exit 2; }

script_dir=$(cd "$(dirname "$0")" && pwd -P)
repo_root=$(cd "$script_dir/.." && pwd -P)

mkdir -p "$(dirname "$out_arg")"
mkdir "$out_arg"
out=$(cd "$out_arg" && pwd -P)

export TMPDIR="${TMPDIR:-/tmp}"
export GOTMPDIR="$TMPDIR"
export GOWORK=off GOTOOLCHAIN=local GOENV=off
export GOPROXY="$goproxy"
export GOFLAGS='-mod=readonly -buildvcs=false -p=2'
export GOMAXPROCS="${GOMAXPROCS:-2}"

wave_args=(
  -repo "$repo_root"
  -repos "$repos"
  -format tsv
  -out-json "$out/waves.json"
  -check
)
if [[ -n "$allow_replace" ]]; then
  wave_args+=(-allow-replace "$allow_replace")
fi
if [[ $include_site == 1 ]]; then
  wave_args+=(-include-site)
fi
if [[ $strict_pins == 1 ]]; then
  wave_args+=(-strict-pins)
fi

waves_tsv="$out/waves.tsv"
GOWORK=off GOPROXY=off go -C "$repo_root" run -mod=readonly ./cmd/farisite waves "${wave_args[@]}" >"$waves_tsv"

echo "=== verify-wave.sh (GOWORK=off GOPROXY=$goproxy mode=$mode wave=$wave_arg) ===" | tee "$out/summary.txt"

matched=0
failed=0
passed=0

umask 022

while IFS=$'\t' read -r w is_hub repo rel_dir abs_dir mod_path tag_prefix ahead dirty rel_tag; do
  if [[ "$tag_prefix" == "-" ]]; then tag_prefix=""; fi
  if [[ "$rel_tag" == "-" ]]; then rel_tag=""; fi
  if [[ "$wave_arg" != "all" && "$w" != "$wave_arg" ]]; then
    continue
  fi
  if [[ -n "$module_filter" && "$rel_dir" != "$module_filter" ]]; then
    continue
  fi
  matched=$((matched + 1))

  tag_hint="${tag_prefix}vX.Y.Z"
  if [[ $dry_run == 1 ]]; then
    echo "step [W$w] $rel_dir ($mod_path) dirty=$dirty ahead=$ahead tag=${rel_tag:-untagged} next_tag_template=$tag_hint"
    continue
  fi

  if [[ $allow_dirty == 0 && "$dirty" != "0" ]]; then
    echo "FAIL  [W$w] $rel_dir: repo $repo has $dirty uncommitted change(s) (pass --allow-dirty to override)" | tee -a "$out/summary.txt"
    failed=$((failed + 1))
    continue
  fi

  slug="${rel_dir//\//__}"
  log="$out/${slug}.log"
  echo "[run] [W$w] $rel_dir ($mode)"
  if (
    echo "=== [W$w] $rel_dir ($mod_path) ==="
    go -C "$abs_dir" list -m -json all >"$out/mods-${slug}.json" || exit 1
    go -C "$abs_dir" list -m -f '{{.Path}} {{.Version}}{{if .Replace}} REPLACED{{end}}' all >"$out/mods-${slug}.txt" || exit 1
    if grep -q ' REPLACED$' "$out/mods-${slug}.txt"; then
      echo "ERROR: resolved module list contains replace directives:"
      grep ' REPLACED$' "$out/mods-${slug}.txt"
      exit 1
    fi
    expanded=$(go -C "$abs_dir" list ./...) || exit 1
    if [[ -z "$expanded" ]]; then
      echo "ERROR: pattern ./... in $rel_dir expanded to zero packages"
      exit 1
    fi
    pkg_names=$(go -C "$abs_dir" list -f '{{.Name}}' ./...) || exit 1
    if [[ "$pkg_names" == "main" ]]; then
      b=$(mktemp -d) && trap 'rm -rf "$b"' EXIT && go -C "$abs_dir" build -o "$b/" ./... || exit 1
    else
      # -o dir/ only links main packages (failing on library-only modules and
      # skipping unimported libraries); -o /dev/null builds all packages
      # without emitting binaries into cwd.
      go -C "$abs_dir" build -o /dev/null ./... || exit 1
    fi
    go -C "$abs_dir" test -run='^$' ./... || exit 1
    if [[ "$mode" == "vet" || "$mode" == "test" ]]; then
      go -C "$abs_dir" vet ./... || exit 1
    fi
    if [[ "$mode" == "test" ]]; then
      go -C "$abs_dir" test -race -count=1 -timeout=20m ./... || exit 1
    fi
  ) >"$log" 2>&1; then
    echo "PASS  [W$w] $rel_dir (manual tag template: git -C $repo tag -a $tag_hint -m 'Release $tag_hint')" | tee -a "$out/summary.txt"
    passed=$((passed + 1))
  else
    echo "FAIL  [W$w] $rel_dir (see $log)" | tee -a "$out/summary.txt"
    tail -n 25 "$log" >&2
    failed=$((failed + 1))
  fi
done <"$waves_tsv"

if [[ $matched == 0 ]]; then
  echo "no modules matched wave=$wave_arg module=$module_filter" >&2
  exit 2
fi

if [[ $dry_run == 1 ]]; then
  echo "Wave dry-run complete ($matched module(s))."
  exit 0
fi

echo "Summary: passed=$passed failed=$failed matched=$matched (logs: $out)" | tee -a "$out/summary.txt"
[[ $failed == 0 ]]
