package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestIsExcludedWaveModule(t *testing.T) {
	tests := []struct {
		moduleDir       string
		includeExamples bool
		includeSite     bool
		want            bool
	}{
		{moduleDir: "", includeExamples: false, includeSite: false, want: false},
		{moduleDir: "sdk", includeExamples: false, includeSite: false, want: false},
		{moduleDir: "sitegen", includeExamples: false, includeSite: false, want: false},
		{moduleDir: "websites/docs", includeExamples: false, includeSite: false, want: false},
		{moduleDir: "site", includeExamples: false, includeSite: false, want: true},
		{moduleDir: "site", includeExamples: false, includeSite: true, want: false},
		{moduleDir: "nested/site", includeExamples: false, includeSite: false, want: true},
		{moduleDir: "nested/site", includeExamples: false, includeSite: true, want: false},
		{moduleDir: "sites", includeExamples: false, includeSite: false, want: true},
		{moduleDir: "sites", includeExamples: false, includeSite: true, want: false},
		{moduleDir: "sites/concordia", includeExamples: false, includeSite: false, want: true},
		{moduleDir: "sites/concordia", includeExamples: true, includeSite: false, want: true},
		{moduleDir: "sites/concordia", includeExamples: false, includeSite: true, want: false},
		{moduleDir: "nested/sites/speculum", includeExamples: false, includeSite: false, want: true},
		{moduleDir: "nested/sites/speculum", includeExamples: false, includeSite: true, want: false},
		{moduleDir: "examples/sites/demo", includeExamples: false, includeSite: true, want: true},
		{moduleDir: "examples/sites/demo", includeExamples: true, includeSite: false, want: true},
		{moduleDir: "examples/sites/demo", includeExamples: true, includeSite: true, want: false},
	}
	for _, tc := range tests {
		got := isExcludedWaveModule(tc.moduleDir, tc.includeExamples, tc.includeSite)
		if got != tc.want {
			t.Errorf("isExcludedWaveModule(%q, includeExamples=%v, includeSite=%v) = %v, want %v",
				tc.moduleDir, tc.includeExamples, tc.includeSite, got, tc.want)
		}
	}
}

