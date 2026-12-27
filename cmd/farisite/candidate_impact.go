package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

const (
	workspaceLockSchema      = "catena.workspace-lock/1"
	workspaceLockDriftSchema = "catena.workspace-lock-drift/1"
	impactPlanSchema         = "catena.impact-plan/1"
)

type resolvedVersion struct {
	Module           string `json:"module"`
	Version          string `json:"version"`
	EffectiveModule  string `json:"effective_module,omitempty"`
	EffectiveVersion string `json:"effective_version,omitempty"`
	Indirect         bool   `json:"indirect,omitempty"`
	Replace          string `json:"replace,omitempty"`
	ReplacePath      string `json:"replace_path,omitempty"`
	ReplaceVersion   string `json:"replace_version,omitempty"`
	ReplaceLocal     bool   `json:"replace_local,omitempty"`
	Checksum         string `json:"checksum,omitempty"`
	GoModChecksum    string `json:"go_mod_checksum,omitempty"`
}

type namedDigest struct {
	ID     string `json:"id"`
	Path   string `json:"path,omitempty"`
	SHA256 string `json:"sha256"`
}

type lockRelation struct {
	Kind     string `json:"kind"`
	Provider string `json:"provider"`
	Reason   string `json:"reason,omitempty"`
}

type lockComponent struct {
	ID               string            `json:"id"`
	Kind             string            `json:"kind"`
	Repo             string            `json:"repo,omitempty"`
	ModuleDir        string            `json:"module_dir,omitempty"`
	ModulePath       string            `json:"module_path,omitempty"`
	Layer            string            `json:"layer,omitempty"`
	Pattern          string            `json:"pattern,omitempty"`
	SourceRevision   string            `json:"source_revision,omitempty"`
	ObjectFormat     string            `json:"object_format,omitempty"`
	SourceRef        string            `json:"source_ref,omitempty"`
	ResolutionStatus string            `json:"resolution_status,omitempty"`
	ResolutionError  string            `json:"resolution_error,omitempty"`
	ResolvedVersions []resolvedVersion `json:"resolved_versions,omitempty"`
	DeclaredRequires []modRequire      `json:"declared_requires,omitempty"`
	DeclaredReplaces []modReplace      `json:"declared_replaces,omitempty"`
	HasLocalReplace  bool              `json:"has_local_replace,omitempty"`
	GraphDigest      string            `json:"graph_digest,omitempty"`
	PolicyDigests    []namedDigest     `json:"policy_digests,omitempty"`
	GeneratedDigests []namedDigest     `json:"generated_digests,omitempty"`
	RuntimeHandoffs  []string          `json:"runtime_handoffs,omitempty"`
	Owner            string            `json:"owner,omitempty"`
	TestIDs          []string          `json:"test_ids,omitempty"`
	EvidenceDeps     []string          `json:"evidence_deps,omitempty"`
	Relations        []lockRelation    `json:"relations,omitempty"`
}

type workspaceLock struct {
	SchemaVersion    string           `json:"schema_version"`
	ProfileName      string           `json:"profile_name"`
	GoWork           string           `json:"gowork"`
	GoProxy          string           `json:"goproxy"`
	StructuralSHA256 string           `json:"structural_sha256"`
	Components       []lockComponent  `json:"components"`
	RuntimeHandoffs  []runtimeHandoff `json:"runtime_handoffs,omitempty"`
}

type lockDriftItem struct {
	ComponentID string   `json:"component_id"`
	Kind        string   `json:"kind"`
	Fields      []string `json:"fields,omitempty"`
	Detail      string   `json:"detail,omitempty"`
}

type workspaceLockDrift struct {
	SchemaVersion string          `json:"schema_version"`
	Clean         bool            `json:"clean"`
	DryRun        bool            `json:"dry_run"`
	BaseSHA256    string          `json:"base_sha256"`
	LiveSHA256    string          `json:"live_sha256"`
	DriftCount    int             `json:"drift_count"`
	Drifts        []lockDriftItem `json:"drifts,omitempty"`
}

type impactSeed struct {
	ComponentID string   `json:"component_id"`
	ChangeKind  string   `json:"change_kind"`
	Fields      []string `json:"fields,omitempty"`
}

type impactReason struct {
	Provider string `json:"provider,omitempty"`
	Kind     string `json:"kind"`
	Reason   string `json:"reason"`
}

