#!/usr/bin/env bash
# Prepare a single Go test overlay in a private, exported qualification tree.
# The release runner creates its own unmodified checkout for builds, vet and tests.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd -P)
out=$(cd "$1" && pwd -P)
cd "$out/src"
testfile=cmd/nectere-exec/main_test.go
printf '%s  %s\n' e47f177d4105842e06ae2135339448096e3e52e174c98f4b0cb42bd58b1edc79 "nectere/$testfile" | sha256sum --check --strict -
printf '%s  %s\n' c253a889582f024a41176bc79f0dfebd795c0e2dab8f500d42fe4a7493a66b22 runner/scripts/release/run.sh | sha256sum --check --strict -
mkdir -p "$out/test-overlay/cmd/nectere-exec"
cp "nectere/$testfile" "$out/test-overlay/$testfile"
patch -s --batch --forward --fuzz=0 -p1 -d "$out/test-overlay" < "$here/helper-version.patch"
patch -s --batch --forward --fuzz=0 -p1 -d runner < "$here/runner-test.patch"
# Go resolves both relative paths from run/check/nectere.
printf '%s\n' '{"Replace":{"cmd/nectere-exec/main_test.go":"../../../test-overlay/cmd/nectere-exec/main_test.go"}}' > "$out/overlay.json"
bash -n runner/scripts/release/run.sh
