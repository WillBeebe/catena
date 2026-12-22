// Command farisite builds, verifies, and audits the pure-Go + Fari Catena site.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/WillBeebe/catena/cmd/farisite/tierpolicy"
)

var siteAssets = []string{
	"style.css",
	"identity.css",
	"site.js",
	"identity.js",
	"agents.md",
	"robots.txt",
	"favicon.svg",
	"favicon.png",
	"favicon.ico",
	"device-dark.svg",
	"device-light.svg",
	"preview.png",
	"tokens.css",
	"shell.css",
	"blueprint.css",
	"atlas.css",
	"ecosystem.js",
	"engineering.html",
	"atlas.html",
}

var fariStylesheets = []string{
	"tokens.fari",
	"shell.fari",
	"blueprint.fari",
	"style.fari",
	"atlas.fari",
}

var coreLayerIDs = map[string]bool{
	"Comlink": true,
	"Nexum":   true,
	"Fari":    true,
	"Nectere": true,
}

type labLink struct {
	href  string
	label string
}

var labLinks = map[string]labLink{
	"Concordia":  {"./#labs/vestigium", "Vestigium × Concordia Lab"},
	"Vestigium":  {"./#labs/vestigium", "Vestigium × Concordia Lab"},
	"Eventum":    {"https://eventum.fyi/engineering.html", "Eventum Blueprints ↗"},
	"Forum":      {"./#map/call", "Dial & Wire Map"},
	"Speculum":   {"./#map/build", "Build Verification Map"},
	"Instantia":  {"./#map/replay", "Instantia Replay Map"},
	"Conspectus": {"./#map/workspace", "Workspace Checkpoints Map"},
	"Fides":      {"./#map/worker", "Worker Selection Map"},
	"Fabrica":    {"./#map/worker", "Worker Selection Map"},
	"Legatus":    {"./#map/drill", "Fault Drill Map"},
	"Comlink":    {"https://comlink.fyi/engineering.html", "Comlink Blueprints ↗"},
	"Nexum":      {"https://nexum.fyi/engineering.html", "Nexum Blueprints ↗"},
	"Fari":       {"https://fari.fyi/engineering.html", "Fari Blueprints ↗"},
	"Nectere":    {"https://nectere.fyi/engineering.html", "Nectere Blueprints ↗"},
	"Cogitamus":  {"https://cogitamus.fyi/engineering.html", "Cogitamus Blueprints ↗"},
	"Memoria":    {"https://fari.fyi/memoria/engineering.html", "Memoria Blueprints ↗"},
}

type collectionMeta struct {
	Name         string `json:"name"`
	Latin        string `json:"latin"`
	Tagline      string `json:"tagline"`
	NexumVersion string `json:"nexum_version"`
	Repo         string `json:"repo"`
	Site         string `json:"site"`
	License      string `json:"license"`
}

type collectionFixtures struct {
	Patch               string `json:"patch"`
	Window              string `json:"window"`
	Safety              string `json:"safety"`
	Decision            string `json:"decision"`
	ReproBytes          int    `json:"repro_bytes"`
	ReproChunks         int    `json:"repro_chunks"`
	ReproChunkBytes     int    `json:"repro_chunk_bytes"`
	ReproLastChunkBytes int    `json:"repro_last_chunk_bytes"`
}

type collectionComponent struct {
	ID           string   `json:"id"`
	Latin        string   `json:"latin"`
	Tier         string   `json:"tier"`
	Archived     bool     `json:"archived,omitempty"`
	SupersededBy string   `json:"superseded_by,omitempty"`
	Color        string   `json:"color"`
	Role         string   `json:"role"`
	Gate         string   `json:"gate"`
	Repo         string   `json:"repo"`
	Site         string   `json:"site,omitempty"`
	Engineering  string   `json:"engineering,omitempty"`
	Up           []string `json:"up"`
	Dn           []string `json:"dn"`
}

