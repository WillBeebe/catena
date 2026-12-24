package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"html"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

var (
	privateBaseRE = regexp.MustCompile(`(?i)~/repos/|/usr/local/[^/]+/home/|/Users/|/tmp/|\b(?:Elora|Hestia|23 Mothers)\b|fairi\.fyi|ecosystem-mocks|DESIGN_SYSTEM\.md|_research/|(?:https?://)?github\.com/WillBeebe/(?:comlink-client(?:/|\b)|nexum/blob/main/docs/ECOSYSTEM_ROADMAP\.md)`)
	tmpAllowedRE  = regexp.MustCompile(`/tmp/nx-<uid>/`)
	lunaRE        = regexp.MustCompile(`(?i)\bLuna\b`)
	guidesScriptRE = regexp.MustCompile(`(?s)<script id="guides-data" type="application/json">.*?</script>`)
	svgPaintRefRE = regexp.MustCompile(`url\(['"]?#([^'")]+)`)
	svgExternalRE = regexp.MustCompile(`(?i)@import|url\(\s*['"]?(?:https?:|data:|//|[a-z][^)]*\.)`)
	htmlTagRE     = regexp.MustCompile(`(?s)<([a-zA-Z][a-zA-Z0-9:-]*)(\s[^>]*)?/?>`)
	htmlAttrRE    = regexp.MustCompile(`([a-zA-Z_:][a-zA-Z0-9_.:-]*)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+))`)
	entityRefRE   = regexp.MustCompile(`&([a-zA-Z][a-zA-Z0-9]*);`)
	readmePlateRE = map[string]*regexp.Regexp{
		"light": regexp.MustCompile(`(?:srcset|src)="(?:\./)?(assets/[^" ]+-light\.svg)"`),
		"dark":  regexp.MustCompile(`(?:srcset|src)="(?:\./)?(assets/[^" ]+-dark\.svg)"`),
	}
	catalogCountRE   = regexp.MustCompile(`(?i)\b(\d+) (?:cataloged(?: components|:)|Catena components|collection components)`)
	siteDataStarRE   = regexp.MustCompile(`data-st="([^"]+)"`)
	siteTripsBlockRE = regexp.MustCompile(`(?s)\bTRIPS\s*=\s*\{(.*?)\n\s*\};`)
	siteTripEntryRE  = regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9_-]+)\s*:\s*\[\s*"[^"]*"\s*,\s*\[([^\]]*)\]`)
	siteQuotedStrRE  = regexp.MustCompile(`"([^"]+)"`)
)

func hasPrivateCopy(text string) bool {
	// Strip allowed /tmp/nx-<uid>/ placeholder before checking /tmp/.
	scrubbed := tmpAllowedRE.ReplaceAllString(text, "")
	if privateBaseRE.MatchString(scrubbed) {
		return true
	}
	editorial := guidesScriptRE.ReplaceAllString(text, "")
	return lunaRE.MatchString(editorial)
}

func isValidNamedHTML5Entity(name string) bool {
	raw := "&" + name + ";"
	return html.UnescapeString(raw) != raw
}

func parsePageHTML(text string) (ids map[string]int, links []string, invalidEntities []string) {
	ids = make(map[string]int)
	// Strip script/style/comment bodies before scanning tags & HTML entities.
	clean := stripScriptStyleComments(text)

	for _, tm := range htmlTagRE.FindAllStringSubmatch(clean, -1) {
		attrStr := tm[2]
		if attrStr == "" {
			continue
		}
		for _, am := range htmlAttrRE.FindAllStringSubmatch(attrStr, -1) {
			name := strings.ToLower(am[1])
			val := am[2]
			if am[3] != "" {
				val = am[3]
			} else if am[4] != "" {
				val = am[4]
			}
			if name == "id" {
				ids[val]++
			} else if (name == "src" || name == "href" || name == "poster") && val != "" {
				links = append(links, val)
			}
		}
	}

	seenBad := make(map[string]struct{})
	for _, em := range entityRefRE.FindAllStringSubmatch(clean, -1) {
		name := em[1]
		if !isValidNamedHTML5Entity(name) {
			if _, dup := seenBad[name]; !dup {
				seenBad[name] = struct{}{}
				invalidEntities = append(invalidEntities, name)
			}
		}
	}
	slices.Sort(invalidEntities)
	return ids, links, invalidEntities
}

