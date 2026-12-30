package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// buildTargetSpec identifies a GOOS/GOARCH/build-tags configuration for scanning.
type buildTargetSpec struct {
	GOOS   string   `json:"goos,omitempty"`
	GOARCH string   `json:"goarch,omitempty"`
	Tags   []string `json:"tags,omitempty"`
}

func (b buildTargetSpec) canonicalKey() string {
	osName := strings.TrimSpace(b.GOOS)
	archName := strings.TrimSpace(b.GOARCH)
	base := osName + "/" + archName
	if osName == "" && archName == "" {
		base = "host"
	}
	if len(b.Tags) == 0 {
		return base
	}
	tags := append([]string{}, b.Tags...)
	sort.Strings(tags)
	return base + ":" + strings.Join(tags, ",")
}

// moduleOwner captures Go-metadata-resolved ownership for a package or import.
type moduleOwner struct {
	Path           string `json:"path"`
	Dir            string `json:"dir,omitempty"`
	Version        string `json:"version,omitempty"`
	Main           bool   `json:"main,omitempty"`
	Replaced       bool   `json:"replaced,omitempty"`
	ReplacePath    string `json:"replace_path,omitempty"`
	ReplaceVersion string `json:"replace_version,omitempty"`
	ReplaceLocal   bool   `json:"replace_local,omitempty"`
	AttributedFrom string `json:"attributed_from,omitempty"`
}

func (o moduleOwner) identityKey() string {
	return o.Path + "\x00" + o.Version
}

// resolvedImport records the resolved module ownership of a single imported package.
type resolvedImport struct {
	ImportPath     string `json:"import_path"`
	ModulePath     string `json:"module_path,omitempty"`
	ModuleDir      string `json:"module_dir,omitempty"`
	ModuleVersion  string `json:"module_version,omitempty"`
	Main           bool   `json:"main,omitempty"`
	Replaced       bool   `json:"replaced,omitempty"`
	ReplacePath    string `json:"replace_path,omitempty"`
	ReplaceVersion string `json:"replace_version,omitempty"`
	ReplaceLocal   bool   `json:"replace_local,omitempty"`
	Standard       bool   `json:"standard,omitempty"`
	AttributedFrom string `json:"attributed_from,omitempty"`
}

// directEdge represents a single sorted direct import edge.
type directEdge struct {
	From       string `json:"from"`
	To         string `json:"to"`
	FromModule string `json:"from_module,omitempty"`
	ToModule   string `json:"to_module,omitempty"`
	Kind       string `json:"kind"` // "prod", "test", "xtest"
}

// ownershipViolation captures fail-closed ownership or loader findings.
type ownershipViolation struct {
	Kind           string   `json:"kind"` // "unexpanded_pattern", "ambiguous_owner", "unknown_owner", "loader_error", "module_replace", "gomod_mismatch"
	Package        string   `json:"package,omitempty"`
	Detail         string   `json:"detail"`
	Owners         []string `json:"owners,omitempty"`
	ReplacePath    string   `json:"replace_path,omitempty"`
	ReplaceVersion string   `json:"replace_version,omitempty"`
	ReplaceLocal   bool     `json:"replace_local,omitempty"`
}

// ownershipPackageRecord holds the resolved metadata for one package in a scan.
type ownershipPackageRecord struct {
	ImportPath        string           `json:"import_path"`
	OwnerModule       string           `json:"owner_module,omitempty"`
	OwnerVersion      string           `json:"owner_version,omitempty"`
	OwnerDir          string           `json:"owner_dir,omitempty"`
	AuditedRootModule string           `json:"audited_root_module,omitempty"`
	IsSynthetic       bool             `json:"is_synthetic,omitempty"`
	ForTest           string           `json:"for_test,omitempty"`
	DirectEdges       []directEdge     `json:"direct_edges,omitempty"`
	ResolvedImports   []resolvedImport `json:"resolved_imports,omitempty"`
}

// ownershipScanOptions configures a module-ownership scan of a single Go module pattern.
type ownershipScanOptions struct {
	ModDir        string
	ReposDir      string
	GoWork        string
	GoProxy       string
	Pattern       string
	IncludeTests  bool
	Required      bool
	FailOnReplace bool
	Target        buildTargetSpec
	Repo          string
	ModuleDir     string
}