type collectionDoc struct {
	Qualification map[string]sourcePin  `json:"qualification"`
	Meta          collectionMeta        `json:"meta"`
	Fixtures      collectionFixtures    `json:"fixtures"`
	Layers        []json.RawMessage     `json:"layers"`
	Components    []collectionComponent `json:"components"`
	Spotlights    []json.RawMessage     `json:"spotlights"`
	Research      []collectionComponent `json:"research"`
}

type fixtureDigest struct {
	Text   string `json:"text"`
	Size   int    `json:"size"`
	SHA256 string `json:"sha256"`
}

var (
	placeholderRE = regexp.MustCompile(`\{\{[A-Z0-9_]+\}\}`)
	htmlNoQuot    = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "farisite:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "pins":
			return runPins(args[1:], stdout)
		case "guides":
			return runGuides(args[1:], stdout)
		case "tapers":
			return runTapers(args[1:], stdout)
		case "manifest":
			return runManifest(args[1:], stdout)
		case "audit":
			return runAudit(args[1:], stdout)
		case "sync-blueprints":
			return runSyncBlueprints(args[1:], stdout)
		case "css":
			return runCSS(args[1:], stdout)
		default:
			return fmt.Errorf("unknown subcommand %q (valid: pins, guides, tapers, manifest, audit, sync-blueprints, css)", args[0])
		}
	}

	fs := flag.NewFlagSet("farisite", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		checkOnly bool
		buildCSS  bool
		siteFlag  string
		repoFlag  string
		outDir    string
		faricPath string
	)
	fs.BoolVar(&checkOnly, "check", false, "verify collection, bundles, templates, and site hygiene without writing dist/")
	fs.BoolVar(&buildCSS, "css", false, "recompile site/*.fari stylesheets with faric css before building")
	fs.StringVar(&siteFlag, "site", "", "path to site directory (default: auto-detected site/)")
	fs.StringVar(&repoFlag, "repo", "", "path to Catena repository root (default: parent of site/)")
	fs.StringVar(&outDir, "out", "", "output directory for built assets (default: <site>/dist)")
	fs.StringVar(&faricPath, "faric", "", "path to faric compiler binary")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", fs.Args())
	}

	siteRoot, repoRoot, err := resolveRoots(siteFlag, repoFlag)
	if err != nil {
		return err
	}
	if outDir == "" {
		outDir = filepath.Join(siteRoot, "dist")
	}
	if buildCSS {
		if err := compileAllFariCSS(siteRoot, repoRoot, faricPath, false, stdout); err != nil {
			return err
		}
	}
	if checkOnly {
		return checkSite(siteRoot, repoRoot, stdout)
	}
	if err := buildSite(siteRoot, repoRoot, outDir); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Built %s (%d assets)\n", outDir, len(siteAssets)+6)
	return err
}

func resolveRoots(siteFlag, repoFlag string) (siteRoot, repoRoot string, err error) {
	if siteFlag != "" {
		siteRoot, err = resolveSiteRoot(siteFlag)
		if err != nil {
			return "", "", err
		}
		if repoFlag != "" {
			repoRoot, err = filepath.Abs(repoFlag)
			if err != nil {
				return "", "", err
			}
		} else {
			repoRoot = filepath.Dir(siteRoot)
		}
		return siteRoot, repoRoot, nil
	}
	repoRoot, err = resolveRepoRoot(repoFlag)
	if err != nil {
		return "", "", err
	}
	siteRoot = filepath.Join(repoRoot, "site")
	if !isSiteRoot(siteRoot) {
		return "", "", fmt.Errorf("not a Catena site root: %s", siteRoot)
	}
	return siteRoot, repoRoot, nil
}

func resolveSiteRoot(explicit string) (string, error) {
	if explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}
		if !isSiteRoot(abs) {
			return "", fmt.Errorf("not a Catena site root: %s", abs)
		}
		return abs, nil
	}
	repo, err := resolveRepoRoot("")
	if err != nil {
		return "", err
	}
	return filepath.Join(repo, "site"), nil
}

