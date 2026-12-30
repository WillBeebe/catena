package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const consumerProbeSchema = "catena.consumer-probes/1"

type consumerProbeSpec struct {
	SchemaVersion  string               `json:"schema_version"`
	Repos          []string             `json:"repos,omitempty"`
	ExcludeModules []string             `json:"exclude_modules,omitempty"`
	Suites         []consumerProbeSuite `json:"suites"`
}

type consumerProbeSuite struct {
	ID        string   `json:"id"`
	Repo      string   `json:"repo"`
	ModuleDir string   `json:"module_dir,omitempty"`
	Pattern   string   `json:"pattern"`
	BuildTags string   `json:"build_tags,omitempty"`
	Run       string   `json:"run,omitempty"`
	ExtraUse  []string `json:"extra_use,omitempty"`
	Note      string   `json:"note,omitempty"`
}

type probeUseModule struct {
	Repo       string `json:"repo"`
	RelDir     string `json:"rel_dir"`
	AbsDir     string `json:"abs_dir"`
	Module     string `json:"module"`
	GoVersion  string `json:"go_version,omitempty"`
	ReleaseTag string `json:"release_tag,omitempty"`
	HeadSHA    string `json:"head_sha,omitempty"`
	DirtyCount int    `json:"dirty_count,omitempty"`
}

type probeResolvedSuite struct {
	ID         string   `json:"id"`
	Repo       string   `json:"repo"`
	ModuleDir  string   `json:"module_dir,omitempty"`
	RelDir     string   `json:"rel_dir"`
	AbsDir     string   `json:"abs_dir"`
	ModulePath string   `json:"module_path"`
	Pattern    string   `json:"pattern"`
	BuildTags  string   `json:"build_tags,omitempty"`
	Run        string   `json:"run,omitempty"`
	ExtraUse   []string `json:"extra_use,omitempty"`
}

type probePlan struct {
	SchemaVersion     string               `json:"schema_version"`
	ReposDir          string               `json:"repos_dir"`
	Providers         []string             `json:"providers"`
	IncludeTransitive bool                 `json:"include_transitive"`
	GoVersion         string               `json:"go_version"`
	Banner            string               `json:"banner"`
	UseModules        []probeUseModule     `json:"use_modules"`
	SkippedClean      []string             `json:"skipped_clean,omitempty"`
	Suites            []probeResolvedSuite `json:"suites"`
}

