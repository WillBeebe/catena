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

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

var baselineRepoLocalGitEnvVars = []string{
	"GIT_DIR",
	"GIT_WORK_TREE",
	"GIT_INDEX_FILE",
	"GIT_COMMON_DIR",
	"GIT_OBJECT_DIRECTORY",
	"GIT_ALTERNATE_OBJECT_DIRECTORIES",
	"GIT_NAMESPACE",
	"GIT_SUPER_PREFIX",
	"GIT_IMPLICIT_WORK_TREE",
	"GIT_GRAFT_FILE",
	"GIT_PREFIX",
	"GIT_CONFIG",
	"GIT_CONFIG_PARAMETERS",
	"GIT_CONFIG_COUNT",
	"GIT_NO_REPLACE_OBJECTS",
	"GIT_REPLACE_REF_BASE",
	"GIT_SHALLOW_FILE",
	"GIT_QUARANTINE_PATH",
	"GIT_CEILING_DIRECTORIES",
	"GIT_TEMPLATE_DIR",
}

// isolateBaselineGitEnv clears repository-local Git overrides for the test's
// lifetime (including production inspectRepo/sourcePin.check calls) using
// t.Setenv + os.Unsetenv so original values or unset state restore cleanly,
// and isolates system/global Git config and template hooks.
func isolateBaselineGitEnv(t *testing.T) string {
	t.Helper()
	clearEnv := func(k string) {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatalf("unset %s: %v", k, err)
		}
	}
	for _, k := range baselineRepoLocalGitEnvVars {
		clearEnv(k)
	}
	for _, entry := range os.Environ() {
		name, _, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if strings.HasPrefix(name, "GIT_CONFIG_KEY_") || strings.HasPrefix(name, "GIT_CONFIG_VALUE_") {
			clearEnv(name)
		}
	}
	emptyDir := t.TempDir()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_TEMPLATE_DIR", emptyDir)
	return emptyDir
}

func writeBaselineRepoFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func requirePackageClosure(t *testing.T, pkgs []packageDeps, repo, moduleDir, importPath string) packageDeps {
	t.Helper()
	var matches []packageDeps
	for _, p := range pkgs {
		if p.Repo == repo && p.ModuleDir == moduleDir && p.ImportPath == importPath {
			matches = append(matches, p)
		}
	}
	if len(matches) != 1 {
		t.Fatalf("expected exactly 1 closure for repo=%q module_dir=%q import_path=%q, got %d in %+v", repo, moduleDir, importPath, len(matches), pkgs)
	}
	return matches[0]
}

func assertNoDepPrefix(t *testing.T, label string, deps []string, prefix string) {
	t.Helper()
	for _, dep := range deps {
		if dep == prefix || strings.HasPrefix(dep, prefix+"/") {
			t.Fatalf("%s unexpectedly depends on %s (forbidden prefix %s)", label, dep, prefix)
		}
	}
}

func runCandidateBaselineFixture(t *testing.T, reposDir string, spec candidateSpec, extraArgs ...string) (candidateProfile, error) {
	t.Helper()
	isolateBaselineGitEnv(t)
	tmp := t.TempDir()
	specPath := filepath.Join(tmp, "spec.json")
	outPath := filepath.Join(tmp, "out.json")
	writeJSONFixture(t, specPath, spec)

	args := append([]string{"candidate", "-repos", reposDir, "-spec", specPath, "-out", outPath}, extraArgs...)
	var stdout bytes.Buffer
	err := run(args, &stdout)

	raw, rerr := os.ReadFile(outPath)
	if rerr != nil {
		if err != nil {
			return candidateProfile{}, err
		}
		t.Fatalf("expected output profile at %s: %v", outPath, rerr)
	}
	var prof candidateProfile
	if uerr := json.Unmarshal(raw, &prof); uerr != nil {
		t.Fatalf("decode output profile: %v", uerr)
	}
	return prof, err
}

