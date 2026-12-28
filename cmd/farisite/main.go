// Command farisite builds, verifies, and audits the pure-Go + Fari Catena site.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/WillBeebe/catena/cmd/farisite/atlassurface"
	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
	"github.com/WillBeebe/catena/cmd/farisite/tierpolicy"
)

var (
	siteAssets      = farivalidate.FarisiteSiteAssetsList()
	fariStylesheets = farivalidate.FarisiteFariStylesheetsList()
	coreLayerSet    = farivalidate.FarisiteCoreLayerIds()
)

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
	if len(args) > 0 {
		switch args[0] {
		case "candidate":
			return runCandidate(args[1:], stdout)
		case "probe":
			return runProbe(args[1:], stdout)
		case "check-gowork":
			return runCheckGoWork(args[1:], stdout)
		case "waves":
			return runWaves(args[1:], stdout)
		}
	}
	var arg0 string
	if len(args) > 0 {
		arg0 = fitUTF8Prefix(args[0], 64)
	}
	route, rerr := farivalidate.TryFarisiteRouteCliSubcommand(len(args) > 0, arg0)
	if rerr != nil {
		return rerr
	}
	if !route.F0 {
		return errors.New(route.F2)
	}
	switch route.F1 {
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
	summaryLine, serr := farivalidate.TryFarisiteSiteBuildSummaryLine(fitUTF8Prefix(outDir, 512), int64(len(siteAssets)+6))
	if serr != nil {
		return serr
	}
	_, err = fmt.Fprintln(stdout, summaryLine)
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
	for _, probe := range farivalidate.FarisiteRootProbeFiles(false) {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(probe)))
		if err != nil || info.IsDir() {
			return false
		}
	}
	return true
}

func isSiteRoot(dir string) bool {
	for _, probe := range farivalidate.FarisiteRootProbeFiles(true) {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(probe)))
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
	mk := make([]string, 0, len(m))
	for k := range m {
		mk = append(mk, k)
	}
	ok, err := farivalidate.TryFarisiteHasExactKeys(toF5Set(mk), keys)
	return err == nil && ok
}