// ownershipScanResult holds the deterministic output of an ownership scan.
type ownershipScanResult struct {
	AuditedRootModule string                   `json:"audited_root_module,omitempty"`
	AuditedRootDir    string                   `json:"audited_root_dir,omitempty"`
	GoModPath         string                   `json:"go_mod_path,omitempty"`
	Target            buildTargetSpec          `json:"target,omitempty"`
	IncludeTests      bool                     `json:"include_tests,omitempty"`
	Expanded          []string                 `json:"expanded,omitempty"`
	Packages          []ownershipPackageRecord `json:"packages,omitempty"`
	Owners            map[string]moduleOwner   `json:"owners,omitempty"`
	DirectEdges       []directEdge             `json:"direct_edges,omitempty"`
	Adjacency         map[string][]string      `json:"-"`
	Violations        []ownershipViolation     `json:"violations,omitempty"`
	Errors            []string                 `json:"errors,omitempty"`
}

// buildTargetInventory separates production and test evidence for one build target.
type buildTargetInventory struct {
	Key    string               `json:"key"`
	Target buildTargetSpec      `json:"target"`
	Prod   *ownershipScanResult `json:"prod,omitempty"`
	Test   *ownershipScanResult `json:"test,omitempty"`
	Errors []string             `json:"errors,omitempty"`
}

// goListPkgMeta is the decoded representation of one object from `go list -json`.
type goListPkgMeta struct {
	Dir          string            `json:"Dir"`
	ImportPath   string            `json:"ImportPath"`
	Name         string            `json:"Name"`
	Standard     bool              `json:"Standard"`
	ForTest      string            `json:"ForTest"`
	Imports      []string          `json:"Imports"`
	TestImports  []string          `json:"TestImports"`
	XTestImports []string          `json:"XTestImports"`
	Deps         []string          `json:"Deps"`
	Module       *goListModuleMeta `json:"Module"`
	Error        *goListErrMeta    `json:"Error"`
	DepsErrors   []*goListErrMeta  `json:"DepsErrors"`
}

type goListModuleMeta struct {
	Path    string            `json:"Path"`
	Version string            `json:"Version"`
	Main    bool              `json:"Main"`
	Dir     string            `json:"Dir"`
	GoMod   string            `json:"GoMod"`
	Replace *goListModuleMeta `json:"Replace"`
	Error   *goListErrMeta    `json:"Error"`
}

type goListErrMeta struct {
	ImportStack []string `json:"ImportStack"`
	Pos         string   `json:"Pos"`
	Err         string   `json:"Err"`
}

// moduleOwnsPath checks exact slash-boundary ownership so that e.g.
// github.com/WillBeebe/ada does NOT match github.com/WillBeebe/ada-conversation.
func moduleOwnsPath(modPath, importPath string) bool {
	if modPath == "" || importPath == "" {
		return false
	}
	return importPath == modPath || strings.HasPrefix(importPath, modPath+"/")
}

// normalizeGoListImport strips ` [pkg.test]` test-variant suffixes and `vendor/` prefix.
func normalizeGoListImport(raw string) string {
	s := strings.TrimSpace(raw)
	if i := strings.Index(s, " ["); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimPrefix(s, "vendor/")
	return s
}

// sanitizeOwnerDir converts an absolute filesystem directory into a deterministic,
// portable relative path when inside reposDir, modDir, or goModCache.
func sanitizeOwnerDir(rawDir, reposDir, modDir, goModCache string) string {
	rawDir = strings.TrimSpace(rawDir)
	if rawDir == "" {
		return ""
	}
	cleanRaw := filepath.Clean(rawDir)
	if reposDir != "" {
		if rel, err := filepath.Rel(filepath.Clean(reposDir), cleanRaw); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(rel)
		}
	}
	if modDir != "" {
		if rel, err := filepath.Rel(filepath.Clean(modDir), cleanRaw); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return filepath.ToSlash(rel)
		}
	}
	if goModCache != "" {
		if rel, err := filepath.Rel(filepath.Clean(goModCache), cleanRaw); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return "modcache/" + filepath.ToSlash(rel)
		}
	}
	if filepath.IsAbs(cleanRaw) {
		return "<external>"
	}
	return filepath.ToSlash(cleanRaw)
}

func goEnvWithTarget(goWork, goProxy string, target buildTargetSpec) []string {
	env := goEnvWith(goWork, goProxy)
	filtered := make([]string, 0, len(env)+2)
	for _, kv := range env {
		if strings.HasPrefix(kv, "GOOS=") && target.GOOS != "" {
			continue
		}
		if strings.HasPrefix(kv, "GOARCH=") && target.GOARCH != "" {
			continue
		}
		filtered = append(filtered, kv)
	}
	if target.GOOS != "" {
		filtered = append(filtered, "GOOS="+target.GOOS)
	}
	if target.GOARCH != "" {
		filtered = append(filtered, "GOARCH="+target.GOARCH)
	}
	return filtered
}

