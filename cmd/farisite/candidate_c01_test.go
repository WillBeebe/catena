package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

func isolateC01GitEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "empty.gitconfig"))
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	for _, k := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT"} {
		if _, ok := os.LookupEnv(k); ok {
			t.Setenv(k, "")
			_ = os.Unsetenv(k)
		}
	}
}

func runGitC01(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=C01 Test",
		"GIT_AUTHOR_EMAIL=c01@example.invalid",
		"GIT_COMMITTER_NAME=C01 Test",
		"GIT_COMMITTER_EMAIL=c01@example.invalid",
		"GIT_AUTHOR_DATE=2026-12-27T00:00:00Z",
		"GIT_COMMITTER_DATE=2026-12-27T00:00:00Z",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initGitRepoC01(t *testing.T, dir, objFmt string, tags ...string) string {
	t.Helper()
	args := []string{"init", "-b", "main"}
	if objFmt != "" {
		args = append(args, "--object-format="+objFmt)
	}
	runGitC01(t, dir, args...)
	runGitC01(t, dir, "add", "-A")
	runGitC01(t, dir, "commit", "-m", "init")
	for _, tag := range tags {
		runGitC01(t, dir, "tag", tag)
	}
	return runGitC01(t, dir, "rev-parse", "HEAD")
}

func writeTextC01(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestC01ArchPolicyAllBoundaries(t *testing.T) {
	type tc struct {
		layer    string
		from     string
		to       string
		allowed  bool
		wantRule string
	}
	cases := []tc{
		// Preserved v1 rules.
		{"bogus", "a", "b", false, "invalid-layer"},
		{"module", "github.com/WillBeebe/ada", "github.com/WillBeebe/catena-labs", false, "runtime-to-labs"},
		{"module", "github.com/WillBeebe/nectere/sdk", "github.com/WillBeebe/nectere/v2", false, "sdk-to-host-internal"},
		{"test", "github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere/v2/internal/secret", false, "sdk-to-host-internal"},
		{"package", "github.com/WillBeebe/nectere/sdk/exthelper", "github.com/WillBeebe/nectere-extensions/helpers", false, "sdk-to-host-internal"},
		{"module", "github.com/WillBeebe/pgwire", "github.com/WillBeebe/mater", false, "pgwire-to-mater"},
		{"module", "github.com/WillBeebe/eventum", "github.com/WillBeebe/ada", false, "eventum-to-ada"},
		{"module", "github.com/WillBeebe/nectere/v2", "github.com/WillBeebe/nectere-extensions", false, "prod-host-to-extension-impl"},

		// Mater <-> Nexum & host combinations.
		{"package", "github.com/WillBeebe/nexum/v3/adapter", "github.com/WillBeebe/mater/effect", true, ""},
		{"module", "github.com/WillBeebe/nectere/v2", "github.com/WillBeebe/nexum/v3", true, ""},
		{"module", "github.com/WillBeebe/nectere/v2", "github.com/WillBeebe/mater", true, ""},
		{"module", "github.com/WillBeebe/mater", "github.com/WillBeebe/nexum/v3", false, "mater-to-nexum"},
		{"package", "github.com/WillBeebe/mater/effect", "github.com/WillBeebe/nexum/v3/adapter", false, "mater-to-nexum"},
		{"test", "github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/nexum/v3", false, "mater-to-nexum"},
		{"runtime", "mater", "nexum", false, "mater-to-nexum"},

		// Memoria root vs memoria/mater.
		{"module", "github.com/WillBeebe/memoria", "github.com/WillBeebe/mater", false, "memoria-root-to-mater"},
		{"package", "github.com/WillBeebe/memoria/bank", "github.com/WillBeebe/mater/memory", false, "memoria-root-to-mater"},
		{"runtime", "memoria", "mater", false, "memoria-root-to-mater"},
		{"module", "github.com/WillBeebe/memoria/mater", "github.com/WillBeebe/mater", true, ""},
		{"package", "github.com/WillBeebe/memoria/mater", "github.com/WillBeebe/mater/projection", true, ""},

		// Ada bridge vs Eventum.
		{"package", "github.com/WillBeebe/ada/adapters/eventum", "github.com/WillBeebe/eventum/reviewwatch", true, ""},

		// Distinct integration-test module for extension compat.
		{"module", "github.com/WillBeebe/nectere/v2/integration/extcompat", "github.com/WillBeebe/nectere-extensions", true, ""},
		{"test", "github.com/WillBeebe/nectere/v2/integration/extcompat", "github.com/WillBeebe/nectere/sdk/exthelper", true, ""},

		// Compiler independence.
		{"package", "github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/fari/wire/fari5app", false, "mater-to-compiler"},
		{"module", "github.com/WillBeebe/fari/wire", "github.com/WillBeebe/mater", false, "compiler-to-mater"},

		// Mater module constraints.
		{"module", "github.com/WillBeebe/mater", "github.com/WillBeebe/pgwire", true, ""},
		{"module", "github.com/WillBeebe/mater", "github.com/WillBeebe/pgwire/driver", false, "mater-pure-to-storage-or-driver"},
		{"module", "github.com/WillBeebe/mater", "modernc.org/sqlite", false, "mater-pure-to-storage-or-driver"},
		{"module", "github.com/WillBeebe/mater", "github.com/WillBeebe/nectere/v2", false, "mater-to-host"},
		{"module", "github.com/WillBeebe/mater", "google.golang.org/grpc", false, "mater-pure-to-network"},
		{"module", "github.com/WillBeebe/mater", "example.com/unreviewed", false, "mater-module-disallowed-require"},

		// Mater checkpoint exact production boundary vs test scope.
		{"package", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas", true, ""},
		{"package", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/internal/faricas", true, ""},
		{"package", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/wal", false, "mater-checkpoint-storage-boundary"},
		{"package", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/pg", false, "mater-checkpoint-storage-boundary"},
		{"package", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/mem", false, "mater-checkpoint-storage-boundary"},
		{"package", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/rpc", false, "mater-checkpoint-storage-boundary"},
		{"package", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/driver", false, "mater-checkpoint-storage-boundary"},
		{"package", "github.com/WillBeebe/mater/checkpoint", "database/sql", false, "mater-checkpoint-storage-boundary"},
		{"package", "github.com/WillBeebe/mater/checkpoint", "net/http", false, "mater-checkpoint-to-network"},
		{"test", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/mem", true, ""},
		{"test", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/wal", true, ""},
		{"test", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/pg", true, ""},
		{"test", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/auth", true, ""},
		{"test", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/cas/rpc", false, "mater-checkpoint-storage-boundary"},
		{"test", "github.com/WillBeebe/mater/checkpoint", "github.com/WillBeebe/pgwire/driver", false, "mater-checkpoint-storage-boundary"},
		{"test", "github.com/WillBeebe/mater/checkpoint", "database/sql", false, "mater-checkpoint-storage-boundary"},
		{"test", "github.com/WillBeebe/mater/contracttest", "github.com/WillBeebe/pgwire/cas", true, ""},
		{"test", "github.com/WillBeebe/mater/contracttest", "github.com/WillBeebe/pgwire/cas/wal", false, "mater-checkpoint-storage-boundary"},

		// Mater runtime handoff boundary.
		{"runtime", "mater", "pgwire", true, ""},
		{"runtime", "mater/checkpoint", "pgwire/cas", true, ""},
		{"runtime", "mater", "github.com/WillBeebe/pgwire/driver", false, "mater-pure-to-storage-or-driver"},
		{"runtime", "github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/pgwire/cas", false, "mater-pure-to-storage-or-driver"},
		{"runtime", "mater", "modernc.org/sqlite", false, "mater-pure-to-storage-or-driver"},

		// Mater internal package layering.
		{"package", "github.com/WillBeebe/mater/graph", "github.com/WillBeebe/mater", false, "mater-graph-to-mater"},
		{"package", "github.com/WillBeebe/mater", "github.com/WillBeebe/mater/kernel", false, "mater-root-to-kernel"},
		{"package", "github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/mater/graph", true, ""},
		{"package", "github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/mater", true, ""},
		{"package", "github.com/WillBeebe/mater/budget", "github.com/WillBeebe/mater/effect/faripolicy", true, ""},
		{"package", "github.com/WillBeebe/mater/budget", "github.com/WillBeebe/mater", false, "mater-budget-boundary"},
		{"package", "github.com/WillBeebe/mater/obligation", "github.com/WillBeebe/mater/effect", true, ""},
		{"package", "github.com/WillBeebe/mater/obligation", "github.com/WillBeebe/mater", false, "mater-obligation-boundary"},
		{"package", "github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/mater/checkpoint", false, "mater-pure-to-checkpoint"},
		{"package", "github.com/WillBeebe/mater", "github.com/WillBeebe/mater/contracttest", false, "mater-pure-to-contracttest"},
	}

	// All 12 pure Mater packages must reject storage, driver, network, host, and compiler in package layer.
	purePkgs := []string{
		"github.com/WillBeebe/mater",
		"github.com/WillBeebe/mater/activity",
		"github.com/WillBeebe/mater/budget",
		"github.com/WillBeebe/mater/decision",
		"github.com/WillBeebe/mater/durable",
		"github.com/WillBeebe/mater/effect",
		"github.com/WillBeebe/mater/graph",
		"github.com/WillBeebe/mater/kernel",
		"github.com/WillBeebe/mater/memory",
		"github.com/WillBeebe/mater/obligation",
		"github.com/WillBeebe/mater/projection",
		"github.com/WillBeebe/mater/taskpoll",
	}
	for _, p := range purePkgs {
		cases = append(cases,
			tc{"package", p, "github.com/WillBeebe/pgwire/cas", false, "mater-pure-to-storage-or-driver"},
			tc{"package", p, "database/sql", false, "mater-pure-to-storage-or-driver"},
			tc{"package", p, "modernc.org/sqlite", false, "mater-pure-to-storage-or-driver"},
			tc{"package", p, "net", false, "mater-pure-to-network"},
			tc{"package", p, "net/http", false, "mater-pure-to-network"},
			tc{"package", p, "github.com/WillBeebe/ada", false, "mater-to-host"},
			tc{"package", p, "github.com/WillBeebe/fari/wire", false, "mater-to-compiler"},
			tc{"test", p, "github.com/WillBeebe/pgwire/cas/wal", false, "mater-pure-to-storage-or-driver"},
			tc{"test", p, "net/http", false, "mater-pure-to-network"},
		)
	}

	for _, c := range cases {
		v, err := archpolicy.TryArchpolicyCheckEdge(c.layer, c.from, c.to)
		if err != nil {
			t.Fatalf("TryArchpolicyCheckEdge(%s, %s -> %s): %v", c.layer, c.from, c.to, err)
		}
		if v.Allowed != c.allowed || v.RuleId != c.wantRule {
			t.Errorf("[%s] %s -> %s: got allowed=%v rule=%q (%s), want allowed=%v rule=%q",
				c.layer, c.from, c.to, v.Allowed, v.RuleId, v.Reason, c.allowed, c.wantRule)
		}
	}

	// Direct import rule for mater/obligation -> time.
	v, err := archpolicy.TryArchpolicyCheckDirectImport("package", "github.com/WillBeebe/mater/obligation", "time")
	if err != nil || v.Allowed || v.RuleId != "mater-obligation-direct-time" {
		t.Fatalf("obligation direct time package = %+v err=%v, want mater-obligation-direct-time", v, err)
	}
	v, err = archpolicy.TryArchpolicyCheckDirectImport("test", "github.com/WillBeebe/mater/obligation", "time")
	if err != nil || !v.Allowed {
		t.Fatalf("obligation direct time test = %+v err=%v, want allowed", v, err)
	}

	// Exact-instant expiry semantics.
	if g, err := archpolicy.TryArchpolicyCheckExpiry(false, 100, 0, 50, 0); err != nil || !g.Allowed {
		t.Fatalf("no expiry = %+v err=%v", g, err)
	}
	if g, err := archpolicy.TryArchpolicyCheckExpiry(true, 100, 999999999, 101, 0); err != nil || !g.Allowed {
		t.Fatalf("1ns before expiry = %+v err=%v", g, err)
	}
	if g, err := archpolicy.TryArchpolicyCheckExpiry(true, 101, 0, 101, 0); err != nil || g.Allowed || g.RuleId != "evidence-expired" {
		t.Fatalf("exact expiry instant = %+v err=%v, want evidence-expired", g, err)
	}
	if g, err := archpolicy.TryArchpolicyCheckExpiry(true, 101, 1, 101, 0); err != nil || g.Allowed || g.RuleId != "evidence-expired" {
		t.Fatalf("1ns after expiry = %+v err=%v, want evidence-expired", g, err)
	}

	// Layer & relation validators.
	for _, ok := range []string{"pure_prod", "provider", "test", "runtime"} {
		if got, err := archpolicy.TryArchpolicyIsValidTargetLayer(ok); err != nil || !got {
			t.Errorf("layer %q = %v err=%v, want true", ok, got, err)
		}
	}
	if got, err := archpolicy.TryArchpolicyIsValidTargetLayer("binary"); err != nil || got {
		t.Errorf("layer binary = %v err=%v, want false", got, err)
	}
	for _, ok := range []string{"compile", "test", "generated", "runtime", "evidence"} {
		if got, err := archpolicy.TryArchpolicyIsValidRelation(ok); err != nil || !got {
			t.Errorf("relation %q = %v err=%v, want true", ok, got, err)
		}
	}
	if got, err := archpolicy.TryArchpolicyIsValidRelation("magic"); err != nil || got {
		t.Errorf("relation magic = %v err=%v, want false", got, err)
	}

	// Module replace gate decisions in Fari.
	if g, err := archpolicy.TryArchpolicyCheckModuleReplace(true, false, false); err != nil || g.Allowed || g.RuleId != "local-replace-in-release" {
		t.Fatalf("local replace = %+v err=%v, want local-replace-in-release", g, err)
	}
	if g, err := archpolicy.TryArchpolicyCheckModuleReplace(false, true, false); err != nil || g.Allowed || g.RuleId != "unreviewed-module-replace" {
		t.Fatalf("unreviewed pinned replace = %+v err=%v, want unreviewed-module-replace", g, err)
	}
	if g, err := archpolicy.TryArchpolicyCheckModuleReplace(false, true, true); err != nil || !g.Allowed {
		t.Fatalf("reviewed pinned replace = %+v err=%v, want allowed", g, err)
	}
	if g, err := archpolicy.TryArchpolicyCheckModuleReplace(false, false, false); err != nil || !g.Allowed {
		t.Fatalf("non-pinned versioned replace = %+v err=%v, want allowed", g, err)
	}
}

func buildCleanSyntheticWorkspace(t *testing.T) (reposDir, specPath, expPath, fariSrcSHA string) {
	t.Helper()
	isolateC01GitEnv(t)
	root := t.TempDir()
	reposDir = filepath.Join(root, "repos")

	fariSrc := "fari 5\nexport application sample\n"
	fariSrcSHA = sha256Hex([]byte(fariSrc))
	writeTextC01(t, filepath.Join(reposDir, "mater/go.mod"), "module github.com/WillBeebe/mater\n\ngo 1.26.0\n")
	writeTextC01(t, filepath.Join(reposDir, "mater/mater.go"), "package mater\nfunc OK() bool { return true }\n")
	writeTextC01(t, filepath.Join(reposDir, "mater/mater_test.go"), "package mater\nimport \"testing\"\nfunc TestOK(t *testing.T) {}\n")
	writeTextC01(t, filepath.Join(reposDir, "mater/graph/graph.go"), "package graph\nfunc ID() string { return \"g\" }\n")
	writeTextC01(t, filepath.Join(reposDir, "mater/kernel/kernel.go"), "package kernel\nimport (\n\t\"github.com/WillBeebe/mater\"\n\t\"github.com/WillBeebe/mater/graph\"\n)\nfunc Run() bool { return mater.OK() && graph.ID() != \"\" }\n")
	writeTextC01(t, filepath.Join(reposDir, "mater/obligation/ob.go"), "package obligation\nfunc Hold() bool { return true }\n")
	writeTextC01(t, filepath.Join(reposDir, "mater/policy/sample.fari"), fariSrc)
	sampleGen := "// Code generated by fari5app/emitgo. DO NOT EDIT.\npackage gen\nconst FariSourceDigest = \"" + fariSrcSHA + "\"\n"
	sampleGenSHA := sha256Hex([]byte(sampleGen))
	writeTextC01(t, filepath.Join(reposDir, "mater/internal/gen/sample_gen.go"), sampleGen)
	writeTextC01(t, filepath.Join(reposDir, "mater/evidence/ok.txt"), "verified-evidence\n")
	initGitRepoC01(t, filepath.Join(reposDir, "mater"), "sha1", "v0.5.0")

	writeTextC01(t, filepath.Join(reposDir, "eventum/go.mod"), "module github.com/WillBeebe/eventum\n\ngo 1.26.0\n")
	writeTextC01(t, filepath.Join(reposDir, "eventum/trigger/t.go"), "package trigger\nfunc Wake() {}\n")
	initGitRepoC01(t, filepath.Join(reposDir, "eventum"), "sha256", "v0.5.0")

	writeTextC01(t, filepath.Join(reposDir, "fari/wire/go.mod"), "module github.com/WillBeebe/fari/wire\n\ngo 1.26.0\n")
	writeTextC01(t, filepath.Join(reposDir, "fari/wire/emit/e.go"), "package emit\nfunc Emit() {}\n")
	initGitRepoC01(t, filepath.Join(reposDir, "fari"), "sha1", "wire/v0.1.0", "wire/v0.2.0", "wire/v5.2.0")

	writeTextC01(t, filepath.Join(reposDir, "nectere/extensions.lock.json"), `{"index_sha256":"idx1","packages":[{"name":"w","version":"1.0.0","manifest_sha256":"m1"}]}`)
	writeTextC01(t, filepath.Join(reposDir, "nectere/models.lock.json"), `{"schema_version":1,"models":[{"embed_path":"a.f32","sha256":"abc","bytes":12,"model_version":"bootstrap-v1"}]}`)
	initGitRepoC01(t, filepath.Join(reposDir, "nectere"), "sha1", "v2.7.0")

	realRepo := realRepoRoot(t)
	apSrcRaw, err := os.ReadFile(filepath.Join(realRepo, "cmd/farisite/archpolicy/archpolicy.fari"))
	if err != nil {
		t.Fatal(err)
	}
	apGenRaw, err := os.ReadFile(filepath.Join(realRepo, "cmd/farisite/archpolicy/archpolicy_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	apGenSHA := sha256Hex(apGenRaw)
	writeTextC01(t, filepath.Join(reposDir, "catena/cmd/farisite/archpolicy/archpolicy.fari"), string(apSrcRaw))
	writeTextC01(t, filepath.Join(reposDir, "catena/cmd/farisite/archpolicy/archpolicy_gen.go"), string(apGenRaw))
	initGitRepoC01(t, filepath.Join(reposDir, "catena"), "sha1", "v1.3.0")

	evSHA := sha256Hex([]byte("verified-evidence\n"))
	handoffs := []runtimeHandoff{{ID: "mater-pgwire-cas", From: "mater", To: "pgwire", Protocol: "pgwire-cas-store", ProtocolVersion: "v1", DecisionOwner: "host", Status: "candidate"}}

	targets := []kernelTargetSpec{
		{ID: "mater-root", Repo: "mater", Layer: "pure_prod", Pattern: ".", ExpectedPackages: []string{"github.com/WillBeebe/mater"}, HandoffOwner: "mater"},
		{ID: "mater-root-test", Repo: "mater", Layer: "test", Pattern: ".", ExpectedPackages: []string{"github.com/WillBeebe/mater"}, HandoffOwner: "mater"},
		{ID: "mater-graph", Repo: "mater", Layer: "pure_prod", Pattern: "./graph", ExpectedPackages: []string{"github.com/WillBeebe/mater/graph"}, HandoffOwner: "mater"},
		{ID: "mater-kernel", Repo: "mater", Layer: "pure_prod", Pattern: "./kernel", ExpectedPackages: []string{"github.com/WillBeebe/mater/kernel"}, HandoffOwner: "mater"},
		{ID: "mater-obligation", Repo: "mater", Layer: "pure_prod", Pattern: "./obligation", ExpectedPackages: []string{"github.com/WillBeebe/mater/obligation"}, HandoffOwner: "mater"},
		{ID: "eventum-trigger", Repo: "eventum", Layer: "provider", Pattern: "./trigger", ExpectedPackages: []string{"github.com/WillBeebe/eventum/trigger"}, HandoffOwner: "eventum"},
		{ID: "fari-emit", Repo: "fari", ModuleDir: "wire", Layer: "provider", Pattern: "./emit", ExpectedPackages: []string{"github.com/WillBeebe/fari/wire/emit"}, HandoffOwner: "fari"},
		{ID: "rt-cas", Repo: "mater", Layer: "runtime", Pattern: "mater-pgwire-cas", ExpectedPackages: []string{"mater-pgwire-cas"}, HandoffOwner: "host"},
	}
	spec := kernelProfileSpec{
		SchemaVersion:   kernelSpecSchema,
		ProfileName:     "synth-clean",
		Repos:           []string{"catena", "mater", "eventum", "fari", "nectere"},
		RequiredTargets: targets,
		RuntimeHandoffs: handoffs,
		Evidence:        []evidenceSpec{{ID: "ev-ok", Kind: "fixture", Repo: "mater", Path: "evidence/ok.txt", Owner: "mater", ExpiresAt: "2026-12-30T00:00:00Z", RequiredFor: []string{"gate-a"}}},
		HelperLocks:     []helperLockSpec{{Repo: "nectere", Path: "extensions.lock.json"}, {Repo: "nectere", Path: "models.lock.json"}},
		PolicyPins: []policyPinSpec{
			{ID: "archpolicy", Kind: "archpolicy", Repo: "catena", Path: "cmd/farisite/archpolicy/archpolicy.fari", GeneratedPath: "cmd/farisite/archpolicy/archpolicy_gen.go", Owner: "catena"},
			{ID: "sample-policy", Kind: "fari_source", Repo: "mater", Path: "policy/sample.fari", Owner: "mater"},
		},
	}
	exp := kernelExpectation{
		SchemaVersion:    kernelExpectationSchema,
		ProfileName:      "synth-clean-exp",
		RequiredRepos:    []string{"catena", "mater", "eventum", "fari", "nectere"},
		RequiredTargets:  targets,
		RequiredEdges:    []requiredEdgeSpec{{Layer: "package", From: "github.com/WillBeebe/mater/kernel", To: "github.com/WillBeebe/mater/graph"}, {Layer: "runtime", From: "mater", To: "pgwire"}},
		RequiredEvidence: []evidenceSpec{{ID: "ev-ok", Kind: "fixture", Repo: "mater", Path: "evidence/ok.txt", Owner: "mater", ExpiresAt: "2026-12-30T00:00:00Z", ExpectedSHA256: evSHA, RequiredFor: []string{"gate-a"}}},
		ExpectedPolicyPins: []policyPinSpec{
			{ID: "sample-policy", Kind: "fari_source", Repo: "mater", Path: "policy/sample.fari", Owner: "mater", ExpectedSHA256: fariSrcSHA},
			{ID: "archpolicy", Kind: "archpolicy", Repo: "catena", Path: "cmd/farisite/archpolicy/archpolicy.fari", GeneratedPath: "cmd/farisite/archpolicy/archpolicy_gen.go", Owner: "catena", ExpectedSHA256: archpolicy.FariSourceDigest, ExpectedGeneratedSHA256: apGenSHA, ExpectedInterfaceDigest: archpolicy.FariInterfaceDigest, ExpectedPlanDigest: archpolicy.FariPlanDigest},
		},
		ExpectedGeneratedOutputs: []expectedGeneratedOutput{
			{Repo: "catena", Path: "cmd/farisite/archpolicy/archpolicy_gen.go", ExpectedSHA256: apGenSHA, ExpectedSourceSHA256: archpolicy.FariSourceDigest, SourcePaths: []string{"cmd/farisite/archpolicy/archpolicy.fari"}, Owner: "catena"},
			{Repo: "mater", Path: "internal/gen/sample_gen.go", ExpectedSHA256: sampleGenSHA, ExpectedSourceSHA256: fariSrcSHA, SourcePaths: []string{"policy/sample.fari"}, Owner: "mater"},
		},
		RuntimeHandoffs:        handoffs,
		RequireModuleChecksums: true,
	}
	specPath = filepath.Join(root, "spec.json")
	expPath = filepath.Join(root, "exp.json")
	writeJSONFixture(t, specPath, spec)
	writeJSONFixture(t, expPath, exp)
	return reposDir, specPath, expPath, fariSrcSHA
}

func TestC01CompleteCandidatePositiveAndDeterminism(t *testing.T) {
	reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
	outDir := t.TempDir()
	out1 := filepath.Join(outDir, "p1.json")
	out2 := filepath.Join(outDir, "p2.json")

	if err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-out", out1, "-check"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("clean synthetic complete check failed: %v", err)
	}
	if err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-28T06:00:00Z", "-out", out2, "-check"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("second run failed: %v", err)
	}

	var p1, p2 kernelQualificationProfile
	b1, _ := os.ReadFile(out1)
	b2, _ := os.ReadFile(out2)
	if err := decodeStrictJSON(b1, &p1); err != nil {
		t.Fatal(err)
	}
	if err := decodeStrictJSON(b2, &p2); err != nil {
		t.Fatal(err)
	}
	if p1.StructuralSHA256 == "" || p1.StructuralSHA256 != p2.StructuralSHA256 {
		t.Fatalf("structural_sha256 drifted across timestamps: %q vs %q", p1.StructuralSHA256, p2.StructuralSHA256)
	}
	if p1.EvaluatedAt == p2.EvaluatedAt {
		t.Fatalf("expected different evaluated_at timestamps")
	}
	if p1.Promotion == nil || !p1.Promotion.Allowed || p1.Promotion.BlockerCount != 0 {
		t.Fatalf("unexpected promotion verdict: %+v", p1.Promotion)
	}
	if p1.CaseCounts.Known || p1.CaseCounts.Pass != nil || p1.CaseCounts.Fail != nil || p1.CaseCounts.Skip != nil {
		t.Fatalf("expected unknown case_counts, got %+v", p1.CaseCounts)
	}
	// Check eventum SHA-256 64-char revision preserved.
	var sawEventum, sawWireTag, sawModels, sawExt, sawGen bool
	for _, r := range p1.Repos {
		if r.Name == "eventum" && r.ObjectFormat == "sha256" && len(r.HeadSHA) == 64 && r.Clean {
			sawEventum = true
		}
	}
	for _, m := range p1.Modules {
		if m.Module == "github.com/WillBeebe/fari/wire" {
			if m.ReleaseTag != "wire/v0.2.0" {
				t.Fatalf("fari/wire release_tag = %q, want wire/v0.2.0", m.ReleaseTag)
			}
			sawWireTag = true
		}
	}
	for _, hl := range p1.HelperLocks {
		if hl.Path == "models.lock.json" && hl.Kind == "models" && hl.ModelCount == 1 {
			sawModels = true
		}
		if hl.Path == "extensions.lock.json" && hl.Kind == "extensions" && hl.PackageCount == 1 {
			sawExt = true
		}
	}
	for _, g := range p1.GeneratedSources {
		if g.Path == "internal/gen/sample_gen.go" && g.SourceStatus == "matched" && g.VerifiedSourcePath == "policy/sample.fari" {
			sawGen = true
		}
	}
	if !sawEventum || !sawWireTag || !sawModels || !sawExt || !sawGen {
		t.Fatalf("missing expected measured fields: eventum=%v wireTag=%v models=%v ext=%v gen=%v", sawEventum, sawWireTag, sawModels, sawExt, sawGen)
	}

	// Re-evaluating saved profile via -in succeeds with matching structural digest.
	out3 := filepath.Join(outDir, "p3.json")
	if err := run([]string{"candidate", "-complete", "-in", out1, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-out", out3, "-check"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("re-eval via -in failed: %v", err)
	}
}

func assertHasBlocker(t *testing.T, err error, wantRule string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing blocker [%s], got nil", wantRule)
	}
	if !strings.Contains(err.Error(), wantRule) {
		t.Fatalf("expected error containing %q, got:\n%v", wantRule, err)
	}
}

func TestC01CompleteCandidateRealGoListNegativeControls(t *testing.T) {
	t.Run("transitive_stdlib_net_and_direct_time", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		writeTextC01(t, filepath.Join(reposDir, "mater/kernel/internal/helper/h.go"), "package helper\nimport _ \"net/http\"\nfunc H() {}\n")
		writeTextC01(t, filepath.Join(reposDir, "mater/kernel/kernel.go"), "package kernel\nimport (\n\t\"github.com/WillBeebe/mater\"\n\t\"github.com/WillBeebe/mater/graph\"\n\t\"github.com/WillBeebe/mater/kernel/internal/helper\"\n)\nfunc Run() bool { helper.H(); return mater.OK() && graph.ID() != \"\" }\n")
		writeTextC01(t, filepath.Join(reposDir, "mater/obligation/ob.go"), "package obligation\nimport \"time\"\nfunc Now() time.Time { return time.Now() }\n")
		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "mater-pure-to-network")
		assertHasBlocker(t, err, "mater-obligation-direct-time")
		assertHasBlocker(t, err, "dirty-source-tree")
	})

	t.Run("tampered_generated_digest", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		writeTextC01(t, filepath.Join(reposDir, "mater/internal/gen/sample_gen.go"), "// Code generated by fari5app/emitgo. DO NOT EDIT.\npackage gen\nconst FariSourceDigest = \""+strings.Repeat("0", 64)+"\"\n")
		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "unverified-generated-code")
	})

	t.Run("skipped_no_deps_and_no_gen_and_gowork", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-no-deps", "-no-gen", "-gowork", "/tmp/fake.work", "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "skipped-dependency-expansion")
		assertHasBlocker(t, err, "skipped-generated-scan")
		assertHasBlocker(t, err, "gowork-enabled-in-release")
	})

	t.Run("missing_nested_module_and_missing_repo_and_local_replace", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		if err := os.Remove(filepath.Join(reposDir, "fari/wire/go.mod")); err != nil {
			t.Fatal(err)
		}
		if err := os.RemoveAll(filepath.Join(reposDir, "eventum")); err != nil {
			t.Fatal(err)
		}
		writeTextC01(t, filepath.Join(reposDir, "mater/sub/go.mod"), "module github.com/WillBeebe/mater/sub\n\ngo 1.26.0\nrequire github.com/WillBeebe/mater v0.1.0\nreplace github.com/WillBeebe/mater => ../\n")
		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "missing-required-module")
		assertHasBlocker(t, err, "missing-required-repo")
		assertHasBlocker(t, err, "local-replace-in-release")
	})
}

func TestC01CompleteCandidatePromotionGatesDistinctFailures(t *testing.T) {
	reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
	baseOut := filepath.Join(t.TempDir(), "base.json")
	if err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-out", baseOut, "-check"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	baseRaw, _ := os.ReadFile(baseOut)
	loadBase := func() kernelQualificationProfile {
		var p kernelQualificationProfile
		if err := decodeStrictJSON(baseRaw, &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	runWith := func(mutate func(*kernelQualificationProfile), now string) error {
		p := loadBase()
		mutate(&p)
		in := filepath.Join(t.TempDir(), "in.json")
		writeJSONFixture(t, in, p)
		return run([]string{"candidate", "-complete", "-in", in, "-expectation", expPath, "-now", now, "-check"}, &bytes.Buffer{})
	}
	resign := func(p *kernelQualificationProfile) {
		p.ComputedStructuralSHA = ""
		p.Promotion = nil
		d, err := computeKernelProfileDigest(p)
		if err != nil {
			t.Fatal(err)
		}
		p.StructuralSHA256 = d
	}

	// Exact-instant evidence expiry (expires_at = 2026-12-30T00:00:00Z).
	if err := runWith(func(*kernelQualificationProfile) {}, "2026-12-29T23:59:59.999999999Z"); err != nil {
		t.Fatalf("1ns before expiry should pass, got: %v", err)
	}
	assertHasBlocker(t, runWith(func(*kernelQualificationProfile) {}, "2026-12-30T00:00:00Z"), "evidence-expired")
	assertHasBlocker(t, runWith(func(*kernelQualificationProfile) {}, "2026-12-30T00:00:00.000000001Z"), "evidence-expired")

	// Missing required target & forged completeness.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Targets = p.Targets[1:]
		p.ClaimedComplete = true
		resign(p)
	}, "2026-12-27T12:00:00Z"), "missing-required-target")
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Targets = p.Targets[1:]
		p.ClaimedComplete = true
		resign(p)
	}, "2026-12-27T12:00:00Z"), "forged-complete-profile")

	// Tampered structural_sha256.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Repos[0].HeadSHA = strings.Repeat("f", 40)
	}, "2026-12-27T12:00:00Z"), "structural-digest-mismatch")

	// Profile cannot downgrade required evidence or target to optional or extend expiry.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Evidence[0].Required = false
		resign(p)
	}, "2026-12-27T12:00:00Z"), "forged-complete-profile")
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Targets[0].Required = false
		resign(p)
	}, "2026-12-27T12:00:00Z"), "forged-complete-profile")
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Evidence[0].ExpiresAt = "2030-01-01T00:00:00Z"
		resign(p)
	}, "2026-12-27T12:00:00Z"), "forged-complete-profile")

	// Missing required evidence.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Evidence = nil
		resign(p)
	}, "2026-12-27T12:00:00Z"), "missing-required-evidence")

	// Missing expected package.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Targets[0].ExpandedPackages = []string{"github.com/WillBeebe/other"}
		resign(p)
	}, "2026-12-27T12:00:00Z"), "missing-expected-package")

	// Duplicate target identity.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Targets = append(p.Targets, p.Targets[0])
		resign(p)
	}, "2026-12-27T12:00:00Z"), "duplicate-target-identity")

	// Unobserved required edge.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.RuntimeHandoffs = nil
		resign(p)
	}, "2026-12-27T12:00:00Z"), "unobserved-required-edge")

	// Policy pin mismatch.
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		for i := range p.PolicyPins {
			if p.PolicyPins[i].ID == "sample-policy" {
				p.PolicyPins[i].SHA256 = strings.Repeat("1", 64)
			}
		}
		resign(p)
	}, "2026-12-27T12:00:00Z"), "policy-pin-mismatch")

	// Dependency pin mismatch & missing module checksum on a required module.
	var exp kernelExpectation
	expRaw, _ := os.ReadFile(expPath)
	_ = decodeStrictJSON(expRaw, &exp)
	exp.ExpectedModulePins = []modulePinExpectation{{Module: "github.com/WillBeebe/mater", ExpectedVersion: "v0.5.0"}}
	expPinPath := filepath.Join(t.TempDir(), "exp-pin.json")
	writeJSONFixture(t, expPinPath, exp)
	pPin := loadBase()
	pPin.Modules = append(pPin.Modules, kernelModuleRecord{
		Repo: "eventum", GoModPath: "eventum/go.mod", Module: "github.com/WillBeebe/eventum",
		Requires: []modRequire{{Module: "github.com/WillBeebe/mater", Version: "v0.4.0"}},
		SelectedModules: []selectedModule{
			{Path: "github.com/WillBeebe/eventum", Main: true},
			{Path: "github.com/WillBeebe/mater", Version: "v0.4.0"},
			{Path: "example.com/pruned-unimported", Version: "v1.0.0", Indirect: true},
		},
	})
	resign(&pPin)
	inPin := filepath.Join(t.TempDir(), "in-pin.json")
	writeJSONFixture(t, inPin, pPin)
	pinErr := run([]string{"candidate", "-complete", "-in", inPin, "-expectation", expPinPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
	assertHasBlocker(t, pinErr, "dependency-pin-mismatch")
	assertHasBlocker(t, pinErr, "missing-module-checksum")
	if strings.Contains(pinErr.Error(), "pruned-unimported") {
		t.Fatalf("pruned unimported transitive module should not be flagged as missing-module-checksum: %v", pinErr)
	}

	// Planned unavailable blocks promotion.
	exp.PlannedUnavailable = []plannedTargetSpec{{Repo: "nectere", Layer: "test", Pattern: "./internal/exttest", Ticket: "S03", Reason: "unmerged"}}
	expPlanPath := filepath.Join(t.TempDir(), "exp-plan.json")
	writeJSONFixture(t, expPlanPath, exp)
	assertHasBlocker(t, run([]string{"candidate", "-complete", "-in", baseOut, "-expectation", expPlanPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{}), "planned-target-unavailable")

	// Empty expansion & reverse forbidden edges & SDK test-only leak (cannot waive module check).
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Targets[0].Status = "empty"
		p.Targets[0].ExpandedPackages = nil
		resign(p)
	}, "2026-12-27T12:00:00Z"), "empty-pattern-expansion")
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Packages.Prod = append(p.Packages.Prod, kernelPackageDeps{
			Repo: "mater", Layer: "pure_prod", Pattern: ".", ImportPath: "github.com/WillBeebe/mater/effect",
			Deps: []string{"github.com/WillBeebe/nexum/v3/adapter"},
		})
		resign(p)
	}, "2026-12-27T12:00:00Z"), "mater-to-nexum")
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Modules = append(p.Modules, kernelModuleRecord{
			Repo: "memoria", GoModPath: "memoria/go.mod", Module: "github.com/WillBeebe/memoria",
			Requires: []modRequire{{Module: "github.com/WillBeebe/mater", Version: "v0.5.0"}},
		})
		resign(p)
	}, "2026-12-27T12:00:00Z"), "memoria-root-to-mater")
	assertHasBlocker(t, runWith(func(p *kernelQualificationProfile) {
		p.Packages.Prod = append(p.Packages.Prod, kernelPackageDeps{
			Repo: "nectere", ModuleDir: "sdk", Layer: "provider", Pattern: "./exthelper",
			ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper",
		})
		p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
			Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
			ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
			Deps:         []string{"github.com/WillBeebe/nectere/v2/internal/secret"},
			TestOnlyDeps: []string{"github.com/WillBeebe/nectere/v2/internal/secret"},
		})
		resign(p)
	}, "2026-12-27T12:00:00Z"), "sdk-to-host-internal")

	// Strict decoding & guard rejections.
	tmp := t.TempDir()
	unknownJSON := filepath.Join(tmp, "unknown.json")
	writeTextC01(t, unknownJSON, `{"schema_version":"catena.kernel-qualification-profile/1","bogus_field":1}`)
	if err := run([]string{"candidate", "-complete", "-in", unknownJSON, "-expectation", expPath, "-check"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected unknown field rejection")
	}
	dupKeyJSON := filepath.Join(tmp, "dup.json")
	writeTextC01(t, dupKeyJSON, `{"schema_version":"catena.kernel-qualification-profile/1","schema_version":"catena.kernel-qualification-profile/1"}`)
	if err := run([]string{"candidate", "-complete", "-in", dupKeyJSON, "-expectation", expPath, "-check"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected duplicate JSON key rejection")
	}
	if err := run([]string{"candidate", "-complete", "-in", baseOut, "-check"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected refusal without -expectation")
	}
	if err := run([]string{"candidate", "-complete", "-in", baseOut, "-expectation", baseOut, "-check"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected refusal when expectation equals candidate profile")
	}
	if err := run([]string{"candidate", "-complete=false", "-in", baseOut}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected refusal for -complete=false")
	}
	histRes := filepath.Join(tmp, "qualification", "results", "old.json")
	writeTextC01(t, histRes, "preserve")
	if err := run([]string{"candidate", "-complete", "-in", baseOut, "-expectation", expPath, "-out", histRes}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected refusal for qualification/results output")
	}
	if got, _ := os.ReadFile(histRes); string(got) != "preserve" {
		t.Fatal("historical qualification result was overwritten")
	}
}

func TestC01SpecAndExpectationValidationRejectsMalformed(t *testing.T) {
	// Duplicate target identity.
	badExp := kernelExpectation{
		SchemaVersion: kernelExpectationSchema,
		ProfileName:   "bad",
		RequiredTargets: []kernelTargetSpec{
			{Repo: "mater", Layer: "pure_prod", Pattern: ".", ExpectedPackages: []string{"github.com/WillBeebe/mater"}, HandoffOwner: "mater"},
			{Repo: "mater", Layer: "pure_prod", Pattern: ".", ExpectedPackages: []string{"github.com/WillBeebe/mater"}, HandoffOwner: "mater"},
		},
	}
	if err := validateKernelExpectation(&badExp); err == nil || !strings.Contains(err.Error(), "duplicate target identity") {
		t.Fatalf("expected duplicate target identity error, got %v", err)
	}
	// Empty expected_packages for required target.
	badExp.RequiredTargets = []kernelTargetSpec{{Repo: "mater", Layer: "pure_prod", Pattern: ".", HandoffOwner: "mater"}}
	if err := validateKernelExpectation(&badExp); err == nil || !strings.Contains(err.Error(), "expected_packages") {
		t.Fatalf("expected empty expected_packages error, got %v", err)
	}
	// Unsupported layer.
	badExp.RequiredTargets = []kernelTargetSpec{{Repo: "mater", Layer: "binary", Pattern: ".", ExpectedPackages: []string{"x"}, HandoffOwner: "mater"}}
	if err := validateKernelExpectation(&badExp); err == nil || !strings.Contains(err.Error(), "unsupported layer") {
		t.Fatalf("expected unsupported layer error, got %v", err)
	}
}

func TestC01AtomicWriteAndVisibilityInvariant(t *testing.T) {
	reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
	dir := t.TempDir()
	out := filepath.Join(dir, "profile.json")
	writeTextC01(t, out, "SENTINEL")

	// Failure before visibility point (missing -expectation) leaves prior file intact and zero temp files.
	if err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-out", out, "-check"}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected error without -expectation")
	}
	if got, _ := os.ReadFile(out); string(got) != "SENTINEL" {
		t.Fatalf("prior file mutated on pre-write failure: %q", string(got))
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("unexpected stray temp files: %d", len(entries))
	}

	// Failure after visibility point (policy gate failure) atomically writes complete JSON before returning error.
	err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-30T00:00:00Z", "-out", out, "-check"}, &bytes.Buffer{})
	assertHasBlocker(t, err, "evidence-expired")
	raw, _ := os.ReadFile(out)
	var prof kernelQualificationProfile
	if derr := decodeStrictJSON(raw, &prof); derr != nil {
		t.Fatalf("written profile on gate failure is not valid JSON: %v", derr)
	}
	if prof.Promotion == nil || prof.Promotion.Allowed || prof.Promotion.BlockerCount == 0 {
		t.Fatalf("expected blocked promotion recorded in output file: %+v", prof.Promotion)
	}
	entries, _ = os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("unexpected stray temp files after atomic replace: %d", len(entries))
	}

	// writeFileAtomic error during rename (target is a directory) cleans up temp file.
	dirTarget := filepath.Join(dir, "subdir")
	if err := os.Mkdir(dirTarget, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(dirTarget, []byte("x"), 0o644); err == nil {
		t.Fatal("expected rename error over directory")
	}
	entries, _ = os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp.") {
			t.Fatalf("stray temp file left behind: %s", e.Name())
		}
	}
}