func runBaselineGit(t *testing.T, dir, emptyHooksDir string, args ...string) string {
	t.Helper()
	baseArgs := []string{
		"-C", dir,
		"-c", "commit.gpgSign=false",
		"-c", "tag.gpgSign=false",
		"-c", "core.hooksPath=" + emptyHooksDir,
	}
	cmd := exec.Command("git", append(baseArgs, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initBaselineGitRepo(t *testing.T, dir, objectFormat, tag string) string {
	t.Helper()
	emptyDir := isolateBaselineGitEnv(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	initArgs := []string{"init", "--template=" + emptyDir}
	if objectFormat != "" {
		initArgs = append(initArgs, "--object-format="+objectFormat)
	}
	cmd := exec.Command("git", initArgs...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		if objectFormat == "sha256" {
			t.Skipf("git --object-format=sha256 unavailable: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		t.Fatalf("git init failed: %v\n%s", err, out)
	}
	runBaselineGit(t, dir, emptyDir, "config", "--local", "user.name", "Baseline Test")
	runBaselineGit(t, dir, emptyDir, "config", "--local", "user.email", "baseline@example.invalid")
	runBaselineGit(t, dir, emptyDir, "config", "--local", "commit.gpgSign", "false")
	runBaselineGit(t, dir, emptyDir, "config", "--local", "tag.gpgSign", "false")
	runBaselineGit(t, dir, emptyDir, "config", "--local", "core.hooksPath", emptyDir)
	runBaselineGit(t, dir, emptyDir, "add", ".")
	runBaselineGit(t, dir, emptyDir, "commit", "-m", "baseline commit")
	if tag != "" {
		runBaselineGit(t, dir, emptyDir, "tag", tag)
	}
	return runBaselineGit(t, dir, emptyDir, "rev-parse", "HEAD")
}

// TestCandidateBaselineMissingRepoInMissingRepos reproduces C00 case (a):
// absent checkouts appear in missing_repos and their evidence records report
// not_installed without forcing post-C01 completeness semantics on -check.
func TestCandidateBaselineMissingRepoInMissingRepos(t *testing.T) {
	repos := t.TempDir()
	writeBaselineRepoFile(t, repos, "mater/go.mod", "module github.com/WillBeebe/mater\n\ngo 1.26.0\n")
	writeBaselineRepoFile(t, repos, "mater/mater.go", "package mater\nfunc OK() bool { return true }\n")

	spec := candidateSpec{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "c00-missing-repos",
		Repos:         []string{"mater", "eventum", "ada"},
		BinaryTargets: []depTarget{
			{Repo: "mater", Pattern: "."},
			{Repo: "ada", Pattern: "./tatrix"},
		},
		TestTargets: []depTarget{
			{Repo: "mater", Pattern: "."},
			{Repo: "ada", Pattern: "./tatrix"},
		},
		Evidence: []evidenceSpec{
			{ID: "ev-absent", Kind: "fixture", Repo: "ada", Path: "go.mod", Owner: "ada"},
		},
	}

	prof, err := runCandidateBaselineFixture(t, repos, spec, "-check", "-strict")
	if !slices.Equal(prof.MissingRepos, []string{"ada", "eventum"}) {
		t.Fatalf("missing_repos = %v, want [ada eventum]", prof.MissingRepos)
	}
	if len(prof.Repos) != 1 || prof.Repos[0].Name != "mater" {
		t.Fatalf("expected only present repo mater, got %+v", prof.Repos)
	}
	if len(prof.Evidence) != 1 || prof.Evidence[0].Status != "not_installed" {
		t.Fatalf("expected not_installed evidence for absent repo, got %+v", prof.Evidence)
	}
	requirePackageClosure(t, prof.Packages.Binary, "mater", "", "github.com/WillBeebe/mater")
	requirePackageClosure(t, prof.Packages.Test, "mater", "", "github.com/WillBeebe/mater")
	for _, b := range prof.Packages.Binary {
		if b.Repo == "ada" {
			t.Fatalf("absent repo unexpectedly produced binary target entry: %+v", b)
		}
	}
	for _, tp := range prof.Packages.Test {
		if tp.Repo == "ada" {
			t.Fatalf("absent repo unexpectedly produced test target entry: %+v", tp)
		}
	}
	// Preserve gap visibility without forcing C01 to keep -check passing on incomplete catalogs.
	if err == nil {
		t.Logf("C00 baseline gap: -check -strict exited nil with missing_repos=%v and skipped targets for absent repo ada (pkgErrors=%d)", prof.MissingRepos, len(prof.Packages.Errors))
	}
}

// TestCandidateBaselineMissingNestedGoModSkipped reproduces C00 case (b):
// declared targets referencing a missing nested module_dir/go.mod produce no
// package closure; in the v1 baseline buildCandidateProfile skips them silently.
func TestCandidateBaselineMissingNestedGoModSkipped(t *testing.T) {
	isolateBaselineGitEnv(t)
	repos := t.TempDir()
	writeBaselineRepoFile(t, repos, "nectere/go.mod", "module github.com/WillBeebe/nectere/v2\n\ngo 1.26.0\n")
	writeBaselineRepoFile(t, repos, "nectere/sdk/exthelper/exthelper.go", "package exthelper\nfunc Version() int { return 1 }\n")

	spec := candidateSpec{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "c00-missing-nested-gomod",
		Repos:         []string{"nectere"},
		BinaryTargets: []depTarget{
			{Repo: "nectere", ModuleDir: "sdk", Pattern: "./exthelper"},
		},
		TestTargets: []depTarget{
			{Repo: "nectere", ModuleDir: "integration/extcompat", Pattern: "."},
		},
	}

	prof, err := buildCandidateProfile(repos, &spec, "off", false, false)
	if err != nil {
		t.Fatalf("buildCandidateProfile failed: %v", err)
	}
	if len(prof.Repos) != 1 || prof.Repos[0].Name != "nectere" || len(prof.Modules) != 1 || prof.Modules[0].GoModPath != "nectere/go.mod" {
		t.Fatalf("expected scanned nectere root module only, got repos=%+v modules=%+v", prof.Repos, prof.Modules)
	}
	if len(prof.Packages.Binary) != 0 || len(prof.Packages.Test) != 0 {
		t.Fatalf("expected 0 expanded packages when nested go.mod is absent, got binary=%+v test=%+v", prof.Packages.Binary, prof.Packages.Test)
	}
	if len(prof.Packages.Errors) == 0 {
		t.Logf("C00 baseline gap: declared targets with missing nested go.mod (sdk, integration/extcompat) were skipped without Packages.Errors")
	}
}

// TestCandidateBaselineHostExtensionModuleVsBinaryAndTestClosure reproduces C00 case (c):
// a host module requiring nectere-extensions is rejected at module level even when
// compiled host binaries import zero extension packages; separate binary and test
// closure inspection distinguishes compiled code from a test-only dependency.
func TestCandidateBaselineHostExtensionModuleVsBinaryAndTestClosure(t *testing.T) {
	const (
		extMod     = "github.com/WillBeebe/nectere-extensions"
		extHelpers = "github.com/WillBeebe/nectere-extensions/helpers"
		execPkg    = "github.com/WillBeebe/nectere/v2/cmd/nectere-exec"
		extTestPkg = "github.com/WillBeebe/nectere/v2/internal/exttest"
		compatPkg  = "github.com/WillBeebe/nectere/v2/integration/extcompat"
	)
	t.Setenv("GOPROXY", "off")

	t.Run("pre_split_root_requires_extensions_for_tests", func(t *testing.T) {
		repos := t.TempDir()
		writeBaselineRepoFile(t, repos, "nectere-extensions/go.mod", "module github.com/WillBeebe/nectere-extensions\n\ngo 1.26.0\n")
		writeBaselineRepoFile(t, repos, "nectere-extensions/helpers/helpers.go", "package helpers\nfunc Register() string { return \"ok\" }\n")

		writeBaselineRepoFile(t, repos, "nectere/go.mod", strings.Join([]string{
			"module github.com/WillBeebe/nectere/v2",
			"",
			"go 1.26.0",
			"",
			"require github.com/WillBeebe/nectere-extensions v1.3.0",
			"",
			"replace github.com/WillBeebe/nectere-extensions => ../nectere-extensions",
			"",
		}, "\n"))
		writeBaselineRepoFile(t, repos, "nectere/cmd/nectere-exec/main.go", "package main\nfunc main() {}\n")
		writeBaselineRepoFile(t, repos, "nectere/internal/exttest/exttest.go", "package exttest\nfunc Healthy() bool { return true }\n")
		writeBaselineRepoFile(t, repos, "nectere/internal/exttest/exttest_test.go", strings.Join([]string{
			"package exttest",
			"import (",
			`	"testing"`,
			`	"github.com/WillBeebe/nectere-extensions/helpers"`,
			")",
			"func TestExtHelper(t *testing.T) {",
			"	if helpers.Register() == \"\" { t.Fatal(\"empty\") }",
			"}",
			"",
		}, "\n"))

		spec := candidateSpec{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "c00-host-ext-module-vs-binary",
			Repos:         []string{"nectere", "nectere-extensions"},
			BinaryTargets: []depTarget{
				{Repo: "nectere", Pattern: "./cmd/nectere-exec"},
				{Repo: "nectere", Pattern: "./internal/exttest"},
				{Repo: "nectere-extensions", Pattern: "./helpers"},
			},
			TestTargets: []depTarget{
				{Repo: "nectere", Pattern: "./cmd/nectere-exec"},
				{Repo: "nectere", Pattern: "./internal/exttest"},
			},
		}

		prof, err := runCandidateBaselineFixture(t, repos, spec, "-check", "-strict")
		if err == nil {
			t.Fatal("expected -check -strict to fail when host module and root test depend on nectere-extensions")
		}
		if len(prof.Packages.Errors) != 0 {
			t.Fatalf("unexpected package expansion errors: %+v", prof.Packages.Errors)
		}

		// Separate binary-closure check: require the exact executable and library import paths
		// before asserting they do not pull in nectere-extensions.
		execBin := requirePackageClosure(t, prof.Packages.Binary, "nectere", "", execPkg)
		exttestBin := requirePackageClosure(t, prof.Packages.Binary, "nectere", "", extTestPkg)
		requirePackageClosure(t, prof.Packages.Binary, "nectere-extensions", "", extHelpers)
		if len(prof.Packages.Binary) != 3 {
			t.Fatalf("expected 3 binary closures, got %d: %+v", len(prof.Packages.Binary), prof.Packages.Binary)
		}
		assertNoDepPrefix(t, "binary "+execPkg, execBin.Deps, extMod)
		assertNoDepPrefix(t, "binary "+extTestPkg, exttestBin.Deps, extMod)

		// Test-only closure check: executable stays clean; internal/exttest carries the test-only extension dep.
		execTest := requirePackageClosure(t, prof.Packages.Test, "nectere", "", execPkg)
		if !execTest.HasBinaryPeer {
			t.Fatalf("expected HasBinaryPeer=true for %s", execPkg)
		}
		assertNoDepPrefix(t, "test "+execPkg, execTest.Deps, extMod)
		assertNoDepPrefix(t, "test-only "+execPkg, execTest.TestOnlyDeps, extMod)

		exttestTest := requirePackageClosure(t, prof.Packages.Test, "nectere", "", extTestPkg)
		if !exttestTest.HasBinaryPeer {
			t.Fatalf("expected HasBinaryPeer=true for %s", extTestPkg)
		}
		if !slices.Contains(exttestTest.TestOnlyDeps, extHelpers) {
			t.Fatalf("expected test-only dep on %s for %s, got %+v", extHelpers, extTestPkg, exttestTest.TestOnlyDeps)
		}

		// Both module-level and test-layer violations are flagged; zero compiled package-layer extension violations exist.
		var sawModViolation, sawTestViolation bool
		for _, v := range prof.Violations {
			switch {
			case v.Layer == "module" && v.RuleID == "prod-host-to-extension-impl" && v.From == "github.com/WillBeebe/nectere/v2" && v.To == extMod:
				sawModViolation = true
			case v.Layer == "test" && v.RuleID == "prod-host-to-extension-impl" && v.From == extTestPkg && v.To == extHelpers:
				sawTestViolation = true
			case v.Layer == "package" && v.RuleID == "prod-host-to-extension-impl":
				t.Fatalf("unexpected compiled package-layer extension violation: %+v", v)
			}
		}
		if !sawModViolation || !sawTestViolation {
			t.Fatalf("expected module and test prod-host-to-extension-impl violations, got %+v", prof.Violations)
		}
	})

	t.Run("post_split_extcompat_isolates_extension_edge", func(t *testing.T) {
		isolateBaselineGitEnv(t)
		repos := t.TempDir()
		writeBaselineRepoFile(t, repos, "nectere-extensions/go.mod", "module github.com/WillBeebe/nectere-extensions\n\ngo 1.26.0\n")
		writeBaselineRepoFile(t, repos, "nectere-extensions/helpers/helpers.go", "package helpers\nfunc Register() string { return \"ok\" }\n")

		writeBaselineRepoFile(t, repos, "nectere/go.mod", "module github.com/WillBeebe/nectere/v2\n\ngo 1.26.0\n")
		writeBaselineRepoFile(t, repos, "nectere/cmd/nectere-exec/main.go", "package main\nfunc main() {}\n")

		writeBaselineRepoFile(t, repos, "nectere/integration/extcompat/go.mod", strings.Join([]string{
			"module github.com/WillBeebe/nectere/v2/integration/extcompat",
			"",
			"go 1.26.0",
			"",
			"require github.com/WillBeebe/nectere-extensions v1.4.0",
			"",
			"replace github.com/WillBeebe/nectere-extensions => ../../../nectere-extensions",
			"",
		}, "\n"))
		writeBaselineRepoFile(t, repos, "nectere/integration/extcompat/compat_test.go", strings.Join([]string{
			"package extcompat_test",
			"import (",
			`	"testing"`,
			`	"github.com/WillBeebe/nectere-extensions/helpers"`,
			")",
			"func TestCompat(t *testing.T) {",
			"	if helpers.Register() == \"\" { t.Fatal(\"empty\") }",
			"}",
			"",
		}, "\n"))

		spec := candidateSpec{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "c00-post-s03-split",
			Repos:         []string{"nectere", "nectere-extensions"},
			BinaryTargets: []depTarget{
				{Repo: "nectere", Pattern: "./cmd/nectere-exec"},
			},
			TestTargets: []depTarget{
				{Repo: "nectere", ModuleDir: "integration/extcompat", Pattern: "."},
			},
		}

		// Build and verify binary/test closures independently of -check -strict so
		// C01 can reject the fixture's offline local replace directive without breaking
		// this closure-isolation check.
		prof, err := buildCandidateProfile(repos, &spec, "off", false, false)
		if err != nil {
			t.Fatalf("buildCandidateProfile failed: %v", err)
		}
		if len(prof.Packages.Errors) != 0 {
			t.Fatalf("unexpected package expansion errors: %+v", prof.Packages.Errors)
		}
		execBin := requirePackageClosure(t, prof.Packages.Binary, "nectere", "", execPkg)
		assertNoDepPrefix(t, "binary "+execPkg, execBin.Deps, extMod)
		if len(prof.Packages.Binary) != 1 {
			t.Fatalf("expected 1 binary closure, got %d: %+v", len(prof.Packages.Binary), prof.Packages.Binary)
		}
		compatTest := requirePackageClosure(t, prof.Packages.Test, "nectere", "integration/extcompat", compatPkg)
		if !slices.Contains(compatTest.Deps, extHelpers) {
			t.Fatalf("expected integration/extcompat test closure to contain %s, got %+v", extHelpers, compatTest.Deps)
		}
		if len(prof.Packages.Test) != 1 {
			t.Fatalf("expected 1 test closure, got %d: %+v", len(prof.Packages.Test), prof.Packages.Test)
		}

		var sawRootMod, sawCompatLocalReplace bool
		for _, m := range prof.Modules {
			switch m.GoModPath {
			case "nectere/go.mod":
				sawRootMod = true
				for _, req := range m.Requires {
					if req.Module == extMod {
						t.Fatalf("post-split nectere/go.mod unexpectedly requires %s", extMod)
					}
				}
			case "nectere/integration/extcompat/go.mod":
				for _, rep := range m.Replaces {
					if rep.Old == extMod && rep.Local {
						sawCompatLocalReplace = true
					}
				}
			}
		}
		if !sawRootMod || !sawCompatLocalReplace {
			t.Fatalf("expected nectere/go.mod and local replace on integration/extcompat/go.mod, got %+v", prof.Modules)
		}

		// Verify strict evaluation emits no prod-host-to-extension-impl violation,
		// without requiring strictErr == nil while a local replace is present.
		strictProf, strictErr := runCandidateBaselineFixture(t, repos, spec, "-check", "-strict")
		if len(strictProf.Packages.Errors) != 0 {
			t.Fatalf("unexpected strict package expansion errors: %+v", strictProf.Packages.Errors)
		}
		strictExecBin := requirePackageClosure(t, strictProf.Packages.Binary, "nectere", "", execPkg)
		assertNoDepPrefix(t, "strict binary "+execPkg, strictExecBin.Deps, extMod)
		for _, v := range strictProf.Violations {
			if v.RuleID == "prod-host-to-extension-impl" {
				t.Fatalf("unexpected prod-host-to-extension-impl violation after extcompat split: %+v", v)
			}
		}
		if strictErr == nil {
			t.Logf("C00 baseline gap: -check -strict passed despite local replace in nectere/integration/extcompat/go.mod")
		} else {
			if strings.Contains(strictErr.Error(), "prod-host-to-extension-impl") {
				t.Fatalf("unexpected prod-host-to-extension-impl error after extcompat split: %v", strictErr)
			}
			t.Logf("post-C01 strict check rejected fixture (expected if local replace is disallowed): %v", strictErr)
		}

		for _, tc := range []struct{ layer, to string }{
			{"module", extMod},
			{"test", extHelpers},
		} {
			v, perr := archpolicy.TryArchpolicyCheckEdge(tc.layer, compatPkg, tc.to)
			if perr != nil || !v.Allowed {
				t.Fatalf("expected archpolicy to allow [%s] %s -> %s, got verdict=%+v err=%v", tc.layer, compatPkg, tc.to, v, perr)
			}
		}
	})
}

// TestCandidateBaselineMissingTargetDirectoriesAndExpansionErrors reproduces the
// failing baseline candidate-check behavior when candidate-spec targets (such as
// ada/conversation and ada/adapters/localtrial) do not exist in the repo tree.
func TestCandidateBaselineMissingTargetDirectoriesAndExpansionErrors(t *testing.T) {
	repos := t.TempDir()
	writeBaselineRepoFile(t, repos, "ada/go.mod", "module github.com/WillBeebe/ada\n\ngo 1.26.0\n")
	writeBaselineRepoFile(t, repos, "ada/tatrix/tatrix.go", "package tatrix\nfunc Ready() bool { return true }\n")

	spec := candidateSpec{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "c00-missing-ada-targets",
		Repos:         []string{"ada"},
		BinaryTargets: []depTarget{
			{Repo: "ada", Pattern: "./tatrix"},
			{Repo: "ada", Pattern: "./conversation"},
			{Repo: "ada", Pattern: "./adapters/localtrial"},
		},
		TestTargets: []depTarget{
			{Repo: "ada", Pattern: "./tatrix"},
			{Repo: "ada", Pattern: "./conversation"},
			{Repo: "ada", Pattern: "./adapters/localtrial"},
		},
	}

	prof, err := runCandidateBaselineFixture(t, repos, spec, "-check", "-strict")
	if err == nil {
		t.Fatal("expected -check -strict to fail on missing candidate target directories")
	}
	if !strings.Contains(err.Error(), "candidate package expansion had 4 error(s)") {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(prof.Packages.Errors) != 4 {
		t.Fatalf("expected 4 package expansion errors, got %d: %+v", len(prof.Packages.Errors), prof.Packages.Errors)
	}
	joinedErrs := strings.Join(prof.Packages.Errors, "\n")
	for _, want := range []string{
		"binary ada:./adapters/localtrial",
		"binary ada:./conversation",
		"test ada:./adapters/localtrial",
		"test ada:./conversation",
	} {
		if !strings.Contains(joinedErrs, want) {
			t.Fatalf("expected expansion errors to contain %q, got:\n%s", want, joinedErrs)
		}
	}
	if len(prof.Packages.Binary) != 1 {
		t.Fatalf("expected 1 surviving binary target, got %+v", prof.Packages.Binary)
	}
	requirePackageClosure(t, prof.Packages.Binary, "ada", "", "github.com/WillBeebe/ada/tatrix")
	requirePackageClosure(t, prof.Packages.Test, "ada", "", "github.com/WillBeebe/ada/tatrix")
}

// TestCandidateBaselineMissingModuleDependencyErrors verifies that an unresolved
// module requirement without a cache/replace fails package expansion cleanly.
func TestCandidateBaselineMissingModuleDependencyErrors(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	repos := t.TempDir()
	writeBaselineRepoFile(t, repos, "host/go.mod", "module github.com/WillBeebe/host\n\ngo 1.26.0\nrequire github.com/WillBeebe/nonexistent v0.0.1\n")
	writeBaselineRepoFile(t, repos, "host/host.go", "package host\nimport _ \"github.com/WillBeebe/nonexistent\"\n")

	spec := candidateSpec{
		SchemaVersion: candidateProfileSchema,
		ProfileName:   "c00-missing-module",
		Repos:         []string{"host"},
		BinaryTargets: []depTarget{{Repo: "host", Pattern: "."}},
	}
	prof, err := runCandidateBaselineFixture(t, repos, spec, "-check", "-strict")
	if err == nil {
		t.Fatal("expected missing required module to fail -check")
	}
	if len(prof.Packages.Errors) != 1 || !strings.Contains(prof.Packages.Errors[0], "nonexistent") {
		t.Fatalf("expected 1 expansion error mentioning nonexistent module, got %+v", prof.Packages.Errors)
	}
}

// TestCandidateBaselinePinMismatchAndVersionSkew covers both historical sourcePin
// commit verification and candidate module version skew / local replace capture.
func TestCandidateBaselinePinMismatchAndVersionSkew(t *testing.T) {
	t.Run("historical_source_pin_check", func(t *testing.T) {
		dir := t.TempDir()
		repoDir := filepath.Join(dir, "mater")
		writeBaselineRepoFile(t, dir, "mater/go.mod", "module github.com/WillBeebe/mater\n\ngo 1.26.0\n")
		sha := initBaselineGitRepo(t, repoDir, "", "v0.4.0")

		good := sourcePin{Commit: sha, Target: "v0.4.0"}
		if err := good.check(repoDir); err != nil {
			t.Fatalf("expected valid pin to pass: %v", err)
		}

		badCommit := sourcePin{Commit: strings.Repeat("0", 40), Target: "v0.4.0"}
		if err := badCommit.check(repoDir); err == nil {
			t.Fatal("expected mismatched commit SHA to fail sourcePin.check")
		}

		missing := sourcePin{Commit: sha}
		if err := missing.check(filepath.Join(dir, "absent")); err == nil {
			t.Fatal("expected missing repo directory to fail sourcePin.check")
		}

		subDir := filepath.Join(repoDir, "nested")
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := good.check(subDir); err == nil {
			t.Fatal("expected subdirectory of git repo not to pass sourcePin.check via parent .git")
		}
	})

	t.Run("candidate_pin_skew_and_local_replace", func(t *testing.T) {
		repos := t.TempDir()
		writeBaselineRepoFile(t, repos, "mater/go.mod", "module github.com/WillBeebe/mater\n\ngo 1.26.0\n")
		writeBaselineRepoFile(t, repos, "mater/mater.go", "package mater\n")
		writeBaselineRepoFile(t, repos, "mater/site/go.mod", "module github.com/WillBeebe/mater/site\n\ngo 1.26.0\nrequire github.com/WillBeebe/mater v0.1.0\nreplace github.com/WillBeebe/mater => ../\n")
		initBaselineGitRepo(t, filepath.Join(repos, "mater"), "", "v0.4.0")

		writeBaselineRepoFile(t, repos, "eventum/go.mod", "module github.com/WillBeebe/eventum\n\ngo 1.26.0\nrequire github.com/WillBeebe/mater v0.4.0\n")
		writeBaselineRepoFile(t, repos, "nectere/go.mod", "module github.com/WillBeebe/nectere/v2\n\ngo 1.26.0\nrequire (\n\tgithub.com/WillBeebe/eventum v0.3.0\n\tgithub.com/WillBeebe/mater v0.3.0\n)\n")

		spec := candidateSpec{
			SchemaVersion: candidateProfileSchema,
			ProfileName:   "c00-pin-skew",
			Repos:         []string{"mater", "eventum", "nectere"},
		}
		prof, err := runCandidateBaselineFixture(t, repos, spec, "-no-deps", "-no-gen", "-check", "-strict")

		var sawLocalReplace, sawMaterTag bool
		materVersions := map[string]string{}
		for _, m := range prof.Modules {
			if m.GoModPath == "mater/go.mod" && m.ReleaseTag == "v0.4.0" {
				sawMaterTag = true
			}
			if m.GoModPath == "mater/site/go.mod" && len(m.Replaces) == 1 && m.Replaces[0].Local {
				sawLocalReplace = true
			}
			for _, req := range m.Requires {
				if req.Module == "github.com/WillBeebe/mater" {
					materVersions[m.Module] = req.Version
				}
			}
		}
		if !sawMaterTag || !sawLocalReplace {
			t.Fatalf("expected mater ReleaseTag=v0.4.0 (%v) and local replace on mater/site/go.mod (%v): %+v", sawMaterTag, sawLocalReplace, prof.Modules)
		}
		if materVersions["github.com/WillBeebe/eventum"] != "v0.4.0" || materVersions["github.com/WillBeebe/nectere/v2"] != "v0.3.0" {
			t.Fatalf("unexpected recorded Mater pins: %+v", materVersions)
		}
		if err == nil {
			t.Logf("C00 baseline gap: v1 evaluateCandidateProfile passed despite sibling pin skew (%v) and local replace directive", materVersions)
		}
	})
}

// TestCandidateBaselineForbiddenEdgesAndGapControls validates currently enforced
// archpolicy rules and records C01-planned boundary rules that are not yet enforced.
func TestCandidateBaselineForbiddenEdgesAndGapControls(t *testing.T) {
	t.Run("enforced_archpolicy_rules", func(t *testing.T) {
		cases := []struct {
			layer    string
			from     string
			to       string
			wantRule string
		}{
			{"module", "github.com/WillBeebe/ada", "github.com/WillBeebe/catena-labs", "runtime-to-labs"},
			{"module", "github.com/WillBeebe/nectere/sdk", "github.com/WillBeebe/nectere/v2", "sdk-to-host-internal"},
			{"module", "github.com/WillBeebe/nectere/sdk", "github.com/WillBeebe/nectere/runtime", "sdk-to-host-internal"},
			{"package", "github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere-extensions/helpers", "sdk-to-host-internal"},
			{"module", "github.com/WillBeebe/pgwire", "github.com/WillBeebe/mater", "pgwire-to-mater"},
			{"module", "github.com/WillBeebe/eventum", "github.com/WillBeebe/ada", "eventum-to-ada"},
			{"package", "github.com/WillBeebe/eventum/trigger", "github.com/WillBeebe/ada-conversation/turn", "eventum-to-ada"},
			{"module", "github.com/WillBeebe/nectere/runtime", "github.com/WillBeebe/nectere-extensions", "prod-host-to-extension-impl"},
		}
		for _, tc := range cases {
			v, err := archpolicy.TryArchpolicyCheckEdge(tc.layer, tc.from, tc.to)
			if err != nil {
				t.Fatalf("TryArchpolicyCheckEdge(%s, %s -> %s): %v", tc.layer, tc.from, tc.to, err)
			}
			if v.Allowed || v.RuleId != tc.wantRule {
				t.Fatalf("edge [%s] %s -> %s = %+v, want rule %s", tc.layer, tc.from, tc.to, v, tc.wantRule)
			}
		}

		// Policy bound check (>512 bytes) traps cleanly through TryArchpolicyCheckEdge.
		if _, err := archpolicy.TryArchpolicyCheckEdge("module", strings.Repeat("a", 513), "github.com/WillBeebe/mater"); err == nil {
			t.Fatal("expected 512-byte bound error for oversized edge path")
		}
	})

	t.Run("c00_unenforced_c01_planned_edges", func(t *testing.T) {
		plannedForbidden := []struct {
			layer string
			from  string
			to    string
		}{
			{"module", "github.com/WillBeebe/mater", "github.com/WillBeebe/nexum/v3"},
			{"package", "github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/fari/wire/fari5app"},
			{"package", "github.com/WillBeebe/mater/kernel", "modernc.org/sqlite"},
			{"module", "github.com/WillBeebe/memoria", "github.com/WillBeebe/mater"},
		}
		for _, tc := range plannedForbidden {
			v, err := archpolicy.TryArchpolicyCheckEdge(tc.layer, tc.from, tc.to)
			if err != nil {
				t.Fatalf("TryArchpolicyCheckEdge(%s, %s -> %s): %v", tc.layer, tc.from, tc.to, err)
			}
			if v.Allowed {
				t.Logf("C00 baseline gap (archpolicy digest %s): C01-planned forbidden edge [%s] %s -> %s is currently allowed", archpolicy.FariSourceDigest[:12], tc.layer, tc.from, tc.to)
			}
		}
	})
}

// TestCandidateBaselineSHA256GitRepoInspection verifies that inspectRepo preserves
// 64-character SHA-256 commit object IDs and reports object_format="sha256" (as used by eventum).
func TestCandidateBaselineSHA256GitRepoInspection(t *testing.T) {
	isolateBaselineGitEnv(t)
	dir := filepath.Join(t.TempDir(), "eventum")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module github.com/WillBeebe/eventum\n\ngo 1.26.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sha := initBaselineGitRepo(t, dir, "sha256", "v0.5.0")
	if len(sha) != 64 {
		t.Fatalf("expected 64-char sha256 commit OID, got %q (len=%d)", sha, len(sha))
	}
	rec := inspectRepo("eventum", dir)
	if rec.ObjectFormat != "sha256" || rec.HeadSHA != sha || rec.ExactTag != "v0.5.0" {
		t.Fatalf("unexpected sha256 repoRecord: %+v", rec)
	}
}

// TestCandidateBaselineGitEnvIsolationSentinel proves that caller-injected
// repository-local Git overrides (GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE,
// GIT_CONFIG*, etc.) and poisoned global config/hooks neither mutate a
// disposable sentinel repository nor leak into baseline fixture/inspection calls,
// and that prior env values restore cleanly without leaving empty strings.
func TestCandidateBaselineGitEnvIsolationSentinel(t *testing.T) {
	isolateBaselineGitEnv(t)

	sentinelDir := filepath.Join(t.TempDir(), "sentinel")
	writeBaselineRepoFile(t, sentinelDir, "sentinel.txt", "sentinel-v1\n")
	sentinelSHA := initBaselineGitRepo(t, sentinelDir, "", "sentinel-v1")

	sentinelGitDir := filepath.Join(sentinelDir, ".git")
	sentinelIndexPath := filepath.Join(sentinelGitDir, "index")
	sentinelConfigPath := filepath.Join(sentinelGitDir, "config")
	wantConfigBytes, err := os.ReadFile(sentinelConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	wantIndexBytes, err := os.ReadFile(sentinelIndexPath)
	if err != nil {
		t.Fatal(err)
	}

	poisonHooksDir := filepath.Join(t.TempDir(), "poison-hooks")
	writeBaselineRepoFile(t, poisonHooksDir, "pre-commit", "#!/bin/sh\necho poisoned-hook >&2\nexit 1\n")
	if err := os.Chmod(filepath.Join(poisonHooksDir, "pre-commit"), 0o755); err != nil {
		t.Fatal(err)
	}
	poisonGlobalCfg := filepath.Join(t.TempDir(), "poison.gitconfig")
	writeBaselineRepoFile(t, filepath.Dir(poisonGlobalCfg), filepath.Base(poisonGlobalCfg),
		"[commit]\n\tgpgsign = true\n[tag]\n\tgpgsign = true\n[core]\n\thookspath = "+poisonHooksDir+"\n")

	// Set caller overrides on an outer subtest scope so we can also assert exact
	// cleanup restoration (value vs unset) after the inner isolated subtest exits.
	var fixtureSHA string
	t.Run("poisoned_caller_env", func(t *testing.T) {
		t.Setenv("GIT_DIR", sentinelGitDir)
		t.Setenv("GIT_WORK_TREE", sentinelDir)
		t.Setenv("GIT_INDEX_FILE", sentinelIndexPath)
		t.Setenv("GIT_COMMON_DIR", sentinelGitDir)
		t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(sentinelGitDir, "objects"))
		t.Setenv("GIT_ALTERNATE_OBJECT_DIRECTORIES", filepath.Join(sentinelGitDir, "objects"))
		t.Setenv("GIT_NAMESPACE", "poison-ns")
		t.Setenv("GIT_PREFIX", "poison/")
		t.Setenv("GIT_CONFIG", sentinelConfigPath)
		t.Setenv("GIT_CONFIG_PARAMETERS", "'commit.gpgSign=true'")
		t.Setenv("GIT_CONFIG_COUNT", "1")
		t.Setenv("GIT_CONFIG_KEY_0", "commit.gpgSign")
		t.Setenv("GIT_CONFIG_VALUE_0", "true")
		t.Setenv("GIT_NO_REPLACE_OBJECTS", "1")
		t.Setenv("GIT_QUARANTINE_PATH", filepath.Join(sentinelGitDir, "objects"))
		t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(sentinelDir))
		t.Setenv("GIT_CONFIG_GLOBAL", poisonGlobalCfg)

		t.Run("isolated_fixture_lifecycle", func(t *testing.T) {
			repos := t.TempDir()
			fixtureDir := filepath.Join(repos, "mater")
			writeBaselineRepoFile(t, repos, "mater/go.mod", "module github.com/WillBeebe/mater\n\ngo 1.26.0\n")
			writeBaselineRepoFile(t, repos, "mater/mater.go", "package mater\n")
			fixtureSHA = initBaselineGitRepo(t, fixtureDir, "", "v0.4.0")
			if fixtureSHA == "" || fixtureSHA == sentinelSHA {
				t.Fatalf("unexpected fixtureSHA=%q (sentinel=%q)", fixtureSHA, sentinelSHA)
			}
			for _, k := range baselineRepoLocalGitEnvVars {
				if k == "GIT_TEMPLATE_DIR" {
					continue
				}
				if val, ok := os.LookupEnv(k); ok {
					t.Fatalf("expected %s to be unset after isolateBaselineGitEnv, got %q", k, val)
				}
			}
			if _, ok := os.LookupEnv("GIT_CONFIG_KEY_0"); ok {
				t.Fatal("expected GIT_CONFIG_KEY_0 to be unset")
			}

			rec := inspectRepo("mater", fixtureDir)
			if rec.HeadSHA != fixtureSHA || rec.ExactTag != "v0.4.0" || rec.DirtyCount != 0 {
				t.Fatalf("inspectRepo affected by poisoned env: %+v", rec)
			}
			if err := (sourcePin{Commit: fixtureSHA, Target: "v0.4.0"}).check(fixtureDir); err != nil {
				t.Fatalf("sourcePin.check affected by poisoned env: %v", err)
			}
			prof, err := buildCandidateProfile(repos, &candidateSpec{
				SchemaVersion: candidateProfileSchema,
				ProfileName:   "c00-git-env-sentinel",
				Repos:         []string{"mater"},
			}, "off", true, true)
			if err != nil {
				t.Fatalf("buildCandidateProfile affected by poisoned env: %v", err)
			}
			if len(prof.Repos) != 1 || prof.Repos[0].HeadSHA != fixtureSHA || prof.Repos[0].ExactTag != "v0.4.0" {
				t.Fatalf("unexpected buildCandidateProfile repo under poisoned env: %+v", prof.Repos)
			}
		})

		// Verify t.Setenv + os.Unsetenv restored outer caller values verbatim without empty strings.
		if got, ok := os.LookupEnv("GIT_DIR"); !ok || got != sentinelGitDir {
			t.Fatalf("GIT_DIR after cleanup = (%q, %v), want (%q, true)", got, ok, sentinelGitDir)
		}
		if got, ok := os.LookupEnv("GIT_INDEX_FILE"); !ok || got != sentinelIndexPath {
			t.Fatalf("GIT_INDEX_FILE after cleanup = (%q, %v), want (%q, true)", got, ok, sentinelIndexPath)
		}
		if got, ok := os.LookupEnv("GIT_CONFIG_KEY_0"); !ok || got != "commit.gpgSign" {
			t.Fatalf("GIT_CONFIG_KEY_0 after cleanup = (%q, %v), want (%q, true)", got, ok, "commit.gpgSign")
		}
	})

	// Verify sentinel repository HEAD, tags, status, config, and index stayed byte-for-byte unchanged.
	emptyHooks := t.TempDir()
	if gotHead := runBaselineGit(t, sentinelDir, emptyHooks, "rev-parse", "HEAD"); gotHead != sentinelSHA {
		t.Fatalf("sentinel HEAD mutated: got %s, want %s", gotHead, sentinelSHA)
	}
	if gotTags := runBaselineGit(t, sentinelDir, emptyHooks, "tag", "-l"); gotTags != "sentinel-v1" {
		t.Fatalf("sentinel tags mutated: got %q, want %q", gotTags, "sentinel-v1")
	}
	if gotStatus := runBaselineGit(t, sentinelDir, emptyHooks, "status", "--porcelain"); gotStatus != "" {
		t.Fatalf("sentinel status mutated: %q", gotStatus)
	}
	gotConfigBytes, err := os.ReadFile(sentinelConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotConfigBytes, wantConfigBytes) {
		t.Fatalf("sentinel .git/config mutated:\ngot:\n%s\nwant:\n%s", gotConfigBytes, wantConfigBytes)
	}
	gotIndexBytes, err := os.ReadFile(sentinelIndexPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotIndexBytes, wantIndexBytes) {
		t.Fatal("sentinel .git/index bytes mutated")
	}
}
