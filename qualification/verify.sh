#!/usr/bin/env bash
# Offline qualification of recorded commits and the cross-repo Mater stack.
set -euo pipefail
umask 077
[[ $# == 3 ]] || { echo 'Usage: verify.sh REPOS NEW_OUT stage|direct|runner|mater|mater-c02' >&2; exit 2; }
here=$(cd "$(dirname "$0")" && pwd -P)
case $3 in
    stage|direct|runner) dist=$(cd "${FARI_DIST:?set FARI_DIST to the Fari v5.0.0 release directory}" && pwd -P) ;;
    mater|mater-c02) ;;
    *) echo 'Choose stage, direct, runner, mater or mater-c02.' >&2; exit 2 ;;
esac
repos=$(cd "$1" && pwd -P)
if [[ -n ${RUNNER:-} ]]; then RUNNER=$(cd "$RUNNER" && pwd -P); fi
mkdir "$2"
cd "$2"; out=$(pwd -P)
mkdir tmp
# Keep compiler scratch inside the output. Nectere's directory discovery
# tests also need a temporary path with no .git ancestor.
export GOTMPDIR="$out/tmp"
if [[ $3 == runner || $3 == mater || $3 == mater-c02 ]]; then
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
if [[ $3 != mater && $3 != mater-c02 ]]; then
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
build_all() {
    local pkgs b
    pkgs=$(go list -f '{{.Name}}' ./...) || return 1
    if [[ $pkgs == main ]]; then
        (b=$(mktemp -d) && trap 'rm -rf "$b"' EXIT && go build -o "$b/" ./...)
    else
        # -o dir/ only links main packages (failing on library-only modules and
        # skipping unimported libraries); -o /dev/null builds all packages
        # without emitting binaries into cwd.
        go build -o /dev/null ./...
    fi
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
        cd "$repos/ada"
        suite ada-activation -run '^TestE2EDrill_ActivationBoundary$' ./tatrix
        if [[ -f conversation/go.mod || -f adapters/nectere/go.mod || -f adapters/self/operational/nectere/go.mod || -f bundle/go.mod ]]; then
            echo "ada-nested-modules (AV, AN incl. eventumtest, AO, AF)"
            for sub in conversation adapters/nectere adapters/self/operational/nectere bundle; do
                if [[ ! -f "$sub/go.mod" ]]; then
                    echo "Missing required nested Ada module: ada/$sub/go.mod" >&2
                    return 1
                fi
                (cd "$sub" && go vet ./... && build_all) || return 1
            done
            (cd conversation && suite_pkg ada-conversation . ./cli)
            (cd adapters/nectere && suite_pkg ada-adapters-nectere . ./cli ./eventumtest ./internal/loopbacktest)
            (cd adapters/self/operational/nectere && suite_pkg ada-operational-nectere .)
            (cd bundle && suite_pkg ada-bundle ./cmd/ada)
            if [[ -d "$repos/ada-conversation" && -d "$repos/catena-labs" && -d "$repos/nectere" ]]; then
                suite ada-crossrepo-drill -tags=integration -run '^TestE2EDrill_CrossRepoContracts$' ./tatrix
            else
                echo "Missing sibling repos for mandatory TestE2EDrill_CrossRepoContracts" >&2
                return 1
            fi
        fi
    )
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
        go vet ./internal/turnloop/bootstrap/... ./internal/turnloop/runtime/... ./cmd/dag-runner/... ./internal/metricmemory/... ./turnloopapi/... ./voicecli/... ./cmd/nectere-voice/...
        suite nectere-mater ./internal/turnloop/runtime/... ./internal/metricmemory/... ./turnloopapi/... ./voicecli/... ./cmd/nectere-voice/...
        suite_pkg nectere-bootstrap-dag -p=1 ./internal/turnloop/bootstrap/... ./cmd/dag-runner/...
    )
    (
        cd "$repos/nectere/runtime"
        go vet ./...
        suite nectere-runtime ./...
    )
    if [[ -f "$repos/nectere/voice/go.mod" ]]; then
        (
            cd "$repos/nectere/voice"
            go vet ./...
            build_all
            suite_pkg nectere-voice ./driver ./internal/timingobs
        )
    fi
    (
        cd "$here/.."
        go vet ./...
        suite catena -skip '^Test(LiveSourceManifestVerified|.*WhenFaricAvailable)$' ./cmd/farisite
        go run ./cmd/farisite -check >"$out/catena-site-check.log" 2>&1
        go run ./cmd/farisite guides -check >>"$out/catena-site-check.log" 2>&1
        go run ./cmd/farisite tapers -check >>"$out/catena-site-check.log" 2>&1
    )
    grep -hE '^--- PASS: (Test|Fuzz)' "$out"/{ada-activation,ada-conversation,ada-adapters-nectere,ada-operational-nectere,ada-bundle,ada-crossrepo-drill,nexum-adapter,eventum-mater,memoria-mater,memoria-bank,nectere-mater,nectere-bootstrap-dag,nectere-runtime,nectere-voice,catena}.log 2>/dev/null >"$out/mater-passed.txt" || true
    grep -hE '^ok[[:space:]]' "$out"/{mater,ada}.log >>"$out/mater-ok.txt"
    echo "Mater stack checks passed ($(wc -l <"$out/mater-ok.txt") make-verify packages, $(wc -l <"$out/mater-passed.txt") suite top-level tests)."
}
mater_c02() {
    local c02_gowork="${MATER_C02_GOWORK:-off}"
    local dry_run="${MATER_C02_DRY_RUN:-0}"
    local include_swarm="${NECTERE_INCLUDE_SWARM:-0}"
    local orig_gocache orig_gomodcache
    orig_gocache="${GOCACHE:-$(go env GOCACHE)}"
    orig_gomodcache="${GOMODCACHE:-$(go env GOMODCACHE)}"

    export GOWORK="$c02_gowork"
    echo "=== verify.sh mater-c02 ==="
    if [[ $c02_gowork == off ]]; then
        echo "GOWORK=off (published-pin mode)"
    else
        echo "GOWORK=$c02_gowork (isolated dev workspace mode, NOT published compatibility!)"
    fi
    if [[ $include_swarm == 1 ]]; then
        echo "NECTERE_INCLUDE_SWARM=1: nectere ./internal/swarm/... INCLUDED (sharded deterministic LC_ALL=C list)"
    else
        echo "WARNING: NECTERE_INCLUDE_SWARM!=1: skipping nectere ./internal/swarm/... (skipping swarm is NOT a pass for internal/swarm!)"
    fi

    local r
    for r in mater ada nexum eventum vestigium memoria cogitamus nectere-extensions nectere fari; do
        [[ -d "$repos/$r" ]] || { echo "Missing required repository checkout: $repos/$r" >&2; return 1; }
    done

    local plan="$out/mater-c02-plan.txt"
    {
        if [[ $c02_gowork == off ]]; then
            echo "banner: GOWORK=off (published-pin mode)"
        else
            echo "banner: GOWORK=$c02_gowork (isolated dev workspace mode, NOT published compatibility!)"
        fi
        if [[ $include_swarm == 1 ]]; then
            echo "banner: NECTERE_INCLUDE_SWARM=1 (internal/swarm/... INCLUDED, sharded LC_ALL=C)"
        else
            echo "banner: WARNING internal/swarm/... SKIPPED (NOT a pass for internal/swarm)"
        fi
        echo "step: mater make verify"
        if [[ $c02_gowork == off ]]; then
            echo "step: ada make verify (core + verify-pgwirecas via sibling temp go.work, not published-pin only), make conformance, standalone TestE2EDrill_ActivationBoundary, direct GOWORK=off ada-adapters"
        else
            echo "step: ada make verify (core + pgwirecas), make conformance, standalone TestE2EDrill_ActivationBoundary, make adapters"
        fi
        echo "step: ada nested modules (AV conversation, AN adapters/nectere incl. ./cli, ./eventumtest, and ./internal/loopbacktest, AO adapters/self/operational/nectere, AF bundle/cmd/ada) + mandatory -tags=integration TestE2EDrill_CrossRepoContracts (cmd/ada does NOT substitute for AN)"
        echo "step: nexum go vet ./adapter/... && go test -skip '^TestEffectCrashChild$' ./adapter/..."
        echo "step: eventum ./trigger/... ./internal/store/... ./internal/engine/... ./internal/dispatch/... ./reviewwatch/... ./adapter/vestigium/... ./adapter/nectere/... ./integration/qualification/..."
        echo "step: vestigium ./..."
        echo "step: memoria ./bank/... ./pinned/... & memoria/mater ./..."
        echo "step: cogitamus ./handoff/... ./base/handoff/..."
        echo "step: nectere-extensions ./helpers/..."
        echo "step: nectere-contract ./internal/turnloop/contract/... (isolated HOME + FARIC=\"\")"
        echo "step: nectere-turnloop-core ./internal/turnloop/{collective,replay,shadow,evidence,runtime}/... ./internal/provenance/... ./internal/metricmemory/... ./turnloopapi/... ./voicecli/... ./cmd/nectere-voice/... ./exthelper ./cmd/nectere-exec"
        echo "step: nectere-bootstrap-dag ./internal/turnloop/bootstrap/... ./cmd/dag-runner/..."
        if [[ $include_swarm == 1 ]]; then
            echo "step: nectere-swarm ./internal/swarm/... (sharded LC_ALL=C completeness)"
        fi
        echo "step: nectere/runtime ./..., nectere/sdk ./..., nectere/voice ./driver ./internal/timingobs (plus build ./cmd/nectere-voice), nectere/integration/extcompat ./..., nectere/integration/correctiondrill ./..."
        echo "step: fari/wire ./fari5app/... ./cmd/faric + cmd/faricheck editions"
        echo "step: catena go vet ./..., go test -race -count=1 ./..., guides/tapers/manifest/-check, sh -n site/vercel-build.sh qualification/verify.sh"
    } >"$plan"

    if [[ $dry_run == 1 ]]; then
        cat "$plan"
        echo "Mater C02 dry-run complete (MATER_C02_DRY_RUN=1)."
        return 0
    fi

    make_verify mater "$repos/mater"
    # make_verify ada invokes verify-pgwirecas, which creates a sibling temp
    # go.work (ada + adapters/self/sharedstore/pgwirecas) per
    # ada/Makefile:128-138; it is a sibling-workspace check, not published-pin only.
    if [[ $c02_gowork == off ]]; then
        echo "note: ada make verify includes verify-pgwirecas (sibling temp go.work per ada/Makefile:128-138, not published-pin only)"
    fi
    make_verify ada "$repos/ada"
    (
        cd "$repos/ada"
        echo "ada-conformance"
        make conformance >"$out/ada-conformance.log" 2>&1 || { report_failure "$out/ada-conformance.log"; return 1; }
        suite_pkg ada-activation -run '^TestE2EDrill_ActivationBoundary$' ./tatrix
        if [[ $c02_gowork != off ]]; then
            echo "ada-adapters (staging workspace)"
            if [[ -d "$repos/ada-conversation" ]]; then
                make adapters NECTERE_DIR="$repos/nectere" ADA_CONVERSATION_DIR="$repos/ada-conversation" >"$out/ada-adapters.log" 2>&1 || { report_failure "$out/ada-adapters.log"; return 1; }
                echo "ada-verify-integrations (AV, AN, AO, AF, cross-repo drill; staging workspace)"
                make verify-integrations NECTERE_DIR="$repos/nectere" ADA_CONVERSATION_DIR="$repos/ada-conversation" >"$out/ada-verify-integrations.log" 2>&1 || { report_failure "$out/ada-verify-integrations.log"; return 1; }
            else
                make adapters NECTERE_DIR="$repos/nectere" >"$out/ada-adapters.log" 2>&1 || { report_failure "$out/ada-adapters.log"; return 1; }
                echo "ada-verify-integrations (AV, AN, AO, AF, cross-repo drill; staging workspace)"
                make verify-integrations NECTERE_DIR="$repos/nectere" >"$out/ada-verify-integrations.log" 2>&1 || { report_failure "$out/ada-verify-integrations.log"; return 1; }
            fi
        else
            echo "ada-adapters (GOWORK=off published-pin mode)"
            (cd adapters/nectere && GOWORK=off GOPROXY=off go run -mod=readonly ./cmd/ada -mode=adapters) >"$out/ada-adapters.log" 2>&1 || { report_failure "$out/ada-adapters.log"; return 1; }
            for sub in conversation adapters/nectere adapters/self/operational/nectere bundle; do
                if [[ ! -f "$sub/go.mod" ]]; then
                    echo "Missing required nested Ada module: ada/$sub/go.mod" >&2
                    return 1
                fi
                (cd "$sub" && go vet ./... && build_all) || return 1
            done
            (cd conversation && suite_pkg ada-conversation . ./cli)
            (cd adapters/nectere && suite_pkg ada-adapters-nectere . ./cli ./eventumtest ./internal/loopbacktest)
            (cd adapters/self/operational/nectere && suite_pkg ada-operational-nectere .)
            (cd bundle && suite_pkg ada-bundle ./cmd/ada)
            if [[ -d "$repos/ada-conversation" && -d "$repos/catena-labs" && -d "$repos/nectere" ]]; then
                suite_pkg ada-crossrepo-drill -tags=integration -run '^TestE2EDrill_CrossRepoContracts$' ./tatrix
            else
                echo "Missing sibling repos for mandatory TestE2EDrill_CrossRepoContracts" >&2
                return 1
            fi
        fi
    )
    (
        cd "$repos/nexum"
        go vet ./adapter/...
        # Explicitly document exclusion of crash helper subprocess entrypoint.
        suite_pkg nexum-adapter -skip '^TestEffectCrashChild$' ./adapter/...
    )
    (
        cd "$repos/eventum"
        go vet ./trigger/... ./internal/store/... ./internal/engine/... ./internal/dispatch/... ./reviewwatch/... ./adapter/vestigium/... ./adapter/nectere/... ./integration/qualification/...
        suite_pkg eventum-c02 ./trigger/... ./internal/store/... ./internal/engine/... ./internal/dispatch/... ./reviewwatch/... ./adapter/vestigium/... ./adapter/nectere/... ./integration/qualification/...
    )
    (
        cd "$repos/vestigium"
        go vet ./...
        suite_pkg vestigium ./...
    )
    (
        cd "$repos/memoria"
        go vet ./bank/... ./pinned/...
        suite_pkg memoria-root ./bank/... ./pinned/...
    )
    (
        cd "$repos/memoria/mater"
        go vet ./...
        suite_pkg memoria-mater ./...
    )
    (
        cd "$repos/cogitamus"
        go vet ./handoff/... ./base/handoff/...
        suite_pkg cogitamus ./handoff/... ./base/handoff/...
    )
    (
        cd "$repos/nectere-extensions"
        go vet ./helpers/...
        suite_pkg nectere-extensions ./helpers/...
    )
    (
        cd "$repos/nectere"
        go vet ./internal/turnloop/contract/... ./internal/turnloop/collective/... ./internal/turnloop/replay/... ./internal/turnloop/shadow/... ./internal/turnloop/evidence/... ./internal/turnloop/runtime/... ./internal/provenance/... ./internal/metricmemory/... ./turnloopapi/... ./voicecli/... ./cmd/nectere-voice/... ./exthelper ./cmd/nectere-exec ./internal/turnloop/bootstrap/... ./cmd/dag-runner/...
        local iso_home="$out/tmp-contract-home"
        mkdir -p "$iso_home"
        (
            export HOME="$iso_home" FARIC="" GOCACHE="$orig_gocache" GOMODCACHE="$orig_gomodcache"
            suite_pkg nectere-contract ./internal/turnloop/contract/...
        )
        suite_pkg nectere-turnloop-core ./internal/turnloop/collective/... ./internal/turnloop/replay/... ./internal/turnloop/shadow/... ./internal/turnloop/evidence/... ./internal/turnloop/runtime/... ./internal/provenance/... ./internal/metricmemory/... ./turnloopapi/... ./voicecli/... ./cmd/nectere-voice/... ./exthelper ./cmd/nectere-exec
        suite_pkg nectere-bootstrap-dag -p=1 ./internal/turnloop/bootstrap/... ./cmd/dag-runner/...
        if [[ $include_swarm == 1 ]]; then
            local subpkgs
            subpkgs=$(go list ./internal/swarm/... | LC_ALL=C sort | grep -v '^github.com/WillBeebe/nectere/v2/internal/swarm$')
            printf '%s\n' "$subpkgs" >"$out/swarm-subpkgs.list"
            if [[ -n $subpkgs ]]; then
                # shellcheck disable=SC2086
                suite_pkg nectere-swarm-subpkgs $subpkgs
            fi
            local all_tests="$out/swarm-root-tests.list"
            go test -list . ./internal/swarm | grep -E '^(Test|Fuzz)' | LC_ALL=C sort >"$all_tests"
            local total_lines
            total_lines=$(wc -l <"$all_tests")
            [[ $total_lines -gt 0 ]] || { echo "Empty internal/swarm test list" >&2; return 1; }
            local chunk=100 idx=0 start=1
            : >"$out/swarm-root-ran.list"
            while [[ $start -le $total_lines ]]; do
                idx=$((idx + 1))
                local end=$((start + chunk - 1))
                local pat
                pat="^($(sed -n "${start},${end}p" "$all_tests" | paste -sd'|' -))$"
                suite_pkg "nectere-swarm-root-s${idx}" -run "$pat" ./internal/swarm
                grep -oE '^--- (PASS|SKIP): [^[:space:]/]+' "$out/nectere-swarm-root-s${idx}.log" | awk '{print $3}' >>"$out/swarm-root-ran.list"
                start=$((end + 1))
            done
            LC_ALL=C sort -u "$out/swarm-root-ran.list" >"$out/swarm-root-ran.sorted"
            LC_ALL=C comm -3 "$all_tests" "$out/swarm-root-ran.sorted" >"$out/swarm-root-comm3.txt"
            if [[ -s "$out/swarm-root-comm3.txt" ]]; then
                echo "internal/swarm shard completeness mismatch:" >&2
                cat "$out/swarm-root-comm3.txt" >&2
                return 1
            fi
        fi
    )
    (
        cd "$repos/nectere/runtime"
        go vet ./...
        suite_pkg nectere-runtime ./...
    )
    (
        cd "$repos/nectere/sdk"
        go vet ./...
        suite_pkg nectere-sdk ./...
    )
    if [[ ! -f "$repos/nectere/voice/go.mod" ]]; then
        echo "Missing required nested Nectere voice module: nectere/voice/go.mod" >&2
        return 1
    fi
    (
        cd "$repos/nectere/voice"
        go vet ./...
        build_all
        suite_pkg nectere-voice ./driver ./internal/timingobs
    )
    (
        cd "$repos/nectere/integration/extcompat"
        go vet ./...
        suite_pkg nectere-extcompat ./...
    )
    (
        cd "$repos/nectere/integration/correctiondrill"
        go vet ./...
        suite_pkg nectere-correctiondrill ./...
    )
    (
        cd "$repos/fari/wire"
        go vet ./fari5app/... ./cmd/faric ./cmd/faricheck
        suite_pkg fari-wire ./fari5app/... ./cmd/faric
        go run ./cmd/faricheck editions >"$out/fari-editions.log" 2>&1 || { report_failure "$out/fari-editions.log"; return 1; }
    )
    (
        cd "$here/.."
        go vet ./...
        suite_pkg catena-c02 ./...
        go run ./cmd/farisite guides -check >"$out/catena-c02-site.log" 2>&1
        go run ./cmd/farisite tapers -check >>"$out/catena-c02-site.log" 2>&1
        go run ./cmd/farisite manifest -check >>"$out/catena-c02-site.log" 2>&1
        go run ./cmd/farisite -check >>"$out/catena-c02-site.log" 2>&1
        sh -n site/vercel-build.sh
        sh -n qualification/verify.sh
    )
    echo "Mater C02 checks passed (GOWORK=$c02_gowork, NECTERE_INCLUDE_SWARM=$include_swarm)."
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
    mater-c02) mater_c02 ;;
    *) exit 2 ;;
esac
