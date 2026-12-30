package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

const (
	hsModN         = "github.com/WillBeebe/nectere/v2"
	hsModNV        = "github.com/WillBeebe/nectere/voice"
	hsModNSDK      = "github.com/WillBeebe/nectere/sdk"
	hsModNRuntime  = "github.com/WillBeebe/nectere/runtime"
	hsModNInteg    = "github.com/WillBeebe/nectere/v2/integration/extcompat"
	hsModA         = "github.com/WillBeebe/ada"
	hsModAV        = "github.com/WillBeebe/ada/conversation"
	hsModAN        = "github.com/WillBeebe/ada/adapters/nectere"
	hsModAO        = "github.com/WillBeebe/ada/adapters/self/operational/nectere"
	hsModAF        = "github.com/WillBeebe/ada/bundle"
	hsModAPgwire   = "github.com/WillBeebe/ada/adapters/self/sharedstore/pgwirecas"
	hsModAC        = "github.com/WillBeebe/ada-conversation"
	hsModMater     = "github.com/WillBeebe/mater"
	hsModEventum   = "github.com/WillBeebe/eventum"
	hsModPgwire    = "github.com/WillBeebe/pgwire"
	hsModMemoria   = "github.com/WillBeebe/memoria"
	hsModMemMater  = "github.com/WillBeebe/memoria/mater"
	hsModFariWire  = "github.com/WillBeebe/fari/wire"
	hsModNexum     = "github.com/WillBeebe/nexum/v3"
	hsModLabs      = "github.com/WillBeebe/catena-labs"
	hsModExtImpl   = "github.com/WillBeebe/nectere-extensions"
	hsModExternal  = "example.com/thirdhelper"
	hsModAda2      = "github.com/WillBeebe/ada2"
	hsModNectVoice = "github.com/WillBeebe/nectere-voice"
)

func TestArchPolicyHostSplitOwnerClassification(t *testing.T) {
	cases := []struct {
		mod  string
		pkg  string
		want string
	}{
		// Exact narrow Host Split v1 owners (before broad Ada/Nectere family).
		{hsModAC, hsModAC + "/turn", "AC"},
		{hsModAO, hsModAO, "AO"},
		{hsModAPgwire, hsModAPgwire, "A_PGWIRECAS"},
		{hsModAN, hsModAN, "AN"},
		{hsModAV, hsModAV, "AV"},
		{hsModAF, hsModAF + "/cmd/ada", "AF"},
		{hsModA, hsModA, "A"},
		{hsModA + "/future", hsModA + "/future/pkg", "A_OTHER"},
		{hsModNV, hsModNV + "/cmd/nectere-voice", "NV"},
		{hsModNSDK, hsModNSDK + "/exthelper", "N_SDK"},
		{hsModNRuntime, hsModNRuntime, "N_RUNTIME"},
		{hsModNInteg, hsModNInteg, "N_INTEGRATION"},
		{hsModN, hsModN + "/voicecli", "N"},
		{"github.com/WillBeebe/nectere/tools/decisionfs", "github.com/WillBeebe/nectere/tools/decisionfs", "N_OTHER"},

		// Actual Go module ownership wins over package path (pre-split vs split).
		{hsModA, hsModA + "/conversation", "A"},
		{hsModAV, hsModA + "/conversation", "AV"},
		{hsModA, hsModA + "/adapters/nectere", "A"},
		{hsModAN, hsModA + "/adapters/nectere", "AN"},
		{hsModA, hsModA + "/adapters/self/operational/nectere", "A"},
		{hsModAO, hsModA + "/adapters/self/operational/nectere", "AO"},
		{hsModA, hsModA + "/bundle/cmd/ada", "A"},
		{hsModAF, hsModA + "/bundle/cmd/ada", "AF"},

		// Host-local voice/conversation packages belong to N; eventum/adapter/nectere belongs to eventum.
		{hsModN, hsModN + "/internal/conversation", "N"},
		{hsModN, hsModN + "/internal/voicegraph", "N"},
		{hsModEventum, hsModEventum + "/adapter/nectere", "eventum"},

		// Ecosystem owners.
		{hsModMater, hsModMater + "/kernel", "mater"},
		{hsModMater + "/site", hsModMater + "/site", "mater-site"},
		{hsModPgwire, hsModPgwire + "/cas", "pgwire"},
		{hsModMemoria, hsModMemoria + "/bank", "memoria"},
		{hsModMemMater, hsModMemMater, "memoria/mater"},
		{hsModFariWire, hsModFariWire, "fari"},
		{hsModNexum, hsModNexum, "nexum"},
		{hsModLabs, hsModLabs + "/eval", "catena-labs"},
		{hsModExtImpl, hsModExtImpl + "/helpers", "nectere-extensions"},
		{"github.com/WillBeebe/comlink", "github.com/WillBeebe/comlink", "other-catena"},

		// Renamed-prefix and lookalike modules must NOT be misclassified as A or N/NV.
		{hsModAda2, hsModAda2 + "/pkg", "external"},
		{"github.com/WillBeebe/ada-extra", "github.com/WillBeebe/ada-extra", "external"},
		{hsModNectVoice, hsModNectVoice + "/cmd", "external"},
		{"github.com/WillBeebe/nectere2", "github.com/WillBeebe/nectere2", "external"},
		{"example.com/ada", "example.com/ada/conversation", "external"},
		{"example.com/nectere/v2", "example.com/nectere/v2", "external"},

		// Missing metadata fails closed to "missing".
		{"", hsModA, "missing"},
		{"", "", "missing"},
	}

	for _, tc := range cases {
		got, err := archpolicy.TryArchpolicyClassifyOwner(tc.mod, tc.pkg)
		if err != nil {
			t.Fatalf("TryArchpolicyClassifyOwner(%q, %q): %v", tc.mod, tc.pkg, err)
		}
		if got != tc.want {
			t.Errorf("TryArchpolicyClassifyOwner(%q, %q) = %q, want %q", tc.mod, tc.pkg, got, tc.want)
		}
	}
}

