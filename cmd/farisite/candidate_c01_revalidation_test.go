package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func buildCleanProfileFixture(t *testing.T, scanNow, expires string) (expPath string, baseBytes []byte) {
	t.Helper()
	reposDir, specPath, exp, _ := buildCleanSyntheticWorkspace(t)
	outPath := filepath.Join(t.TempDir(), "base-profile.json")
	args := []string{"candidate", "-complete", "-repos", reposDir, "-spec", specPath, "-expectation", exp, "-now", scanNow, "-out", outPath, "-check"}
	if expires != "" {
		args = append(args, "-expires", expires)
	}
	if err := run(args, &bytes.Buffer{}); err != nil {
		t.Fatalf("buildCleanProfileFixture failed: %v", err)
	}
	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	return exp, raw
}

func resignProfileFixture(t *testing.T, p *kernelQualificationProfile, clearClaim bool) {
	t.Helper()
	if clearClaim {
		p.Promotion = nil
		p.ClaimedComplete = false
	}
	p.ComputedStructuralSHA = ""
	sum, err := computeKernelProfileDigest(p)
	if err != nil {
		t.Fatal(err)
	}
	p.StructuralSHA256 = sum
}

func loadProfileStrict(t *testing.T, path string) kernelQualificationProfile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var p kernelQualificationProfile
	if err := decodeStrictJSON(raw, &p); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return p
}