func TestWavesExcludesSitesByDefault(t *testing.T) {
	root := t.TempDir()
	repos := filepath.Join(root, "repos")
	writeFakeModule(t, repos, "catena-docs/sites/concordia", "github.com/WillBeebe/catena-docs/sites/concordia", "1.26.0", nil, "replace example.com/local => ../")
	writeFakeModule(t, repos, "catena", "github.com/WillBeebe/catena", "1.26.0", nil, "")

	specPath := filepath.Join(root, "candidate-spec.json")
	spec := `{"schema_version":"catena.candidate-profile/1","profile_name":"sites-test","repos":["catena-docs","catena"]}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-format", "tsv", "-check"}, &buf); err != nil {
		t.Fatalf("waves default failed: %v\n%s", err, buf.String())
	}
	if strings.Contains(buf.String(), "catena-docs/sites/") {
		t.Fatalf("default waves output must omit catena-docs/sites/*:\n%s", buf.String())
	}

	buf.Reset()
	if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-include-site", "-allow-replace", "catena-docs/sites/concordia/go.mod", "-format", "tsv", "-check"}, &buf); err != nil {
		t.Fatalf("waves -include-site failed: %v\n%s", err, buf.String())
	}
	if !strings.Contains(buf.String(), "catena-docs/sites/concordia") {
		t.Fatalf("waves -include-site output missing catena-docs/sites/concordia:\n%s", buf.String())
	}
}

func TestWavesTopologicalOrderCycleAndReplace(t *testing.T) {
	root := t.TempDir()
	repos := filepath.Join(root, "repos")
	writeFakeModule(t, repos, "pgwire", "github.com/WillBeebe/pgwire", "1.26.0", nil, "")
	writeFakeModule(t, repos, "mater", "github.com/WillBeebe/mater", "1.26.0", []string{"github.com/WillBeebe/pgwire v0.1.0"}, "")
	writeFakeModule(t, repos, "mater/site", "github.com/WillBeebe/mater/site", "1.26.0", []string{"github.com/WillBeebe/mater v0.1.0"}, "replace github.com/WillBeebe/mater => ../")
	writeFakeModule(t, repos, "nectere/sdk", "github.com/WillBeebe/nectere/sdk", "1.26.0", nil, "")
	writeFakeModule(t, repos, "nectere", "github.com/WillBeebe/nectere/v2", "1.26.0", []string{
		"github.com/WillBeebe/mater v0.1.0",
		"github.com/WillBeebe/nectere/sdk v0.1.0",
	}, "")
	writeFakeModule(t, repos, "nectere-extensions", "github.com/WillBeebe/nectere-extensions", "1.26.0", []string{
		"github.com/WillBeebe/nectere/v2 v2.0.0",
		"github.com/WillBeebe/nectere/sdk v0.1.0",
	}, "")
	writeFakeModule(t, repos, "catena", "github.com/WillBeebe/catena", "1.26.0", nil, "")

	specPath := filepath.Join(root, "candidate-spec.json")
	spec := `{"schema_version":"catena.candidate-profile/1","profile_name":"test","repos":["pgwire","mater","nectere","nectere-extensions","catena"]}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	// Default excludes mater/site (so replace in mater/site does not fail -check).
	var buf bytes.Buffer
	if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-format", "tsv"}, &buf); err != nil {
		t.Fatalf("waves -format tsv failed: %v\n%s", err, buf.String())
	}
	if strings.Contains(buf.String(), "\t\t") {
		t.Fatalf("waves -format tsv must not emit consecutive empty tabs (bash IFS collapses them):\n%s", buf.String())
	}
	buf.Reset()
	if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-format", "json", "-check"}, &buf); err != nil {
		t.Fatalf("waves -check failed: %v\n%s", err, buf.String())
	}
	var plan wavePlan
	if err := json.Unmarshal(buf.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	wantWaves := [][]string{
		{"nectere/sdk", "pgwire"},
		{"mater"},
		{"nectere"},
		{"nectere-extensions"},
		{"catena"},
	}
	if len(plan.Waves) != len(wantWaves) {
		t.Fatalf("waves len = %d (%+v), want %d", len(plan.Waves), plan.Waves, len(wantWaves))
	}
	for i, want := range wantWaves {
		if !slices.Equal(plan.Waves[i].Modules, want) {
			t.Fatalf("wave %d = %v, want %v", i, plan.Waves[i].Modules, want)
		}
	}
	if !plan.Waves[4].IsHub {
		t.Fatalf("expected final catena wave to have is_hub=true")
	}

	// With -include-site, mater/site replace must fail unless -allow-replace is passed.
	if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-include-site", "-check"}, ioDiscard{}); err == nil || !strings.Contains(err.Error(), "disallowed replace") {
		t.Fatalf("expected disallowed replace error with -include-site, got %v", err)
	}
	if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-include-site", "-allow-replace", "mater/site/go.mod", "-check"}, ioDiscard{}); err != nil {
		t.Fatalf("expected -allow-replace to succeed, got %v", err)
	}

	// Cycle detection.
	cycRepos := filepath.Join(root, "cyc")
	writeFakeModule(t, cycRepos, "a", "github.com/WillBeebe/a", "1.26.0", []string{"github.com/WillBeebe/b v0.1.0"}, "")
	writeFakeModule(t, cycRepos, "b", "github.com/WillBeebe/b", "1.26.0", []string{"github.com/WillBeebe/a v0.1.0"}, "")
	cycSpec := filepath.Join(root, "cyc-spec.json")
	if err := os.WriteFile(cycSpec, []byte(`{"schema_version":"catena.candidate-profile/1","profile_name":"cyc","repos":["a","b"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"waves", "-repos", cycRepos, "-spec", cycSpec, "-check"}, ioDiscard{}); err == nil || !strings.Contains(err.Error(), "dependency cycle") {
		t.Fatalf("expected dependency cycle error, got %v", err)
	}
}

func TestWavesPathScopedCommitsAhead(t *testing.T) {
	root := t.TempDir()
	repos := filepath.Join(root, "repos")
	repoDir := filepath.Join(repos, "multi")
	writeFakeModule(t, repos, "multi", "github.com/WillBeebe/multi", "1.26.0", nil, "")
	writeFakeModule(t, repos, "multi/sub", "github.com/WillBeebe/multi/sub", "1.26.0", []string{"github.com/WillBeebe/multi v0.1.0"}, "")
	if err := os.WriteFile(filepath.Join(repoDir, "root.go"), []byte("package multi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repoDir, "sub", "sub.go"), []byte("package sub\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	gitRun := func(args ...string) {
		t.Helper()
		full := append([]string{"-C", repoDir, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)
		if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, out)
		}
	}
	gitRun("init", "-b", "main")
	gitRun("add", ".")
	gitRun("commit", "-m", "init")
	gitRun("tag", "v0.1.0")
	gitRun("tag", "sub/v0.1.0")

	// Commit only in sub/: root must remain ahead=0, sub ahead=1.
	if err := os.WriteFile(filepath.Join(repoDir, "sub", "sub.go"), []byte("package sub\n// change\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun("add", "sub/sub.go")
	gitRun("commit", "-m", "sub change")

	specPath := filepath.Join(root, "spec.json")
	if err := os.WriteFile(specPath, []byte(`{"schema_version":"catena.candidate-profile/1","profile_name":"multi","repos":["multi"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	checkAhead := func(wantRoot, wantSub int) {
		t.Helper()
		var buf bytes.Buffer
		if err := run([]string{"waves", "-repos", repos, "-spec", specPath, "-format", "json", "-check"}, &buf); err != nil {
			t.Fatalf("waves -check failed: %v\n%s", err, buf.String())
		}
		var plan wavePlan
		if err := json.Unmarshal(buf.Bytes(), &plan); err != nil {
			t.Fatal(err)
		}
		got := map[string]int{}
		for _, m := range plan.Modules {
			got[m.RelDir] = m.CommitsAhead
		}
		if got["multi"] != wantRoot || got["multi/sub"] != wantSub {
			t.Fatalf("ahead counts = %v, want multi=%d multi/sub=%d", got, wantRoot, wantSub)
		}
	}
	checkAhead(0, 1)

	// Tag sub/v0.2.0 and commit only in root: root ahead=1, sub ahead=0.
	gitRun("tag", "sub/v0.2.0")
	if err := os.WriteFile(filepath.Join(repoDir, "root.go"), []byte("package multi\n// change\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitRun("add", "root.go")
	gitRun("commit", "-m", "root change")
	checkAhead(1, 0)
}

func TestVerifyWaveAndCheckMainPinsScripts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell verification runs on Unix hosts")
	}
	repo := realRepoRoot(t)
	waveScript := filepath.Join(repo, "qualification", "verify-wave.sh")
	mainScript := filepath.Join(repo, "qualification", "check-main-pins.sh")
	for _, sc := range []string{waveScript, mainScript} {
		if out, err := exec.Command("bash", "-n", sc).CombinedOutput(); err != nil {
			t.Fatalf("bash -n %s failed: %v\n%s", sc, err, out)
		}
	}

	root := t.TempDir()
	// Verify check-main-pins.sh dry-run and real run on a clean temp repo.
	sampleRepo := filepath.Join(root, "sample")
	writeFakeModule(t, sampleRepo, ".", "example.com/sample", "1.26.0", nil, "")
	if err := os.WriteFile(filepath.Join(sampleRepo, "lib.go"), []byte("package sample\n\nfunc OK() bool { return true }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFakeModule(t, sampleRepo, "site", "example.com/sample/site", "1.26.0", nil, "replace example.com/sample => ../")

	if out, err := exec.Command("bash", mainScript, sampleRepo, "--dry-run").CombinedOutput(); err != nil || !strings.Contains(string(out), "Main-pin dry-run complete (1 module(s))") {
		t.Fatalf("check-main-pins.sh --dry-run failed: err=%v\n%s", err, out)
	}
	if out, err := exec.Command("bash", mainScript, sampleRepo).CombinedOutput(); err != nil || !strings.Contains(string(out), "PASS  go.mod") {
		t.Fatalf("check-main-pins.sh live sample failed: err=%v\n%s", err, out)
	}
	if out, err := exec.Command("bash", mainScript, sampleRepo, "--include-site").CombinedOutput(); err == nil || !strings.Contains(string(out), "replace directive") {
		t.Fatalf("check-main-pins.sh --include-site expected replace failure, got err=%v\n%s", err, out)
	}

	// Verify verify-wave.sh rejects invalid wave selector.
	if out, err := exec.Command("bash", waveScript, root, filepath.Join(root, "bad"), "notawave", "--dry-run").CombinedOutput(); err == nil {
		t.Fatalf("expected invalid wave failure, got ok:\n%s", out)
	}
}

func TestVerifyWaveFailClosed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell verification runs on Unix hosts")
	}
	repo := realRepoRoot(t)
	scriptBytes, err := os.ReadFile(filepath.Join(repo, "qualification", "verify-wave.sh"))
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	fakeRepo := filepath.Join(root, "catena")
	scriptDir := filepath.Join(fakeRepo, "qualification")
	if err := os.MkdirAll(scriptDir, 0o755); err != nil {
		t.Fatal(err)
	}
	waveScript := filepath.Join(scriptDir, "verify-wave.sh")
	if err := os.WriteFile(waveScript, scriptBytes, 0o755); err != nil {
		t.Fatal(err)
	}

	repos := filepath.Join(root, "repos")
	brokenDir := filepath.Join(repos, "broken")
	goodDir := filepath.Join(repos, "good")
	writeFakeModule(t, repos, "broken", "example.com/broken", "1.26.0", nil, "")
	if err := os.WriteFile(filepath.Join(brokenDir, "broken.go"), []byte("package broken\n\nfunc Bad() int { return \"nope\" }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFakeModule(t, repos, "good", "example.com/good", "1.26.0", nil, "")
	if err := os.WriteFile(filepath.Join(goodDir, "good.go"), []byte("package good\n\nfunc OK() bool { return true }\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Minimal stub for farisite waves so verify-wave.sh runs real go checks
	// against the temp broken and good modules without depending on external repos.
	writeFakeModule(t, fakeRepo, ".", "example.com/fake-catena", "1.26.0", nil, "")
	stubDir := filepath.Join(fakeRepo, "cmd", "farisite")
	if err := os.MkdirAll(stubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	stubSrc := fmt.Sprintf(`package main

import "fmt"

func main() {
	fmt.Printf("0\tfalse\tbroken\tbroken\t%%s\texample.com/broken\t-\t0\t0\t-\n", %q)
	fmt.Printf("0\tfalse\tgood\tgood\t%%s\texample.com/good\t-\t0\t0\t-\n", %q)
}
`, brokenDir, goodDir)
	if err := os.WriteFile(filepath.Join(stubDir, "main.go"), []byte(stubSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(root, "out")
	out, err := exec.Command("bash", waveScript, repos, outDir, "0", "--mode", "vet").CombinedOutput()
	if err == nil {
		t.Fatalf("expected verify-wave.sh to exit non-zero on failing module, got ok:\n%s", out)
	}
	summaryBytes, readErr := os.ReadFile(filepath.Join(outDir, "summary.txt"))
	if readErr != nil {
		t.Fatalf("read summary.txt: %v\ncombined output:\n%s", readErr, out)
	}
	summary := string(summaryBytes)
	for _, want := range []string{
		"FAIL  [W0] broken",
		"PASS  [W0] good",
		"Summary: passed=1 failed=1 matched=2",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("summary.txt missing %q:\n%s\ncombined output:\n%s", want, summary, out)
		}
	}
}