func resolveRepoRoot(explicit string) (string, error) {
	if explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}
		if !isRepoRoot(abs) {
			return "", fmt.Errorf("not a Catena repo root: %s", abs)
		}
		return abs, nil
	}
	cwd, err := os.Getwd()
	if err == nil {
		dir := cwd
		for range 5 {
			if isRepoRoot(dir) {
				return filepath.Abs(dir)
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", errors.New("cannot locate Catena repository root; pass -repo <dir>")
}

func isRepoRoot(dir string) bool {
	for _, probe := range []string{"collection.json", "vercel.json", filepath.Join("site", "index.html")} {
		info, err := os.Stat(filepath.Join(dir, probe))
		if err != nil || info.IsDir() {
			return false
		}
	}
	return true
}

func isSiteRoot(dir string) bool {
	for _, probe := range []string{"index.html", "atlas.html", "agents.md"} {
		info, err := os.Stat(filepath.Join(dir, probe))
		if err != nil || info.IsDir() {
			return false
		}
	}
	return true
}

func hasExactKeys(m map[string]any, keys []string) bool {
	if len(m) != len(keys) {
		return false
	}
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			return false
		}
	}
	return true
}

func loadCollection(repoRoot string) (*collectionDoc, map[string]any, error) {
	raw, err := os.ReadFile(filepath.Join(repoRoot, "collection.json"))
	if err != nil {
		return nil, nil, err
	}
	if !utf8.Valid(raw) {
		return nil, nil, errors.New("collection.json is not valid UTF-8")
	}
	var doc collectionDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, fmt.Errorf("parse collection.json: %w", err)
	}
	rawObj, err := decodeUniqueJSON(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("validate collection.json keys: %w", err)
	}
	objMap, ok := rawObj.(map[string]any)
	if !ok {
		return nil, nil, errors.New("collection.json root must be a JSON object")
	}
	if err := validateCollection(&doc); err != nil {
		return nil, nil, err
	}
	return &doc, objMap, nil
}

func validateCollection(doc *collectionDoc) error {
	if err := validatePins(doc); err != nil {
		return err
	}
	if len(doc.Components) == 0 {
		return errors.New("collection.json has no components")
	}
	byID := make(map[string]collectionComponent, len(doc.Components))
	for _, c := range doc.Components {
		if _, dup := byID[c.ID]; dup {
			return fmt.Errorf("duplicate component id %q", c.ID)
		}
		if _, err := parseTier(c.Tier); err != nil {
			return fmt.Errorf("component %s: %w", c.ID, err)
		}
		if !strings.HasPrefix(c.Repo, "https://") {
			return fmt.Errorf("component %s repo must start with https://", c.ID)
		}
		if strings.TrimSpace(c.Role) == "" || strings.TrimSpace(c.Gate) == "" {
			return fmt.Errorf("component %s missing role or gate", c.ID)
		}
		byID[c.ID] = c
	}
	for _, c := range doc.Components {
		for _, u := range c.Up {
			upComp, ok := byID[u]
			if !ok {
				return fmt.Errorf("%s.up references unknown %s", c.ID, u)
			}
			if !slices.Contains(upComp.Dn, c.ID) {
				return fmt.Errorf("missing symmetric %s.dn -> %s", u, c.ID)
			}
		}
		for _, d := range c.Dn {
			dnComp, ok := byID[d]
			if !ok {
				return fmt.Errorf("%s.dn references unknown %s", c.ID, d)
			}
			if !slices.Contains(dnComp.Up, c.ID) {
				return fmt.Errorf("missing symmetric %s.up -> %s", d, c.ID)
			}
		}
	}
	for _, r := range doc.Research {
		if _, err := parseTier(r.Tier); err != nil {
			return fmt.Errorf("research %s: %w", r.ID, err)
		}
	}
	fx := doc.Fixtures
	if (fx.ReproChunks-1)*fx.ReproChunkBytes+fx.ReproLastChunkBytes != fx.ReproBytes {
		return errors.New("collection.json fixture chunk math mismatch")
	}
	return nil
}