func TestC01CompleteRevalidationRequiredModuleRecord(t *testing.T) {
	const scanNow = "2026-12-27T12:00:00Z"
	expPath, baseRaw := buildCleanProfileFixture(t, scanNow, "")

	runMut := func(name string, expOverride string, clearClaim bool, mutate func(*kernelQualificationProfile)) (error, string) {
		t.Helper()
		var p kernelQualificationProfile
		if err := decodeStrictJSON(baseRaw, &p); err != nil {
			t.Fatal(err)
		}
		if mutate != nil {
			mutate(&p)
			resignProfileFixture(t, &p, clearClaim)
		}
		dir := t.TempDir()
		inPath := filepath.Join(dir, name+".in.json")
		outPath := filepath.Join(dir, name+".out.json")
		encoded, err := encodeCanonicalIndented(&p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(inPath, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
		useExp := expPath
		if expOverride != "" {
			useExp = expOverride
		}
		return run([]string{"candidate", "-complete", "-in", inPath, "-expectation", useExp, "-now", scanNow, "-out", outPath, "-check"}, &bytes.Buffer{}), outPath
	}

	if err, _ := runMut("baseline", "", false, nil); err != nil {
		t.Fatalf("baseline -in check failed: %v", err)
	}

	removeMod := func(goMod string) func(*kernelQualificationProfile) {
		return func(p *kernelQualificationProfile) {
			var kept []kernelModuleRecord
			removed := false
			for _, m := range p.Modules {
				if m.GoModPath == goMod {
					removed = true
					continue
				}
				kept = append(kept, m)
			}
			if !removed {
				t.Fatalf("fixture did not contain module %s", goMod)
			}
			p.Modules = kept
		}
	}

	t.Run("remove_required_root_module_record", func(t *testing.T) {
		// Keep targets (status=ok), package closures, and module_edges; recompute digest.
		err, _ := runMut("rm-root", "", true, removeMod("mater/go.mod"))
		assertHasBlocker(t, err, "missing-required-module")
		if strings.Contains(err.Error(), "structural-digest-mismatch") {
			t.Fatalf("unexpected structural-digest-mismatch: %v", err)
		}
		errClaim, _ := runMut("rm-root-claim", "", false, removeMod("mater/go.mod"))
		assertHasBlocker(t, errClaim, "missing-required-module")
		assertHasBlocker(t, errClaim, "forged-complete-profile")
	})

	t.Run("remove_required_nested_leaf_module_record", func(t *testing.T) {
		err, _ := runMut("rm-nested", "", true, removeMod("fari/wire/go.mod"))
		assertHasBlocker(t, err, "missing-required-module")
	})

	t.Run("non_canonical_gomod_path", func(t *testing.T) {
		err, _ := runMut("noncanon-path", "", true, func(p *kernelQualificationProfile) {
			for i := range p.Modules {
				if p.Modules[i].GoModPath == "mater/go.mod" {
					p.Modules[i].GoModPath = "mater/./go.mod"
				}
			}
		})
		assertHasBlocker(t, err, "missing-required-module")
	})

	t.Run("non_canonical_root_module_dir", func(t *testing.T) {
		err, _ := runMut("noncanon-dir", "", true, func(p *kernelQualificationProfile) {
			for i := range p.Modules {
				if p.Modules[i].GoModPath == "mater/go.mod" {
					p.Modules[i].ModuleDir = "."
				}
			}
		})
		assertHasBlocker(t, err, "missing-required-module")
	})

	t.Run("wrong_and_empty_module_identity", func(t *testing.T) {
		errSpoof, _ := runMut("spoof-id", "", true, func(p *kernelQualificationProfile) {
			for i := range p.Modules {
				if p.Modules[i].GoModPath == "mater/go.mod" {
					p.Modules[i].Module = "github.com/WillBeebe/spoofed"
				}
			}
		})
		assertHasBlocker(t, errSpoof, "missing-required-module")

		errEmpty, _ := runMut("empty-id", "", true, func(p *kernelQualificationProfile) {
			for i := range p.Modules {
				if p.Modules[i].GoModPath == "mater/go.mod" {
					p.Modules[i].Module = ""
				}
			}
		})
		assertHasBlocker(t, errEmpty, "missing-required-module")
	})

	t.Run("wrong_is_nested_and_main_selected_mismatch", func(t *testing.T) {
		errNested, _ := runMut("bad-nested", "", true, func(p *kernelQualificationProfile) {
			for i := range p.Modules {
				if p.Modules[i].GoModPath == "fari/wire/go.mod" {
					p.Modules[i].IsNested = false
				}
			}
		})
		assertHasBlocker(t, errNested, "missing-required-module")

		errMain, _ := runMut("bad-main", "", true, func(p *kernelQualificationProfile) {
			for i := range p.Modules {
				if p.Modules[i].GoModPath == "mater/go.mod" {
					p.Modules[i].SelectedModules = []selectedModule{{Path: "github.com/WillBeebe/other", Main: true}}
				}
			}
		})
		assertHasBlocker(t, errMain, "missing-required-module")
	})

	t.Run("excluded_required_module", func(t *testing.T) {
		rawExp, err := os.ReadFile(expPath)
		if err != nil {
			t.Fatal(err)
		}
		var exp kernelExpectation
		if err := decodeStrictJSON(rawExp, &exp); err != nil {
			t.Fatal(err)
		}
		exp.ExcludeModules = append(exp.ExcludeModules, "mater/go.mod")
		exExpPath := filepath.Join(t.TempDir(), "exp-excluded.json")
		writeJSONFixture(t, exExpPath, exp)
		gotErr, _ := runMut("excluded-req", exExpPath, true, func(*kernelQualificationProfile) {})
		assertHasBlocker(t, gotErr, "missing-required-module")
		if !strings.Contains(gotErr.Error(), "excluded") {
			t.Fatalf("expected excluded detail, got: %v", gotErr)
		}
	})

	t.Run("duplicate_module_via_non_canonical_alias", func(t *testing.T) {
		err, _ := runMut("dup-alias", "", true, func(p *kernelQualificationProfile) {
			for _, m := range p.Modules {
				if m.GoModPath == "mater/go.mod" {
					dup := m
					dup.GoModPath = "mater/./go.mod"
					p.Modules = append(p.Modules, dup)
					return
				}
			}
		})
		assertHasBlocker(t, err, "duplicate-module")
	})
}

func TestC01CompleteRevalidationTestOnlyDepDelta(t *testing.T) {
	const scanNow = "2026-12-27T12:00:00Z"
	expPath, baseRaw := buildCleanProfileFixture(t, scanNow, "")

	runMut := func(name string, mutate func(*kernelQualificationProfile)) error {
		t.Helper()
		var p kernelQualificationProfile
		if err := decodeStrictJSON(baseRaw, &p); err != nil {
			t.Fatal(err)
		}
		mutate(&p)
		resignProfileFixture(t, &p, true)
		inPath := filepath.Join(t.TempDir(), name+".json")
		encoded, err := encodeCanonicalIndented(&p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(inPath, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
		return run([]string{"candidate", "-complete", "-in", inPath, "-expectation", expPath, "-now", scanNow, "-check"}, &bytes.Buffer{})
	}

	t.Run("sdk_forbidden_test_import_omitted_from_test_only_deps", func(t *testing.T) {
		err := runMut("sdk-hidden", func(p *kernelQualificationProfile) {
			p.Packages.Prod = append(p.Packages.Prod, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "provider", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper",
				Deps:       []string{"github.com/WillBeebe/mater/kernel"},
			})
			p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
				Deps:         []string{"github.com/WillBeebe/mater/kernel", "github.com/WillBeebe/nectere/v2/internal/secret"},
				TestOnlyDeps: nil, // stripped: absent from both prod and TestOnlyDeps
			})
		})
		assertHasBlocker(t, err, "sdk-to-host-internal")
		assertHasBlocker(t, err, "forged-complete-profile")
	})

	t.Run("test_only_stdlib_dep_omitted_is_rejected", func(t *testing.T) {
		err := runMut("std-hidden", func(p *kernelQualificationProfile) {
			p.Packages.Prod = append(p.Packages.Prod, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "provider", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper",
			})
			p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
				SensitiveStdlibDeps: []string{"os/exec"},
				TestOnlyStdlibDeps:  nil,
			})
		})
		assertHasBlocker(t, err, "forged-complete-profile")
	})

	t.Run("extra_forbidden_dep_in_test_only_deps_absent_from_deps", func(t *testing.T) {
		err := runMut("extra-delta", func(p *kernelQualificationProfile) {
			p.Packages.Prod = append(p.Packages.Prod, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "provider", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper",
			})
			p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
				Deps:         nil,
				TestOnlyDeps: []string{"github.com/WillBeebe/nectere/v2/internal/secret"},
			})
		})
		assertHasBlocker(t, err, "sdk-to-host-internal")
		assertHasBlocker(t, err, "forged-complete-profile")
	})

	t.Run("forged_has_prod_peer_without_prod_closure", func(t *testing.T) {
		err := runMut("no-peer", func(p *kernelQualificationProfile) {
			p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
				Deps: []string{"github.com/WillBeebe/nectere/v2/internal/secret"},
			})
		})
		assertHasBlocker(t, err, "sdk-to-host-internal")
		assertHasBlocker(t, err, "forged-complete-profile")
	})

	t.Run("conflicting_duplicate_prod_peer_closures", func(t *testing.T) {
		err := runMut("conflict-prod", func(p *kernelQualificationProfile) {
			p.Packages.Prod = append(p.Packages.Prod,
				kernelPackageDeps{
					Repo: "nectere", ModuleDir: "sdk", Layer: "provider", Pattern: "./exthelper",
					ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper",
					Deps:       nil,
				},
				kernelPackageDeps{
					Repo: "nectere", ModuleDir: "sdk", Layer: "provider", Pattern: "./...",
					ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper",
					Deps:       []string{"github.com/WillBeebe/mater/kernel"},
				},
			)
			p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
				Deps:         []string{"github.com/WillBeebe/mater/kernel"},
				TestOnlyDeps: nil,
			})
		})
		assertHasBlocker(t, err, "forged-complete-profile")
		if !strings.Contains(err.Error(), "conflicting prod closures") {
			t.Fatalf("expected conflicting prod closures detail, got: %v", err)
		}
	})

	t.Run("consistent_benign_test_only_delta_passes", func(t *testing.T) {
		if err := runMut("consistent", func(p *kernelQualificationProfile) {
			p.Packages.Prod = append(p.Packages.Prod, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "provider", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper",
			})
			p.Packages.Test = append(p.Packages.Test, kernelPackageDeps{
				Repo: "nectere", ModuleDir: "sdk", Layer: "test", Pattern: "./exthelper",
				ImportPath: "github.com/WillBeebe/nectere/sdk/exthelper", HasProdPeer: true,
				Deps:         []string{"github.com/WillBeebe/mater/kernel"},
				TestOnlyDeps: []string{"github.com/WillBeebe/mater/kernel"},
			})
		}); err != nil {
			t.Fatalf("consistent benign test-only delta should pass, got: %v", err)
		}
	})
}

