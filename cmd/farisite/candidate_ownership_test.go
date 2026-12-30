package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestOwnershipModuleSlashBoundaryLookalike(t *testing.T) {
	ada := "github.com/WillBeebe/ada"
	ac := "github.com/WillBeebe/ada-conversation"

	if !moduleOwnsPath(ada, ada) {
		t.Fatalf("expected %s to own itself", ada)
	}
	if !moduleOwnsPath(ada, ada+"/internal/adacli") {
		t.Fatalf("expected %s to own subpackage", ada)
	}
	if moduleOwnsPath(ada, ac) {
		t.Fatalf("lookalike %s must NOT be owned by %s", ac, ada)
	}
	if moduleOwnsPath(ada, ac+"/turn") {
		t.Fatalf("lookalike subpackage %s/turn must NOT be owned by %s", ac, ada)
	}
	if !moduleOwnsPath(ac, ac+"/turn") {
		t.Fatalf("expected %s to own %s/turn", ac, ac)
	}
}

func TestOwnershipSyntheticAndExternalTests(t *testing.T) {
	adaMod := &goListModuleMeta{
		Path: "github.com/WillBeebe/ada",
		Main: true,
		Dir:  "repos/ada",
	}
	adapterMod := &goListModuleMeta{
		Path:    "github.com/WillBeebe/ada/adapters/nectere",
		Version: "v0.1.0",
		Dir:     "repos/ada/adapters/nectere",
	}
	acMod := &goListModuleMeta{
		Path:    "github.com/WillBeebe/ada-conversation",
		Version: "v0.2.1",
		Dir:     "repos/ada-conversation",
	}

	pkgs := []goListPkgMeta{
		{
			ImportPath: "github.com/WillBeebe/ada/cmd/ada",
			Module:     adaMod,
			Imports:    []string{"github.com/WillBeebe/ada/adapters/nectere"},
		},
		{
			ImportPath: "github.com/WillBeebe/ada/adapters/nectere",
			Module:     adapterMod,
			Imports:    []string{"github.com/WillBeebe/ada-conversation/turn"},
		},
		{
			ImportPath: "github.com/WillBeebe/ada-conversation/turn",
			Module:     acMod,
		},
		// External test variant.
		{
			ImportPath: "github.com/WillBeebe/ada/cmd/ada_test [github.com/WillBeebe/ada/cmd/ada.test]",
			ForTest:    "github.com/WillBeebe/ada/cmd/ada",
			Imports:    []string{"testing", "github.com/WillBeebe/ada-conversation/turn"},
		},
		// Synthetic *.test main binary with nil Module.
		{
			ImportPath: "github.com/WillBeebe/ada/cmd/ada.test",
			Name:       "main",
			Module:     nil,
			Imports:    []string{"github.com/WillBeebe/ada/cmd/ada"},
		},
	}

	roots := map[string]bool{"github.com/WillBeebe/ada/cmd/ada": true}
	res := resolveOwnershipFromGoList(pkgs, roots, convertModuleMeta(adaMod, "repos", "repos/ada", ""), ownershipScanOptions{
		ReposDir:     "repos",
		ModDir:       "repos/ada",
		IncludeTests: true,
	}, "")

	if len(res.Violations) != 0 {
		t.Fatalf("expected 0 violations, got %+v", res.Violations)
	}
	for _, e := range res.DirectEdges {
		if isStdlibPkg(e.To) {
			t.Fatalf("unexpected stdlib edge in DirectEdges: %+v", e)
		}
	}
	if res.AuditedRootModule != "github.com/WillBeebe/ada" {
		t.Fatalf("unexpected audited root: %q", res.AuditedRootModule)
	}
	// Synthetic *.test should be attributed to ada.
	synOwner, ok := res.Owners["github.com/WillBeebe/ada/cmd/ada.test"]
	if !ok || synOwner.Path != "github.com/WillBeebe/ada" || synOwner.AttributedFrom != "github.com/WillBeebe/ada/cmd/ada" {
		t.Fatalf("synthetic test owner mismatch: ok=%v owner=%+v", ok, synOwner)
	}
	// Distinguish package owner (adapter) from audited root (ada).
	var foundAdapter bool
	for _, pr := range res.Packages {
		if pr.ImportPath == "github.com/WillBeebe/ada/adapters/nectere" {
			foundAdapter = true
			if pr.OwnerModule != "github.com/WillBeebe/ada/adapters/nectere" {
				t.Fatalf("expected adapter owner module, got %q", pr.OwnerModule)
			}
			if pr.AuditedRootModule != "github.com/WillBeebe/ada" {
				t.Fatalf("expected audited root ada, got %q", pr.AuditedRootModule)
			}
		}
	}
	if !foundAdapter {
		t.Fatalf("adapter package record missing")
	}
}