type impactStep struct {
	Order        int            `json:"order"`
	StepID       string         `json:"step_id"`
	Kind         string         `json:"kind"`
	Action       string         `json:"action"`
	Status       string         `json:"status"`
	Components   []string       `json:"components"`
	Owners       []string       `json:"owners,omitempty"`
	Reasons      []impactReason `json:"reasons,omitempty"`
	BlockReasons []string       `json:"block_reasons,omitempty"`
	Note         string         `json:"note,omitempty"`
}

type impactPlan struct {
	SchemaVersion        string       `json:"schema_version"`
	BaseSHA256           string       `json:"base_sha256"`
	HeadSHA256           string       `json:"head_sha256"`
	Seeds                []impactSeed `json:"seeds,omitempty"`
	AffectedComponents   []string     `json:"affected_components,omitempty"`
	UnaffectedComponents []string     `json:"unaffected_components,omitempty"`
	CoordinatedGroups    [][]string   `json:"coordinated_groups,omitempty"`
	CompileCycles        [][]string   `json:"compile_cycles,omitempty"`
	BlockedCount         int          `json:"blocked_count"`
	HasBlockedSteps      bool         `json:"has_blocked_steps"`
	Steps                []impactStep `json:"steps,omitempty"`
}

func runCandidateLock(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite candidate lock", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		inFlag      string
		reposFlag   string
		specFlag    string
		lockFlag    string
		outFlag     string
		repoFlag    string
		goWorkFlag  string
		goProxyFlag string
		noDeps      bool
		checkOnly   bool
	)
	fs.StringVar(&inFlag, "in", "", "build workspace lock from an existing kernel qualification profile JSON instead of scanning")
	fs.StringVar(&reposFlag, "repos", "", "parent directory containing sibling checkouts")
	fs.StringVar(&specFlag, "spec", "", "path to kernel qualification spec JSON")
	fs.StringVar(&lockFlag, "lock", "", "existing workspace lock JSON to compare against in -check dry-run mode")
	fs.StringVar(&outFlag, "out", "", "write lock or drift JSON atomically to this path (default: stdout)")
	fs.StringVar(&repoFlag, "repo", "", "path to Catena repository root")
	fs.StringVar(&goWorkFlag, "gowork", "off", "GOWORK value passed to go list")
	fs.StringVar(&goProxyFlag, "goproxy", "off", "GOPROXY value passed to go list")
	fs.BoolVar(&noDeps, "no-deps", false, "skip go list expansion while scanning")
	fs.BoolVar(&checkOnly, "check", false, "dry-run drift report against -lock (never modifies working trees)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", fs.Args())
	}
	if checkOnly && lockFlag == "" {
		return errors.New("pass -lock <path> when running candidate lock -check")
	}
	if inFlag != "" && (reposFlag != "" || specFlag != "") {
		return errors.New("do not combine -in with -repos or -spec")
	}

	var repoRoot string
	if repoFlag != "" || (inFlag == "" && (reposFlag == "" || specFlag == "")) {
		if r, err := resolveRepoRoot(repoFlag); err == nil {
			repoRoot = r
		} else if repoFlag != "" {
			return err
		}
	}
	if outFlag != "" {
		if err := guardProtectedOutput(outFlag, repoRoot); err != nil {
			return err
		}
	}
	var prof *kernelQualificationProfile
	if inFlag != "" {
		rawProf, err := os.ReadFile(inFlag)
		if err != nil {
			return fmt.Errorf("read profile %s: %w", inFlag, err)
		}
		var loaded kernelQualificationProfile
		if err := decodeStrictJSON(rawProf, &loaded); err != nil {
			return fmt.Errorf("decode profile %s: %w", inFlag, err)
		}
		if loaded.SchemaVersion != kernelProfileSchema {
			return fmt.Errorf("unsupported profile schema_version %q (want %q)", loaded.SchemaVersion, kernelProfileSchema)
		}
		computed, err := computeKernelProfileDigest(&loaded)
		if err != nil {
			return err
		}
		if !isHexSHA256(loaded.StructuralSHA256) || !strings.EqualFold(loaded.StructuralSHA256, computed) {
			return fmt.Errorf("profile %s structural_sha256 mismatch (recorded=%s computed=%s)", inFlag, loaded.StructuralSHA256, computed)
		}
		prof = &loaded
	} else {
		specPath := specFlag
		if specPath == "" && repoRoot != "" {
			cand := filepath.Join(repoRoot, "qualification", "kernel-profile-spec.json")
			if _, err := os.Stat(cand); err == nil {
				specPath = cand
			}
		}
		if specPath == "" {
			return errors.New("pass -spec <path> or run inside the Catena repository")
		}
		rawSpec, err := os.ReadFile(specPath)
		if err != nil {
			return fmt.Errorf("read kernel spec %s: %w", specPath, err)
		}
		var spec kernelProfileSpec
		if err := decodeStrictJSON(rawSpec, &spec); err != nil {
			return fmt.Errorf("decode kernel spec %s: %w", specPath, err)
		}
		if err := validateKernelSpec(&spec); err != nil {
			return fmt.Errorf("invalid kernel spec %s: %w", specPath, err)
		}
		reposDir := reposFlag
		if reposDir == "" {
			if repoRoot == "" {
				return errors.New("pass -repos <dir> or run inside the Catena repository")
			}
			reposDir = filepath.Dir(repoRoot)
		}
		var errBuild error
		prof, _, errBuild = buildKernelQualificationProfile(reposDir, repoRoot, &spec, goWorkFlag, goProxyFlag, "", noDeps, false, false, time.Unix(0, 0).UTC(), "")
		if errBuild != nil {
			return errBuild
		}
	}
	liveLock, err := buildWorkspaceLockFromProfile(prof)
	if err != nil {
		return err
	}

	if checkOnly {
		baseLock, err := loadWorkspaceLock(lockFlag)
		if err != nil {
			return err
		}
		drift := diffWorkspaceLocks(baseLock, liveLock)
		encoded, err := encodeCanonicalIndented(drift)
		if err != nil {
			return err
		}
		if outFlag != "" {
			if err := writeFileAtomic(outFlag, encoded, 0o644); err != nil {
				return err
			}
		} else if _, err := stdout.Write(encoded); err != nil {
			return err
		}
		if !drift.Clean {
			return fmt.Errorf("workspace lock drift detected: %d change(s) (dry-run only; no working trees modified)", drift.DriftCount)
		}
		return nil
	}

	encoded, err := encodeCanonicalIndented(liveLock)
	if err != nil {
		return err
	}
	if outFlag != "" {
		return writeFileAtomic(outFlag, encoded, 0o644)
	}
	_, err = stdout.Write(encoded)
	return err
}