func parseTier(s string) (tierpolicy.Tier, error) {
	switch s {
	case "Core":
		return tierpolicy.TierCore, nil
	case "Tier 0":
		return tierpolicy.TierTier0, nil
	case "Tier 1":
		return tierpolicy.TierTier1, nil
	case "Integration":
		return tierpolicy.TierIntegration, nil
	case "Experiment":
		return tierpolicy.TierExperiment, nil
	case "Research":
		return tierpolicy.TierResearch, nil
	case "Archived":
		return tierpolicy.TierArchived, nil
	default:
		return 0, fmt.Errorf("invalid tier %q", s)
	}
}

func badgeClassName(b tierpolicy.BadgeClass) string {
	switch b {
	case tierpolicy.BadgeClassBadgeCore:
		return "badge-core"
	case tierpolicy.BadgeClassBadgeTier0:
		return "badge-tier0"
	case tierpolicy.BadgeClassBadgeTier1:
		return "badge-tier1"
	case tierpolicy.BadgeClassBadgeIntegration:
		return "badge-integration"
	case tierpolicy.BadgeClassBadgeExperiment:
		return "badge-experiment"
	case tierpolicy.BadgeClassBadgeResearch:
		return "badge-research"
	case tierpolicy.BadgeClassBadgeArchived:
		return "badge-archived"
	default:
		return ""
	}
}

func atlasGroupName(g tierpolicy.AtlasGroup) string {
	switch g {
	case tierpolicy.AtlasGroupGroupCoreLayer:
		return "core-layer"
	case tierpolicy.AtlasGroupGroupCoreComponent:
		return "core-component"
	case tierpolicy.AtlasGroupGroupResearch:
		return "Research"
	case tierpolicy.AtlasGroupGroupTier0NonLayer:
		return "tier0-nonlayer"
	case tierpolicy.AtlasGroupGroupTier1:
		return "Tier 1"
	case tierpolicy.AtlasGroupGroupIntegration:
		return "Integration"
	case tierpolicy.AtlasGroupGroupExperiment:
		return "Experiment"
	case tierpolicy.AtlasGroupGroupArchived:
		return "Archived"
	default:
		return ""
	}
}

func fixtureDigests(fx collectionFixtures) map[string]fixtureDigest {
	pairs := [][2]string{
		{"patch", fx.Patch},
		{"window", fx.Window},
		{"safety", fx.Safety},
		{"decision", fx.Decision},
	}
	out := make(map[string]fixtureDigest, len(pairs))
	for _, p := range pairs {
		raw := []byte(p[1])
		out[p[0]] = fixtureDigest{
			Text:   p[1],
			Size:   len(raw),
			SHA256: sha256Hex(raw),
		}
	}
	return out
}

func safeJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	s := strings.TrimSuffix(buf.String(), "\n")
	return strings.ReplaceAll(s, "</", `<\/`), nil
}

func noscriptSummary(doc *collectionDoc) string {
	lines := make([]string, 0, len(doc.Components))
	for _, c := range doc.Components {
		href := c.Site
		if href == "" {
			href = c.Repo
		}
		lines = append(lines, fmt.Sprintf(
			`<li><a href="%s"><strong>%s</strong></a> (%s) — %s</li>`,
			html.EscapeString(href),
			html.EscapeString(c.ID),
			html.EscapeString(c.Tier),
			html.EscapeString(c.Role),
		))
	}
	return strings.Join(lines, "\n")
}

