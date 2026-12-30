package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

func TestC03TrackedSpecsHostSplitCoverage(t *testing.T) {
	repo := realRepoRoot(t)

	candSpec, err := loadCandidateSpec(filepath.Join(repo, "qualification", "candidate-spec.json"), repo)
	if err != nil {
		t.Fatalf("load candidate-spec.json: %v", err)
	}
	kSpecRaw, err := os.ReadFile(filepath.Join(repo, "qualification", "kernel-profile-spec.json"))
	if err != nil {
		t.Fatal(err)
	}
	var kSpec kernelProfileSpec
	if err := decodeStrictJSON(kSpecRaw, &kSpec); err != nil {
		t.Fatalf("decode kernel-profile-spec.json: %v", err)
	}
	if err := validateKernelSpec(&kSpec); err != nil {
		t.Fatalf("validateKernelSpec: %v", err)
	}
	probeSpec, err := loadConsumerProbeSpec(filepath.Join(repo, "qualification", "consumer-probes.json"))
	if err != nil {
		t.Fatalf("load consumer-probes.json: %v", err)
	}

	// 1. Zero stale root ./conversation or ./adapters/nectere targets under ada.
	for _, tgt := range append(append([]depTarget{}, candSpec.BinaryTargets...), candSpec.TestTargets...) {
		if tgt.Repo == "ada" && tgt.ModuleDir == "" && (tgt.Pattern == "./conversation" || tgt.Pattern == "./adapters/nectere") {
			t.Fatalf("stale root target in candidate-spec.json: %+v", tgt)
		}
	}
	for _, tgt := range append(append([]kernelTargetSpec{}, kSpec.RequiredTargets...), kSpec.OptionalTargets...) {
		if tgt.Repo == "ada" && tgt.ModuleDir == "" && (tgt.Pattern == "./conversation" || tgt.Pattern == "./adapters/nectere") {
			t.Fatalf("stale root target in kernel-profile-spec.json: %+v", tgt)
		}
	}
	for _, s := range probeSpec.Suites {
		if s.Repo == "ada" && s.ModuleDir == "" && (s.Pattern == "./conversation" || s.Pattern == "./adapters/nectere") {
			t.Fatalf("stale root suite in consumer-probes.json: %+v", s)
		}
	}

	// 2. Required Host Split v1 targets in kernel-profile-spec.json with exact original package identities.
	kReq := map[string]kernelTargetSpec{}
	for _, rt := range kSpec.RequiredTargets {
		kReq[targetIdentityKey(rt.Repo, rt.ModuleDir, rt.Layer, rt.Pattern)] = rt
	}
	wantKernel := []struct {
		repo, modDir, layer, pat, pkg, owner string
	}{
		{"ada", "", "provider", "./cmd/ada", "github.com/WillBeebe/ada/cmd/ada", "ada"},
		{"ada", "", "test", "./cmd/ada", "github.com/WillBeebe/ada/cmd/ada", "ada"},
		{"ada", "", "provider", "./tatrix", "github.com/WillBeebe/ada/tatrix", "ada"},
		{"ada", "", "test", "./tatrix", "github.com/WillBeebe/ada/tatrix", "ada"},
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
		{"nectere", "", "provider", "./turnloopapi", "github.com/WillBeebe/nectere/v2/turnloopapi", "nectere"},
		{"nectere", "", "test", "./turnloopapi", "github.com/WillBeebe/nectere/v2/turnloopapi", "nectere"},
		{"nectere", "", "provider", "./voicecli", "github.com/WillBeebe/nectere/v2/voicecli", "nectere"},
		{"nectere", "", "test", "./voicecli", "github.com/WillBeebe/nectere/v2/voicecli", "nectere"},
		{"nectere", "", "provider", "./cmd/nectere-voice", "github.com/WillBeebe/nectere/v2/cmd/nectere-voice", "nectere"},
		{"nectere", "", "test", "./cmd/nectere-voice", "github.com/WillBeebe/nectere/v2/cmd/nectere-voice", "nectere"},
		{"nectere", "voice", "provider", "./driver", "github.com/WillBeebe/nectere/voice/driver", "nectere"},
		{"nectere", "voice", "test", "./driver", "github.com/WillBeebe/nectere/voice/driver", "nectere"},
		{"nectere", "voice", "provider", "./cmd/nectere-voice", "github.com/WillBeebe/nectere/voice/cmd/nectere-voice", "nectere"},
		{"nectere", "voice", "provider", "./internal/timingobs", "github.com/WillBeebe/nectere/voice/internal/timingobs", "nectere"},
		{"nectere", "voice", "test", "./internal/timingobs", "github.com/WillBeebe/nectere/voice/internal/timingobs", "nectere"},
		{"ada", "adapters/nectere", "runtime", "ada-nectere-review-port", "ada-nectere-review-port", "nectere-host"},
		{"nectere", "voice", "runtime", "nectere-voice-client-host", "nectere-voice-client-host", "nectere-host"},
	}
	for _, w := range wantKernel {
		k := targetIdentityKey(w.repo, w.modDir, w.layer, w.pat)
		got, ok := kReq[k]
		if !ok {
			t.Fatalf("kernel-profile-spec.json missing %s", formatTargetIdentity(w.repo, w.modDir, w.layer, w.pat))
		}
		if !slices.Equal(got.ExpectedPackages, []string{w.pkg}) {
			t.Fatalf("%s expected_packages = %v, want [%s]", got.ID, got.ExpectedPackages, w.pkg)
		}
		if got.HandoffOwner != w.owner {
			t.Fatalf("%s handoff_owner = %q, want %q", got.ID, got.HandoffOwner, w.owner)
		}
	}

	// Verify candidate-spec.json mirrors moved/added binary and test targets.
	candBin := map[string]bool{}
	for _, b := range candSpec.BinaryTargets {
		candBin[b.Repo+"\x00"+b.ModuleDir+"\x00"+b.Pattern] = true
	}
	candTest := map[string]bool{}
	for _, tt := range candSpec.TestTargets {
		candTest[tt.Repo+"\x00"+tt.ModuleDir+"\x00"+tt.Pattern] = true
	}
	for _, w := range wantKernel {
		if w.layer == "runtime" {
			continue
		}
		key := w.repo + "\x00" + w.modDir + "\x00" + w.pat
		if w.layer == "provider" && !candBin[key] {
			t.Fatalf("candidate-spec.json binary_targets missing %s", formatTargetIdentity(w.repo, w.modDir, w.layer, w.pat))
		}
		if w.layer == "test" && !candTest[key] {
			t.Fatalf("candidate-spec.json test_targets missing %s", formatTargetIdentity(w.repo, w.modDir, w.layer, w.pat))
		}
	}

	// 3. Four distinguished runtime protocols with owner and veto rules in both specs.
	checkHandoffs := func(label string, list []runtimeHandoff) {
		t.Helper()
		byID := map[string]runtimeHandoff{}
		for _, h := range list {
			byID[h.ID] = h
		}
		want := []struct {
			id, proto, from, to, noteSubstr string
		}{
			{"ada-nectere-adapter", "nectere-loopback-experiment-api", "ada", "nectere", "veto"},
			{"ada-nectere-review-port", "nectere-review-port-http", "ada/adapters/nectere", "nectere", "/api/review-port/*"},
			{"ada-host-conversation", "ada-conversation-turn", "ada", "ada-conversation", "one session owner"},
			{"nectere-voice-client-host", "nectere-voice-http", "nectere/voice", "nectere", "voicecli"},
		}
		seenProto := map[string]string{}
		for _, w := range want {
			h, ok := byID[w.id]
			if !ok {
				t.Fatalf("%s missing runtime_handoff %q", label, w.id)
			}
			if h.Protocol != w.proto || h.From != w.from || h.To != w.to {
				t.Fatalf("%s %s = (%s -> %s, %s), want (%s -> %s, %s)", label, w.id, h.From, h.To, h.Protocol, w.from, w.to, w.proto)
			}
			if strings.TrimSpace(h.DecisionOwner) == "" {
				t.Fatalf("%s %s missing decision_owner", label, w.id)
			}
			if !strings.Contains(strings.ToLower(h.AuthorityNote), "veto") {
				t.Fatalf("%s %s authority_note must explicitly state veto rule: %q", label, w.id, h.AuthorityNote)
			}
			if !strings.Contains(h.AuthorityNote, w.noteSubstr) {
				t.Fatalf("%s %s authority_note missing %q: %q", label, w.id, w.noteSubstr, h.AuthorityNote)
			}
			if prev, dup := seenProto[h.Protocol]; dup {
				t.Fatalf("%s conflates %s and %s under protocol %q", label, prev, w.id, h.Protocol)
			}
			seenProto[h.Protocol] = w.id
		}
	}
	checkHandoffs("candidate-spec.json", candSpec.RuntimeHandoffs)
	checkHandoffs("kernel-profile-spec.json", kSpec.RuntimeHandoffs)

	// 4. Consumer probes cover all split modules, standalone activation, and full sibling drill.
	suites := map[string]consumerProbeSuite{}
	for _, s := range probeSpec.Suites {
		suites[s.ID] = s
	}
	wantSuites := []struct {
		id, repo, modDir, pat, tags, run string
	}{
		{"ada-adapters-nectere", "ada", "adapters/nectere", ".", "", ""},
		{"ada-adapters-nectere-cli", "ada", "adapters/nectere", "./cli", "", ""},
		{"ada-adapters-nectere-eventumtest", "ada", "adapters/nectere", "./eventumtest", "", ""},
		{"ada-operational-nectere", "ada", "adapters/self/operational/nectere", ".", "", ""},
		{"ada-conversation", "ada", "conversation", ".", "", ""},
		{"ada-conversation-cli", "ada", "conversation", "./cli", "", ""},
		{"ada-bundle", "ada", "bundle", "./cmd/ada", "", ""},
		{"ada-tatrix-activation", "ada", "", "./tatrix", "", "^TestE2EDrill_ActivationBoundary$"},
		{"ada-tatrix-crossrepo", "ada", "", "./tatrix", "integration", "^TestE2EDrill_CrossRepoContracts$"},
		{"ada-cmd", "ada", "", "./cmd/ada", "", ""},
		{"nectere-turnloopapi", "nectere", "", "./turnloopapi", "", ""},
		{"nectere-voicecli", "nectere", "", "./voicecli", "", ""},
		{"nectere-cmd-voice", "nectere", "", "./cmd/nectere-voice", "", ""},
		{"nectere-voice-driver", "nectere", "voice", "./driver", "", ""},
		{"nectere-voice-timingobs", "nectere", "voice", "./internal/timingobs", "", ""},
	}
	for _, w := range wantSuites {
		s, ok := suites[w.id]
		if !ok {
			t.Fatalf("consumer-probes.json missing suite %q", w.id)
		}
		if s.Repo != w.repo || s.ModuleDir != w.modDir || s.Pattern != w.pat || s.BuildTags != w.tags || s.Run != w.run {
			t.Fatalf("suite %s = %+v, want %+v", w.id, s, w)
		}
	}
	if !strings.Contains(suites["ada-cmd"].Note, "ada-adapters-nectere") {
		t.Fatalf("ada-cmd suite note must state it does not substitute for AN: %q", suites["ada-cmd"].Note)
	}

	// 5. In-memory expectation parity: C03 target set is self-consistent, and all 8
	// tracked runtime handoffs (including r8/p8 review-port and r9/p9 voice-client-host
	// added in C02b) are approved by archpolicy.fari with zero unapproved blockers.
	synExp := kernelExpectation{
		SchemaVersion:   kernelExpectationSchema,
		ProfileName:     kSpec.ProfileName,
		RequiredRepos:   append([]string{}, kSpec.Repos...),
		RequiredTargets: append([]kernelTargetSpec{}, kSpec.RequiredTargets...),
		RuntimeHandoffs: append([]runtimeHandoff{}, kSpec.RuntimeHandoffs...),
	}
	if err := validateKernelExpectation(&synExp); err != nil {
		t.Fatalf("in-memory C03 expectation invalid: %v", err)
	}
	prof := kernelQualificationProfile{
		SchemaVersion: kernelProfileSchema,
		ProfileName:   kSpec.ProfileName,
		ScanOptions:   scanOptions{GoWork: "off", GoProxy: "off"},
		CheckerPolicy: checkerPolicyIdentity{
			Module: archpolicy.FariModule, Edition: archpolicy.FariEdition,
			SourceSHA256: archpolicy.FariSourceDigest, InterfaceDigest: archpolicy.FariInterfaceDigest, PlanDigest: archpolicy.FariPlanDigest,
		},
		RuntimeHandoffs: append([]runtimeHandoff{}, kSpec.RuntimeHandoffs...),
	}
	for _, r := range kSpec.Repos {
		prof.Repos = append(prof.Repos, kernelRepoRecord{Name: r, HeadSHA: strings.Repeat("a", 40), ObjectFormat: "sha1", Clean: true})
	}
	for _, rt := range kSpec.RequiredTargets {
		pkgs := sortedCopy(rt.ExpectedPackages)
		prof.Targets = append(prof.Targets, expandedTarget{
			Repo: rt.Repo, ModuleDir: rt.ModuleDir, Layer: rt.Layer, Pattern: rt.Pattern,
			Required: true, HandoffOwner: rt.HandoffOwner, Status: "ok",
			ExpectedPackages: pkgs, ExpandedPackages: pkgs,
		})
	}
	prof.StructuralSHA256, err = computeKernelProfileDigest(&prof)
	if err != nil {
		t.Fatal(err)
	}
	verdict, err := evaluateKernelProfile(&prof, &synExp, strings.Repeat("b", 64), time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC), true, false, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	var unapprovedRuntime []string
	for _, b := range verdict.Blockers {
		switch b.RuleID {
		case "missing-required-target", "missing-expected-package", "target-expansion-error", "empty-pattern-expansion", "duplicate-target-identity", "missing-handoff-owner", "runtime-handoff-mismatch":
			t.Fatalf("unexpected C03 in-memory blocker: %+v", b)
		}
		if strings.Contains(b.Subject, "unapproved-runtime-handoff") || strings.Contains(b.Detail, "unapproved-runtime-handoff") {
			unapprovedRuntime = append(unapprovedRuntime, b.Subject)
		}
	}
	if len(unapprovedRuntime) != 0 {
		t.Fatalf("expected 0 unapproved-runtime-handoff blockers after C02b allowlist, got %d: %v", len(unapprovedRuntime), unapprovedRuntime)
	}
}

