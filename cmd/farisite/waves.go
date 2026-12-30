package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"go/version"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	wavePlanSchema      = "catena.release-waves/1"
	workspaceModPrefix  = "github.com/WillBeebe/"
	defaultWorkspaceGo  = "1.26.0"
	defaultSkipArchived = "origin-comlink"
)

var rePseudoVersion = regexp.MustCompile(`^v\d+\.\d+\.\d+-(?:0\.|[^+]+\.)?\d{14}-[0-9a-f]{12}(?:\+incompatible)?$`)

type waveDep struct {
	Module       string `json:"module"`
	Version      string `json:"version"`
	Indirect     bool   `json:"indirect,omitempty"`
	ProviderRel  string `json:"provider_rel,omitempty"`
	ProviderTag  string `json:"provider_tag,omitempty"`
	ExpectedTag  string `json:"expected_tag,omitempty"`
	TagExists    bool   `json:"tag_exists"`
	IsPseudo     bool   `json:"is_pseudo,omitempty"`
	BehindLatest bool   `json:"behind_latest,omitempty"`
}

type waveModule struct {
	Wave         int          `json:"wave"`
	IsHub        bool         `json:"is_hub,omitempty"`
	Repo         string       `json:"repo"`
	ModuleDir    string       `json:"module_dir,omitempty"`
	RelDir       string       `json:"rel_dir"`
	GoModPath    string       `json:"go_mod_path"`
	Module       string       `json:"module"`
	GoVersion    string       `json:"go_version,omitempty"`
	ReleaseTag   string       `json:"release_tag,omitempty"`
	TagPrefix    string       `json:"tag_prefix,omitempty"`
	HeadSHA      string       `json:"head_sha,omitempty"`
	ObjectFormat string       `json:"object_format,omitempty"`
	CommitsAhead int          `json:"commits_ahead,omitempty"`
	DirtyCount   int          `json:"dirty_count,omitempty"`
	Status       string       `json:"status"`
	DirectDeps   []waveDep    `json:"direct_deps,omitempty"`
	IndirectDeps []waveDep    `json:"indirect_deps,omitempty"`
	Replaces     []modReplace `json:"replaces,omitempty"`
	absDir       string
}

type waveGroup struct {
	Wave    int      `json:"wave"`
	IsHub   bool     `json:"is_hub,omitempty"`
	Modules []string `json:"modules"`
}

type wavePlan struct {
	SchemaVersion string       `json:"schema_version"`
	ReposDir      string       `json:"repos_dir"`
	MissingRepos  []string     `json:"missing_repos,omitempty"`
	Cycles        [][]string   `json:"cycles,omitempty"`
	Waves         []waveGroup  `json:"waves"`
	Modules       []waveModule `json:"modules"`
	Issues        []string     `json:"issues,omitempty"`
}