func TestOwnershipFailClosedViolations(t *testing.T) {
	t.Run("unexpanded_required_pattern", func(t *testing.T) {
		res := resolveOwnershipFromGoList(nil, map[string]bool{}, moduleOwner{Path: "example.com/root"}, ownershipScanOptions{
			Pattern:  "./does-not-exist/...",
			Required: true,
		}, "")
		if !hasViolationKind(res.Violations, "unexpanded_pattern") {
			t.Fatalf("expected unexpanded_pattern violation, got %+v", res.Violations)
		}
	})

	t.Run("unknown_nil_owner", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{ImportPath: "example.com/orphan/pkg", Module: nil, Standard: false},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{"example.com/orphan/pkg": true}, moduleOwner{Path: "example.com/root"}, ownershipScanOptions{}, "")
		if !hasViolationKind(res.Violations, "unknown_owner") {
			t.Fatalf("expected unknown_owner violation, got %+v", res.Violations)
		}
	})

	t.Run("ambiguous_owner_multiple_modules", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath: "github.com/WillBeebe/ada/conversation",
				Module:     &goListModuleMeta{Path: "github.com/WillBeebe/ada", Version: "v0.4.4"},
			},
			{
				ImportPath: "github.com/WillBeebe/ada/conversation [example.com/root.test]",
				Module:     &goListModuleMeta{Path: "github.com/WillBeebe/ada/conversation", Version: "v0.1.0"},
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{}, moduleOwner{Path: "example.com/root"}, ownershipScanOptions{}, "")
		if !hasViolationKind(res.Violations, "ambiguous_owner") {
			t.Fatalf("expected ambiguous_owner violation, got %+v", res.Violations)
		}
	})

	t.Run("loader_error_and_ambiguous_import", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath: "example.com/root",
				Error:      &goListErrMeta{Err: "ambiguous import: found package in multiple modules"},
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{"example.com/root": true}, moduleOwner{Path: "example.com/root"}, ownershipScanOptions{}, "")
		if !hasViolationKind(res.Violations, "loader_error") || !hasViolationKind(res.Violations, "ambiguous_owner") {
			t.Fatalf("expected loader_error and ambiguous_owner, got %+v", res.Violations)
		}
	})

	t.Run("module_replace_fail_closed", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath: "example.com/dep",
				Module: &goListModuleMeta{
					Path:    "example.com/dep",
					Version: "v0.1.0",
					Replace: &goListModuleMeta{Path: "../dep"},
				},
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{"example.com/dep": true}, moduleOwner{Path: "example.com/root"}, ownershipScanOptions{
			FailOnReplace: true,
		}, "")
		if !hasViolationKind(res.Violations, "module_replace") {
			t.Fatalf("expected module_replace violation, got %+v", res.Violations)
		}
		if !res.Owners["example.com/dep"].ReplaceLocal {
			t.Fatalf("expected ReplaceLocal=true")
		}
	})

	t.Run("slash_boundary_mismatch", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath: "github.com/WillBeebe/ada-conversation/turn",
				Module:     &goListModuleMeta{Path: "github.com/WillBeebe/ada", Version: "v0.4.4"},
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{}, moduleOwner{Path: "github.com/WillBeebe/ada"}, ownershipScanOptions{}, "")
		if !hasViolationKind(res.Violations, "unknown_owner") {
			t.Fatalf("expected unknown_owner for slash-boundary mismatch, got %+v", res.Violations)
		}
	})
}

func TestOwnershipShortestWitnessAndSortedDirectEdges(t *testing.T) {
	adj := map[string][]string{
		"a": {"b", "c"},
		"b": {"d"},
		"c": {"x"},
		"d": {"x"},
	}
	w := findShortestWitness(adj, "a", "x")
	want := []string{"a", "c", "x"}
	if !slices.Equal(w, want) {
		t.Fatalf("expected shortest witness %v, got %v", want, w)
	}

	// Deterministic lexicographical tie-breaking when two paths have equal length.
	adjTie := map[string][]string{
		"a": {"b", "c"},
		"b": {"x"},
		"c": {"x"},
	}
	wt := findShortestWitness(adjTie, "a", "x")
	wantTie := []string{"a", "b", "x"}
	if !slices.Equal(wt, wantTie) {
		t.Fatalf("expected tie-broken witness %v, got %v", wantTie, wt)
	}

	// Unreachable returns nil.
	if wu := findShortestWitness(adj, "x", "a"); wu != nil {
		t.Fatalf("expected nil for unreachable target, got %v", wu)
	}

	// Verify evaluateCandidateProfile attaches witness on transitive violation.
	prof := &candidateProfile{
		SchemaVersion: candidateProfileSchema,
		Packages: packageView{
			Binary: []packageDeps{
				{
					Repo:              "mater",
					Pattern:           ".",
					Profile:           "binary",
					ImportPath:        "github.com/WillBeebe/mater/kernel",
					AuditedRootModule: "github.com/WillBeebe/mater",
					OwnerModule:       "github.com/WillBeebe/mater",
					DirectEdges: []directEdge{
						{From: "github.com/WillBeebe/mater/kernel", To: "github.com/WillBeebe/mater/mid", Kind: "prod"},
					},
					Deps: []string{"github.com/WillBeebe/mater/mid", "github.com/WillBeebe/nexum/v3"},
				},
				{
					Repo:        "mater",
					Pattern:     "./mid",
					Profile:     "binary",
					ImportPath:  "github.com/WillBeebe/mater/mid",
					OwnerModule: "github.com/WillBeebe/mater",
					DirectEdges: []directEdge{
						{From: "github.com/WillBeebe/mater/mid", To: "github.com/WillBeebe/nexum/v3", ToModule: "github.com/WillBeebe/nexum/v3", Kind: "prod"},
					},
					Deps: []string{"github.com/WillBeebe/nexum/v3"},
				},
			},
		},
	}
	if err := evaluateCandidateProfile(prof, false); err != nil {
		t.Fatalf("evaluateCandidateProfile: %v", err)
	}
	var found bool
	for _, v := range prof.Violations {
		if v.From == "github.com/WillBeebe/mater/kernel" && v.To == "github.com/WillBeebe/nexum/v3" {
			found = true
			wantW := []string{
				"github.com/WillBeebe/mater/kernel",
				"github.com/WillBeebe/mater/mid",
				"github.com/WillBeebe/nexum/v3",
			}
			if !slices.Equal(v.Witness, wantW) {
				t.Fatalf("expected witness %v, got %v", wantW, v.Witness)
			}
			if v.AuditedRootModule != "github.com/WillBeebe/mater" {
				t.Fatalf("expected audited root mater, got %q", v.AuditedRootModule)
			}
		}
	}
	if !found {
		t.Fatalf("expected mater->nexum violation, got %+v", prof.Violations)
	}
}