func TestC01CompleteRevalidationExpiryAndTimestamps(t *testing.T) {
	const (
		scanTime    = "2026-12-27T10:00:00Z"
		loadedExp   = "2026-12-27T12:00:00Z"
		midTime     = "2026-12-27T11:00:00Z"
		midTime2    = "2026-12-27T11:15:00Z"
		tightOK     = "2026-12-27T11:30:00Z"
		tightPast   = "2026-12-27T10:30:00Z"
		expiredEval = "2026-12-27T14:00:00Z"
		laterExp    = "2027-01-01T00:00:00Z"
	)
	expPath, baseRaw := buildCleanProfileFixture(t, scanTime, loadedExp)
	dir := t.TempDir()
	basePath := filepath.Join(dir, "scanned.json")
	if err := os.WriteFile(basePath, baseRaw, 0o644); err != nil {
		t.Fatal(err)
	}

	base := loadProfileStrict(t, basePath)
	if base.ScannedAt != scanTime || base.EvaluatedAt != scanTime || base.ExpiresAt != loadedExp {
		t.Fatalf("unexpected fresh scan timestamps: scanned=%q eval=%q exp=%q", base.ScannedAt, base.EvaluatedAt, base.ExpiresAt)
	}
	if base.Promotion == nil || base.Promotion.EvaluatedAt != scanTime || base.Promotion.EffectiveExpiresAt != loadedExp {
		t.Fatalf("unexpected fresh scan promotion timestamps: %+v", base.Promotion)
	}

	t.Run("reject_extending_loaded_expiry_with_and_without_check", func(t *testing.T) {
		outCheck := filepath.Join(dir, "ext-check.json")
		err := run([]string{"candidate", "-complete", "-in", basePath, "-expectation", expPath, "-now", expiredEval, "-expires", laterExp, "-out", outCheck, "-check"}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "cannot extend loaded profile expires_at") {
			t.Fatalf("expected extension rejection with -check, got: %v", err)
		}
		if _, statErr := os.Stat(outCheck); !os.IsNotExist(statErr) {
			t.Fatalf("expected no output written on rejected extension, stat err=%v", statErr)
		}

		outNoCheck := filepath.Join(dir, "ext-nocheck.json")
		err = run([]string{"candidate", "-complete", "-in", basePath, "-expires", laterExp, "-out", outNoCheck}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "cannot extend loaded profile expires_at") {
			t.Fatalf("expected extension rejection without -check, got: %v", err)
		}
		if _, statErr := os.Stat(outNoCheck); !os.IsNotExist(statErr) {
			t.Fatalf("expected no output written without -check on rejected extension, stat err=%v", statErr)
		}
	})

	t.Run("reject_overriding_malformed_loaded_expiry", func(t *testing.T) {
		p := base
		p.ExpiresAt = "not-a-timestamp"
		resignProfileFixture(t, &p, true)
		badPath := filepath.Join(dir, "bad-exp.json")
		enc, _ := encodeCanonicalIndented(&p)
		_ = os.WriteFile(badPath, enc, 0o644)
		err := run([]string{"candidate", "-complete", "-in", badPath, "-expires", laterExp}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "malformed loaded profile expires_at") {
			t.Fatalf("expected malformed expiry override rejection, got: %v", err)
		}
	})

	t.Run("expired_input_records_eval_time_separately_from_scan_time", func(t *testing.T) {
		outPath := filepath.Join(dir, "expired-out.json")
		err := run([]string{"candidate", "-complete", "-in", basePath, "-expectation", expPath, "-now", expiredEval, "-out", outPath, "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "evidence-expired")
		got := loadProfileStrict(t, outPath)
		if got.ScannedAt != scanTime || got.EvaluatedAt != expiredEval || got.ExpiresAt != loadedExp {
			t.Fatalf("expected scanned=%q eval=%q exp=%q, got scanned=%q eval=%q exp=%q", scanTime, expiredEval, loadedExp, got.ScannedAt, got.EvaluatedAt, got.ExpiresAt)
		}
		if got.Promotion == nil || got.Promotion.EvaluatedAt != expiredEval || got.Promotion.EffectiveExpiresAt != loadedExp || got.Promotion.Allowed {
			t.Fatalf("unexpected promotion: %+v", got.Promotion)
		}
	})

	t.Run("default_now_updates_eval_time_not_stale_scan_time", func(t *testing.T) {
		// Force a strictly past scan & expiry relative to wall clock.
		oldScan := "2025-01-01T00:00:00Z"
		oldExp := "2025-01-02T00:00:00Z"
		p := base
		p.ScannedAt = oldScan
		p.EvaluatedAt = oldScan
		p.ExpiresAt = oldExp
		resignProfileFixture(t, &p, true)
		oldPath := filepath.Join(dir, "old.json")
		enc, _ := encodeCanonicalIndented(&p)
		_ = os.WriteFile(oldPath, enc, 0o644)

		outPath := filepath.Join(dir, "old-default-now.json")
		before := time.Now().UTC().Add(-time.Second)
		err := run([]string{"candidate", "-complete", "-in", oldPath, "-expectation", expPath, "-out", outPath, "-check"}, &bytes.Buffer{})
		after := time.Now().UTC().Add(time.Second)
		assertHasBlocker(t, err, "evidence-expired")
		got := loadProfileStrict(t, outPath)
		if got.ScannedAt != oldScan {
			t.Fatalf("expected scanned_at=%q preserved, got %q", oldScan, got.ScannedAt)
		}
		evT, perr := time.Parse(time.RFC3339Nano, got.EvaluatedAt)
		if perr != nil || evT.Before(before) || evT.After(after) {
			t.Fatalf("expected evaluated_at in [%s, %s], got %q (err=%v)", before, after, got.EvaluatedAt, perr)
		}
		if got.Promotion == nil || got.Promotion.EvaluatedAt != got.EvaluatedAt {
			t.Fatalf("expected promotion.evaluated_at=%q, got %+v", got.EvaluatedAt, got.Promotion)
		}
	})

	t.Run("tightening_expiry_preserves_loaded_expiry_and_digest", func(t *testing.T) {
		outOK := filepath.Join(dir, "tight-ok.json")
		if err := run([]string{"candidate", "-complete", "-in", basePath, "-expectation", expPath, "-now", midTime, "-expires", tightOK, "-out", outOK, "-check"}, &bytes.Buffer{}); err != nil {
			t.Fatalf("tightening within window failed: %v", err)
		}
		gotOK := loadProfileStrict(t, outOK)
		if gotOK.ExpiresAt != loadedExp || gotOK.Promotion.EffectiveExpiresAt != tightOK || gotOK.ScannedAt != scanTime || gotOK.EvaluatedAt != midTime {
			t.Fatalf("unexpected tightened profile: scanned=%q eval=%q exp=%q effExp=%q", gotOK.ScannedAt, gotOK.EvaluatedAt, gotOK.ExpiresAt, gotOK.Promotion.EffectiveExpiresAt)
		}
		// Second re-evaluation keeps original scanTime, not midTime.
		outOK2 := filepath.Join(dir, "tight-ok-2.json")
		if err := run([]string{"candidate", "-complete", "-in", outOK, "-expectation", expPath, "-now", midTime2, "-out", outOK2, "-check"}, &bytes.Buffer{}); err != nil {
			t.Fatalf("second re-evaluation failed: %v", err)
		}
		gotOK2 := loadProfileStrict(t, outOK2)
		if gotOK2.ScannedAt != scanTime || gotOK2.EvaluatedAt != midTime2 {
			t.Fatalf("expected scanned=%q eval=%q on second re-eval, got scanned=%q eval=%q", scanTime, midTime2, gotOK2.ScannedAt, gotOK2.EvaluatedAt)
		}

		// Tightening before evalTime rejects with evidence-expired and without structural-digest-mismatch.
		outPast := filepath.Join(dir, "tight-past.json")
		err := run([]string{"candidate", "-complete", "-in", basePath, "-expectation", expPath, "-now", midTime, "-expires", tightPast, "-out", outPast, "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "evidence-expired")
		if strings.Contains(err.Error(), "structural-digest-mismatch") {
			t.Fatalf("tightening -expires must not trigger structural-digest-mismatch: %v", err)
		}
		gotPast := loadProfileStrict(t, outPast)
		if gotPast.ExpiresAt != loadedExp || gotPast.Promotion.EffectiveExpiresAt != tightPast {
			t.Fatalf("expected loaded exp=%q preserved and effExp=%q, got exp=%q effExp=%q", loadedExp, tightPast, gotPast.ExpiresAt, gotPast.Promotion.EffectiveExpiresAt)
		}
	})

	t.Run("legacy_profile_without_scanned_at_and_unbounded_tightening", func(t *testing.T) {
		legacy := base
		legacy.ScannedAt = ""
		legacy.EvaluatedAt = scanTime
		legacy.ExpiresAt = ""
		resignProfileFixture(t, &legacy, true)
		legPath := filepath.Join(dir, "legacy.json")
		enc, _ := encodeCanonicalIndented(&legacy)
		_ = os.WriteFile(legPath, enc, 0o644)

		outOK := filepath.Join(dir, "legacy-ok.json")
		if err := run([]string{"candidate", "-complete", "-in", legPath, "-expectation", expPath, "-now", midTime, "-expires", tightOK, "-out", outOK, "-check"}, &bytes.Buffer{}); err != nil {
			t.Fatalf("legacy unbounded tightening failed: %v", err)
		}
		got := loadProfileStrict(t, outOK)
		if got.ScannedAt != scanTime || got.EvaluatedAt != midTime || got.ExpiresAt != "" || got.Promotion.EffectiveExpiresAt != tightOK {
			t.Fatalf("unexpected legacy re-eval: scanned=%q eval=%q exp=%q effExp=%q", got.ScannedAt, got.EvaluatedAt, got.ExpiresAt, got.Promotion.EffectiveExpiresAt)
		}

		err := run([]string{"candidate", "-complete", "-in", legPath, "-expectation", expPath, "-now", expiredEval, "-expires", tightOK, "-check"}, &bytes.Buffer{})
		assertHasBlocker(t, err, "evidence-expired")
		if strings.Contains(err.Error(), "structural-digest-mismatch") {
			t.Fatalf("unexpected structural-digest-mismatch: %v", err)
		}
	})
}

func makeValidH1(seed string) string {
	sum := sha256.Sum256([]byte(seed))
	return "h1:" + base64.StdEncoding.EncodeToString(sum[:])
}

func TestC01SelectionCompleteness(t *testing.T) {
	const scanNow = "2026-12-27T12:00:00Z"
	expPath, baseRaw := buildCleanProfileFixture(t, scanNow, "")

	zipA, modA := makeValidH1("depa-zip"), makeValidH1("depa-mod")
	modB := makeValidH1("depb-mod-1.1.0")
	zipRep, modRep := makeValidH1("fork-zip-0.4.0"), makeValidH1("fork-mod-0.4.0")

	// Build a clean passing baseline containing a required module (eventum) with:
	// - direct require (example.com/depa@v1.0.0) with both valid h1 sums
	// - indirect require (example.com/depb@v1.0.0) MVS-upgraded to v1.1.0 with go.mod-only h1 sum
	// - reviewed versioned replacement (github.com/WillBeebe/mater@v0.5.0 => v0.4.0) with both valid h1 sums
	// - legitimate unimported pruned transitive (example.com/pruned@v0.9.0) with empty sums
	rawExp, err := os.ReadFile(expPath)
	if err != nil {
		t.Fatal(err)
	}
	var exp kernelExpectation
	if err := decodeStrictJSON(rawExp, &exp); err != nil {
		t.Fatal(err)
	}
	exp.RequireModuleChecksums = true
	exp.ExpectedModulePins = []modulePinExpectation{
		{
			Repo:            "eventum",
			Module:          "github.com/WillBeebe/mater",
			ExpectedVersion: "v0.5.0",
			AllowedReplace:  "github.com/WillBeebe/mater@v0.4.0",
			Owner:           "mater",
		},
	}
	richExpPath := filepath.Join(t.TempDir(), "exp-selection.json")
	writeJSONFixture(t, richExpPath, exp)

	makeRichProfile := func(t *testing.T) kernelQualificationProfile {
		t.Helper()
		var p kernelQualificationProfile
		if err := decodeStrictJSON(baseRaw, &p); err != nil {
			t.Fatal(err)
		}
		found := false
		for i := range p.Modules {
			if p.Modules[i].GoModPath == "eventum/go.mod" {
				found = true
				p.Modules[i].Requires = []modRequire{
					{Module: "example.com/depa", Version: "v1.0.0"},
					{Module: "example.com/depb", Version: "v1.0.0", Indirect: true},
					{Module: "github.com/WillBeebe/mater", Version: "v0.5.0"},
				}
				p.Modules[i].Replaces = []modReplace{
					{Old: "github.com/WillBeebe/mater", New: "github.com/WillBeebe/mater", NewVersion: "v0.4.0"},
				}
				p.Modules[i].SelectedModules = []selectedModule{
					{Path: p.Modules[i].Module, Main: true},
					{Path: "example.com/depa", Version: "v1.0.0", Checksum: zipA, GoModChecksum: modA},
					{Path: "example.com/depb", Version: "v1.1.0", Indirect: true, GoModChecksum: modB},
					{Path: "example.com/pruned", Version: "v0.9.0", Indirect: true},
					{
						Path:             "github.com/WillBeebe/mater",
						Version:          "v0.5.0",
						Replace:          "github.com/WillBeebe/mater@v0.4.0",
						ReplacePath:      "github.com/WillBeebe/mater",
						ReplaceVersion:   "v0.4.0",
						EffectivePath:    "github.com/WillBeebe/mater",
						EffectiveVersion: "v0.4.0",
						Checksum:         zipRep,
						GoModChecksum:    modRep,
					},
				}
			}
		}
		if !found {
			t.Fatal("fixture missing eventum/go.mod")
		}
		return p
	}

	targetMod := func(t *testing.T, p *kernelQualificationProfile) *kernelModuleRecord {
		t.Helper()
		for i := range p.Modules {
			if p.Modules[i].GoModPath == "eventum/go.mod" {
				return &p.Modules[i]
			}
		}
		t.Fatal("missing eventum/go.mod")
		return nil
	}

	runRich := func(t *testing.T, name string, mutate func(*kernelModuleRecord)) error {
		t.Helper()
		p := makeRichProfile(t)
		if mutate != nil {
			mutate(targetMod(t, &p))
		}
		resignProfileFixture(t, &p, true)
		inPath := filepath.Join(t.TempDir(), name+".json")
		enc, err := encodeCanonicalIndented(&p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(inPath, enc, 0o644); err != nil {
			t.Fatal(err)
		}
		return run([]string{"candidate", "-complete", "-in", inPath, "-expectation", richExpPath, "-now", scanNow, "-check"}, &bytes.Buffer{})
	}

	t.Run("passing_controls_mvs_upgrade_pruned_transitive_and_reviewed_replace", func(t *testing.T) {
		if err := runRich(t, "pass", nil); err != nil {
			t.Fatalf("expected rich passing control to succeed, got: %v", err)
		}
	})

	t.Run("empty_selected_modules_rejected", func(t *testing.T) {
		err := runRich(t, "empty", func(m *kernelModuleRecord) {
			m.SelectedModules = nil
		})
		assertHasBlocker(t, err, "forged-complete-profile")
		assertHasBlocker(t, err, "selected_modules is empty")
		if strings.Contains(err.Error(), "structural-digest-mismatch") {
			t.Fatalf("unexpected structural-digest-mismatch: %v", err)
		}
	})

	t.Run("missing_duplicate_wrong_and_versioned_main", func(t *testing.T) {
		errMiss := runRich(t, "no-main", func(m *kernelModuleRecord) {
			var kept []selectedModule
			for _, sm := range m.SelectedModules {
				if !sm.Main {
					kept = append(kept, sm)
				}
			}
			m.SelectedModules = kept
		})
		assertHasBlocker(t, errMiss, "forged-complete-profile")
		assertHasBlocker(t, errMiss, "missing main module")

		errDup := runRich(t, "dup-main", func(m *kernelModuleRecord) {
			m.SelectedModules = append(m.SelectedModules, selectedModule{Path: m.Module, Main: true})
		})
		assertHasBlocker(t, errDup, "forged-complete-profile")
		assertHasBlocker(t, errDup, "2 main entries")

		errWrong := runRich(t, "wrong-main", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Main {
					m.SelectedModules[i].Path = "github.com/WillBeebe/wrong"
				}
			}
		})
		assertHasBlocker(t, errWrong, "missing-required-module")

		errMainVer := runRich(t, "main-ver", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Main {
					m.SelectedModules[i].Version = "v1.0.0"
				}
			}
		})
		assertHasBlocker(t, errMainVer, "forged-complete-profile")

		errNonMainRepMain := runRich(t, "nonmain-main", func(m *kernelModuleRecord) {
			m.SelectedModules = append(m.SelectedModules, selectedModule{Path: m.Module, Version: "v1.0.0"})
		})
		assertHasBlocker(t, errNonMainRepMain, "forged-complete-profile")
		assertHasBlocker(t, errNonMainRepMain, "repeats main module")
	})

	t.Run("dropped_and_duplicate_declared_dependency", func(t *testing.T) {
		errDrop := runRich(t, "drop-dep", func(m *kernelModuleRecord) {
			var kept []selectedModule
			for _, sm := range m.SelectedModules {
				if sm.Path != "example.com/depa" {
					kept = append(kept, sm)
				}
			}
			m.SelectedModules = kept
		})
		assertHasBlocker(t, errDrop, "forged-complete-profile")
		assertHasBlocker(t, errDrop, "example.com/depa@v1.0.0 is missing from selected_modules")

		errDupSel := runRich(t, "dup-sel", func(m *kernelModuleRecord) {
			m.SelectedModules = append(m.SelectedModules, selectedModule{
				Path: "example.com/depa", Version: "v1.0.0", Checksum: zipA, GoModChecksum: modA,
			})
		})
		assertHasBlocker(t, errDupSel, "forged-complete-profile")
		assertHasBlocker(t, errDupSel, "duplicate non-main selected module example.com/depa")

		errDupReq := runRich(t, "dup-req", func(m *kernelModuleRecord) {
			m.Requires = append(m.Requires, modRequire{Module: "example.com/depa", Version: "v1.0.0"})
		})
		assertHasBlocker(t, errDupReq, "forged-complete-profile")
		assertHasBlocker(t, errDupReq, "duplicate declared require example.com/depa")
	})

	t.Run("missing_bad_downgraded_and_inconsistent_effective_versions", func(t *testing.T) {
		errEmptyVer := runRich(t, "empty-ver", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].Version = ""
				}
			}
		})
		assertHasBlocker(t, errEmptyVer, "forged-complete-profile")
		assertHasBlocker(t, errEmptyVer, "invalid version")

		errBadVer := runRich(t, "bad-ver", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].Version = "v01.0.0"
				}
			}
		})
		assertHasBlocker(t, errBadVer, "forged-complete-profile")
		assertHasBlocker(t, errBadVer, "invalid version")

		errDown := runRich(t, "downgrade", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].Version = "v0.9.0"
				}
			}
		})
		assertHasBlocker(t, errDown, "forged-complete-profile")
		assertHasBlocker(t, errDown, "below declared require")

		errBadRepVer := runRich(t, "bad-rep-ver", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "github.com/WillBeebe/mater" {
					m.SelectedModules[i].ReplaceVersion = "not-semver"
					m.SelectedModules[i].EffectiveVersion = "not-semver"
					m.SelectedModules[i].Replace = "github.com/WillBeebe/mater@not-semver"
				}
			}
		})
		assertHasBlocker(t, errBadRepVer, "forged-complete-profile")
		assertHasBlocker(t, errBadRepVer, "invalid effective replacement")

		errStripRep := runRich(t, "strip-rep", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "github.com/WillBeebe/mater" {
					m.SelectedModules[i].Replace = ""
					m.SelectedModules[i].ReplacePath = ""
					m.SelectedModules[i].ReplaceVersion = ""
					m.SelectedModules[i].EffectivePath = ""
					m.SelectedModules[i].EffectiveVersion = ""
				}
			}
		})
		assertHasBlocker(t, errStripRep, "forged-complete-profile")
		assertHasBlocker(t, errStripRep, "not reflected in selected_modules")

		errConflictRep := runRich(t, "conflict-rep", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "github.com/WillBeebe/mater" {
					m.SelectedModules[i].EffectiveVersion = "v0.5.0"
				}
			}
		})
		assertHasBlocker(t, errConflictRep, "forged-complete-profile")
		assertHasBlocker(t, errConflictRep, "inconsistent effective_version")

		errMissingRepVer := runRich(t, "missing-rep-ver", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "github.com/WillBeebe/mater" {
					m.SelectedModules[i].ReplacePath = "example.com/fork"
					m.SelectedModules[i].ReplaceVersion = ""
					m.SelectedModules[i].Replace = ""
					m.SelectedModules[i].EffectivePath = ""
					m.SelectedModules[i].EffectiveVersion = ""
				}
			}
		})
		assertHasBlocker(t, errMissingRepVer, "local-replace-in-release")

		errEffNoRep := runRich(t, "eff-no-rep", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].EffectiveVersion = "v1.2.0"
				}
			}
		})
		assertHasBlocker(t, errEffNoRep, "forged-complete-profile")
		assertHasBlocker(t, errEffNoRep, "without replace metadata")
	})

	t.Run("missing_and_malformed_checksums", func(t *testing.T) {
		errBoth := runRich(t, "no-sums", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].Checksum = ""
					m.SelectedModules[i].GoModChecksum = ""
				}
			}
		})
		assertHasBlocker(t, errBoth, "missing-module-checksum")

		errNoZip := runRich(t, "no-zip", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].Checksum = ""
				}
			}
		})
		assertHasBlocker(t, errNoZip, "missing-module-checksum")
		assertHasBlocker(t, errNoZip, "missing zip checksum")

		errNoMod := runRich(t, "no-mod", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].GoModChecksum = ""
				}
			}
		})
		assertHasBlocker(t, errNoMod, "missing-module-checksum")
		assertHasBlocker(t, errNoMod, "missing go.mod checksum")

		errBadH1 := runRich(t, "bad-h1", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depa" {
					m.SelectedModules[i].Checksum = "h1:not-valid-base64!"
				}
			}
		})
		assertHasBlocker(t, errBadH1, "missing-module-checksum")
		assertHasBlocker(t, errBadH1, "malformed zip checksum")

		errBadPruned := runRich(t, "bad-pruned", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/pruned" {
					m.SelectedModules[i].GoModChecksum = "sha256:deadbeef"
				}
			}
		})
		assertHasBlocker(t, errBadPruned, "missing-module-checksum")
		assertHasBlocker(t, errBadPruned, "malformed go.mod checksum")

		errRepNoSum := runRich(t, "rep-no-sum", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "github.com/WillBeebe/mater" {
					m.SelectedModules[i].Checksum = ""
					m.SelectedModules[i].GoModChecksum = ""
				}
			}
		})
		assertHasBlocker(t, errRepNoSum, "missing-module-checksum")
		assertHasBlocker(t, errRepNoSum, "github.com/WillBeebe/mater@v0.4.0")

		errIndNoSum := runRich(t, "ind-no-sum", func(m *kernelModuleRecord) {
			for i := range m.SelectedModules {
				if m.SelectedModules[i].Path == "example.com/depb" {
					m.SelectedModules[i].Checksum = ""
					m.SelectedModules[i].GoModChecksum = ""
				}
			}
		})
		assertHasBlocker(t, errIndNoSum, "missing-module-checksum")
		assertHasBlocker(t, errIndNoSum, "example.com/depb@v1.1.0")
	})

	t.Run("build_list_error_preserved_without_empty_selection_blocker", func(t *testing.T) {
		err := runRich(t, "ble", func(m *kernelModuleRecord) {
			m.BuildListError = "offline lookup disabled"
			m.SelectedModules = nil
		})
		assertHasBlocker(t, err, "build-list-error")
		if strings.Contains(err.Error(), "selected_modules is empty") {
			t.Fatalf("build_list_error should not also emit empty selection blocker: %v", err)
		}
	})
}