func atlasCardsHTML(doc *collectionDoc) (string, error) {
	type atlasEntry struct {
		comp       collectionComponent
		isResearch bool
	}
	entries := make([]atlasEntry, 0, len(doc.Components)+len(doc.Research))
	for _, c := range doc.Components {
		entries = append(entries, atlasEntry{comp: c, isResearch: false})
	}
	for _, r := range doc.Research {
		entries = append(entries, atlasEntry{comp: r, isResearch: true})
	}

	cards := make([]string, 0, len(entries))
	for _, item := range entries {
		c := item.comp
		tierTag, err := parseTier(c.Tier)
		if err != nil {
			return "", err
		}
		inp, err := tierpolicy.NewEntryInput(tierTag, coreLayerIDs[c.ID], item.isResearch)
		if err != nil {
			return "", err
		}
		cls, err := tierpolicy.Classify(inp)
		if err != nil {
			return "", err
		}
		badgeCls := badgeClassName(cls.Badge())
		group := atlasGroupName(cls.Group())

		archivedCls := ""
		if c.Archived {
			archivedCls = " is-archived"
		}
		var links []string
		if c.Site != "" && !strings.HasPrefix(c.Site, "https://catena.fyi/") {
			links = append(links, fmt.Sprintf(`<a class="atlas-link" href="%s">Site ↗</a>`, html.EscapeString(c.Site)))
		}
		links = append(links, fmt.Sprintf(`<a class="atlas-link" href="%s">GitHub ↗</a>`, html.EscapeString(c.Repo)))
		if ll, ok := labLinks[c.ID]; ok {
			links = append(links, fmt.Sprintf(`<a class="atlas-link" href="%s">%s</a>`, html.EscapeString(ll.href), html.EscapeString(ll.label)))
		}

		upList := "none"
		if len(c.Up) > 0 {
			upList = strings.Join(c.Up, ", ")
		}
		dnList := "terminal"
		if len(c.Dn) > 0 {
			dnList = strings.Join(c.Dn, ", ")
		}
		searchText := strings.ToLower(fmt.Sprintf("%s %s %s %s %s %s %s", c.ID, c.Latin, c.Tier, c.Role, c.Gate, upList, dnList))
		routeNote := ""
		if c.Site != "" {
			routeNote = fmt.Sprintf(`<span class="atlas-route mono">%s</span>`, html.EscapeString(strings.TrimPrefix(c.Site, "https://")))
		}
		card := fmt.Sprintf(
			"<article id=\"%s\" class=\"atlas-card%s\" data-atlas-id=\"%s\" data-atlas-tier=\"%s\" data-atlas-group=\"%s\" data-atlas-search=\"%s\" tabindex=\"0\">\n"+
				"  <div class=\"atlas-card-hd\">\n"+
				"    <div><h3 class=\"atlas-card-name\">%s</h3><span class=\"atlas-card-latin editorial\">%s</span></div>\n"+
				"    <span class=\"badge %s\">%s</span>\n"+
				"  </div>\n"+
				"  <p class=\"atlas-card-role\">%s</p>\n"+
				"  <div class=\"atlas-card-gate mono\">%s</div>\n"+
				"  <div class=\"atlas-card-meta\">\n"+
				"    %s\n"+
				"    <div class=\"atlas-card-links\">%s</div>\n"+
				"  </div>\n"+
				"</article>",
			html.EscapeString(c.ID),
			archivedCls,
			html.EscapeString(c.ID),
			html.EscapeString(c.Tier),
			html.EscapeString(group),
			html.EscapeString(searchText),
			html.EscapeString(c.ID),
			html.EscapeString(c.Latin),
			badgeCls,
			html.EscapeString(c.Tier),
			html.EscapeString(c.Role),
			html.EscapeString(c.Gate),
			routeNote,
			strings.Join(links, ""),
		)
		cards = append(cards, card)
	}
	return strings.Join(cards, "\n"), nil
}