func TestOwnershipRealGoListNestedModuleAndBuildTargets(t *testing.T) {
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Root module + nested module + lookalike sibling module.
	write("ada/go.mod", "module example.com/ada\n\ngo 1.24.0\n")
	write("ada/ada.go", "package ada\n\nfunc Name() string { return \"ada\" }\n")
	write("ada/ada_windows.go", "//go:build windows\n\npackage ada\n\nimport _ \"example.com/ada/winhelper\"\n")
	write("ada/winhelper/win.go", "package winhelper\n\nfunc Win() bool { return true }\n")
	write("ada/testhelper/th.go", "package testhelper\n\nfunc Help() bool { return true }\n")
	write("ada/ada_ext_test.go", "package ada_test\n\nimport (\n\t\"testing\"\n\t\"example.com/ada/testhelper\"\n)\n\nfunc TestExt(t *testing.T) { _ = testhelper.Help() }\n")

	// Nested module.
	write("ada/conversation/go.mod", "module example.com/ada/conversation\n\ngo 1.24.0\n")
	write("ada/conversation/conv.go", "package conversation\n\nfunc Speak() string { return \"hi\" }\n")

	// Lookalike sibling module.
	write("ada-conversation/go.mod", "module example.com/ada-conversation\n\ngo 1.24.0\n")
	write("ada-conversation/engine.go", "package engine\n\nfunc Run() bool { return true }\n")

	adaDir := filepath.Join(root, "ada")
	nestedDir := filepath.Join(root, "ada", "conversation")
	acDir := filepath.Join(root, "ada-conversation")

	// 1. Nested module scan resolves to nested module path, not parent.
	nestedRes, err := scanModuleOwnership(ownershipScanOptions{
		ModDir:    nestedDir,
		ReposDir:  root,
		GoWork:    "off",
		GoProxy:   "off",
		Pattern:   ".",
		Required:  true,
		Repo:      "ada",
		ModuleDir: "conversation",
	})
	if err != nil {
		t.Fatalf("nested scan failed: %v", err)
	}
	if nestedRes.AuditedRootModule != "example.com/ada/conversation" {
		t.Fatalf("expected nested audited root, got %q", nestedRes.AuditedRootModule)
	}
	if nestedRes.Owners["example.com/ada/conversation"].Dir != "ada/conversation" {
		t.Fatalf("expected sanitized dir ada/conversation, got %q", nestedRes.Owners["example.com/ada/conversation"].Dir)
	}

	// 2. Lookalike module scan resolves to ada-conversation, not ada.
	acRes, err := scanModuleOwnership(ownershipScanOptions{
		ModDir:   acDir,
		ReposDir: root,
		GoWork:   "off",
		GoProxy:  "off",
		Pattern:  ".",
		Required: true,
		Repo:     "ada-conversation",
	})
	if err != nil {
		t.Fatalf("lookalike scan failed: %v", err)
	}
	if acRes.AuditedRootModule != "example.com/ada-conversation" {
		t.Fatalf("expected ada-conversation root, got %q", acRes.AuditedRootModule)
	}

	// 3. Build-target inventory separates linux/amd64 vs windows/amd64 and prod vs test.
	inv := inventoryBuildTargets(ownershipScanOptions{
		ModDir:   adaDir,
		ReposDir: root,
		GoWork:   "off",
		GoProxy:  "off",
		Pattern:  ".",
		Required: true,
		Repo:     "ada",
	}, []buildTargetSpec{
		{GOOS: "linux", GOARCH: "amd64"},
		{GOOS: "windows", GOARCH: "amd64"},
	})
	if len(inv) != 2 {
		t.Fatalf("expected 2 target inventories, got %d", len(inv))
	}
	linuxInv, winInv := inv[0], inv[1]
	if len(linuxInv.Errors) != 0 || len(winInv.Errors) != 0 {
		t.Fatalf("unexpected inventory errors: linux=%v win=%v", linuxInv.Errors, winInv.Errors)
	}
	if _, hasWin := linuxInv.Prod.Owners["example.com/ada/winhelper"]; hasWin {
		t.Fatalf("linux prod should not import winhelper")
	}
	if _, hasWin := winInv.Prod.Owners["example.com/ada/winhelper"]; !hasWin {
		t.Fatalf("windows prod should import winhelper")
	}
	if _, hasTestHelper := linuxInv.Prod.Owners["example.com/ada/testhelper"]; hasTestHelper {
		t.Fatalf("linux prod should not import testhelper")
	}
	if _, hasTestHelper := linuxInv.Test.Owners["example.com/ada/testhelper"]; !hasTestHelper {
		t.Fatalf("linux test should import testhelper via external test")
	}

	// 4. Non-expanded required pattern fails closed.
	_, err = scanModuleOwnership(ownershipScanOptions{
		ModDir:   adaDir,
		ReposDir: root,
		GoWork:   "off",
		GoProxy:  "off",
		Pattern:  "./nonexistent/...",
		Required: true,
	})
	if err == nil {
		t.Fatalf("expected error for non-expanded required pattern")
	}

	// 5. Module with replace fails closed when FailOnReplace=true.
	write("withrep/go.mod", "module example.com/withrep\n\ngo 1.24.0\n\nrequire example.com/ada v0.0.0\n\nreplace example.com/ada => ../ada\n")
	write("withrep/main.go", "package withrep\n\nimport _ \"example.com/ada\"\n")
	repRes, repErr := scanModuleOwnership(ownershipScanOptions{
		ModDir:        filepath.Join(root, "withrep"),
		ReposDir:      root,
		GoWork:        "off",
		GoProxy:       "off",
		Pattern:       ".",
		Required:      true,
		FailOnReplace: true,
	})
	if repErr == nil || !hasViolationKind(repRes.Violations, "module_replace") {
		t.Fatalf("expected module_replace failure, err=%v violations=%+v", repErr, repRes.Violations)
	}
}