func runCandidateImpact(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite candidate impact", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		baseFlag string
		headFlag string
		outFlag  string
		repoFlag string
	)
	fs.StringVar(&baseFlag, "base", "", "base workspace lock JSON")
	fs.StringVar(&headFlag, "head", "", "head workspace lock JSON")
	fs.StringVar(&outFlag, "out", "", "write impact plan JSON atomically to this path (default: stdout)")
	fs.StringVar(&repoFlag, "repo", "", "path to Catena repository root")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", fs.Args())
	}
	if baseFlag == "" || headFlag == "" {
		return errors.New("pass both -base <lock.json> and -head <lock.json>")
	}
	var repoRoot string
	if repoFlag != "" {
		r, err := resolveRepoRoot(repoFlag)
		if err != nil {
			return err
		}
		repoRoot = r
	}
	if outFlag != "" {
		if err := guardProtectedOutput(outFlag, repoRoot); err != nil {
			return err
		}
	}
	base, err := loadWorkspaceLock(baseFlag)
	if err != nil {
		return fmt.Errorf("base lock: %w", err)
	}
	head, err := loadWorkspaceLock(headFlag)
	if err != nil {
		return fmt.Errorf("head lock: %w", err)
	}
	plan, err := computeImpactPlan(base, head)
	if err != nil {
		return err
	}
	encoded, err := encodeCanonicalIndented(plan)
	if err != nil {
		return err
	}
	if outFlag != "" {
		return writeFileAtomic(outFlag, encoded, 0o644)
	}
	_, err = stdout.Write(encoded)
	return err
}

func diffWorkspaceLocks(base, live *workspaceLock) *workspaceLockDrift {
	seeds := diffLockComponents(base, live, true)
	drifts := make([]lockDriftItem, 0, len(seeds))
	for _, s := range seeds {
		drifts = append(drifts, lockDriftItem{
			ComponentID: s.ComponentID,
			Kind:        s.ChangeKind,
			Fields:      s.Fields,
		})
	}
	return &workspaceLockDrift{
		SchemaVersion: workspaceLockDriftSchema,
		Clean:         len(drifts) == 0 && base.StructuralSHA256 == live.StructuralSHA256,
		DryRun:        true,
		BaseSHA256:    base.StructuralSHA256,
		LiveSHA256:    live.StructuralSHA256,
		DriftCount:    len(drifts),
		Drifts:        drifts,
	}
}