func runWaves(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite waves", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		reposFlag       string
		specFlag        string
		repoFlag        string
		formatFlag      string
		outJSONFlag     string
		allowReplace    string
		includeExamples bool
		includeSite     bool
		checkOnly       bool
		strictPins      bool
	)
	fs.StringVar(&reposFlag, "repos", "", "parent directory containing sibling checkouts")
	fs.StringVar(&specFlag, "spec", "", "path to candidate spec JSON (default: qualification/candidate-spec.json)")
	fs.StringVar(&repoFlag, "repo", "", "path to Catena repository root")
	fs.StringVar(&formatFlag, "format", "text", "output format: text, json, or tsv")
	fs.StringVar(&outJSONFlag, "out-json", "", "also write canonical JSON wave plan atomically to this path")
	fs.StringVar(&allowReplace, "allow-replace", "", "comma-separated go.mod paths permitted to keep replace directives")
	fs.BoolVar(&includeExamples, "include-examples", false, "include examples/, experiments/, tools/, and claude/ modules")
	fs.BoolVar(&includeSite, "include-site", false, "include site/ and sites/ modules (e.g. mater/site, catena-docs/sites/*)")
	fs.BoolVar(&checkOnly, "check", false, "fail on missing repos, dependency cycles, or disallowed replace directives")
	fs.BoolVar(&strictPins, "strict-pins", false, "with -check, also fail on pseudo-versions, missing local tags, or stale/untagged provider pins")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", fs.Args())
	}
	switch formatFlag {
	case "text", "json", "tsv":
	default:
		return fmt.Errorf("unsupported -format %q (want text, json, or tsv)", formatFlag)
	}
	if strictPins && !checkOnly {
		checkOnly = true
	}

	repoRoot, err := resolveOptionalRepoRoot(repoFlag, reposFlag == "" || specFlag == "")
	if err != nil {
		return err
	}
	if outJSONFlag != "" {
		if err := guardProtectedOutput(outJSONFlag, repoRoot); err != nil {
			return err
		}
	}
	spec, err := loadCandidateSpec(specFlag, repoRoot)
	if err != nil {
		return err
	}
	reposDir, err := resolveReposDir(reposFlag, repoRoot)
	if err != nil {
		return err
	}

	allowedRep := parseCSVSet(allowReplace)
	plan, err := buildWavePlan(reposDir, spec.Repos, spec.ExcludeModules, includeExamples, includeSite, allowedRep, strictPins)
	if err != nil {
		return err
	}

	encodedJSON, err := encodeCanonicalIndented(plan)
	if err != nil {
		return err
	}
	if outJSONFlag != "" {
		if err := writeFileAtomic(outJSONFlag, encodedJSON, 0o644); err != nil {
			return err
		}
	}

	switch formatFlag {
	case "json":
		if _, err := stdout.Write(encodedJSON); err != nil {
			return err
		}
	case "tsv":
		for _, m := range plan.Modules {
			hub := "0"
			if m.IsHub {
				hub = "1"
			}
			// Use "-" placeholders so POSIX/bash IFS=$'\t' read never collapses
			// consecutive tab delimiters on empty tag_prefix or release_tag.
			prefix := m.TagPrefix
			if prefix == "" {
				prefix = "-"
			}
			tag := m.ReleaseTag
			if tag == "" {
				tag = "-"
			}
			if _, err := fmt.Fprintf(stdout, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%s\n",
				m.Wave, hub, m.Repo, m.RelDir, m.absDir, m.Module, prefix, m.CommitsAhead, m.DirtyCount, tag); err != nil {
				return err
			}
		}
	default:
		var buf bytes.Buffer
		for _, wg := range plan.Waves {
			label := fmt.Sprintf("Wave %d", wg.Wave)
			if wg.IsHub {
				label += " (hub ledger)"
			}
			fmt.Fprintf(&buf, "%s: %s\n", label, strings.Join(wg.Modules, ", "))
		}
		fmt.Fprintln(&buf)
		for _, m := range plan.Modules {
			tag := m.ReleaseTag
			if tag == "" {
				tag = "untagged"
			}
			var deps []string
			for _, d := range m.DirectDeps {
				deps = append(deps, d.ProviderRel+"@"+d.Version)
			}
			depStr := "-"
			if len(deps) > 0 {
				depStr = strings.Join(deps, ", ")
			}
			fmt.Fprintf(&buf, "  [W%d] %-40s %-16s ahead=%-2d dirty=%-2d %-13s deps: %s\n",
				m.Wave, m.RelDir, tag, m.CommitsAhead, m.DirtyCount, m.Status, depStr)
		}
		if len(plan.Issues) > 0 {
			fmt.Fprintf(&buf, "\nIssues (%d):\n", len(plan.Issues))
			for _, iss := range plan.Issues {
				fmt.Fprintf(&buf, "  - %s\n", iss)
			}
		}
		if _, err := stdout.Write(buf.Bytes()); err != nil {
			return err
		}
	}

	if checkOnly && len(plan.Issues) > 0 {
		return fmt.Errorf("wave check failed with %d issue(s):\n  %s", len(plan.Issues), strings.Join(plan.Issues, "\n  "))
	}
	return nil
}