func TestOwnershipHistoricalProfileSchemaReadable(t *testing.T) {
	legacyCandidate := `{"schema_version":"catena.candidate-profile/1","profile_name":"legacy","packages":{"binary":[{"repo":"mater","pattern":".","profile":"binary","import_path":"github.com/WillBeebe/mater"}]}}`
	var cp candidateProfile
	if err := json.Unmarshal([]byte(legacyCandidate), &cp); err != nil {
		t.Fatalf("unmarshal legacy candidate profile: %v", err)
	}
	if err := evaluateCandidateProfile(&cp, false); err != nil {
		t.Fatalf("evaluate legacy candidate profile: %v", err)
	}

	legacyKernel := `{"schema_version":"catena.kernel-qualification-profile/1","packages":{"prod":[{"repo":"mater","layer":"pure_prod","pattern":".","import_path":"github.com/WillBeebe/mater"}]}}`
	var kp kernelQualificationProfile
	if err := json.Unmarshal([]byte(legacyKernel), &kp); err != nil {
		t.Fatalf("unmarshal legacy kernel profile: %v", err)
	}
	if len(kp.Packages.Prod) != 1 || kp.Packages.Prod[0].OwnerModule != "" {
		t.Fatalf("unexpected legacy kernel profile decode: %+v", kp.Packages.Prod)
	}
}

func TestOwnershipSanitizeOwnerDirNoHostPaths(t *testing.T) {
	got := sanitizeOwnerDir("/workspace/repos/ada/conversation", "/workspace/repos", "/workspace/repos/ada", "/cache/pkg/mod")
	if got != "ada/conversation" {
		t.Fatalf("expected ada/conversation, got %q", got)
	}
	gotCache := sanitizeOwnerDir("/cache/pkg/mod/example.com/foo@v1.0.0", "/workspace/repos", "/workspace/repos/ada", "/cache/pkg/mod")
	if !strings.HasPrefix(gotCache, "modcache/") {
		t.Fatalf("expected modcache/ prefix, got %q", gotCache)
	}
	gotExt := sanitizeOwnerDir("/some/other/host/path/lib", "/workspace/repos", "/workspace/repos/ada", "/cache/pkg/mod")
	if gotExt != "<external>" {
		t.Fatalf("expected <external> for path outside repos/mod/modcache, got %q", gotExt)
	}
}