func TestC01WorkspaceLockDeterminismAndDryRunDrift(t *testing.T) {
	reposDir, specPath, _, _ := buildCleanSyntheticWorkspace(t)
	outDir := t.TempDir()
	lock1 := filepath.Join(outDir, "lock1.json")
	lock2 := filepath.Join(outDir, "lock2.json")

	if err := run([]string{"candidate", "lock", "-repos", reposDir, "-spec", specPath, "-out", lock1}, &bytes.Buffer{}); err != nil {
		t.Fatalf("lock 1 failed: %v", err)
	}
	if err := run([]string{"candidate", "lock", "-repos", reposDir, "-spec", specPath, "-out", lock2}, &bytes.Buffer{}); err != nil {
		t.Fatalf("lock 2 failed: %v", err)
	}
	b1, _ := os.ReadFile(lock1)
	b2, _ := os.ReadFile(lock2)
	if !bytes.Equal(b1, b2) {
		t.Fatal("workspace lock is not byte-for-byte deterministic across runs")
	}

	// Dry-run drift when unchanged passes.
	var driftBuf bytes.Buffer
	if err := run([]string{"candidate", "lock", "-repos", reposDir, "-spec", specPath, "-lock", lock1, "-check"}, &driftBuf); err != nil {
		t.Fatalf("expected clean drift check, got: %v", err)
	}

	// Modify tracked file and commit, plus leave an untracked file; drift must report without mutating working tree.
	materDir := filepath.Join(reposDir, "mater")
	writeTextC01(t, filepath.Join(materDir, "policy/sample.fari"), "fari 5\nexport application sample_v2\n")
	headAfter := runGitC01(t, materDir, "rev-parse", "HEAD")
	_ = headAfter
	runGitC01(t, materDir, "add", "policy/sample.fari")
	runGitC01(t, materDir, "commit", "-m", "update policy")
	newHead := runGitC01(t, materDir, "rev-parse", "HEAD")
	untracked := filepath.Join(materDir, "keep-me.tmp")
	writeTextC01(t, untracked, "do-not-delete")

	driftPath := filepath.Join(outDir, "drift.json")
	if err := run([]string{"candidate", "lock", "-repos", reposDir, "-spec", specPath, "-lock", lock1, "-check", "-out", driftPath}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected drift error after policy change")
	}
	var drift workspaceLockDrift
	rawDrift, _ := os.ReadFile(driftPath)
	if err := decodeStrictJSON(rawDrift, &drift); err != nil {
		t.Fatal(err)
	}
	if drift.Clean || !drift.DryRun || drift.DriftCount == 0 {
		t.Fatalf("unexpected drift report: %+v", drift)
	}
	if runGitC01(t, materDir, "rev-parse", "HEAD") != newHead {
		t.Fatal("lock -check mutated repository HEAD")
	}
	if got, _ := os.ReadFile(untracked); string(got) != "do-not-delete" {
		t.Fatal("lock -check removed or altered untracked file")
	}
}