func diffLockComponents(base, head *workspaceLock, includeProvenanceOnly bool) []impactSeed {
	bIdx := map[string]lockComponent{}
	hIdx := map[string]lockComponent{}
	allIDs := map[string]bool{}
	for _, c := range base.Components {
		bIdx[c.ID] = c
		allIDs[c.ID] = true
	}
	for _, c := range head.Components {
		hIdx[c.ID] = c
		allIDs[c.ID] = true
	}
	var seeds []impactSeed
	seedIdx := map[string]int{}
	for _, id := range sortedKeys(allIDs) {
		bc, inB := bIdx[id]
		hc, inH := hIdx[id]
		if !inB && inH {
			seedIdx[id] = len(seeds)
			seeds = append(seeds, impactSeed{ComponentID: id, ChangeKind: "added"})
			continue
		}
		if inB && !inH {
			seedIdx[id] = len(seeds)
			seeds = append(seeds, impactSeed{ComponentID: id, ChangeKind: "removed"})
			continue
		}
		fields := changedComponentFields(bc, hc, includeProvenanceOnly)
		if len(fields) > 0 {
			seedIdx[id] = len(seeds)
			seeds = append(seeds, impactSeed{ComponentID: id, ChangeKind: "modified", Fields: fields})
		}
	}
	bH := map[string]runtimeHandoff{}
	hH := map[string]runtimeHandoff{}
	allHIDs := map[string]bool{}
	for _, h := range base.RuntimeHandoffs {
		bH[h.ID] = h
		allHIDs[h.ID] = true
	}
	for _, h := range head.RuntimeHandoffs {
		hH[h.ID] = h
		allHIDs[h.ID] = true
	}
	mergeSeed := func(cid, changeKind string, fields []string) {
		if idx, ok := seedIdx[cid]; ok {
			if len(fields) > 0 {
				seeds[idx].Fields = append(seeds[idx].Fields, fields...)
				sort.Strings(seeds[idx].Fields)
				seeds[idx].Fields = slices.Compact(seeds[idx].Fields)
			}
			return
		}
		seedIdx[cid] = len(seeds)
		seeds = append(seeds, impactSeed{ComponentID: cid, ChangeKind: changeKind, Fields: fields})
	}
	for _, hid := range sortedKeys(allHIDs) {
		bh, inB := bH[hid]
		hh, inH := hH[hid]
		cid := "handoff:" + hid
		switch {
		case !inB && inH:
			mergeSeed(cid, "added", []string{"runtime_handoff"})
		case inB && !inH:
			mergeSeed(cid, "removed", []string{"runtime_handoff"})
		default:
			if hf := diffRuntimeHandoffFields(bh, hh); len(hf) > 0 {
				mergeSeed(cid, "modified", hf)
			}
		}
	}
	sort.Slice(seeds, func(i, j int) bool { return seeds[i].ComponentID < seeds[j].ComponentID })
	return seeds
}

func isDigestScopedComponent(c lockComponent) bool {
	switch c.Kind {
	case "policy", "generated", "evidence", "runtime_handoff":
		return c.GraphDigest != "" || len(c.PolicyDigests) > 0 || len(c.GeneratedDigests) > 0
	default:
		return false
	}
}

