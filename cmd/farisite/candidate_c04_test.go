package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

func c04TargetKey(repo, modDir, layer, pat string) string {
	if modDir == "" {
		modDir = "."
	}
	return repo + "|" + modDir + "|" + layer + "|" + pat
}

func TestC04TrackedExpectationIndependentAudit(t *testing.T) {
	repo := realRepoRoot(t)

	readAndDecode := func(rel string, dst any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if err := decodeStrictJSON(raw, dst); err != nil {
			t.Fatalf("decode %s: %v", rel, err)
		}
	}

	var spec kernelProfileSpec
	var exp kernelExpectation
	readAndDecode("qualification/kernel-profile-spec.json", &spec)
	readAndDecode("qualification/kernel-expectation.json", &exp)
	cand, err := loadCandidateSpec(filepath.Join(repo, "qualification", "candidate-spec.json"), repo)
	if err != nil {
		t.Fatalf("loadCandidateSpec: %v", err)
	}

	// 1. Exact target count, zero duplicates, zero stale root ada patterns.
	if len(exp.RequiredTargets) != 137 {
		t.Fatalf("kernel-expectation.json required_targets = %d, want 137", len(exp.RequiredTargets))
	}
	if len(spec.RequiredTargets) != len(exp.RequiredTargets) {
		t.Fatalf("spec required_targets=%d != exp required_targets=%d", len(spec.RequiredTargets), len(exp.RequiredTargets))
	}
	expByKey := make(map[string]kernelTargetSpec, len(exp.RequiredTargets))
	for _, tgt := range append(append([]kernelTargetSpec{}, exp.RequiredTargets...), exp.OptionalTargets...) {
		if tgt.Repo == "ada" && tgt.ModuleDir == "" &&
			(tgt.Pattern == "./conversation" || tgt.Pattern == "./adapters/nectere" || tgt.Pattern == "./adapters/self/operational/nectere") {
			t.Fatalf("stale root ada target in kernel-expectation.json: %+v", tgt)
		}
	}
	for _, tgt := range exp.RequiredTargets {
		k := c04TargetKey(tgt.Repo, tgt.ModuleDir, tgt.Layer, tgt.Pattern)
		if _, dup := expByKey[k]; dup {
			t.Fatalf("duplicate required_target identity in kernel-expectation.json: %s", k)
		}
		expByKey[k] = tgt
	}
	for _, st := range spec.RequiredTargets {
		k := c04TargetKey(st.Repo, st.ModuleDir, st.Layer, st.Pattern)
		et, ok := expByKey[k]
		if !ok {
			t.Fatalf("missing required_target in kernel-expectation.json: %s", k)
		}
		if !slices.Equal(sortedCopy(st.ExpectedPackages), sortedCopy(et.ExpectedPackages)) {
			t.Fatalf("expected_packages mismatch for %s: got=%v want=%v", k, et.ExpectedPackages, st.ExpectedPackages)
		}
		if st.HandoffOwner != et.HandoffOwner {
			t.Fatalf("handoff_owner mismatch for %s: got=%q want=%q", k, et.HandoffOwner, st.HandoffOwner)
		}
	}

	// 2. All 28 Host Split v1 target identities (4 moved + 22 new package + 2 new runtime).
	wantHostSplit := []struct {
		repo, modDir, layer, pat, pkg, owner string
	}{
		{"nectere", "", "provider", "./voicecli", "github.com/WillBeebe/nectere/v2/voicecli", "nectere"},
		{"nectere", "", "test", "./voicecli", "github.com/WillBeebe/nectere/v2/voicecli", "nectere"},
		{"nectere", "", "provider", "./cmd/nectere-voice", "github.com/WillBeebe/nectere/v2/cmd/nectere-voice", "nectere"},
		{"nectere", "", "test", "./cmd/nectere-voice", "github.com/WillBeebe/nectere/v2/cmd/nectere-voice", "nectere"},
		{"nectere", "voice", "provider", "./driver", "github.com/WillBeebe/nectere/voice/driver", "nectere"},
		{"nectere", "voice", "test", "./driver", "github.com/WillBeebe/nectere/voice/driver", "nectere"},
		{"nectere", "voice", "provider", "./cmd/nectere-voice", "github.com/WillBeebe/nectere/voice/cmd/nectere-voice", "nectere"},
		{"nectere", "voice", "provider", "./internal/timingobs", "github.com/WillBeebe/nectere/voice/internal/timingobs", "nectere"},
		{"nectere", "voice", "test", "./internal/timingobs", "github.com/WillBeebe/nectere/voice/internal/timingobs", "nectere"},
		{"ada", "", "provider", "./cmd/ada", "github.com/WillBeebe/ada/cmd/ada", "ada"},
		{"ada", "", "test", "./cmd/ada", "github.com/WillBeebe/ada/cmd/ada", "ada"},
		{"ada", "conversation", "provider", ".", "github.com/WillBeebe/ada/conversation", "ada"},
		{"ada", "conversation", "test", ".", "github.com/WillBeebe/ada/conversation", "ada"},
		{"ada", "conversation", "provider", "./cli", "github.com/WillBeebe/ada/conversation/cli", "ada"},
		{"ada", "conversation", "test", "./cli", "github.com/WillBeebe/ada/conversation/cli", "ada"},
		{"ada", "conversation", "provider", "./cmd/ada", "github.com/WillBeebe/ada/conversation/cmd/ada", "ada"},
		{"ada", "adapters/nectere", "provider", ".", "github.com/WillBeebe/ada/adapters/nectere", "ada"},
		{"ada", "adapters/nectere", "test", ".", "github.com/WillBeebe/ada/adapters/nectere", "ada"},
		{"ada", "adapters/nectere", "provider", "./cli", "github.com/WillBeebe/ada/adapters/nectere/cli", "ada"},
		{"ada", "adapters/nectere", "test", "./cli", "github.com/WillBeebe/ada/adapters/nectere/cli", "ada"},
		{"ada", "adapters/nectere", "provider", "./cmd/ada", "github.com/WillBeebe/ada/adapters/nectere/cmd/ada", "ada"},
		{"ada", "adapters/nectere", "test", "./eventumtest", "github.com/WillBeebe/ada/adapters/nectere/eventumtest", "ada"},
		{"ada", "adapters/self/operational/nectere", "provider", ".", "github.com/WillBeebe/ada/adapters/self/operational/nectere", "ada"},
		{"ada", "adapters/self/operational/nectere", "test", ".", "github.com/WillBeebe/ada/adapters/self/operational/nectere", "ada"},
		{"ada", "bundle", "provider", "./cmd/ada", "github.com/WillBeebe/ada/bundle/cmd/ada", "ada"},
		{"ada", "bundle", "test", "./cmd/ada", "github.com/WillBeebe/ada/bundle/cmd/ada", "ada"},
		{"ada", "adapters/nectere", "runtime", "ada-nectere-review-port", "ada-nectere-review-port", "nectere-host"},
		{"nectere", "voice", "runtime", "nectere-voice-client-host", "nectere-voice-client-host", "nectere-host"},
	}
	for _, w := range wantHostSplit {
		k := c04TargetKey(w.repo, w.modDir, w.layer, w.pat)
		got, ok := expByKey[k]
		if !ok {
			t.Fatalf("missing Host Split v1 target %s", k)
		}
		if !slices.Equal(got.ExpectedPackages, []string{w.pkg}) || got.HandoffOwner != w.owner {
			t.Fatalf("target %s = (pkgs=%v owner=%q), want ([%s] %q)", k, got.ExpectedPackages, got.HandoffOwner, w.pkg, w.owner)
		}
	}

	// 3. All 8 runtime handoffs match across all 3 specs, are policy-approved, and are locked in required_edges.
	if len(exp.RuntimeHandoffs) != 8 {
		t.Fatalf("exp.RuntimeHandoffs = %d, want 8", len(exp.RuntimeHandoffs))
	}
	if !slices.Equal(spec.RuntimeHandoffs, exp.RuntimeHandoffs) {
		t.Fatal("kernel-expectation.json runtime_handoffs diverged from kernel-profile-spec.json")
	}
	candHandoffs := make(map[string]runtimeHandoff, len(cand.RuntimeHandoffs))
	for _, h := range cand.RuntimeHandoffs {
		candHandoffs[h.ID] = h
	}
	rtEdges := map[string]bool{}
	for _, re := range exp.RequiredEdges {
		if re.Layer == "runtime" {
			rtEdges[re.From+"->"+re.To] = true
		}
	}
	for _, h := range exp.RuntimeHandoffs {
		ch, ok := candHandoffs[h.ID]
		if !ok {
			t.Fatalf("runtime handoff %s missing from candidate-spec.json", h.ID)
		}
		if h.From != ch.From || h.To != ch.To || h.Protocol != ch.Protocol || h.ProtocolVersion != ch.ProtocolVersion || h.DecisionOwner != ch.DecisionOwner || h.Status != ch.Status {
			t.Fatalf("runtime handoff %s mismatch vs candidate-spec.json: exp=%+v cand=%+v", h.ID, h, ch)
		}
		v, verr := checkRuntimeHandoffViaFari(h)
		if verr != nil || !v.Allowed {
			t.Fatalf("runtime handoff %s rejected by archpolicy: v=%+v err=%v", h.ID, v, verr)
		}
		if !rtEdges[h.From+"->"+h.To] {
			t.Fatalf("runtime handoff pair %s -> %s (%s) missing from required_edges", h.From, h.To, h.ID)
		}
	}
	if len(exp.RequiredEdges) != 16 {
		t.Fatalf("exp.RequiredEdges = %d, want 16 (8 compile + 8 runtime)", len(exp.RequiredEdges))
	}

	// 4. Policy, generated output, compiler pin, legacy pins, and immutable historical evidence.
	const wantFaricSHA = "f50a142a451dead67838e36afa66de2a3054528132215d3d171def7106e8e1cd"
	var sawGenNote bool
	for _, eg := range exp.ExpectedGeneratedOutputs {
		if eg.Repo == "catena" && eg.Path == "cmd/farisite/archpolicy/archpolicy_gen.go" {
			sawGenNote = strings.Contains(eg.Note, wantFaricSHA)
		}
	}
	if !sawGenNote {
		t.Fatalf("expected_generated_outputs archpolicy_gen.go note must pin faric sha256 %s", wantFaricSHA)
	}
	if !exp.RequireModuleChecksums {
		t.Fatal("require_module_checksums must remain true")
	}
	for rel, wantSHA := range map[string]string{
		"QUALIFICATION.md": "bd9b3ceff4dbdfabb0e8554b48f2cf1feeab879eb623343b5890848ab4bf4552",
		"collection.json":  "16a7ac13cf0c5ace2cdbff0aa9e6263974b07b1862b1af1c7b03291f0f46c3b2",
	} {
		raw, rerr := os.ReadFile(filepath.Join(repo, rel))
		if rerr != nil {
			t.Fatalf("read %s: %v", rel, rerr)
		}
		if got := sha256Hex(raw); got != wantSHA {
			t.Fatalf("immutable %s sha256=%s, want %s", rel, got, wantSHA)
		}
	}
}