func runProbe(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite probe", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		reposFlag         string
		specFlag          string
		repoFlag          string
		providersFlag     string
		suitesFlag        string
		outWorkFlag       string
		outJSONFlag       string
		formatFlag        string
		includeTransitive string
		includeClean      bool
	)
	fs.StringVar(&reposFlag, "repos", "", "parent directory containing sibling checkouts")
	fs.StringVar(&specFlag, "spec", "", "path to consumer-probes.json (default: qualification/consumer-probes.json)")
	fs.StringVar(&repoFlag, "repo", "", "path to Catena repository root")
	fs.StringVar(&providersFlag, "providers", "all", "comma-separated provider repos/modules, or 'all'")
	fs.StringVar(&suitesFlag, "suites", "", "optional comma-separated suite IDs to run")
	fs.StringVar(&outWorkFlag, "out-work", "", "write use-only probe.work atomically to this path")
	fs.StringVar(&outJSONFlag, "out-json", "", "also write canonical JSON probe plan atomically to this path")
	fs.StringVar(&formatFlag, "format", "text", "output format: text, json, or tsv")
	fs.StringVar(&includeTransitive, "include-transitive", "auto", "include transitive sibling dependencies in use block: auto, true, or false")
	fs.BoolVar(&includeClean, "include-clean", false, "also include clean sibling modules already pinned at HEAD in probe.work")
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

	repoRoot, err := resolveOptionalRepoRoot(repoFlag, reposFlag == "" || specFlag == "")
	if err != nil {
		return err
	}
	for _, outPath := range []string{outWorkFlag, outJSONFlag} {
		if outPath != "" {
			if err := guardProtectedOutput(outPath, repoRoot); err != nil {
				return err
			}
		}
	}
	specPath := specFlag
	if specPath == "" && repoRoot != "" {
		specPath = filepath.Join(repoRoot, "qualification", "consumer-probes.json")
	}
	if specPath == "" {
		return errors.New("pass -spec <path> or run inside the Catena repository")
	}
	spec, err := loadConsumerProbeSpec(specPath)
	if err != nil {
		return err
	}
	reposDir, err := resolveReposDir(reposFlag, repoRoot)
	if err != nil {
		return err
	}

	repoList := spec.Repos
	excludeList := append([]string(nil), spec.ExcludeModules...)
	if len(repoList) == 0 {
		candSpec, cerr := loadCandidateSpec("", repoRoot)
		if cerr != nil {
			return fmt.Errorf("consumer-probes spec omits repos and candidate-spec.json unavailable: %w", cerr)
		}
		repoList = candSpec.Repos
		excludeList = append(excludeList, candSpec.ExcludeModules...)
	}

	provList := parseCSVList(providersFlag)
	if len(provList) == 0 {
		provList = []string{"all"}
	}
	isAll := slices.Contains(provList, "all")
	var trans bool
	switch includeTransitive {
	case "auto":
		trans = isAll
	case "true", "1":
		trans = true
	case "false", "0":
		trans = false
	default:
		return fmt.Errorf("unsupported -include-transitive %q (want auto, true, or false)", includeTransitive)
	}

	plan, workBytes, err := buildProbePlan(reposDir, repoList, excludeList, spec, provList, isAll, trans, includeClean, parseCSVList(suitesFlag), outWorkFlag)
	if err != nil {
		return err
	}

	if outWorkFlag != "" {
		if err := writeFileAtomic(outWorkFlag, workBytes, 0o644); err != nil {
			return err
		}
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
		for _, s := range plan.Suites {
			// Use "-" placeholders so POSIX/bash IFS=$'\t' read never collapses
			// consecutive tab delimiters on empty build_tags or run.
			tags := s.BuildTags
			if tags == "" {
				tags = "-"
			}
			runPat := s.Run
			if runPat == "" {
				runPat = "-"
			}
			if _, err := fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", s.ID, s.RelDir, s.AbsDir, s.Pattern, s.ModulePath, tags, runPat); err != nil {
				return err
			}
		}
	default:
		var buf bytes.Buffer
		fmt.Fprintln(&buf, plan.Banner)
		fmt.Fprintf(&buf, "go %s\n", plan.GoVersion)
		fmt.Fprintf(&buf, "use modules (%d):\n", len(plan.UseModules))
		for _, u := range plan.UseModules {
			fmt.Fprintf(&buf, "  - %s (%s)\n", u.RelDir, u.Module)
		}
		fmt.Fprintf(&buf, "suites (%d):\n", len(plan.Suites))
		for _, s := range plan.Suites {
			fmt.Fprintf(&buf, "  - %s: %s %s\n", s.ID, s.RelDir, s.Pattern)
		}
		if _, err := stdout.Write(buf.Bytes()); err != nil {
			return err
		}
	}
	return nil
}

func loadConsumerProbeSpec(path string) (*consumerProbeSpec, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read probe spec %s: %w", path, err)
	}
	var spec consumerProbeSpec
	if err := decodeStrictJSON(raw, &spec); err != nil {
		return nil, fmt.Errorf("decode probe spec %s: %w", path, err)
	}
	if spec.SchemaVersion != consumerProbeSchema {
		return nil, fmt.Errorf("unsupported probe spec schema_version %q (want %q)", spec.SchemaVersion, consumerProbeSchema)
	}
	if len(spec.Suites) == 0 {
		return nil, errors.New("probe spec defines zero suites")
	}
	seen := map[string]bool{}
	for _, s := range spec.Suites {
		id := strings.TrimSpace(s.ID)
		if id == "" {
			return nil, errors.New("probe suite missing id")
		}
		if seen[id] {
			return nil, fmt.Errorf("duplicate probe suite id %q", id)
		}
		seen[id] = true
		if strings.TrimSpace(s.Repo) == "" {
			return nil, fmt.Errorf("probe suite %s missing repo", id)
		}
		if s.ModuleDir != "" && hasPathTraversal(s.ModuleDir) {
			return nil, fmt.Errorf("probe suite %s has unsafe module_dir %q", id, s.ModuleDir)
		}
		if hasPathTraversal(s.Pattern) {
			return nil, fmt.Errorf("probe suite %s has unsafe pattern %q", id, s.Pattern)
		}
		if s.BuildTags != "" && (strings.HasPrefix(s.BuildTags, "-") || strings.ContainsAny(s.BuildTags, " \t\r\n")) {
			return nil, fmt.Errorf("probe suite %s has unsafe build_tags %q", id, s.BuildTags)
		}
		if s.Run != "" && (strings.HasPrefix(s.Run, "-") || strings.ContainsAny(s.Run, "\t\r\n")) {
			return nil, fmt.Errorf("probe suite %s has unsafe run pattern %q", id, s.Run)
		}
		for _, eu := range s.ExtraUse {
			if hasPathTraversal(eu) {
				return nil, fmt.Errorf("probe suite %s has unsafe extra_use %q", id, eu)
			}
		}
	}
	return &spec, nil
}

