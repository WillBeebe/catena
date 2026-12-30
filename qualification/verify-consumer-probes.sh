#!/usr/bin/env bash
# Run curated consumer contract suites against a temporary, use-only probe.work
# built from sibling checkouts. Useful before tagging a provider to catch
# cross-repo semantic breaks early; NOT a substitute for GOWORK=off published-pin
# verification.
set -euo pipefail
umask 077

usage() {
  cat >&2 <<'EOF'
Usage: verify-consumer-probes.sh REPOS NEW_OUT [options]

Options:
  --providers <csv|all>             Provider repos/modules to probe (default: all)
  --suites <csv>                    Optional comma-separated suite IDs to run
  --include-transitive <auto|true|false>
                                    Include transitive sibling modules in probe.work (default: auto)
  --include-clean                   Also include clean sibling modules already pinned at HEAD
  --spec <path>                     Path to consumer-probes.json
  --no-race                         Disable -race for faster local iteration
  --fail-fast                       Stop immediately on the first failing suite
  --skip-gowork-lint                Skip farisite check-gowork on selected suite packages
  --allow-empty                     Exit 0 when zero suites match (default: fail closed)
  --dry-run                         Generate probe.work and print plan without running tests
  -h, --help                        Show this help
EOF
}

if [[ $# -lt 2 ]]; then
  usage
  exit 2
fi

if [[ $1 == -h || $1 == --help ]]; then
  usage
  exit 0
fi

repos_arg=$1
out_arg=$2
shift 2

providers="all"
suites=""
include_transitive="auto"
include_clean=0
spec_path=""
use_race=1
fail_fast=0
skip_lint=0
allow_empty=0
dry_run=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --providers)
      [[ $# -ge 2 ]] || { echo "missing value for --providers" >&2; exit 2; }
      providers=$2; shift 2 ;;
    --providers=*)
      providers=${1#*=}; shift ;;
    --suites)
      [[ $# -ge 2 ]] || { echo "missing value for --suites" >&2; exit 2; }
      suites=$2; shift 2 ;;
    --suites=*)
      suites=${1#*=}; shift ;;
    --include-transitive)
      [[ $# -ge 2 ]] || { echo "missing value for --include-transitive" >&2; exit 2; }
      include_transitive=$2; shift 2 ;;
    --include-transitive=*)
      include_transitive=${1#*=}; shift ;;
    --include-clean)
      include_clean=1; shift ;;
    --spec)
      [[ $# -ge 2 ]] || { echo "missing value for --spec" >&2; exit 2; }
      spec_path=$2; shift 2 ;;
    --spec=*)
      spec_path=${1#*=}; shift ;;
    --no-race)
      use_race=0; shift ;;
    --fail-fast)
      fail_fast=1; shift ;;
    --skip-gowork-lint)
      skip_lint=1; shift ;;
    --allow-empty)
      allow_empty=1; shift ;;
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

[[ -d "$repos_arg" ]] || { echo "repos directory does not exist: $repos_arg" >&2; exit 2; }
repos=$(cd "$repos_arg" && pwd -P)
[[ ! -e "$out_arg" ]] || { echo "output path already exists: $out_arg" >&2; exit 2; }

script_dir=$(cd "$(dirname "$0")" && pwd -P)
repo_root=$(cd "$script_dir/.." && pwd -P)
if [[ -z "$spec_path" ]]; then
  spec_path="$script_dir/consumer-probes.json"
fi

mkdir -p "$(dirname "$out_arg")"
mkdir "$out_arg"
out=$(cd "$out_arg" && pwd -P)

# Keep TMPDIR/GOTMPDIR short for Unix socket sun_path limits and outside git repos.
export TMPDIR="${TMPDIR:-/tmp}"
export GOTMPDIR="$TMPDIR"
export GOPROXY=off GOTOOLCHAIN=local GOENV=off
export GOMAXPROCS="${GOMAXPROCS:-4}"
go_build_p="${GO_BUILD_P:-$GOMAXPROCS}"
export GOFLAGS="-mod=readonly -buildvcs=false -p=${go_build_p}"

probe_work="$out/probe.work"
probe_json="$out/probe-plan.json"
probe_tsv="$out/probe-plan.tsv"
summary="$out/summary.txt"

probe_args=(
  -repo "$repo_root"
  -repos "$repos"
  -spec "$spec_path"
  -providers "$providers"
  -include-transitive "$include_transitive"
  -out-work "$probe_work"
  -out-json "$probe_json"
  -format tsv
)
if [[ -n "$suites" ]]; then
  probe_args+=(-suites "$suites")
fi
if [[ $include_clean == 1 ]]; then
  probe_args+=(-include-clean)
fi

GOWORK=off go -C "$repo_root" run -mod=readonly ./cmd/farisite probe "${probe_args[@]}" >"$probe_tsv"

# Fail closed if any replace directive ever appeared in probe.work.
if grep -Eq '^[[:space:]]*replace([[:space:]]|\()' "$probe_work"; then
  echo "ERROR: generated probe.work contains a replace directive: $probe_work" >&2
  exit 1
fi

banner="GOWORK=$probe_work (use-only sibling dev probe — NOT published-pin compatibility!)"
{
  echo "=== verify-consumer-probes.sh ==="
  echo "$banner"
  echo "repos=$repos"
  echo "providers=$providers"
  echo "include_transitive=$include_transitive"
  echo "race=$use_race"
} | tee "$summary"

if [[ ! -s "$probe_tsv" ]]; then
  if [[ $allow_empty == 1 ]]; then
    echo "WARNING: zero consumer suites matched providers=$providers (--allow-empty)" | tee -a "$summary"
    if [[ $dry_run == 1 ]]; then
      echo "--- probe.work ---"
      cat "$probe_work"
    fi
    exit 0
  fi
  echo "ERROR: zero consumer suites matched providers=$providers (zero matches is not a pass; pass --allow-empty if intentional)" | tee -a "$summary" >&2
  exit 1
fi

# Collect unique suite package directories for the GOWORK=off AST check.
lint_dirs=()
declare -A seen_lint=()
while IFS=$'\t' read -r sid rel_dir abs_dir pattern mod_path build_tags run_pat; do
  clean_pat="${pattern#./}"
  if [[ "$pattern" == "./..." || "$pattern" == "." ]]; then
    target_dir="$abs_dir"
  elif [[ "$clean_pat" == *"/..." ]]; then
    target_dir="$abs_dir/${clean_pat%/...}"
  else
    target_dir="$abs_dir/$clean_pat"
  fi
  if [[ -d "$target_dir" && -z "${seen_lint[$target_dir]:-}" ]]; then
    seen_lint["$target_dir"]=1
    lint_dirs+=("$target_dir")
  fi
done <"$probe_tsv"

race_flag=()
if [[ $use_race == 1 ]]; then
  race_flag=(-race)
fi

if [[ $dry_run == 1 ]]; then
  echo "--- probe.work ---"
  cat "$probe_work"
  echo "--- commands ---"
  if [[ $skip_lint == 0 && ${#lint_dirs[@]} -gt 0 ]]; then
    printf 'GOWORK=off go -C %q run -mod=readonly ./cmd/farisite check-gowork' "$repo_root"
    for d in "${lint_dirs[@]}"; do printf ' -dir %q' "$d"; done
    printf '\n'
  fi
  while IFS=$'\t' read -r sid rel_dir abs_dir pattern mod_path build_tags run_pat; do
    if [[ "${build_tags:-}" == "-" ]]; then build_tags=""; fi
    if [[ "${run_pat:-}" == "-" ]]; then run_pat=""; fi
    printf 'suite %s: GOWORK=%q go -C %q test' "$sid" "$probe_work" "$abs_dir"
    if [[ $use_race == 1 ]]; then printf ' -race'; fi
    if [[ -n "$build_tags" ]]; then printf ' -tags=%q' "$build_tags"; fi
    if [[ -n "$run_pat" ]]; then printf ' -run %q' "$run_pat"; fi
    printf ' -count=1 -timeout=20m -v %q\n' "$pattern"
  done <"$probe_tsv"
  echo "Consumer probe dry-run complete."
  exit 0
fi

umask 022

if [[ $skip_lint == 0 && ${#lint_dirs[@]} -gt 0 ]]; then
  echo "[lint] check-gowork on ${#lint_dirs[@]} consumer target dir(s)" | tee -a "$summary"
  lint_args=()
  for d in "${lint_dirs[@]}"; do lint_args+=(-dir "$d"); done
  if ! GOWORK=off go -C "$repo_root" run -mod=readonly ./cmd/farisite check-gowork "${lint_args[@]}" >"$out/check-gowork.log" 2>&1; then
    echo "FAIL: check-gowork" | tee -a "$summary"
    cat "$out/check-gowork.log" >&2
    exit 1
  fi
fi

report_failure() {
  local log=$1
  grep -nE '^(FAIL|--- (FAIL|SKIP):)|^panic:|\[(build|setup) failed\]' "$log" >&2 || true
  tail -n 30 "$log" >&2
}

failed=0
passed=0
declare -A snapped_mods=()

while IFS=$'\t' read -r sid rel_dir abs_dir pattern mod_path build_tags run_pat; do
  if [[ "${build_tags:-}" == "-" ]]; then build_tags=""; fi
  if [[ "${run_pat:-}" == "-" ]]; then run_pat=""; fi
  if [[ -z "${snapped_mods[$abs_dir]:-}" ]]; then
    snapped_mods["$abs_dir"]=1
    snap_name="${rel_dir//\//__}"
    GOWORK="$probe_work" go -C "$abs_dir" list -m -json all >"$out/mods-${snap_name}.json" 2>"$out/mods-${snap_name}.err" || true
  fi

  tags_flag=()
  if [[ -n "$build_tags" ]]; then
    tags_flag=("-tags=$build_tags")
  fi
  run_flag=()
  if [[ -n "$run_pat" ]]; then
    run_flag=(-run "$run_pat")
  fi

  log="$out/${sid}.log"
  echo "[run] $sid ($rel_dir $pattern${build_tags:+ tags=$build_tags}${run_pat:+ run=$run_pat})"
  if ! expanded_pkgs=$(GOWORK="$probe_work" go -C "$abs_dir" list "${tags_flag[@]}" -f '{{.ImportPath}}' "$pattern" 2>"$out/${sid}.list.err") || [[ -z "$expanded_pkgs" ]]; then
    echo "FAIL  $sid (empty package expansion for $rel_dir $pattern; see $out/${sid}.list.err)" | tee -a "$summary"
    cat "$out/${sid}.list.err" >&2 || true
    failed=$((failed + 1))
    if [[ $fail_fast == 1 ]]; then break; fi
    continue
  fi
  if GOWORK="$probe_work" go -C "$abs_dir" test "${race_flag[@]}" "${tags_flag[@]}" "${run_flag[@]}" -count=1 -timeout=20m -v "$pattern" >"$log" 2>&1; then
    if grep -Eq '^ok[[:space:]]' "$log" && \
       grep -Eq '^--- PASS: Test' "$log" && \
       ! grep -Eq '^[[:space:]]*--- FAIL:|^FAIL([[:space:]]|$)|^panic:|\[(build|setup) failed\]|\(cached\)|\[no tests to run\]|\[no test files\]' "$log"; then
      echo "PASS  $sid ($rel_dir $pattern)" | tee -a "$summary"
      passed=$((passed + 1))
      continue
    fi
    echo "FAIL  $sid (unexpected test log format/cache/no-tests; see $log)" | tee -a "$summary"
    report_failure "$log"
  else
    echo "FAIL  $sid ($rel_dir $pattern; see $log)" | tee -a "$summary"
    report_failure "$log"
  fi
  failed=$((failed + 1))
  if [[ $fail_fast == 1 ]]; then
    break
  fi
done <"$probe_tsv"

echo "Summary: passed=$passed failed=$failed (logs: $out)" | tee -a "$summary"
[[ $failed == 0 ]]