func resolveOptionalRepoRoot(repoFlag string, tryAuto bool) (string, error) {
	if repoFlag != "" {
		return resolveRepoRoot(repoFlag)
	}
	if !tryAuto {
		return "", nil
	}
	r, err := resolveRepoRoot("")
	if err != nil {
		return "", nil
	}
	return r, nil
}

func resolveReposDir(reposFlag, repoRoot string) (string, error) {
	if reposFlag != "" {
		abs, err := filepath.Abs(reposFlag)
		if err != nil {
			return "", err
		}
		info, err := os.Stat(abs)
		if err != nil || !info.IsDir() {
			return "", fmt.Errorf("repos directory does not exist: %s", abs)
		}
		return abs, nil
	}
	if repoRoot == "" {
		return "", errors.New("pass -repos <dir> or run inside the Catena repository")
	}
	return filepath.Dir(repoRoot), nil
}

func parseCSVSet(raw string) map[string]bool {
	out := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out[filepath.ToSlash(p)] = true
		}
	}
	return out
}

func parseCSVList(raw string) []string {
	var out []string
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}

func isExcludedWaveModule(moduleDir string, includeExamples, includeSite bool) bool {
	if moduleDir == "" {
		return false
	}
	for _, seg := range strings.Split(filepath.ToSlash(moduleDir), "/") {
		switch seg {
		case "examples", "experiments", "tools", "claude":
			if !includeExamples {
				return true
			}
		case "site", "sites":
			if !includeSite {
				return true
			}
		}
	}
	return false
}

func isPseudoVersion(v string) bool {
	return rePseudoVersion.MatchString(strings.TrimSpace(v))
}

func expectedModuleTag(moduleDir, ver string) string {
	ver = strings.TrimSpace(ver)
	if moduleDir == "" || ver == "" {
		return ver
	}
	return filepath.ToSlash(moduleDir) + "/" + ver
}

func gitTagExists(repoDir, tag string) bool {
	if repoDir == "" || tag == "" {
		return false
	}
	return gitTrim(repoDir, "rev-parse", "--verify", "--end-of-options", "refs/tags/"+tag+"^{commit}") != ""
}

func gitTreeHasPath(repoDir, ref, relPath string) bool {
	if repoDir == "" || ref == "" || relPath == "" {
		return false
	}
	return gitTrim(repoDir, "ls-tree", "--name-only", ref, "--", relPath) != ""
}

func gitCommitsAhead(repoDir, tag, modDir string, nestedModDirs []string) int {
	if repoDir == "" || tag == "" {
		return 0
	}
	args := []string{"rev-list", "--count", tag + "..HEAD", "--"}
	slashMod := filepath.ToSlash(modDir)
	prefix := ""
	if slashMod != "" {
		args = append(args, slashMod)
		prefix = slashMod + "/"
	} else {
		args = append(args, ".")
	}
	for _, sub := range nestedModDirs {
		s := filepath.ToSlash(sub)
		if s == "" || s == slashMod {
			continue
		}
		if prefix == "" || strings.HasPrefix(s, prefix) {
			// If s existed at tag without its own go.mod, those files were owned
			// by this parent module at tag; splitting s into a nested module
			// removes them from the parent archive and must count as a change.
			if gitTreeHasPath(repoDir, tag, s) && !gitTreeHasPath(repoDir, tag, s+"/go.mod") {
				continue
			}
			args = append(args, ":(exclude)"+s)
		}
	}
	raw := gitTrim(repoDir, args...)
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return n
}