func convertModuleMeta(m *goListModuleMeta, reposDir, modDir, goModCache string) moduleOwner {
	if m == nil {
		return moduleOwner{}
	}
	o := moduleOwner{
		Path:    m.Path,
		Dir:     sanitizeOwnerDir(m.Dir, reposDir, modDir, goModCache),
		Version: m.Version,
		Main:    m.Main,
	}
	if m.Replace != nil {
		o.Replaced = true
		o.ReplacePath = m.Replace.Path
		o.ReplaceVersion = m.Replace.Version
		o.ReplaceLocal = m.Replace.Version == "" || isLocalReplacePath(m.Replace.Path)
		if m.Replace.Dir != "" {
			o.Dir = sanitizeOwnerDir(m.Replace.Dir, reposDir, modDir, goModCache)
		}
	}
	return o
}

// findShortestWitness computes the lexicographically deterministic shortest directed
// import path from `from` to `to` via BFS, or nil if unreachable.
func findShortestWitness(adj map[string][]string, from, to string) []string {
	return findShortestWitnessWithStartExtras(adj, nil, from, to)
}

func findShortestWitnessWithStartExtras(adj, startExtras map[string][]string, from, to string) []string {
	if from == "" || to == "" {
		return nil
	}
	if from == to {
		return []string{from}
	}
	type node struct {
		pkg    string
		parent int
	}
	queue := []node{{pkg: from, parent: -1}}
	visited := map[string]bool{from: true}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		neighbors := adj[cur.pkg]
		if head == 0 && len(startExtras[from]) > 0 {
			set := make(map[string]bool, len(neighbors)+len(startExtras[from]))
			for _, n := range neighbors {
				set[n] = true
			}
			for _, n := range startExtras[from] {
				set[n] = true
			}
			neighbors = sortedKeys(set)
		}
		for _, next := range neighbors {
			if visited[next] {
				continue
			}
			visited[next] = true
			if next == to {
				var path []string
				path = append(path, to)
				for idx := head; idx >= 0; idx = queue[idx].parent {
					path = append(path, queue[idx].pkg)
				}
				for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
					path[i], path[j] = path[j], path[i]
				}
				return path
			}
			queue = append(queue, node{pkg: next, parent: head})
		}
	}
	return nil
}

type witnessGraphs struct {
	prod       map[string][]string
	testProd   map[string][]string
	testOnly   map[string][]string
	ownerByPkg map[string]string
	rootByPkg  map[string]string
}

func (g witnessGraphs) witnessFor(layer, from, to string) []string {
	switch layer {
	case "package":
		return findShortestWitness(g.prod, from, to)
	case "test":
		return findShortestWitnessWithStartExtras(g.testProd, g.testOnly, from, to)
	default:
		return nil
	}
}

type witnessGraphBuilder struct {
	prodSet     map[string]map[string]bool
	testProdSet map[string]map[string]bool
	testOnlySet map[string]map[string]bool
	ownerByPkg  map[string]string
	rootByPkg   map[string]string
}

func newWitnessGraphBuilder() *witnessGraphBuilder {
	return &witnessGraphBuilder{
		prodSet:     map[string]map[string]bool{},
		testProdSet: map[string]map[string]bool{},
		testOnlySet: map[string]map[string]bool{},
		ownerByPkg:  map[string]string{},
		rootByPkg:   map[string]string{},
	}
}

func addAdjEdge(m map[string]map[string]bool, from, to string) {
	if from == "" || to == "" || from == to {
		return
	}
	s := m[from]
	if s == nil {
		s = map[string]bool{}
		m[from] = s
	}
	s[to] = true
}

func (b *witnessGraphBuilder) recordOwner(pkg, owner, root string) {
	if pkg != "" && owner != "" {
		b.ownerByPkg[pkg] = owner
	}
	if pkg != "" && root != "" {
		b.rootByPkg[pkg] = root
	}
}

func (b *witnessGraphBuilder) addProdEdge(e directEdge) {
	if e.Kind != "" && e.Kind != "prod" {
		return
	}
	addAdjEdge(b.prodSet, e.From, e.To)
	addAdjEdge(b.testProdSet, e.From, e.To)
	if e.FromModule != "" {
		b.ownerByPkg[e.From] = e.FromModule
	}
	if e.ToModule != "" {
		b.ownerByPkg[e.To] = e.ToModule
	}
}

func (b *witnessGraphBuilder) addTestEdge(e directEdge) {
	if e.FromModule != "" {
		b.ownerByPkg[e.From] = e.FromModule
	}
	if e.ToModule != "" {
		b.ownerByPkg[e.To] = e.ToModule
	}
	if e.Kind == "test" || e.Kind == "xtest" {
		addAdjEdge(b.testOnlySet, e.From, e.To)
		return
	}
	addAdjEdge(b.testProdSet, e.From, e.To)
}