func TestArchPolicyHostSplitGateBMatrixPaired(t *testing.T) {
	type tc struct {
		name     string
		layer    string
		isDirect bool
		fromMod  string
		fromPkg  string
		toMod    string
		toPkg    string
		toStd    bool
		allowed  bool
		wantRule string
	}

	cases := []tc{
		// --- Row 1: N root (nectere/v2) ---
		{"N->mater module", "module", true, hsModN, hsModN, hsModMater, hsModMater, false, true, ""},
		{"N->sdk module", "module", true, hsModN, hsModN, hsModNSDK, hsModNSDK, false, true, ""},
		{"N->voicecli pkg", "package", true, hsModN, hsModN + "/cmd/nectere-voice", hsModN, hsModN + "/voicecli", false, true, ""},
		{"N/voicecli->timingapi pkg", "package", true, hsModN, hsModN + "/voicecli", hsModN, hsModN + "/internal/voicegraph/timingapi", false, true, ""},
		{"N->internal/conversation pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModN, hsModN + "/internal/conversation", false, true, ""},
		{"N->internal/voicegraph pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModN, hsModN + "/internal/voicegraph", false, true, ""},
		{"N->eventum pkg", "package", true, hsModN, hsModN + "/internal/turnloop", hsModEventum, hsModEventum, false, true, ""},
		{"N->nexum module", "module", true, hsModN, hsModN, hsModNexum, hsModNexum, false, true, ""},
		{"N->A module", "module", true, hsModN, hsModN, hsModA, hsModA, false, false, "n-root-to-ada"},
		{"N->AC module", "module", true, hsModN, hsModN, hsModAC, hsModAC, false, false, "n-root-to-ac"},
		{"N->AC indirect module", "module", false, hsModN, hsModN, hsModAC, hsModAC, false, false, "n-root-to-ac"},
		{"N->AC pkg", "package", true, hsModN, hsModN + "/cmd/nectere-voice", hsModAC, hsModAC + "/turn", false, false, "n-root-to-ac"},
		{"N->AC test", "test", true, hsModN, hsModN + "/internal/voicegraph", hsModAC, hsModAC + "/turn", false, false, "n-root-to-ac"},
		{"N->AC reachable", "reachable", false, hsModN, hsModN + "/cmd/dag-runner", hsModAC, hsModAC + "/turn", false, false, "n-root-to-ac"},
		{"N->AV pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModAV, hsModAV, false, false, "n-root-to-ada"},
		{"N->AN pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModAN, hsModAN, false, false, "n-root-to-ada"},
		{"N->AO pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModAO, hsModAO, false, false, "n-root-to-ada"},
		{"N->AF pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModAF, hsModAF, false, false, "n-root-to-ada"},
		{"N->A_PGWIRECAS pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModAPgwire, hsModAPgwire, false, false, "n-root-to-ada"},
		{"N->NV module", "module", true, hsModN, hsModN, hsModNV, hsModNV, false, false, "n-root-to-nv"},
		{"N->Labs pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModLabs, hsModLabs, false, false, "runtime-to-labs"},
		{"N->ext pkg", "package", true, hsModN, hsModN + "/cmd/dag-runner", hsModExtImpl, hsModExtImpl + "/helpers", false, false, "prod-host-to-extension-impl"},
		{"N/voicecli->server pkg", "package", true, hsModN, hsModN + "/voicecli", hsModN, hsModN + "/internal/server", false, false, "n-voicecli-to-server"},
		{"N/voicecli->swarm reachable", "reachable", false, hsModN, hsModN + "/voicecli", hsModN, hsModN + "/internal/swarm", false, false, "n-voicecli-to-server"},
		{"N/voicecli->manager pkg", "package", true, hsModN, hsModN + "/voicecli", hsModN, hsModN + "/internal/manager", false, false, "n-voicecli-to-server"},

		// --- Row 2: A root (ada) ---
		{"A->mater module", "module", true, hsModA, hsModA, hsModMater, hsModMater, false, true, ""},
		{"A->tatrix pkg", "package", true, hsModA, hsModA + "/cmd/ada", hsModA, hsModA + "/tatrix", false, true, ""},
		{"A->self pkg", "package", true, hsModA, hsModA + "/cmd/ada", hsModA, hsModA + "/self", false, true, ""},
		{"A->eventum/adapter/nectere pkg", "package", true, hsModA, hsModA + "/adapters/eventum", hsModEventum, hsModEventum + "/adapter/nectere", false, true, ""},
		{"A->pgwire module", "module", true, hsModA, hsModA, hsModPgwire, hsModPgwire, false, true, ""},
		{"A->memoria/mater module", "module", true, hsModA, hsModA, hsModMemMater, hsModMemMater, false, true, ""},
		{"A->N module", "module", true, hsModA, hsModA, hsModN, hsModN, false, false, "a-root-to-nectere"},
		{"A->N_SDK indirect module", "module", false, hsModA, hsModA, hsModNSDK, hsModNSDK, false, false, "a-root-to-nectere"},
		{"A->N_RUNTIME module", "module", true, hsModA, hsModA, hsModNRuntime, hsModNRuntime, false, false, "a-root-to-nectere"},
		{"A->NV pkg", "package", true, hsModA, hsModA + "/cmd/ada", hsModNV, hsModNV, false, false, "a-root-to-nectere"},
		{"A->N_INTEGRATION test", "test", true, hsModA, hsModA, hsModNInteg, hsModNInteg, false, false, "a-root-to-nectere"},
		{"A->AC module", "module", true, hsModA, hsModA, hsModAC, hsModAC, false, false, "a-root-to-ac"},
		{"A->AC indirect module", "module", false, hsModA, hsModA, hsModAC, hsModAC, false, false, "a-root-to-ac"},
		{"A->AV module", "module", true, hsModA, hsModA, hsModAV, hsModAV, false, false, "a-root-to-optional-module"},
		{"A->AN module", "module", true, hsModA, hsModA, hsModAN, hsModAN, false, false, "a-root-to-optional-module"},
		{"A->AO pkg", "package", true, hsModA, hsModA + "/cmd/ada", hsModAO, hsModAO, false, false, "a-root-to-optional-module"},
		{"A->AF module", "module", true, hsModA, hsModA, hsModAF, hsModAF, false, false, "a-root-to-optional-module"},
		{"A->A_PGWIRECAS module", "module", true, hsModA, hsModA, hsModAPgwire, hsModAPgwire, false, false, "a-root-to-optional-module"},
		{"A->ext pkg", "package", true, hsModA, hsModA + "/cmd/ada", hsModExtImpl, hsModExtImpl, false, false, "prod-host-to-extension-impl"},
		{"A->Labs test", "test", true, hsModA, hsModA, hsModLabs, hsModLabs, false, false, "runtime-to-labs"},
		// Pre-split: ada/conversation owned by A root must FAIL when importing AC.
		{"presplit A(ada/conversation)->AC", "package", true, hsModA, hsModA + "/conversation", hsModAC, hsModAC + "/turn", false, false, "a-root-to-ac"},
		{"presplit A(ada/adapters/nectere)->N", "package", true, hsModA, hsModA + "/adapters/nectere", hsModN, hsModN + "/turnloopapi", false, false, "a-root-to-nectere"},

		// --- Row 3: AC (ada-conversation) ---
		{"AC->fari/wire module", "module", true, hsModAC, hsModAC, hsModFariWire, hsModFariWire, false, true, ""},
		{"AC->external transitive", "reachable", false, hsModAC, hsModAC + "/turn", hsModExternal, hsModExternal, false, true, ""},
		{"AC->stdlib pkg", "package", true, hsModAC, hsModAC + "/turn", "", "context", true, true, ""},
		{"AC->N module", "module", true, hsModAC, hsModAC, hsModN, hsModN, false, false, "ac-to-nectere"},
		{"AC->N_SDK module", "module", false, hsModAC, hsModAC, hsModNSDK, hsModNSDK, false, false, "ac-to-nectere"},
		{"AC->NV pkg", "package", true, hsModAC, hsModAC + "/turn", hsModNV, hsModNV, false, false, "ac-to-nectere"},
		{"AC->A module", "module", true, hsModAC, hsModAC, hsModA, hsModA, false, false, "ac-to-ada"},
		{"AC->AV test", "test", true, hsModAC, hsModAC + "/turn", hsModAV, hsModAV, false, false, "ac-to-ada"},
		{"AC->AN reachable", "reachable", false, hsModAC, hsModAC + "/turn", hsModAN, hsModAN, false, false, "ac-to-ada"},
		{"AC->AO pkg", "package", true, hsModAC, hsModAC + "/turn", hsModAO, hsModAO, false, false, "ac-to-ada"},
		{"AC->AF pkg", "package", true, hsModAC, hsModAC + "/turn", hsModAF, hsModAF, false, false, "ac-to-ada"},
		{"AC->ext pkg", "package", true, hsModAC, hsModAC + "/turn", hsModExtImpl, hsModExtImpl, false, false, "prod-host-to-extension-impl"},
		{"AC->Labs module", "module", true, hsModAC, hsModAC, hsModLabs, hsModLabs, false, false, "runtime-to-labs"},

		// --- Row 4: NV (nectere/voice) ---
		{"NV->AC module", "module", true, hsModNV, hsModNV, hsModAC, hsModAC, false, true, ""},
		{"NV->AC/turn pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModAC, hsModAC + "/turn", false, true, ""},
		{"NV->N module", "module", true, hsModNV, hsModNV, hsModN, hsModN, false, true, ""},
		{"NV->N/voicecli pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/voicecli", false, true, ""},
		{"NV->N/timingapi reachable via voicecli", "reachable", false, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/voicegraph/timingapi", false, true, ""},
		{"NV->N/turnwire reachable via voicecli", "reachable", false, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/turnwire", false, true, ""},
		{"NV->N/turnwire subpkg reachable", "reachable", false, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/turnwire/sub", false, false, "nv-reachable-nectere-internal"},
		{"NV->N_SDK indirect module", "module", false, hsModNV, hsModNV, hsModNSDK, hsModNSDK, false, true, ""},
		{"NV->fari/wire indirect module", "module", false, hsModNV, hsModNV, hsModFariWire, hsModFariWire, false, true, ""},
		{"NV->A module", "module", true, hsModNV, hsModNV, hsModA, hsModA, false, false, "nv-to-ada"},
		{"NV->AF pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModAF, hsModAF, false, false, "nv-to-ada"},
		{"NV->AV pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModAV, hsModAV, false, false, "nv-to-ada"},
		{"NV->AN pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModAN, hsModAN, false, false, "nv-to-ada"},
		{"NV->AO pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModAO, hsModAO, false, false, "nv-to-ada"},
		{"NV->N_RUNTIME module", "module", true, hsModNV, hsModNV, hsModNRuntime, hsModNRuntime, false, false, "nv-to-nectere-sub"},
		{"NV->N_INTEGRATION test", "test", true, hsModNV, hsModNV, hsModNInteg, hsModNInteg, false, false, "nv-to-nectere-sub"},
		{"NV->N/server direct", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/server", false, false, "nv-to-nectere-server"},
		{"NV->N/server reachable", "reachable", false, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/server", false, false, "nv-to-nectere-server"},
		{"NV->N/swarm reachable", "reachable", false, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/swarm", false, false, "nv-to-nectere-server"},
		{"NV->N/manager reachable", "reachable", false, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/manager", false, false, "nv-to-nectere-server"},
		{"NV->N/timingapi direct", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/voicegraph/timingapi", false, false, "nv-direct-nectere-internal"},
		{"NV->N/timingapi direct test", "test", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/voicegraph/timingapi", false, false, "nv-direct-nectere-internal"},
		{"NV->N/turnwire direct", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/turnwire", false, false, "nv-direct-nectere-internal"},
		{"NV->N/turnwire direct test", "test", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/turnwire", false, false, "nv-direct-nectere-internal"},
		{"NV->N/voicegraph reachable", "reachable", false, hsModNV, hsModNV + "/cmd/nectere-voice", hsModN, hsModN + "/internal/voicegraph", false, false, "nv-reachable-nectere-internal"},
		{"NV->ext pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModExtImpl, hsModExtImpl, false, false, "prod-host-to-extension-impl"},
		{"NV->Labs pkg", "package", true, hsModNV, hsModNV + "/cmd/nectere-voice", hsModLabs, hsModLabs, false, false, "runtime-to-labs"},

		// --- Row 5: AV (ada/conversation) ---
		{"AV->A module", "module", true, hsModAV, hsModAV, hsModA, hsModA, false, true, ""},
		{"AV->A/internal/adacli pkg", "package", true, hsModAV, hsModAV + "/cli", hsModA, hsModA + "/internal/adacli", false, true, ""},
		{"AV->AC module", "module", true, hsModAV, hsModAV, hsModAC, hsModAC, false, true, ""},
		{"AV->AC/turn pkg", "package", true, hsModAV, hsModAV, hsModAC, hsModAC + "/turn", false, true, ""},
		{"AV->N module", "module", true, hsModAV, hsModAV, hsModN, hsModN, false, false, "av-to-nectere"},
		{"AV->N_SDK indirect module", "module", false, hsModAV, hsModAV, hsModNSDK, hsModNSDK, false, false, "av-to-nectere"},
		{"AV->NV pkg", "package", true, hsModAV, hsModAV, hsModNV, hsModNV, false, false, "av-to-nectere"},
		{"AV->AN module", "module", true, hsModAV, hsModAV, hsModAN, hsModAN, false, false, "av-to-ada-sibling"},
		{"AV->AO pkg", "package", true, hsModAV, hsModAV, hsModAO, hsModAO, false, false, "av-to-ada-sibling"},
		{"AV->AF module", "module", true, hsModAV, hsModAV, hsModAF, hsModAF, false, false, "av-to-ada-sibling"},
		{"AV->A_PGWIRECAS pkg", "package", true, hsModAV, hsModAV, hsModAPgwire, hsModAPgwire, false, false, "av-to-ada-sibling"},
		{"AV->Labs test", "test", true, hsModAV, hsModAV, hsModLabs, hsModLabs, false, false, "runtime-to-labs"},
		{"AV->ext pkg", "package", true, hsModAV, hsModAV, hsModExtImpl, hsModExtImpl, false, false, "prod-host-to-extension-impl"},

		// --- Row 6: AN (ada/adapters/nectere) ---
		{"AN->A module", "module", true, hsModAN, hsModAN, hsModA, hsModA, false, true, ""},
		{"AN->A/delivery pkg", "package", true, hsModAN, hsModAN, hsModA, hsModA + "/adapters/internal/delivery", false, true, ""},
		{"AN->eventum pkg", "package", true, hsModAN, hsModAN, hsModEventum, hsModEventum, false, true, ""},
		{"AN->N module", "module", true, hsModAN, hsModAN, hsModN, hsModN, false, true, ""},
		{"AN->N/turnloopapi pkg", "package", true, hsModAN, hsModAN, hsModN, hsModN + "/turnloopapi", false, true, ""},
		{"AN->N/internal reachable via turnloopapi", "reachable", false, hsModAN, hsModAN, hsModN, hsModN + "/internal/turnloop/contract", false, true, ""},
		{"AN->N/swarm reachable via turnloopapi", "reachable", false, hsModAN, hsModAN, hsModN, hsModN + "/internal/swarm", false, true, ""},
		{"AN->N_SDK indirect module", "module", false, hsModAN, hsModAN, hsModNSDK, hsModNSDK, false, true, ""},
		{"AN/cmd/ada->A/self pkg", "package", true, hsModAN, hsModAN + "/cmd/ada", hsModA, hsModA + "/self", false, true, ""},
		{"AN/cli->A/self pkg", "package", true, hsModAN, hsModAN + "/cli", hsModA, hsModA + "/self", false, true, ""},
		{"AN->AC module", "module", true, hsModAN, hsModAN, hsModAC, hsModAC, false, false, "an-to-ac"},
		{"AN->AV module", "module", true, hsModAN, hsModAN, hsModAV, hsModAV, false, false, "an-to-ada-sibling"},
		{"AN->AO pkg", "package", true, hsModAN, hsModAN, hsModAO, hsModAO, false, false, "an-to-ada-sibling"},
		{"AN->AF module", "module", true, hsModAN, hsModAN, hsModAF, hsModAF, false, false, "an-to-ada-sibling"},
		{"AN->A_PGWIRECAS pkg", "package", true, hsModAN, hsModAN, hsModAPgwire, hsModAPgwire, false, false, "an-to-ada-sibling"},
		{"AN->NV pkg", "package", true, hsModAN, hsModAN, hsModNV, hsModNV, false, false, "an-to-nectere-sibling"},
		{"AN->N_RUNTIME module", "module", true, hsModAN, hsModAN, hsModNRuntime, hsModNRuntime, false, false, "an-to-nectere-sibling"},
		{"AN->N/internal direct", "package", true, hsModAN, hsModAN, hsModN, hsModN + "/internal/turnloop/contract", false, false, "an-direct-nectere-internal"},
		{"AN->N/cmd direct", "package", true, hsModAN, hsModAN, hsModN, hsModN + "/cmd/dag-runner", false, false, "an-direct-nectere-cmd"},
		{"AN root->A/self direct", "package", true, hsModAN, hsModAN, hsModA, hsModA + "/self", false, false, "an-receiver-to-sui"},
		{"AN root->A/self/internal direct", "package", true, hsModAN, hsModAN, hsModA, hsModA + "/self/internal/encoding", false, false, "an-receiver-to-sui"},
		{"AN root->A/self reachable", "reachable", false, hsModAN, hsModAN, hsModA, hsModA + "/self", false, true, ""},
		{"AN root->A/self/internal reachable", "reachable", false, hsModAN, hsModAN, hsModA, hsModA + "/self/internal/encoding", false, true, ""},
		{"AN root->A/sharedstore direct", "package", true, hsModAN, hsModAN, hsModA, hsModA + "/adapters/self/sharedstore", false, false, "an-receiver-to-sui"},
		{"AN root->A/sharedstore reachable", "reachable", false, hsModAN, hsModAN, hsModA, hsModA + "/adapters/self/sharedstore", false, false, "an-receiver-to-sui"},
		{"AN->Labs pkg", "package", true, hsModAN, hsModAN, hsModLabs, hsModLabs, false, false, "runtime-to-labs"},
		{"AN->ext pkg", "package", true, hsModAN, hsModAN, hsModExtImpl, hsModExtImpl, false, false, "prod-host-to-extension-impl"},

		// --- Row 7: AO (ada/adapters/self/operational/nectere) ---
		{"AO->A module", "module", true, hsModAO, hsModAO, hsModA, hsModA, false, true, ""},
		{"AO->A/self pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA + "/self", false, true, ""},
		{"AO->A/self/operational pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA + "/adapters/self/operational", false, true, ""},
		{"AO->N module", "module", true, hsModAO, hsModAO, hsModN, hsModN, false, true, ""},
		{"AO->N/turnloopapi pkg", "package", true, hsModAO, hsModAO, hsModN, hsModN + "/turnloopapi", false, true, ""},
		{"AO->N/internal reachable via turnloopapi", "reachable", false, hsModAO, hsModAO, hsModN, hsModN + "/internal/turnloop/contract", false, true, ""},
		{"AO->N_SDK indirect module", "module", false, hsModAO, hsModAO, hsModNSDK, hsModNSDK, false, true, ""},
		{"AO->AC module", "module", true, hsModAO, hsModAO, hsModAC, hsModAC, false, false, "ao-to-ac"},
		{"AO->AV pkg", "package", true, hsModAO, hsModAO, hsModAV, hsModAV, false, false, "ao-to-ada-sibling"},
		{"AO->AN pkg", "package", true, hsModAO, hsModAO, hsModAN, hsModAN, false, false, "ao-to-ada-sibling"},
		{"AO->AF pkg", "package", true, hsModAO, hsModAO, hsModAF, hsModAF, false, false, "ao-to-ada-sibling"},
		{"AO->A_PGWIRECAS pkg", "package", true, hsModAO, hsModAO, hsModAPgwire, hsModAPgwire, false, false, "ao-to-ada-sibling"},
		{"AO->NV pkg", "package", true, hsModAO, hsModAO, hsModNV, hsModNV, false, false, "ao-to-nectere-sibling"},
		{"AO->N/internal direct", "package", true, hsModAO, hsModAO, hsModN, hsModN + "/internal/swarm", false, false, "ao-direct-nectere-internal"},
		{"AO->N/cmd direct", "package", true, hsModAO, hsModAO, hsModN, hsModN + "/cmd/dag-runner", false, false, "ao-to-write-surface"},
		{"AO->A root pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA, false, false, "ao-to-write-surface"},
		{"AO->A/delivery pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA + "/adapters/internal/delivery", false, false, "ao-to-write-surface"},
		{"AO->A/eventum pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA + "/adapters/eventum", false, false, "ao-to-write-surface"},
		{"AO->A/tatrix pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA + "/tatrix", false, false, "ao-to-write-surface"},
		{"AO->A/sharedstore pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA + "/adapters/self/sharedstore", false, false, "ao-to-write-surface"},
		{"AO->A/cmd pkg", "package", true, hsModAO, hsModAO, hsModA, hsModA + "/cmd/ada", false, false, "ao-to-write-surface"},
		{"AO->Labs pkg", "package", true, hsModAO, hsModAO, hsModLabs, hsModLabs, false, false, "runtime-to-labs"},
		{"AO->ext pkg", "package", true, hsModAO, hsModAO, hsModExtImpl, hsModExtImpl, false, false, "prod-host-to-extension-impl"},

		// --- Row 8: AF (ada/bundle) ---
		{"AF->A module", "module", true, hsModAF, hsModAF, hsModA, hsModA, false, true, ""},
		{"AF->AV module", "module", true, hsModAF, hsModAF, hsModAV, hsModAV, false, true, ""},
		{"AF->AN module", "module", true, hsModAF, hsModAF, hsModAN, hsModAN, false, true, ""},
		{"AF->A/adacli direct", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModA, hsModA + "/internal/adacli", false, true, ""},
		{"AF->AV/cli direct", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModAV, hsModAV + "/cli", false, true, ""},
		{"AF->AN/cli direct", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModAN, hsModAN + "/cli", false, true, ""},
		{"AF->AC indirect module", "module", false, hsModAF, hsModAF, hsModAC, hsModAC, false, true, ""},
		{"AF->AC reachable", "reachable", false, hsModAF, hsModAF + "/cmd/ada", hsModAC, hsModAC + "/turn", false, true, ""},
		{"AF->N indirect module", "module", false, hsModAF, hsModAF, hsModN, hsModN, false, true, ""},
		{"AF->N reachable", "reachable", false, hsModAF, hsModAF + "/cmd/ada", hsModN, hsModN + "/turnloopapi", false, true, ""},
		{"AF->N_SDK indirect module", "module", false, hsModAF, hsModAF, hsModNSDK, hsModNSDK, false, true, ""},
		{"AF->delivery reachable via AN", "reachable", false, hsModAF, hsModAF + "/cmd/ada", hsModA, hsModA + "/adapters/internal/delivery", false, true, ""},
		{"AF->AC direct module", "module", true, hsModAF, hsModAF, hsModAC, hsModAC, false, false, "af-direct-ac"},
		{"AF->AC direct pkg", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModAC, hsModAC + "/turn", false, false, "af-direct-ac"},
		{"AF->N direct module", "module", true, hsModAF, hsModAF, hsModN, hsModN, false, false, "af-direct-nectere"},
		{"AF->N/server direct pkg", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModN, hsModN + "/internal/server", false, false, "af-direct-nectere"},
		{"AF->N_SDK direct module", "module", true, hsModAF, hsModAF, hsModNSDK, hsModNSDK, false, false, "af-direct-nectere"},
		{"AF->delivery direct pkg", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModA, hsModA + "/adapters/internal/delivery", false, false, "af-direct-authority"},
		{"AF->tatrix direct pkg", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModA, hsModA + "/tatrix", false, false, "af-direct-authority"},
		{"AF->NV reachable", "reachable", false, hsModAF, hsModAF + "/cmd/ada", hsModNV, hsModNV, false, false, "af-to-nv"},
		{"AF->AO module", "module", false, hsModAF, hsModAF, hsModAO, hsModAO, false, false, "af-to-unbundled-ada"},
		{"AF->A_PGWIRECAS module", "module", false, hsModAF, hsModAF, hsModAPgwire, hsModAPgwire, false, false, "af-to-unbundled-ada"},
		{"AF->N_RUNTIME module", "module", false, hsModAF, hsModAF, hsModNRuntime, hsModNRuntime, false, false, "af-to-nectere-sub"},
		{"AF->Labs pkg", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModLabs, hsModLabs, false, false, "runtime-to-labs"},
		{"AF->ext pkg", "package", true, hsModAF, hsModAF + "/cmd/ada", hsModExtImpl, hsModExtImpl, false, false, "prod-host-to-extension-impl"},

		// --- Row 9: A_PGWIRECAS, Mater, SDK, Labs, Integration ---
		{"pgwirecas->A module", "module", true, hsModAPgwire, hsModAPgwire, hsModA, hsModA, false, true, ""},
		{"pgwirecas->A/adacli test", "test", true, hsModAPgwire, hsModAPgwire, hsModA, hsModA + "/internal/adacli", false, true, ""},
		{"pgwirecas->pgwire module", "module", true, hsModAPgwire, hsModAPgwire, hsModPgwire, hsModPgwire, false, true, ""},
		{"pgwirecas->mater/checkpoint test", "test", true, hsModAPgwire, hsModAPgwire, hsModMater, hsModMater + "/checkpoint", false, true, ""},
		{"pgwirecas->N module", "module", true, hsModAPgwire, hsModAPgwire, hsModN, hsModN, false, false, "pgwirecas-to-nectere"},
		{"pgwirecas->AC module", "module", true, hsModAPgwire, hsModAPgwire, hsModAC, hsModAC, false, false, "pgwirecas-to-ac"},
		{"pgwirecas->AN pkg", "package", true, hsModAPgwire, hsModAPgwire, hsModAN, hsModAN, false, false, "pgwirecas-to-ada-optional"},
		{"pgwirecas->Labs pkg", "package", true, hsModAPgwire, hsModAPgwire, hsModLabs, hsModLabs, false, false, "runtime-to-labs"},
		{"mater->pgwire module", "module", true, hsModMater, hsModMater, hsModPgwire, hsModPgwire, false, true, ""},
		{"mater->AC module", "module", true, hsModMater, hsModMater, hsModAC, hsModAC, false, false, "mater-to-host"},
		{"mater->NV module", "module", true, hsModMater, hsModMater, hsModNV, hsModNV, false, false, "mater-to-host"},
		{"mater->AV reachable", "reachable", false, hsModMater, hsModMater + "/kernel", hsModAV, hsModAV, false, false, "mater-to-host"},
		{"mater->pgwire/driver reachable", "reachable", false, hsModMater, hsModMater + "/kernel", hsModPgwire, hsModPgwire + "/driver", false, false, "mater-pure-to-storage-or-driver"},
		{"N_SDK->N module", "module", true, hsModNSDK, hsModNSDK, hsModN, hsModN, false, false, "sdk-to-host-internal"},
		{"N_SDK->NV module", "module", true, hsModNSDK, hsModNSDK, hsModNV, hsModNV, false, false, "sdk-to-host-internal"},
		{"N_SDK->A module", "module", true, hsModNSDK, hsModNSDK, hsModA, hsModA, false, false, "sdk-to-host-internal"},
		{"N_SDK->AC module", "module", true, hsModNSDK, hsModNSDK, hsModAC, hsModAC, false, false, "sdk-to-host-internal"},
		{"N_SDK->stdlib pkg", "package", true, hsModNSDK, hsModNSDK + "/exthelper", "", "encoding/json", true, true, ""},
		{"eventum->AC pkg", "package", true, hsModEventum, hsModEventum + "/trigger", hsModAC, hsModAC + "/turn", false, false, "eventum-to-ada"},
		{"eventum->AV pkg", "package", true, hsModEventum, hsModEventum + "/trigger", hsModAV, hsModAV, false, false, "eventum-to-ada"},
		{"Labs->AC pkg", "package", true, hsModLabs, hsModLabs + "/eval", hsModAC, hsModAC + "/turn", false, true, ""},
		{"Labs->N pkg", "package", true, hsModLabs, hsModLabs + "/eval", hsModN, hsModN + "/turnloopapi", false, true, ""},
		{"Labs->A pkg", "package", true, hsModLabs, hsModLabs + "/eval", hsModA, hsModA, false, true, ""},
		{"Labs->AV pkg", "package", true, hsModLabs, hsModLabs + "/eval", hsModAV, hsModAV, false, true, ""},
		{"Labs->NV pkg", "package", true, hsModLabs, hsModLabs + "/eval", hsModNV, hsModNV, false, true, ""},
		{"N_INTEGRATION->ext test", "test", true, hsModNInteg, hsModNInteg, hsModExtImpl, hsModExtImpl + "/helpers", false, true, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v, err := archpolicy.TryArchpolicyCheckOwnedEdge(tc.layer, tc.isDirect, tc.fromMod, tc.fromPkg, tc.toMod, tc.toPkg, tc.toStd)
			if err != nil {
				t.Fatalf("TryArchpolicyCheckOwnedEdge failed: %v", err)
			}
			if v.Allowed != tc.allowed || v.RuleId != tc.wantRule {
				t.Errorf("got allowed=%v rule=%q (%s), want allowed=%v rule=%q", v.Allowed, v.RuleId, v.Reason, tc.allowed, tc.wantRule)
			}
		})
	}
}

func TestArchPolicyHostSplitRuntimeHandoffs(t *testing.T) {
	approved := []runtimeHandoff{
		{ID: "ada-eventum-bridge", From: "ada", To: "eventum", Protocol: "eventum-local-executor", ProtocolVersion: "v1", DecisionOwner: "tatrix/ada"},
		{ID: "ada-nectere-adapter", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "shared-dual-veto"},
		{ID: "mater-pgwire-cas", From: "mater", To: "pgwire", Protocol: "pgwire-cas-store", ProtocolVersion: "v1", DecisionOwner: "host"},
		{ID: "mater-ckpt-cas", From: "mater/checkpoint", To: "pgwire/cas", Protocol: "pgwire-cas-store", ProtocolVersion: "v1", DecisionOwner: "host"},
		{ID: "nectere-exthelper-ndjson", From: "nectere", To: "nectere-sdk", Protocol: "exthelper-ndjson", ProtocolVersion: "v1", DecisionOwner: "nectere-host"},
		{ID: "nectere-voice-conversation", From: "nectere", To: "ada-conversation", Protocol: "ada-conversation-turn", ProtocolVersion: "v1", DecisionOwner: "nectere-host"},
		{ID: "ada-host-conversation", From: "ada", To: "ada-conversation", Protocol: "ada-conversation-turn", ProtocolVersion: "v1", DecisionOwner: "ada"},
		{ID: "ada-nectere-review-port", From: "ada/adapters/nectere", To: "nectere", Protocol: "nectere-review-port-http", ProtocolVersion: "v1", DecisionOwner: "shared-dual-veto"},
		{ID: "nectere-voice-client-host", From: "nectere/voice", To: "nectere", Protocol: "nectere-voice-http", ProtocolVersion: "v1", DecisionOwner: "nectere-host"},
	}
	for _, h := range approved {
		v, err := checkRuntimeHandoffViaFari(h)
		if err != nil || !v.Allowed {
			t.Errorf("approved handoff %s rejected: v=%+v err=%v", h.ID, v, err)
		}
	}

	rejected := []struct {
		name     string
		h        runtimeHandoff
		wantRule string
	}{
		{"missing owner", runtimeHandoff{ID: "r1", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "   "}, "missing-handoff-owner"},
		{"missing protocol", runtimeHandoff{ID: "r2", From: "ada", To: "nectere", Protocol: "", ProtocolVersion: "v1", DecisionOwner: "dual"}, "missing-protocol-metadata"},
		{"missing version", runtimeHandoff{ID: "r3", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "", DecisionOwner: "dual"}, "missing-protocol-metadata"},
		{"wrong version", runtimeHandoff{ID: "r4", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v2", DecisionOwner: "dual"}, "unapproved-runtime-handoff"},
		{"wrong protocol", runtimeHandoff{ID: "r5", From: "ada", To: "nectere", Protocol: "loopback", ProtocolVersion: "v1", DecisionOwner: "dual"}, "unapproved-runtime-handoff"},
		{"reversed direction", runtimeHandoff{ID: "r6", From: "nectere", To: "ada", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "dual"}, "unapproved-runtime-handoff"},
		{"prefix not exact", runtimeHandoff{ID: "r7", From: "ada/foo", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "dual"}, "unapproved-runtime-handoff"},
		{"lookalike provider", runtimeHandoff{ID: "r8", From: "ada-conversation", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "dual"}, "unapproved-runtime-handoff"},
		{"wildcard", runtimeHandoff{ID: "r9", From: "*", To: "*", Protocol: "any", ProtocolVersion: "v1", DecisionOwner: "ops"}, "unapproved-runtime-handoff"},
		{"arbitrary pair", runtimeHandoff{ID: "r10", From: "foo", To: "bar", Protocol: "p", ProtocolVersion: "v1", DecisionOwner: "ops"}, "unapproved-runtime-handoff"},
		{"universal labs", runtimeHandoff{ID: "r11", From: "ada", To: "catena-labs", Protocol: "p", ProtocolVersion: "v1", DecisionOwner: "ops"}, "runtime-to-labs"},
		{"universal sdk", runtimeHandoff{ID: "r12", From: "nectere-sdk", To: "nectere-host", Protocol: "p", ProtocolVersion: "v1", DecisionOwner: "ops"}, "sdk-to-host-internal"},
		{"universal pgwire", runtimeHandoff{ID: "r13", From: "pgwire", To: "mater", Protocol: "p", ProtocolVersion: "v1", DecisionOwner: "ops"}, "pgwire-to-mater"},
		{"universal eventum", runtimeHandoff{ID: "r14", From: "eventum", To: "tatrix", Protocol: "p", ProtocolVersion: "v1", DecisionOwner: "ops"}, "eventum-to-ada"},
		{"universal mater", runtimeHandoff{ID: "r15", From: "mater", To: "nexum", Protocol: "p", ProtocolVersion: "v1", DecisionOwner: "ops"}, "mater-to-nexum"},
		{"review-port wrong protocol", runtimeHandoff{ID: "r16", From: "ada/adapters/nectere", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "dual"}, "unapproved-runtime-handoff"},
		{"review-port wrong version", runtimeHandoff{ID: "r17", From: "ada/adapters/nectere", To: "nectere", Protocol: "nectere-review-port-http", ProtocolVersion: "v2", DecisionOwner: "dual"}, "unapproved-runtime-handoff"},
		{"review-port missing owner", runtimeHandoff{ID: "r18", From: "ada/adapters/nectere", To: "nectere", Protocol: "nectere-review-port-http", ProtocolVersion: "v1", DecisionOwner: ""}, "missing-handoff-owner"},
		{"voice-http wrong protocol", runtimeHandoff{ID: "r19", From: "nectere/voice", To: "nectere", Protocol: "ada-conversation-turn", ProtocolVersion: "v1", DecisionOwner: "nectere-host"}, "unapproved-runtime-handoff"},
		{"voice-http wrong version", runtimeHandoff{ID: "r20", From: "nectere/voice", To: "nectere", Protocol: "nectere-voice-http", ProtocolVersion: "v2", DecisionOwner: "nectere-host"}, "unapproved-runtime-handoff"},
		{"voice-http missing owner", runtimeHandoff{ID: "r21", From: "nectere/voice", To: "nectere", Protocol: "nectere-voice-http", ProtocolVersion: "v1", DecisionOwner: ""}, "missing-handoff-owner"},
		{"voice-http reversed direction", runtimeHandoff{ID: "r22", From: "nectere", To: "nectere/voice", Protocol: "nectere-voice-http", ProtocolVersion: "v1", DecisionOwner: "nectere-host"}, "unapproved-runtime-handoff"},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			v, err := checkRuntimeHandoffViaFari(tc.h)
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if v.Allowed || v.RuleId != tc.wantRule {
				t.Errorf("got allowed=%v rule=%q (%s), want false %q", v.Allowed, v.RuleId, v.Reason, tc.wantRule)
			}
		})
	}

	// Runtime handoffs are strictly separated from import checks.
	v, err := archpolicy.TryArchpolicyCheckOwnedEdge("runtime", true, "ada", "ada", "nectere", "nectere", false)
	if err != nil || v.Allowed || v.RuleId != "runtime-handoff-must-use-protocol-check" {
		t.Fatalf("expected runtime-handoff-must-use-protocol-check, got v=%+v err=%v", v, err)
	}

	// Legacy 3-arg runtime layer must NOT have a broad allow.
	for _, pair := range [][2]string{{"bogus", "bogus"}, {"nectere", "ada"}, {"ada/foo", "nectere"}, {"*", "*"}} {
		lv, lerr := archpolicy.TryArchpolicyCheckEdge("runtime", pair[0], pair[1])
		if lerr != nil || lv.Allowed || lv.RuleId != "unapproved-runtime-handoff" {
			t.Errorf("legacy runtime %s->%s: got v=%+v err=%v, want unapproved-runtime-handoff", pair[0], pair[1], lv, lerr)
		}
	}

	// Duplicate handoff lacking owner must not be masked by an earlier owned duplicate.
	prof := &candidateProfile{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "dup-ownerless-handoff",
		RuntimeHandoffs: []runtimeHandoff{
			{ID: "h1", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "dual-veto"},
			{ID: "h2", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: ""},
		},
	}
	if err := evaluateCandidateProfile(prof, true); err != nil {
		t.Fatal(err)
	}
	if len(prof.Violations) != 1 || prof.Violations[0].RuleID != "missing-handoff-owner" {
		t.Fatalf("expected 1 missing-handoff-owner violation, got %+v", prof.Violations)
	}
}

func hasEdgeRule(vs []edgeViolation, rule, layer, from, to string) (edgeViolation, bool) {
	for _, v := range vs {
		if v.RuleID == rule && (layer == "" || v.Layer == layer) && (from == "" || v.From == from) && (to == "" || v.To == to) {
			return v, true
		}
	}
	return edgeViolation{}, false
}

func TestArchPolicyHostSplitEdgeCases(t *testing.T) {
	t.Run("missing_and_spoofed_metadata", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			fm   string
			fp   string
			tm   string
			tp   string
			std  bool
		}{
			{"empty from_mod", "", hsModA, hsModMater, hsModMater, false},
			{"empty to_mod non-stdlib", hsModA, hsModA, "", hsModAC + "/turn", false},
			{"spoofed stdlib", hsModA, hsModA, "", hsModAC + "/turn", true},
			{"spoofed stdlib empty pkg", hsModA, hsModA, "", "", true},
		} {
			v, err := archpolicy.TryArchpolicyCheckOwnedEdge("package", true, tc.fm, tc.fp, tc.tm, tc.tp, tc.std)
			if err != nil || v.Allowed || v.RuleId != "missing-owner-metadata" {
				t.Errorf("%s: got v=%+v err=%v, want missing-owner-metadata", tc.name, v, err)
			}
		}
		if vs, err := evaluateOwnershipScan(nil, ownershipPolicyInput{}); err != nil || len(vs) == 0 {
			t.Fatalf("nil scan result must fail closed, got vs=%+v err=%v", vs, err)
		}
		if vs, err := evaluateOwnershipScan(&ownershipScanResult{
			AuditedRootModule: "",
			Packages:          []ownershipPackageRecord{{ImportPath: hsModA + "/pkg", OwnerModule: ""}},
		}, ownershipPolicyInput{}); err != nil {
			t.Fatal(err)
		} else if _, ok := hasEdgeRule(vs, "missing-owner-metadata", "module", "", ""); !ok {
			t.Fatalf("expected missing-owner-metadata for empty root, got %+v", vs)
		}
	})

	t.Run("transitive_via_third_party_and_whole_closure", func(t *testing.T) {
		// N -> thirdhelper -> AC (both individual hops are not directly banned except the root closure).
		resN := &ownershipScanResult{
			AuditedRootModule: hsModN,
			Expanded:          []string{hsModN + "/cmd/app"},
			Owners: map[string]moduleOwner{
				hsModN + "/cmd/app":      {Path: hsModN},
				hsModExternal + "/relay": {Path: hsModExternal},
				hsModAC + "/turn":        {Path: hsModAC},
			},
			DirectEdges: []directEdge{
				{From: hsModN + "/cmd/app", To: hsModExternal + "/relay", FromModule: hsModN, ToModule: hsModExternal, Kind: "prod"},
				{From: hsModExternal + "/relay", To: hsModAC + "/turn", FromModule: hsModExternal, ToModule: hsModAC, Kind: "prod"},
			},
		}
		vs, err := evaluateOwnershipScan(resN, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		ev, ok := hasEdgeRule(vs, "n-root-to-ac", "reachable", hsModN+"/cmd/app", hsModAC+"/turn")
		if !ok {
			t.Fatalf("expected reachable n-root-to-ac, got %+v", vs)
		}
		wantW := []string{hsModN + "/cmd/app", hsModExternal + "/relay", hsModAC + "/turn"}
		if !slices.Equal(ev.Witness, wantW) {
			t.Fatalf("witness = %v, want %v", ev.Witness, wantW)
		}

		// A -> AV -> AC: whole closure of A fails even though AV -> AC is legal for AV.
		resA := &ownershipScanResult{
			AuditedRootModule: hsModA,
			Expanded:          []string{hsModA + "/app"},
			Owners: map[string]moduleOwner{
				hsModA + "/app":   {Path: hsModA},
				hsModAV:           {Path: hsModAV},
				hsModAC + "/turn": {Path: hsModAC},
			},
			DirectEdges: []directEdge{
				{From: hsModA + "/app", To: hsModAV, FromModule: hsModA, ToModule: hsModAV, Kind: "prod"},
				{From: hsModAV, To: hsModAC + "/turn", FromModule: hsModAV, ToModule: hsModAC, Kind: "prod"},
			},
		}
		vsA, err := evaluateOwnershipScan(resA, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vsA, "a-root-to-optional-module", "package", hsModA+"/app", hsModAV); !ok {
			t.Fatalf("expected a-root-to-optional-module, got %+v", vsA)
		}
		evAC, ok := hasEdgeRule(vsA, "a-root-to-ac", "reachable", hsModA+"/app", hsModAC+"/turn")
		if !ok {
			t.Fatalf("expected reachable a-root-to-ac on whole closure, got %+v", vsA)
		}
		if !slices.Equal(evAC.Witness, []string{hsModA + "/app", hsModAV, hsModAC + "/turn"}) {
			t.Fatalf("unexpected witness %v", evAC.Witness)
		}
	})

	t.Run("test_and_xtest_direct_and_transitive", func(t *testing.T) {
		res := &ownershipScanResult{
			AuditedRootModule: hsModN,
			IncludeTests:      true,
			Expanded:          []string{hsModN + "/pkg"},
			Owners: map[string]moduleOwner{
				hsModN + "/pkg":         {Path: hsModN},
				hsModExternal + "/util": {Path: hsModExternal},
				hsModAC + "/turn":       {Path: hsModAC},
				hsModA + "/tatrix":      {Path: hsModA},
			},
			DirectEdges: []directEdge{
				{From: hsModN + "/pkg", To: hsModExternal + "/util", FromModule: hsModN, ToModule: hsModExternal, Kind: "test"},
				{From: hsModExternal + "/util", To: hsModAC + "/turn", FromModule: hsModExternal, ToModule: hsModAC, Kind: "prod"},
				{From: hsModN + "/pkg", To: hsModA + "/tatrix", FromModule: hsModN, ToModule: hsModA, Kind: "xtest"},
			},
		}
		vs, err := evaluateOwnershipScan(res, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vs, "n-root-to-ac", "test", hsModN+"/pkg", hsModAC+"/turn"); !ok {
			t.Fatalf("expected test-transitive n-root-to-ac, got %+v", vs)
		}
		if _, ok := hasEdgeRule(vs, "n-root-to-ada", "test", hsModN+"/pkg", hsModA+"/tatrix"); !ok {
			t.Fatalf("expected direct xtest n-root-to-ada, got %+v", vs)
		}
	})

	t.Run("ambiguous_owner_and_lookalike_boundary", func(t *testing.T) {
		// Old + new provider ambiguity via C01 resolveOwnershipFromGoList.
		pkgs := []goListPkgMeta{
			{ImportPath: hsModA + "/conversation", Module: &goListModuleMeta{Path: hsModA, Version: "v0.4.4"}},
			{ImportPath: hsModA + "/conversation [example.com/r.test]", Module: &goListModuleMeta{Path: hsModAV, Version: "v0.1.0"}},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{hsModA + "/conversation": true}, moduleOwner{Path: hsModA}, ownershipScanOptions{}, "")
		vs, err := evaluateOwnershipScan(res, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vs, "ambiguous-owner", "module", "", ""); !ok {
			t.Fatalf("expected ambiguous-owner, got %+v", vs)
		}

		// Forged lookalike slash-boundary mismatch (ada claiming ada-conversation/turn).
		forged := &ownershipScanResult{
			AuditedRootModule: hsModA,
			Expanded:          []string{hsModA + "/app"},
			DirectEdges: []directEdge{
				{From: hsModA + "/app", To: hsModAC + "/turn", FromModule: hsModA, ToModule: hsModA, Kind: "prod"},
			},
		}
		vsF, err := evaluateOwnershipScan(forged, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vsF, "unknown-owner", "package", hsModAC+"/turn", hsModAC+"/turn"); !ok {
			t.Fatalf("expected unknown-owner on forged lookalike boundary, got %+v", vsF)
		}
	})

	t.Run("missing_optional_module_and_local_replace", func(t *testing.T) {
		base := &ownershipScanResult{
			AuditedRootModule: hsModAF,
			Expanded:          []string{hsModAF + "/cmd/ada"},
			Owners:            map[string]moduleOwner{hsModAF + "/cmd/ada": {Path: hsModAF}},
		}
		vsMissing, err := evaluateOwnershipScan(base, ownershipPolicyInput{
			RequiredFullProfileModules: []string{hsModAV, hsModAN},
			PresentModules:             map[string]bool{hsModAF: true, hsModA: true, hsModAV: true},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vsMissing, "missing-optional-module", "module", hsModAF, hsModAN); !ok {
			t.Fatalf("expected missing-optional-module for AN, got %+v", vsMissing)
		}
		vsOK, err := evaluateOwnershipScan(base, ownershipPolicyInput{
			RequiredFullProfileModules: []string{hsModAV, hsModAN},
			PresentModules:             map[string]bool{hsModAF: true, hsModA: true, hsModAV: true, hsModAN: true},
		})
		if err != nil || len(vsOK) != 0 {
			t.Fatalf("expected 0 violations with all optional modules present, got vs=%+v err=%v", vsOK, err)
		}
		vsRep, err := evaluateOwnershipScan(base, ownershipPolicyInput{
			Replaces: []modReplace{{Old: hsModAV, New: "../conversation", Local: true}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vsRep, "local-replace-in-release", "module", hsModAF, hsModAV); !ok {
			t.Fatalf("expected local-replace-in-release, got %+v", vsRep)
		}
	})

	t.Run("candidate_profile_uses_actual_owner_module", func(t *testing.T) {
		makeProf := func(ownerMod string) *candidateProfile {
			return &candidateProfile{
				SchemaVersion: candidateProfileSchema,
				ProfileName:   "owner-" + ownerMod,
				Packages: packageView{
					Binary: []packageDeps{{
						Repo: "ada", Pattern: "./conversation", Profile: "binary",
						ImportPath:        hsModA + "/conversation",
						OwnerModule:       ownerMod,
						AuditedRootModule: ownerMod,
						DirectEdges: []directEdge{
							{From: hsModA + "/conversation", To: hsModAC + "/turn", FromModule: ownerMod, ToModule: hsModAC, Kind: "prod"},
						},
						Deps: []string{hsModAC + "/turn"},
					}},
				},
			}
		}
		pre := makeProf(hsModA)
		if err := evaluateCandidateProfile(pre, true); err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(pre.Violations, "a-root-to-ac", "package", hsModA+"/conversation", hsModAC+"/turn"); !ok {
			t.Fatalf("pre-split profile should fail with a-root-to-ac, got %+v", pre.Violations)
		}
		post := makeProf(hsModAV)
		if err := evaluateCandidateProfile(post, true); err != nil {
			t.Fatal(err)
		}
		if len(post.Violations) != 0 {
			t.Fatalf("split AV profile should pass, got %+v", post.Violations)
		}

		// ModuleEdges matching Modules must deduplicate and preserve Indirect=true (e.g. AF -> AC indirect).
		afProf := &candidateProfile{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "af-indirect-module-edges",
			Modules: []moduleRecord{{
				Repo: "ada", GoModPath: "ada/bundle/go.mod", Module: hsModAF,
				Requires: []modRequire{{Module: hsModAC, Version: "v0.2.1", Indirect: true}},
			}},
			ModuleEdges: []archEdge{{
				Layer: "module", From: hsModAF, To: hsModAC, Indirect: true, Via: "ada/bundle/go.mod",
			}},
		}
		if err := evaluateCandidateProfile(afProf, true); err != nil {
			t.Fatal(err)
		}
		if len(afProf.Violations) != 0 {
			t.Fatalf("AF indirect module require + mirrored ModuleEdge should pass, got %+v", afProf.Violations)
		}
		adaProf := &candidateProfile{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "ada-dedup-module-edges",
			Modules: []moduleRecord{{
				Repo: "ada", GoModPath: "ada/go.mod", Module: hsModA,
				Requires: []modRequire{{Module: hsModAC, Version: "v0.2.1"}},
			}},
			ModuleEdges: []archEdge{{
				Layer: "module", From: hsModA, To: hsModAC, Via: "ada/go.mod",
			}},
		}
		if err := evaluateCandidateProfile(adaProf, true); err != nil {
			t.Fatal(err)
		}
		if len(adaProf.Violations) != 1 || adaProf.Violations[0].RuleID != "a-root-to-ac" {
			t.Fatalf("expected exactly 1 deduplicated a-root-to-ac violation, got %+v", adaProf.Violations)
		}
	})

	t.Run("stdlib_vendor_collision_and_self_xtest_owner", func(t *testing.T) {
		// stdlib vendor/golang.org/x/sys/cpu must NOT poison real module-owned golang.org/x/sys/cpu.
		pkgs := []goListPkgMeta{
			{
				ImportPath: hsModN + "/app",
				Module:     &goListModuleMeta{Path: hsModN, Version: "v2.9.0", Main: true},
				Imports:    []string{"golang.org/x/sys/cpu"},
			},
			{
				ImportPath: "vendor/golang.org/x/sys/cpu",
				Standard:   true,
			},
			{
				ImportPath: "golang.org/x/sys/cpu",
				Standard:   false,
				Module:     &goListModuleMeta{Path: "golang.org/x/sys", Version: "v0.49.0"},
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{hsModN + "/app": true}, moduleOwner{Path: hsModN, Main: true}, ownershipScanOptions{}, "")
		if res.Owners["golang.org/x/sys/cpu"].Path != "golang.org/x/sys" {
			t.Fatalf("expected golang.org/x/sys owner preserved alongside stdlib vendor, got %+v", res.Owners["golang.org/x/sys/cpu"])
		}
		if vs, err := evaluateOwnershipScan(res, ownershipPolicyInput{}); err != nil || len(vs) != 0 {
			t.Fatalf("expected 0 violations, got vs=%+v err=%v", vs, err)
		}

		// Non-stdlib vendor/ of a forbidden package must NOT be ignored as stdlib.
		vendBad := []goListPkgMeta{
			{
				ImportPath: hsModN + "/app",
				Module:     &goListModuleMeta{Path: hsModN, Version: "v2.9.0", Main: true},
				Imports:    []string{"vendor/" + hsModAC + "/turn"},
			},
			{
				ImportPath: "vendor/" + hsModAC + "/turn",
				Standard:   false,
				Module:     &goListModuleMeta{Path: hsModAC, Version: "v0.2.1"},
			},
		}
		resBad := resolveOwnershipFromGoList(vendBad, map[string]bool{hsModN + "/app": true}, moduleOwner{Path: hsModN, Main: true}, ownershipScanOptions{}, "")
		if vsBad, err := evaluateOwnershipScan(resBad, ownershipPolicyInput{}); err != nil {
			t.Fatal(err)
		} else if _, ok := hasEdgeRule(vsBad, "n-root-to-ac", "package", hsModN+"/app", hsModAC+"/turn"); !ok {
			t.Fatalf("non-stdlib vendored AC must be rejected, got %+v", vsBad)
		}

		// Self external-test package (pkg_test) inherits pkg.OwnerModule; unrelated unowned *_test fails closed.
		selfTestProf := &candidateProfile{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "self-xtest",
			Packages: packageView{
				Test: []packageDeps{{
					Repo: "ada", Pattern: "./tatrix", Profile: "test",
					ImportPath: hsModA + "/tatrix", OwnerModule: hsModA, AuditedRootModule: hsModA,
					Deps: []string{hsModA + "/tatrix_test"},
				}},
			},
		}
		if err := evaluateCandidateProfile(selfTestProf, true); err != nil {
			t.Fatal(err)
		}
		if len(selfTestProf.Violations) != 0 {
			t.Fatalf("self _test dep should inherit OwnerModule, got %+v", selfTestProf.Violations)
		}
		otherTestProf := &candidateProfile{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "other-unowned-xtest",
			Packages: packageView{
				Test: []packageDeps{{
					Repo: "ada", Pattern: "./tatrix", Profile: "test",
					ImportPath: hsModA + "/tatrix", OwnerModule: hsModA, AuditedRootModule: hsModA,
					Deps: []string{hsModA + "/other_test"},
				}},
			},
		}
		if err := evaluateCandidateProfile(otherTestProf, true); err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(otherTestProf.Violations, "missing-owner-metadata", "test", hsModA+"/tatrix", hsModA+"/other_test"); !ok {
			t.Fatalf("unrelated unowned *_test must fail closed, got %+v", otherTestProf.Violations)
		}
	})
}

func TestArchPolicyHostSplitPlatformSpecificWindows(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		writeTextC01(t, filepath.Join(root, filepath.FromSlash(rel)), body)
	}
	write("ac/go.mod", "module "+hsModAC+"\n\ngo 1.26.0\n")
	write("ac/turn/turn.go", "package turn\nfunc Ok() {}\n")
	write("nectere/go.mod", "module "+hsModN+"\n\ngo 1.26.0\n\nrequire "+hsModAC+" v0.0.0\n\nreplace "+hsModAC+" => ../ac\n")
	write("nectere/plat_linux.go", "//go:build linux\n\npackage nectere\n\nfunc Run() {}\n")
	write("nectere/plat_windows.go", "//go:build windows\n\npackage nectere\n\nimport _ \""+hsModAC+"/turn\"\n\nfunc Run() {}\n")

	invs := inventoryBuildTargets(ownershipScanOptions{
		ModDir:        filepath.Join(root, "nectere"),
		ReposDir:      root,
		GoWork:        "off",
		GoProxy:       "off",
		Pattern:       ".",
		Required:      true,
		FailOnReplace: false,
	}, []buildTargetSpec{
		{GOOS: "linux", GOARCH: "amd64"},
		{GOOS: "windows", GOARCH: "amd64"},
	})
	vs, err := evaluateBuildTargetInventories(invs, ownershipPolicyInput{})
	if err != nil {
		t.Fatal(err)
	}
	var sawWin bool
	for _, v := range vs {
		if strings.Contains(v.Via, "linux/amd64") {
			t.Errorf("unexpected linux/amd64 violation: %+v", v)
		}
		if strings.Contains(v.Via, "windows/amd64") && v.RuleID == "n-root-to-ac" && v.To == hsModAC+"/turn" {
			sawWin = true
		}
	}
	if !sawWin {
		t.Fatalf("expected windows/amd64 n-root-to-ac violation, got %+v", vs)
	}
}

func TestArchPolicyHostSplitOldRootFailsCorrectedTreePasses(t *testing.T) {
	t.Run("old_presplit_roots_fail", func(t *testing.T) {
		root := t.TempDir()
		write := func(rel, body string) {
			t.Helper()
			writeTextC01(t, filepath.Join(root, filepath.FromSlash(rel)), body)
		}
		write("ac/go.mod", "module "+hsModAC+"\n\ngo 1.26.0\n")
		write("ac/turn/turn.go", "package turn\nfunc Ok() {}\n")
		write("nectere/go.mod", "module "+hsModN+"\n\ngo 1.26.0\n\nrequire "+hsModAC+" v0.0.0\n\nreplace "+hsModAC+" => ../ac\n")
		write("nectere/turnloopapi/api.go", "package turnloopapi\nfunc Port() {}\n")
		write("nectere/cmd/nectere-voice/main.go", "package main\nimport _ \""+hsModAC+"/turn\"\nfunc main() {}\n")
		// Old Ada root owns conversation/ and adapters/nectere/ under a single go.mod.
		write("ada/go.mod", "module "+hsModA+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModAC+" v0.0.0\n\t"+hsModN+" v2.0.0\n)\n\nreplace (\n\t"+hsModAC+" => ../ac\n\t"+hsModN+" => ../nectere\n)\n")
		write("ada/conversation/conv.go", "package conversation\nimport _ \""+hsModAC+"/turn\"\n")
		write("ada/adapters/nectere/recv.go", "package nectere\nimport _ \""+hsModN+"/turnloopapi\"\n")

		resN, err := scanModuleOwnership(ownershipScanOptions{ModDir: filepath.Join(root, "nectere"), ReposDir: root, GoWork: "off", GoProxy: "off", Pattern: "./...", Required: true})
		if err != nil {
			t.Fatalf("scan old N: %v", err)
		}
		vsN, err := evaluateOwnershipScan(resN, ownershipPolicyInput{Requires: []modRequire{{Module: hsModAC}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vsN, "n-root-to-ac", "module", hsModN, hsModAC); !ok {
			t.Fatalf("old N must fail module n-root-to-ac, got %+v", vsN)
		}
		if _, ok := hasEdgeRule(vsN, "n-root-to-ac", "package", hsModN+"/cmd/nectere-voice", hsModAC+"/turn"); !ok {
			t.Fatalf("old N must fail package n-root-to-ac, got %+v", vsN)
		}

		resA, err := scanModuleOwnership(ownershipScanOptions{ModDir: filepath.Join(root, "ada"), ReposDir: root, GoWork: "off", GoProxy: "off", Pattern: "./...", Required: true})
		if err != nil {
			t.Fatalf("scan old A: %v", err)
		}
		vsA, err := evaluateOwnershipScan(resA, ownershipPolicyInput{Requires: []modRequire{{Module: hsModAC}, {Module: hsModN}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := hasEdgeRule(vsA, "a-root-to-ac", "package", hsModA+"/conversation", hsModAC+"/turn"); !ok {
			t.Fatalf("old A must fail package a-root-to-ac on root-owned conversation/, got %+v", vsA)
		}
		if _, ok := hasEdgeRule(vsA, "a-root-to-nectere", "package", hsModA+"/adapters/nectere", hsModN+"/turnloopapi"); !ok {
			t.Fatalf("old A must fail package a-root-to-nectere on root-owned adapters/nectere/, got %+v", vsA)
		}
	})

	t.Run("synthetic_corrected_split_tree_passes", func(t *testing.T) {
		root := t.TempDir()
		write := func(rel, body string) {
			t.Helper()
			writeTextC01(t, filepath.Join(root, filepath.FromSlash(rel)), body)
		}
		write("fari/wire/go.mod", "module "+hsModFariWire+"\n\ngo 1.26.0\n")
		write("fari/wire/wire.go", "package wire\nfunc Encode() {}\n")
		write("pgwire/go.mod", "module "+hsModPgwire+"\n\ngo 1.26.0\n")
		write("pgwire/cas/cas.go", "package cas\nfunc Put() {}\n")
		write("mater/go.mod", "module "+hsModMater+"\n\ngo 1.26.0\n\nrequire "+hsModPgwire+" v0.0.0\n\nreplace "+hsModPgwire+" => ../pgwire\n")
		write("mater/kernel/k.go", "package kernel\nfunc Step() {}\n")
		write("eventum/go.mod", "module "+hsModEventum+"\n\ngo 1.26.0\n")
		write("eventum/adapter/nectere/ev.go", "package nectere\nfunc Watch() {}\n")
		write("ac/go.mod", "module "+hsModAC+"\n\ngo 1.26.0\n\nrequire "+hsModFariWire+" v0.0.0\n\nreplace "+hsModFariWire+" => ../fari/wire\n")
		write("ac/turn/turn.go", "package turn\nimport _ \""+hsModFariWire+"\"\nfunc Run() {}\n")

		// N root (clean of AC/Ada/NV).
		write("nectere/sdk/go.mod", "module "+hsModNSDK+"\n\ngo 1.26.0\n")
		write("nectere/sdk/exthelper/ext.go", "package exthelper\nfunc Help() {}\n")
		write("nectere/go.mod", "module "+hsModN+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModMater+" v0.0.0\n\t"+hsModNSDK+" v0.0.0\n)\n\nreplace (\n\t"+hsModMater+" => ../mater\n\t"+hsModNSDK+" => ./sdk\n\t"+hsModPgwire+" => ../pgwire\n)\n")
		write("nectere/internal/voicegraph/timingapi/t.go", "package timingapi\nfunc Mark() {}\n")
		write("nectere/internal/voicegraph/vg.go", "package voicegraph\nfunc Graph() {}\n")
		write("nectere/internal/conversation/conv.go", "package conversation\nfunc HostLocal() {}\n")
		write("nectere/internal/reviewhttp/h.go", "package reviewhttp\nfunc Serve() {}\n")
		write("nectere/voicecli/cli.go", "package voicecli\nimport _ \""+hsModN+"/internal/voicegraph/timingapi\"\nfunc Run() {}\n")
		write("nectere/turnloopapi/api.go", "package turnloopapi\nimport _ \""+hsModN+"/internal/reviewhttp\"\nfunc Port() {}\n")
		write("nectere/cmd/nectere-voice/main.go", "package main\nimport _ \""+hsModN+"/voicecli\"\nfunc main() {}\n")
		write("nectere/cmd/nectere-voice/main_test.go", "package main\nimport (\n\t\"testing\"\n\t_ \""+hsModMater+"/kernel\"\n)\nfunc TestStock(t *testing.T) {}\n")

		// NV (optional nested module under nectere/voice).
		write("nectere/voice/go.mod", "module "+hsModNV+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModAC+" v0.0.0\n\t"+hsModN+" v2.0.0\n)\n\nreplace (\n\t"+hsModAC+" => ../../ac\n\t"+hsModFariWire+" => ../../fari/wire\n\t"+hsModN+" => ..\n\t"+hsModMater+" => ../../mater\n\t"+hsModNSDK+" => ../sdk\n\t"+hsModPgwire+" => ../../pgwire\n)\n")
		write("nectere/voice/cmd/nectere-voice/main.go", "package main\nimport (\n\t_ \""+hsModAC+"/turn\"\n\t_ \""+hsModN+"/voicecli\"\n)\nfunc main() {}\n")

		// A root (clean of N/AC/optional plugins).
		write("ada/go.mod", "module "+hsModA+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModEventum+" v0.0.0\n\t"+hsModMater+" v0.0.0\n)\n\nreplace (\n\t"+hsModEventum+" => ../eventum\n\t"+hsModMater+" => ../mater\n\t"+hsModPgwire+" => ../pgwire\n)\n")
		write("ada/internal/adacli/cli.go", "package adacli\nfunc Run() {}\n")
		write("ada/self/self.go", "package self\ntype ExternalOpSummary struct{}\n")
		write("ada/adapters/internal/delivery/auth.go", "package delivery\nfunc Apply() {}\n")
		write("ada/cmd/ada/main.go", "package main\nimport (\n\t_ \""+hsModA+"/internal/adacli\"\n\t_ \""+hsModEventum+"/adapter/nectere\"\n\t_ \""+hsModMater+"/kernel\"\n)\nfunc main() {}\n")

		// AV (nested module under ada/conversation).
		write("ada/conversation/go.mod", "module "+hsModAV+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModA+" v0.0.0\n\t"+hsModAC+" v0.0.0\n)\n\nreplace (\n\t"+hsModA+" => ..\n\t"+hsModAC+" => ../../ac\n\t"+hsModEventum+" => ../../eventum\n\t"+hsModFariWire+" => ../../fari/wire\n\t"+hsModMater+" => ../../mater\n\t"+hsModPgwire+" => ../../pgwire\n)\n")
		write("ada/conversation/conv.go", "package conversation\nimport _ \""+hsModAC+"/turn\"\nfunc Session() {}\n")
		write("ada/conversation/cli/cli.go", "package cli\nimport (\n\t_ \""+hsModA+"/internal/adacli\"\n\t_ \""+hsModAV+"\"\n)\nfunc Register() {}\n")

		// AN (nested module under ada/adapters/nectere).
		write("ada/adapters/nectere/go.mod", "module "+hsModAN+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModA+" v0.0.0\n\t"+hsModN+" v2.0.0\n)\n\nreplace (\n\t"+hsModA+" => ../..\n\t"+hsModEventum+" => ../../../eventum\n\t"+hsModMater+" => ../../../mater\n\t"+hsModN+" => ../../../nectere\n\t"+hsModNSDK+" => ../../../nectere/sdk\n\t"+hsModPgwire+" => ../../../pgwire\n)\n")
		write("ada/adapters/nectere/recv.go", "package nectere\nimport (\n\t_ \""+hsModA+"/adapters/internal/delivery\"\n\t_ \""+hsModN+"/turnloopapi\"\n)\nfunc Receive() {}\n")
		write("ada/adapters/nectere/cli/cli.go", "package cli\nimport (\n\t_ \""+hsModA+"/internal/adacli\"\n\t_ \""+hsModAN+"\"\n)\nfunc Register() {}\n")
		write("ada/adapters/nectere/cmd/ada/main.go", "package main\nimport (\n\t_ \""+hsModA+"/internal/adacli\"\n\t_ \""+hsModA+"/self\"\n\t_ \""+hsModAN+"/cli\"\n)\nfunc main() {}\n")

		// AO (nested module under ada/adapters/self/operational/nectere).
		write("ada/adapters/self/operational/nectere/go.mod", "module "+hsModAO+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModA+" v0.0.0\n\t"+hsModN+" v2.0.0\n)\n\nreplace (\n\t"+hsModA+" => ../../../..\n\t"+hsModEventum+" => ../../../../../eventum\n\t"+hsModMater+" => ../../../../../mater\n\t"+hsModN+" => ../../../../../nectere\n\t"+hsModNSDK+" => ../../../../../nectere/sdk\n\t"+hsModPgwire+" => ../../../../../pgwire\n)\n")
		write("ada/adapters/self/operational/nectere/obs.go", "package nectere\nimport (\n\t_ \""+hsModA+"/self\"\n\t_ \""+hsModN+"/turnloopapi\"\n)\nfunc ReadSummary() {}\n")

		// AF (nested module under ada/bundle).
		write("ada/bundle/go.mod", "module "+hsModAF+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModA+" v0.0.0\n\t"+hsModAV+" v0.0.0\n\t"+hsModAN+" v0.0.0\n)\n\nrequire (\n\t"+hsModAC+" v0.0.0 // indirect\n\t"+hsModN+" v2.0.0 // indirect\n)\n\nreplace (\n\t"+hsModA+" => ..\n\t"+hsModAC+" => ../../ac\n\t"+hsModAN+" => ../adapters/nectere\n\t"+hsModAV+" => ../conversation\n\t"+hsModEventum+" => ../../eventum\n\t"+hsModFariWire+" => ../../fari/wire\n\t"+hsModMater+" => ../../mater\n\t"+hsModN+" => ../../nectere\n\t"+hsModNSDK+" => ../../nectere/sdk\n\t"+hsModPgwire+" => ../../pgwire\n)\n")
		write("ada/bundle/cmd/ada/main.go", "package main\nimport (\n\t_ \""+hsModA+"/internal/adacli\"\n\t_ \""+hsModAV+"/cli\"\n\t_ \""+hsModAN+"/cli\"\n)\nfunc main() {}\n")

		// A_PGWIRECAS (existing isolated nested module).
		write("ada/adapters/self/sharedstore/pgwirecas/go.mod", "module "+hsModAPgwire+"\n\ngo 1.26.0\n\nrequire (\n\t"+hsModA+" v0.0.0\n\t"+hsModPgwire+" v0.0.0\n)\n\nreplace (\n\t"+hsModA+" => ../../../..\n\t"+hsModEventum+" => ../../../../../eventum\n\t"+hsModMater+" => ../../../../../mater\n\t"+hsModPgwire+" => ../../../../../pgwire\n)\n")
		write("ada/adapters/self/sharedstore/pgwirecas/store.go", "package pgwirecas\nimport (\n\t_ \""+hsModA+"/self\"\n\t_ \""+hsModPgwire+"/cas\"\n)\nfunc Open() {}\n")

		// Tidy synthetic temp go.mod files offline so -mod=readonly scans match Go 1.26 indirect rules.
		for _, dir := range []string{"nectere", "nectere/voice", "ada", "ada/conversation", "ada/adapters/nectere", "ada/adapters/self/operational/nectere", "ada/bundle", "ac", "ada/adapters/self/sharedstore/pgwirecas"} {
			cmd := exec.Command("go", "mod", "tidy")
			cmd.Dir = filepath.Join(root, filepath.FromSlash(dir))
			cmd.Env = goEnvWith("off", "off")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("go mod tidy %s: %v\n%s", dir, err, out)
			}
		}

		approvedHandoffs := []runtimeHandoff{
			{ID: "ada-nectere-adapter", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "shared-dual-veto"},
			{ID: "ada-host-conversation", From: "ada", To: "ada-conversation", Protocol: "ada-conversation-turn", ProtocolVersion: "v1", DecisionOwner: "ada"},
			{ID: "nectere-voice-conversation", From: "nectere", To: "ada-conversation", Protocol: "ada-conversation-turn", ProtocolVersion: "v1", DecisionOwner: "nectere-host"},
		}
		modules := []struct {
			key string
			dir string
			in  ownershipPolicyInput
		}{
			{"N", "nectere", ownershipPolicyInput{Requires: []modRequire{{Module: hsModMater}, {Module: hsModNSDK}}, RuntimeHandoffs: approvedHandoffs}},
			{"NV", "nectere/voice", ownershipPolicyInput{Requires: []modRequire{{Module: hsModAC}, {Module: hsModN}, {Module: hsModNSDK, Indirect: true}}}},
			{"A", "ada", ownershipPolicyInput{Requires: []modRequire{{Module: hsModEventum}, {Module: hsModMater}}, RuntimeHandoffs: approvedHandoffs}},
			{"AV", "ada/conversation", ownershipPolicyInput{Requires: []modRequire{{Module: hsModA}, {Module: hsModAC}}}},
			{"AN", "ada/adapters/nectere", ownershipPolicyInput{Requires: []modRequire{{Module: hsModA}, {Module: hsModN}, {Module: hsModNSDK, Indirect: true}}}},
			{"AO", "ada/adapters/self/operational/nectere", ownershipPolicyInput{Requires: []modRequire{{Module: hsModA}, {Module: hsModN}, {Module: hsModNSDK, Indirect: true}}}},
			{"AF", "ada/bundle", ownershipPolicyInput{
				Requires:                   []modRequire{{Module: hsModA}, {Module: hsModAV}, {Module: hsModAN}, {Module: hsModAC, Indirect: true}, {Module: hsModN, Indirect: true}},
				RequiredFullProfileModules: []string{hsModAV, hsModAN},
			}},
			{"AC", "ac", ownershipPolicyInput{Requires: []modRequire{{Module: hsModFariWire}}}},
			{"A_PGWIRECAS", "ada/adapters/self/sharedstore/pgwirecas", ownershipPolicyInput{Requires: []modRequire{{Module: hsModA}, {Module: hsModPgwire}}}},
		}
		for _, m := range modules {
			t.Run(m.key, func(t *testing.T) {
				invs := inventoryBuildTargets(ownershipScanOptions{
					ModDir:        filepath.Join(root, filepath.FromSlash(m.dir)),
					ReposDir:      root,
					GoWork:        "off",
					GoProxy:       "off",
					Pattern:       "./...",
					Required:      true,
					FailOnReplace: false,
				}, []buildTargetSpec{{}})
				vs, err := evaluateBuildTargetInventories(invs, m.in)
				if err != nil {
					t.Fatalf("evaluate %s: %v", m.key, err)
				}
				if len(vs) != 0 {
					t.Fatalf("expected 0 violations for clean split %s, got %+v", m.key, vs)
				}
			})
		}

		// Verify real FailOnReplace=true still fails closed on a local replace.
		if _, rerr := scanModuleOwnership(ownershipScanOptions{
			ModDir:        filepath.Join(root, "ada"),
			ReposDir:      root,
			GoWork:        "off",
			GoProxy:       "off",
			Pattern:       "./...",
			Required:      true,
			FailOnReplace: true,
		}); rerr == nil {
			t.Fatal("expected FailOnReplace=true to fail on local replace")
		}
	})
}

func TestArchPolicyHostSplitTrackedExpectationWithUpdatedDigests(t *testing.T) {
	repo := realRepoRoot(t)
	expRaw, err := os.ReadFile(filepath.Join(repo, "qualification", "kernel-expectation.json"))
	if err != nil {
		t.Fatal(err)
	}
	var exp kernelExpectation
	if err := decodeStrictJSON(expRaw, &exp); err != nil {
		t.Fatal(err)
	}
	genRaw, err := os.ReadFile(filepath.Join(repo, "cmd", "farisite", "archpolicy", "archpolicy_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	genSHA := sha256Hex(genRaw)

	// Confirm all tracked runtime handoffs pass the new exact protocol/owner/version check.
	if len(exp.RuntimeHandoffs) != 8 {
		t.Fatalf("expected 8 tracked runtime handoffs, got %d", len(exp.RuntimeHandoffs))
	}
	for _, h := range exp.RuntimeHandoffs {
		v, herr := checkRuntimeHandoffViaFari(h)
		if herr != nil || !v.Allowed {
			t.Fatalf("tracked runtime handoff %s failed: v=%+v err=%v", h.ID, v, herr)
		}
	}

	// Update only an in-memory copy (tracked qualification/kernel-expectation.json stays owned by C04).
	for i := range exp.ExpectedPolicyPins {
		if exp.ExpectedPolicyPins[i].ID == "archpolicy" {
			exp.ExpectedPolicyPins[i].ExpectedSHA256 = archpolicy.FariSourceDigest
			exp.ExpectedPolicyPins[i].ExpectedGeneratedSHA256 = genSHA
			exp.ExpectedPolicyPins[i].ExpectedInterfaceDigest = archpolicy.FariInterfaceDigest
			exp.ExpectedPolicyPins[i].ExpectedPlanDigest = archpolicy.FariPlanDigest
		}
	}
	for i := range exp.ExpectedGeneratedOutputs {
		if exp.ExpectedGeneratedOutputs[i].Repo == "catena" && exp.ExpectedGeneratedOutputs[i].Path == "cmd/farisite/archpolicy/archpolicy_gen.go" {
			exp.ExpectedGeneratedOutputs[i].ExpectedSHA256 = genSHA
			exp.ExpectedGeneratedOutputs[i].ExpectedSourceSHA256 = archpolicy.FariSourceDigest
		}
	}
	if err := validateKernelExpectation(&exp); err != nil {
		t.Fatalf("validateKernelExpectation with updated C02 digests failed: %v", err)
	}
}

func TestArchPolicyHostSplitHalfFailedInventoryFailsClosed(t *testing.T) {
	t.Run("real_clean_prod_broken_windows_test", func(t *testing.T) {
		root := t.TempDir()
		modDir := filepath.Join(root, "nectere")
		writeTextC01(t, filepath.Join(modDir, "go.mod"), "module "+hsModN+"\n\ngo 1.26.0\n")
		writeTextC01(t, filepath.Join(modDir, "ok.go"), "package nectere\n\nfunc Ok() {}\n")
		writeTextC01(t, filepath.Join(modDir, "broken_windows_test.go"), "//go:build windows\n\npackage nectere\n\nimport _ \"example.invalid/missingpkg\"\n")

		invs := inventoryBuildTargets(ownershipScanOptions{
			ModDir:   modDir,
			ReposDir: root,
			GoWork:   "off",
			GoProxy:  "off",
			Pattern:  ".",
			Required: true,
		}, []buildTargetSpec{
			{GOOS: "linux", GOARCH: "amd64"},
			{GOOS: "windows", GOARCH: "amd64"},
		})
		if len(invs) != 2 {
			t.Fatalf("expected 2 target inventories, got %d", len(invs))
		}
		// Confirm windows/amd64 is the exact half-failed shape (Prod != nil, Test == nil).
		var winInv buildTargetInventory
		for _, inv := range invs {
			if inv.Key == "windows/amd64" {
				winInv = inv
			}
		}
		if winInv.Prod == nil || winInv.Test != nil {
			t.Fatalf("expected windows/amd64 half-failed (Prod!=nil, Test==nil), got Prod=%v Test=%v Errors=%v", winInv.Prod != nil, winInv.Test != nil, winInv.Errors)
		}
		vs, err := evaluateBuildTargetInventories(invs, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		var sawWinErr bool
		for _, v := range vs {
			if strings.Contains(v.Via, "linux/amd64") {
				t.Errorf("unexpected linux/amd64 violation: %+v", v)
			}
			if v.RuleID == "target-expansion-error" && v.Via == "windows/amd64:test" && strings.HasPrefix(v.Reason, "test: ") {
				sawWinErr = true
			}
		}
		if !sawWinErr {
			t.Fatalf("expected windows/amd64:test target-expansion-error, got %+v", vs)
		}
	})

	cleanRes := &ownershipScanResult{
		AuditedRootModule: hsModN,
		Expanded:          []string{hsModN},
		Owners:            map[string]moduleOwner{hsModN: {Path: hsModN}},
	}

	t.Run("synthetic_prod_nil_test_clean_with_error", func(t *testing.T) {
		vs, err := evaluateBuildTargetInventories([]buildTargetInventory{{
			Key:    "linux/amd64",
			Prod:   nil,
			Test:   cleanRes,
			Errors: []string{"prod: go list failed"},
		}}, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if len(vs) != 1 || vs[0].RuleID != "target-expansion-error" || vs[0].Via != "linux/amd64:prod" || vs[0].Reason != "prod: go list failed" {
			t.Fatalf("unexpected violations: %+v", vs)
		}
	})

	t.Run("synthetic_nil_side_fallbacks", func(t *testing.T) {
		vsProd, err := evaluateBuildTargetInventories([]buildTargetInventory{{
			Key:  "host",
			Prod: nil,
			Test: cleanRes,
		}}, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if len(vsProd) != 1 || vsProd[0].RuleID != "target-expansion-error" || vsProd[0].Via != "host:prod" || vsProd[0].Reason != "prod ownership scan returned nil" {
			t.Fatalf("unexpected prod-nil fallback violations: %+v", vsProd)
		}
		vsTest, err := evaluateBuildTargetInventories([]buildTargetInventory{{
			Key:  "host",
			Prod: cleanRes,
			Test: nil,
		}}, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if len(vsTest) != 1 || vsTest[0].RuleID != "target-expansion-error" || vsTest[0].Via != "host:test" || vsTest[0].Reason != "test ownership scan returned nil" {
			t.Fatalf("unexpected test-nil fallback violations: %+v", vsTest)
		}
	})

	t.Run("synthetic_unprefixed_error_and_non_duplicate_prod_violation", func(t *testing.T) {
		vsOther, err := evaluateBuildTargetInventories([]buildTargetInventory{{
			Key:    "host",
			Prod:   cleanRes,
			Test:   cleanRes,
			Errors: []string{"unprefixed harness error"},
		}}, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if len(vsOther) != 1 || vsOther[0].RuleID != "target-expansion-error" || vsOther[0].Via != "host" || vsOther[0].Reason != "unprefixed harness error" {
			t.Fatalf("unexpected unprefixed error violations: %+v", vsOther)
		}

		resWithViol := &ownershipScanResult{
			AuditedRootModule: hsModN,
			Violations:        []ownershipViolation{{Kind: "gomod_mismatch", Detail: "mismatch"}},
		}
		vsDedup, err := evaluateBuildTargetInventories([]buildTargetInventory{{
			Key:    "host",
			Prod:   resWithViol,
			Test:   cleanRes,
			Errors: []string{"prod: ownership verification failed: mismatch"},
		}}, ownershipPolicyInput{})
		if err != nil {
			t.Fatal(err)
		}
		if len(vsDedup) != 1 || vsDedup[0].RuleID != "gomod-mismatch" {
			t.Fatalf("expected only gomod-mismatch without duplicate expansion error, got %+v", vsDedup)
		}
	})
}
