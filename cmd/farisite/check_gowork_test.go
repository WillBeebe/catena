package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckGoWorkASTCases(t *testing.T) {
	dir := t.TempDir()
	helperSrc := `package sample

import "os"

func goEnvWith(goWork, goProxy string) []string {
	return append(os.Environ(), "GOWORK="+goWork, "GOPROXY="+goProxy)
}

func fixedOffEnv() []string {
	return append(os.Environ(), "GOWORK=off")
}
`
	if err := os.WriteFile(filepath.Join(dir, "helper.go"), []byte(helperSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	testSrc := `package sample

import (
	"context"
	"os"
	"os/exec"
	myexec "os/exec"
	"path/filepath"
	"testing"
)

func TestBadBareTempDir(t *testing.T) {
	cmd := exec.Command("go", "build", ".")
	cmd.Dir = t.TempDir()
	_, _ = cmd.CombinedOutput()
}

func TestBadJoinedTempDir(t *testing.T) {
	srcDir := filepath.Join(t.TempDir(), "src")
	cmd := myexec.CommandContext(context.Background(), "go", "test", "-count=1", ".")
	cmd.Dir = srcDir
	_ = cmd.Run()
}

func TestBadDashCChained(t *testing.T) {
	tmp := t.TempDir()
	_, _ = exec.Command("go", "-C", tmp, "build", ".").CombinedOutput()
}

func TestBadEmptyGoWork(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "gw-")
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = tmp
	cmd.Env = append(os.Environ(), "GOWORK=")
	_ = cmd.Run()
}

func TestBadCleanupDoesNotMaskOuter(t *testing.T) {
	tmp := t.TempDir()
	t.Cleanup(func() {
		c := exec.Command("go", "clean", "-modcache")
		c.Env = append(os.Environ(), "GOWORK=off")
		_ = c.Run()
	})
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = tmp
	_ = cmd.Run()
}

func TestBadAllowWithoutReason(t *testing.T) {
	tmp := t.TempDir()
	//gowork:allow
	cmd := exec.Command("go", "build", ".")
	cmd.Dir = tmp
	_ = cmd.Run()
}

func TestBadGoEnvWithEmpty(t *testing.T) {
	tmp := t.TempDir()
	cmd := exec.Command("go", "build", ".")
	cmd.Dir = tmp
	cmd.Env = goEnvWith("", "off")
	_ = cmd.Run()
}

func helperAlwaysTemp(t *testing.T, d string) {
	cmd := exec.Command("go", "build", ".")
	cmd.Dir = d
	_ = cmd.Run()
}

func TestCallsHelperAlwaysTemp(t *testing.T) {
	helperAlwaysTemp(t, t.TempDir())
}

func TestGoodInlineEnv(t *testing.T) {
	cmd := exec.Command("go", "build", ".")
	cmd.Dir = filepath.Join(t.TempDir(), "src")
	cmd.Env = append(os.Environ(), "GOWORK=off")
	_ = cmd.Run()
}

func TestGoodEnvSliceVar(t *testing.T) {
	cmdEnv := append(os.Environ(), "GOWORK=off", "GOPROXY=off")
	cmd := exec.Command("go", "list", "-deps", ".")
	cmd.Dir = t.TempDir()
	cmd.Env = cmdEnv
	_ = cmd.Run()
}

func TestGoodGoEnvWithOff(t *testing.T) {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = t.TempDir()
	cmd.Env = append(goEnvWith("off", "off"), "GOSUMDB=off")
	_ = cmd.Run()
}

func TestGoodFixedHelper(t *testing.T) {
	cmd := exec.Command("go", "build", ".")
	cmd.Dir = t.TempDir()
	cmd.Env = fixedOffEnv()
	_ = cmd.Run()
}

func TestGoodSetenvFlowsIntoSubtest(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Run("sub", func(t *testing.T) {
		cmd := exec.Command("go", "build", ".")
		cmd.Dir = t.TempDir()
		_ = cmd.Run()
	})
}

func TestGoodRepoRootDirWithTempOutput(t *testing.T) {
	repoRoot := "/some/repo"
	outBin := filepath.Join(t.TempDir(), "bin")
	cmd := exec.Command("go", "build", "-o", outBin, "./cmd/app")
	cmd.Dir = repoRoot
	_ = cmd.Run()
}

func TestGoodIgnoredSubcommands(t *testing.T) {
	tmp := t.TempDir()
	for _, sub := range []string{"env", "version", "clean"} {
		_ = sub
	}
	c1 := exec.Command("go", "env", "GOMODCACHE")
	c1.Dir = tmp
	_ = c1.Run()
	c2 := exec.Command("go", "version")
	c2.Dir = tmp
	_ = c2.Run()
}

func TestGoodAllowWithReason(t *testing.T) {
	tmp := t.TempDir()
	//gowork:allow intentionally tests go.work discovery
	cmd := exec.Command("go", "list", ".")
	cmd.Dir = tmp
	_ = cmd.Run()
}
`
	if err := os.WriteFile(filepath.Join(dir, "sample_test.go"), []byte(testSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	err := run([]string{"check-gowork", "-dir", dir, "-format", "json"}, &buf)
	if err == nil {
		t.Fatalf("expected check-gowork to fail, got ok:\n%s", buf.String())
	}
	var got []goWorkFinding
	if jerr := json.Unmarshal(buf.Bytes(), &got); jerr != nil {
		t.Fatalf("unmarshal json findings: %v\n%s", jerr, buf.String())
	}

	wantFuncs := map[string]bool{
		"TestBadBareTempDir":             true,
		"TestBadJoinedTempDir":           true,
		"TestBadDashCChained":            true,
		"TestBadEmptyGoWork":             true,
		"TestBadCleanupDoesNotMaskOuter": true,
		"TestBadAllowWithoutReason":      true,
		"TestBadGoEnvWithEmpty":          true,
		"helperAlwaysTemp":               true,
	}
	gotFuncs := map[string]bool{}
	for _, f := range got {
		gotFuncs[f.Func] = true
		if !wantFuncs[f.Func] {
			t.Errorf("unexpected finding: %+v", f)
		}
	}
	for fn := range wantFuncs {
		if !gotFuncs[fn] {
			t.Errorf("missing expected finding for %s (got=%+v)", fn, got)
		}
	}
}

func TestCheckGoWorkLiveCatenaClean(t *testing.T) {
	repo := realRepoRoot(t)
	var buf bytes.Buffer
	if err := run([]string{"check-gowork", "-dir", repo}, &buf); err != nil {
		t.Fatalf("check-gowork on catena failed: %v\n%s", err, buf.String())
	}
	if strings.TrimSpace(buf.String()) != "" {
		t.Fatalf("expected empty output on clean catena, got:\n%s", buf.String())
	}
}