func (b *witnessGraphBuilder) build() witnessGraphs {
	freeze := func(m map[string]map[string]bool) map[string][]string {
		out := make(map[string][]string, len(m))
		for k, s := range m {
			out[k] = sortedKeys(s)
		}
		return out
	}
	return witnessGraphs{
		prod:       freeze(b.prodSet),
		testProd:   freeze(b.testProdSet),
		testOnly:   freeze(b.testOnlySet),
		ownerByPkg: b.ownerByPkg,
		rootByPkg:  b.rootByPkg,
	}
}

func dedupeSortedDirectEdges(edges []directEdge) []directEdge {
	if len(edges) == 0 {
		return nil
	}
	seen := make(map[string]directEdge, len(edges))
	for _, e := range edges {
		k := e.From + "\x00" + e.To + "\x00" + e.Kind
		if prev, ok := seen[k]; !ok || (prev.ToModule == "" && e.ToModule != "") || (prev.FromModule == "" && e.FromModule != "") {
			seen[k] = e
		}
	}
	out := make([]directEdge, 0, len(seen))
	for _, e := range seen {
		out = append(out, e)
	}
	sortDirectEdges(out)
	return out
}

// resolveOwnershipFromGoList resolves package ownership, direct edges, adjacency,
// and fail-closed ownership violations from decoded `go list -deps [-test] -json` entries.
func resolveOwnershipFromGoList(pkgs []goListPkgMeta, roots map[string]bool, auditedRoot moduleOwner, opts ownershipScanOptions, goModCache string) *ownershipScanResult {
	res := &ownershipScanResult{
		AuditedRootModule: auditedRoot.Path,
		AuditedRootDir:    auditedRoot.Dir,
		Target:            opts.Target,
		IncludeTests:      opts.IncludeTests,
		Owners:            map[string]moduleOwner{},
		Adjacency:         map[string][]string{},
	}

	expanded := make([]string, 0, len(roots))
	for r := range roots {
		expanded = append(expanded, r)
	}
	sort.Strings(expanded)
	res.Expanded = expanded

	if opts.Required && len(expanded) == 0 {
		res.Violations = append(res.Violations, ownershipViolation{
			Kind:   "unexpanded_pattern",
			Detail: fmt.Sprintf("required pattern %q expanded to zero packages", opts.Pattern),
		})
	}

	// Pass 1: index direct owners by ImportPath and normalized path, collect loader errors.
	directOwnerByRaw := map[string]moduleOwner{}
	directOwnerByNorm := map[string][]moduleOwner{}
	isStd := map[string]bool{}
	seenViolation := map[string]bool{}
	addViolation := func(v ownershipViolation) {
		sort.Strings(v.Owners)
		key := v.Kind + "\x00" + v.Package + "\x00" + v.Detail + "\x00" + strings.Join(v.Owners, ",")
		if seenViolation[key] {
			return
		}
		seenViolation[key] = true
		res.Violations = append(res.Violations, v)
	}

	for _, p := range pkgs {
		norm := normalizeGoListImport(p.ImportPath)
		if p.Standard || (!strings.HasPrefix(p.ImportPath, "vendor/") && isStdlibPkg(norm)) {
			isStd[p.ImportPath] = true
			if !strings.HasPrefix(p.ImportPath, "vendor/") {
				isStd[norm] = true
			}
		}
		if p.Error != nil && p.Error.Err != "" {
			addViolation(ownershipViolation{
				Kind:    "loader_error",
				Package: p.ImportPath,
				Detail:  p.Error.Err,
			})
			if strings.Contains(p.Error.Err, "ambiguous import") {
				addViolation(ownershipViolation{
					Kind:    "ambiguous_owner",
					Package: norm,
					Detail:  p.Error.Err,
				})
			}
		}
		for _, de := range p.DepsErrors {
			if de != nil && de.Err != "" {
				addViolation(ownershipViolation{
					Kind:    "loader_error",
					Package: p.ImportPath,
					Detail:  de.Err,
				})
				if strings.Contains(de.Err, "ambiguous import") {
					addViolation(ownershipViolation{
						Kind:    "ambiguous_owner",
						Package: norm,
						Detail:  de.Err,
					})
				}
			}
		}
		if p.Module != nil && p.Module.Error != nil && p.Module.Error.Err != "" {
			addViolation(ownershipViolation{
				Kind:    "loader_error",
				Package: p.ImportPath,
				Detail:  p.Module.Error.Err,
			})
		}
		if p.Module != nil && p.Module.Path != "" {
			o := convertModuleMeta(p.Module, opts.ReposDir, opts.ModDir, goModCache)
			directOwnerByRaw[p.ImportPath] = o
			if !strings.HasSuffix(p.ImportPath, ".test") {
				// Record distinct (path, version) owners for normalized non-synthetic package paths.
				dup := false
				for _, prev := range directOwnerByNorm[norm] {
					if prev.identityKey() == o.identityKey() {
						dup = true
						break
					}
				}
				if !dup {
					directOwnerByNorm[norm] = append(directOwnerByNorm[norm], o)
				}
			}
			if o.Replaced && opts.FailOnReplace {
				addViolation(ownershipViolation{
					Kind:           "module_replace",
					Package:        norm,
					Detail:         fmt.Sprintf("module %s is replaced by %s", o.Path, o.ReplacePath),
					Owners:         []string{o.Path},
					ReplacePath:    o.ReplacePath,
					ReplaceVersion: o.ReplaceVersion,
					ReplaceLocal:   o.ReplaceLocal,
				})
			}
		}
	}

	// Pass 2: detect ambiguous owners across normalized package paths.
	for norm, owners := range directOwnerByNorm {
		if len(owners) > 1 {
			ids := make([]string, 0, len(owners))
			for _, o := range owners {
				if o.Version != "" {
					ids = append(ids, o.Path+"@"+o.Version)
				} else {
					ids = append(ids, o.Path)
				}
			}
			sort.Strings(ids)
			addViolation(ownershipViolation{
				Kind:    "ambiguous_owner",
				Package: norm,
				Detail:  fmt.Sprintf("package %s resolved to multiple module owners: %s", norm, strings.Join(ids, ", ")),
				Owners:  ids,
			})
		}
	}

	// Helper to resolve owner for a package, including synthetic test attribution.
	resolveOwner := func(p goListPkgMeta) (moduleOwner, bool) {
		if o, ok := directOwnerByRaw[p.ImportPath]; ok {
			return o, true
		}
		norm := normalizeGoListImport(p.ImportPath)
		if isStd[p.ImportPath] || isStd[norm] {
			return moduleOwner{}, false
		}
		// Test-recompiled dependency variant (e.g. "dep [root.test]"): attribute to `dep`, not `root`.
		if strings.Contains(p.ImportPath, " [") && norm != p.ForTest && norm != p.ForTest+"_test" {
			if o, ok := directOwnerByRaw[norm]; ok {
				o.AttributedFrom = norm
				return o, true
			}
			if list := directOwnerByNorm[norm]; len(list) == 1 {
				o := list[0]
				o.AttributedFrom = norm
				return o, true
			}
		}
		// Synthetic test main binary (e.g. "pkg.test") or external test ("pkg_test [pkg.test]").
		if p.ForTest != "" {
			if o, ok := directOwnerByRaw[p.ForTest]; ok {
				o.AttributedFrom = p.ForTest
				return o, true
			}
			if list := directOwnerByNorm[p.ForTest]; len(list) == 1 {
				o := list[0]
				o.AttributedFrom = p.ForTest
				return o, true
			}
		}
		if strings.HasSuffix(p.ImportPath, ".test") && p.Name == "main" {
			orig := strings.TrimSuffix(p.ImportPath, ".test")
			if o, ok := directOwnerByRaw[orig]; ok {
				o.AttributedFrom = orig
				return o, true
			}
			if list := directOwnerByNorm[orig]; len(list) == 1 {
				o := list[0]
				o.AttributedFrom = orig
				return o, true
			}
		}
		if strings.Contains(p.ImportPath, " [") {
			if o, ok := directOwnerByRaw[norm]; ok {
				o.AttributedFrom = norm
				return o, true
			}
			if list := directOwnerByNorm[norm]; len(list) == 1 {
				o := list[0]
				o.AttributedFrom = norm
				return o, true
			}
		}
		return moduleOwner{}, false
	}

	// Pass 3: populate Owners map, fail closed on unknown non-stdlib owners, build adjacency & direct edges.
	adjSet := map[string]map[string]bool{}
	addAdj := func(from, to string) {
		if from == "" || to == "" || from == to {
			return
		}
		s := adjSet[from]
		if s == nil {
			s = map[string]bool{}
			adjSet[from] = s
		}
		s[to] = true
	}

	edgeSet := map[string]directEdge{}
	addEdge := func(e directEdge) {
		if e.From == "" || e.To == "" || e.From == e.To {
			return
		}
		k := e.From + "\x00" + e.To + "\x00" + e.Kind
		edgeSet[k] = e
	}

	for _, p := range pkgs {
		norm := normalizeGoListImport(p.ImportPath)
		if isStd[p.ImportPath] || isStd[norm] {
			continue
		}
		o, ok := resolveOwner(p)
		if !ok {
			addViolation(ownershipViolation{
				Kind:    "unknown_owner",
				Package: p.ImportPath,
				Detail:  fmt.Sprintf("non-standard package %s has no resolved Go module owner", p.ImportPath),
			})
		} else {
			res.Owners[norm] = o
			// Verify exact slash-boundary ownership (catches lookalikes like ada vs ada-conversation).
			// Only remap external-test or synthetic testmain binaries using Go synthetic metadata, never `_test` suffix alone.
			checkPath := norm
			if p.ForTest != "" && norm == p.ForTest+"_test" {
				checkPath = p.ForTest
			} else if strings.HasSuffix(p.ImportPath, ".test") && p.Name == "main" {
				if o.AttributedFrom != "" {
					checkPath = o.AttributedFrom
				} else if opts.IncludeTests {
					checkPath = strings.TrimSuffix(p.ImportPath, ".test")
				}
			}
			if o.Path != "" && !moduleOwnsPath(o.Path, checkPath) {
				addViolation(ownershipViolation{
					Kind:    "unknown_owner",
					Package: norm,
					Detail:  fmt.Sprintf("package %s does not lie within declared module %s slash boundary", norm, o.Path),
					Owners:  []string{o.Path},
				})
			}
		}
	}

	isSyntheticPkg := func(p goListPkgMeta) bool {
		return p.ForTest != "" || (strings.HasSuffix(p.ImportPath, ".test") && p.Name == "main")
	}

	prodPair := map[string]bool{}
	for _, p := range pkgs {
		norm := normalizeGoListImport(p.ImportPath)
		if isStd[p.ImportPath] || isStd[norm] || isSyntheticPkg(p) {
			continue
		}
		for _, rawImp := range p.Imports {
			imp := normalizeGoListImport(rawImp)
			if imp != "" && imp != norm && !isStd[rawImp] && !isStd[imp] && !isStdlibPkg(imp) {
				prodPair[norm+"\x00"+imp] = true
			}
		}
	}

	for _, p := range pkgs {
		norm := normalizeGoListImport(p.ImportPath)
		if isStd[p.ImportPath] || isStd[norm] {
			continue
		}
		isSynthetic := isSyntheticPkg(p)
		isTestMain := strings.HasSuffix(p.ImportPath, ".test") && p.Name == "main"
		isSelfOrExtTest := p.ForTest != "" && (norm == p.ForTest || norm == p.ForTest+"_test")
		// Attribute synthetic test binary/self/external test edges to the originating root package when testing.
		// Keep test-recompiled dependency variants (e.g. "dep [root.test]") attributed to `dep`, not `root`.
		edgeFrom := norm
		if isSelfOrExtTest && roots[p.ForTest] && opts.IncludeTests {
			edgeFrom = p.ForTest
		} else if isTestMain {
			orig := strings.TrimSuffix(p.ImportPath, ".test")
			if roots[orig] && opts.IncludeTests {
				edgeFrom = orig
			}
		}
		fromMod := res.Owners[edgeFrom].Path

		for _, rawImp := range p.Imports {
			imp := normalizeGoListImport(rawImp)
			if imp == "" || imp == edgeFrom || isStd[rawImp] || isStd[imp] || isStdlibPkg(imp) {
				continue
			}
			if isTestMain && imp == edgeFrom+"_test" && strings.HasSuffix(rawImp, ".test]") {
				continue
			}
			kind := "prod"
			if isSynthetic {
				if isSelfOrExtTest && norm == p.ForTest+"_test" {
					kind = "xtest"
				} else if isSelfOrExtTest || isTestMain {
					if prodPair[edgeFrom+"\x00"+imp] {
						continue
					}
					kind = "test"
				}
			}
			addAdj(edgeFrom, imp)
			addEdge(directEdge{
				From:       edgeFrom,
				To:         imp,
				FromModule: fromMod,
				ToModule:   res.Owners[imp].Path,
				Kind:       kind,
			})
		}
		if opts.IncludeTests && roots[edgeFrom] && !isSynthetic {
			for _, rawImp := range p.TestImports {
				imp := normalizeGoListImport(rawImp)
				if imp == "" || imp == edgeFrom || isStd[rawImp] || isStd[imp] || isStdlibPkg(imp) {
					continue
				}
				addAdj(edgeFrom, imp)
				addEdge(directEdge{
					From:       edgeFrom,
					To:         imp,
					FromModule: fromMod,
					ToModule:   res.Owners[imp].Path,
					Kind:       "test",
				})
			}
			for _, rawImp := range p.XTestImports {
				imp := normalizeGoListImport(rawImp)
				if imp == "" || imp == edgeFrom || isStd[rawImp] || isStd[imp] || isStdlibPkg(imp) {
					continue
				}
				addAdj(edgeFrom, imp)
				addEdge(directEdge{
					From:       edgeFrom,
					To:         imp,
					FromModule: fromMod,
					ToModule:   res.Owners[imp].Path,
					Kind:       "xtest",
				})
			}
		}
	}

	for from, set := range adjSet {
		res.Adjacency[from] = sortedKeys(set)
	}
	res.DirectEdges = make([]directEdge, 0, len(edgeSet))
	for _, e := range edgeSet {
		res.DirectEdges = append(res.DirectEdges, e)
	}
	sortDirectEdges(res.DirectEdges)

	// Build package records for all non-stdlib packages, preferring non-synthetic metadata if both appear.
	pkgEdges := map[string][]directEdge{}
	for _, e := range res.DirectEdges {
		pkgEdges[e.From] = append(pkgEdges[e.From], e)
	}
	pkgIdxByNorm := map[string]int{}
	for _, p := range pkgs {
		norm := normalizeGoListImport(p.ImportPath)
		if isStd[p.ImportPath] || isStd[norm] {
			continue
		}
		isSyn := isSyntheticPkg(p)
		if idx, exists := pkgIdxByNorm[norm]; exists {
			if res.Packages[idx].IsSynthetic && !isSyn {
				res.Packages[idx].IsSynthetic = false
				res.Packages[idx].ForTest = ""
			}
			continue
		}
		o := res.Owners[norm]
		var resolved []resolvedImport
		seenImp := map[string]bool{}
		for _, e := range pkgEdges[norm] {
			if seenImp[e.To] {
				continue
			}
			seenImp[e.To] = true
			toOwner := res.Owners[e.To]
			resolved = append(resolved, resolvedImport{
				ImportPath:     e.To,
				ModulePath:     toOwner.Path,
				ModuleDir:      toOwner.Dir,
				ModuleVersion:  toOwner.Version,
				Main:           toOwner.Main,
				Replaced:       toOwner.Replaced,
				ReplacePath:    toOwner.ReplacePath,
				ReplaceVersion: toOwner.ReplaceVersion,
				ReplaceLocal:   toOwner.ReplaceLocal,
				Standard:       isStd[e.To] || isStdlibPkg(e.To),
				AttributedFrom: toOwner.AttributedFrom,
			})
		}
		sort.Slice(resolved, func(i, j int) bool { return resolved[i].ImportPath < resolved[j].ImportPath })
		pkgIdxByNorm[norm] = len(res.Packages)
		res.Packages = append(res.Packages, ownershipPackageRecord{
			ImportPath:        norm,
			OwnerModule:       o.Path,
			OwnerVersion:      o.Version,
			OwnerDir:          o.Dir,
			AuditedRootModule: auditedRoot.Path,
			IsSynthetic:       isSyn,
			ForTest:           p.ForTest,
			DirectEdges:       pkgEdges[norm],
			ResolvedImports:   resolved,
		})
	}
	sort.Slice(res.Packages, func(i, j int) bool { return res.Packages[i].ImportPath < res.Packages[j].ImportPath })
	sort.Slice(res.Violations, func(i, j int) bool {
		if res.Violations[i].Kind != res.Violations[j].Kind {
			return res.Violations[i].Kind < res.Violations[j].Kind
		}
		if res.Violations[i].Package != res.Violations[j].Package {
			return res.Violations[i].Package < res.Violations[j].Package
		}
		return res.Violations[i].Detail < res.Violations[j].Detail
	})
	return res
}

