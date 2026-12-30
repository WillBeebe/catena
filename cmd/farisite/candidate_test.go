package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCandidateArchPolicyFariParityWhenFaricAvailable(t *testing.T) {
	repo := realRepoRoot(t)
	faricBin, err := locateFaric("", repo)
	if err != nil {
		t.Skipf("faric not installed: %v", err)
	}
	src := filepath.Join(repo, "cmd", "farisite", "archpolicy", "archpolicy.fari")
	wantFile := filepath.Join(repo, "cmd", "farisite", "archpolicy", "archpolicy_gen.go")
	tmpOut := filepath.Join(t.TempDir(), "archpolicy_gen.go")
	cmd := exec.Command(faricBin, "app", "-experimental-app", "-target", "go_lib", "-package", "archpolicy", "-o", tmpOut, src)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("faric app failed: %v\n%s", err, out)
	}
	got, err := os.ReadFile(tmpOut)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(wantFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("cmd/farisite/archpolicy/archpolicy_gen.go is out of date with archpolicy.fari")
	}
}

func writeJSONFixture(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCandidatePolicyPositiveFixture(t *testing.T) {
	prof := candidateProfile{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "positive-fixture",
		Modules: []moduleRecord{
			{
				Repo: "mater", GoModPath: "mater/go.mod", Module: "github.com/WillBeebe/mater", GoVersion: "1.26.0",
				Requires: []modRequire{{Module: "github.com/WillBeebe/pgwire", Version: "v0.1.0"}},
			},
			{
				Repo: "nectere", GoModPath: "nectere/sdk/go.mod", Module: "github.com/WillBeebe/nectere/sdk", IsNested: true, GoVersion: "1.26.0",
			},
			{
				Repo: "nectere", GoModPath: "nectere/integration/extcompat/go.mod", Module: "github.com/WillBeebe/nectere/v2/integration/extcompat", IsNested: true, GoVersion: "1.26.0",
				Requires: []modRequire{
					{Module: "github.com/WillBeebe/nectere-extensions", Version: "v1.3.0"},
					{Module: "github.com/WillBeebe/nectere/sdk", Version: "v0.1.0"},
				},
			},
			{
				Repo: "nectere-extensions", GoModPath: "nectere-extensions/go.mod", Module: "github.com/WillBeebe/nectere-extensions", GoVersion: "1.26.0",
				Requires: []modRequire{
					{Module: "github.com/WillBeebe/nectere/sdk", Version: "v0.1.0"},
					{Module: "github.com/WillBeebe/nectere/v2", Version: "v2.6.2"},
				},
			},
			{
				Repo: "catena-labs", GoModPath: "catena-labs/go.mod", Module: "github.com/WillBeebe/catena-labs", GoVersion: "1.26.0",
				Requires: []modRequire{{Module: "github.com/WillBeebe/ada-conversation", Version: "v0.1.0"}},
			},
			{
				Repo: "fari", GoModPath: "fari/file/go.mod", Module: "github.com/WillBeebe/fari/file", IsNested: true, GoVersion: "1.26.0",
			},
		},
		Packages: packageView{
			Binary: []packageDeps{
				{
					Repo: "nectere", Pattern: "./cmd/nectere-exec", Profile: "binary",
					ImportPath: "github.com/WillBeebe/nectere/v2/cmd/nectere-exec",
					Deps:       []string{"github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere/v2/voicecli"},
				},
				{
					Repo: "nectere", ModuleDir: "voice", Pattern: "./cmd/nectere-voice", Profile: "binary",
					ImportPath: "github.com/WillBeebe/nectere/voice/cmd/nectere-voice",
					Deps:       []string{"github.com/WillBeebe/nectere/v2/voicecli", "github.com/WillBeebe/ada-conversation/turn"},
				},
				{
					Repo: "nectere-extensions", Pattern: "./helpers", Profile: "binary",
					ImportPath: "github.com/WillBeebe/nectere-extensions/helpers",
					Deps:       []string{"github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere/v2/fides"},
				},
				{
					Repo: "catena-labs", Pattern: "./nectere/tatrix", Profile: "binary",
					ImportPath: "github.com/WillBeebe/catena-labs/nectere/tatrix",
					Deps:       []string{"github.com/WillBeebe/ada/tatrix", "github.com/WillBeebe/catena-labs/internal/util"},
				},
			},
			Test: []packageDeps{
				{
					Repo: "nectere", ModuleDir: "integration/extcompat", Pattern: ".", Profile: "test",
					ImportPath: "github.com/WillBeebe/nectere/v2/integration/extcompat",
					Deps:       []string{"github.com/WillBeebe/nectere-extensions/helpers"},
				},
			},
		},
		RuntimeHandoffs: []runtimeHandoff{
			{ID: "h1", From: "ada", To: "eventum", Protocol: "eventum-local-executor", ProtocolVersion: "v1", DecisionOwner: "tatrix/ada", Status: "candidate"},
			{ID: "h2", From: "ada", To: "nectere", Protocol: "nectere-loopback-experiment-api", ProtocolVersion: "v1", DecisionOwner: "dual-veto", Status: "candidate"},
			{ID: "h3", From: "mater", To: "pgwire", Protocol: "pgwire-cas-store", ProtocolVersion: "v1", DecisionOwner: "host", Status: "candidate"},
			{ID: "h4", From: "nectere", To: "nectere-sdk", Protocol: "exthelper-ndjson", ProtocolVersion: "v1", DecisionOwner: "nectere", Status: "candidate"},
			{ID: "h5", From: "nectere", To: "ada-conversation", Protocol: "ada-conversation-turn", ProtocolVersion: "v1", DecisionOwner: "nectere", Status: "candidate"},
		},
	}
	inPath := filepath.Join(t.TempDir(), "pos.json")
	writeJSONFixture(t, inPath, prof)
	var out bytes.Buffer
	if err := run([]string{"candidate", "-in", inPath, "-check", "-strict"}, &out); err != nil {
		t.Fatalf("expected positive fixture to pass, got: %v", err)
	}
	var got candidateProfile
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid output json: %v", err)
	}
	if len(got.Violations) != 0 {
		t.Fatalf("expected 0 violations, got %+v", got.Violations)
	}
}