func TestC04DroppingNestedOrRuntimeTargetFailsClosed(t *testing.T) {
	repo := realRepoRoot(t)
	load := func(rel string, dst any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		if err := decodeStrictJSON(raw, dst); err != nil {
			t.Fatal(err)
		}
	}
	var spec kernelProfileSpec
	var exp kernelExpectation
	load("qualification/kernel-profile-spec.json", &spec)
	load("qualification/kernel-expectation.json", &exp)

	genRaw, err := os.ReadFile(filepath.Join(repo, "cmd", "farisite", "archpolicy", "archpolicy_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	genSHA := sha256Hex(genRaw)

	baseProfile := func() kernelQualificationProfile {
		p := kernelQualificationProfile{
			SchemaVersion: kernelProfileSchema,
			ProfileName:   spec.ProfileName,
			ScanOptions:   scanOptions{GoWork: "off", GoProxy: "off"},
			CheckerPolicy: checkerPolicyIdentity{
				Module:          archpolicy.FariModule,
				Edition:         archpolicy.FariEdition,
				SourceSHA256:    archpolicy.FariSourceDigest,
				InterfaceDigest: archpolicy.FariInterfaceDigest,
				PlanDigest:      archpolicy.FariPlanDigest,
			},
			PolicyPins: []measuredPolicyPin{{
				ID:                    "archpolicy",
				Kind:                  "archpolicy",
				Repo:                  "catena",
				Path:                  "cmd/farisite/archpolicy/archpolicy.fari",
				Edition:               archpolicy.FariEdition,
				SHA256:                archpolicy.FariSourceDigest,
				GeneratedPath:         "cmd/farisite/archpolicy/archpolicy_gen.go",
				GeneratedSHA256:       genSHA,
				GeneratedSourceDigest: archpolicy.FariSourceDigest,
				GeneratedStatus:       "present",
				InterfaceDigest:       archpolicy.FariInterfaceDigest,
				PlanDigest:            archpolicy.FariPlanDigest,
				Owner:                 "catena",
				Status:                "present",
			}},
			RuntimeHandoffs: append([]runtimeHandoff{}, spec.RuntimeHandoffs...),
		}
		for _, r := range spec.Repos {
			p.Repos = append(p.Repos, kernelRepoRecord{Name: r, HeadSHA: strings.Repeat("a", 40), ObjectFormat: "sha1", Clean: true})
		}
		for _, rt := range spec.RequiredTargets {
			pkgs := sortedCopy(rt.ExpectedPackages)
			p.Targets = append(p.Targets, expandedTarget{
				Repo: rt.Repo, ModuleDir: rt.ModuleDir, Layer: rt.Layer, Pattern: rt.Pattern,
				Required: true, HandoffOwner: rt.HandoffOwner, Status: "ok",
				ExpectedPackages: pkgs, ExpandedPackages: pkgs,
			})
		}
		return p
	}
	eval := func(t *testing.T, p *kernelQualificationProfile) *promotionVerdict {
		t.Helper()
		var err error
		p.StructuralSHA256, err = computeKernelProfileDigest(p)
		if err != nil {
			t.Fatal(err)
		}
		v, err := evaluateKernelProfile(p, &exp, strings.Repeat("b", 64), time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC), true, false, nil, "")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	hasRule := func(v *promotionVerdict, rule string) bool {
		for _, b := range v.Blockers {
			if b.RuleID == rule {
				return true
			}
		}
		return false
	}

	// Baseline: zero target/runtime/policy/edge blockers (only synthetic compile edges/evidence/module pins absent).
	okProf := baseProfile()
	okV := eval(t, &okProf)
	for _, forbidden := range []string{"missing-required-target", "runtime-handoff-mismatch", "architecture-policy-violation", "policy-pin-mismatch"} {
		if hasRule(okV, forbidden) {
			t.Fatalf("unexpected baseline blocker %s: %+v", forbidden, okV.Blockers)
		}
	}

	// Dropping any critical Host Split v1 target must fail closed with missing-required-target.
	dropKeys := []string{
		"ada|conversation|test|.",
		"ada|adapters/nectere|test|.",
		"ada|adapters/nectere|test|./eventumtest",
		"ada|adapters/self/operational/nectere|test|.",
		"ada|bundle|test|./cmd/ada",
		"nectere|voice|test|./driver",
		"nectere|voice|test|./internal/timingobs",
		"nectere|.|provider|./voicecli",
		"ada|adapters/nectere|runtime|ada-nectere-review-port",
		"nectere|voice|runtime|nectere-voice-client-host",
	}
	for _, dk := range dropKeys {
		t.Run("drop/"+dk, func(t *testing.T) {
			p := baseProfile()
			filtered := p.Targets[:0]
			for _, tgt := range p.Targets {
				if c04TargetKey(tgt.Repo, tgt.ModuleDir, tgt.Layer, tgt.Pattern) != dk {
					filtered = append(filtered, tgt)
				}
			}
			p.Targets = filtered
			v := eval(t, &p)
			if v.Allowed || !hasRule(v, "missing-required-target") {
				t.Fatalf("dropping %s did not emit missing-required-target: allowed=%v blockers=%+v", dk, v.Allowed, v.Blockers)
			}
		})
	}

	// Stripping module_dir from AV/AN must fail closed (cannot silently revert to root ada).
	for _, modDir := range []string{"conversation", "adapters/nectere"} {
		t.Run("strip_module_dir/"+modDir, func(t *testing.T) {
			p := baseProfile()
			for i := range p.Targets {
				if p.Targets[i].Repo == "ada" && p.Targets[i].ModuleDir == modDir && p.Targets[i].Pattern == "." && p.Targets[i].Layer == "test" {
					p.Targets[i].ModuleDir = ""
					p.Targets[i].Pattern = "./" + modDir
				}
			}
			v := eval(t, &p)
			if v.Allowed || !hasRule(v, "missing-required-target") {
				t.Fatalf("stripping module_dir=%s did not emit missing-required-target", modDir)
			}
		})
	}

	// Removing a required runtime handoff must fail closed with both mismatch and exact unobserved runtime edge.
	t.Run("drop_runtime_handoff/review_port", func(t *testing.T) {
		p := baseProfile()
		rhs := make([]runtimeHandoff, 0, len(p.RuntimeHandoffs)-1)
		for _, h := range p.RuntimeHandoffs {
			if h.ID != "ada-nectere-review-port" {
				rhs = append(rhs, h)
			}
		}
		p.RuntimeHandoffs = rhs
		v := eval(t, &p)
		var sawEdge bool
		for _, b := range v.Blockers {
			if b.RuleID == "unobserved-required-edge" && b.Subject == "[runtime] ada/adapters/nectere -> nectere" {
				sawEdge = true
			}
		}
		if v.Allowed || !hasRule(v, "runtime-handoff-mismatch") || !sawEdge {
			t.Fatalf("dropping review-port runtime handoff did not emit mismatch+exact runtime edge: allowed=%v sawEdge=%v", v.Allowed, sawEdge)
		}
	})

	// Drifting archpolicy digest in scanned checkout must fail closed with policy-pin-mismatch.
	t.Run("corrupt_policy_pin/archpolicy", func(t *testing.T) {
		p := baseProfile()
		p.PolicyPins[0].SHA256 = strings.Repeat("0", 64)
		v := eval(t, &p)
		if v.Allowed || !hasRule(v, "policy-pin-mismatch") {
			t.Fatalf("corrupting archpolicy digest did not emit policy-pin-mismatch: allowed=%v", v.Allowed)
		}
	})
}