func TestOwnershipEndToEndFailClosedCandidateAndComplete(t *testing.T) {
	isolateBaselineGitEnv(t)

	// 1. `candidate -check -strict` fails closed on a real local replace fixture and sanitizes sibling owner_dir.
	t.Run("candidate_replace_and_sanitized_owner_dir", func(t *testing.T) {
		repos := t.TempDir()
		writeBaselineRepoFile(t, repos, "dep/go.mod", "module github.com/WillBeebe/dep\n\ngo 1.26.0\n")
		writeBaselineRepoFile(t, repos, "dep/dep.go", "package dep\nfunc Val() int { return 1 }\n")
		writeBaselineRepoFile(t, repos, "app/go.mod", "module github.com/WillBeebe/app\n\ngo 1.26.0\n\nrequire github.com/WillBeebe/dep v0.1.0\n\nreplace github.com/WillBeebe/dep => ../dep\n")
		writeBaselineRepoFile(t, repos, "app/app.go", "package app\nimport \"github.com/WillBeebe/dep\"\nfunc Run() int { return dep.Val() }\n")

		spec := candidateSpec{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "c01-e2e-replace",
			Repos:         []string{"app", "dep"},
			BinaryTargets: []depTarget{{Repo: "app", Pattern: "."}},
		}
		prof, err := runCandidateBaselineFixture(t, repos, spec, "-check", "-strict")
		if err == nil {
			t.Fatal("expected candidate -check -strict to fail closed on local replace")
		}
		if !strings.Contains(err.Error(), "module-replace") {
			t.Fatalf("expected module-replace error, got: %v", err)
		}
		if len(prof.Packages.Binary) != 1 {
			t.Fatalf("expected 1 binary package, got %+v", prof.Packages.Binary)
		}
		for _, p := range prof.Packages.Binary {
			if filepath.IsAbs(p.OwnerDir) || strings.HasPrefix(p.OwnerDir, "/") {
				t.Fatalf("absolute host path leaked in owner_dir: %q", p.OwnerDir)
			}
		}
		if prof.Packages.Binary[0].OwnerDir != "app" {
			t.Fatalf("expected sanitized owner_dir=app, got %q", prof.Packages.Binary[0].OwnerDir)
		}
		// Verify `runGoListDeps` sanitizes sibling replaced module dir to "dep" (not absolute path).
		entries, rerr := runGoListDeps(depTarget{Repo: "app", Pattern: "."}, filepath.Join(repos, "app"), repos, "off", false)
		if rerr != nil {
			t.Fatalf("unexpected runGoListDeps error on replace (should surface via OwnershipViolations): %v", rerr)
		}
		if len(entries) != 1 || !hasViolationKind(entries[0].OwnershipViolations, "module_replace") {
			t.Fatalf("expected module_replace on packageDeps.OwnershipViolations, got %+v", entries)
		}
	})

	// 2. `candidate -in -check -strict` fails closed on unknown_owner violation.
	t.Run("candidate_unknown_owner_nonzero", func(t *testing.T) {
		prof := candidateProfile{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "c01-e2e-unknown-owner",
			Packages: packageView{
				Binary: []packageDeps{
					{
						Repo:              "app",
						Pattern:           ".",
						Profile:           "binary",
						ImportPath:        "example.com/app",
						AuditedRootModule: "example.com/app",
						OwnershipViolations: []ownershipViolation{
							{Kind: "unknown_owner", Package: "example.com/orphan", Detail: "non-standard package has no resolved Go module owner"},
						},
					},
				},
			},
		}
		inPath := filepath.Join(t.TempDir(), "prof.json")
		writeJSONFixture(t, inPath, prof)
		err := run([]string{"candidate", "-in", inPath, "-check", "-strict"}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "unknown-owner") {
			t.Fatalf("expected unknown-owner failure, got: %v", err)
		}
	})

	// 3. `candidate -check` fails closed on real non-expanded required pattern.
	t.Run("candidate_unexpanded_pattern_nonzero", func(t *testing.T) {
		repos := t.TempDir()
		writeBaselineRepoFile(t, repos, "app/go.mod", "module github.com/WillBeebe/app\n\ngo 1.26.0\n")
		writeBaselineRepoFile(t, repos, "app/app.go", "package app\n")
		spec := candidateSpec{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "c01-e2e-unexpanded",
			Repos:         []string{"app"},
			BinaryTargets: []depTarget{{Repo: "app", Pattern: "./does-not-exist/..."}},
		}
		_, err := runCandidateBaselineFixture(t, repos, spec, "-check", "-strict")
		if err == nil {
			t.Fatal("expected candidate -check -strict to fail closed on non-expanded pattern")
		}
	})

	// 4. `candidate -complete -check` fails closed on a real local replace fixture (with no host-path leak).
	t.Run("complete_replace_and_sanitized_owner_dir", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		writeTextC01(t, filepath.Join(reposDir, "localdep/go.mod"), "module github.com/WillBeebe/localdep\n\ngo 1.26.0\n")
		writeTextC01(t, filepath.Join(reposDir, "localdep/d.go"), "package localdep\nfunc X() int { return 1 }\n")
		writeTextC01(t, filepath.Join(reposDir, "mater/go.mod"), "module github.com/WillBeebe/mater\n\ngo 1.26.0\n\nrequire github.com/WillBeebe/localdep v0.1.0\n\nreplace github.com/WillBeebe/localdep => ../localdep\n")
		writeTextC01(t, filepath.Join(reposDir, "mater/mater.go"), "package mater\nimport \"github.com/WillBeebe/localdep\"\nfunc OK() bool { return localdep.X() == 1 }\n")
		runGitC01(t, filepath.Join(reposDir, "mater"), "add", "-A")
		runGitC01(t, filepath.Join(reposDir, "mater"), "commit", "-m", "add local replace")

		outPath := filepath.Join(t.TempDir(), "complete.json")
		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-goproxy", "off", "-gowork", "off", "-faric", filepath.Join(t.TempDir(), "no-faric"), "-now", "2026-12-27T12:00:00Z", "-out", outPath, "-check"}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "local-replace-in-release") {
			t.Fatalf("expected local-replace-in-release failure, got: %v", err)
		}
		raw, rerr := os.ReadFile(outPath)
		if rerr != nil {
			t.Fatal(rerr)
		}
		var kp kernelQualificationProfile
		if derr := json.Unmarshal(raw, &kp); derr != nil {
			t.Fatal(derr)
		}
		for _, p := range append(append([]kernelPackageDeps{}, kp.Packages.Prod...), kp.Packages.Test...) {
			if filepath.IsAbs(p.OwnerDir) || strings.HasPrefix(p.OwnerDir, "/") {
				t.Fatalf("absolute host path leaked in kernel owner_dir: %q", p.OwnerDir)
			}
		}
	})

	// 5. `candidate -complete -in -check` fails closed on unknown_owner violation.
	t.Run("complete_unknown_owner_nonzero", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		profPath := filepath.Join(t.TempDir(), "clean.json")
		if err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-goproxy", "off", "-gowork", "off", "-faric", filepath.Join(t.TempDir(), "no-faric"), "-now", "2026-12-27T12:00:00Z", "-out", profPath}, &bytes.Buffer{}); err != nil {
			t.Fatalf("build clean complete profile: %v", err)
		}
		raw, err := os.ReadFile(profPath)
		if err != nil {
			t.Fatal(err)
		}
		var kp kernelQualificationProfile
		if err := json.Unmarshal(raw, &kp); err != nil {
			t.Fatal(err)
		}
		if len(kp.Packages.Prod) == 0 {
			t.Fatal("expected at least 1 prod package in clean profile")
		}
		kp.Packages.Prod[0].OwnershipViolations = append(kp.Packages.Prod[0].OwnershipViolations, ownershipViolation{
			Kind:    "unknown_owner",
			Package: "example.com/orphan",
			Detail:  "non-standard package has no resolved Go module owner",
		})
		kp.ComputedStructuralSHA = ""
		kp.Promotion = nil
		kp.StructuralSHA256, err = computeKernelProfileDigest(&kp)
		if err != nil {
			t.Fatal(err)
		}
		mutPath := filepath.Join(t.TempDir(), "unknown_owner.json")
		writeJSONFixture(t, mutPath, kp)
		err = run([]string{"candidate", "-complete", "-in", mutPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "unknown_owner") {
			t.Fatalf("expected unknown_owner blocker from candidate -complete, got: %v", err)
		}
	})

	// 6. `runGoListTargetDetails` fails closed on required zero-package expansion.
	t.Run("complete_run_go_list_required_unexpanded", func(t *testing.T) {
		repos := t.TempDir()
		writeBaselineRepoFile(t, repos, "app/go.mod", "module github.com/WillBeebe/app\n\ngo 1.26.0\n")
		writeBaselineRepoFile(t, repos, "app/app.go", "package app\n")
		_, _, err := runGoListTargetDetails(
			kernelTargetSpec{Repo: "app", Layer: "pure_prod", Pattern: "./missing/..."},
			filepath.Join(repos, "app"), repos, "off", "off", false, true,
		)
		if err == nil {
			t.Fatal("expected runGoListTargetDetails to fail closed when required pattern expands to zero packages")
		}
	})
}