func TestC03NonemptyExpansionAndMissingNestedModuleFailsClosed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell verification runs on Unix hosts")
	}
	repo := realRepoRoot(t)
	root := t.TempDir()
	repos := filepath.Join(root, "repos")

	writeFakeModule(t, repos, "ada", "github.com/WillBeebe/ada", "1.26.0", nil, "")
	writeFile(t, filepath.Join(repos, "ada", "cmd", "ada", "main.go"), "package main\nfunc main() {}\n")
	writeFile(t, filepath.Join(repos, "ada", "cmd", "ada", "main_test.go"), "package main\nimport \"testing\"\nfunc TestOK(t *testing.T) {}\n")
	if err := os.MkdirAll(filepath.Join(repos, "ada", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Nested module with no test files (missing-nested-test fixture).
	writeFakeModule(t, repos, "ada/conversation", "github.com/WillBeebe/ada/conversation", "1.26.0", nil, "")
	writeFile(t, filepath.Join(repos, "ada", "conversation", "host.go"), "package conversation\nfunc Host() {}\n")

	// candidate -check must fail closed on empty pattern AND missing nested go.mod (adapters/nectere).
	candSpec := `{
  "schema_version": "catena.candidate-profile/1",
  "profile_name": "c03-neg",
  "repos": ["ada"],
  "binary_targets": [
    {"repo": "ada", "pattern": "./cmd/ada"},
    {"repo": "ada", "pattern": "./empty/..."},
    {"repo": "ada", "module_dir": "adapters/nectere", "pattern": "."}
  ],
  "test_targets": [
    {"repo": "ada", "pattern": "./cmd/ada"},
    {"repo": "ada", "module_dir": "adapters/nectere", "pattern": "."}
  ]
}`
	candPath := filepath.Join(root, "cand.json")
	writeFile(t, candPath, candSpec)
	var buf bytes.Buffer
	err := run([]string{"candidate", "-repos", repos, "-spec", candPath, "-check", "-no-gen", "-gowork", "off"}, &buf)
	if err == nil {
		t.Fatalf("expected candidate -check failure, got nil:\n%s", buf.String())
	}
	for _, want := range []string{"unexpanded_pattern", "missing go.mod in adapters/nectere"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("candidate -check error missing %q: %v", want, err)
		}
	}

	// probe must fail closed on missing nested module ada/adapters/nectere.
	missSpec := filepath.Join(root, "miss-probe.json")
	writeFile(t, missSpec, `{"schema_version":"catena.consumer-probes/1","repos":["ada"],"suites":[{"id":"an","repo":"ada","module_dir":"adapters/nectere","pattern":"."}]}`)
	if err := run([]string{"probe", "-repos", repos, "-spec", missSpec}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "missing module ada/adapters/nectere") {
		t.Fatalf("expected missing module error from probe, got %v", err)
	}

	// verify-consumer-probes.sh must fail closed on missing nested test files ([no test files]) and empty expansion.
	script := filepath.Join(repo, "qualification", "verify-consumer-probes.sh")
	noTestSpec := filepath.Join(root, "notest-probe.json")
	writeFile(t, noTestSpec, `{"schema_version":"catena.consumer-probes/1","repos":["ada"],"suites":[{"id":"cmd","repo":"ada","pattern":"./cmd/ada"},{"id":"av","repo":"ada","module_dir":"conversation","pattern":"."}]}`)
	out, err := exec.Command("bash", script, repos, filepath.Join(root, "out-notest"), "--spec", noTestSpec, "--no-race").CombinedOutput()
	if err == nil {
		t.Fatalf("expected verify-consumer-probes.sh to reject nested module with no test files:\n%s", out)
	}
	if !strings.Contains(string(out), "FAIL  av") || !strings.Contains(string(out), "passed=1 failed=1") {
		t.Fatalf("expected av failure despite cmd passing, got:\n%s", out)
	}

	emptySpec := filepath.Join(root, "empty-probe.json")
	writeFile(t, emptySpec, `{"schema_version":"catena.consumer-probes/1","repos":["ada"],"suites":[{"id":"emp","repo":"ada","pattern":"./empty/..."}]}`)
	out, err = exec.Command("bash", script, repos, filepath.Join(root, "out-empty"), "--spec", emptySpec, "--no-race").CombinedOutput()
	if err == nil || !strings.Contains(string(out), "empty package expansion") {
		t.Fatalf("expected empty package expansion failure, got err=%v\n%s", err, out)
	}
}