func TestCandidatePolicyForbiddenEdges(t *testing.T) {
	cases := []struct {
		name     string
		layer    string
		from     string
		to       string
		wantRule string
	}{
		// 1. runtime -> Labs
		{"runtime-to-labs module", "module", "github.com/WillBeebe/ada", "github.com/WillBeebe/catena-labs", "runtime-to-labs"},
		{"runtime-to-labs package", "package", "github.com/WillBeebe/nectere/v2/cmd/dag-ctl", "github.com/WillBeebe/catena-labs/nectere/tatrix", "runtime-to-labs"},
		{"runtime-to-labs test", "test", "github.com/WillBeebe/ada/tatrix", "github.com/WillBeebe/catena-labs/eval", "runtime-to-labs"},
		{"runtime-to-labs runtime", "runtime", "ada", "catena-labs", "runtime-to-labs"},

		// 2. SDK -> host/internal (and extension impls / nested nectere runtime)
		{"sdk-to-host module", "module", "github.com/WillBeebe/nectere/sdk", "github.com/WillBeebe/nectere/v2", "sdk-to-host-internal"},
		{"sdk-to-runtime module", "module", "github.com/WillBeebe/nectere/sdk", "github.com/WillBeebe/nectere/runtime", "sdk-to-host-internal"},
		{"sdk-to-internal package", "package", "github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere/v2/internal/activeconv", "sdk-to-host-internal"},
		{"sdk-to-internal test", "test", "github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere/v2/internal/execauth", "sdk-to-host-internal"},
		{"sdk-to-ext package", "package", "github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere-extensions/helpers", "sdk-to-host-internal"},
		{"sdk-to-host runtime", "runtime", "nectere-sdk", "nectere-host", "sdk-to-host-internal"},

		// 3. pgwire -> Mater
		{"pgwire-to-mater module", "module", "github.com/WillBeebe/pgwire", "github.com/WillBeebe/mater", "pgwire-to-mater"},
		{"pgwire-to-mater package", "package", "github.com/WillBeebe/pgwire/cas", "github.com/WillBeebe/mater/store", "pgwire-to-mater"},
		{"pgwire-to-mater test", "test", "github.com/WillBeebe/pgwire/cas", "github.com/WillBeebe/mater", "pgwire-to-mater"},
		{"pgwire-to-mater runtime", "runtime", "pgwire", "mater", "pgwire-to-mater"},

		// 4. Eventum -> Ada
		{"eventum-to-ada module", "module", "github.com/WillBeebe/eventum", "github.com/WillBeebe/ada", "eventum-to-ada"},
		{"eventum-to-ada-conv package", "package", "github.com/WillBeebe/eventum/contract", "github.com/WillBeebe/ada-conversation/turn", "eventum-to-ada"},
		{"eventum-to-ada test", "test", "github.com/WillBeebe/eventum/supervisor", "github.com/WillBeebe/ada/tatrix", "eventum-to-ada"},
		{"eventum-to-ada runtime", "runtime", "eventum", "tatrix", "eventum-to-ada"},

		// 5. production host -> extension implementations
		{"host-to-ext module", "module", "github.com/WillBeebe/nectere/v2", "github.com/WillBeebe/nectere-extensions", "prod-host-to-extension-impl"},
		{"runtime-to-ext module", "module", "github.com/WillBeebe/nectere/runtime", "github.com/WillBeebe/nectere-extensions", "prod-host-to-extension-impl"},
		{"host-to-ext package", "package", "github.com/WillBeebe/nectere/v2/cmd/nectere-exec", "github.com/WillBeebe/nectere-extensions/helpers", "prod-host-to-extension-impl"},
		{"host-to-ext test", "test", "github.com/WillBeebe/nectere/v2/internal/mcp", "github.com/WillBeebe/nectere-extensions/helpers", "prod-host-to-extension-impl"},
		{"host-to-ext runtime", "runtime", "nectere-host", "nectere-extensions", "prod-host-to-extension-impl"},

		// Invalid layer
		{"invalid layer", "bogus", "github.com/WillBeebe/pgwire", "github.com/WillBeebe/mater", "invalid-layer"},
	}

	tmp := t.TempDir()
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prof := candidateProfile{SchemaVersion: candidateProfileSchema, ProfileName: tc.name}
			switch tc.layer {
			case "module":
				prof.Modules = []moduleRecord{{
					Repo: "r", GoModPath: "r/go.mod", Module: tc.from,
					Requires: []modRequire{{Module: tc.to, Version: "v0.1.0"}},
				}}
			case "package":
				prof.Packages.Binary = []packageDeps{{Repo: "r", Pattern: ".", Profile: "binary", ImportPath: tc.from, Deps: []string{tc.to}}}
			case "test":
				prof.Packages.Test = []packageDeps{{Repo: "r", Pattern: ".", Profile: "test", ImportPath: tc.from, Deps: []string{tc.to}}}
			case "runtime":
				prof.RuntimeHandoffs = []runtimeHandoff{{ID: "h", From: tc.from, To: tc.to, Protocol: "p", ProtocolVersion: "1", DecisionOwner: "o", Status: "candidate"}}
			default:
				prof.ModuleEdges = []archEdge{{Layer: tc.layer, From: tc.from, To: tc.to}}
			}
			inPath := filepath.Join(tmp, strings.ReplaceAll(tc.name, " ", "_")+"_"+string(rune('a'+i%26))+".json")
			outPath := inPath + ".out.json"
			writeJSONFixture(t, inPath, prof)

			err := run([]string{"candidate", "-in", inPath, "-out", outPath, "-check"}, &bytes.Buffer{})
			if err == nil {
				t.Fatalf("expected failure for [%s] %s -> %s, got nil", tc.layer, tc.from, tc.to)
			}
			msg := err.Error()
			for _, want := range []string{"[" + tc.layer + "]", tc.from + " -> " + tc.to, "(" + tc.wantRule + ")"} {
				if !strings.Contains(msg, want) {
					t.Fatalf("error %q missing %q", msg, want)
				}
			}
			raw, rerr := os.ReadFile(outPath)
			if rerr != nil {
				t.Fatalf("expected out profile written even on -check failure: %v", rerr)
			}
			var got candidateProfile
			if uerr := json.Unmarshal(raw, &got); uerr != nil {
				t.Fatal(uerr)
			}
			if len(got.Violations) != 1 || got.Violations[0].RuleID != tc.wantRule || got.Violations[0].Layer != tc.layer {
				t.Fatalf("unexpected violations: %+v", got.Violations)
			}
		})
	}
}