func scanWorkspaceModules(reposDir string, repoNames, excludeModules []string, includeExamples, includeSite bool) ([]waveModule, []moduleRecord, []string, map[string]repoRecord, error) {
	excluded := make(map[string]bool, len(excludeModules))
	for _, ex := range excludeModules {
		excluded[filepath.ToSlash(strings.TrimSpace(ex))] = true
	}
	names := append([]string(nil), repoNames...)
	sort.Strings(names)
	names = slices.Compact(names)

	var (
		mods       []waveModule
		rawMods    []moduleRecord
		missing    []string
		repoStates = map[string]repoRecord{}
	)
	for _, name := range names {
		if name == "" || name == defaultSkipArchived {
			continue
		}
		repoDir := filepath.Join(reposDir, name)
		info, err := os.Stat(repoDir)
		if err != nil || !info.IsDir() {
			missing = append(missing, name)
			continue
		}
		rec := inspectRepo(name, repoDir)
		repoStates[name] = rec
		found, err := scanRepoModules(name, repoDir, rec, excluded)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("scan %s: %w", name, err)
		}
		var allNestedDirs []string
		for _, mr := range found {
			relInRepo := strings.TrimPrefix(mr.GoModPath, name+"/")
			if relInRepo != "go.mod" {
				allNestedDirs = append(allNestedDirs, strings.TrimSuffix(relInRepo, "/go.mod"))
			}
		}
		sort.Strings(allNestedDirs)
		for _, mr := range found {
			relInRepo := strings.TrimPrefix(mr.GoModPath, name+"/")
			modDir := ""
			if relInRepo != "go.mod" {
				modDir = strings.TrimSuffix(relInRepo, "/go.mod")
			}
			if isExcludedWaveModule(modDir, includeExamples, includeSite) {
				continue
			}
			relDir := name
			tagPrefix := ""
			absDir := repoDir
			if modDir != "" {
				relDir = name + "/" + modDir
				tagPrefix = modDir + "/"
				absDir = filepath.Join(repoDir, filepath.FromSlash(modDir))
			}
			relTag := selectModuleReleaseTag(rec, mr.Module, modDir)
			ahead := 0
			if relTag != "" {
				ahead = gitCommitsAhead(repoDir, relTag, modDir, allNestedDirs)
			}
			status := "CLEAN"
			switch {
			case rec.DirtyCount > 0:
				status = "DIRTY"
			case relTag == "":
				status = "UNTAGGED"
			case ahead > 0:
				status = "NEEDS_RELEASE"
			}
			wm := waveModule{
				IsHub:        name == "catena" && modDir == "",
				Repo:         name,
				ModuleDir:    modDir,
				RelDir:       relDir,
				GoModPath:    mr.GoModPath,
				Module:       mr.Module,
				GoVersion:    mr.GoVersion,
				ReleaseTag:   relTag,
				TagPrefix:    tagPrefix,
				HeadSHA:      rec.HeadSHA,
				ObjectFormat: rec.ObjectFormat,
				CommitsAhead: ahead,
				DirtyCount:   rec.DirtyCount,
				Status:       status,
				Replaces:     mr.Replaces,
				absDir:       absDir,
			}
			mods = append(mods, wm)
			rawMods = append(rawMods, mr)
		}
	}
	return mods, rawMods, missing, repoStates, nil
}

