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
	catalogCountRE = regexp.MustCompile(`(?i)\b(\d+) (?:cataloged(?: components|:)|Catena components|collection components)`)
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

	var issues []string
	if hasPrivateCopy(text) {
		issues = append(issues, "private, stale or prototype reference")
	}
	for _, name := range invalidEntities {
		issues = append(issues, fmt.Sprintf("unknown HTML entity &%s;", name))
	}
	var dupIDs []string
	for name, count := range ids {
		if count > 1 {
			dupIDs = append(dupIDs, name)
		}
	}
	slices.Sort(dupIDs)
	for _, name := range dupIDs {
		issues = append(issues, "duplicate id: "+name)
	}

	for _, m := range svgPaintRefRE.FindAllStringSubmatch(text, -1) {
		frag := m[1]
		if ids[frag] == 0 {
			issues = append(issues, "unknown SVG paint or marker id: "+frag)
		}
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
		if u.Scheme != "" || u.Host != "" {
			continue
		}
		p, err := url.PathUnescape(u.Path)
		if err != nil {
			p = u.Path
		}
		if p == "" {
			if filepath.Base(filePath) == "engineering.html" && u.Fragment != "" {
				frag, err := url.PathUnescape(u.Fragment)
				if err != nil {
					frag = u.Fragment
				}
				if ids[frag] == 0 {
					issues = append(issues, "missing target: "+link)
				}
			}
			continue
		}
		if p == "/_vercel/insights/script.js" {
			continue
		}
		var target string
		if strings.HasPrefix(p, "/") {
			target = filepath.Join(absRoot, filepath.FromSlash(strings.TrimPrefix(p, "/")))
		} else {
			target = filepath.Join(filepath.Dir(filePath), filepath.FromSlash(p))
		}
		target, err = filepath.Abs(target)
		if err != nil {
			issues = append(issues, "unpublished local link: "+link)
			continue
		}
		if info, err := os.Stat(target); err == nil && info.IsDir() {
			target = filepath.Join(target, "index.html")
		}
		rel, err := filepath.Rel(absRoot, target)
		if err != nil || strings.HasPrefix(rel, "..") {
			issues = append(issues, "unpublished local link: "+link)
			continue
		}
		if info, err := os.Stat(target); err != nil || info.IsDir() {
			issues = append(issues, "unpublished local link: "+link)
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
	ids := make(map[string]struct{})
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
		if !sawRoot {
			sawRoot = true
			viewBox := ""
			for _, attr := range start.Attr {
				if attr.Name.Local == "viewBox" {
					viewBox = attr.Value
				}
			}
			if start.Name.Space != "http://www.w3.org/2000/svg" || start.Name.Local != "svg" || viewBox != "0 0 840 176" {
				issues = append(issues, "expected an 840 × 176 SVG")
			}
		}
		if start.Name.Local == "script" || start.Name.Local == "foreignObject" {
			issues = append(issues, "active SVG content")
		}
		for _, attr := range start.Attr {
			local := attr.Name.Local
			if local == "id" && attr.Value != "" {
				if _, dup := ids[attr.Value]; dup {
					issues = append(issues, "duplicate SVG id")
				}
				ids[attr.Value] = struct{}{}
			}
			if strings.HasPrefix(strings.ToLower(local), "on") || (strings.HasSuffix(strings.ToLower(local), "href") && !strings.HasPrefix(attr.Value, "#")) {
				issues = append(issues, "active or external SVG attribute")
			}
		}
	}
	if hasPrivateCopy(text) || svgExternalRE.MatchString(text) {
		issues = append(issues, "private or external SVG reference")
	}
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

	var errs []string
	for _, name := range []string{"index.html", "engineering.html", "tokens.css", "shell.css", "blueprint.css", "ecosystem.js"} {
		info, err := os.Stat(filepath.Join(absOut, name))
		if err != nil || info.IsDir() {
			errs = append(errs, "missing published asset: "+name)
		}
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
			errs = append(errs, fmt.Sprintf("README: missing %s plate", mode))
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
			for _, m := range catalogCountRE.FindAllStringSubmatch(string(b), -1) {
				n, err := strconv.Atoi(m[1])
				if err == nil && n != count {
					errs = append(errs, fmt.Sprintf("%s: catalog has %d components, not %d", filepath.Base(f), count, n))
				}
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