func TestC01ImpactExitCriteriaAndEdgeCases(t *testing.T) {
	base := workspaceLock{
		SchemaVersion: workspaceLockSchema,
		ProfileName:   "impact-test",
		GoWork:        "off",
		GoProxy:       "off",
		Components: []lockComponent{
			{ID: "policy:reducer", Kind: "policy", Repo: "mater", Owner: "mater", PolicyDigests: []namedDigest{{ID: "reducer-pin", SHA256: strings.Repeat("a", 64)}}},
			{ID: "artifact:compiled", Kind: "generated", Repo: "mater", Owner: "mater", Relations: []lockRelation{{Kind: "generated", Provider: "policy:reducer", Reason: "emitted from reducer policy"}}},
			{ID: "graph:turnloop", Kind: "target", Layer: "provider", Repo: "nectere", Owner: "nectere", Relations: []lockRelation{{Kind: "compile", Provider: "artifact:compiled", Reason: "imports compiled reducer"}}},
			{ID: "suite:replay", Kind: "suite", Layer: "test", Repo: "nectere", Owner: "nectere", Relations: []lockRelation{{Kind: "test", Provider: "graph:turnloop", Reason: "replays turnloop graph"}}},
			{ID: "evidence:qual", Kind: "evidence", Repo: "catena", Owner: "catena", EvidenceDeps: []string{"suite:replay"}},
			// Independent branch.
			{ID: "policy:other", Kind: "policy", Repo: "other", Owner: "other", PolicyDigests: []namedDigest{{ID: "other-pin", SHA256: strings.Repeat("c", 64)}}},
			{ID: "graph:other", Kind: "target", Layer: "provider", Repo: "other", Owner: "other", Relations: []lockRelation{{Kind: "compile", Provider: "policy:other"}}},
			{ID: "suite:other", Kind: "suite", Layer: "test", Repo: "other", Owner: "other", Relations: []lockRelation{{Kind: "test", Provider: "graph:other"}}},
		},
	}
	head := base
	head.Components = append([]lockComponent{}, base.Components...)
	head.Components[0].PolicyDigests = []namedDigest{{ID: "reducer-pin", SHA256: strings.Repeat("b", 64)}}

	tmp := t.TempDir()
	bPath := filepath.Join(tmp, "base.json")
	hPath := filepath.Join(tmp, "head.json")
	pPath := filepath.Join(tmp, "plan.json")
	writeJSONFixture(t, bPath, base)
	writeJSONFixture(t, hPath, head)

	if err := run([]string{"candidate", "impact", "-base", bPath, "-head", hPath, "-out", pPath}, &bytes.Buffer{}); err != nil {
		t.Fatalf("impact failed: %v", err)
	}
	var plan impactPlan
	raw, _ := os.ReadFile(pPath)
	if err := decodeStrictJSON(raw, &plan); err != nil {
		t.Fatal(err)
	}
	if len(plan.Seeds) != 1 || plan.Seeds[0].ComponentID != "policy:reducer" || !slices.Equal(plan.Seeds[0].Fields, []string{"policy_digests:reducer-pin"}) {
		t.Fatalf("unexpected seeds: %+v", plan.Seeds)
	}
	wantAffected := []string{"artifact:compiled", "evidence:qual", "graph:turnloop", "policy:reducer", "suite:replay"}
	wantUnaffected := []string{"graph:other", "policy:other", "suite:other"}
	if !slices.Equal(plan.AffectedComponents, wantAffected) {
		t.Fatalf("affected=%v want %v", plan.AffectedComponents, wantAffected)
	}
	if !slices.Equal(plan.UnaffectedComponents, wantUnaffected) {
		t.Fatalf("unaffected=%v want %v", plan.UnaffectedComponents, wantUnaffected)
	}
	if plan.HasBlockedSteps {
		t.Fatalf("unexpected blocked steps: %+v", plan.Steps)
	}
	orderOf := map[string]int{}
	reasonKinds := map[string][]string{}
	for _, s := range plan.Steps {
		orderOf[s.StepID] = s.Order
		for _, r := range s.Reasons {
			reasonKinds[s.StepID] = append(reasonKinds[s.StepID], r.Kind)
		}
	}
	if !(orderOf["policy:reducer"] < orderOf["artifact:compiled"] && orderOf["artifact:compiled"] < orderOf["graph:turnloop"] && orderOf["graph:turnloop"] < orderOf["suite:replay"]) {
		t.Fatalf("provider builds not ordered before dependent tests: %+v", orderOf)
	}
	if !slices.Contains(reasonKinds["artifact:compiled"], "generated") || !slices.Contains(reasonKinds["graph:turnloop"], "compile") || !slices.Contains(reasonKinds["suite:replay"], "test") || !slices.Contains(reasonKinds["evidence:qual"], "evidence") {
		t.Fatalf("missing retained edge reasons: %+v", reasonKinds)
	}

	// Removed provider still invalidates old consumers even when consumer drops its relation in head.
	remBase := workspaceLock{
		SchemaVersion: workspaceLockSchema,
		ProfileName:   "rem",
		Components: []lockComponent{
			{ID: "prov:old", Kind: "target", Owner: "mater", SourceRevision: "111"},
			{ID: "cons:app", Kind: "target", Owner: "nectere", Relations: []lockRelation{{Kind: "compile", Provider: "prov:old", Reason: "imports old"}}},
		},
	}
	remHead := workspaceLock{
		SchemaVersion: workspaceLockSchema,
		ProfileName:   "rem",
		Components: []lockComponent{
			{ID: "cons:app", Kind: "target", Owner: "nectere"},
		},
	}
	remPlan, err := computeImpactPlan(&remBase, &remHead)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(remPlan.AffectedComponents, "cons:app") {
		t.Fatalf("removed provider did not invalidate old consumer: %+v", remPlan.AffectedComponents)
	}

	// Mutual runtime handoffs -> single coordinated test group, NOT a compile cycle.
	rtBase := workspaceLock{
		SchemaVersion: workspaceLockSchema,
		ProfileName:   "rt",
		Components: []lockComponent{
			{ID: "svc:ada", Kind: "runtime_handoff", Layer: "runtime", Owner: "ada", SourceRevision: "a1", Relations: []lockRelation{{Kind: "runtime", Provider: "svc:nectere", Reason: "dual-veto"}}},
			{ID: "svc:nectere", Kind: "runtime_handoff", Layer: "runtime", Owner: "nectere", SourceRevision: "n1", Relations: []lockRelation{{Kind: "runtime", Provider: "svc:ada", Reason: "dual-veto"}}},
		},
	}
	rtHead := rtBase
	rtHead.Components = append([]lockComponent{}, rtBase.Components...)
	rtHead.Components[0].SourceRevision = "a2"
	rtPlan, err := computeImpactPlan(&rtBase, &rtHead)
	if err != nil {
		t.Fatal(err)
	}
	if len(rtPlan.CoordinatedGroups) != 1 || !slices.Equal(rtPlan.CoordinatedGroups[0], []string{"svc:ada", "svc:nectere"}) {
		t.Fatalf("expected one coordinated runtime group, got %+v", rtPlan.CoordinatedGroups)
	}
	if len(rtPlan.CompileCycles) != 0 {
		t.Fatalf("mutual runtime handoff wrongly flagged as compile cycle: %+v", rtPlan.CompileCycles)
	}
	if len(rtPlan.Steps) != 1 || rtPlan.Steps[0].Kind != "coordinated_runtime_group" || rtPlan.Steps[0].Action != "coordinated_test" {
		t.Fatalf("unexpected coordinated step: %+v", rtPlan.Steps)
	}

	// Missing ownership yields a blocked step.
	ownHead := rtHead
	ownHead.Components = append([]lockComponent{}, rtHead.Components...)
	ownHead.Components[1].Owner = ""
	ownPlan, err := computeImpactPlan(&rtBase, &ownHead)
	if err != nil {
		t.Fatal(err)
	}
	if !ownPlan.HasBlockedSteps || ownPlan.BlockedCount != 1 || ownPlan.Steps[0].Status != "blocked" {
		t.Fatalf("expected blocked step on missing owner, got %+v", ownPlan.Steps)
	}

	// Genuine compile cycle is reported separately and blocked without looping.
	cycBase := workspaceLock{
		SchemaVersion: workspaceLockSchema,
		ProfileName:   "cyc",
		Components: []lockComponent{
			{ID: "pkg:a", Kind: "target", Owner: "m", SourceRevision: "1", Relations: []lockRelation{{Kind: "compile", Provider: "pkg:b"}}},
			{ID: "pkg:b", Kind: "target", Owner: "m", SourceRevision: "1", Relations: []lockRelation{{Kind: "compile", Provider: "pkg:a"}}},
		},
	}
	cycHead := cycBase
	cycHead.Components = append([]lockComponent{}, cycBase.Components...)
	cycHead.Components[0].SourceRevision = "2"
	cycPlan, err := computeImpactPlan(&cycBase, &cycHead)
	if err != nil {
		t.Fatal(err)
	}
	if len(cycPlan.CompileCycles) != 1 || len(cycPlan.CoordinatedGroups) != 0 || !cycPlan.HasBlockedSteps {
		t.Fatalf("expected 1 compile cycle, 0 runtime groups, blocked steps; got %+v", cycPlan)
	}

	// Unsupported relation kind and duplicate component IDs rejected.
	badRel := filepath.Join(tmp, "badrel.json")
	writeJSONFixture(t, badRel, workspaceLock{
		SchemaVersion: workspaceLockSchema,
		ProfileName:   "badrel",
		Components:    []lockComponent{{ID: "a", Kind: "target", Relations: []lockRelation{{Kind: "bogus", Provider: "b"}}}},
	})
	if err := run([]string{"candidate", "impact", "-base", badRel, "-head", badRel}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected rejection for unsupported relation kind")
	}
	dupComp := filepath.Join(tmp, "dupcomp.json")
	writeJSONFixture(t, dupComp, workspaceLock{
		SchemaVersion: workspaceLockSchema,
		ProfileName:   "dupcomp",
		Components:    []lockComponent{{ID: "a", Kind: "target"}, {ID: "a", Kind: "target"}},
	})
	if err := run([]string{"candidate", "impact", "-base", dupComp, "-head", dupComp}, &bytes.Buffer{}); err == nil {
		t.Fatal("expected rejection for duplicate component ID")
	}
}