func loadCollection(repoRoot string) (*collectionDoc, map[string]any, error) {
	raw, err := os.ReadFile(filepath.Join(repoRoot, "collection.json"))
	if err != nil {
		return nil, nil, err
	}
	if chk := farivalidate.FarisiteCheckCollectionUtf8Json(utf8.Valid(raw), true); !chk.Ok {
		return nil, nil, errors.New(chk.ErrorMsg)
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
	if chk := farivalidate.FarisiteCheckCollectionUtf8Json(true, ok); !chk.Ok {
		return nil, nil, errors.New(chk.ErrorMsg)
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
	comps := make([]farivalidate.CollectionCompInF5, len(doc.Components))
	compTiersValid := make([]bool, len(doc.Components))
	for i, c := range doc.Components {
		_, terr := parseValidTier(c.Tier)
		compTiersValid[i] = terr == nil
		comps[i] = farivalidate.CollectionCompInF5{
			Id: c.ID, Tier: c.Tier, Repo: c.Repo,
			RoleTrimmed: fitUTF8Prefix(strings.TrimSpace(c.Role), 512),
			GateTrimmed: fitUTF8Prefix(strings.TrimSpace(c.Gate), 256),
			Up:          c.Up, Dn: c.Dn,
		}
	}
	resIDs := make([]string, len(doc.Research))
	resTiersValid := make([]bool, len(doc.Research))
	for i, r := range doc.Research {
		_, terr := parseValidTier(r.Tier)
		resIDs[i] = r.ID
		resTiersValid[i] = terr == nil
	}
	fx := doc.Fixtures
	chk, cerr := farivalidate.TryFarisiteValidateCollection(farivalidate.CollectionCheckInF5{
		Components: comps, CompTiersValid: compTiersValid,
		ResearchIds: resIDs, ResearchTiersValid: resTiersValid,
		ReproChunks: int64(fx.ReproChunks), ReproChunkBytes: int64(fx.ReproChunkBytes),
		ReproLastChunkBytes: int64(fx.ReproLastChunkBytes), ReproBytes: int64(fx.ReproBytes),
	})
	if cerr != nil {
		return cerr
	}
	if !chk.Ok {
		return errors.New(chk.ErrorMsg)
	}
	return nil
}

func parseValidTier(label string) (tierpolicy.Tier, error) {
	parsed, err := tierpolicy.ParseTierLabel(label)
	if err != nil {
		return 0, err
	}
	t, ok := parsed.ValidTierTier()
	if !ok {
		return 0, fmt.Errorf("invalid tier %q", label)
	}
	return t, nil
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
	raw := strings.TrimSuffix(buf.String(), "\n")
	if len(raw) <= 16384 {
		return farivalidate.TryFarisiteSafeJsonEscapeCloseTag(raw)
	}
	var out strings.Builder
	out.Grow(len(raw) + 64)
	for i := 0; i < len(raw); {
		end := min(i+16384, len(raw))
		for end > i && end < len(raw) && !utf8.RuneStart(raw[end]) {
			end--
		}
		if end > i && end < len(raw) && raw[end-1] == '<' {
			end--
		}
		if end == i {
			return "", errors.New("safeJSON chunking invariant failed")
		}
		part, err := farivalidate.TryFarisiteSafeJsonEscapeCloseTag(raw[i:end])
		if err != nil {
			return "", err
		}
		out.WriteString(part)
		i = end
	}
	return out.String(), nil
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
		tierTag, err := parseValidTier(c.Tier)
		if err != nil {
			return "", err
		}
		inp, err := tierpolicy.NewEntryInput(tierTag, slices.Contains(coreLayerSet.Items, c.ID), item.isResearch)
		if err != nil {
			return "", err
		}
		cls, err := tierpolicy.Classify(inp)
		if err != nil {
			return "", err
		}
		group, err := tierpolicy.AtlasGroupName(cls.Group())
		if err != nil {
			return "", err
		}
		cardHead, err := atlassurface.NewCardHead(c.ID, fmt.Sprintf("%s · %s", c.Latin, c.Tier), atlassurface.Badge(cls.Badge()))
		if err != nil {
			return "", err
		}
		headFrame, err := atlassurface.Render(cardHead)
		if err != nil {
			return "", err
		}

		ll, lerr := farivalidate.TryFarisiteLookupLabLink(fitUTF8Prefix(c.ID, 64))
		if lerr != nil {
			return "", lerr
		}
		upCSV := strings.Join(c.Up, ", ")
		dnCSV := strings.Join(c.Dn, ", ")
		upDisp, dnDisp := upCSV, dnCSV
		if upDisp == "" {
			upDisp = "none"
		}
		if dnDisp == "" {
			dnDisp = "terminal"
		}
		searchLower := strings.ToLower(strings.Join([]string{c.ID, c.Latin, c.Tier, c.Role, c.Gate, upDisp, dnDisp}, " "))
		cardRes, err := farivalidate.TryFarisiteBuildAtlasCardHtml(farivalidate.AtlasCardInF5{
			Id: c.ID, Latin: c.Latin, Tier: c.Tier, Role: c.Role, Gate: c.Gate, Group: group,
			HeadHtml: headFrame.HTML, IsArchived: c.Archived,
			HasSite: c.Site != "", SiteUrl: c.Site, SiteLabel: strings.TrimSuffix(strings.TrimPrefix(c.Site, "https://"), "/"),
			RepoUrl: c.Repo, HasLab: ll.Found, LabHref: ll.Href, LabLabel: ll.Label,
			UpCsv: upCSV, DnCsv: dnCSV, SearchLower: searchLower,
		})
		if err != nil {
			return "", fmt.Errorf("atlas card %q: %w", c.ID, err)
		}
		if !cardRes.F0 {
			return "", fmt.Errorf("atlas card %q: rendered HTML exceeded size limit", c.ID)
		}
		cards = append(cards, cardRes.F1)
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
		chk, cerr := farivalidate.TryFarisiteCheckTemplatePlaceholder(strings.Contains(page, marker), fitUTF8Prefix(name, 128))
		if cerr != nil {
			return "", cerr
		}
		if !chk.Ok {
			return "", errors.New(chk.ErrorMsg)
		}
		page = strings.ReplaceAll(page, marker, replacements[name])
	}
	left := placeholderRE.FindString(page)
	if uchk, uerr := farivalidate.TryFarisiteCheckUnresolvedPlaceholder(fitUTF8Prefix(left, 128)); uerr != nil {
		return "", uerr
	} else if !uchk.Ok {
		return "", errors.New(uchk.ErrorMsg)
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
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		if chk, cerr := farivalidate.TryFarisiteCheckPreparedAssetStat(err != nil, info != nil && info.IsDir(), sz, name, false); cerr != nil {
			return nil, cerr
		} else if !chk.Ok {
			return nil, errors.New(chk.ErrorMsg)
		}
	}
	for _, fariName := range fariStylesheets {
		info, err := os.Stat(filepath.Join(siteRoot, fariName))
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		if chk, cerr := farivalidate.TryFarisiteCheckPreparedAssetStat(err != nil, info != nil && info.IsDir(), sz, fariName, true); cerr != nil {
			return nil, cerr
		} else if !chk.Ok {
			return nil, errors.New(chk.ErrorMsg)
		}
	}

	digests := fixtureDigests(doc.Fixtures)
	briefBytes, err := os.ReadFile(filepath.Join(siteRoot, "agents.md"))
	if err != nil {
		return nil, err
	}
	if chk := farivalidate.FarisiteCheckRenderedBriefUtf8(utf8.Valid(briefBytes)); !chk.Ok {
		return nil, errors.New(chk.ErrorMsg)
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

	compTiers := make([]string, len(doc.Components))
	compIsLayer := make([]bool, len(doc.Components))
	for i, c := range doc.Components {
		t, err := parseValidTier(c.Tier)
		if err != nil {
			return nil, err
		}
		switch t {
		case tierpolicy.TierCore:
			compTiers[i] = "Core"
		case tierpolicy.TierExperiment:
			compTiers[i] = "Experiment"
		}
		compIsLayer[i] = slices.Contains(coreLayerSet.Items, c.ID)
	}
	resTiers := make([]string, len(doc.Research))
	for i, r := range doc.Research {
		t, err := parseValidTier(r.Tier)
		if err != nil {
			return nil, err
		}
		if t == tierpolicy.TierCore {
			resTiers[i] = "Core"
		}
	}
	metrics, merr := farivalidate.TryFarisiteComputeAtlasMetrics(compTiers, compIsLayer, resTiers, int64(len(doc.Qualification)))
	if merr != nil {
		return nil, merr
	}
	coreCount := int(metrics.CoreCount)
	coreNonLayerCount := int(metrics.CoreNonLayerCount)
	expCount := int(metrics.ExperimentCount)
	coreTotalCount := int(metrics.CoreTotalCount)

	indexTmplBytes, err := os.ReadFile(filepath.Join(siteRoot, "index.html"))
	if err != nil {
		return nil, err
	}
	nexumVerEsc, verr := farivalidate.TryFarisiteHtmlEscape(doc.Meta.NexumVersion)
	if verr != nil {
		return nil, verr
	}
	guidesMap := guidesBundle["guides"].(map[string]any)
	indexPage, err := renderTemplate(string(indexTmplBytes), map[string]string{
		"GUIDES_JSON":      guidesJSON,
		"GUIDE_COUNT":      strconv.Itoa(len(guidesMap)),
		"FIXTURES_JSON":    fixturesJSON,
		"AGENTS_BRIEF":     htmlNoQuot.Replace(string(briefBytes)),
		"COMLINK_VERSION":  doc.Qualification["comlink"].Target,
		"FARI_VERSION":     doc.Qualification["fari"].Target,
		"NEXUM_VERSION":    nexumVerEsc,
		"COMPONENT_COUNT":  strconv.Itoa(len(doc.Components)),
		"CORE_COUNT":       strconv.Itoa(coreCount),
		"RESEARCH_COUNT":   strconv.Itoa(len(doc.Research)),
		"EXPERIMENT_COUNT": strconv.Itoa(expCount),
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
		"NEXUM_VERSION":       nexumVerEsc,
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
	vercelCfg["buildCommand"] = farivalidate.FarisiteVercelBuildCommandEmpty()
	vercelCfg["outputDirectory"] = farivalidate.FarisiteVercelOutputDirectory()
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
	allowed := toF5Set(append([]string{"index.html", "vercel.json", guidesBundleRel, guidesChecksumRel, tapersBundleRel, tapersChecksumRel}, siteAssets...))
	bdirs := []string{filepath.Dir(guidesBundleRel), filepath.Dir(tapersBundleRel)}
	for _, name := range siteAssets {
		if dir := path.Dir(name); dir != "." {
			bdirs = append(bdirs, dir)
		}
	}
	bundleDirsSet := toF5Set(bdirs)

	return filepath.WalkDir(outDir, func(name string, d os.DirEntry, err error) error {
		if err != nil || name == outDir {
			return err
		}
		rel, err := filepath.Rel(outDir, name)
		if err != nil {
			return err
		}
		chk, cerr := farivalidate.TryFarisiteCheckOutputEntry(filepath.ToSlash(rel), d.IsDir(), d.Type()&os.ModeSymlink != 0, allowed, bundleDirsSet, name)
		if cerr != nil {
			return cerr
		}
		if !chk.Ok {
			return errors.New(chk.ErrorMsg)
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
		dst := filepath.Join(outDir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := copyFile(filepath.Join(siteRoot, filepath.FromSlash(name)), dst); err != nil {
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
	return "", errors.New(farivalidate.FarisiteCheckFaricFound(false).ErrorMsg)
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
			if chk, cerr := farivalidate.TryFarisiteCheckCssSyncOutcome(!bytes.Equal(body, compiled), filepath.Base(cssPath), fariName); cerr != nil {
				return cerr
			} else if !chk.Ok {
				return errors.New(chk.ErrorMsg)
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