func changedComponentFields(a, b lockComponent, includeProvenanceOnly bool) []string {
	var fields []string
	if a.Kind != b.Kind {
		fields = append(fields, "kind")
	}
	if a.Repo != b.Repo {
		fields = append(fields, "repo")
	}
	if a.ModuleDir != b.ModuleDir {
		fields = append(fields, "module_dir")
	}
	if a.ModulePath != b.ModulePath {
		fields = append(fields, "module_path")
	}
	if a.Layer != b.Layer {
		fields = append(fields, "layer")
	}
	if a.Pattern != b.Pattern {
		fields = append(fields, "pattern")
	}
	// Preserve source_revision/object_format in the lock and report them in drift checks,
	// while suppressing revision-only impact seeds for digest-scoped artifacts whose
	// own digests capture content/declaration identity.
	suppressRev := !includeProvenanceOnly &&
		isDigestScopedComponent(a) && isDigestScopedComponent(b) &&
		a.SourceRevision != "" && b.SourceRevision != ""
	if a.SourceRevision != b.SourceRevision && !suppressRev {
		fields = append(fields, "source_revision")
	}
	if a.ObjectFormat != b.ObjectFormat && !suppressRev {
		fields = append(fields, "object_format")
	}
	if a.SourceRef != b.SourceRef {
		fields = append(fields, "source_ref")
	}
	if a.ResolutionStatus != b.ResolutionStatus {
		fields = append(fields, "resolution_status")
	}
	if a.ResolutionError != b.ResolutionError {
		fields = append(fields, "resolution_error")
	}
	if a.GraphDigest != b.GraphDigest {
		fields = append(fields, "graph_digest")
	}
	if a.Owner != b.Owner {
		fields = append(fields, "owner")
	}
	if !slices.Equal(a.ResolvedVersions, b.ResolvedVersions) {
		fields = append(fields, "resolved_versions")
	}
	if !slices.Equal(a.DeclaredRequires, b.DeclaredRequires) {
		fields = append(fields, "declared_requires")
	}
	if !slices.Equal(a.DeclaredReplaces, b.DeclaredReplaces) {
		fields = append(fields, "declared_replaces")
	}
	if a.HasLocalReplace != b.HasLocalReplace {
		fields = append(fields, "has_local_replace")
	}
	fields = append(fields, diffNamedDigestFields("policy_digests", a.PolicyDigests, b.PolicyDigests)...)
	fields = append(fields, diffNamedDigestFields("generated_digests", a.GeneratedDigests, b.GeneratedDigests)...)
	if !slices.Equal(a.RuntimeHandoffs, b.RuntimeHandoffs) {
		fields = append(fields, "runtime_handoffs")
	}
	if !slices.Equal(a.TestIDs, b.TestIDs) {
		fields = append(fields, "test_ids")
	}
	if !slices.Equal(a.EvidenceDeps, b.EvidenceDeps) {
		fields = append(fields, "evidence_deps")
	}
	if !slices.Equal(a.Relations, b.Relations) {
		fields = append(fields, "relations")
	}
	sort.Strings(fields)
	return fields
}

func diffNamedDigestFields(prefix string, a, b []namedDigest) []string {
	am := map[string]string{}
	bm := map[string]string{}
	keys := map[string]bool{}
	for _, x := range a {
		am[x.ID] = x.Path + "\x00" + x.SHA256
		keys[x.ID] = true
	}
	for _, x := range b {
		bm[x.ID] = x.Path + "\x00" + x.SHA256
		keys[x.ID] = true
	}
	var out []string
	for _, k := range sortedKeys(keys) {
		if am[k] != bm[k] {
			out = append(out, prefix+":"+k)
		}
	}
	return out
}

type reverseEdge struct {
	Consumer string
	Kind     string
	Reason   string
}

