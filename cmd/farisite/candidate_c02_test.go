package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

func TestC02TrackedSpecExpectationCoverageAndPinPreservation(t *testing.T) {
	repo := realRepoRoot(t)
	specRaw, err := os.ReadFile(filepath.Join(repo, "qualification", "kernel-profile-spec.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec kernelProfileSpec
	if err := decodeStrictJSON(specRaw, &spec); err != nil {
		t.Fatalf("decode kernel-profile-spec.json: %v", err)
	}
	if err := validateKernelSpec(&spec); err != nil {
		t.Fatalf("validateKernelSpec: %v", err)
	}

	expRaw, err := os.ReadFile(filepath.Join(repo, "qualification", "kernel-expectation.json"))
	if err != nil {
		t.Fatal(err)
	}
	var exp kernelExpectation
	if err := decodeStrictJSON(expRaw, &exp); err != nil {
		t.Fatalf("decode kernel-expectation.json: %v", err)
	}
	if err := validateKernelExpectation(&exp); err != nil {
		t.Fatalf("validateKernelExpectation: %v", err)
	}

	specReq := map[string]kernelTargetSpec{}
	for _, rt := range spec.RequiredTargets {
		k := targetIdentityKey(rt.Repo, rt.ModuleDir, rt.Layer, rt.Pattern)
		specReq[k] = rt
	}
	expReq := map[string]kernelTargetSpec{}
	for _, rt := range exp.RequiredTargets {
		k := targetIdentityKey(rt.Repo, rt.ModuleDir, rt.Layer, rt.Pattern)
		expReq[k] = rt
	}
	if len(specReq) != len(expReq) {
		t.Fatalf("required target count mismatch: spec=%d exp=%d", len(specReq), len(expReq))
	}

	// Verify all additive C02 targets are required in both spec and expectation.
	requiredC02Targets := []kernelTargetSpec{
		{Repo: "nectere", ModuleDir: "integration/correctiondrill", Layer: "test", Pattern: ".", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/integration/correctiondrill"}, HandoffOwner: "nectere"},
		{Repo: "nectere", Layer: "provider", Pattern: "./internal/provenance", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/provenance"}, HandoffOwner: "nectere"},
		{Repo: "nectere", Layer: "test", Pattern: "./internal/provenance", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/provenance"}, HandoffOwner: "nectere"},
		{Repo: "nectere", Layer: "provider", Pattern: "./cmd/dag-runner", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/cmd/dag-runner"}, HandoffOwner: "nectere"},
		{Repo: "nectere", Layer: "test", Pattern: "./cmd/dag-runner", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/cmd/dag-runner"}, HandoffOwner: "nectere"},
		{Repo: "nectere", Layer: "provider", Pattern: "./internal/swarm", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/swarm"}, HandoffOwner: "nectere"},
		{Repo: "nectere", Layer: "test", Pattern: "./internal/swarm", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/swarm"}, HandoffOwner: "nectere"},
		{Repo: "cogitamus", Layer: "test", Pattern: "./base/handoff", ExpectedPackages: []string{"github.com/WillBeebe/cogitamus/base/handoff"}, HandoffOwner: "cogitamus"},
		{Repo: "eventum", Layer: "test", Pattern: "./integration/qualification", ExpectedPackages: []string{"github.com/WillBeebe/eventum/integration/qualification"}, HandoffOwner: "eventum"},
		{Repo: "eventum", Layer: "provider", Pattern: "./internal/store", ExpectedPackages: []string{"github.com/WillBeebe/eventum/internal/store"}, HandoffOwner: "eventum"},
		{Repo: "eventum", Layer: "test", Pattern: "./internal/store", ExpectedPackages: []string{"github.com/WillBeebe/eventum/internal/store"}, HandoffOwner: "eventum"},
		{Repo: "eventum", Layer: "provider", Pattern: "./internal/engine", ExpectedPackages: []string{"github.com/WillBeebe/eventum/internal/engine"}, HandoffOwner: "eventum"},
		{Repo: "eventum", Layer: "test", Pattern: "./internal/engine", ExpectedPackages: []string{"github.com/WillBeebe/eventum/internal/engine"}, HandoffOwner: "eventum"},
	}
	for _, want := range requiredC02Targets {
		k := targetIdentityKey(want.Repo, want.ModuleDir, want.Layer, want.Pattern)
		label := formatTargetIdentity(want.Repo, want.ModuleDir, want.Layer, want.Pattern)
		gotSpec, ok := specReq[k]
		if !ok {
			t.Fatalf("missing C02 target %s in kernel-profile-spec.json required_targets", label)
		}
		gotExp, ok := expReq[k]
		if !ok {
			t.Fatalf("missing C02 target %s in kernel-expectation.json required_targets", label)
		}
		if !slices.Equal(sortedCopy(gotSpec.ExpectedPackages), sortedCopy(want.ExpectedPackages)) {
			t.Fatalf("spec expected_packages for %s = %v, want %v", label, gotSpec.ExpectedPackages, want.ExpectedPackages)
		}
		if !slices.Equal(sortedCopy(gotExp.ExpectedPackages), sortedCopy(want.ExpectedPackages)) {
			t.Fatalf("expectation expected_packages for %s = %v, want %v", label, gotExp.ExpectedPackages, want.ExpectedPackages)
		}
		if gotSpec.HandoffOwner != want.HandoffOwner || gotExp.HandoffOwner != want.HandoffOwner {
			t.Fatalf("handoff_owner mismatch for %s: spec=%q exp=%q want=%q", label, gotSpec.HandoffOwner, gotExp.HandoffOwner, want.HandoffOwner)
		}
	}

	// Verify nectere-turnloop-test includes internal/turnloop/evidence in both files.
	tlKey := targetIdentityKey("nectere", "", "test", "./internal/turnloop/...")
	const evidPkg = "github.com/WillBeebe/nectere/v2/internal/turnloop/evidence"
	if !slices.Contains(specReq[tlKey].ExpectedPackages, evidPkg) {
		t.Fatalf("kernel-profile-spec.json nectere-turnloop-test missing %s", evidPkg)
	}
	if !slices.Contains(expReq[tlKey].ExpectedPackages, evidPkg) {
		t.Fatalf("kernel-expectation.json nectere-turnloop-test missing %s", evidPkg)
	}

	// Verify promoted targets were removed from optional_targets.
	for _, opt := range spec.OptionalTargets {
		if opt.ID == "nectere-provenance-provider" || opt.ID == "eventum-qual-test" {
			t.Fatalf("promoted C02 target %s must not remain in optional_targets", opt.ID)
		}
	}

	// Verify fresh wave evidence, pilot gate, and pins are required, and immutable
	// historical 1.0.1 evidence remains honestly preserved in optional_evidence.
	var sawWaveVestigium, sawPilot, sawHistoricalVestigium bool
	for _, re := range exp.RequiredEvidence {
		switch re.ID {
		case "catena-vestigium-mater-1.0.1":
			sawWaveVestigium = true
			if re.ExpiresAt == "" {
				t.Fatalf("catena-vestigium-mater-1.0.1 missing expires_at")
			}
			raw, rerr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(re.Path)))
			if rerr != nil {
				t.Fatal(rerr)
			}
			if sha256Hex(raw) != re.ExpectedSHA256 {
				t.Fatalf("catena-vestigium-mater-1.0.1 digest altered")
			}
		case "catena-operator-pilot":
			sawPilot = true
			raw, rerr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(re.Path)))
			if rerr != nil {
				t.Fatal(rerr)
			}
			if sha256Hex(raw) != re.ExpectedSHA256 {
				t.Fatalf("catena-operator-pilot digest altered")
			}
		}
	}
	for _, oe := range exp.OptionalEvidence {
		if oe.ID == "catena-vestigium-1.0.1" {
			sawHistoricalVestigium = true
			if oe.ExpiresAt != "2026-12-23T06:03:48Z" {
				t.Fatalf("catena-vestigium-1.0.1 expires_at = %q, want 2026-12-23T06:03:48Z", oe.ExpiresAt)
			}
			raw, rerr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(oe.Path)))
			if rerr != nil {
				t.Fatal(rerr)
			}
			if sha256Hex(raw) != oe.ExpectedSHA256 {
				t.Fatalf("catena-vestigium-1.0.1 digest altered")
			}
		}
	}
	if !sawWaveVestigium || !sawPilot || !sawHistoricalVestigium {
		t.Fatalf("missing preserved evidence entries (wave_vestigium=%v pilot=%v historical_vestigium=%v)", sawWaveVestigium, sawPilot, sawHistoricalVestigium)
	}

	wantPins := map[string]string{
		"github.com/WillBeebe/mater":       "v1.0.1",
		"github.com/WillBeebe/pgwire":      "v0.1.1",
		"github.com/WillBeebe/nectere/sdk": "v0.1.0",
	}
	gotPins := map[string]string{}
	for _, mp := range exp.ExpectedModulePins {
		gotPins[mp.Module] = mp.ExpectedVersion
	}
	for mod, wantVer := range wantPins {
		if gotPins[mod] != wantVer {
			t.Fatalf("expected_module_pins[%s] = %q, want %q", mod, gotPins[mod], wantVer)
		}
	}

	// Confirm archpolicy classifies nectere/v2/integration/correctiondrill as integration test
	// while keeping provenance/dag-runner under production host constraints.
	if v, err := archpolicy.TryArchpolicyCheckEdge("test", "github.com/WillBeebe/nectere/v2/integration/correctiondrill", "github.com/WillBeebe/nectere-extensions/helpers"); err != nil || !v.Allowed {
		t.Fatalf("expected integration/correctiondrill test edge to nectere-extensions allowed, got (%+v, %v)", v, err)
	}
	if v, err := archpolicy.TryArchpolicyCheckEdge("package", "github.com/WillBeebe/nectere/v2/internal/provenance", "github.com/WillBeebe/nectere-extensions/helpers"); err != nil || v.Allowed || v.RuleId != "prod-host-to-extension-impl" {
		t.Fatalf("expected internal/provenance -> nectere-extensions rejected, got (%+v, %v)", v, err)
	}
	if v, err := archpolicy.TryArchpolicyCheckEdge("package", "github.com/WillBeebe/nectere/v2/cmd/dag-runner", "github.com/WillBeebe/catena-labs"); err != nil || v.Allowed || v.RuleId != "runtime-to-labs" {
		t.Fatalf("expected cmd/dag-runner -> catena-labs rejected, got (%+v, %v)", v, err)
	}
}

func TestC02VerifyScriptSyntaxAndModeDispatch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell verification runs on Unix hosts")
	}
	repo := realRepoRoot(t)
	script := filepath.Join(repo, "qualification", "verify.sh")

	// verify.sh is a bash script (see its shebang), so only bash can parse it.
	// On Linux, sh is dash and rejects the process substitution it uses.
	if out, err := exec.Command("bash", "-n", script).CombinedOutput(); err != nil {
		t.Fatalf("bash -n qualification/verify.sh failed: %v\n%s", err, out)
	}

	root := t.TempDir()
	repos := filepath.Join(root, "repos")
	for _, r := range []string{"mater", "ada", "nexum", "eventum", "vestigium", "memoria", "cogitamus", "nectere-extensions", "nectere", "fari"} {
		if err := os.MkdirAll(filepath.Join(repos, r), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	runVerify := func(envOverrides map[string]string, args ...string) (string, error) {
		cmd := exec.Command("bash", append([]string{script}, args...)...)
		var env []string
		for _, kv := range os.Environ() {
			if strings.HasPrefix(kv, "FARI_DIST=") ||
				strings.HasPrefix(kv, "MATER_C02_GOWORK=") ||
				strings.HasPrefix(kv, "MATER_C02_DRY_RUN=") ||
				strings.HasPrefix(kv, "NECTERE_INCLUDE_SWARM=") {
				continue
			}
			env = append(env, kv)
		}
		for k, v := range envOverrides {
			env = append(env, k+"="+v)
		}
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	// Negative argument & mode checks (preserving v1 behavior).
	if out, err := runVerify(nil, repos, filepath.Join(root, "bad-mode"), "bogus"); err == nil {
		t.Fatalf("expected bogus mode failure, got ok:\n%s", out)
	}
	if out, err := runVerify(nil, repos); err == nil {
		t.Fatalf("expected arg count failure, got ok:\n%s", out)
	}
	if out, err := runVerify(nil, repos, filepath.Join(root, "stage-no-dist"), "stage"); err == nil || !strings.Contains(out, "FARI_DIST") {
		t.Fatalf("expected stage mode to still require FARI_DIST, got err=%v\n%s", err, out)
	}
	existingOut := filepath.Join(root, "existing-out")
	if err := os.MkdirAll(existingOut, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := runVerify(map[string]string{"MATER_C02_DRY_RUN": "1"}, repos, existingOut, "mater-c02"); err == nil {
		t.Fatalf("expected existing output dir refusal, got ok:\n%s", out)
	}

	incompleteRepos := filepath.Join(root, "incomplete-repos")
	if err := os.MkdirAll(filepath.Join(incompleteRepos, "mater"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := runVerify(map[string]string{"MATER_C02_DRY_RUN": "1"}, incompleteRepos, filepath.Join(root, "missing-repo-out"), "mater-c02"); err == nil || !strings.Contains(out, "Missing required repository checkout") {
		t.Fatalf("expected missing repo failure in mater-c02, got err=%v\n%s", err, out)
	}

	// Dry-run mode with default GOWORK=off and NECTERE_INCLUDE_SWARM unset.
	outOffDir := filepath.Join(root, "c02-off")
	outOff, err := runVerify(map[string]string{"MATER_C02_DRY_RUN": "1"}, repos, outOffDir, "mater-c02")
	if err != nil {
		t.Fatalf("mater-c02 dry-run (GOWORK=off) failed: %v\n%s", err, outOff)
	}
	for _, want := range []string{
		"GOWORK=off (published-pin mode)",
		"NOT a pass for internal/swarm",
		"Mater C02 dry-run complete",
	} {
		if !strings.Contains(outOff, want) {
			t.Fatalf("dry-run off output missing %q:\n%s", want, outOff)
		}
	}

	// Dry-run mode with isolated MATER_C02_GOWORK and NECTERE_INCLUDE_SWARM=1.
	outWorkDir := filepath.Join(root, "c02-work")
	outWork, err := runVerify(map[string]string{
		"MATER_C02_DRY_RUN":     "1",
		"MATER_C02_GOWORK":      "/dev/null/c02.work",
		"NECTERE_INCLUDE_SWARM": "1",
	}, repos, outWorkDir, "mater-c02")
	if err != nil {
		t.Fatalf("mater-c02 dry-run (dev workspace) failed: %v\n%s", err, outWork)
	}
	for _, want := range []string{
		"GOWORK=/dev/null/c02.work (isolated dev workspace mode, NOT published compatibility!)",
		"NECTERE_INCLUDE_SWARM=1",
		"step: nectere-swarm",
	} {
		if !strings.Contains(outWork, want) {
			t.Fatalf("dry-run workspace output missing %q:\n%s", want, outWork)
		}
	}
}