func renderTemplate(tmpl string, replacements map[string]string) (string, error) {
	page := tmpl
	keys := make([]string, 0, len(replacements))
	for k := range replacements {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, name := range keys {
		marker := "{{" + name + "}}"
		if !strings.Contains(page, marker) {
			return "", fmt.Errorf("missing placeholder %s", marker)
		}
		page = strings.ReplaceAll(page, marker, replacements[name])
	}
	if left := placeholderRE.FindString(page); left != "" {
		return "", fmt.Errorf("unresolved placeholder %s", left)
	}
	return page, nil
}

type renderedSite struct {
	indexHTML string
	atlasHTML string
	rawGuides []byte
	rawTapers []byte
	distCfg   []byte
}

func prepareRender(siteRoot, repoRoot string) (*renderedSite, error) {
	doc, rawObj, err := loadCollection(repoRoot)
	if err != nil {
		return nil, err
	}
	rawGuides, guidesBundle, err := loadGuides(siteRoot)
	if err != nil {
		return nil, fmt.Errorf("model guides: %w", err)
	}
	rawTapers, _, err := loadTapers(siteRoot)
	if err != nil {
		return nil, fmt.Errorf("model tapers: %w", err)
	}

	for _, name := range siteAssets {
		info, err := os.Stat(filepath.Join(siteRoot, name))
		if err != nil || info.IsDir() || info.Size() == 0 {
			return nil, fmt.Errorf("missing or empty site asset: %s", name)
		}
	}
	for _, fariName := range fariStylesheets {
		info, err := os.Stat(filepath.Join(siteRoot, fariName))
		if err != nil || info.IsDir() || info.Size() == 0 {
			return nil, fmt.Errorf("missing or empty Fari stylesheet source: %s", fariName)
		}
	}

	digests := fixtureDigests(doc.Fixtures)
	briefBytes, err := os.ReadFile(filepath.Join(siteRoot, "agents.md"))
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(briefBytes) {
		return nil, errors.New("agents.md is not valid UTF-8")
	}

	collectionJSON, err := safeJSON(rawObj)
	if err != nil {
		return nil, err
	}
	guidesJSON, err := safeJSON(guidesBundle["guides"])
	if err != nil {
		return nil, err
	}
	fixturesJSON, err := safeJSON(digests)
	if err != nil {
		return nil, err
	}

	var coreCount, coreNonLayerCount, expCount, researchCoreCount int
	for _, c := range doc.Components {
		switch c.Tier {
		case "Core":
			coreCount++
			if !coreLayerIDs[c.ID] {
				coreNonLayerCount++
			}
		case "Experiment":
			expCount++
		}
	}
	for _, r := range doc.Research {
		if r.Tier == "Core" {
			researchCoreCount++
		}
	}
	coreTotalCount := coreCount + researchCoreCount

	indexTmplBytes, err := os.ReadFile(filepath.Join(siteRoot, "index.html"))
	if err != nil {
		return nil, err
	}
	guidesMap := guidesBundle["guides"].(map[string]any)
	indexPage, err := renderTemplate(string(indexTmplBytes), map[string]string{
		"COLLECTION_JSON":  collectionJSON,
		"GUIDES_JSON":      guidesJSON,
		"GUIDE_COUNT":      strconv.Itoa(len(guidesMap)),
		"FIXTURES_JSON":    fixturesJSON,
		"AGENTS_BRIEF":     htmlNoQuot.Replace(string(briefBytes)),
		"COMLINK_VERSION":  doc.Qualification["comlink"].Target,
		"FARI_VERSION":     doc.Qualification["fari"].Target,
		"NEXUM_VERSION":    html.EscapeString(doc.Meta.NexumVersion),
		"COMPONENT_COUNT":  strconv.Itoa(len(doc.Components)),
		"CORE_COUNT":       strconv.Itoa(coreCount),
		"RESEARCH_COUNT":   strconv.Itoa(len(doc.Research)),
		"EXPERIMENT_COUNT": strconv.Itoa(expCount),
		"NOSCRIPT_LIST":    noscriptSummary(doc),
		"PATCH_DIGEST":     digests["patch"].SHA256,
		"PATCH_SIZE":       strconv.Itoa(digests["patch"].Size),
	})
	if err != nil {
		return nil, fmt.Errorf("render index.html: %w", err)
	}

	cardsHTML, err := atlasCardsHTML(doc)
	if err != nil {
		return nil, err
	}
	atlasTmplBytes, err := os.ReadFile(filepath.Join(siteRoot, "atlas.html"))
	if err != nil {
		return nil, err
	}
	atlasPage, err := renderTemplate(string(atlasTmplBytes), map[string]string{
		"COLLECTION_JSON":     collectionJSON,
		"ATLAS_CARDS":         cardsHTML,
		"NEXUM_VERSION":       html.EscapeString(doc.Meta.NexumVersion),
		"COMPONENT_COUNT":     strconv.Itoa(len(doc.Components)),
		"RESEARCH_COUNT":      strconv.Itoa(len(doc.Research)),
		"TOTAL_ATLAS_COUNT":   strconv.Itoa(len(doc.Components) + len(doc.Research)),
		"CORE_TOTAL_COUNT":    strconv.Itoa(coreTotalCount),
		"FLAGSHIP_COUNT":      strconv.Itoa(len(doc.Qualification)),
		"COMPANION_COUNT":     strconv.Itoa(coreTotalCount - len(doc.Qualification)),
		"CORE_NONLAYER_COUNT": strconv.Itoa(coreNonLayerCount),
		"EXPERIMENT_COUNT":    strconv.Itoa(expCount),
	})
	if err != nil {
		return nil, fmt.Errorf("render atlas.html: %w", err)
	}

	vercelRaw, err := os.ReadFile(filepath.Join(repoRoot, "vercel.json"))
	if err != nil {
		return nil, err
	}
	var vercelCfg map[string]any
	if err := json.Unmarshal(vercelRaw, &vercelCfg); err != nil {
		return nil, fmt.Errorf("invalid vercel.json: %w", err)
	}
	vercelCfg["buildCommand"] = ""
	vercelCfg["outputDirectory"] = "."
	var cfgBuf bytes.Buffer
	cfgEnc := json.NewEncoder(&cfgBuf)
	cfgEnc.SetEscapeHTML(false)
	cfgEnc.SetIndent("", "  ")
	if err := cfgEnc.Encode(vercelCfg); err != nil {
		return nil, err
	}

	return &renderedSite{
		indexHTML: indexPage,
		atlasHTML: atlasPage,
		rawGuides: rawGuides,
		rawTapers: rawTapers,
		distCfg:   cfgBuf.Bytes(),
	}, nil
}

func checkCleanOutputDir(outDir string) error {
	if _, err := os.Stat(outDir); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	bundleDirs := map[string]bool{
		filepath.Dir(guidesBundleRel): true,
		filepath.Dir(tapersBundleRel): true,
	}
	allowed := map[string]bool{
		"index.html":      true,
		"vercel.json":     true,
		guidesBundleRel:   true,
		guidesChecksumRel: true,
		tapersBundleRel:   true,
		tapersChecksumRel: true,
	}
	for _, name := range siteAssets {
		allowed[name] = true
	}

	return filepath.WalkDir(outDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == outDir {
			return nil
		}
		rel, err := filepath.Rel(outDir, path)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to build into non-clean output dir: %s", path)
		}
		var expected bool
		if bundleDirs[relSlash] {
			expected = d.IsDir()
		} else {
			expected = allowed[relSlash] && !d.IsDir()
		}
		if !expected {
			return fmt.Errorf("refusing to build into non-clean output dir: %s", path)
		}
		return nil
	})
}