func TestC01TrackedKernelSpecAndExpectationValid(t *testing.T) {
	repo := realRepoRoot(t)
	specRaw, err := os.ReadFile(filepath.Join(repo, "qualification", "kernel-profile-spec.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec kernelProfileSpec
	if err := decodeStrictJSON(specRaw, &spec); err != nil {
		t.Fatalf("kernel-profile-spec.json: %v", err)
	}
	if err := validateKernelSpec(&spec); err != nil {
		t.Fatalf("kernel-profile-spec.json invalid: %v", err)
	}
	expRaw, err := os.ReadFile(filepath.Join(repo, "qualification", "kernel-expectation.json"))
	if err != nil {
		t.Fatal(err)
	}
	var exp kernelExpectation
	if err := decodeStrictJSON(expRaw, &exp); err != nil {
		t.Fatalf("kernel-expectation.json: %v", err)
	}
	if err := validateKernelExpectation(&exp); err != nil {
		t.Fatalf("kernel-expectation.json invalid: %v", err)
	}
	var sawAP bool
	for _, pp := range exp.ExpectedPolicyPins {
		if pp.ID == "archpolicy" {
			sawAP = true
			if pp.ExpectedSHA256 != archpolicy.FariSourceDigest || pp.ExpectedInterfaceDigest != archpolicy.FariInterfaceDigest || pp.ExpectedPlanDigest != archpolicy.FariPlanDigest {
				t.Fatalf("kernel-expectation.json archpolicy pin mismatch:\n got  src=%s iface=%s plan=%s\n want src=%s iface=%s plan=%s",
					pp.ExpectedSHA256, pp.ExpectedInterfaceDigest, pp.ExpectedPlanDigest,
					archpolicy.FariSourceDigest, archpolicy.FariInterfaceDigest, archpolicy.FariPlanDigest)
			}
			genRaw, gerr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(pp.GeneratedPath)))
			if gerr != nil {
				t.Fatal(gerr)
			}
			if sha256Hex(genRaw) != pp.ExpectedGeneratedSHA256 {
				t.Fatalf("kernel-expectation.json expected_generated_sha256=%s want %s", pp.ExpectedGeneratedSHA256, sha256Hex(genRaw))
			}
		}
	}
	if !sawAP {
		t.Fatal("kernel-expectation.json missing archpolicy expected_policy_pins entry")
	}
	var sawAPGen bool
	for _, eg := range exp.ExpectedGeneratedOutputs {
		if eg.Repo != "catena" {
			continue
		}
		if eg.Path == "cmd/farisite/archpolicy/archpolicy_gen.go" {
			sawAPGen = true
		}
		genRaw, gerr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(eg.Path)))
		if gerr != nil {
			t.Fatal(gerr)
		}
		if sha256Hex(genRaw) != eg.ExpectedSHA256 {
			t.Fatalf("expected_generated_outputs %s expected_sha256=%s want %s", eg.Path, eg.ExpectedSHA256, sha256Hex(genRaw))
		}
		if len(eg.SourcePaths) == 1 {
			srcRaw, serr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(eg.SourcePaths[0])))
			if serr != nil {
				t.Fatal(serr)
			}
			if sha256Hex(srcRaw) != eg.ExpectedSourceSHA256 {
				t.Fatalf("expected_generated_outputs %s expected_source_sha256=%s want %s", eg.Path, eg.ExpectedSourceSHA256, sha256Hex(srcRaw))
			}
		}
	}
	if !sawAPGen {
		t.Fatal("kernel-expectation.json missing archpolicy expected_generated_outputs entry")
	}
	for _, re := range exp.RequiredEvidence {
		if re.Repo != "catena" {
			continue
		}
		if !isHexSHA256(re.ExpectedSHA256) {
			t.Fatalf("required_evidence %s missing expected_sha256", re.ID)
		}
		raw, rerr := os.ReadFile(filepath.Join(repo, filepath.FromSlash(re.Path)))
		if rerr != nil {
			t.Fatal(rerr)
		}
		if sha256Hex(raw) != re.ExpectedSHA256 {
			t.Fatalf("required_evidence %s expected_sha256=%s want %s", re.ID, re.ExpectedSHA256, sha256Hex(raw))
		}
	}
	if !slices.Equal(spec.RuntimeHandoffs, exp.RuntimeHandoffs) {
		t.Fatalf("spec and expectation runtime_handoffs diverged")
	}
}