func computeImpactPlan(base, head *workspaceLock) (*impactPlan, error) {
	bIdx := map[string]lockComponent{}
	hIdx := map[string]lockComponent{}
	allIDs := map[string]bool{}
	for _, c := range base.Components {
		bIdx[c.ID] = c
		allIDs[c.ID] = true
	}
	for _, c := range head.Components {
		hIdx[c.ID] = c
		allIDs[c.ID] = true
	}
	seeds := diffLockComponents(base, head, false)
	removed := map[string]bool{}
	for _, s := range seeds {
		if s.ChangeKind == "removed" {
			removed[s.ComponentID] = true
		}
	}

	// Build reverse index (provider -> consumers) across both base and head so
	// removed providers still invalidate their former consumers.
	rev := map[string][]reverseEdge{}
	revSeen := map[string]bool{}
	addRev := func(provider, consumer, kind, reason string) {
		if provider == "" || consumer == "" || provider == consumer {
			return
		}
		if reason == "" {
			reason = kind + " dependency on " + provider
		}
		key := provider + "\x00" + consumer + "\x00" + kind + "\x00" + reason
		if revSeen[key] {
			return
		}
		revSeen[key] = true
		rev[provider] = append(rev[provider], reverseEdge{Consumer: consumer, Kind: kind, Reason: reason})
	}
	indexLock := func(lock *workspaceLock, isBase bool) {
		handoffProvider := map[string]bool{}
		hasRuntimeRel := map[string]bool{}
		for _, c := range lock.Components {
			if hid, ok := strings.CutPrefix(c.ID, "handoff:"); ok {
				for _, r := range c.Relations {
					if r.Kind == "runtime" {
						handoffProvider[hid+"\x00"+r.Provider] = true
					}
				}
			}
			for _, r := range c.Relations {
				if r.Kind == "runtime" {
					hasRuntimeRel[c.ID+"\x00"+r.Provider] = true
				}
				reason := r.Reason
				if isBase && removed[r.Provider] {
					if reason != "" {
						reason = "provider removed: " + reason
					} else {
						reason = "provider removed (" + r.Kind + ")"
					}
				}
				addRev(r.Provider, c.ID, r.Kind, reason)
			}
			for _, tid := range c.TestIDs {
				reason := "test_id registered on " + c.ID
				if isBase && removed[c.ID] {
					reason = "provider removed: " + reason
				}
				addRev(c.ID, tid, "test", reason)
			}
			for _, eid := range c.EvidenceDeps {
				reason := "evidence dependency on " + eid
				if isBase && removed[eid] {
					reason = "provider removed: " + reason
				}
				addRev(eid, c.ID, "evidence", reason)
			}
		}
		// Index RuntimeHandoffs ID lists on components so locks that reference handoffs
		// without explicit runtime relations still propagate top-level handoff changes,
		// without adding a spurious back-edge from a handoff to its own provider.
		for _, c := range lock.Components {
			for _, hid := range c.RuntimeHandoffs {
				hComp := "handoff:" + hid
				if c.ID == hComp || handoffProvider[hid+"\x00"+c.ID] || hasRuntimeRel[c.ID+"\x00"+hComp] {
					continue
				}
				reason := "references runtime handoff " + hid
				if isBase && removed[hComp] {
					reason = "provider removed: " + reason
				}
				addRev(hComp, c.ID, "runtime", reason)
			}
		}
	}
	indexLock(base, true)
	indexLock(head, false)
	for k := range rev {
		sort.Slice(rev[k], func(i, j int) bool {
			if rev[k][i].Consumer != rev[k][j].Consumer {
				return rev[k][i].Consumer < rev[k][j].Consumer
			}
			if rev[k][i].Kind != rev[k][j].Kind {
				return rev[k][i].Kind < rev[k][j].Kind
			}
			return rev[k][i].Reason < rev[k][j].Reason
		})
	}

	// Deterministic BFS with visited set, retaining all distinct incoming edge reasons.
	affected := map[string]bool{}
	reasons := map[string][]impactReason{}
	reasonSeen := map[string]bool{}
	addReason := func(node string, r impactReason) {
		k := node + "\x00" + r.Provider + "\x00" + r.Kind + "\x00" + r.Reason
		if reasonSeen[k] {
			return
		}
		reasonSeen[k] = true
		reasons[node] = append(reasons[node], r)
	}

	var queue []string
	for _, s := range seeds {
		allIDs[s.ComponentID] = true
		desc := "seed:" + s.ChangeKind
		if len(s.Fields) > 0 {
			desc += " (" + strings.Join(s.Fields, ", ") + ")"
		}
		addReason(s.ComponentID, impactReason{Kind: "seed", Reason: desc})
		if !affected[s.ComponentID] {
			affected[s.ComponentID] = true
			queue = append(queue, s.ComponentID)
		}
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, edge := range rev[cur] {
			addReason(edge.Consumer, impactReason{Provider: cur, Kind: edge.Kind, Reason: edge.Reason})
			if !affected[edge.Consumer] {
				affected[edge.Consumer] = true
				allIDs[edge.Consumer] = true
				queue = append(queue, edge.Consumer)
			}
		}
	}

	affectedList := sortedKeys(affected)
	var unaffectedList []string
	for _, id := range sortedKeys(allIDs) {
		if !affected[id] {
			unaffectedList = append(unaffectedList, id)
		}
	}

	// Detect mutual runtime handoffs (SCCs of size >= 2 over runtime edges among affected nodes).
	runtimeAdj := map[string][]string{}
	compileAdj := map[string][]string{}
	for _, u := range affectedList {
		for _, e := range rev[u] {
			if !affected[e.Consumer] {
				continue
			}
			if e.Kind == "runtime" {
				runtimeAdj[u] = append(runtimeAdj[u], e.Consumer)
			} else if e.Kind == "compile" || e.Kind == "generated" {
				compileAdj[u] = append(compileAdj[u], e.Consumer)
			}
		}
	}
	for k := range runtimeAdj {
		sort.Strings(runtimeAdj[k])
		runtimeAdj[k] = slices.Compact(runtimeAdj[k])
	}
	for k := range compileAdj {
		sort.Strings(compileAdj[k])
		compileAdj[k] = slices.Compact(compileAdj[k])
	}

	runtimeSCCs := tarjanSCC(affectedList, runtimeAdj)
	nodeToGroup := map[string]string{}
	groupMembers := map[string][]string{}
	var coordinatedGroups [][]string
	for _, scc := range runtimeSCCs {
		if len(scc) >= 2 {
			gid := "group:runtime:" + strings.Join(scc, "+")
			coordinatedGroups = append(coordinatedGroups, scc)
			groupMembers[gid] = scc
			for _, m := range scc {
				nodeToGroup[m] = gid
			}
		} else {
			m := scc[0]
			nodeToGroup[m] = m
			groupMembers[m] = []string{m}
		}
	}
	sort.Slice(coordinatedGroups, func(i, j int) bool {
		return strings.Join(coordinatedGroups[i], "+") < strings.Join(coordinatedGroups[j], "+")
	})

	// Detect genuine compile/generated cycles (separate from mutual runtime handoffs).
	var compileCycles [][]string
	cycleMember := map[string]bool{}
	for _, scc := range tarjanSCC(affectedList, compileAdj) {
		if len(scc) >= 2 {
			compileCycles = append(compileCycles, scc)
			for _, m := range scc {
				cycleMember[m] = true
			}
		}
	}
	sort.Slice(compileCycles, func(i, j int) bool {
		return strings.Join(compileCycles[i], "+") < strings.Join(compileCycles[j], "+")
	})

	// Build condensed DAG over group IDs (provider -> consumer).
	groupIDs := sortedKeys(toKeySet(groupMembers))
	dagOut := map[string]map[string]bool{}
	inDeg := map[string]int{}
	for _, g := range groupIDs {
		dagOut[g] = map[string]bool{}
		inDeg[g] = 0
	}
	for _, u := range affectedList {
		gu := nodeToGroup[u]
		for _, e := range rev[u] {
			if !affected[e.Consumer] {
				continue
			}
			gv := nodeToGroup[e.Consumer]
			if gu == gv {
				continue
			}
			if !dagOut[gu][gv] {
				dagOut[gu][gv] = true
				inDeg[gv]++
			}
		}
	}

	bHandoff := map[string]runtimeHandoff{}
	for _, h := range base.RuntimeHandoffs {
		bHandoff[h.ID] = h
	}
	hHandoff := map[string]runtimeHandoff{}
	for _, h := range head.RuntimeHandoffs {
		hHandoff[h.ID] = h
	}
	compInfo := func(id string) lockComponent {
		if c, ok := hIdx[id]; ok {
			return c
		}
		if c, ok := bIdx[id]; ok {
			return c
		}
		if hid, ok := strings.CutPrefix(id, "handoff:"); ok {
			if h, ok := hHandoff[hid]; ok {
				return lockComponent{ID: id, Kind: "runtime_handoff", Layer: "runtime", Repo: h.From, Pattern: h.ID, Owner: h.DecisionOwner, GraphDigest: runtimeHandoffDigest(h)}
			}
			if h, ok := bHandoff[hid]; ok {
				return lockComponent{ID: id, Kind: "runtime_handoff", Layer: "runtime", Repo: h.From, Pattern: h.ID, Owner: h.DecisionOwner, GraphDigest: runtimeHandoffDigest(h)}
			}
		}
		return lockComponent{ID: id, Kind: "unknown"}
	}
	phaseRank := func(gid string) int {
		members := groupMembers[gid]
		if len(members) >= 2 {
			return 1
		}
		c := compInfo(members[0])
		if c.Layer == "test" || c.Kind == "suite" || c.Kind == "test" {
			return 2
		}
		if c.Kind == "evidence" {
			return 3
		}
		if c.Layer == "runtime" || c.Kind == "runtime_handoff" {
			return 1
		}
		return 0
	}

	var ready []string
	for _, g := range groupIDs {
		if inDeg[g] == 0 {
			ready = append(ready, g)
		}
	}
	sortReady := func() {
		sort.Slice(ready, func(i, j int) bool {
			pi, pj := phaseRank(ready[i]), phaseRank(ready[j])
			if pi != pj {
				return pi < pj
			}
			return ready[i] < ready[j]
		})
	}
	sortReady()

	var ordered []string
	placed := map[string]bool{}
	for len(ready) > 0 {
		cur := ready[0]
		ready = ready[1:]
		ordered = append(ordered, cur)
		placed[cur] = true
		for _, nxt := range sortedKeys(dagOut[cur]) {
			inDeg[nxt]--
			if inDeg[nxt] == 0 {
				ready = append(ready, nxt)
			}
		}
		sortReady()
	}
	// Drain any remaining cycle nodes deterministically.
	var remaining []string
	for _, g := range groupIDs {
		if !placed[g] {
			remaining = append(remaining, g)
		}
	}
	sort.Strings(remaining)
	ordered = append(ordered, remaining...)

	steps := make([]impactStep, 0, len(ordered))
	blockedCount := 0
	for i, gid := range ordered {
		members := groupMembers[gid]
		isGroup := len(members) >= 2
		ownersSet := map[string]bool{}
		var blockReasons []string
		hasCompileCycle := false
		var stepReasons []impactReason
		rsSeen := map[string]bool{}
		for _, m := range members {
			c := compInfo(m)
			owner := strings.TrimSpace(c.Owner)
			gv, err := archpolicy.TryArchpolicyCheckImpactOwner(owner != "")
			if err != nil {
				return nil, err
			}
			if !gv.Allowed {
				blockReasons = append(blockReasons, fmt.Sprintf("%s: %s (%s)", gv.RuleId, m, gv.Reason))
			} else {
				ownersSet[owner] = true
			}
			if cycleMember[m] {
				hasCompileCycle = true
			}
			for _, r := range reasons[m] {
				k := r.Provider + "\x00" + r.Kind + "\x00" + r.Reason
				if !rsSeen[k] {
					rsSeen[k] = true
					stepReasons = append(stepReasons, r)
				}
			}
		}
		if hasCompileCycle {
			blockReasons = append(blockReasons, "compile-cycle: affected component participates in a non-runtime dependency cycle")
		}
		sort.Strings(blockReasons)
		sort.Slice(stepReasons, func(a, b int) bool {
			if stepReasons[a].Kind != stepReasons[b].Kind {
				return stepReasons[a].Kind < stepReasons[b].Kind
			}
			if stepReasons[a].Provider != stepReasons[b].Provider {
				return stepReasons[a].Provider < stepReasons[b].Provider
			}
			return stepReasons[a].Reason < stepReasons[b].Reason
		})

		kind := "component"
		action := "build"
		note := ""
		if isGroup {
			kind = "coordinated_runtime_group"
			action = "coordinated_test"
			note = "mutual runtime handoffs grouped as one coordinated test group (not a circular package import)"
		} else {
			c := compInfo(members[0])
			kind = c.Kind
			switch {
			case removed[members[0]]:
				action = "invalidate_removed"
			case c.Layer == "test" || c.Kind == "suite" || c.Kind == "test":
				action = "test"
			case c.Kind == "generated":
				action = "regenerate"
			case c.Kind == "evidence":
				action = "refresh_evidence"
			case c.Kind == "runtime_handoff" || c.Layer == "runtime":
				action = "verify_handoff"
			default:
				action = "build"
			}
		}

		status := "ready"
		if len(blockReasons) > 0 {
			status = "blocked"
			blockedCount++
		}
		steps = append(steps, impactStep{
			Order:        i + 1,
			StepID:       gid,
			Kind:         kind,
			Action:       action,
			Status:       status,
			Components:   members,
			Owners:       sortedKeys(ownersSet),
			Reasons:      stepReasons,
			BlockReasons: blockReasons,
			Note:         note,
		})
	}

	return &impactPlan{
		SchemaVersion:        impactPlanSchema,
		BaseSHA256:           base.StructuralSHA256,
		HeadSHA256:           head.StructuralSHA256,
		Seeds:                seeds,
		AffectedComponents:   affectedList,
		UnaffectedComponents: unaffectedList,
		CoordinatedGroups:    coordinatedGroups,
		CompileCycles:        compileCycles,
		BlockedCount:         blockedCount,
		HasBlockedSteps:      blockedCount > 0,
		Steps:                steps,
	}, nil
}

func toKeySet(m map[string][]string) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}

func tarjanSCC(nodes []string, adj map[string][]string) [][]string {
	index := 0
	indices := map[string]int{}
	lowlink := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var sccs [][]string

	var strongConnect func(v string)
	strongConnect = func(v string) {
		index++
		indices[v] = index
		lowlink[v] = index
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range adj[v] {
			if indices[w] == 0 {
				strongConnect(w)
				if lowlink[w] < lowlink[v] {
					lowlink[v] = lowlink[w]
				}
			} else if onStack[w] {
				if indices[w] < lowlink[v] {
					lowlink[v] = indices[w]
				}
			}
		}
		if lowlink[v] == indices[v] {
			var comp []string
			for {
				w := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[w] = false
				comp = append(comp, w)
				if w == v {
					break
				}
			}
			sort.Strings(comp)
			sccs = append(sccs, comp)
		}
	}
	for _, n := range nodes {
		if indices[n] == 0 {
			strongConnect(n)
		}
	}
	return sccs
}
