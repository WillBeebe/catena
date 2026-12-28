package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func writeFakeModule(t *testing.T, root, rel, modPath, goVer string, requires []string, extra string) {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	sb.WriteString("module " + modPath + "\n\n")
	if goVer != "" {
		sb.WriteString("go " + goVer + "\n\n")
	}
	if len(requires) > 0 {
		sb.WriteString("require (\n")
		for _, r := range requires {
			sb.WriteString("\t" + r + "\n")
		}
		sb.WriteString(")\n")
	}
	if extra != "" {
		sb.WriteString(extra + "\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestProbePlanAndWorkGeneration(t *testing.T) {
	root := t.TempDir()
	repos := filepath.Join(root, "repos")
	writeFakeModule(t, repos, "base", "github.com/WillBeebe/base", "1.25.0", nil, "")
	writeFakeModule(t, repos, "mid", "github.com/WillBeebe/mid", "1.26.2", []string{"github.com/WillBeebe/base v0.1.0"}, "")
	writeFakeModule(t, repos, "other", "github.com/WillBeebe/other", "1.26.0", nil, "")
	writeFakeModule(t, repos, "consumer", "github.com/WillBeebe/consumer", "1.26.0", []string{"github.com/WillBeebe/mid v0.2.0"}, "")
	writeFakeModule(t, repos, "consumer/integration/ext", "github.com/WillBeebe/consumer/integration/ext", "1.26.0", []string{"github.com/WillBeebe/other v0.1.0"}, "")
	writeFakeModule(t, repos, "catena", "github.com/WillBeebe/catena", "1.26.0", nil, "")

	specPath := filepath.Join(root, "consumer-probes.json")
	spec := `{
  "schema_version": "catena.consumer-probes/1",
  "repos": ["base", "mid", "other", "consumer", "catena"],
  "suites": [
    {"id": "c-main", "repo": "consumer", "pattern": "./pkg"},
    {"id": "c-ext", "repo": "consumer", "module_dir": "integration/ext", "pattern": "./..."}
  ]
}`
	if err := os.WriteFile(specPath, []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}

	workAll := filepath.Join(root, "all.work")
	var buf bytes.Buffer
	if err := run([]string{"probe", "-repos", repos, "-spec", specPath, "-out-work", workAll, "-format", "json"}, &buf); err != nil {
		t.Fatalf("probe all failed: %v\n%s", err, buf.String())
	}
	var plan probePlan
	if err := json.Unmarshal(buf.Bytes(), &plan); err != nil {
		t.Fatalf("unmarshal probe plan: %v", err)
	}
	if plan.GoVersion != "1.26.2" {
		t.Fatalf("go_version = %q, want 1.26.2", plan.GoVersion)
	}
	if len(plan.Suites) != 2 {
		t.Fatalf("suites len = %d, want 2", len(plan.Suites))
	}
	rawWork, err := os.ReadFile(workAll)
	if err != nil {
		t.Fatal(err)
	}
	workStr := string(rawWork)
	if !strings.Contains(workStr, "go 1.26.2") {
		t.Fatalf("probe.work missing go 1.26.2:\n%s", workStr)
	}
	if strings.Contains(workStr, "replace") {
		t.Fatalf("probe.work must not contain replace:\n%s", workStr)
	}
	if strings.Contains(workStr, filepath.Join(repos, "catena")) {
		t.Fatalf("probe.work must exclude hub module catena:\n%s", workStr)
	}

	// Filter to provider=base (transitive consumer is c-main only; include-transitive defaults false).
	buf.Reset()
	if err := run([]string{"probe", "-repos", repos, "-spec", specPath, "-providers", "base", "-format", "json"}, &buf); err != nil {
		t.Fatalf("probe base failed: %v", err)
	}
	var pBase probePlan
	if err := json.Unmarshal(buf.Bytes(), &pBase); err != nil {
		t.Fatal(err)
	}
	if len(pBase.Suites) != 1 || pBase.Suites[0].ID != "c-main" {
		t.Fatalf("base suites = %+v, want [c-main]", pBase.Suites)
	}
	var useRels []string
	for _, u := range pBase.UseModules {
		useRels = append(useRels, u.RelDir)
	}
	if !slices.Equal(useRels, []string{"base", "consumer"}) {
		t.Fatalf("base use_modules (non-transitive) = %v, want [base consumer]", useRels)
	}

	// Unknown provider fails closed.
	if err := run([]string{"probe", "-repos", repos, "-spec", specPath, "-providers", "does-not-exist"}, ioDiscard{}); err == nil {
		t.Fatal("expected unknown provider failure")
	}

	// Clean git module already pinned at HEAD is omitted by default, kept with -include-clean.
	if !isCleanAndPinnedAtHead(waveModule{HeadSHA: "abcdef1234567890", ReleaseTag: "v3.11.0"}, []string{"v3.10.0", "v3.11.0"}) {
		t.Fatal("expected clean module at MVS max tag v3.11.0 to be skipped")
	}
	if isCleanAndPinnedAtHead(waveModule{HeadSHA: "abcdef1234567890", ReleaseTag: "v3.11.0", CommitsAhead: 1}, []string{"v3.11.0"}) {
		t.Fatal("expected module ahead of tag to be kept in probe.work")
	}
	if isCleanAndPinnedAtHead(waveModule{HeadSHA: "abcdef1234567890", ReleaseTag: "v3.11.0", DirtyCount: 1}, []string{"v3.11.0"}) {
		t.Fatal("expected dirty module to be kept in probe.work")
	}
	if isCleanAndPinnedAtHead(waveModule{HeadSHA: "abcdef1234567890", ReleaseTag: "v3.11.0"}, []string{"v3.10.0"}) {
		t.Fatal("expected module with stale pin v3.10.0 < v3.11.0 to be kept in probe.work")
	}
	if !isCleanAndPinnedAtHead(waveModule{HeadSHA: "e72e5df77944abcd"}, []string{"v0.0.0-20261225221110-e72e5df77944"}) {
		t.Fatal("expected clean untagged module matching pseudo-version HEAD to be skipped")
	}
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }

func TestVerifyConsumerProbesScriptSyntaxAndDryRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell verification runs on Unix hosts")
	}
	repo := realRepoRoot(t)
	script := filepath.Join(repo, "qualification", "verify-consumer-probes.sh")
	if out, err := exec.Command("bash", "-n", script).CombinedOutput(); err != nil {
		t.Fatalf("bash -n verify-consumer-probes.sh failed: %v\n%s", err, out)
	}

	root := t.TempDir()
	repos := filepath.Join(root, "repos")
	writeFakeModule(t, repos, "base", "github.com/WillBeebe/base", "1.26.0", nil, "")
	writeFakeModule(t, repos, "consumer", "github.com/WillBeebe/consumer", "1.26.0", []string{"github.com/WillBeebe/base v0.1.0"}, "")
	if err := os.MkdirAll(filepath.Join(repos, "consumer", "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	specPath := filepath.Join(root, "spec.json")
	if err := os.WriteFile(specPath, []byte(`{"schema_version":"catena.consumer-probes/1","repos":["base","consumer"],"suites":[{"id":"c","repo":"consumer","pattern":"./pkg"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	existing := filepath.Join(root, "existing")
	if err := os.MkdirAll(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("bash", script, repos, existing, "--spec", specPath, "--dry-run").CombinedOutput(); err == nil {
		t.Fatalf("expected existing out refusal, got ok:\n%s", out)
	}

	outDir := filepath.Join(root, "dry")
	cmd := exec.Command("bash", script, repos, outDir, "--spec", specPath, "--dry-run")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("verify-consumer-probes.sh --dry-run failed: %v\n%s", err, out)
	}
	s := string(out)
	for _, want := range []string{
		"use-only sibling dev probe — NOT published-pin compatibility!",
		"go 1.26.0",
		"suite c:",
		"Consumer probe dry-run complete.",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, s)
		}
	}
}