func buildSite(siteRoot, repoRoot, outDir string) error {
	rendered, err := prepareRender(siteRoot, repoRoot)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	if err := checkCleanOutputDir(outDir); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(outDir, "index.html"), []byte(rendered.indexHTML), 0o644); err != nil {
		return err
	}
	for _, name := range siteAssets {
		if name == "atlas.html" {
			if err := os.WriteFile(filepath.Join(outDir, name), []byte(rendered.atlasHTML), 0o644); err != nil {
				return err
			}
			continue
		}
		if err := copyFile(filepath.Join(siteRoot, name), filepath.Join(outDir, name)); err != nil {
			return err
		}
	}

	guidesDir := filepath.Join(outDir, filepath.Dir(guidesBundleRel))
	if err := os.MkdirAll(guidesDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, filepath.FromSlash(guidesBundleRel)), rendered.rawGuides, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, filepath.FromSlash(guidesChecksumRel)), guidesChecksum(rendered.rawGuides), 0o644); err != nil {
		return err
	}

	tapersDir := filepath.Join(outDir, filepath.Dir(tapersBundleRel))
	if err := os.MkdirAll(tapersDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, filepath.FromSlash(tapersBundleRel)), rendered.rawTapers, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, filepath.FromSlash(tapersChecksumRel)), tapersChecksum(rendered.rawTapers), 0o644); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(outDir, "vercel.json"), rendered.distCfg, 0o644)
}