func sortDirectEdges(edges []directEdge) {
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		if edges[i].To != edges[j].To {
			return edges[i].To < edges[j].To
		}
		return edges[i].Kind < edges[j].Kind
	})
}

func queryGoEnvField(modDir string, env []string, key string) (string, error) {
	cmd := exec.Command("go", "env", key)
	cmd.Dir = modDir
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", errors.New(msg)
	}
	return strings.TrimSpace(stdout.String()), nil
}

// scanModuleOwnership runs real `go list -mod=readonly` commands (never `-e`) in
// opts.ModDir and resolves full module ownership, direct edges, and violations.
func scanModuleOwnership(opts ownershipScanOptions) (*ownershipScanResult, error) {
	expectedGoMod := filepath.Join(filepath.Clean(opts.ModDir), "go.mod")
	if fi, err := os.Stat(expectedGoMod); err != nil || fi.IsDir() {
		return nil, fmt.Errorf("missing go.mod in %s", filepath.ToSlash(opts.ModuleDir))
	}
	goWork := opts.GoWork
	if goWork == "" {
		goWork = "off"
	}
	env := goEnvWithTarget(goWork, opts.GoProxy, opts.Target)

	gomod, err := queryGoEnvField(opts.ModDir, env, "GOMOD")
	if err != nil {
		return nil, fmt.Errorf("go env GOMOD: %w", err)
	}
	goModCache, err := queryGoEnvField(opts.ModDir, env, "GOMODCACHE")
	if err != nil {
		return nil, fmt.Errorf("go env GOMODCACHE: %w", err)
	}

	if goWork == "off" && filepath.Clean(gomod) != expectedGoMod {
		res := &ownershipScanResult{
			GoModPath: sanitizeOwnerDir(gomod, opts.ReposDir, opts.ModDir, goModCache),
			Target:    opts.Target,
			Violations: []ownershipViolation{{
				Kind:   "gomod_mismatch",
				Detail: "go env GOMOD does not match intended module directory go.mod",
			}},
		}
		return res, errors.New(res.Violations[0].Detail)
	}

	// Query audited main module metadata.
	modCmd := exec.Command("go", "list", "-mod=readonly", "-m", "-json")
	modCmd.Dir = opts.ModDir
	modCmd.Env = env
	var modOut, modErr bytes.Buffer
	modCmd.Stdout = &modOut
	modCmd.Stderr = &modErr
	if err := modCmd.Run(); err != nil {
		msg := strings.TrimSpace(modErr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("go list -m: %s", msg)
	}
	var firstMod goListModuleMeta
	decMod := json.NewDecoder(&modOut)
	if err := decMod.Decode(&firstMod); err != nil {
		return nil, fmt.Errorf("decode go list -m json: %w", err)
	}
	if firstMod.Path == "" {
		return nil, errors.New("go list -m returned empty main module path")
	}
	auditedRoot := convertModuleMeta(&firstMod, opts.ReposDir, opts.ModDir, goModCache)

	// Expand target pattern.
	rootArgs := []string{"list", "-mod=readonly"}
	if len(opts.Target.Tags) > 0 {
		rootArgs = append(rootArgs, "-tags", strings.Join(opts.Target.Tags, ","))
	}
	rootArgs = append(rootArgs, "-f", "{{.ImportPath}}", opts.Pattern)
	rootCmd := exec.Command("go", rootArgs...)
	rootCmd.Dir = opts.ModDir
	rootCmd.Env = env
	var rootOut, rootErr bytes.Buffer
	rootCmd.Stdout = &rootOut
	rootCmd.Stderr = &rootErr
	if err := rootCmd.Run(); err != nil {
		msg := strings.TrimSpace(rootErr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	roots := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(rootOut.String()), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			roots[line] = true
		}
	}
	if len(roots) == 0 {
		res := resolveOwnershipFromGoList(nil, roots, auditedRoot, opts, goModCache)
		res.GoModPath = sanitizeOwnerDir(gomod, opts.ReposDir, opts.ModDir, goModCache)
		if opts.Required {
			return res, fmt.Errorf("required pattern %q expanded to zero packages", opts.Pattern)
		}
		return res, nil
	}

	// List transitive dependency metadata (never `-e`).
	args := []string{"list", "-mod=readonly", "-deps"}
	if opts.IncludeTests {
		args = append(args, "-test")
	}
	if len(opts.Target.Tags) > 0 {
		args = append(args, "-tags", strings.Join(opts.Target.Tags, ","))
	}
	args = append(args, "-json", opts.Pattern)
	cmd := exec.Command("go", args...)
	cmd.Dir = opts.ModDir
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}

	var pkgs []goListPkgMeta
	dec := json.NewDecoder(&stdout)
	for {
		var p goListPkgMeta
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list json: %w", err)
		}
		pkgs = append(pkgs, p)
	}

	res := resolveOwnershipFromGoList(pkgs, roots, auditedRoot, opts, goModCache)
	res.GoModPath = sanitizeOwnerDir(gomod, opts.ReposDir, opts.ModDir, goModCache)
	if len(res.Violations) > 0 {
		return res, fmt.Errorf("ownership verification failed with %d violation(s): %s", len(res.Violations), res.Violations[0].Detail)
	}
	return res, nil
}

// inventoryBuildTargets scans each supported build target with separate production
// and test evidence.
func inventoryBuildTargets(baseOpts ownershipScanOptions, targets []buildTargetSpec) []buildTargetInventory {
	out := make([]buildTargetInventory, 0, len(targets))
	for _, tgt := range targets {
		inv := buildTargetInventory{
			Key:    tgt.canonicalKey(),
			Target: tgt,
		}
		prodOpts := baseOpts
		prodOpts.Target = tgt
		prodOpts.IncludeTests = false
		prodRes, prodErr := scanModuleOwnership(prodOpts)
		inv.Prod = prodRes
		if prodErr != nil {
			inv.Errors = append(inv.Errors, "prod: "+prodErr.Error())
		}

		testOpts := baseOpts
		testOpts.Target = tgt
		testOpts.IncludeTests = true
		testRes, testErr := scanModuleOwnership(testOpts)
		inv.Test = testRes
		if testErr != nil {
			inv.Errors = append(inv.Errors, "test: "+testErr.Error())
		}
		sort.Strings(inv.Errors)
		out = append(out, inv)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
