#!/usr/bin/env bash
# Native profile build and verification helper for the Host Split v1 module layout.
# Builds the four Ada CLI profiles (core/voice/bridge/full) and the two Nectere
# voice flavors (stock/enhanced) into isolated output directories without altering
# the immutable historical v2.0.0 rehearsal in qualification/packaged.sh.
set -euo pipefail
umask 077

usage() {
  cat >&2 <<'EOF'
Usage: verify-native-profiles.sh REPOS NEW_OUT [options]

Options:
  --staging-gowork <path>   Disposable external go.work for pre-P02 enhanced
                            nectere/voice (NV) builds (NOT published-pin proof;
                            omit ada-conversation so voice-manifest records the
                            pinned tag unless explicitly probing AC)
  --profile <all|ada|nectere>
                            Which repository's native profiles to check (default: all)
  --dry-run                 Print exact commands without compiling
  -h, --help                Show this help
EOF
}

if [[ $# -lt 2 ]]; then
  if [[ ${1:-} == -h || ${1:-} == --help ]]; then usage; exit 0; fi
  usage
  exit 2
fi

repos_arg=$1
out_arg=$2
shift 2

staging_gowork=""
profile="all"
dry_run=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --staging-gowork)
      [[ $# -ge 2 ]] || { echo "missing value for --staging-gowork" >&2; exit 2; }
      staging_gowork=$2; shift 2 ;;
    --staging-gowork=*)
      staging_gowork=${1#*=}; shift ;;
    --profile)
      [[ $# -ge 2 ]] || { echo "missing value for --profile" >&2; exit 2; }
      profile=$2; shift 2 ;;
    --profile=*)
      profile=${1#*=}; shift ;;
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

case "$profile" in
  all|ada|nectere) ;;
  *) echo "unsupported --profile $profile (want all, ada, or nectere)" >&2; exit 2 ;;
esac

[[ -d "$repos_arg" ]] || { echo "repos directory does not exist: $repos_arg" >&2; exit 2; }
repos=$(cd "$repos_arg" && pwd -P)
[[ ! -e "$out_arg" ]] || { echo "output path already exists: $out_arg" >&2; exit 2; }

if [[ -n "$staging_gowork" ]]; then
  [[ -f "$staging_gowork" ]] || { echo "staging go.work does not exist: $staging_gowork" >&2; exit 2; }
  staging_gowork=$(cd "$(dirname "$staging_gowork")" && pwd -P)/$(basename "$staging_gowork")
  if grep -Eq '^[[:space:]]*replace([[:space:]]|\()' "$staging_gowork"; then
    echo "ERROR: staging go.work contains a replace directive: $staging_gowork" >&2
    exit 1
  fi
fi

mkdir -p "$(dirname "$out_arg")"
mkdir "$out_arg"
out=$(cd "$out_arg" && pwd -P)

export TMPDIR="${TMPDIR:-/tmp}"
export GOTMPDIR="$TMPDIR"
export GOPROXY=off GOTOOLCHAIN=local GOENV=off

if [[ "$profile" == "all" || "$profile" == "ada" ]]; then
  for req in ada/go.mod ada/conversation/go.mod ada/adapters/nectere/go.mod ada/bundle/go.mod; do
    [[ -f "$repos/$req" ]] || { echo "missing required module file: $repos/$req" >&2; exit 1; }
  done
fi
if [[ "$profile" == "all" || "$profile" == "nectere" ]]; then
  for req in nectere/go.mod nectere/voice/go.mod; do
    [[ -f "$repos/$req" ]] || { echo "missing required module file: $repos/$req" >&2; exit 1; }
  done
fi

target_os=$(go env GOHOSTOS)
target_arch=$(go env GOHOSTARCH)
ada_dist="$out/ada-dist"
nectere_stock_dir="$out/nectere-voice-stock"
nectere_enh_dir="$out/nectere-voice-enhanced"

ada_extra_vars=""
if [[ -n "$staging_gowork" ]]; then
  [[ -d "$repos/nectere" ]] && ada_extra_vars="NECTERE_DIR=$repos/nectere"
  if [[ -d "$repos/ada-conversation" ]] && grep -Fq "ada-conversation" "$staging_gowork"; then
    ada_extra_vars="${ada_extra_vars:+$ada_extra_vars }ADA_CONVERSATION_DIR=$repos/ada-conversation"
  fi
fi

echo "=== verify-native-profiles.sh (profile=$profile target=${target_os}-${target_arch}) ==="
if [[ -n "$staging_gowork" ]]; then
  echo "mode: staging workspace (GOWORK=$staging_gowork — NOT published-pin verification!)"
else
  echo "mode: standalone GOWORK=off (published-pin mode)"
fi

if [[ $dry_run == 1 ]]; then
  if [[ "$profile" == "all" || "$profile" == "ada" ]]; then
    echo "step: ada core (GOWORK=off, no sibling dirs): make -C $repos/ada DIST_DIR=$ada_dist build-core"
    echo "step: ada voice/bridge/full: make -C $repos/ada DIST_DIR=$ada_dist ${ada_extra_vars:+$ada_extra_vars }build-voice build-bridge build-full"
  fi
  if [[ "$profile" == "all" || "$profile" == "nectere" ]]; then
    echo "step: nectere stock voice (GOWORK=off): make -C $repos/nectere TARGET_OS=$target_os TARGET_ARCH=$target_arch VOICE_STOCK_DIR=$nectere_stock_dir build-voice-stock"
    echo "step: nectere enhanced voice (NV, GOWORK=${staging_gowork:-off}): make -C $repos/nectere TARGET_OS=$target_os TARGET_ARCH=$target_arch VOICE_GOWORK=${staging_gowork:-off} VOICE_ENHANCED_DIR=$nectere_enh_dir build-voice-enhanced"
    echo "step: verify-voice-manifest for stock and enhanced outputs"
  fi
  echo "Native profile dry-run complete."
  exit 0
fi

umask 022
if [[ "$profile" == "all" || "$profile" == "ada" ]]; then
  echo "[build] ada core (standalone GOWORK=off)"
  GOWORK=off make -C "$repos/ada" DIST_DIR="$ada_dist" build-core >"$out/ada-core.log" 2>&1
  echo "[build] ada voice, bridge, full"
  if [[ -n "$staging_gowork" ]]; then
    ada_make_args=()
    [[ -d "$repos/nectere" ]] && ada_make_args+=("NECTERE_DIR=$repos/nectere")
    if [[ -d "$repos/ada-conversation" ]] && grep -Fq "ada-conversation" "$staging_gowork"; then
      ada_make_args+=("ADA_CONVERSATION_DIR=$repos/ada-conversation")
    fi
    GOWORK=off make -C "$repos/ada" DIST_DIR="$ada_dist" "${ada_make_args[@]}" build-voice build-bridge build-full >"$out/ada-profiles.log" 2>&1
  else
    GOWORK=off make -C "$repos/ada" DIST_DIR="$ada_dist" build-voice build-bridge build-full >"$out/ada-profiles.log" 2>&1
  fi
  for prof in core voice bridge full; do
    test -x "$ada_dist/$prof/ada" || { echo "missing built binary: $ada_dist/$prof/ada" >&2; exit 1; }
  done
  sha256sum "$ada_dist"/*/ada >"$out/ada-profiles.sha256"
fi

if [[ "$profile" == "all" || "$profile" == "nectere" ]]; then
  echo "[build] nectere stock voice (standalone GOWORK=off)"
  GOWORK=off make -C "$repos/nectere" TARGET_OS="$target_os" TARGET_ARCH="$target_arch" VOICE_STOCK_DIR="$nectere_stock_dir" build-voice-stock >"$out/nectere-voice-stock.log" 2>&1
  GOWORK=off make -C "$repos/nectere" VOICE_BIN="$nectere_stock_dir/nectere-voice" VOICE_MANIFEST="$nectere_stock_dir/manifest.json" verify-voice-manifest >>"$out/nectere-voice-stock.log" 2>&1

  echo "[build] nectere enhanced voice (NV, GOWORK=${staging_gowork:-off})"
  GOWORK=off make -C "$repos/nectere" TARGET_OS="$target_os" TARGET_ARCH="$target_arch" VOICE_GOWORK="${staging_gowork:-off}" VOICE_ENHANCED_DIR="$nectere_enh_dir" build-voice-enhanced >"$out/nectere-voice-enhanced.log" 2>&1
  GOWORK=off make -C "$repos/nectere" VOICE_BIN="$nectere_enh_dir/nectere-voice" VOICE_MANIFEST="$nectere_enh_dir/manifest.json" verify-voice-manifest >>"$out/nectere-voice-enhanced.log" 2>&1
  sha256sum "$nectere_stock_dir/nectere-voice" "$nectere_stock_dir/manifest.json" "$nectere_enh_dir/nectere-voice" "$nectere_enh_dir/manifest.json" >"$out/nectere-voice.sha256"
fi

echo "Native profile verification passed (logs: $out)."