func TestC03OldVsNewConsumerInstallFixtures(t *testing.T) {
	root := t.TempDir()
	proxyDir := filepath.Join(root, "proxy")
	modCache := filepath.Join(root, "gomodcache")
	t.Cleanup(func() {
		// Make cached read-only files removable by t.TempDir cleanup.
		_ = filepath.WalkDir(modCache, func(p string, d os.DirEntry, err error) error {
			if err == nil && d != nil {
				_ = os.Chmod(p, 0o700)
			}
			return nil
		})
	})

	publish := func(modPath, ver string, files map[string]string) {
		t.Helper()
		dir := filepath.Join(proxyDir, filepath.FromSlash(modPath), "@v")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		goMod, ok := files["go.mod"]
		if !ok {
			t.Fatalf("missing go.mod for %s@%s", modPath, ver)
		}
		writeFile(t, filepath.Join(dir, ver+".mod"), goMod)
		writeFile(t, filepath.Join(dir, ver+".info"), `{"Version":"`+ver+`","Time":"2026-12-30T00:00:00Z"}`)
		listPath := filepath.Join(dir, "list")
		prev, _ := os.ReadFile(listPath)
		writeFile(t, listPath, string(prev)+ver+"\n")

		zf, err := os.Create(filepath.Join(dir, ver+".zip"))
		if err != nil {
			t.Fatal(err)
		}
		zw := zip.NewWriter(zf)
		var names []string
		for k := range files {
			names = append(names, k)
		}
		slices.Sort(names)
		for _, name := range names {
			w, err := zw.Create(modPath + "@" + ver + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(files[name])); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := zf.Close(); err != nil {
			t.Fatal(err)
		}
	}

	// Old A v0.4.4 still owns conversation and adapters/nectere.
	publish("example.com/ada", "v0.4.4", map[string]string{
		"go.mod":                   "module example.com/ada\n\ngo 1.26.0\n",
		"core/core.go":             "package core\nconst Ver = \"0.4.4\"\n",
		"conversation/host.go":     "package conversation\nconst From = \"old-root\"\n",
		"adapters/nectere/recv.go": "package nectere\nconst From = \"old-root\"\n",
	})
	// Clean A v0.5.0 removes conversation and adapters/nectere from its archive.
	publish("example.com/ada", "v0.5.0", map[string]string{
		"go.mod":       "module example.com/ada\n\ngo 1.26.0\n",
		"core/core.go": "package core\nconst Ver = \"0.5.0\"\n",
	})
	// Unbumped nested AV/AN v0.1.0 (illustrating ambiguous import when paired with old A v0.4.4).
	publish("example.com/ada/conversation", "v0.1.0", map[string]string{
		"go.mod":  "module example.com/ada/conversation\n\ngo 1.26.0\n",
		"host.go": "package conversation\nconst From = \"av\"\n",
	})
	publish("example.com/ada/adapters/nectere", "v0.1.0", map[string]string{
		"go.mod":  "module example.com/ada/adapters/nectere\n\ngo 1.26.0\n",
		"recv.go": "package nectere\nconst From = \"an\"\n",
	})
	// Properly pinned nested AV/AN v0.2.0 and AO v0.1.0 requiring clean A v0.5.0.
	publish("example.com/ada/conversation", "v0.2.0", map[string]string{
		"go.mod":  "module example.com/ada/conversation\n\ngo 1.26.0\n\nrequire example.com/ada v0.5.0\n",
		"host.go": "package conversation\nimport _ \"example.com/ada/core\"\nconst From = \"av-0.2\"\n",
	})
	publish("example.com/ada/adapters/nectere", "v0.2.0", map[string]string{
		"go.mod":  "module example.com/ada/adapters/nectere\n\ngo 1.26.0\n\nrequire example.com/ada v0.5.0\n",
		"recv.go": "package nectere\nimport _ \"example.com/ada/core\"\nconst From = \"an-0.2\"\n",
	})
	publish("example.com/ada/adapters/self/operational/nectere", "v0.1.0", map[string]string{
		"go.mod": "module example.com/ada/adapters/self/operational/nectere\n\ngo 1.26.0\n\nrequire example.com/ada v0.5.0\n",
		"obs.go": "package nectere\nimport _ \"example.com/ada/core\"\nconst From = \"ao-0.1\"\n",
	})

	runGo := func(dir string, args ...string) (string, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(goEnvWith("off", "file://"+filepath.ToSlash(proxyDir)), "GOSUMDB=off", "GOMODCACHE="+modCache, "GOTOOLCHAIN=local", "GOENV=off")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	// Case 1: Old A v0.4.4 + unbumped AV v0.1.0 / AN v0.1.0 -> ambiguous import.
	for _, tc := range []struct{ name, mod, pkg string }{
		{"av", "example.com/ada/conversation", "example.com/ada/conversation"},
		{"an", "example.com/ada/adapters/nectere", "example.com/ada/adapters/nectere"},
	} {
		cdir := filepath.Join(root, "ambig-"+tc.name)
		writeFile(t, filepath.Join(cdir, "go.mod"), "module example.com/consumer\n\ngo 1.26.0\n\nrequire (\n\texample.com/ada v0.4.4\n\t"+tc.mod+" v0.1.0\n)\n")
		writeFile(t, filepath.Join(cdir, "main.go"), "package main\nimport _ \""+tc.pkg+"\"\nfunc main() {}\n")
		out, err := runGo(cdir, "list", "-mod=mod", tc.pkg)
		if err == nil || !strings.Contains(out, "ambiguous import") {
			t.Fatalf("expected ambiguous import for old A + %s, got err=%v\n%s", tc.name, err, out)
		}
	}

	// Case 2: Joint upgrade to clean A v0.5.0 + AV v0.2.0 + AN v0.2.0 + AO v0.1.0 -> exact nested module owners.
	cdir := filepath.Join(root, "clean-upgrade")
	writeFile(t, filepath.Join(cdir, "go.mod"), "module example.com/consumer\n\ngo 1.26.0\n\nrequire (\n\texample.com/ada v0.4.4\n\texample.com/ada/conversation v0.2.0\n\texample.com/ada/adapters/nectere v0.2.0\n\texample.com/ada/adapters/self/operational/nectere v0.1.0\n)\n")
	writeFile(t, filepath.Join(cdir, "main.go"), "package main\nimport (\n\t_ \"example.com/ada/core\"\n\t_ \"example.com/ada/conversation\"\n\t_ \"example.com/ada/adapters/nectere\"\n\t_ \"example.com/ada/adapters/self/operational/nectere\"\n)\nfunc main() {}\n")
	if out, err := runGo(cdir, "mod", "tidy"); err != nil {
		t.Fatalf("clean upgrade go mod tidy failed: %v\n%s", err, out)
	}
	out, err := runGo(cdir, "list", "-mod=readonly", "-f", "{{.ImportPath}} {{.Module.Path}}@{{.Module.Version}}",
		"example.com/ada/core",
		"example.com/ada/conversation",
		"example.com/ada/adapters/nectere",
		"example.com/ada/adapters/self/operational/nectere",
	)
	if err != nil {
		t.Fatalf("clean upgrade go list failed: %v\n%s", err, out)
	}
	wantLines := []string{
		"example.com/ada/core example.com/ada@v0.5.0",
		"example.com/ada/conversation example.com/ada/conversation@v0.2.0",
		"example.com/ada/adapters/nectere example.com/ada/adapters/nectere@v0.2.0",
		"example.com/ada/adapters/self/operational/nectere example.com/ada/adapters/self/operational/nectere@v0.1.0",
	}
	for _, wl := range wantLines {
		if !strings.Contains(out, wl) {
			t.Fatalf("clean upgrade owner output missing %q:\n%s", wl, out)
		}
	}
}

func TestC03RootEllipsisIncompleteAndCmdAdaNotANSubstitute(t *testing.T) {
	root := t.TempDir()
	ada := filepath.Join(root, "ada")
	writeFakeModule(t, root, "ada", "github.com/WillBeebe/ada", "1.26.0", nil, "")
	writeFile(t, filepath.Join(ada, "cmd", "ada", "main.go"), "package main\nfunc main() {}\n")
	writeFile(t, filepath.Join(ada, "cmd", "ada", "main_test.go"), "package main\nimport \"testing\"\nfunc TestCmd(t *testing.T) {}\n")
	for _, sub := range []string{"conversation", "adapters/nectere", "adapters/self/operational/nectere", "bundle"} {
		writeFakeModule(t, root, "ada/"+sub, "github.com/WillBeebe/ada/"+sub, "1.26.0", nil, "")
		writeFile(t, filepath.Join(ada, filepath.FromSlash(sub), "pkg.go"), "package p\n")
	}
	writeFile(t, filepath.Join(ada, "adapters", "nectere", "fail_test.go"), "package p\nimport \"testing\"\nfunc TestAN(t *testing.T) { t.Fatal(\"boom\") }\n")

	runGo := func(dir string, args ...string) (string, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(goEnvWith("off", "off"), "GOTOOLCHAIN=local")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	listed, err := runGo(ada, "list", "./...")
	if err != nil {
		t.Fatalf("root go list ./... failed: %v\n%s", err, listed)
	}
	for _, nested := range []string{
		"github.com/WillBeebe/ada/conversation",
		"github.com/WillBeebe/ada/adapters/nectere",
		"github.com/WillBeebe/ada/adapters/self/operational/nectere",
		"github.com/WillBeebe/ada/bundle",
	} {
		if strings.Contains(listed, nested) {
			t.Fatalf("root ./... unexpectedly included nested module %s:\n%s", nested, listed)
		}
	}
	// Root cmd/ada and root ./... pass even though AN is failing.
	if out, err := runGo(ada, "test", "./..."); err != nil {
		t.Fatalf("root go test ./... should pass (proving it omits AN), got %v\n%s", err, out)
	}
	if out, err := runGo(filepath.Join(ada, "adapters", "nectere"), "test", "."); err == nil {
		t.Fatalf("expected AN test to fail independently of passing root cmd/ada:\n%s", out)
	}
}

func TestC03WaveTagPrefixesOrderAndSplitCommitsAhead(t *testing.T) {
	root := t.TempDir()
	repos := filepath.Join(root, "repos")
	adaDir := filepath.Join(repos, "ada")

	writeFakeModule(t, repos, "ada", "github.com/WillBeebe/ada", "1.26.0", nil, "")
	writeFakeModule(t, repos, "ada/adapters/self/sharedstore/pgwirecas", "github.com/WillBeebe/ada/adapters/self/sharedstore/pgwirecas", "1.26.0", nil, "")
	writeFile(t, filepath.Join(adaDir, "root.go"), "package ada\n")
	writeFile(t, filepath.Join(adaDir, "conversation", "host.go"), "package conversation\n")
	writeFile(t, filepath.Join(adaDir, "adapters", "self", "sharedstore", "pgwirecas", "store.go"), "package pgwirecas\n")

	gitRun := func(args ...string) {
		t.Helper()
		full := append([]string{"-C", adaDir, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)
		if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}
	gitRun("init", "-b", "main")
	gitRun("add", ".")
	gitRun("commit", "-m", "v0.4.4 baseline")
	gitRun("tag", "v0.4.4")
	gitRun("tag", "adapters/self/sharedstore/pgwirecas/v0.1.1")

	specPath := filepath.Join(root, "spec.json")
	writeFile(t, specPath, `{"schema_version":"catena.candidate-profile/1","profile_name":"ada","repos":["ada"]}`)
	readPlan := func() map[string]waveModule {
		t.Helper()
		var buf bytes.Buffer
		if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-format", "json", "-check"}, &buf); err != nil {
			t.Fatalf("waves failed: %v\n%s", err, buf.String())
		}
		var plan wavePlan
		if err := json.Unmarshal(buf.Bytes(), &plan); err != nil {
			t.Fatal(err)
		}
		out := map[string]waveModule{}
		for _, m := range plan.Modules {
			out[m.RelDir] = m
		}
		return out
	}

	// 1. Editing only an already-nested module keeps root ahead=0.
	writeFile(t, filepath.Join(adaDir, "adapters", "self", "sharedstore", "pgwirecas", "store.go"), "package pgwirecas\n// edit\n")
	gitRun("add", "adapters/self/sharedstore/pgwirecas/store.go")
	gitRun("commit", "-m", "pgwirecas only")
	m1 := readPlan()
	if m1["ada"].CommitsAhead != 0 || m1["ada/adapters/self/sharedstore/pgwirecas"].CommitsAhead != 1 {
		t.Fatalf("step 1 ahead = root:%d pg:%d, want 0/1", m1["ada"].CommitsAhead, m1["ada/adapters/self/sharedstore/pgwirecas"].CommitsAhead)
	}

	// 2. Adding ONLY conversation/go.mod splits a formerly root-owned package -> MUST count as root ahead=1.
	writeFakeModule(t, repos, "ada/conversation", "github.com/WillBeebe/ada/conversation", "1.26.0", nil, "")
	gitRun("add", "conversation/go.mod")
	gitRun("commit", "-m", "split conversation into AV")
	m2 := readPlan()
	if m2["ada"].CommitsAhead != 1 {
		t.Fatalf("step 2 root ahead = %d, want 1 after splitting root-owned conversation/", m2["ada"].CommitsAhead)
	}

	// 3. Tag v0.5.0 and add brand-new bundle/ (did not exist at v0.5.0) -> root ahead=0.
	gitRun("tag", "v0.5.0")
	writeFakeModule(t, repos, "ada/bundle", "github.com/WillBeebe/ada/bundle", "1.26.0", nil, "")
	writeFile(t, filepath.Join(adaDir, "bundle", "cmd", "ada", "main.go"), "package main\nfunc main() {}\n")
	gitRun("add", "bundle")
	gitRun("commit", "-m", "add new bundle module")
	m3 := readPlan()
	if m3["ada"].CommitsAhead != 0 {
		t.Fatalf("step 3 root ahead = %d, want 0 for brand-new bundle/", m3["ada"].CommitsAhead)
	}

	// 4. Full 8-module pinned partial order and tag prefixes.
	orderRepos := filepath.Join(root, "order")
	writeFakeModule(t, orderRepos, "ada", "github.com/WillBeebe/ada", "1.27.0", nil, "")
	writeFakeModule(t, orderRepos, "ada-conversation", "github.com/WillBeebe/ada-conversation", "1.26.0", nil, "")
	writeFakeModule(t, orderRepos, "nectere", "github.com/WillBeebe/nectere/v2", "1.27.0", nil, "")
	writeFakeModule(t, orderRepos, "ada/conversation", "github.com/WillBeebe/ada/conversation", "1.27.0", []string{"github.com/WillBeebe/ada v0.5.0", "github.com/WillBeebe/ada-conversation v0.2.1"}, "")
	writeFakeModule(t, orderRepos, "ada/adapters/nectere", "github.com/WillBeebe/ada/adapters/nectere", "1.27.0", []string{"github.com/WillBeebe/ada v0.5.0", "github.com/WillBeebe/nectere/v2 v2.10.0"}, "")
	writeFakeModule(t, orderRepos, "ada/adapters/self/operational/nectere", "github.com/WillBeebe/ada/adapters/self/operational/nectere", "1.27.0", []string{"github.com/WillBeebe/ada v0.5.0", "github.com/WillBeebe/nectere/v2 v2.10.0"}, "")
	writeFakeModule(t, orderRepos, "ada/bundle", "github.com/WillBeebe/ada/bundle", "1.27.0", []string{"github.com/WillBeebe/ada v0.5.0", "github.com/WillBeebe/ada/conversation v0.1.0", "github.com/WillBeebe/ada/adapters/nectere v0.1.0"}, "")
	writeFakeModule(t, orderRepos, "nectere/voice", "github.com/WillBeebe/nectere/voice", "1.27.0", []string{"github.com/WillBeebe/nectere/v2 v2.10.0", "github.com/WillBeebe/ada-conversation v0.2.1"}, "")
	orderSpec := filepath.Join(root, "order-spec.json")
	writeFile(t, orderSpec, `{"schema_version":"catena.candidate-profile/1","profile_name":"order","repos":["ada","ada-conversation","nectere"]}`)
	var obuf bytes.Buffer
	if err := run([]string{"waves", "-repos", orderRepos, "-spec", orderSpec, "-format", "json", "-check"}, &obuf); err != nil {
		t.Fatalf("order waves failed: %v\n%s", err, obuf.String())
	}
	var oplan wavePlan
	if err := json.Unmarshal(obuf.Bytes(), &oplan); err != nil {
		t.Fatal(err)
	}
	byRel := map[string]waveModule{}
	for _, m := range oplan.Modules {
		byRel[m.RelDir] = m
	}
	wantPrefixes := map[string]string{
		"ada/conversation":                      "conversation/",
		"ada/adapters/nectere":                  "adapters/nectere/",
		"ada/adapters/self/operational/nectere": "adapters/self/operational/nectere/",
		"ada/bundle":                            "bundle/",
		"nectere/voice":                         "voice/",
	}
	for rel, pfx := range wantPrefixes {
		if byRel[rel].TagPrefix != pfx {
			t.Fatalf("%s tag_prefix = %q, want %q", rel, byRel[rel].TagPrefix, pfx)
		}
	}
	for _, edge := range [][2]string{
		{"ada", "ada/conversation"},
		{"ada-conversation", "ada/conversation"},
		{"ada", "ada/adapters/nectere"},
		{"nectere", "ada/adapters/nectere"},
		{"ada", "ada/adapters/self/operational/nectere"},
		{"nectere", "ada/adapters/self/operational/nectere"},
		{"nectere", "nectere/voice"},
		{"ada-conversation", "nectere/voice"},
		{"ada/conversation", "ada/bundle"},
		{"ada/adapters/nectere", "ada/bundle"},
	} {
		if !(byRel[edge[0]].Wave < byRel[edge[1]].Wave) {
			t.Fatalf("expected %s (W%d) before %s (W%d)", edge[0], byRel[edge[0]].Wave, edge[1], byRel[edge[1]].Wave)
		}
	}
}

func TestC03ProbeOptionsAndScriptsDryRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell verification runs on Unix hosts")
	}
	repo := realRepoRoot(t)
	root := t.TempDir()
	repos := filepath.Join(root, "repos")

	writeFakeModule(t, repos, "ada", "github.com/WillBeebe/ada", "1.27.0", nil, "")
	writeFakeModule(t, repos, "ada/conversation", "github.com/WillBeebe/ada/conversation", "1.27.0", nil, "")
	writeFakeModule(t, repos, "ada/adapters/nectere", "github.com/WillBeebe/ada/adapters/nectere", "1.27.0", nil, "")
	writeFakeModule(t, repos, "ada/bundle", "github.com/WillBeebe/ada/bundle", "1.27.0", nil, "")
	writeFakeModule(t, repos, "nectere", "github.com/WillBeebe/nectere/v2", "1.27.0", nil, "")
	writeFakeModule(t, repos, "nectere/voice", "github.com/WillBeebe/nectere/voice", "1.27.0", nil, "")
	writeFakeModule(t, repos, "unrelated", "github.com/WillBeebe/unrelated", "1.27.0", nil, "")
	writeFile(t, filepath.Join(repos, "ada", "tatrix", "t.go"), "package tatrix\n")
	writeFile(t, filepath.Join(repos, "ada", "adapters", "nectere", "r.go"), "package nectere\n")

	specPath := filepath.Join(root, "probes.json")
	writeFile(t, specPath, `{
  "schema_version": "catena.consumer-probes/1",
  "repos": ["ada", "nectere", "unrelated"],
  "suites": [
    {"id": "an", "repo": "ada", "module_dir": "adapters/nectere", "pattern": ".", "extra_use": ["ada", "nectere"]},
    {"id": "cross", "repo": "ada", "pattern": "./tatrix", "build_tags": "integration", "run": "^TestE2EDrill_CrossRepoContracts$"}
  ]
}`)

	// Provider filtering selects AN through extra_use even without require lines.
	var tsv bytes.Buffer
	if err := run([]string{"probe", "-repos", repos, "-spec", specPath, "-providers", "nectere", "-format", "tsv"}, &tsv); err != nil {
		t.Fatalf("probe -providers nectere failed: %v", err)
	}
	if !strings.Contains(tsv.String(), "an\tada/adapters/nectere\t") {
		t.Fatalf("expected AN suite selected via extra_use, got:\n%s", tsv.String())
	}

	// Unsafe build_tags and run flags fail closed.
	badSpec := filepath.Join(root, "bad-probes.json")
	writeFile(t, badSpec, `{"schema_version":"catena.consumer-probes/1","repos":["ada"],"suites":[{"id":"x","repo":"ada","pattern":".","build_tags":"-exec=bad"}]}`)
	if err := run([]string{"probe", "-repos", repos, "-spec", badSpec}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected unsafe build_tags rejection")
	}

	// verify-consumer-probes.sh --dry-run includes -tags and -run, and fails on zero matched suites without --allow-empty.
	probeScript := filepath.Join(repo, "qualification", "verify-consumer-probes.sh")
	out, err := exec.Command("bash", probeScript, repos, filepath.Join(root, "p-dry"), "--spec", specPath, "--dry-run").CombinedOutput()
	if err != nil {
		t.Fatalf("verify-consumer-probes.sh --dry-run failed: %v\n%s", err, out)
	}
	for _, want := range []string{"-tags=integration", "-run \\^TestE2EDrill_CrossRepoContracts\\$"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("dry-run missing %q:\n%s", want, out)
		}
	}
	if out, err := exec.Command("bash", probeScript, repos, filepath.Join(root, "p-zero"), "--spec", specPath, "--providers", "unrelated", "--dry-run").CombinedOutput(); err == nil {
		t.Fatalf("expected zero-match failure without --allow-empty:\n%s", out)
	}
	if out, err := exec.Command("bash", probeScript, repos, filepath.Join(root, "p-zero-ok"), "--spec", specPath, "--providers", "unrelated", "--allow-empty", "--dry-run").CombinedOutput(); err != nil {
		t.Fatalf("expected zero-match success with --allow-empty, got %v\n%s", err, out)
	}

	// verify-native-profiles.sh syntax, dry-run, and replace rejection.
	nativeScript := filepath.Join(repo, "qualification", "verify-native-profiles.sh")
	if out, err := exec.Command("bash", "-n", nativeScript).CombinedOutput(); err != nil {
		t.Fatalf("bash -n verify-native-profiles.sh failed: %v\n%s", err, out)
	}
	out, err = exec.Command("bash", nativeScript, repos, filepath.Join(root, "nat-dry"), "--dry-run").CombinedOutput()
	if err != nil {
		t.Fatalf("verify-native-profiles.sh --dry-run failed: %v\n%s", err, out)
	}
	for _, want := range []string{"build-core", "build-voice build-bridge build-full", "build-voice-stock", "build-voice-enhanced", "Native profile dry-run complete."} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("native dry-run missing %q:\n%s", want, out)
		}
	}
	badWork := filepath.Join(root, "bad.work")
	writeFile(t, badWork, "go 1.27.0\nreplace example.com/a => ./a\n")
	if out, err := exec.Command("bash", nativeScript, repos, filepath.Join(root, "nat-bad"), "--staging-gowork", badWork, "--dry-run").CombinedOutput(); err == nil || !strings.Contains(string(out), "replace directive") {
		t.Fatalf("expected replace directive rejection in verify-native-profiles.sh, got err=%v\n%s", err, out)
	}

	// verify.sh mater-c02 dry-run reflects split modules.
	for _, r := range []string{"mater", "nexum", "eventum", "vestigium", "memoria", "cogitamus", "nectere-extensions", "fari"} {
		if err := os.MkdirAll(filepath.Join(repos, r), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("bash", filepath.Join(repo, "qualification", "verify.sh"), repos, filepath.Join(root, "v-dry"), "mater-c02")
	cmd.Env = append(os.Environ(), "MATER_C02_DRY_RUN=1")
	out, err = cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("verify.sh mater-c02 dry-run failed: %v\n%s", err, out)
	}
	for _, want := range []string{"TestE2EDrill_ActivationBoundary", "TestE2EDrill_CrossRepoContracts", "does NOT substitute for AN", "nectere/voice", "voicecli", "cmd/nectere-voice"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("verify.sh mater-c02 dry-run missing %q:\n%s", want, out)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