func TestCandidateApprovedExceptionsAndStrict(t *testing.T) {
	prof := candidateProfile{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "exc",
		Modules: []moduleRecord{{
			Repo: "nectere", GoModPath: "nectere/go.mod", Module: "github.com/WillBeebe/nectere/v2",
			Requires: []modRequire{{Module: "github.com/WillBeebe/nectere-extensions", Version: "v1.3.0"}},
		}},
		ApprovedExceptions: []edgeException{{
			RuleID: "prod-host-to-extension-impl",
			Layer:  "module",
			From:   "github.com/WillBeebe/nectere/v2",
			To:     "github.com/WillBeebe/nectere-extensions",
			Owner:  "S02",
			Reason: "temporary pre-S02 bridge",
		}},
	}
	tmp := t.TempDir()
	inPath := filepath.Join(tmp, "exc.json")
	writeJSONFixture(t, inPath, prof)

	var out bytes.Buffer
	if err := run([]string{"candidate", "-in", inPath, "-check"}, &out); err != nil {
		t.Fatalf("expected approved exception to pass: %v", err)
	}
	var got candidateProfile
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.ApprovedExceptionsMatched) != 1 || len(got.Violations) != 0 {
		t.Fatalf("unexpected match/violations: matched=%+v violations=%+v", got.ApprovedExceptionsMatched, got.Violations)
	}

	// Strict mode ignores approved exceptions.
	if err := run([]string{"candidate", "-in", inPath, "-check", "-strict"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected -strict to reject approved exception")
	}

	// Different layer (package) must still fail even when module is approved.
	prof.Packages.Binary = []packageDeps{{
		Repo: "nectere", Pattern: ".", Profile: "binary",
		ImportPath: "github.com/WillBeebe/nectere/v2",
		Deps:       []string{"github.com/WillBeebe/nectere-extensions"},
	}}
	inPath2 := filepath.Join(tmp, "exc2.json")
	writeJSONFixture(t, inPath2, prof)
	err := run([]string{"candidate", "-in", inPath2, "-check"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "[package]") {
		t.Fatalf("expected package-layer violation despite module exception, got: %v", err)
	}
}

func TestCandidateProtectedOutputRefusal(t *testing.T) {
	tmp := t.TempDir()
	inPath := filepath.Join(tmp, "in.json")
	writeJSONFixture(t, inPath, candidateProfile{SchemaVersion: candidateProfileSchema})

	for _, name := range []string{"collection.json", "QUALIFICATION.md"} {
		target := filepath.Join(tmp, name)
		if err := os.WriteFile(target, []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run([]string{"candidate", "-in", inPath, "-out", target}, &bytes.Buffer{}); err == nil {
			t.Fatalf("expected refusal for %s", name)
		}
		got, _ := os.ReadFile(target)
		if string(got) != "keep" {
			t.Fatalf("protected file %s was modified", name)
		}
	}
	repo := realRepoRoot(t)
	if err := run([]string{"candidate", "-repo", repo, "-in", inPath, "-out", filepath.Join(repo, "SOURCE_MANIFEST.json")}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected refusal for repo SOURCE_MANIFEST.json")
	}
}

func TestCandidatePartialCatalogAndRealGoList(t *testing.T) {
	repos := t.TempDir()
	writeFile := func(rel, content string) {
		t.Helper()
		p := filepath.Join(repos, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Synthetic mater (Go 1.25.0) + nested mater/sub (with local replace) + excluded apps/ + test-only internal dep.
	writeFile("mater/go.mod", "module github.com/WillBeebe/mater\n\ngo 1.25.0\n")
	writeFile("mater/mater.go", "package mater\nfunc OK() bool { return true }\n")
	writeFile("mater/internal/testonly/h.go", "package testonly\nfunc Helper() int { return 1 }\n")
	writeFile("mater/mater_test.go", "package mater\nimport (\n\t\"testing\"\n\t\"github.com/WillBeebe/mater/internal/testonly\"\n)\nfunc TestOK(t *testing.T) { _ = testonly.Helper() }\n")
	writeFile("mater/sub/go.mod", "module github.com/WillBeebe/mater/sub\n\ngo 1.25.0\nrequire github.com/WillBeebe/mater v0.1.0\nreplace github.com/WillBeebe/mater => ../\n")
	writeFile("mater/apps/ignored/go.mod", "module github.com/WillBeebe/mater/apps/ignored\n\ngo 1.26.0\nrequire github.com/WillBeebe/catena-labs v0.0.0\n")
	writeFile("mater/gen_f4.go", "// Code generated by faric from Fari source 4. DO NOT EDIT.\n// Source SHA256: "+strings.Repeat("a", 64)+"\npackage mater\n")
	writeFile("mater/gen_f5.go", "// Code generated by fari5app/emitgo. DO NOT EDIT.\npackage mater\nconst f5Dig = \"x\"\n// FariSourceDigest = \""+strings.Repeat("b", 64)+"\"\n")
	writeFile("mater/not_gen_test.go", "package mater\nconst wantHdr = \"// Code generated by fari5app/emitgo. DO NOT EDIT.\"\n")
	writeFile("mater/style.css", "/* Code generated by faricss. Sources: tokens.fari, style.fari. DO NOT EDIT. */\nbody{}\n")

	// Synthetic pgwire (Go 1.26.0).
	writeFile("pgwire/go.mod", "module github.com/WillBeebe/pgwire\n\ngo 1.26.0\n")
	writeFile("pgwire/cas.go", "package pgwire\n")

	// Synthetic nectere with only extensions.lock.json (no go.mod).
	writeFile("nectere/extensions.lock.json", `{"index_sha256":"idx123","packages":[{"name":"gate-witness","version":"1.2.0","manifest_sha256":"m123","witness":true}]}`)

	spec := candidateSpec{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "partial-synth",
		Repos:         []string{"mater", "pgwire", "nectere", "catena", "eventum", "catena-labs"},
		BinaryTargets: []depTarget{{Repo: "mater", Pattern: "."}, {Repo: "eventum", Pattern: "."}},
		TestTargets:   []depTarget{{Repo: "mater", Pattern: "."}, {Repo: "eventum", Pattern: "."}},
		HelperLocks: []helperLockSpec{
			{Repo: "nectere", Path: "extensions.lock.json"},
			{Repo: "nectere", Path: "missing.lock.json"},
		},
		Evidence: []evidenceSpec{
			{ID: "present", Kind: "fixture", Repo: "pgwire", Path: "go.mod", Owner: "pgwire"},
			{ID: "missing-file", Kind: "fixture", Repo: "pgwire", Path: "nope.txt", Owner: "pgwire"},
			{ID: "missing-repo", Kind: "fixture", Repo: "catena", Path: "QUALIFICATION.md", Owner: "catena"},
		},
	}
	specPath := filepath.Join(t.TempDir(), "spec.json")
	writeJSONFixture(t, specPath, spec)

	out1 := filepath.Join(t.TempDir(), "out1.json")
	out2 := filepath.Join(t.TempDir(), "out2.json")
	if err := run([]string{"candidate", "-repos", repos, "-spec", specPath, "-out", out1, "-check"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("partial catalog check failed: %v", err)
	}
	if err := run([]string{"candidate", "-repos", repos, "-spec", specPath, "-out", out2, "-check"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	b1, _ := os.ReadFile(out1)
	b2, _ := os.ReadFile(out2)
	if !bytes.Equal(b1, b2) {
		t.Fatal("candidate profile output is not deterministic across identical runs")
	}

	var prof candidateProfile
	if err := json.Unmarshal(b1, &prof); err != nil {
		t.Fatal(err)
	}
	wantMissing := []string{"catena", "catena-labs", "eventum"}
	if !slices.Equal(prof.MissingRepos, wantMissing) {
		t.Fatalf("missing_repos=%v want %v", prof.MissingRepos, wantMissing)
	}
	if len(prof.Modules) != 3 {
		t.Fatalf("expected 3 modules (mater, mater/sub, pgwire; apps excluded), got %d: %+v", len(prof.Modules), prof.Modules)
	}
	var sawNested, sawLocalReplace bool
	for _, m := range prof.Modules {
		if m.GoModPath == "mater/sub/go.mod" {
			sawNested = m.IsNested
			sawLocalReplace = len(m.Replaces) == 1 && m.Replaces[0].Local
		}
	}
	if !sawNested || !sawLocalReplace {
		t.Fatalf("expected mater/sub nested=%v localReplace=%v", sawNested, sawLocalReplace)
	}
	if len(prof.GoMinimums["1.25.0"]) != 2 || len(prof.GoMinimums["1.26.0"]) != 1 {
		t.Fatalf("unexpected go_minimums: %+v", prof.GoMinimums)
	}
	if len(prof.Packages.Binary) != 1 || len(prof.Packages.Binary[0].Deps) != 0 {
		t.Fatalf("expected binary mater to have 0 non-stdlib deps, got %+v", prof.Packages.Binary)
	}
	if len(prof.Packages.Test) != 1 || !prof.Packages.Test[0].HasBinaryPeer || !slices.Equal(prof.Packages.Test[0].TestOnlyDeps, []string{"github.com/WillBeebe/mater/internal/testonly"}) {
		t.Fatalf("expected test-only dep on mater test profile, got %+v", prof.Packages.Test)
	}
	if len(prof.GeneratedSources) != 3 {
		t.Fatalf("expected 3 generated sources (excluding unanchored literal), got %+v", prof.GeneratedSources)
	}
	if prof.GeneratedSources[0].HeaderKind != "fari4-go" || prof.GeneratedSources[0].SourceSHA256 != strings.Repeat("a", 64) {
		t.Fatalf("unexpected fari4-go gen entry: %+v", prof.GeneratedSources[0])
	}
	if prof.GeneratedSources[1].HeaderKind != "fari5-go" || prof.GeneratedSources[1].SourceSHA256 != strings.Repeat("b", 64) {
		t.Fatalf("unexpected fari5-go gen entry: %+v", prof.GeneratedSources[1])
	}
	if prof.GeneratedSources[2].HeaderKind != "fari4-css" || prof.GeneratedSources[2].SourceRef != "tokens.fari, style.fari" {
		t.Fatalf("unexpected fari4-css gen entry: %+v", prof.GeneratedSources[2])
	}
	if len(prof.HelperLocks) != 2 || !prof.HelperLocks[0].Installed || prof.HelperLocks[0].PackageCount != 1 || prof.HelperLocks[1].Installed {
		t.Fatalf("unexpected helper_locks: %+v", prof.HelperLocks)
	}
	evStatus := map[string]string{}
	for _, e := range prof.Evidence {
		evStatus[e.ID] = e.Status
	}
	if evStatus["present"] != "present" || evStatus["missing-file"] != "missing" || evStatus["missing-repo"] != "not_installed" {
		t.Fatalf("unexpected evidence statuses: %+v", evStatus)
	}
}

func TestCandidateSpecAndHistoricalPinsUnchanged(t *testing.T) {
	repo := realRepoRoot(t)
	spec, err := loadCandidateSpec(filepath.Join(repo, "qualification", "candidate-spec.json"), repo)
	if err != nil {
		t.Fatalf("load candidate-spec.json: %v", err)
	}
	if len(spec.Repos) == 0 || len(spec.RuntimeHandoffs) == 0 || len(spec.ProtocolVersions) == 0 {
		t.Fatalf("candidate-spec.json incomplete: %+v", spec)
	}
	doc, _, err := loadCollection(repo)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Meta.NexumVersion != "v3.7.0" || len(doc.Qualification) != 7 {
		t.Fatalf("historical collection.json unexpectedly modified: nexum=%s pins=%d", doc.Meta.NexumVersion, len(doc.Qualification))
	}
}

func TestCandidateReleaseTagSelectionRootAndNested(t *testing.T) {
	dir := t.TempDir()
	for _, rel := range []string{"go.mod", "sub/go.mod"} {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		mod := "github.com/WillBeebe/example"
		if rel == "sub/go.mod" {
			mod += "/sub"
		}
		if err := os.WriteFile(p, []byte("module "+mod+"\n\ngo 1.26.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rec := repoRecord{
		Name:       "example",
		LatestTag:  "sub/v0.10.0",
		RootTag:    "v1.3.0",
		ModuleTags: []string{"sub/v0.2.0", "sub/v0.10.0", "sub/v0.10.0/extra"},
	}
	mods, err := scanRepoModules("example", dir, rec, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, m := range mods {
		got[m.GoModPath] = m.ReleaseTag
	}
	if got["example/go.mod"] != "v1.3.0" || got["example/sub/go.mod"] != "sub/v0.10.0" {
		t.Fatalf("unexpected release tags: %+v", got)
	}
}
