#!/usr/bin/env bash
# Replay the joint runner's three Linux builds on a separate host.
set -euo pipefail
umask 077
[[ $# == 2 ]] || { echo 'Usage: rebuild.sh REPOS NEW_OUT' >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd -P)
repos=$(cd "$1" && pwd -P)
mkdir "$2"
cd "$2"
out=$(pwd -P)
mkdir tmp bin
export TMPDIR="$out/tmp" GOTMPDIR="$out/tmp" GIT_NO_REPLACE_OBJECTS=1
export GOWORK=off GOENV=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly
unset GOOS GOARCH GOEXPERIMENT
go version
[[ $(go env GOVERSION) == go1.26.0 ]] || { echo 'Use Go 1.26.0.' >&2; exit 1; }
go -C "$here/.." run ./cmd/farisite pins >pins.txt
for project in nexum comlink nectere; do
    revision=$(awk -v project="$project" '$1 == project {print $2}' pins.txt)
    [[ $revision =~ ^[0-9a-f]{40}$ ]]
    mkdir "$project"
    git -C "$repos/$project" archive "$revision" | tar -xf - -C "$project"
done

# Match the recorded recipes. Only Comlink uses a local Nexum replacement.
go -C comlink mod edit -replace=github.com/WillBeebe/nexum/v3=../nexum
[[ $(go -C comlink list -m -f '{{.Dir}}' github.com/WillBeebe/nexum/v3) == "$out/nexum" ]]
resolved=$(go -C nectere list -m -f '{{if not .Replace}}{{.Dir}}{{end}}' github.com/WillBeebe/nexum/v3)
[[ -n "$resolved" ]]
go -C nectere mod verify
diff -qr nexum "$resolved"

export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOCACHE="$out/cache"
build() {
    go -C "$1" build -mod=readonly -p=1 -trimpath -buildvcs=false -ldflags=-buildid= -o "$out/bin/$2" "./cmd/$2"
}
build nexum nex
build comlink comlink
build nectere dag-ctl
cd bin
shasum -a 256 nex comlink dag-ctl | tee ../SHA256SUMS
cmp "$here/linux-amd64.sha256" ../SHA256SUMS
