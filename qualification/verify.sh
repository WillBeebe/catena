#!/usr/bin/env bash
# Offline qualification of recorded commits and the cross-repo Mater stack.
set -euo pipefail
umask 077
[[ $# == 3 ]] || { echo 'Usage: verify.sh REPOS NEW_OUT stage|direct|runner|mater' >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd -P)
case $3 in
    stage|direct|runner) dist=$(cd "${FARI_DIST:?set FARI_DIST to the Fari v5.0.0 release directory}" && pwd -P) ;;
    mater) ;;
    *) echo 'Choose stage, direct, runner or mater.' >&2; exit 2 ;;
esac
repos=$(cd "$1" && pwd -P)
if [[ -n ${RUNNER:-} ]]; then RUNNER=$(cd "$RUNNER" && pwd -P); fi
mkdir "$2"
cd "$2"; out=$(pwd -P)
mkdir tmp
# Keep compiler scratch inside the output. Nectere's directory discovery
# tests also need a temporary path with no .git ancestor.
export GOTMPDIR="$out/tmp"
if [[ $3 == runner || $3 == mater ]]; then
    export TMPDIR="${TMPDIR:-/tmp}"
    if [[ $3 == runner ]]; then
        bash "$here/runner-preflight.sh"
        export NECTERE_SCRATCH_ROOT="${NECTERE_SCRATCH_ROOT:-$out/nx}"
    fi
    # Go 1.26+ and Eventum Unix sockets use TMPDIR/GOTMPDIR; keep them short
    # for sun_path limits and outside any parent Git checkout.
    export GOTMPDIR="$TMPDIR"
else
    export TMPDIR="$out/tmp"
fi
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOENV=off
export GOFLAGS='-mod=readonly -buildvcs=false -p=2' GOMAXPROCS=2 NECTERE_POLICY_OPT_AUTO_APPLY=0
export PATH="$out/tools:$PATH"
if [[ $3 != mater ]]; then
    mkdir src tools
    go -C "$here/.." run ./cmd/farisite pins >pins.txt
    cat "$here/tools.txt" >>pins.txt
    [[ $(wc -l <pins.txt) == 11 && $(cut -d' ' -f1 pins.txt | sort -u | wc -l) == 11 ]]
    pin() { awk -v name="$1" '$1==name {print $2}' "$out/pins.txt"; }
    while read -r project sha; do
        [[ $project =~ ^[a-z]+$ && $sha =~ ^([0-9a-f]{40}|[0-9a-f]{64})$ ]]
        repo=$project
        [[ $project != runner ]] || repo=nexum
        mkdir "src/$project"
        source="$repos/$repo"
        if [[ $project == runner ]]; then source=${RUNNER:-$source}; fi
        git -C "$source" archive "$sha" | tar -xf - -C "src/$project"
    done < pins.txt
    cd src