func buildWavePlan(reposDir string, repoNames, excludeModules []string, includeExamples, includeSite bool, allowReplace map[string]bool, strictPins bool) (*wavePlan, error) {
	mods, rawMods, missing, _, err := scanWorkspaceModules(reposDir, repoNames, excludeModules, includeExamples, includeSite)
	if err != nil {
		return nil, err
	}
	byModPath := make(map[string]int, len(mods))
	for i, m := range mods {
		if prev, dup := byModPath[m.Module]; dup {
			return nil, fmt.Errorf("duplicate module path %s in %s and %s", m.Module, mods[prev].GoModPath, m.GoModPath)
		}
		byModPath[m.Module] = i
	}

	var issues []string
	for _, r := range missing {
		issues = append(issues, fmt.Sprintf("missing repository checkout: %s", r))
	}

	tagCache := map[string]bool{}
	hasTag := func(repo, tag string) bool {
		key := repo + "\x00" + tag
		if ok, seen := tagCache[key]; seen {
			return ok
		}
		ok := gitTagExists(filepath.Join(reposDir, repo), tag)
		tagCache[key] = ok
		return ok
	}

	nodes := make([]string, 0, len(mods))
	adj := make(map[string][]string, len(mods)) // consumer -> direct providers
	rev := make(map[string][]string, len(mods)) // provider -> direct consumers
	indeg := make(map[string]int, len(mods))
	for i := range mods {
		m := &mods[i]
		mr := rawMods[i]
		nodes = append(nodes, m.Module)
		indeg[m.Module] = 0

		for _, rep := range m.Replaces {
			if !allowReplace[m.GoModPath] {
				issues = append(issues, fmt.Sprintf("%s: disallowed replace directive (%s => %s)", m.GoModPath, rep.Old, rep.New))
			}
		}

		seenDirect := map[string]bool{}
		for _, req := range mr.Requires {
			if !strings.HasPrefix(req.Module, workspaceModPrefix) {
				continue
			}
			pIdx, ok := byModPath[req.Module]
			if !ok {
				continue
			}
			prov := mods[pIdx]
			expTag := expectedModuleTag(prov.ModuleDir, req.Version)
			pseudo := isPseudoVersion(req.Version)
			tExists := !pseudo && hasTag(prov.Repo, expTag)
			behind := false
			if !pseudo && prov.ReleaseTag != "" {
				provVer := strings.TrimPrefix(prov.ReleaseTag, prov.TagPrefix)
				if provVer != "" && compareSemver(req.Version, provVer) < 0 {
					behind = true
				}
			}
			wd := waveDep{
				Module:       req.Module,
				Version:      req.Version,
				Indirect:     req.Indirect,
				ProviderRel:  prov.RelDir,
				ProviderTag:  prov.ReleaseTag,
				ExpectedTag:  expTag,
				TagExists:    tExists,
				IsPseudo:     pseudo,
				BehindLatest: behind,
			}
			if req.Indirect {
				m.IndirectDeps = append(m.IndirectDeps, wd)
			} else {
				m.DirectDeps = append(m.DirectDeps, wd)
				if !seenDirect[req.Module] && req.Module != m.Module {
					seenDirect[req.Module] = true
					adj[m.Module] = append(adj[m.Module], req.Module)
					rev[req.Module] = append(rev[req.Module], m.Module)
					indeg[m.Module]++
				} else if req.Module == m.Module {
					adj[m.Module] = append(adj[m.Module], req.Module)
				}
			}
			if strictPins {
				if pseudo {
					issues = append(issues, fmt.Sprintf("%s: pins %s at pseudo-version %s", m.GoModPath, prov.RelDir, req.Version))
				} else if !tExists {
					issues = append(issues, fmt.Sprintf("%s: pins %s at %s, but tag %s is missing in %s", m.GoModPath, prov.RelDir, req.Version, expTag, prov.Repo))
				} else if behind {
					issues = append(issues, fmt.Sprintf("%s: pins %s at %s (behind %s)", m.GoModPath, prov.RelDir, req.Version, prov.ReleaseTag))
				}
				if prov.CommitsAhead > 0 {
					issues = append(issues, fmt.Sprintf("%s: depends on %s which is %d commit(s) ahead of %s", m.GoModPath, prov.RelDir, prov.CommitsAhead, prov.ReleaseTag))
				}
				if prov.DirtyCount > 0 {
					issues = append(issues, fmt.Sprintf("%s: depends on %s which has %d uncommitted change(s)", m.GoModPath, prov.RelDir, prov.DirtyCount))
				}
			}
		}
		sort.Strings(adj[m.Module])
	}
	sort.Strings(nodes)
	for k := range rev {
		sort.Strings(rev[k])
	}

	var cycles [][]string
	for _, scc := range tarjanSCC(nodes, adj) {
		if len(scc) > 1 {
			cycles = append(cycles, scc)
			issues = append(issues, fmt.Sprintf("dependency cycle: %s", strings.Join(scc, " <-> ")))
		} else if len(scc) == 1 && slices.Contains(adj[scc[0]], scc[0]) {
			cycles = append(cycles, scc)
			issues = append(issues, fmt.Sprintf("self-dependency cycle: %s", scc[0]))
		}
	}
	sort.Slice(cycles, func(i, j int) bool { return strings.Join(cycles[i], ",") < strings.Join(cycles[j], ",") })

	var hubIndices []int
	rem := 0
	for i, m := range mods {
		if m.IsHub && len(m.DirectDeps) == 0 {
			hubIndices = append(hubIndices, i)
			delete(indeg, m.Module)
			continue
		}
		rem++
	}

	var groups []waveGroup
	waveNum := 0
	for rem > 0 {
		var cur []string
		for mp, d := range indeg {
			if d == 0 {
				cur = append(cur, mp)
			}
		}
		if len(cur) == 0 {
			// Cycle broke Kahn progress; assign remaining modules to -1.
			for mp := range indeg {
				mods[byModPath[mp]].Wave = -1
			}
			break
		}
		sort.Slice(cur, func(i, j int) bool {
			return mods[byModPath[cur[i]]].RelDir < mods[byModPath[cur[j]]].RelDir
		})
		relNames := make([]string, 0, len(cur))
		for _, mp := range cur {
			idx := byModPath[mp]
			mods[idx].Wave = waveNum
			relNames = append(relNames, mods[idx].RelDir)
			delete(indeg, mp)
			rem--
		}
		groups = append(groups, waveGroup{Wave: waveNum, Modules: relNames})
		for _, mp := range cur {
			for _, consumer := range rev[mp] {
				if _, alive := indeg[consumer]; alive {
					indeg[consumer]--
				}
			}
		}
		waveNum++
	}

	if len(hubIndices) > 0 {
		var hubNames []string
		for _, idx := range hubIndices {
			mods[idx].Wave = waveNum
			hubNames = append(hubNames, mods[idx].RelDir)
		}
		sort.Strings(hubNames)
		groups = append(groups, waveGroup{Wave: waveNum, IsHub: true, Modules: hubNames})
	}

	sort.Slice(mods, func(i, j int) bool {
		if mods[i].Wave != mods[j].Wave {
			return mods[i].Wave < mods[j].Wave
		}
		return mods[i].RelDir < mods[j].RelDir
	})
	sort.Strings(issues)
	issues = slices.Compact(issues)

	return &wavePlan{
		SchemaVersion: wavePlanSchema,
		ReposDir:      reposDir,
		MissingRepos:  missing,
		Cycles:        cycles,
		Waves:         groups,
		Modules:       mods,
		Issues:        issues,
	}, nil
}

