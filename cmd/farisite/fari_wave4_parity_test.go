package main

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

func refASCIILower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func refNormalizeModelAlias(s string) string {
	t := refASCIILower(strings.TrimSpace(s))
	t = strings.ReplaceAll(t, "_", "-")
	t = strings.ReplaceAll(t, " ", "-")
	return strings.Trim(t, "-")
}

func TestFarisiteWave4FariBoundariesAndParity(t *testing.T) {
	// 1. exactInt parity across int64 extremes, json.Number, floats, NaN/Inf, overflow.
	if n, ok := exactInt(json.Number("9223372036854775807")); !ok || n != math.MaxInt64 {
		t.Fatalf("MaxInt64 failed: %d, %v", n, ok)
	}
	if n, ok := exactInt(json.Number("-9223372036854775808")); !ok || n != math.MinInt64 {
		t.Fatalf("MinInt64 failed: %d, %v", n, ok)
	}
	for _, bad := range []any{
		json.Number("9223372036854775808"),
		json.Number("1e3"),
		"12",
		1.5,
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
		nil,
	} {
		if n, ok := exactInt(bad); ok {
			t.Fatalf("expected exactInt(%v) to fail, got %d", bad, n)
		}
	}
	if fe, err := farivalidate.TryFarisiteExactIntStr("95"); err != nil || !fe.Ok || fe.Val != 95 {
		t.Fatalf("TryFarisiteExactIntStr(95) failed: %+v err=%v", fe, err)
	}

	// 2. Non-ASCII UTF-8 preservation across HTML escape, safeJSON, and model alias normalization.
	utf8Cases := []string{
		"catēna",
		"Fides — isn’t <script>&\"'ok'</script>",
		"日本語テスト — 🚀 <a&\"b\">",
		`{"latin":"catēna","fides":"isn’t — </script>"}`,
	}
	for _, tc := range utf8Cases {
		esc, err := farivalidate.TryFarisiteHtmlEscape(tc)
		if err != nil {
			t.Fatalf("TryFarisiteHtmlEscape(%q) err=%v", tc, err)
		}
		if want := html.EscapeString(tc); esc != want {
			t.Fatalf("TryFarisiteHtmlEscape(%q) = %q, want %q", tc, esc, want)
		}
		js, err := farivalidate.TryFarisiteSafeJsonEscapeCloseTag(tc)
		if err != nil {
			t.Fatalf("TryFarisiteSafeJsonEscapeCloseTag(%q) err=%v", tc, err)
		}
		if want := strings.ReplaceAll(tc, "</", `<\/`); js != want {
			t.Fatalf("TryFarisiteSafeJsonEscapeCloseTag(%q) = %q, want %q", tc, js, want)
		}
	}

	// 3. Large >32KB safeJSON with non-ASCII runes and `</script>` straddling a 16KB chunk boundary.
	prefix := strings.Repeat("a", 16380) + "catēna<"
	payload := map[string]string{
		"lead": prefix,
		"tag":  "/script> — isn’t </script> " + strings.Repeat("界", 6000),
	}
	gotSafe, err := safeJSON(payload)
	if err != nil {
		t.Fatalf("safeJSON(payload) err=%v", err)
	}
	var rawBuf strings.Builder
	enc := json.NewEncoder(&rawBuf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	wantSafe := strings.ReplaceAll(strings.TrimSuffix(rawBuf.String(), "\n"), "</", `<\/`)
	if gotSafe != wantSafe {
		t.Fatalf("large safeJSON mismatch: len(got)=%d len(want)=%d", len(gotSafe), len(wantSafe))
	}
	if !strings.Contains(gotSafe, "catēna") || !strings.Contains(gotSafe, "isn’t") || !strings.Contains(gotSafe, "—") || strings.Contains(gotSafe, "</") {
		t.Fatalf("large safeJSON corrupted UTF-8 or missed </ escape")
	}

	// 4. Live committed collection.json round-trip through safeJSON must preserve "ca·tē·na", "’", and "—".
	colRaw, err := os.ReadFile(filepath.Join("..", "..", "collection.json"))
	if err != nil {
		t.Fatalf("read collection.json: %v", err)
	}
	var colVal any
	if err := json.Unmarshal(colRaw, &colVal); err != nil {
		t.Fatalf("unmarshal collection.json: %v", err)
	}
	colSafe, err := safeJSON(colVal)
	if err != nil {
		t.Fatalf("safeJSON(collection.json) err=%v", err)
	}
	if !strings.Contains(colSafe, "ca·tē·na") {
		t.Fatalf("collection.json safeJSON dropped non-ASCII from ca·tē·na")
	}
	if !strings.Contains(colSafe, "worker’s disclosed history — including dissent, appeals, and refuted claims — against") {
		t.Fatalf("collection.json safeJSON dropped curly apostrophe or em-dash on Fides card")
	}

	// 5. normalizeModelAlias fixed expected values (including non-ASCII) + cap (256) vs cap+1 (257).
	for _, tc := range []struct {
		in, want string
	}{
		{" GPT_5  Pro ", "gpt-5--pro"},
		{"opus_4-1", "opus-4-1"},
		{"claude/sonnet", "claude/sonnet"},
		{"CATēna_Pro", "catēna-pro"},
		{"", ""},
	} {
		fGot, ferr := farivalidate.TryFarisiteNormalizeModelAlias(tc.in)
		if ferr != nil || fGot != tc.want {
			t.Fatalf("TryFarisiteNormalizeModelAlias(%q) = %q err=%v, want %q", tc.in, fGot, ferr, tc.want)
		}
	}
	atCap256 := strings.Repeat("A", 256)
	if got, err := farivalidate.TryFarisiteNormalizeModelAlias(atCap256); err != nil || got != strings.Repeat("a", 256) {
		t.Fatalf("cap 256 failed: len=%d err=%v", len(got), err)
	}
	if _, err := farivalidate.TryFarisiteNormalizeModelAlias(strings.Repeat("A", 257)); err == nil {
		t.Fatal("expected TryFarisiteNormalizeModelAlias to reject cap+1 (257 bytes)")
	}
	if _, err := farivalidate.TryFarisiteHtmlEscape(strings.Repeat("a", 4096)); err != nil {
		t.Fatalf("TryFarisiteHtmlEscape cap 4096 failed: %v", err)
	}
	if _, err := farivalidate.TryFarisiteHtmlEscape(strings.Repeat("a", 4097)); err == nil {
		t.Fatal("expected TryFarisiteHtmlEscape to reject cap+1 (4097 bytes)")
	}

	// 6. Manifest path filter/sort cap (2048) vs cap+1 (2049).
	paths2048 := make([]string, 2048)
	for i := range paths2048 {
		paths2048[i] = fmt.Sprintf("dir/file-%04d.txt", 2047-i)
	}
	sortedPaths, err := farivalidate.TryFarisiteFilterSortManifestPaths(paths2048)
	if err != nil || len(sortedPaths) != 2048 || sortedPaths[0] != "dir/file-0000.txt" || sortedPaths[2047] != "dir/file-2047.txt" {
		t.Fatalf("TryFarisiteFilterSortManifestPaths cap 2048 failed: len=%d err=%v", len(sortedPaths), err)
	}
	paths2049 := append(paths2048, "dir/file-2048.txt")
	if _, err := farivalidate.TryFarisiteFilterSortManifestPaths(paths2049); err == nil {
		t.Fatal("expected TryFarisiteFilterSortManifestPaths to reject cap+1 (2049 entries)")
	}

	// 7. fitUTF8Prefix multi-byte UTF-8 boundary without splitting runes.
	clamped := fitUTF8Prefix(strings.Repeat("界", 20), 10)
	if !utf8.ValidString(clamped) || len(clamped) != 9 {
		t.Fatalf("fitUTF8Prefix failed on multi-byte runes: len=%d valid=%v", len(clamped), utf8.ValidString(clamped))
	}

	// 8. Taper lookup matrix cardinality invariants & SVG / collection / audit safety traps.
	cases, err := farivalidate.TryFarisiteTaperCases()
	if err != nil || len(cases) != 96 {
		t.Fatalf("expected 96 taper cases, got %d err=%v", len(cases), err)
	}
	keySet := make(map[string]struct{})
	for _, st := range cases {
		ords, oerr := farivalidate.TryFarisiteTaperLookupOrder(st)
		if oerr != nil || len(ords) != 16 {
			t.Fatalf("TryFarisiteTaperLookupOrder(%+v) failed: len=%d err=%v", st, len(ords), oerr)
		}
		for _, k := range ords {
			keySet[k] = struct{}{}
		}
	}
	if len(keySet) != 360 {
		t.Fatalf("expected 360 unique taper rule keys, got %d", len(keySet))
	}

	// 9. Seq<Utf8> item_size / item_size+1 validation (proves emitgo shared validator fix).
	for _, n := range []int{64, 65, 128} {
		id := strings.Repeat("r", n)
		res, verr := farivalidate.TryFarisiteValidateCollection(farivalidate.CollectionCheckInF5{
			Components:         []farivalidate.CollectionCompInF5{{Id: "a", Tier: "Core", Repo: "https://x", RoleTrimmed: "r", GateTrimmed: "g"}},
			CompTiersValid:     []bool{true},
			ResearchIds:        []string{id},
			ResearchTiersValid: []bool{true},
			ReproChunks:        1, ReproChunkBytes: 4, ReproLastChunkBytes: 4, ReproBytes: 4,
		})
		if verr != nil || !res.Ok {
			t.Fatalf("ResearchIds len %d should succeed, got %+v err=%v", n, res, verr)
		}
		issues, perr := farivalidate.TryFarisiteAuditCollectPageIssues(farivalidate.PageAuditInF5{
			DupIds:            []string{id},
			MissingPaintFrags: []string{id},
		})
		if perr != nil || len(issues) != 2 {
			t.Fatalf("PageAuditInF5 DupIds/MissingPaintFrags len %d should succeed, got %v err=%v", n, issues, perr)
		}
	}
	if _, verr := farivalidate.TryFarisiteValidateCollection(farivalidate.CollectionCheckInF5{
		Components:         []farivalidate.CollectionCompInF5{{Id: "a", Tier: "Core", Repo: "https://x", RoleTrimmed: "r", GateTrimmed: "g"}},
		CompTiersValid:     []bool{true},
		ResearchIds:        []string{strings.Repeat("r", 129)},
		ResearchTiersValid: []bool{true},
	}); verr == nil {
		t.Fatal("ResearchIds len 129 (cap+1) should fail validation")
	}
	if _, perr := farivalidate.TryFarisiteAuditCollectPageIssues(farivalidate.PageAuditInF5{
		DupIds: []string{strings.Repeat("d", 129)},
	}); perr == nil {
		t.Fatal("PageAuditInF5 DupIds len 129 (cap+1) should fail validation")
	}
	for _, n := range []int{128, 129, 256} {
		if got, berr := farivalidate.TryFarisiteCheckBannerSvgIssues([]string{strings.Repeat("e", n)}, true); berr != nil || len(got) != 2 {
			t.Fatalf("BannerSvgIssues len %d should succeed, got len=%d err=%v", n, len(got), berr)
		}
	}
	if _, berr := farivalidate.TryFarisiteCheckBannerSvgIssues([]string{strings.Repeat("e", 257)}, false); berr == nil {
		t.Fatal("BannerSvgIssues len 257 (cap+1) should fail validation")
	}

	// 10. Widened AtlasCardInF5 (>128B gate, >512B role, Unicode search) and non-truncating >512B sync stale error.
	longGate := strings.Repeat("G", 220)
	longRole := strings.Repeat("R", 600)
	cardRes, cerr := farivalidate.TryFarisiteBuildAtlasCardHtml(farivalidate.AtlasCardInF5{
		Id: "Ecole", Latin: "école", Tier: "Core", Role: longRole, Gate: longGate, Group: "core",
		HeadHtml: "<h3>Ecole</h3>", RepoUrl: "https://example.test/repo", SearchLower: "ecole école " + strings.ToLower(longGate),
	})
	if cerr != nil || !cardRes.F0 || !strings.Contains(cardRes.F1, longGate) || !strings.Contains(cardRes.F1, longRole) || !strings.Contains(cardRes.F1, "école") {
		t.Fatalf("widened AtlasCard failed: ok=%v err=%v", cardRes.F0, cerr)
	}
	longStale := strings.Repeat("repo/site/styles/tokens.css, ", 25)
	if len(longStale) <= 512 {
		t.Fatalf("test setup error: len(longStale)=%d", len(longStale))
	}
	syncRes, serr := farivalidate.TryFarisiteSyncFinishCheck(longStale, true)
	if serr != nil || syncRes.F0 || syncRes.F1 != "out of date: "+longStale {
		t.Fatalf("SyncFinishCheck >512B truncated or failed: ok=%v len=%d err=%v", syncRes.F0, len(syncRes.F1), serr)
	}
	if res, err := farivalidate.TryFarisiteCheckSvgElement(false, "", "script", "", nil, nil, farivalidate.F5Set[string]{}); err != nil || res.F0 {
		t.Fatalf("expected <script> SVG element rejection, got %+v err=%v", res, err)
	}
	if res, err := farivalidate.TryFarisiteCheckSvgElement(false, "", "path", "", []string{"onload"}, []string{"alert(1)"}, farivalidate.F5Set[string]{}); err != nil || res.F0 {
		t.Fatalf("expected onload attr rejection, got %+v err=%v", res, err)
	}
	if res, err := farivalidate.TryFarisiteCheckSvgElement(false, "", "use", "", []string{"href"}, []string{"https://evil.example/x.svg"}, farivalidate.F5Set[string]{}); err != nil || res.F0 {
		t.Fatalf("expected external href rejection, got %+v err=%v", res, err)
	}
	if res, err := farivalidate.TryFarisiteValidateCollection(farivalidate.CollectionCheckInF5{}); err != nil || res.Ok {
		t.Fatalf("expected empty collection rejection, got %+v err=%v", res, err)
	}
	if issues, err := farivalidate.TryFarisiteAuditCheckCatalogCounts(farivalidate.CatalogCountCheckInF5{
		FileBase: "index.html", CatalogCount: 25, MentionedCounts: []int64{24, 25},
	}); err != nil || len(issues) != 1 {
		t.Fatalf("expected 1 catalog count issue, got %v err=%v", issues, err)
	}
}

func FuzzFarisiteFariParity(f *testing.F) {
	for _, s := range []string{
		"",
		" GPT_5  Pro ",
		"catēna — isn’t <b>&\"'x'</b>",
		`{"latin":"catēna","end":"</script>"}`,
		strings.Repeat("界", 80),
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		u256 := fitUTF8Prefix(s, 256)
		if !utf8.ValidString(u256) || len(u256) > 256 {
			t.Fatalf("fitUTF8Prefix invalid UTF-8 or over-cap: len=%d", len(u256))
		}
		alias, err := farivalidate.TryFarisiteNormalizeModelAlias(u256)
		if err != nil {
			t.Fatalf("TryFarisiteNormalizeModelAlias failed on valid 256B input: %v", err)
		}
		if want := refNormalizeModelAlias(u256); alias != want {
			t.Fatalf("normalizeModelAlias mismatch on %q: got %q want %q", u256, alias, want)
		}
		u1024 := fitUTF8Prefix(s, 1024)
		esc, err := farivalidate.TryFarisiteHtmlEscape(u1024)
		if err != nil {
			t.Fatalf("TryFarisiteHtmlEscape failed on bounded UTF-8: %v", err)
		}
		if want := html.EscapeString(u1024); esc != want {
			t.Fatalf("HTML escape mismatch on %q: got %q want %q", u1024, esc, want)
		}
		js, err := farivalidate.TryFarisiteSafeJsonEscapeCloseTag(u1024)
		if err != nil {
			t.Fatalf("TryFarisiteSafeJsonEscapeCloseTag failed: %v", err)
		}
		if want := strings.ReplaceAll(strings.TrimSuffix(u1024, "\n"), "</", `<\/`); js != want {
			t.Fatalf("safeJSON escape mismatch on %q: got %q want %q", u1024, js, want)
		}
	})
}
