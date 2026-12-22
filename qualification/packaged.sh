#!/usr/bin/env bash
# Native rehearsal against the public core archive and a clean export of its tag.
set -euo pipefail
umask 077
[[ $# == 3 ]] || { echo 'Usage: packaged.sh NECTERE_REPO DOWNLOAD_DIR NEW_OUT' >&2; exit 2; }
repo=$(cd "$1" && pwd -P)
dist=$(cd "$2" && pwd -P)
mkdir "$3"
cd "$3"
work=$(pwd -P)
mkdir tmp source
export GOWORK=off GOENV=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly
export TMPDIR="$work/tmp" GOTMPDIR="$work/tmp" GIT_NO_REPLACE_OBJECTS=1
unset GOOS GOARCH NECTERE_OPERATION_JOURNAL NECTERE_ROLLBACK_GUARD_BINARY NECTERE_ROLLBACK_GUARD_SHA256
target="$(go env GOHOSTOS)-$(go env GOHOSTARCH)"
case "$target" in
    linux-amd64|linux-arm64|darwin-amd64|darwin-arm64) ;;
    *) echo "Unqualified native target $target" >&2; exit 1 ;;
esac
revision=7caa57b80828198f3c0879cee109e07b37500dc9
manifest=888b5c7103920a0a4d11103eacc48af5f757a3d26b321063c9706693dda87127
[[ $(git -C "$repo" rev-parse --verify 'refs/tags/v2.0.0^{commit}') == "$revision" ]] || {
    echo 'The Nectere tag does not match the qualified revision.' >&2; exit 1
}
archive="nectere-$target.tar.gz"
# Take private copies so extraction uses the bytes we checked.
cp "$dist/SHA256SUMS" "$dist/$archive" .
printf '%s  SHA256SUMS\n' "$manifest" | shasum -a 256 -c -
awk -v name="$archive" '$2 == name {print; found++} END {exit found != 1}' SHA256SUMS > archive.sha256
shasum -a 256 -c archive.sha256
git -C "$repo" archive "$revision" | tar -xf - -C source
tar -xzf "$archive"
export NECTERE_SMOKE_PLUGIN_ROOT="$work/nectere"
[[ $(cat nectere/.runtime_version) == 2.0.0 ]]
cmp source/extensions.lock.json nectere/extensions.lock.json
cmp source/extensions/index.json nectere/extensions/index.json
go version -m nectere/sidecars/dag_runner/dag-runner > build.txt
grep -Fx "$(printf '\tpath\tgithub.com/WillBeebe/nectere/v2/cmd/dag-runner')" build.txt
grep -Fx "$(printf '\tbuild\tvcs.revision=%s' "$revision")" build.txt
grep -Fx "$(printf '\tbuild\tvcs.modified=false')" build.txt
nectere/bin/nectere-ext check --plugin "$NECTERE_SMOKE_PLUGIN_ROOT" --json > extensions.json
grep -Eq '"ok":[[:space:]]*true' extensions.json
go version
go -C source test -count=1 -timeout 5m -v \
    -run '^TestPackaged(Fari5Conversation|Witness(Review|PendingReviewResumesAfterRestart)|BrokeredVerifyWorkerLaunchAndRestart)$' \
    ./internal/mcp >results.log 2>&1 || { tail -40 results.log >&2; exit 1; }
[[ $(grep -c '^--- PASS: TestPackaged' results.log) == 4 ]]
if grep -Eq '^[[:space:]]*--- (SKIP|FAIL)' results.log; then exit 1; fi
grep -F 'preview no receipt=6 applied=false checkpoint=false' results.log
grep -F 'preview yes receipt=7 applied=false checkpoint=false' results.log
grep -F 'final yes receipt=11 applied=true checkpoint=true' results.log
grep -F 'Eventum persisted approvals across restart' results.log
grep '^--- PASS: TestPackaged' results.log