func checkSite(siteRoot, repoRoot string, stdout io.Writer) error {
	tmp, err := os.MkdirTemp("", "catena-farisite-check-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := buildSite(siteRoot, repoRoot, tmp); err != nil {
		return err
	}
	errs, err := auditPublicSite(tmp, repoRoot)
	if err != nil {
		return err
	}
	if len(errs) > 0 {
		return fmt.Errorf("public site audit failed:\n%s", strings.Join(errs, "\n"))
	}
	_, err = fmt.Fprintf(stdout, "OK (%d assets verified)\n", len(siteAssets)+6)
	return err
}

func locateFaric(explicit, repoRoot string) (string, error) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err != nil {
			return "", err
		}
		return explicit, nil
	}
	if env := os.Getenv("FARIC"); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env, nil
		}
	}
	if p, err := exec.LookPath("faric"); err == nil {
		return p, nil
	}
	sibling := filepath.Join(filepath.Dir(repoRoot), "fari", "bin", "faric")
	if _, err := os.Stat(sibling); err == nil {
		return sibling, nil
	}
	return "", errors.New("faric binary not found; pass -faric <path> or set FARIC")
}

func compileAllFariCSS(siteRoot, repoRoot, faricFlag string, checkOnly bool, stdout io.Writer) error {
	faricBin, err := locateFaric(faricFlag, repoRoot)
	if err != nil {
		return err
	}
	for _, fariName := range fariStylesheets {
		srcPath := filepath.Join(siteRoot, fariName)
		cssPath := filepath.Join(siteRoot, strings.TrimSuffix(fariName, ".fari")+".css")
		cmd := exec.Command(faricBin, "css", srcPath)
		compiled, err := cmd.Output()
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				return fmt.Errorf("faric css %s: %w\n%s", fariName, err, exitErr.Stderr)
			}
			return fmt.Errorf("faric css %s: %w", fariName, err)
		}
		if checkOnly {
			existing, err := os.ReadFile(cssPath)
			if err != nil {
				return err
			}
			body := stripGeneratedHeader(existing)
			if !bytes.Equal(body, compiled) {
				return fmt.Errorf("%s is out of date with %s (run farisite css)", filepath.Base(cssPath), fariName)
			}
		} else {
			if err := os.WriteFile(cssPath, compiled, 0o644); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(stdout, "Compiled %s -> %s (%d bytes)\n", fariName, filepath.Base(cssPath), len(compiled))
		}
	}
	if checkOnly {
		_, err = fmt.Fprintf(stdout, "Verified %d Fari CSS stylesheets.\n", len(fariStylesheets))
		return err
	}
	return nil
}

func stripGeneratedHeader(css []byte) []byte {
	if bytes.HasPrefix(css, []byte("/* Code generated by faricss.")) {
		if idx := bytes.IndexByte(css, '\n'); idx >= 0 {
			return css[idx+1:]
		}
	}
	return css
}

func runCSS(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite css", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var checkOnly bool
	var siteFlag, repoFlag, faricFlag string
	fs.BoolVar(&checkOnly, "check", false, "verify site/*.css matches faric css output without writing")
	fs.StringVar(&siteFlag, "site", "", "path to site directory")
	fs.StringVar(&repoFlag, "repo", "", "path to Catena repository root")
	fs.StringVar(&faricFlag, "faric", "", "path to faric compiler binary")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	siteRoot, repoRoot, err := resolveRoots(siteFlag, repoFlag)
	if err != nil {
		return err
	}
	return compileAllFariCSS(siteRoot, repoRoot, faricFlag, checkOnly, stdout)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
