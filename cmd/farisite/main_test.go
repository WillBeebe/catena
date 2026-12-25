package main

import (
	"bytes"
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/WillBeebe/catena/cmd/farisite/atlassurface"
	"github.com/WillBeebe/catena/cmd/farisite/tierpolicy"
)

func realRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if !isRepoRoot(dir) {
		t.Fatalf("expected Catena repo root at %s", dir)
	}
	return dir
}

func collectRelFiles(t *testing.T, root string) map[string][]byte {
	t.Helper()
	files := make(map[string][]byte)
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestBuildOutputFilesIdempotenceAndHygiene(t *testing.T) {
	repo := realRepoRoot(t)
	siteRoot := filepath.Join(repo, "site")
	out := filepath.Join(t.TempDir(), "dist")

	var stdout bytes.Buffer
	if err := run([]string{"-site", siteRoot, "-repo", repo, "-out", out}, &stdout); err != nil {
		t.Fatalf("farisite build failed: %v", err)
	}
	if !strings.Contains(stdout.String(), "Built ") {
		t.Fatalf("unexpected build output: %q", stdout.String())
	}
	// Second build into same output dir must remain clean and idempotent.
	if err := buildSite(siteRoot, repo, out); err != nil {
		t.Fatalf("second idempotent build failed: %v", err)
	}

	gotFiles := collectRelFiles(t, out)
	expected := []string{
		"index.html",
		"vercel.json",
		guidesBundleRel,
		guidesChecksumRel,
		tapersBundleRel,
		tapersChecksumRel,
	}
	expected = append(expected, siteAssets...)
	slices.Sort(expected)

	gotNames := make([]string, 0, len(gotFiles))
	for k := range gotFiles {
		gotNames = append(gotNames, k)
	}
	slices.Sort(gotNames)
	if !slices.Equal(gotNames, expected) {
		t.Fatalf("dist files mismatch:\ngot:  %v\nwant: %v", gotNames, expected)
	}
	for name, data := range gotFiles {
		if len(data) == 0 {
			t.Fatalf("empty output asset %s", name)
		}
	}

	// Shared & identity assets copied verbatim.
	for _, asset := range []string{"tokens.css", "shell.css", "blueprint.css", "atlas.css", "identity.css", "identity.js", "favicon.svg", "device-dark.svg", "device-light.svg", "preview.png", "ecosystem.js", "engineering.html"} {
		srcBytes, err := os.ReadFile(filepath.Join(siteRoot, asset))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(gotFiles[asset], srcBytes) {
			t.Fatalf("%s was not copied verbatim", asset)
		}
	}
	idCSS := string(gotFiles["identity.css"])
	if strings.Contains(idCSS, "@import") || strings.Contains(idCSS, "url(") {
		t.Fatal("identity.css must not use @import or url()")
	}

	// Strict hygiene & forbidden patterns across built outputs + collection.json.
	forbidden := []string{
		"/tmp/", "~/repos/", "/Users/", "/home/",
		"../shared/", "../comlink", "../nexum", "../fari", "../nectere",
		"_research/", "DESIGN_SYSTEM", "fairi.fyi", "shields.io",
		"ContainerLabs", "uncommitted local WIP", "Elora", "Hestia", "23 Mothers",
		"origin-comlink",
	}
	scanFiles := []string{
		filepath.Join(out, "index.html"),
		filepath.Join(out, "engineering.html"),
		filepath.Join(out, "atlas.html"),
		filepath.Join(out, "style.css"),
		filepath.Join(out, "identity.css"),
		filepath.Join(out, "atlas.css"),
		filepath.Join(out, "site.js"),
		filepath.Join(out, "identity.js"),
		filepath.Join(out, "atlas.js"),
		filepath.Join(out, "ecosystem.js"),
		filepath.Join(out, "fonts.css"),
		filepath.Join(out, "favicon.svg"),
		filepath.Join(out, "device-dark.svg"),
		filepath.Join(out, "device-light.svg"),
		filepath.Join(out, "agents.md"),
		filepath.Join(repo, "collection.json"),
	}
	for _, p := range scanFiles {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		txt := string(raw)
		if m := placeholderRE.FindString(txt); m != "" {
			t.Fatalf("unresolved placeholder %s in %s", m, filepath.Base(p))
		}
		for _, bad := range forbidden {
			if strings.Contains(txt, bad) {
				t.Fatalf("forbidden pattern %q found in %s", bad, filepath.Base(p))
			}
		}
	}

	for _, htmlName := range []string{"index.html", "engineering.html", "atlas.html"} {
		txt := string(gotFiles[htmlName])
		for _, bad := range []string{`id="agent-brief"`, "data-eco-brief-open", "cdn.", "gstatic.com"} {
			if strings.Contains(txt, bad) {
				t.Fatalf("disallowed markup %q in %s", bad, htmlName)
			}
		}
		ids, _, _ := parsePageHTML(txt)
		for id, count := range ids {
			if count > 1 {
				t.Fatalf("duplicate id %q in %s", id, htmlName)
			}
		}
	}

	// Non-clean output dir checks.
	for _, extra := range []string{"guides/other.json", "tapers/other.json", "fonts/other.woff2"} {
		extraPath := filepath.Join(out, filepath.FromSlash(extra))
		if err := os.WriteFile(extraPath, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := buildSite(siteRoot, repo, out); err == nil || !strings.Contains(err.Error(), "non-clean") {
			t.Fatalf("expected non-clean error for %s, got %v", extra, err)
		}
		if err := os.Remove(extraPath); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCorePromotionInCollectionAndReadme(t *testing.T) {
	repo := realRepoRoot(t)
	doc, _, err := loadCollection(repo)
	if err != nil {
		t.Fatalf("loadCollection: %v", err)
	}
	if len(doc.Components) != 12 {
		t.Fatalf("components len = %d, want 12", len(doc.Components))
	}
	if len(doc.Research) != 2 {
		t.Fatalf("research len = %d, want 2", len(doc.Research))
	}

	allEntries := make(map[string]collectionComponent, len(doc.Components)+len(doc.Research))
	for _, c := range doc.Components {
		allEntries[c.ID] = c
	}
	for _, r := range doc.Research {
		allEntries[r.ID] = r
	}

	requiredCore := []string{
		"Comlink", "Nexum", "Fari", "Nectere",
		"Fides", "Fabrica", "Vestigium", "Eventum",
		"Speculum", "Cogitamus", "Memoria", "Posta",
	}
	for _, name := range requiredCore {
		comp, ok := allEntries[name]
		if !ok {
			t.Fatalf("missing component %s in collection.json", name)
		}
		if comp.Tier != "Core" {
			t.Errorf("component %s has tier %q, want %q", name, comp.Tier, "Core")
		}
	}

	// Posta is Core because its integration exists. Until two independent owners
	// have run the pilot, the catalog must say that they have not.
	if gate := allEntries["Posta"].Gate; !strings.Contains(gate, "two independent owners outstanding") {
		t.Errorf("Posta gate %q hides the outstanding pilot", gate)
	}

	// Verify retired/folded components remain removed and no active entry is marked archived.
	for _, retired := range []string{
		"Arbiter", "Casus", "Concordia", "Conspectus", "Forma",
		"Forum", "Instantia", "Legatus", "Pactum", "Portus",
		"Probatio", "Tessera", "Testis",
	} {
		if _, ok := allEntries[retired]; ok {
			t.Errorf("retired component %s unexpectedly present", retired)
		}
	}
	for _, c := range doc.Components {
		if c.Archived || c.Tier == "Archived" {
			t.Errorf("component %s unexpectedly marked archived", c.ID)
		}
	}

	// Verify README.md marks every required component under Core and never under Experiment.
	readmeBytes, err := os.ReadFile(filepath.Join(repo, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	readme := string(readmeBytes)
	for _, name := range requiredCore {
		if !strings.Contains(readme, name) {
			t.Errorf("README.md missing component %s", name)
		}
	}
	for _, line := range strings.Split(readme, "\n") {
		if strings.Contains(line, "| **Experiment** |") {
			for _, name := range requiredCore {
				if strings.Contains(line, "`"+name+"`") {
					t.Errorf("README.md Experiment row still lists Core component %s: %s", name, line)
				}
			}
		}
	}
	if strings.Contains(readme, "## Workspace evidence experiment") {
		t.Errorf("README.md still labels Conspectus section as experiment")
	}

	// Verify ROADMAP.md marks all 7 core-set projects as Core and frames Catena as a distributed cognitive architecture.
	roadmapBytes, err := os.ReadFile(filepath.Join(repo, "ROADMAP.md"))
	if err != nil {
		t.Fatal(err)
	}
	roadmap := string(roadmapBytes)
	if !strings.Contains(strings.ToLower(roadmap), "distributed cognitive architecture") {
		t.Errorf("ROADMAP.md must refer to Catena as a distributed cognitive architecture")
	}
	for _, coreName := range []string{"Comlink", "Nexum", "Fari", "Nectere", "Cogitamus", "Memoria", "Eventum"} {
		wantRow := "[" + coreName + "]("
		found := false
		for _, line := range strings.Split(roadmap, "\n") {
			if strings.Contains(line, wantRow) && strings.Contains(line, "| **Core** |") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("ROADMAP.md missing **Core** table entry for %s", coreName)
		}
	}

	// Verify folded Speculum & Vestigium spotlights are Core and use consolidated commands.
	wantSpotCmd := map[string]string{
		"#map/workspace":  "go test ./conspectus/...",
		"#map/replay":     "go test ./regression/...",
		"#labs/vestigium": "go run ./cmd/vestigium demo",
	}
	seenSpot := make(map[string]bool)
	for _, rawSpot := range doc.Spotlights {
		var sp struct {
			Tag   string `json:"tag"`
			Cmd   string `json:"cmd"`
			Route string `json:"route"`
		}
		if err := json.Unmarshal(rawSpot, &sp); err != nil {
			t.Fatal(err)
		}
		if want, ok := wantSpotCmd[sp.Route]; ok {
			seenSpot[sp.Route] = true
			if strings.Contains(strings.ToUpper(sp.Tag), "EXPERIMENT") {
				t.Errorf("spotlight %s still tagged as experiment: %q", sp.Route, sp.Tag)
			}
			if sp.Cmd != want {
				t.Errorf("spotlight %s cmd = %q, want %q", sp.Route, sp.Cmd, want)
			}
		}
	}
	for route := range wantSpotCmd {
		if !seenSpot[route] {
			t.Errorf("missing consolidated spotlight %s", route)
		}
	}
}

func TestHomepageEngineeringAtlasAndVercelContracts(t *testing.T) {
	repo := realRepoRoot(t)
	siteRoot := filepath.Join(repo, "site")
	out := filepath.Join(t.TempDir(), "dist")
	if err := buildSite(siteRoot, repo, out); err != nil {
		t.Fatalf("buildSite: %v", err)
	}
	doc, _, err := loadCollection(repo)
	if err != nil {
		t.Fatal(err)
	}

	indexBytes, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	index := string(indexBytes)

	// Embedded agents.md matches site/agents.md verbatim.
	briefRE := regexp.MustCompile(`(?s)<textarea id="agent-instructions"[^>]*>(.*?)</textarea>`)
	m := briefRE.FindStringSubmatch(index)
	if m == nil {
		t.Fatal("missing #agent-instructions textarea in index.html")
	}
	agentsBytes, err := os.ReadFile(filepath.Join(out, "agents.md"))
	if err != nil {
		t.Fatal(err)
	}
	if html.UnescapeString(m[1]) != string(agentsBytes) {
		t.Fatal("embedded #agent-instructions differs from agents.md")
	}
	if !strings.Contains(m[1], doc.Meta.NexumVersion) {
		t.Fatalf("agents brief missing nexum version %s", doc.Meta.NexumVersion)
	}

	// Embedded fixtures digests match SHA-256.
	fxRE := regexp.MustCompile(`(?s)<script id="fixtures-data" type="application/json">(.*?)</script>`)
	fxMatch := fxRE.FindStringSubmatch(index)
	if fxMatch == nil {
		t.Fatal("missing #fixtures-data script in index.html")
	}
	var embeddedFx map[string]fixtureDigest
	if err := json.Unmarshal([]byte(fxMatch[1]), &embeddedFx); err != nil {
		t.Fatalf("parse embedded fixtures: %v", err)
	}
	for k, want := range fixtureDigests(doc.Fixtures) {
		got, ok := embeddedFx[k]
		if !ok || got.Size != want.Size || got.SHA256 != want.SHA256 {
			t.Fatalf("fixture %s mismatch: got %+v want %+v", k, got, want)
		}
	}

	// Skip target, and every project readable without JavaScript.
	if !strings.Contains(index, `class="skip" href="#main"`) {
		t.Fatal("missing skip link")
	}
	if !strings.Contains(index, `<main id="main" tabindex="-1">`) {
		t.Fatal("missing <main id=\"main\">")
	}
	for _, needle := range []string{`id="collection"`, `id="collection/roadmap"`, `href="https://github.com/WillBeebe/catena/blob/main/ROADMAP.md"`} {
		if !strings.Contains(index, needle) {
			t.Fatalf("index.html missing %s", needle)
		}
	}
	for _, c := range append(slices.Clone(doc.Components), doc.Research...) {
		if !strings.Contains(index, `id="Project-`+c.ID+`"`) {
			t.Fatalf("index.html missing project %s", c.ID)
		}
	}
	if issues, err := checkSiteMapStars(out); err != nil || len(issues) != 0 {
		t.Fatalf("checkSiteMapStars(out) failed: err=%v issues=%v", err, issues)
	}

	// The family navigation keeps one order on every site: overview links on
	// overview pages, engineering links on engineering pages.
	navRE := regexp.MustCompile(`(?s)<nav class="top" aria-label="Catena ecosystem">(.*?)</nav>`)
	checkNav := func(name, page string, want []string) {
		t.Helper()
		m := navRE.FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("%s: missing family navigation", name)
		}
		prev := -1
		for _, link := range want {
			pos := strings.Index(m[1], link)
			if pos < 0 || pos <= prev {
				t.Fatalf("%s: broken family navigation at %q", name, link)
			}
			prev = pos
		}
	}
	checkNav("index.html", index, []string{
		`>Catena</a>`,
		`<a href="https://nectere.fyi/">Nectere</a>`,
		`<a href="https://cogitamus.fyi/">Cogitamus</a>`,
		`<a href="https://fari.fyi/">Fari</a>`,
		`<a href="https://comlink.fyi/">Comlink</a>`,
		`<a href="https://nexum.fyi/">Nexum</a>`,
		`<a href="https://fari.fyi/memoria/">Memoria</a>`,
		`<a href="https://eventum.fyi/">Eventum</a>`,
		`./engineering.html`,
		`https://github.com/WillBeebe/catena#readme`,
	})

	ecoBytes, err := os.ReadFile(filepath.Join(out, "ecosystem.js"))
	if err != nil {
		t.Fatal(err)
	}
	eco := string(ecoBytes)
	if strings.Contains(eco, "memoria.fyi") || strings.Contains(eco, "localhost") || strings.Contains(eco, "ecosystem-mocks") {
		t.Fatal("ecosystem.js contains forbidden memoria.fyi/localhost/mock reference")
	}

	// Sections, and the deep links that other pages and older bookmarks use.
	for _, id := range []string{
		"together", "wire", "loop", "new", "map", "inspector", "labs", "collection", "start",
		"map/all", "map/worker", "map/build", "map/drill", "map/recheck", "map/call", "map/invite", "map/workspace", "map/replay", "map/lessons",
		"inspector/tamper", "inspector/height", "labs/portus", "labs/vestigium", "labs/v3", "labs/fari", "collection/guides",
	} {
		if !strings.Contains(index, `id="`+id+`"`) {
			t.Fatalf("index.html missing id=%q", id)
		}
	}
	for _, rawSpot := range doc.Spotlights {
		var sp struct {
			Route string `json:"route"`
		}
		if err := json.Unmarshal(rawSpot, &sp); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(sp.Route, "#") && !strings.Contains(index, `id="`+strings.TrimPrefix(sp.Route, "#")+`"`) {
			t.Fatalf("index.html missing spotlight target %s", sp.Route)
		}
	}
	for _, req := range []string{
		`data-root="." data-project="catena" data-page="index"`,
		`./fonts.css`, `./tokens.css`, `./shell.css`, `./identity.css`, `./style.css`,
		`./ecosystem.js`, `./identity.js`, `./site.js`, `./favicon.svg`,
		`The missing day`, `Both machines agree. Where did March 1 go?`,
	} {
		if !strings.Contains(index, req) {
			t.Fatalf("index.html missing %q", req)
		}
	}
	// The thinking loop is explained on the overview and on the engineering page.
	for _, name := range []string{"Nectere", "Cogitamus", "Memoria", "Fari", "Nexum", "Comlink", "Eventum"} {
		if !strings.Contains(index, `data-turn="`) || !strings.Contains(index, `aria-label="`+name+`"`) {
			t.Fatalf("index.html thinking loop missing %s", name)
		}
	}

	// Engineering page contracts.
	engBytes, err := os.ReadFile(filepath.Join(out, "engineering.html"))
	if err != nil {
		t.Fatal(err)
	}
	eng := string(engBytes)
	for _, req := range []string{
		`data-root="." data-project="catena" data-page="engineering"`,
		`./fonts.css`, `./tokens.css`, `./shell.css`, `./blueprint.css`, `./identity.css`, `./ecosystem.js`,
		`id="chart"`, `id="loop"`, `id="wire-envelope"`, `id="ratios"`, `id="four-track"`, `id="notes"`, `id="limits"`,
		`VerifyTaskHandoffsV3</code> checks a batch, up to 64 in parallel`,
	} {
		if !strings.Contains(eng, req) {
			t.Fatalf("engineering.html missing %s", req)
		}
	}
	checkNav("engineering.html", eng, []string{
		`>Catena</a>`,
		`https://nectere.fyi/engineering.html`,
		`https://cogitamus.fyi/engineering.html`,
		`https://fari.fyi/engineering.html`,
		`https://comlink.fyi/engineering.html`,
		`https://nexum.fyi/engineering.html`,
		`https://fari.fyi/memoria/engineering.html`,
		`https://eventum.fyi/engineering.html`,
	})
	// Fifteen numbered parts in the drawing, each with its own note.
	for i := 1; i <= 15; i++ {
		n := strconv.Itoa(i)
		if !strings.Contains(eng, `<li id="c`+n+`">`) || !strings.Contains(eng, `href="#c`+n+`" aria-label="Note `+n+`"`) {
			t.Fatalf("engineering.html missing part or note %s", n)
		}
	}
	// The release table shows the exact revisions in collection.json.
	for name, pin := range doc.Qualification {
		if !strings.Contains(eng, pin.Commit) {
			t.Fatalf("engineering.html missing pinned %s commit %s", name, pin.Commit)
		}
	}

	// Atlas covers all entries with exact anchors, linked Fari atlas.css, and filters.
	atlasBytes, err := os.ReadFile(filepath.Join(out, "atlas.html"))
	if err != nil {
		t.Fatal(err)
	}
	atlas := string(atlasBytes)
	for _, req := range []string{
		"7 core systems",
		"5 core companions",
		"Core beyond the four layers (6)",
		`data-root="." data-project="catena" data-page="atlas"`,
		`./fonts.css`, `./tokens.css`, `./shell.css`, `./blueprint.css`, `./atlas.css`, `./identity.css`,
		`./ecosystem.js`, `./atlas.js`, `./favicon.svg`,
		`id="atlas-identities"`,
		`https://cogitamus.fyi/engineering.html`,
		`https://fari.fyi/memoria/engineering.html`,
		`https://eventum.fyi/engineering.html`,
		`Mater`,
	} {
		if !strings.Contains(atlas, req) {
			t.Fatalf("atlas.html missing %s", req)
		}
	}
	if strings.Contains(atlas, "catena-kit") {
		t.Fatal("atlas.html should not reference retired catena-kit")
	}
	for _, slug := range []string{
		"catena", "comlink", "nexum", "fari", "nectere", "cogitamus", "memoria", "eventum",
		"speculum", "vestigium", "fabrica", "nectere-extensions", "fides", "posta",
	} {
		if !strings.Contains(atlas, `data-identity-slug="`+slug+`"`) {
			t.Fatalf("atlas.html missing 14-identity card for %s", slug)
		}
	}
	for _, retiredSlug := range []string{
		"legatus", "instantia", "pactum", "concordia", "forum", "conspectus",
	} {
		if strings.Contains(atlas, `data-identity-slug="`+retiredSlug+`"`) {
			t.Fatalf("atlas.html still contains retired identity card %s", retiredSlug)
		}
	}
	if strings.Contains(atlas, "<style>") {
		t.Fatal("atlas.html should load Fari-compiled atlas.css rather than inline <style>")
	}
	for _, c := range append(slices.Clone(doc.Components), doc.Research...) {
		if !strings.Contains(atlas, `id="`+c.ID+`"`) || !strings.Contains(atlas, `data-atlas-id="`+c.ID+`"`) {
			t.Fatalf("atlas.html missing entry %s", c.ID)
		}
	}
	for _, f := range []string{"all", "Core", "core-layer", "core-component", "Research", "Experiment"} {
		if !strings.Contains(atlas, `data-atlas-filter="`+f+`"`) {
			t.Fatalf("atlas.html missing filter %s", f)
		}
	}

	// Vercel config redirects, rewrites, headers, and loop prevention.
	var distVercel struct {
		BuildCommand    string `json:"buildCommand"`
		OutputDirectory string `json:"outputDirectory"`
		Redirects       []struct {
			Source      string `json:"source"`
			Destination string `json:"destination"`
			Permanent   bool   `json:"permanent"`
		} `json:"redirects"`
		Rewrites []struct {
			Source      string `json:"source"`
			Destination string `json:"destination"`
		} `json:"rewrites"`
		Headers []struct {
			Source  string `json:"source"`
			Headers []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"headers"`
		} `json:"headers"`
	}
	distVercelBytes, err := os.ReadFile(filepath.Join(out, "vercel.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(distVercelBytes, &distVercel); err != nil {
		t.Fatal(err)
	}
	if distVercel.BuildCommand != "" || distVercel.OutputDirectory != "." {
		t.Fatalf("dist vercel.json buildCommand=%q outputDirectory=%q", distVercel.BuildCommand, distVercel.OutputDirectory)
	}
	allSources := make(map[string]bool)
	bySrc := make(map[string][]struct {
		Destination string
		Permanent   bool
	})
	for _, r := range distVercel.Redirects {
		if r.Source == r.Destination {
			t.Fatalf("self-redirect on %s", r.Source)
		}
		allSources[r.Source] = true
		bySrc[r.Source] = append(bySrc[r.Source], struct {
			Destination string
			Permanent   bool
		}{r.Destination, r.Permanent})
	}
	rewritesBySrc := make(map[string]string)
	for _, rw := range distVercel.Rewrites {
		rewritesBySrc[rw.Source] = rw.Destination
	}
	mountedSubpaths := []string{"extensions"}
	for _, slug := range mountedSubpaths {
		rules := bySrc["/"+slug]
		if len(rules) != 1 || rules[0].Permanent || rules[0].Destination != "/"+slug+"/" {
			t.Fatalf("invalid trailing-slash redirect for /%s: %+v", slug, rules)
		}
		rootDst, okRoot := rewritesBySrc["/"+slug+"/"]
		pathDst, okPath := rewritesBySrc["/"+slug+"/:path*"]
		if !okRoot || !strings.HasPrefix(rootDst, "https://") || !strings.HasSuffix(rootDst, "/") {
			t.Fatalf("missing or invalid root rewrite for /%s/: %q", slug, rootDst)
		}
		if !okPath || !strings.HasPrefix(pathDst, "https://") || !strings.HasSuffix(pathDst, "/:path*") {
			t.Fatalf("missing or invalid path rewrite for /%s/:path*: %q", slug, pathDst)
		}
	}
	for _, retiredRewrite := range []string{"concordia", "forum", "instantia", "legatus"} {
		if dst, ok := rewritesBySrc["/"+retiredRewrite+"/"]; ok {
			t.Fatalf("retired rewrite /%s/ unexpectedly present -> %s", retiredRewrite, dst)
		}
		if dst, ok := rewritesBySrc["/"+retiredRewrite+"/:path*"]; ok {
			t.Fatalf("retired rewrite /%s/:path* unexpectedly present -> %s", retiredRewrite, dst)
		}
	}
	permanentRedirects := map[string]string{
		"concordia":  "https://catena.fyi/extensions/",
		"conspectus": "https://speculum.fyi/",
		"instantia":  "https://speculum.fyi/",
		"legatus":    "https://nectere.fyi/",
		"forum":      "https://comlink.fyi/",
	}
	for slug, wantDst := range permanentRedirects {
		for _, src := range []string{"/" + slug, "/" + slug + "/:path*"} {
			rules := bySrc[src]
			if len(rules) != 1 || !rules[0].Permanent || rules[0].Destination != wantDst {
				t.Fatalf("invalid permanent redirect for %s: %+v, want %s (permanent=true)", src, rules, wantDst)
			}
		}
	}
	domainRedirects := map[string]string{
		"eventum": "https://eventum.fyi/",
	}
	for slug, wantDst := range domainRedirects {
		for _, src := range []string{"/" + slug, "/" + slug + "/"} {
			rules := bySrc[src]
			if len(rules) != 1 || rules[0].Permanent || rules[0].Destination != wantDst {
				t.Fatalf("invalid %s redirect for %s: %+v", slug, src, rules)
			}
		}
	}
	for _, r := range distVercel.Redirects {
		if strings.HasPrefix(r.Destination, "/") {
			base := strings.SplitN(r.Destination, "#", 2)[0]
			if allSources[base] {
				t.Fatalf("potential redirect loop on %s -> %s", r.Source, r.Destination)
			}
		}
	}

	// Markdown relative links in README.md and ROADMAP.md must resolve.
	linkRE := regexp.MustCompile(`\]\(([^)]+)\)`)
	for _, mdName := range []string{"README.md", "ROADMAP.md"} {
		mdPath := filepath.Join(repo, mdName)
		raw, err := os.ReadFile(mdPath)
		if err != nil {
			t.Fatal(err)
		}
		for _, lm := range linkRE.FindAllStringSubmatch(string(raw), -1) {
			target := lm[1]
			if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
				strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			pathPart := strings.SplitN(target, "#", 2)[0]
			if pathPart == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(pathPart))); err != nil {
				t.Errorf("%s broken relative link: %s", mdName, target)
			}
		}
	}
}

func TestSiteMapStarsAuditCatchesStaleTrips(t *testing.T) {
	dir := t.TempDir()
	validHTML := `<svg><a class="st" data-st="Nexum"></a></svg><ul><li id="Project-Nexum"><h4><a href="https://nexum.fyi">Nexum</a></h4><p>ok</p></li></ul>`
	validJS := "var TRIPS = {\n  build: [\"V\", [\"Nexum\"], \"ok\"]\n};\n"
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(validHTML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "site.js"), []byte(validJS), 0o644); err != nil {
		t.Fatal(err)
	}
	if issues, err := checkSiteMapStars(dir); err != nil || len(issues) != 0 {
		t.Fatalf("valid map/trips reported issues: err=%v issues=%v", err, issues)
	}

	staleJS := "var TRIPS = {\n  replay: [\"V\", [\"Nexum\", \"Instantia\"], \"stale\"]\n};\n"
	if err := os.WriteFile(filepath.Join(dir, "site.js"), []byte(staleJS), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := checkSiteMapStars(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) == 0 || !strings.Contains(strings.Join(issues, "\n"), "Project-Instantia") {
		t.Fatalf("expected missing Project-Instantia issue, got %v", issues)
	}

	if err := os.WriteFile(filepath.Join(dir, "site.js"), []byte(validJS), 0o644); err != nil {
		t.Fatal(err)
	}
	staleHTML := validHTML + `<a class="st" data-st="Pactum"></a>`
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(staleHTML), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err = checkSiteMapStars(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) == 0 || !strings.Contains(strings.Join(issues, "\n"), "Project-Pactum") {
		t.Fatalf("expected missing Project-Pactum issue, got %v", issues)
	}
}

func TestFariTierPolicyExhaustive(t *testing.T) {
	cases := []struct {
		tier       tierpolicy.Tier
		isLayer    bool
		isResearch bool
		wantBadge  string
		wantGroup  string
	}{
		{tierpolicy.TierCore, true, false, "badge-core", "core-layer"},
		{tierpolicy.TierCore, false, false, "badge-core", "core-component"},
		{tierpolicy.TierCore, false, true, "badge-core", "Research"},
		{tierpolicy.TierTier0, true, false, "badge-tier0", "core-layer"},
		{tierpolicy.TierTier0, false, false, "badge-tier0", "tier0-nonlayer"},
		{tierpolicy.TierTier1, false, false, "badge-tier1", "Tier 1"},
		{tierpolicy.TierIntegration, false, false, "badge-integration", "Integration"},
		{tierpolicy.TierExperiment, false, false, "badge-experiment", "Experiment"},
		{tierpolicy.TierResearch, false, true, "badge-research", "Research"},
		{tierpolicy.TierArchived, false, false, "badge-archived", "Archived"},
	}
	for _, tc := range cases {
		inp, err := tierpolicy.NewEntryInput(tc.tier, tc.isLayer, tc.isResearch)
		if err != nil {
			t.Fatalf("NewEntryInput(%+v): %v", tc, err)
		}
		got, err := tierpolicy.Classify(inp)
		if err != nil {
			t.Fatalf("Classify(%+v): %v", tc, err)
		}
		gotBadge, err := tierpolicy.BadgeClassName(got.Badge())
		if err != nil {
			t.Fatalf("BadgeClassName(%+v): %v", got.Badge(), err)
		}
		gotGroup, err := tierpolicy.AtlasGroupName(got.Group())
		if err != nil {
			t.Fatalf("AtlasGroupName(%+v): %v", got.Group(), err)
		}
		if gotBadge != tc.wantBadge || gotGroup != tc.wantGroup {
			t.Errorf("Classify(%+v) = (%s, %s), want (%s, %s)",
				tc, gotBadge, gotGroup, tc.wantBadge, tc.wantGroup)
		}
		head, err := atlassurface.NewCardHead("Probe", "pro·be", atlassurface.Badge(got.Badge()))
		if err != nil {
			t.Fatalf("NewCardHead(%+v): %v", tc, err)
		}
		frame, err := atlassurface.Render(head)
		if err != nil {
			t.Fatalf("atlassurface.Render(%+v): %v", tc, err)
		}
		wantHTML := `<h3>Probe</h3><span class="atlas-card-latin ` + tc.wantBadge + `">pro·be</span>`
		if frame.HTML != wantHTML {
			t.Errorf("atlassurface.Render = %q, want %q", frame.HTML, wantHTML)
		}
	}
	if pt, err := tierpolicy.ParseTierLabel("UnknownTier"); err != nil || pt.Tag() != tierpolicy.ParsedTierTagInvalidTier {
		t.Fatalf("ParseTierLabel(UnknownTier) = (%+v, %v), want InvalidTier", pt, err)
	}
}

func TestFariCSSParityWhenFaricAvailable(t *testing.T) {
	repo := realRepoRoot(t)
	faricBin, err := locateFaric("", repo)
	if err != nil {
		t.Skipf("faric not installed: %v", err)
	}
	var out bytes.Buffer
	if err := run([]string{"css", "-check", "-site", filepath.Join(repo, "site"), "-repo", repo, "-faric", faricBin}, &out); err != nil {
		t.Fatalf("farisite css -check failed: %v", err)
	}
	if !strings.Contains(out.String(), "Verified 6 Fari CSS stylesheets.") {
		t.Fatalf("unexpected css check output: %q", out.String())
	}
}
