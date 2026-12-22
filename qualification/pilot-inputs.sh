#!/usr/bin/env bash
# Prepare only public inputs. Each operator pairs, decides and signs locally.
set -euo pipefail
umask 077
[[ $# == 1 ]] || { echo 'Usage: bash qualification/pilot-inputs.sh NEW_OUT' >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd -P)
export LC_ALL=C GOWORK=off GOENV=off GOPROXY=off GOTOOLCHAIN=local
mkdir "$1"
cd "$1"
go -C "$here/.." run -mod=readonly ./cmd/farisite pins | sort > source.txt
[[ $(wc -l < source.txt) -eq 7 ]]
for item in nex comlink dag-ctl altered offline declined; do
    case "$item" in
        altered|offline|declined) name=nex ;;
        *) name=$item ;;
    esac
    mkdir "$item"
    {
        printf 'Catena 1.0.1 independent operator pilot\nCase %s\nCommand %s\n' "$item" "$name"
        awk -v n="$name" '$2==n {print; count++} END {exit count!=1}' "$here/linux-amd64.sha256"
        cat "$here/rebuild.sh"
    } > "$item/recipe"
done
shasum -a 256 source.txt */recipe > INPUTS.sha256
cat INPUTS.sha256