var (
	scriptBlockRE  = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script>`)
	styleBlockRE   = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	textareaBodyRE = regexp.MustCompile(`(?is)(<textarea\b[^>]*>).*?(</textarea>)`)
	commentBlockRE = regexp.MustCompile(`(?s)<!--.*?-->`)
)

func stripScriptStyleComments(text string) string {
	s := commentBlockRE.ReplaceAllString(text, "")
	// Keep <script ...> opening tag attributes (like id="guides-data" and src="...")
	// while removing script/style bodies so JS template literals don't create false tag hits.
	s = scriptBlockRE.ReplaceAllStringFunc(s, func(m string) string {
		if idx := strings.IndexByte(m, '>'); idx >= 0 {
			return m[:idx+1] + "</script>"
		}
		return ""
	})
	s = styleBlockRE.ReplaceAllStringFunc(s, func(m string) string {
		if idx := strings.IndexByte(m, '>'); idx >= 0 {
			return m[:idx+1] + "</style>"
		}
		return ""
	})
	s = textareaBodyRE.ReplaceAllString(s, "$1$2")
	return s
}

func checkPage(root, filePath string) ([]string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	text := string(raw)
	ids, links, invalidEntities := parsePageHTML(text)

	var dupIDs []string
	for name, count := range ids {
		if count > 1 {
			dupIDs = append(dupIDs, fitUTF8Prefix(name, 128))
		}
	}
	slices.Sort(dupIDs)
	var missingPaintFrags []string
	for _, m := range svgPaintRefRE.FindAllStringSubmatch(text, -1) {
		frag := m[1]
		if ids[frag] == 0 {
			missingPaintFrags = append(missingPaintFrags, fitUTF8Prefix(frag, 128))
		}
	}
	entsBounded := make([]string, len(invalidEntities))
	for i, e := range invalidEntities {
		entsBounded[i] = fitUTF8Prefix(e, 64)
	}
	issues, aerr := farivalidate.TryFarisiteAuditCollectPageIssues(farivalidate.PageAuditInF5{
		HasPrivateCopy: hasPrivateCopy(text), InvalidEntities: entsBounded, DupIds: dupIDs, MissingPaintFrags: missingPaintFrags,
	})
	if aerr != nil {
		return nil, aerr
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	for _, link := range links {
		u, err := url.Parse(link)
		if err != nil {
			issues = append(issues, "invalid local link: "+link)
			continue
		}
		p, err := url.PathUnescape(u.Path)
		if err != nil {
			p = u.Path
		}
		var frag string
		var fragExists bool
		if u.Fragment != "" {
			if f, ferr := url.PathUnescape(u.Fragment); ferr == nil {
				frag = f
			} else {
				frag = u.Fragment
			}
			fragExists = ids[frag] > 0
		}
		plan, perr := farivalidate.TryFarisiteAuditPlanLinkTarget(farivalidate.LinkTargetPlanInF5{
			IsEngineering:   filepath.Base(filePath) == "engineering.html",
			HasSchemeOrHost: u.Scheme != "" || u.Host != "",
			UrlPath:         fitUTF8Prefix(p, 256), Fragment: fitUTF8Prefix(frag, 128),
			FragExists: fragExists, Link: fitUTF8Prefix(link, 512),
		})
		if perr != nil {
			return nil, perr
		}
		if plan.Action == "skip" {
			continue
		}
		if plan.Action == "issue" {
			issues = append(issues, plan.IssueMsg)
			continue
		}
		var target string
		if plan.UseRootBase {
			target = filepath.Join(absRoot, filepath.FromSlash(plan.TrimmedPath))
		} else {
			target = filepath.Join(filepath.Dir(filePath), filepath.FromSlash(plan.TrimmedPath))
		}
		target, err = filepath.Abs(target)
		if err != nil {
			issues = append(issues, "unpublished local link: "+link)
			continue
		}
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			target = filepath.Join(target, "index.html")
		}
		rel, rerr := filepath.Rel(absRoot, target)
		relSlash := ".."
		if rerr == nil {
			relSlash = filepath.ToSlash(rel)
		}
		info, serr := os.Stat(target)
		lchk, lerr := farivalidate.TryFarisiteAuditCheckLocalLinkRel(fitUTF8Prefix(relSlash, 512), serr == nil, serr == nil && info.IsDir(), fitUTF8Prefix(link, 512))
		if lerr != nil {
			return nil, lerr
		}
		if !lchk.F0 && lchk.F1 != "" {
			issues = append(issues, lchk.F1)
		}
	}
	return issues, nil
}

func checkBanner(filePath string) ([]string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	text := string(raw)
	dec := xml.NewDecoder(bytes.NewReader(raw))

	var issues []string
	ids := farivalidate.F5Set[string]{}
	sawRoot := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("invalid SVG XML in %s: %w", filePath, err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		viewBox := ""
		attrLocals := make([]string, 0, len(start.Attr))
		attrVals := make([]string, 0, len(start.Attr))
		for _, attr := range start.Attr {
			if attr.Name.Local == "viewBox" {
				viewBox = fitUTF8Prefix(attr.Value, 64)
			}
			lowerLocal := strings.ToLower(attr.Name.Local)
			if attr.Name.Local == "id" || strings.HasPrefix(lowerLocal, "on") || strings.HasSuffix(lowerLocal, "href") {
				val := attr.Value
				if attr.Name.Local != "id" {
					val = fitUTF8Prefix(val, 64)
				}
				attrLocals = append(attrLocals, fitUTF8Prefix(attr.Name.Local, 64))
				attrVals = append(attrVals, val)
			}
		}
		chk, ferr := farivalidate.TryFarisiteCheckSvgElement(!sawRoot, start.Name.Space, start.Name.Local, viewBox, attrLocals, attrVals, ids)
		sawRoot = true
		if ferr != nil {
			return nil, ferr
		}
		if !chk.F0 && chk.F1 != "" {
			issues = append(issues, chk.F1)
		}
		ids = chk.F2
	}
	return farivalidate.TryFarisiteCheckBannerSvgIssues(issues, hasPrivateCopy(text) || svgExternalRE.MatchString(text))
}

// checkSiteMapStars enforces that every star referenced in site.js TRIPS and
// every data-st star in index.html resolves to an existing #Project-<name>
// element in index.html, preventing runtime TypeErrors on retired slugs.
func checkSiteMapStars(outputRoot string) ([]string, error) {
	indexPath := filepath.Join(outputRoot, "index.html")
	jsPath := filepath.Join(outputRoot, "site.js")
	if info, err := os.Stat(indexPath); err != nil || info.IsDir() {
		return nil, nil
	}
	if info, err := os.Stat(jsPath); err != nil || info.IsDir() {
		return nil, nil
	}
	indexRaw, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, err
	}
	jsRaw, err := os.ReadFile(jsPath)
	if err != nil {
		return nil, err
	}
	indexText := string(indexRaw)
	ids, _, _ := parsePageHTML(indexText)
	cleanIndex := stripScriptStyleComments(indexText)

	mapStars := make(map[string]bool)
	for _, m := range siteDataStarRE.FindAllStringSubmatch(cleanIndex, -1) {
		mapStars[m[1]] = true
	}

	var issues []string
	var sortedStars []string
	for st := range mapStars {
		sortedStars = append(sortedStars, st)
	}
	slices.Sort(sortedStars)
	for _, st := range sortedStars {
		if ids["Project-"+st] == 0 {
			issues = append(issues, fmt.Sprintf("index.html: map star %q missing Project-%s entry", st, st))
		}
	}

	if bm := siteTripsBlockRE.FindStringSubmatch(string(jsRaw)); bm != nil {
		for _, em := range siteTripEntryRE.FindAllStringSubmatch(bm[1], -1) {
			tripName := em[1]
			for _, sm := range siteQuotedStrRE.FindAllStringSubmatch(em[2], -1) {
				star := sm[1]
				if ids["Project-"+star] == 0 {
					issues = append(issues, fmt.Sprintf("site.js: TRIPS.%s references missing Project-%s in index.html", tripName, star))
				}
				if !mapStars[star] {
					issues = append(issues, fmt.Sprintf("site.js: TRIPS.%s references star %q absent from index.html map", tripName, star))
				}
			}
		}
	}
	slices.Sort(issues)
	return issues, nil
}

func auditPublicSite(outputRoot, repoRoot string) ([]string, error) {
	absOut, err := filepath.Abs(outputRoot)
	if err != nil {
		return nil, err
	}
	absRepo, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, err
	}

	var missingAssets []string
	for _, name := range farivalidate.FarisitePublishedSiteAssets() {
		info, err := os.Stat(filepath.Join(absOut, name))
		if err != nil || info.IsDir() {
			missingAssets = append(missingAssets, name)
		}
	}
	errs, aerr := farivalidate.TryFarisiteAuditCollectSitePreErrors(farivalidate.AuditPublicSitePreInF5{
		MissingPublishedAssets: missingAssets,
	})
	if aerr != nil {
		return nil, aerr
	}

	var htmlFiles []string
	err = filepath.WalkDir(absOut, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".html") {
			htmlFiles = append(htmlFiles, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(htmlFiles)
	for _, page := range htmlFiles {
		issues, err := checkPage(absOut, page)
		if err != nil {
			return nil, err
		}
		rel, _ := filepath.Rel(absOut, page)
		for _, issue := range issues {
			errs = append(errs, fmt.Sprintf("%s: %s", filepath.ToSlash(rel), issue))
		}
	}

	starIssues, err := checkSiteMapStars(absOut)
	if err != nil {
		return nil, err
	}
	errs = append(errs, starIssues...)

	readmePath := filepath.Join(absRepo, "README.md")
	readmeRaw, err := os.ReadFile(readmePath)
	if err != nil {
		return nil, err
	}
	readme := string(readmeRaw)
	if hasPrivateCopy(readme) {
		errs = append(errs, "README: private, stale or prototype reference")
	}
	for _, mode := range []string{"light", "dark"} {
		re := readmePlateRE[mode]
		matches := re.FindAllStringSubmatch(readme, -1)
		seen := make(map[string]struct{})
		var paths []string
		for _, m := range matches {
			if _, dup := seen[m[1]]; !dup {
				seen[m[1]] = struct{}{}
				paths = append(paths, m[1])
			}
		}
		slices.Sort(paths)
		if len(paths) == 0 {
			if msg, merr := farivalidate.TryFarisiteAuditCheckPlateMode(mode, 0); merr == nil && msg != "" {
				errs = append(errs, msg)
			}
		}
		for _, rel := range paths {
			issues, err := checkBanner(filepath.Join(absRepo, filepath.FromSlash(rel)))
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s: %v", rel, err))
				continue
			}
			for _, issue := range issues {
				errs = append(errs, fmt.Sprintf("%s: %s", rel, issue))
			}
		}
	}

	colPath := filepath.Join(absRepo, "collection.json")
	if info, err := os.Stat(colPath); err == nil && !info.IsDir() {
		colRaw, err := os.ReadFile(colPath)
		if err != nil {
			return nil, err
		}
		var col struct {
			Components []json.RawMessage `json:"components"`
		}
		if err := json.Unmarshal(colRaw, &col); err != nil {
			return nil, err
		}
		count := len(col.Components)
		filesToCheck := []string{readmePath}
		filesToCheck = append(filesToCheck, htmlFiles...)
		svgMatches, _ := filepath.Glob(filepath.Join(absRepo, "assets", "*.svg"))
		slices.Sort(svgMatches)
		filesToCheck = append(filesToCheck, svgMatches...)
		for _, f := range filesToCheck {
			b, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			matches := catalogCountRE.FindAllStringSubmatch(string(b), -1)
			mentioned := make([]int64, 0, len(matches))
			for _, m := range matches {
				if n, err := strconv.Atoi(m[1]); err == nil {
					mentioned = append(mentioned, int64(n))
				}
			}
			if cerrs, cerr := farivalidate.TryFarisiteAuditCheckCatalogCounts(farivalidate.CatalogCountCheckInF5{
				FileBase: fitUTF8Prefix(filepath.Base(f), 128), CatalogCount: int64(count), MentionedCounts: mentioned,
			}); cerr != nil {
				return nil, cerr
			} else {
				errs = append(errs, cerrs...)
			}
		}
	}
	return errs, nil
}

func runAudit(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite audit", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var outputDir, repoFlag string
	fs.StringVar(&outputDir, "output", "", "built site root (default: <repo>/site/dist)")
	fs.StringVar(&repoFlag, "repo", "", "checkout with README and assets")
	if err := fs.Parse(args); err != nil {
		return err
	}
	repoRoot, err := resolveRepoRoot(repoFlag)
	if err != nil {
		return err
	}
	if outputDir == "" && fs.NArg() == 1 {
		outputDir = fs.Arg(0)
	} else if fs.NArg() > 1 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if outputDir == "" {
		outputDir = filepath.Join(repoRoot, "site", "dist")
	}
	errs, err := auditPublicSite(outputDir, repoRoot)
	if err != nil {
		return err
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "\n"))
	}
	_, err = fmt.Fprintln(stdout, "Checked public pages, links and README plates.")
	return err
}