func TestC01SubstitutedEvidenceAndDifferingCheckoutPolicy(t *testing.T) {
	loadSpec := func(t *testing.T, p string) kernelProfileSpec {
		t.Helper()
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var s kernelProfileSpec
		if err := decodeStrictJSON(raw, &s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	t.Run("cli_remove_evidence_and_point_at_decoy_file", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		materDir := filepath.Join(reposDir, "mater")
		if err := os.Remove(filepath.Join(materDir, "evidence/ok.txt")); err != nil {
			t.Fatal(err)
		}
		writeTextC01(t, filepath.Join(materDir, "decoy.json"), `{"decoy":true}`)
		runGitC01(t, materDir, "add", "-A")
		runGitC01(t, materDir, "commit", "-m", "replace evidence with decoy")

		spec := loadSpec(t, specPath)
		spec.Evidence[0].Path = "decoy.json"
		spec.Evidence[0].Kind = "other"
		spec.Evidence[0].Owner = "rogue"
		spec.Evidence[0].RequiredFor = []string{"other-gate"}
		badSpec := filepath.Join(t.TempDir(), "spec-decoy.json")
		writeJSONFixture(t, badSpec, spec)

		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", badSpec, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "evidence-metadata-mismatch")
		assertHasBlocker(t, err, "missing-required-evidence")
		assertHasBlocker(t, err, "evidence-digest-mismatch")
	})

	t.Run("cli_in_place_evidence_content_substitution", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		materDir := filepath.Join(reposDir, "mater")
		writeTextC01(t, filepath.Join(materDir, "evidence/ok.txt"), "tampered-evidence\n")
		runGitC01(t, materDir, "add", "-A")
		runGitC01(t, materDir, "commit", "-m", "tamper evidence content")

		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "evidence-digest-mismatch")
	})

	t.Run("cli_target_owner_and_handoff_owner_mismatch", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		spec := loadSpec(t, specPath)
		spec.RequiredTargets[0].HandoffOwner = "impostor"
		spec.RuntimeHandoffs[0].DecisionOwner = "impostor"
		badSpec := filepath.Join(t.TempDir(), "spec-owner.json")
		writeJSONFixture(t, badSpec, spec)

		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", badSpec, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "owner-mismatch")
		assertHasBlocker(t, err, "runtime-handoff-mismatch")
	})

	t.Run("cli_differing_catena_checkout_archpolicy", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		catenaDir := filepath.Join(reposDir, "catena")
		oldSrc := "fari 5\nexport application archpolicy\n// older checkout\n"
		oldSrcSHA := sha256Hex([]byte(oldSrc))
		oldIface := strings.Repeat("a", 64)
		oldPlan := strings.Repeat("b", 64)
		oldGen := "// Code generated by fari5app/emitgo. DO NOT EDIT.\npackage archpolicy\nconst (\n\tFariEdition = \"fari 5\"\n\tFariSourceDigest = \"" + oldSrcSHA + "\"\n\tFariInterfaceDigest = \"" + oldIface + "\"\n\tFariPlanDigest = \"" + oldPlan + "\"\n)\n"
		writeTextC01(t, filepath.Join(catenaDir, "cmd/farisite/archpolicy/archpolicy.fari"), oldSrc)
		writeTextC01(t, filepath.Join(catenaDir, "cmd/farisite/archpolicy/archpolicy_gen.go"), oldGen)
		runGitC01(t, catenaDir, "add", "-A")
		runGitC01(t, catenaDir, "commit", "-m", "older archpolicy checkout")

		outPath := filepath.Join(t.TempDir(), "out.json")
		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-out", outPath, "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "policy-pin-mismatch")
		assertHasBlocker(t, err, "checkout-vs-checker:archpolicy")

		raw, rerr := os.ReadFile(outPath)
		if rerr != nil {
			t.Fatal(rerr)
		}
		var prof kernelQualificationProfile
		if derr := decodeStrictJSON(raw, &prof); derr != nil {
			t.Fatal(derr)
		}
		if prof.CheckerPolicy.SourceSHA256 != archpolicy.FariSourceDigest {
			t.Fatalf("checker_policy should record running binary digest %s, got %s", archpolicy.FariSourceDigest, prof.CheckerPolicy.SourceSHA256)
		}
		var sawOld bool
		for _, pp := range prof.PolicyPins {
			if pp.ID == "archpolicy" {
				if pp.SHA256 != oldSrcSHA || pp.InterfaceDigest != oldIface || pp.PlanDigest != oldPlan {
					t.Fatalf("scanned archpolicy pin should record checkout digests (%s/%s/%s), got %+v", oldSrcSHA, oldIface, oldPlan, pp)
				}
				sawOld = true
			}
		}
		if !sawOld {
			t.Fatal("missing archpolicy entry in scanned policy_pins")
		}
	})

	t.Run("cli_archpolicy_pin_redirected_and_spec_duplicates_rejected", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		spec := loadSpec(t, specPath)
		spec.PolicyPins[0].Path = "cmd/farisite/archpolicy/archpolicy_gen.go"
		badSpec := filepath.Join(t.TempDir(), "spec-pin-meta.json")
		writeJSONFixture(t, badSpec, spec)
		err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", badSpec, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "policy-pin-metadata-mismatch")

		dupEvSpec := loadSpec(t, specPath)
		dupEvSpec.Evidence = append(dupEvSpec.Evidence, dupEvSpec.Evidence[0])
		if verr := validateKernelSpec(&dupEvSpec); verr == nil || !strings.Contains(verr.Error(), "duplicate evidence id") {
			t.Fatalf("expected duplicate evidence id error, got %v", verr)
		}
		travSpec := loadSpec(t, specPath)
		travSpec.Evidence[0].Path = "../catena/collection.json"
		if verr := validateKernelSpec(&travSpec); verr == nil {
			t.Fatal("expected path traversal rejection in evidence path")
		}
	})

	t.Run("input_duplicates_absent_digest_closure_and_stale_checker", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		baseOut := filepath.Join(t.TempDir(), "base.json")
		if err := run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-out", baseOut, "-check"}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
		baseRaw, _ := os.ReadFile(baseOut)
		runMut := func(mut func(*kernelQualificationProfile), reSign bool) error {
			var p kernelQualificationProfile
			if err := decodeStrictJSON(baseRaw, &p); err != nil {
				t.Fatal(err)
			}
			mut(&p)
			if reSign {
				p.ComputedStructuralSHA = ""
				p.Promotion = nil
				d, err := computeKernelProfileDigest(&p)
				if err != nil {
					t.Fatal(err)
				}
				p.StructuralSHA256 = d
			}
			in := filepath.Join(t.TempDir(), "in.json")
			writeJSONFixture(t, in, p)
			return run([]string{"candidate", "-complete", "-in", in, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		}

		// Duplicate evidence ID where second (last) entry is valid must still fail!
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			bad := p.Evidence[0]
			bad.Path = "decoy.json"
			p.Evidence = []kernelEvidenceDep{bad, p.Evidence[0]}
		}, true), "duplicate-evidence-id")

		// Absent / malformed evidence digest with status=present.
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.Evidence[0].SHA256 = ""
		}, true), "evidence-digest-mismatch")
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.Evidence[0].SHA256 = "not-a-sha256"
		}, true), "evidence-digest-mismatch")

		// Empty structural_sha256 even with claimed_complete=false.
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.ClaimedComplete = false
			p.StructuralSHA256 = ""
		}, false), "structural-digest-mismatch")

		// Duplicate repo, module, policy pin, runtime handoff.
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.Repos = append(p.Repos, p.Repos[0])
		}, true), "duplicate-repo")
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.Modules = append(p.Modules, p.Modules[0])
		}, true), "duplicate-module")
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.PolicyPins = append(p.PolicyPins, p.PolicyPins[0])
		}, true), "duplicate-policy-pin")
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.RuntimeHandoffs = append(p.RuntimeHandoffs, p.RuntimeHandoffs[0])
		}, true), "duplicate-runtime-handoff")

		// Stale checker_policy recorded in -in profile.
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.CheckerPolicy.SourceSHA256 = strings.Repeat("0", 64)
		}, true), "checker:archpolicy")

		// Missing package closure when expanded_packages claims ok.
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.Packages.Prod = p.Packages.Prod[1:]
		}, true), "missing-package-closure")

		// Forged has_prod_peer=true with no actual prod peer must still check Deps at test layer.
		assertHasBlocker(t, runMut(func(p *kernelQualificationProfile) {
			p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
				Deps:         []string{"github.com/WillBeebe/nectere/v2/internal/secret"},
				TestOnlyDeps: nil,
			})
		}, true), "sdk-to-host-internal")
	})

	t.Run("cli_symlinked_repo_root_is_walked_and_symlink_evidence_rejected", func(t *testing.T) {
		reposDir, specPath, expPath, _ := buildCleanSyntheticWorkspace(t)
		symRepos := filepath.Join(t.TempDir(), "sym-repos")
		if err := os.MkdirAll(symRepos, 0o755); err != nil {
			t.Fatal(err)
		}
		entries, err := os.ReadDir(reposDir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if err := os.Symlink(filepath.Join(reposDir, e.Name()), filepath.Join(symRepos, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
		outPath := filepath.Join(t.TempDir(), "sym.json")
		if err := run([]string{"candidate", "-complete", "-repos", symRepos, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-out", outPath, "-check"}, &bytes.Buffer{}); err != nil {
			t.Fatalf("symlinked clean repos should pass with modules & generated sources walked: %v", err)
		}
		var prof kernelQualificationProfile
		raw, _ := os.ReadFile(outPath)
		if err := decodeStrictJSON(raw, &prof); err != nil {
			t.Fatal(err)
		}
		if len(prof.Modules) < 3 || len(prof.GeneratedSources) < 2 {
			t.Fatalf("symlinked repo roots were not descended into: modules=%d gen=%d", len(prof.Modules), len(prof.GeneratedSources))
		}
		// Replace evidence file with symlink inside repo -> rejected even if target has identical bytes.
		evPath := filepath.Join(reposDir, "mater/evidence/ok.txt")
		copyPath := filepath.Join(reposDir, "mater/evidence/copy.txt")
		writeTextC01(t, copyPath, "verified-evidence\n")
		if err := os.Remove(evPath); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(copyPath, evPath); err != nil {
			t.Fatal(err)
		}
		err = run([]string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", expPath, "-now", "2026-12-27T12:00:00Z", "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "missing-required-evidence")
	})
}

func TestC01OverlappingProvidersNoFalseCycleAndRealCycleDetected(t *testing.T) {
	isolateC01GitEnv(t)
	root := t.TempDir()
	reposDir := filepath.Join(root, "repos")

	polSrc := "fari 5\nexport application shadowf5\n"
	polSHA := sha256Hex([]byte(polSrc))
	writeTextC01(t, filepath.Join(reposDir, "nectere/go.mod"), "module github.com/WillBeebe/nectere/v2\n\ngo 1.26.0\n")
	writeTextC01(t, filepath.Join(reposDir, "nectere/internal/turnloop/collective/c.go"), "package collective\nfunc C() int { return 1 }\n")
	writeTextC01(t, filepath.Join(reposDir, "nectere/internal/turnloop/shadow/internal/shadowf5/policy.fari"), polSrc)
	writeTextC01(t, filepath.Join(reposDir, "nectere/internal/turnloop/shadow/internal/shadowf5/policy_gen.go"), "// Code generated by fari5app/emitgo. DO NOT EDIT.\npackage shadowf5\nconst FariSourceDigest = \""+polSHA+"\"\nfunc Allow() bool { return true }\n")
	writeTextC01(t, filepath.Join(reposDir, "nectere/internal/turnloop/shadow/graph.go"), "package shadow\nimport (\n\t\"github.com/WillBeebe/nectere/v2/internal/turnloop/collective\"\n\t\"github.com/WillBeebe/nectere/v2/internal/turnloop/shadow/internal/shadowf5\"\n)\nfunc Eval() bool { return collective.C() > 0 && shadowf5.Allow() }\n")
	initGitRepoC01(t, filepath.Join(reposDir, "nectere"), "sha1", "v2.0.0")

	spec := kernelProfileSpec{
		SchemaVersion: kernelSpecSchema,
		ProfileName:   "overlap",
		Repos:         []string{"nectere"},
		RequiredTargets: []kernelTargetSpec{
			{ID: "turnloop-all", Repo: "nectere", Layer: "provider", Pattern: "./internal/turnloop/...", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/turnloop/collective", "github.com/WillBeebe/nectere/v2/internal/turnloop/shadow", "github.com/WillBeebe/nectere/v2/internal/turnloop/shadow/internal/shadowf5"}, HandoffOwner: "nectere"},
			{ID: "turnloop-all-test", Repo: "nectere", Layer: "test", Pattern: "./internal/turnloop/...", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/turnloop/shadow"}, HandoffOwner: "nectere"},
			{ID: "turnloop-shadow", Repo: "nectere", Layer: "provider", Pattern: "./internal/turnloop/shadow/...", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/turnloop/shadow", "github.com/WillBeebe/nectere/v2/internal/turnloop/shadow/internal/shadowf5"}, HandoffOwner: "nectere"},
			{ID: "turnloop-shadow-test", Repo: "nectere", Layer: "test", Pattern: "./internal/turnloop/shadow/...", ExpectedPackages: []string{"github.com/WillBeebe/nectere/v2/internal/turnloop/shadow"}, HandoffOwner: "nectere"},
		},
	}
	specPath := filepath.Join(root, "spec.json")
	writeJSONFixture(t, specPath, spec)

	outDir := t.TempDir()
	_, baseLockPath := scanProfileAndLock(t, reposDir, specPath, outDir, "base")
	baseLock, err := loadWorkspaceLock(baseLockPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range baseLock.Components {
		if c.ID == "turnloop-all" {
			for _, r := range c.Relations {
				if r.Kind == "compile" && r.Provider == "turnloop-shadow" {
					t.Fatalf("superset provider turnloop-all must not depend on overlapping subset turnloop-shadow: %+v", r)
				}
			}
		}
		if c.ID == "turnloop-shadow" {
			var sawCompile bool
			for _, r := range c.Relations {
				if r.Kind == "compile" && r.Provider == "turnloop-all" {
					sawCompile = true
				}
			}
			if !sawCompile {
				t.Fatalf("expected turnloop-shadow to depend on turnloop-all for external collective import: %+v", c.Relations)
			}
		}
	}

	// Modify generated output body (without moving HEAD): both overlapping providers are affected with zero cycles.
	writeTextC01(t, filepath.Join(reposDir, "nectere/internal/turnloop/shadow/internal/shadowf5/policy_gen.go"), "// Code generated by fari5app/emitgo. DO NOT EDIT.\npackage shadowf5\nconst FariSourceDigest = \""+polSHA+"\"\nfunc Allow() bool { return false }\n")
	_, headLockPath := scanProfileAndLock(t, reposDir, specPath, outDir, "head")
	plan := runImpactLocks(t, baseLockPath, headLockPath)
	if len(plan.CompileCycles) != 0 || plan.HasBlockedSteps {
		t.Fatalf("overlapping providers produced spurious compile cycle or blocked step: cycles=%v steps=%+v", plan.CompileCycles, plan.Steps)
	}
	for _, want := range []string{"generated:nectere/internal/turnloop/shadow/internal/shadowf5/policy_gen.go", "turnloop-all", "turnloop-all-test", "turnloop-shadow", "turnloop-shadow-test"} {
		if !slices.Contains(plan.AffectedComponents, want) {
			t.Fatalf("expected %s affected, got %v", want, plan.AffectedComponents)
		}
	}
	order := map[string]int{}
	for _, s := range plan.Steps {
		order[s.StepID] = s.Order
	}
	if !(order["turnloop-all"] < order["turnloop-shadow"]) {
		t.Fatalf("expected turnloop-all before turnloop-shadow, got %+v", order)
	}

	// Genuine disjoint package compile cycle derived from a profile is still detected and blocked.
	mkCyclic := func(rev string) *workspaceLock {
		p := &kernelQualificationProfile{
			SchemaVersion: kernelProfileSchema,
			ProfileName:   "cyc-prof",
			Repos:         []kernelRepoRecord{{Name: "r", HeadSHA: rev, ObjectFormat: "sha1", Clean: true}},
			Modules:       []kernelModuleRecord{{Repo: "r", GoModPath: "r/go.mod", Module: "example.com/r", SelectedModules: []selectedModule{{Path: "example.com/r", Main: true}}}},
			Targets: []expandedTarget{
				{ID: "pkg-a", Repo: "r", Layer: "provider", Pattern: "./a", Status: "ok", ExpandedPackages: []string{"example.com/r/a"}, HandoffOwner: "r"},
				{ID: "pkg-b", Repo: "r", Layer: "provider", Pattern: "./b", Status: "ok", ExpandedPackages: []string{"example.com/r/b"}, HandoffOwner: "r"},
			},
			Packages: kernelPackageView{Prod: []kernelPackageDeps{
				{Repo: "r", Layer: "provider", Pattern: "./a", ImportPath: "example.com/r/a", Deps: []string{"example.com/r/b"}},
				{Repo: "r", Layer: "provider", Pattern: "./b", ImportPath: "example.com/r/b", Deps: []string{"example.com/r/a"}},
			}},
		}
		lk, err := buildWorkspaceLockFromProfile(p)
		if err != nil {
			t.Fatal(err)
		}
		return lk
	}
	cycPlan, err := computeImpactPlan(mkCyclic(strings.Repeat("1", 40)), mkCyclic(strings.Repeat("2", 40)))
	if err != nil {
		t.Fatal(err)
	}
	if len(cycPlan.CompileCycles) != 1 || !slices.Equal(cycPlan.CompileCycles[0], []string{"pkg-a", "pkg-b"}) || !cycPlan.HasBlockedSteps {
		t.Fatalf("expected real compile cycle [pkg-a pkg-b] blocked, got cycles=%v blocked=%v", cycPlan.CompileCycles, cycPlan.HasBlockedSteps)
	}
}
