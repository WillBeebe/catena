package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

func TestPublicGuidesAndCorruptionChecks(t *testing.T) {
	repo := realRepoRoot(t)
	siteRoot := filepath.Join(repo, "site")
	out := filepath.Join(t.TempDir(), "dist")
	if err := buildSite(siteRoot, repo, out); err != nil {
		t.Fatal(err)
	}

	raw, bundle, err := loadGuides(out)
	if err != nil {
		t.Fatalf("loadGuides(out): %v", err)
	}
	srcRaw, err := os.ReadFile(filepath.Join(siteRoot, filepath.FromSlash(guidesBundleRel)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, srcRaw) {
		t.Fatal("built guides/v1.json differs from source")
	}

	// Embedded guides JSON in index.html matches bundle["guides"].
	pageBytes, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?s)<script id="guides-data" type="application/json">(.*?)</script>`)
	m := re.FindSubmatch(pageBytes)
	if m == nil {
		t.Fatal("missing #guides-data in index.html")
	}
	var embedded any
	if err := json.Unmarshal(m[1], &embedded); err != nil {
		t.Fatal(err)
	}
	wantBytes, _ := json.Marshal(bundle["guides"])
	gotBytes, _ := json.Marshal(embedded)
	if !bytes.Equal(wantBytes, gotBytes) {
		t.Fatal("embedded guides-data differs from guides/v1.json")
	}

	guides := bundle["guides"].(map[string]any)
	spec := guides["review-specialist"].(map[string]any)["rules"].(map[string]any)
	readRule := spec["review/read/*"].(map[string]any)
	score, ok := exactInt(readRule["score"])
	if !ok || score != 95 {
		t.Fatalf("expected review-specialist review/read/* score 95, got %v", readRule["score"])
	}
	writeRule := spec["review/write/*"].(map[string]any)
	if _, hasDeny := writeRule["deny"]; !hasDeny {
		t.Fatalf("expected review-specialist review/write/* to deny")
	}

	// Checksum mismatch rejected.
	badRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(badRoot, "guides"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badRoot, filepath.FromSlash(guidesBundleRel)), append(bytes.Clone(raw), ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badRoot, filepath.FromSlash(guidesChecksumRel)), guidesChecksum(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadGuides(badRoot); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}

	// Duplicate JSON key rejected.
	if _, err := validateGuides([]byte(`{"schema":"fari/model-guides/v1","schema":"fari/model-guides/v1","guides":{}}`)); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("expected duplicate JSON field error, got %v", err)
	}

	// Mutation tests.
	for _, change := range []string{"source", "alias", "case", "score", "unknown"} {
		t.Run(change, func(t *testing.T) {
			var data map[string]any
			if err := json.Unmarshal(raw, &data); err != nil {
				t.Fatal(err)
			}
			guide := data["guides"].(map[string]any)["default"].(map[string]any)
			switch change {
			case "source":
				guide["source"] = guide["source"].(string) + " "
			case "alias":
				guide["aliases"] = append(guide["aliases"].([]any), "review-specialist")
			case "case":
				delete(guide["rules"].(map[string]any), "review/read/*")
			case "score":
				guide["rules"].(map[string]any)["review/read/*"].(map[string]any)["score"] = 101
			case "unknown":
				guide["overlay"] = map[string]any{}
			}
			mutated, err := json.Marshal(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := validateGuides(mutated); err == nil {
				t.Fatalf("expected validation error for %s", change)
			}
		})
	}
}

func TestGuidesImportRequiresExactPublicCatalog(t *testing.T) {
	repo := realRepoRoot(t)
	raw, bundle, err := loadGuides(filepath.Join(repo, "site"))
	if err != nil {
		t.Fatal(err)
	}
	checkout := t.TempDir()
	pkgDir := filepath.Join(checkout, "internal", "modelguide")
	srcDir := filepath.Join(pkgDir, "guides")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "bundle.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	aliases := make(map[string][]string)
	for name, rawG := range bundle["guides"].(map[string]any) {
		g := rawG.(map[string]any)
		if err := os.WriteFile(filepath.Join(srcDir, name+".fari"), []byte(g["source"].(string)), 0o644); err != nil {
			t.Fatal(err)
		}
		al, _ := toStringSlice(g["aliases"])
		aliases[name] = al
	}
	writeCatalog := func() {
		b, _ := json.Marshal(aliases)
		if err := os.WriteFile(filepath.Join(srcDir, "catalog.json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeCatalog()
	got, err := publicGuidesBundle(checkout)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("publicGuidesBundle failed: err=%v", err)
	}

	aliases["default"] = append(aliases["default"], "extra-alias")
	writeCatalog()
	if _, err := publicGuidesBundle(checkout); err == nil || !strings.Contains(err.Error(), "differs from public guide") {
		t.Fatalf("expected alias mismatch error, got %v", err)
	}

	delete(aliases, "default")
	writeCatalog()
	if _, err := publicGuidesBundle(checkout); err == nil || !strings.Contains(err.Error(), "inventory") {
		t.Fatalf("expected inventory error, got %v", err)
	}
}

func TestTaperWildcardPrecedence(t *testing.T) {
	cases, err := farivalidate.TryFarisiteTaperCases()
	if err != nil {
		t.Fatal(err)
	}
	ruleKeys := make(map[string]struct{})
	for _, state := range cases {
		keys, err := farivalidate.TryFarisiteTaperLookupOrder(state)
		if err != nil {
			t.Fatal(err)
		}
		if len(keys) != 16 {
			t.Fatalf("expected 16 lookup keys for %+v, got %d", state, len(keys))
		}
		for i, key := range keys {
			ruleKeys[key] = struct{}{}
			if !strings.HasPrefix(key, state.D+"/") {
				t.Fatalf("direction changed for %+v in %q", state, key)
			}
			if i > 0 {
				prev := keys[i-1]
				a, b := strings.Count(prev, "*"), strings.Count(key, "*")
				if a > b || (a == b && prev >= key) {
					t.Fatalf("unexpected taper precedence for %+v: %q before %q", state, prev, key)
				}
			}
		}
	}
	if len(cases) != 96 || len(ruleKeys) != 360 {
		t.Fatalf("got %d cases and %d rule keys, want 96 and 360", len(cases), len(ruleKeys))
	}
}

func TestPublicTapersAndCorruptionChecks(t *testing.T) {
	repo := realRepoRoot(t)
	siteRoot := filepath.Join(repo, "site")
	out := filepath.Join(t.TempDir(), "dist")
	if err := buildSite(siteRoot, repo, out); err != nil {
		t.Fatal(err)
	}

	raw, bundle, err := loadTapers(out)
	if err != nil {
		t.Fatalf("loadTapers(out): %v", err)
	}
	tapers := bundle["tapers"].(map[string]any)
	opusParams := tapers["opus"].(map[string]any)["params"].(map[string]any)
	ttl, ok := exactInt(opusParams["cache_ttl_sec"])
	if !ok || ttl != 1800 {
		t.Fatalf("expected opus cache_ttl_sec=1800, got %v", opusParams["cache_ttl_sec"])
	}
	if len(taperParamKeys) != 21 {
		t.Fatalf("expected 21 required taper param keys, got %d", len(taperParamKeys))
	}
	for profile, want := range map[string]string{"opus": "gpt-6-2-sol", "gpt-6-2-sol": "opus", "default": ""} {
		taper, ok := tapers[profile].(map[string]any)
		if !ok {
			t.Fatalf("missing public taper %s", profile)
		}
		params := taper["params"].(map[string]any)
		if got, present := params["replacement"].(string); got != want || present != (want != "") {
			t.Fatalf("replacement for %s = %v, want %q (empty means absent)", profile, params["replacement"], want)
		}
	}

	// Checksum mismatch rejected.
	badRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(badRoot, "tapers"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badRoot, filepath.FromSlash(tapersBundleRel)), append(bytes.Clone(raw), ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badRoot, filepath.FromSlash(tapersChecksumRel)), tapersChecksum(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadTapers(badRoot); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}

	changes := []string{
		"source", "alias", "case", "up-deny", "param", "mode", "budget-order", "quota-order", "pair", "unknown",
		"replacement-type", "replacement-empty", "replacement-id", "replacement-missing-required", "replacement-extra",
		"wildcard-direction", "up-cold-deny",
	}
	for _, change := range changes {
		t.Run(change, func(t *testing.T) {
			var data map[string]any
			if err := json.Unmarshal(raw, &data); err != nil {
				t.Fatal(err)
			}
			taper := data["tapers"].(map[string]any)["default"].(map[string]any)
			params := taper["params"].(map[string]any)
			rules := taper["rules"].(map[string]any)
			switch change {
			case "source":
				taper["source"] = taper["source"].(string) + " "
			case "alias":
				taper["aliases"] = append(taper["aliases"].([]any), "opus")
			case "case":
				delete(rules, "up/*/*/*/*")
			case "up-deny":
				rules["up/*/*/*/*"] = map[string]any{"deny": "blocked"}
			case "wildcard-direction":
				rules["*/*/*/cold/*"] = map[string]any{"deny": "blocked"}
			case "up-cold-deny":
				rules["up/*/*/cold/*"] = map[string]any{"deny": "blocked"}
			case "param":
				params["cache_ttl_sec"] = 99999
			case "replacement-type":
				params["replacement"] = true
			case "replacement-empty":
				params["replacement"] = ""
			case "replacement-id":
				params["replacement"] = "GPT 6.2"
			case "replacement-missing-required":
				params["replacement"] = "opus"
				delete(params, "min_steps")
			case "replacement-extra":
				params["replacement"] = "opus"
				params["extra"] = "opus"
			case "mode":
				params["arbiter_mode"] = "invalid"
			case "budget-order":
				params["budget_critical_pct"] = params["budget_tight_pct"]
			case "quota-order":
				params["quota_critical_pct"] = params["quota_tight_pct"]
			case "pair":
				pairs, ok := taper["pairs"].(map[string]any)
				if !ok {
					pairs = map[string]any{}
					taper["pairs"] = pairs
				}
				pairs["bad pair"] = map[string]any{"status": "bust", "reason": "bad"}
			case "unknown":
				taper["overlay"] = map[string]any{}
			}
			mutated, err := json.Marshal(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := validateTapers(mutated); err == nil {
				t.Fatalf("expected taper validation error for %s", change)
			}
		})
	}
}