func TestOwnershipRealGoListTransitiveWitnessAndProdTestIsolation(t *testing.T) {
	isolateBaselineGitEnv(t)
	repos := t.TempDir()
	const mod = "github.com/WillBeebe/mater"

	// Single module (no replace directives): kernel imports mid1 -> mid2 -> checkpoint (shortest: 3 hops),
	// plus a longer prod chain z1 -> z2 -> z3 -> checkpoint (4 hops).
	// mid1/mid2/z1/z2/z3/checkpoint are NOT listed as scanned targets.
	writeBaselineRepoFile(t, repos, "mater/go.mod", "module "+mod+"\n\ngo 1.26.0\n")
	writeBaselineRepoFile(t, repos, "mater/checkpoint/cp.go", "package checkpoint\nfunc Save() {}\n")
	writeBaselineRepoFile(t, repos, "mater/contracttest/ct.go", "package contracttest\nfunc Check() {}\n")
	writeBaselineRepoFile(t, repos, "mater/mid2/m2.go", "package mid2\nimport _ \""+mod+"/checkpoint\"\nfunc F() {}\n")
	writeBaselineRepoFile(t, repos, "mater/mid1/m1.go", "package mid1\nimport \""+mod+"/mid2\"\nfunc F() { mid2.F() }\n")
	writeBaselineRepoFile(t, repos, "mater/z3/z3.go", "package z3\nimport _ \""+mod+"/checkpoint\"\n")
	writeBaselineRepoFile(t, repos, "mater/z2/z2.go", "package z2\nimport _ \""+mod+"/z3\"\n")
	writeBaselineRepoFile(t, repos, "mater/z1/z1.go", "package z1\nimport _ \""+mod+"/z2\"\n")
	writeBaselineRepoFile(t, repos, "mater/other/other.go", "package other\nfunc O() {}\n")
	writeBaselineRepoFile(t, repos, "mater/other/other_test.go", "package other_test\nimport (\n\t\"testing\"\n\t_ \""+mod+"/contracttest\"\n)\nfunc TestO(t *testing.T) {}\n")
	writeBaselineRepoFile(t, repos, "mater/midct/mc.go", "package midct\nimport _ \""+mod+"/contracttest\"\n")
	writeBaselineRepoFile(t, repos, "mater/kernel/k.go", "package kernel\nimport (\n\t\""+mod+"/mid1\"\n\t_ \""+mod+"/z1\"\n)\nfunc Run() { mid1.F() }\n")
	// External test adds a 1-hop shortcut kernel -> checkpoint AND imports other (whose own test imports contracttest)
	// plus kernel's real 2-hop test path kernel -> midct -> contracttest.
	writeBaselineRepoFile(t, repos, "mater/kernel/k_test.go", "package kernel_test\nimport (\n\t\"testing\"\n\t_ \""+mod+"/checkpoint\"\n\t_ \""+mod+"/midct\"\n\t_ \""+mod+"/other\"\n)\nfunc TestK(t *testing.T) {}\n")
	// Non-root dependency has a test-only import that must NOT pollute kernel's prod or test graph.
	writeBaselineRepoFile(t, repos, "mater/mid1/m1_test.go", "package mid1_test\nimport (\n\t\"testing\"\n\t_ \""+mod+"/contracttest\"\n)\nfunc TestM1(t *testing.T) {}\n")

	wantProdWitness := []string{
		mod + "/kernel",
		mod + "/mid1",
		mod + "/mid2",
		mod + "/checkpoint",
	}

	// 1. `candidate` end-to-end (including JSON save + `-in` reload).
	spec := candidateSpec{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "c01-transitive-witness",
		Repos:         []string{"mater"},
		BinaryTargets: []depTarget{{Repo: "mater", Pattern: "./kernel"}},
		TestTargets:   []depTarget{{Repo: "mater", Pattern: "./kernel"}, {Repo: "mater", Pattern: "./other"}},
	}
	specPath := filepath.Join(t.TempDir(), "spec.json")
	outPath := filepath.Join(t.TempDir(), "prof.json")
	writeJSONFixture(t, specPath, spec)
	err := run([]string{"candidate", "-repos", repos, "-spec", specPath, "-out", outPath, "-check", "-strict"}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "mater-pure-to-checkpoint") {
		t.Fatalf("expected mater-pure-to-checkpoint failure, got: %v", err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var prof candidateProfile
	if err := json.Unmarshal(raw, &prof); err != nil {
		t.Fatal(err)
	}
	for _, e := range prof.Packages.ProdEdges {
		if e.Kind != "prod" {
			t.Fatalf("non-prod edge leaked into ProdEdges: %+v", e)
		}
		if e.From == mod+"/kernel" && e.To == mod+"/checkpoint" {
			t.Fatalf("test-only shortcut kernel->checkpoint leaked into ProdEdges")
		}
	}
	var sawProdV bool
	for _, v := range prof.Violations {
		if v.Layer == "package" && v.From == mod+"/kernel" && v.To == mod+"/checkpoint" {
			sawProdV = true
			if !slices.Equal(v.Witness, wantProdWitness) {
				t.Fatalf("prod witness = %v, want %v (must preserve transitive hops and exclude test shortcut)", v.Witness, wantProdWitness)
			}
		}
	}
	if !sawProdV {
		t.Fatalf("missing package violation kernel->checkpoint in %+v", prof.Violations)
	}
	// Reload via `-in` and re-evaluate to verify persisted `prod_edges` keep the witness.
	var reloaded candidateProfile
	if err := json.Unmarshal(raw, &reloaded); err != nil {
		t.Fatal(err)
	}
	if err := evaluateCandidateProfile(&reloaded, true); err != nil {
		t.Fatal(err)
	}
	var sawReloadV bool
	for _, v := range reloaded.Violations {
		if v.Layer == "package" && v.From == mod+"/kernel" && v.To == mod+"/checkpoint" {
			sawReloadV = true
			if !slices.Equal(v.Witness, wantProdWitness) {
				t.Fatalf("reloaded prod witness = %v, want %v", v.Witness, wantProdWitness)
			}
		}
	}
	if !sawReloadV {
		t.Fatal("missing reloaded package violation")
	}

	// 2. Verify test-layer witness isolation: `other`'s test-only import of contracttest
	// and `mid1`'s uncompiled test import must NOT be used when finding kernel's test witness.
	wb := newWitnessGraphBuilder()
	for _, e := range prof.Packages.ProdEdges {
		wb.addProdEdge(e)
	}
	for _, e := range prof.Packages.TestEdges {
		wb.addTestEdge(e)
	}
	wg := wb.build()
	if got := wg.witnessFor("package", mod+"/kernel", mod+"/checkpoint"); !slices.Equal(got, wantProdWitness) {
		t.Fatalf("package witness = %v, want %v", got, wantProdWitness)
	}
	if got := wg.witnessFor("test", mod+"/kernel", mod+"/checkpoint"); !slices.Equal(got, []string{mod + "/kernel", mod + "/checkpoint"}) {
		t.Fatalf("test witness = %v, want 1-hop test shortcut", got)
	}
	if got := wg.witnessFor("test", mod+"/kernel", mod+"/contracttest"); !slices.Equal(got, []string{mod + "/kernel", mod + "/midct", mod + "/contracttest"}) {
		t.Fatalf("test witness leaked through sibling/dep test file: got %v, want [kernel midct contracttest]", got)
	}

	// 3. `candidate -complete` (`runGoListTargetDetailsWithEdges` + `evaluateKernelProfile`).
	expanded, prodPkgs, prodEdges, err := runGoListTargetDetailsWithEdges(
		kernelTargetSpec{Repo: "mater", Layer: "pure_prod", Pattern: "./kernel"},
		filepath.Join(repos, "mater"), repos, "off", "off", false, true,
	)
	if err != nil || len(expanded) != 1 || len(prodPkgs) != 1 {
		t.Fatalf("runGoListTargetDetailsWithEdges prod: expanded=%v pkgs=%d err=%v", expanded, len(prodPkgs), err)
	}
	_, testPkgs, testEdges, err := runGoListTargetDetailsWithEdges(
		kernelTargetSpec{Repo: "mater", Layer: "test", Pattern: "./kernel"},
		filepath.Join(repos, "mater"), repos, "off", "off", true, true,
	)
	if err != nil || len(testPkgs) != 1 {
		t.Fatalf("runGoListTargetDetailsWithEdges test: pkgs=%d err=%v", len(testPkgs), err)
	}
	kp := &kernelQualificationProfile{
		SchemaVersion: kernelProfileSchema,
		Packages: kernelPackageView{
			Prod:      prodPkgs,
			Test:      testPkgs,
			ProdEdges: dedupeSortedDirectEdges(prodEdges),
			TestEdges: dedupeSortedDirectEdges(testEdges),
		},
	}
	exp := &kernelExpectation{SchemaVersion: kernelExpectationSchema}
	verdict, err := evaluateKernelProfile(kp, exp, "", time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC), false, false, nil, "")
	if err != nil {
		t.Fatalf("evaluateKernelProfile: %v", err)
	}
	var sawKernelV bool
	for _, v := range verdict.Violations {
		if v.Layer == "package" && v.From == mod+"/kernel" && v.To == mod+"/checkpoint" {
			sawKernelV = true
			if !slices.Equal(v.Witness, wantProdWitness) {
				t.Fatalf("kernel prod witness = %v, want %v", v.Witness, wantProdWitness)
			}
		}
	}
	if !sawKernelV {
		t.Fatalf("missing kernel package violation kernel->checkpoint in %+v", verdict.Violations)
	}
}

func TestOwnershipResolveEdgeCases(t *testing.T) {
	adaMod := &goListModuleMeta{Path: "github.com/WillBeebe/ada", Version: "v0.4.4"}
	depMod := &goListModuleMeta{Path: "github.com/WillBeebe/dep", Version: "v0.1.0"}

	t.Run("non_test_pkg_ending_in_underscore_test_fails_slash_boundary", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath: "github.com/WillBeebe/ada-conversation/foo_test",
				ForTest:    "",
				Module:     adaMod,
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{}, "")
		if !hasViolationKind(res.Violations, "unknown_owner") {
			t.Fatalf("expected unknown_owner for non-test package ending in _test outside module boundary, got %+v", res.Violations)
		}
	})

	t.Run("external_test_variant_outside_module_boundary_fails", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath: "github.com/WillBeebe/ada-conversation/foo_test [github.com/WillBeebe/ada-conversation/foo.test]",
				ForTest:    "github.com/WillBeebe/ada-conversation/foo",
				Module:     adaMod,
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{IncludeTests: true}, "")
		if !hasViolationKind(res.Violations, "unknown_owner") {
			t.Fatalf("expected unknown_owner for external test outside module boundary, got %+v", res.Violations)
		}
	})

	t.Run("root_external_test_variant_passes", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{ImportPath: "github.com/WillBeebe/ada", Module: adaMod},
			{
				ImportPath: "github.com/WillBeebe/ada_test [github.com/WillBeebe/ada.test]",
				ForTest:    "github.com/WillBeebe/ada",
				Module:     adaMod,
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{"github.com/WillBeebe/ada": true}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{IncludeTests: true}, "")
		if len(res.Violations) != 0 {
			t.Fatalf("expected 0 violations for valid root external test, got %+v", res.Violations)
		}
	})

	t.Run("absent_stdlib_imports_filtered_out", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath:   "github.com/WillBeebe/ada",
				Module:       adaMod,
				Imports:      []string{"fmt", "net/http", "github.com/WillBeebe/dep"},
				TestImports:  []string{"testing"},
				XTestImports: []string{"testing/iotest"},
			},
			{ImportPath: "github.com/WillBeebe/dep", Module: depMod},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{"github.com/WillBeebe/ada": true}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{IncludeTests: true}, "")
		for _, e := range res.DirectEdges {
			if isStdlibPkg(e.To) {
				t.Fatalf("bogus stdlib directEdge emitted: %+v", e)
			}
		}
		for _, pr := range res.Packages {
			for _, ri := range pr.ResolvedImports {
				if isStdlibPkg(ri.ImportPath) {
					t.Fatalf("bogus stdlib resolvedImport emitted: %+v", ri)
				}
			}
		}
	})

	t.Run("non_synthetic_record_preferred_over_earlier_test_variant", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath: "github.com/WillBeebe/ada [github.com/WillBeebe/ada.test]",
				ForTest:    "github.com/WillBeebe/ada",
				Module:     adaMod,
			},
			{
				ImportPath: "github.com/WillBeebe/ada",
				ForTest:    "",
				Module:     adaMod,
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{"github.com/WillBeebe/ada": true}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{IncludeTests: true}, "")
		if len(res.Packages) != 1 || res.Packages[0].IsSynthetic || res.Packages[0].ForTest != "" {
			t.Fatalf("expected non-synthetic record preferred, got %+v", res.Packages)
		}
	})

	t.Run("dep_test_variant_keeps_own_owner_and_edge_origin", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{ImportPath: "github.com/WillBeebe/ada", Module: adaMod},
			{ImportPath: "github.com/WillBeebe/dep", Module: depMod},
			{ImportPath: "github.com/WillBeebe/dep/sub", Module: depMod},
			{
				ImportPath: "github.com/WillBeebe/dep [github.com/WillBeebe/ada.test]",
				ForTest:    "github.com/WillBeebe/ada",
				Module:     nil,
				Imports:    []string{"github.com/WillBeebe/dep/sub"},
			},
		}
		res := resolveOwnershipFromGoList(pkgs, map[string]bool{"github.com/WillBeebe/ada": true}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{IncludeTests: true}, "")
		if len(res.Violations) != 0 {
			t.Fatalf("unexpected violations: %+v", res.Violations)
		}
		if res.Owners["github.com/WillBeebe/dep"].Path != depMod.Path {
			t.Fatalf("dep variant mis-attributed to %+v", res.Owners["github.com/WillBeebe/dep"])
		}
		for _, e := range res.DirectEdges {
			if e.From == "github.com/WillBeebe/ada" && e.To == "github.com/WillBeebe/dep/sub" {
				t.Fatalf("dep test variant edge erroneously folded onto audited root ada: %+v", e)
			}
		}
	})

	t.Run("test_imports_ignored_when_include_tests_false_and_for_non_root_deps", func(t *testing.T) {
		pkgs := []goListPkgMeta{
			{
				ImportPath:   "github.com/WillBeebe/ada",
				Module:       adaMod,
				Imports:      []string{"github.com/WillBeebe/dep"},
				TestImports:  []string{"github.com/WillBeebe/dep/t1"},
				XTestImports: []string{"github.com/WillBeebe/dep/t2"},
			},
			{
				ImportPath:   "github.com/WillBeebe/dep",
				Module:       depMod,
				TestImports:  []string{"github.com/WillBeebe/dep/deptest"},
				XTestImports: []string{"github.com/WillBeebe/dep/depxtest"},
			},
		}
		prodRes := resolveOwnershipFromGoList(pkgs, map[string]bool{"github.com/WillBeebe/ada": true}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{IncludeTests: false}, "")
		if len(prodRes.DirectEdges) != 1 || prodRes.DirectEdges[0].To != "github.com/WillBeebe/dep" {
			t.Fatalf("expected only prod edge ada->dep when IncludeTests=false, got %+v", prodRes.DirectEdges)
		}
		testRes := resolveOwnershipFromGoList(pkgs, map[string]bool{"github.com/WillBeebe/ada": true}, moduleOwner{Path: adaMod.Path}, ownershipScanOptions{IncludeTests: true}, "")
		for _, e := range testRes.DirectEdges {
			if e.From == "github.com/WillBeebe/dep" {
				t.Fatalf("non-root dependency TestImports/XTestImports leaked into test edges: %+v", e)
			}
		}
	})
}

func hasViolationKind(vs []ownershipViolation, kind string) bool {
	for _, v := range vs {
		if v.Kind == kind {
			return true
		}
	}
	return false
}