fi
go version
umask 022
# The test logs and fixtures are under a private root. A 077 mask would
# silently change modes in tests of deliberately loose file permissions.
report_failure() {
    local log=$1
    grep -nE '^(FAIL|--- (FAIL|SKIP):)|^panic:|\[(build|setup) failed\]' "$log" >&2 || true
    tail -n 25 "$log" >&2
    return 1
}
verify_log() {
    local log=$1
    local pat=$2
    local reject=$3
    grep -Eq "$pat" "$log" || { report_failure "$log"; return 1; }
    if grep -Eq "$reject" "$log"; then
        echo "Review unexpected skip, failure or cache entry in $log" >&2
        report_failure "$log"
        return 1
    fi
}
suite() {
    local label=$1
    shift
    echo "$label"
    local log="$out/$label.log"
    go test -race -count=1 -timeout 30m -v "$@" >"$log" 2>&1 || { report_failure "$log"; return 1; }
    verify_log "$log" '^--- PASS: Test' '^[[:space:]]*--- (SKIP|FAIL):|^FAIL([[:space:]]|$)|^panic:|\[(build|setup) failed\]|\(cached\)|\[no tests to run\]' || return 1
}
suite_pkg() {
    local label=$1
    shift
    echo "$label"
    local log="$out/$label.log"
    go test -race -count=1 -timeout 30m -v "$@" >"$log" 2>&1 || { report_failure "$log"; return 1; }
    verify_log "$log" '^ok[[:space:]]' '^[[:space:]]*--- FAIL:|^FAIL([[:space:]]|$)|^panic:|\[(build|setup) failed\]|\(cached\)|\[no tests to run\]' || return 1
    grep -Eq '^--- PASS: Test' "$log" || { report_failure "$log"; return 1; }
}
make_verify() {
    local label=$1
    local dir=$2
    echo "$label"
    local log="$out/$label.log"
    make -C "$dir" verify >"$log" 2>&1 || { report_failure "$log"; return 1; }
    verify_log "$log" '^ok[[:space:]]' '^[[:space:]]*--- FAIL:|^FAIL([[:space:]]|$)|^panic:|\[(build|setup) failed\]|\(cached\)|\[no tests to run\]' || return 1
}
tools() {
    for tool in fabrica speculum vestigium; do
        go -C "$tool" build -o "$out/tools/$tool" "./cmd/$tool"
    done
    go -C nectere build -o "$out/tools/dag-ctl" ./cmd/dag-ctl
    export DAG_CTL="$out/tools/dag-ctl" VESTIGIUM="$out/tools/vestigium"
}
# Keep the compiler out of PATH so the offline test can clear FARIC and
# verify the checked-in digests without discovering an ambient compiler.
prepare_compiler() {
    mkdir "$out/compiler"
    local archive=faric-v5.0.0-linux-amd64.tar.gz
    local sum
    sum=$(awk '$1 == "FARI_SUM:" {print $2}' nectere/.github/workflows/native-release.yml)
    [[ $sum == 6e6546ae83f23df9c7683eb9e400b80ed02d1dd02d3e1845ceefa38467276915 ]]
    (
        cd "$dist"
        printf '%s  SHA256SUMS\n' "$sum" | sha256sum -c -
        sha256sum -c SHA256SUMS
        grep -Fq "\"commit\": \"$(pin fari)\"" release-manifest.json
        tar -xf "$archive" --strip-components=2 -C "$out/compiler" "faric-v5.0.0-linux-amd64/bin/faric"
    )
    export FARI_WIRE="$out/src/fari/wire" FARIC="$out/compiler/faric"
    [[ $("$FARIC" version) == 'faric v5.0.0' ]]
    go version -m "$FARIC" > "$out/compiler/build.txt"
    grep -Fx "$(printf '\tbuild\tvcs.revision=%s' "$(pin fari)")" "$out/compiler/build.txt"
    grep -Fx "$(printf '\tbuild\tvcs.modified=false')" "$out/compiler/build.txt"
}
stage() {
    for bundle in guides tapers; do
        go -C "$here/.." run ./cmd/farisite "$bundle" -check -import-from "$out/src/nectere"
    done
    (cd runner/scripts/release && "$FARIC" go -package release policy.fari | cmp - policy_fari_gen.go)
    [[ $(go -C nectere list -m -f '{{.Path}}') == github.com/WillBeebe/nectere/v2 ]]
    go -C nectere list -m -f '{{.Path}} {{.Version}}{{if .Replace}} REPLACED{{end}}' \
       github.com/WillBeebe/{nexum/v3,comlink,fari/wire,eventum,memoria,mater,speculum,vestigium,nectere-extensions} >"$out/modules.txt"
    if grep -q REPLACED "$out/modules.txt"; then return 1; fi
    cmp "$out/modules.txt" "$here/modules.txt"
    for p in fari memoria; do grep -q -- "-$(pin "$p" | cut -c1-12)$" "$out/modules.txt"; done
    go -C fari/wire run "$out/src/nectere/internal/reproduction/testdata/fari5/generate.go" \
       > "$out/aggregate.json" 2> "$out/fixture.log"
    cmp nectere/internal/reproduction/testdata/fari5/aggregate.json "$out/aggregate.json"
    sha256sum "$out/aggregate.json" | cut -d' ' -f1 >> "$out/fixture.log"
    # Only verify.sh's temporary transfer harness selects local source modules.
    MEMORIA="$out/src/memoria" COGITAMUS="$out/src/cogitamus" bash nectere/cogitamus/verify.sh >"$out/lessons.log" 2>&1
    # Compare every checked-in generated policy listed by verify.sh, independent
    # of the optional lab sweep. A malformed or incomplete list cannot pass.
    local dir pkg stem
    while read -r dir pkg stem; do
        (cd "$dir" && "$FARIC" go -package "$pkg" "$stem.fari" | cmp - "internal/$pkg/${stem}_gen.go" &&
           sha256sum "$stem.fari" "internal/$pkg/${stem}_gen.go" | sed "s@  @  $dir/@")
    done < <(sed -n -E 's/^ +check_fari "\$(root|COGITAMUS|MEMORIA)(\/[^"]*)" ([a-z]+) ([a-z]+)$/\1\2 \3 \4/p' nectere/cogitamus/verify.sh |
        sed 's@^root/@nectere/@;s@^COGITAMUS/@cogitamus/@;s@^MEMORIA/@memoria/@') >"$out/policies.sha256"
    [[ $(wc -l <"$out/policies.sha256") == 32 ]]
    sha256sum -c "$out/policies.sha256"
}
core() {
    (cd nexum && suite settlement -run '^(TestReviewSlots_.*|TestReconcileHandoffExample|TestReturnHandoffV3.*)$' ./nex ./examples/{reconcile-handoff,return-handoff})
    (cd eventum && suite eventum ./adapter/nectere ./reviewwatch ./integration/qualification)
}
consumer() (
    cd nectere
    suite protocols github.com/WillBeebe/comlink/media github.com/WillBeebe/eventum/reviewwatch
    suite recovery ./internal/metricmemory/... ./internal/reproduction ./internal/policyopt ./internal/turnloop/context
    suite handoff -tags=nexum_integration -run '^TestNexumRequiredMethods$' ./internal/swarm
    suite reviews -run 'Test(EventumReviewE2E|ReviewPort|ReviewSlots|NoWatchdogP0|TurnLoopDriverIngestion|VoiceGraphDemoEndToEnd|P2C|VerifyAuthority)' \
       ./cmd/dag-runner ./internal/server ./internal/swarm ./internal/buildbroker
)
mater_stack() {
    make_verify mater "$repos/mater"
    make_verify ada "$repos/ada"
    (
        cd "$repos/nexum"
        go vet ./adapter/...
        suite nexum-adapter -skip '^TestEffectCrashChild$' ./adapter/...
    )
    (
        cd "$repos/eventum"
        go vet ./internal/dispatch/... ./reviewwatch/... ./adapter/vestigium/... ./internal/engine/... ./adapter/nectere/... ./integration/qualification/...
        suite eventum-mater ./internal/dispatch/... ./reviewwatch/... ./adapter/vestigium/... ./internal/engine/... ./adapter/nectere/... ./integration/qualification/...
    )
    (
        cd "$repos/memoria/mater"
        go vet ./...
        suite memoria-mater ./...
    )
    (
        cd "$repos/memoria"
        go vet ./bank/...
        suite memoria-bank ./bank/...
    )
    (
        cd "$repos/nectere"
        go vet ./internal/turnloop/bootstrap/... ./internal/turnloop/runtime/... ./cmd/dag-runner/... ./internal/metricmemory/... ./turnloopapi/...
        suite nectere-mater ./internal/turnloop/runtime/... ./internal/metricmemory/... ./turnloopapi/...
        suite_pkg nectere-bootstrap-dag -p=1 ./internal/turnloop/bootstrap/... ./cmd/dag-runner/...
    )
    (
        cd "$repos/nectere/runtime"
        go vet ./...
        suite nectere-runtime ./...
    )
    (
        cd "$here/.."
        go vet ./...
        suite catena -skip '^Test(LiveSourceManifestVerified|.*WhenFaricAvailable)$' ./cmd/farisite
        go run ./cmd/farisite -check >"$out/catena-site-check.log" 2>&1
        go run ./cmd/farisite guides -check >>"$out/catena-site-check.log" 2>&1
        go run ./cmd/farisite tapers -check >>"$out/catena-site-check.log" 2>&1
    )
    grep -hE '^--- PASS: (Test|Fuzz)' "$out"/{nexum-adapter,eventum-mater,memoria-mater,memoria-bank,nectere-mater,nectere-bootstrap-dag,nectere-runtime,catena}.log >"$out/mater-passed.txt"
    grep -hE '^ok[[:space:]]' "$out"/{mater,ada}.log >>"$out/mater-ok.txt"
    echo "Mater stack checks passed ($(wc -l <"$out/mater-ok.txt") make-verify packages, $(wc -l <"$out/mater-passed.txt") suite top-level tests)."
}
case "$3" in
    stage) prepare_compiler; stage ;;
    direct)
        prepare_compiler
        stage
        core
        consumer
        grep -hE '^--- PASS: (Test|Fuzz)' "$out"/{settlement,eventum,protocols,recovery,handoff,reviews}.log >"$out/passed.txt"
        [[ $(wc -l <"$out/passed.txt") == 169 ]]
        echo "All 169 selected tests passed."
        ;;
    runner)
        prepare_compiler
        tools
        (cd runner && suite runner-tests ./scripts/release/...)
        bash "$here/prepare-overlay.sh" "$out"
        export CATENA_TEST_OVERLAY="$out/overlay.json"
        NEXUM_NECTERE_MODULE=published bash runner/scripts/release/run.sh "$repos" "$out/tools" "$out/run" "$(pin nexum)" "$(pin comlink)" "$(pin nectere)"
        "$out/run/scratch/bin/compare_builds" --speculum "$out/tools/speculum" --root "$out/run/builds" --out "$out/compare.json"
        cmp "$out/run/evidence/speculum.json" "$out/compare.json"
        "$out/run/scratch/bin/release_claims" --vestigium "$out/tools/vestigium" --evidence "$out/run/evidence" --out "$out/recheck"
        ;;
    mater) mater_stack ;;
    *) exit 2 ;;
esac