func compareSemver(a, b string) int {
	pa := parseCoreSemver(a)
	pb := parseCoreSemver(b)
	for i := range 3 {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parseCoreSemver(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		out[i], _ = strconv.Atoi(parts[i])
	}
	return out
}

func maxGoVersion(versions []string) string {
	best := ""
	for _, v := range versions {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		gv := "go" + v
		if !version.IsValid(gv) {
			continue
		}
		if best == "" || version.Compare(gv, "go"+best) > 0 {
			best = v
		}
	}
	if best == "" {
		return defaultWorkspaceGo
	}
	return best
}

func moduleDirWithinRepos(reposDir, absDir string) error {
	realRepos, err := filepath.EvalSymlinks(reposDir)
	if err != nil {
		return fmt.Errorf("resolve repos root %s: %w", reposDir, err)
	}
	realDir, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		return fmt.Errorf("resolve module dir %s: %w", absDir, err)
	}
	rel, err := filepath.Rel(realRepos, realDir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("module directory %s escapes repos root %s", absDir, reposDir)
	}
	return nil
}

func hasPathTraversal(pattern string) bool {
	if strings.TrimSpace(pattern) == "" || strings.HasPrefix(pattern, "/") {
		return true
	}
	cleaned := path.Clean(filepath.ToSlash(pattern))
	return cleaned == ".." || strings.HasPrefix(cleaned, "../")
}