func buildProbePlan(reposDir string, repoNames, excludeModules []string, spec *consumerProbeSpec, provList []string, isAll, includeTransitive, includeClean bool, suiteFilter []string, outWorkPath string) (*probePlan, []byte, error) {
	mods, rawMods, _, _, err := scanWorkspaceModules(reposDir, repoNames, excludeModules, false, false)
	if err != nil {
		return nil, nil, err
	}
	byModPath := make(map[string]int, len(mods))
	byRelDir := make(map[string]int, len(mods))
	byRepo := make(map[string][]int)
	for i, m := range mods {
		byModPath[m.Module] = i
		byRelDir[m.RelDir] = i
		byRepo[m.Repo] = append(byRepo[m.Repo], i)
	}

	// Build direct+indirect workspace dependency adjacency map (modulePath -> provider modulePaths).
	deps := make(map[string][]string, len(mods))
	for i, m := range mods {
		seen := map[string]bool{}
		for _, req := range rawMods[i].Requires {
			if _, ok := byModPath[req.Module]; ok && !seen[req.Module] {
				seen[req.Module] = true
				deps[m.Module] = append(deps[m.Module], req.Module)
			}
		}
		sort.Strings(deps[m.Module])
	}
	transitiveDeps := func(start string) map[string]bool {
		vis := map[string]bool{start: true}
		q := []string{start}
		for len(q) > 0 {
			cur := q[0]
			q = q[1:]
			for _, nxt := range deps[cur] {
				if !vis[nxt] {
					vis[nxt] = true
					q = append(q, nxt)
				}
			}
		}
		return vis
	}

	// Resolve explicit provider selectors when not 'all'.
	explicitProviders := map[string]bool{}
	if !isAll {
		for _, p := range provList {
			matched := false
			if idx, ok := byModPath[p]; ok {
				explicitProviders[mods[idx].Module] = true
				matched = true
			}
			if idx, ok := byRelDir[filepath.ToSlash(p)]; ok {
				explicitProviders[mods[idx].Module] = true
				matched = true
			}
			if idxs, ok := byRepo[p]; ok {
				for _, idx := range idxs {
					explicitProviders[mods[idx].Module] = true
				}
				matched = true
			}
			if !matched {
				return nil, nil, fmt.Errorf("unknown provider %q (no matching module under %s)", p, reposDir)
			}
		}
	}

	suiteFilterSet := map[string]bool{}
	for _, id := range suiteFilter {
		found := false
		for _, s := range spec.Suites {
			if s.ID == id {
				found = true
				break
			}
		}
		if !found {
			return nil, nil, fmt.Errorf("unknown suite id %q", id)
		}
		suiteFilterSet[id] = true
	}

	var resolvedSuites []probeResolvedSuite
	consumerMods := map[string]bool{}
	extraUseMods := map[string]bool{}
	useSet := map[string]bool{}
	for _, s := range spec.Suites {
		if len(suiteFilterSet) > 0 && !suiteFilterSet[s.ID] {
			continue
		}
		relDir := s.Repo
		if s.ModuleDir != "" {
			relDir = s.Repo + "/" + filepath.ToSlash(s.ModuleDir)
		}
		idx, ok := byRelDir[relDir]
		if !ok {
			return nil, nil, fmt.Errorf("probe suite %s references missing module %s under %s", s.ID, relDir, reposDir)
		}
		cm := mods[idx]
		closure := transitiveDeps(cm.Module)
		var extraModPaths []string
		for _, eu := range s.ExtraUse {
			euIdx, ok := byRelDir[filepath.ToSlash(eu)]
			if !ok {
				return nil, nil, fmt.Errorf("probe suite %s references missing extra_use module %s under %s", s.ID, eu, reposDir)
			}
			euMod := mods[euIdx].Module
			extraModPaths = append(extraModPaths, euMod)
			closure[euMod] = true
			for depMod := range transitiveDeps(euMod) {
				closure[depMod] = true
			}
		}
		if !isAll && len(suiteFilterSet) == 0 {
			hit := false
			for pm := range explicitProviders {
				if closure[pm] {
					hit = true
					break
				}
			}
			if !hit {
				continue
			}
		}
		resolvedSuites = append(resolvedSuites, probeResolvedSuite{
			ID:         s.ID,
			Repo:       s.Repo,
			ModuleDir:  s.ModuleDir,
			RelDir:     cm.RelDir,
			AbsDir:     cm.absDir,
			ModulePath: cm.Module,
			Pattern:    s.Pattern,
			BuildTags:  s.BuildTags,
			Run:        s.Run,
			ExtraUse:   append([]string(nil), s.ExtraUse...),
		})
		consumerMods[cm.Module] = true
		useSet[cm.Module] = true
		for _, euMod := range extraModPaths {
			if !mods[byModPath[euMod]].IsHub {
				extraUseMods[euMod] = true
				useSet[euMod] = true
			}
		}
		if includeTransitive {
			for depMod := range closure {
				if !mods[byModPath[depMod]].IsHub {
					useSet[depMod] = true
				}
			}
		}
	}
	if !isAll && len(resolvedSuites) > 0 {
		for pm := range explicitProviders {
			if !mods[byModPath[pm]].IsHub {
				useSet[pm] = true
			}
		}
	}

	// By default, omit clean transitive sibling modules that are already pinned at
	// HEAD across the selected modules (via MVS max tag or matching pseudo-version).
	// This avoids stamping clean dependencies like nexum as "(devel)" in
	// debug.ReadBuildInfo() (which nectere-ext manifest validation rejects) and
	// speeds up probe compilation.
	var skippedClean []string
	if !includeClean {
		pinnedVersions := map[string][]string{}
		for mp := range useSet {
			for _, req := range rawMods[byModPath[mp]].Requires {
				pinnedVersions[req.Module] = append(pinnedVersions[req.Module], req.Version)
			}
		}
		for mp := range useSet {
			if consumerMods[mp] || explicitProviders[mp] || extraUseMods[mp] {
				continue
			}
			m := mods[byModPath[mp]]
			if isCleanAndPinnedAtHead(m, pinnedVersions[mp]) {
				delete(useSet, mp)
				skippedClean = append(skippedClean, m.RelDir)
			}
		}
		sort.Strings(skippedClean)
	}

	var useMods []probeUseModule
	var goVersions []string
	for mp := range useSet {
		m := mods[byModPath[mp]]
		if err := moduleDirWithinRepos(reposDir, m.absDir); err != nil {
			return nil, nil, err
		}
		useMods = append(useMods, probeUseModule{
			Repo:       m.Repo,
			RelDir:     m.RelDir,
			AbsDir:     m.absDir,
			Module:     m.Module,
			GoVersion:  m.GoVersion,
			ReleaseTag: m.ReleaseTag,
			HeadSHA:    m.HeadSHA,
			DirtyCount: m.DirtyCount,
		})
		goVersions = append(goVersions, m.GoVersion)
	}
	sort.Slice(useMods, func(i, j int) bool { return useMods[i].RelDir < useMods[j].RelDir })

	goVer := maxGoVersion(goVersions)
	var workBuf bytes.Buffer
	fmt.Fprintln(&workBuf, "// Code generated by farisite probe. Use-only sibling dev workspace (NOT published pins).")
	fmt.Fprintf(&workBuf, "go %s\n", goVer)
	if len(useMods) > 0 {
		fmt.Fprintln(&workBuf)
		fmt.Fprintln(&workBuf, "use (")
		for _, u := range useMods {
			if strings.ContainsAny(u.AbsDir, " \t\"'") {
				fmt.Fprintf(&workBuf, "\t%s\n", strconv.Quote(u.AbsDir))
			} else {
				fmt.Fprintf(&workBuf, "\t%s\n", u.AbsDir)
			}
		}
		fmt.Fprintln(&workBuf, ")")
	}

	workLabel := outWorkPath
	if workLabel == "" {
		workLabel = "<probe.work>"
	}
	banner := fmt.Sprintf("GOWORK=%s (use-only sibling dev probe — NOT published-pin compatibility!)", workLabel)

	provOut := append([]string(nil), provList...)
	sort.Strings(provOut)
	return &probePlan{
		SchemaVersion:     consumerProbeSchema,
		ReposDir:          reposDir,
		Providers:         provOut,
		IncludeTransitive: includeTransitive,
		GoVersion:         goVer,
		Banner:            banner,
		UseModules:        useMods,
		SkippedClean:      skippedClean,
		Suites:            resolvedSuites,
	}, workBuf.Bytes(), nil
}

func isCleanAndPinnedAtHead(m waveModule, pinned []string) bool {
	if m.HeadSHA == "" || m.DirtyCount > 0 || m.CommitsAhead > 0 || len(pinned) == 0 {
		return false
	}
	if m.ReleaseTag != "" {
		wantVer := strings.TrimPrefix(m.ReleaseTag, m.TagPrefix)
		maxVer := ""
		for _, v := range pinned {
			if maxVer == "" || compareSemver(v, maxVer) > 0 {
				maxVer = v
			}
		}
		return maxVer == wantVer
	}
	// Untagged module: accept if all non-empty pins resolve to HEAD's 12-hex prefix.
	for _, v := range pinned {
		if !isPseudoVersion(v) {
			return false
		}
		trimmed := strings.TrimSuffix(v, "+incompatible")
		dash := strings.LastIndexByte(trimmed, '-')
		if dash < 0 || !strings.HasPrefix(m.HeadSHA, trimmed[dash+1:]) {
			return false
		}
	}
	return true
}
