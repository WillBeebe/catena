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
