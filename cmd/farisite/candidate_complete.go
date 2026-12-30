package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

const (
	kernelSpecSchema        = "catena.kernel-qualification-spec/1"
	kernelExpectationSchema = "catena.kernel-expectation/1"
	kernelProfileSchema     = "catena.kernel-qualification-profile/1"
)

var (
	reFariAnyEditionGo  = regexp.MustCompile(`faric from Fari source (\d+)`)
	reModMajorSuffix    = regexp.MustCompile(`/v([2-9][0-9]*)$`)
	reHexSHA256         = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	reFari5Edition      = regexp.MustCompile(`(?m)\bFariEdition\s*=\s*"([^"]+)"`)
	reFari5InterfaceSHA = regexp.MustCompile(`(?m)\bFariInterfaceDigest\s*=\s*"([0-9a-fA-F]{64})"`)
	reFari5PlanSHA      = regexp.MustCompile(`(?m)\bFariPlanDigest\s*=\s*"([0-9a-fA-F]{64})"`)
	reFari5Target       = regexp.MustCompile(`(?m)\bFariTarget\s*=\s*"([^"]+)"`)
	reGoPackageDecl     = regexp.MustCompile(`(?m)^package\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
)

func isHexSHA256(s string) bool {
	return reHexSHA256.MatchString(s)
}

func validateCleanRepoRelPath(p string) error {
	if strings.TrimSpace(p) == "" {
		return errors.New("empty path")
	}
	if strings.ContainsRune(p, '\\') {
		return fmt.Errorf("path %q must use forward slashes", p)
	}
	if strings.HasPrefix(p, "/") || filepath.IsAbs(p) {
		return fmt.Errorf("path %q must be repository-relative", p)
	}
	clean := filepath.ToSlash(filepath.Clean(p))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || clean != p {
		return fmt.Errorf("path %q must be normalized without '..' or '.' segments", p)
	}
	return nil
}

func canonicalModuleGoModPath(repo, moduleDir string) (string, bool) {
	if repo == "" || strings.TrimSpace(repo) != repo || repo == "." || repo == ".." || strings.ContainsAny(repo, `/\`) {
		return "", false
	}
	if moduleDir == "" {
		return repo + "/go.mod", true
	}
	if err := validateCleanRepoRelPath(moduleDir); err != nil {
		return "", false
	}
	return repo + "/" + moduleDir + "/go.mod", true
}

type kernelTargetSpec struct {
	ID               string   `json:"id,omitempty"`
	Repo             string   `json:"repo"`
	ModuleDir        string   `json:"module_dir,omitempty"`
	Layer            string   `json:"layer"`
	Pattern          string   `json:"pattern"`
	ExpectedPackages []string `json:"expected_packages,omitempty"`
	HandoffOwner     string   `json:"handoff_owner,omitempty"`
	Milestone        string   `json:"milestone,omitempty"`
	Note             string   `json:"note,omitempty"`
}

func targetIdentityKey(repo, moduleDir, layer, pattern string) string {
	return repo + "\x00" + filepath.ToSlash(moduleDir) + "\x00" + layer + "\x00" + pattern
}

func formatTargetIdentity(repo, moduleDir, layer, pattern string) string {
	mod := filepath.ToSlash(moduleDir)
	if mod == "" {
		mod = "."
	}
	return fmt.Sprintf("%s(%s)[%s]:%s", repo, mod, layer, pattern)
}

type plannedTargetSpec struct {
	Repo         string `json:"repo"`
	ModuleDir    string `json:"module_dir,omitempty"`
	Layer        string `json:"layer"`
	Pattern      string `json:"pattern"`
	Ticket       string `json:"ticket"`
	Reason       string `json:"reason"`
	HandoffOwner string `json:"handoff_owner,omitempty"`
}

type requiredEdgeSpec struct {
	Layer string `json:"layer"`
	From  string `json:"from"`
	To    string `json:"to"`
	Owner string `json:"owner,omitempty"`
	Note  string `json:"note,omitempty"`
}

type modulePinExpectation struct {
	Repo            string `json:"repo,omitempty"`
	ModuleDir       string `json:"module_dir,omitempty"`
	Module          string `json:"module"`
	ExpectedVersion string `json:"expected_version"`
	AllowedReplace  string `json:"allowed_replace,omitempty"`
	Owner           string `json:"owner,omitempty"`
	Note            string `json:"note,omitempty"`
}

type expectedGeneratedOutput struct {
	Repo                 string   `json:"repo"`
	Path                 string   `json:"path"`
	ExpectedSHA256       string   `json:"expected_sha256"`
	ExpectedSourceSHA256 string   `json:"expected_source_sha256"`
	SourcePaths          []string `json:"source_paths,omitempty"`
	Owner                string   `json:"owner,omitempty"`
	Note                 string   `json:"note,omitempty"`
}

type policyPinSpec struct {
	ID                      string `json:"id"`
	Kind                    string `json:"kind"`
	Repo                    string `json:"repo,omitempty"`
	Path                    string `json:"path,omitempty"`
	GeneratedPath           string `json:"generated_path,omitempty"`
	ExpectedSHA256          string `json:"expected_sha256,omitempty"`
	ExpectedGeneratedSHA256 string `json:"expected_generated_sha256,omitempty"`
	ExpectedInterfaceDigest string `json:"expected_interface_digest,omitempty"`
	ExpectedPlanDigest      string `json:"expected_plan_digest,omitempty"`
	Owner                   string `json:"owner,omitempty"`
	Note                    string `json:"note,omitempty"`
}

type verificationCommand struct {
	Command  string `json:"command"`
	Mode     string `json:"mode,omitempty"`
	ExitCode *int   `json:"exit_code"`
	Status   string `json:"status"`
	Note     string `json:"note,omitempty"`
}

type caseCounts struct {
	Known bool `json:"known"`
	Pass  *int `json:"pass"`
	Fail  *int `json:"fail"`
	Skip  *int `json:"skip"`
}

type kernelProfileSpec struct {
	SchemaVersion        string                `json:"schema_version"`
	ProfileName          string                `json:"profile_name"`
	Description          string                `json:"description,omitempty"`
	Repos                []string              `json:"repos"`
	ExcludeModules       []string              `json:"exclude_modules,omitempty"`
	RequiredTargets      []kernelTargetSpec    `json:"required_targets,omitempty"`
	OptionalTargets      []kernelTargetSpec    `json:"optional_targets,omitempty"`
	PlannedUnavailable   []plannedTargetSpec   `json:"planned_unavailable,omitempty"`
	RuntimeHandoffs      []runtimeHandoff      `json:"runtime_handoffs,omitempty"`
	Evidence             []evidenceSpec        `json:"evidence,omitempty"`
	ProtocolVersions     []protocolVersion     `json:"protocol_versions,omitempty"`
	HelperLocks          []helperLockSpec      `json:"helper_locks,omitempty"`
	PolicyPins           []policyPinSpec       `json:"policy_pins,omitempty"`
	VerificationCommands []verificationCommand `json:"verification_commands,omitempty"`
	CaseCounts           *caseCounts           `json:"case_counts,omitempty"`
}

type kernelExpectation struct {
	SchemaVersion             string                    `json:"schema_version"`
	ProfileName               string                    `json:"profile_name"`
	Description               string                    `json:"description,omitempty"`
	ReviewedAgainst           string                    `json:"reviewed_against,omitempty"`
	RequiredRepos             []string                  `json:"required_repos"`
	OptionalRepos             []string                  `json:"optional_repos,omitempty"`
	ExcludeModules            []string                  `json:"exclude_modules,omitempty"`
	RequiredTargets           []kernelTargetSpec        `json:"required_targets"`
	OptionalTargets           []kernelTargetSpec        `json:"optional_targets,omitempty"`
	PlannedUnavailable        []plannedTargetSpec       `json:"planned_unavailable,omitempty"`
	RequiredEdges             []requiredEdgeSpec        `json:"required_edges,omitempty"`
	RequiredEvidence          []evidenceSpec            `json:"required_evidence,omitempty"`
	OptionalEvidence          []evidenceSpec            `json:"optional_evidence,omitempty"`
	ExpectedModulePins        []modulePinExpectation    `json:"expected_module_pins,omitempty"`
	ExpectedPolicyPins        []policyPinSpec           `json:"expected_policy_pins,omitempty"`
	ExpectedGeneratedOutputs  []expectedGeneratedOutput `json:"expected_generated_outputs,omitempty"`
	RuntimeHandoffs           []runtimeHandoff          `json:"runtime_handoffs,omitempty"`
	ProtocolVersions          []protocolVersion         `json:"protocol_versions,omitempty"`
	HelperLocks               []helperLockSpec          `json:"helper_locks,omitempty"`
	RequireCleanOptionalRepos bool                      `json:"require_clean_optional_repos,omitempty"`
	RequireModuleChecksums    bool                      `json:"require_module_checksums,omitempty"`
}

type scanOptions struct {
	GoWork  string `json:"gowork"`
	GoProxy string `json:"goproxy"`
	NoDeps  bool   `json:"no_deps,omitempty"`
	NoGen   bool   `json:"no_gen,omitempty"`
}

type toolchainInfo struct {
	GoVersion       string `json:"go_version"`
	GoOS            string `json:"goos"`
	GoArch          string `json:"goarch"`
	GitVersion      string `json:"git_version,omitempty"`
	CompilerSource  string `json:"compiler_source,omitempty"`
	CompilerVersion string `json:"compiler_version,omitempty"`
	CompilerSHA256  string `json:"compiler_sha256,omitempty"`
}

type checkerPolicyIdentity struct {
	Module          string `json:"module"`
	Edition         string `json:"edition"`
	SourceSHA256    string `json:"source_sha256"`
	InterfaceDigest string `json:"interface_digest"`
	PlanDigest      string `json:"plan_digest"`
}

type measuredPolicyPin struct {
	ID                    string `json:"id"`
	Kind                  string `json:"kind"`
	Repo                  string `json:"repo,omitempty"`
	Path                  string `json:"path,omitempty"`
	Edition               string `json:"edition,omitempty"`
	SHA256                string `json:"sha256,omitempty"`
	GeneratedPath         string `json:"generated_path,omitempty"`
	GeneratedSHA256       string `json:"generated_sha256,omitempty"`
	GeneratedSourceDigest string `json:"generated_source_digest,omitempty"`
	GeneratedStatus       string `json:"generated_status,omitempty"`
	InterfaceDigest       string `json:"interface_digest,omitempty"`
	PlanDigest            string `json:"plan_digest,omitempty"`
	Owner                 string `json:"owner,omitempty"`
	Status                string `json:"status"`
}

type kernelRepoRecord struct {
	Name         string   `json:"name"`
	HeadSHA      string   `json:"head_sha,omitempty"`
	Branch       string   `json:"branch,omitempty"`
	ObjectFormat string   `json:"object_format,omitempty"`
	ExactTag     string   `json:"exact_tag,omitempty"`
	LatestTag    string   `json:"latest_tag,omitempty"`
	RootTag      string   `json:"root_tag,omitempty"`
	CommitsAhead int      `json:"commits_ahead,omitempty"`
	Clean        bool     `json:"clean"`
	DirtyCount   int      `json:"dirty_count"`
	ModuleTags   []string `json:"module_tags,omitempty"`
}

type selectedModule struct {
	Path             string `json:"path"`
	Version          string `json:"version,omitempty"`
	EffectivePath    string `json:"effective_path,omitempty"`
	EffectiveVersion string `json:"effective_version,omitempty"`
	Main             bool   `json:"main,omitempty"`
	Indirect         bool   `json:"indirect,omitempty"`
	Replace          string `json:"replace,omitempty"`
	ReplacePath      string `json:"replace_path,omitempty"`
	ReplaceVersion   string `json:"replace_version,omitempty"`
	ReplaceLocal     bool   `json:"replace_local,omitempty"`
	Checksum         string `json:"checksum,omitempty"`
	GoModChecksum    string `json:"go_mod_checksum,omitempty"`
}

func isLocalReplacePath(p string) bool {
	return p == "." || p == ".." || strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../") || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`)
}

func splitModuleAtVersion(s string) (modPath, ver string, ok bool) {
	if isLocalReplacePath(s) {
		return s, "", false
	}
	i := strings.LastIndexByte(s, '@')
	if i <= 0 || i == len(s)-1 {
		return s, "", false
	}
	ver = s[i+1:]
	if strings.ContainsAny(ver, "/\\ \t\r\n") || strings.ContainsAny(s[:i], " \t\r\n") {
		return s, "", false
	}
	return s[:i], ver, true
}

func effectiveSelectedModule(sm selectedModule) (effPath, effVer, repStr string, isReplaced, isLocal bool) {
	if sm.ReplacePath != "" || sm.ReplaceVersion != "" || sm.ReplaceLocal {
		isReplaced = true
		rp := sm.ReplacePath
		rv := sm.ReplaceVersion
		if sm.ReplaceLocal || rv == "" || isLocalReplacePath(rp) {
			return rp, "", rp, true, true
		}
		return rp, rv, rp + "@" + rv, true, false
	}
	if sm.Replace != "" {
		isReplaced = true
		if mp, mv, ok := splitModuleAtVersion(sm.Replace); ok {
			return mp, mv, mp + "@" + mv, true, false
		}
		return sm.Replace, "", sm.Replace, true, true
	}
	if (sm.EffectivePath != "" && sm.EffectivePath != sm.Path) || (sm.EffectiveVersion != "" && sm.EffectiveVersion != sm.Version) {
		ep := sm.EffectivePath
		if ep == "" {
			ep = sm.Path
		}
		ev := sm.EffectiveVersion
		if ev == "" || isLocalReplacePath(ep) {
			return ep, "", ep, true, true
		}
		return ep, ev, ep + "@" + ev, true, false
	}
	return sm.Path, sm.Version, "", false, false
}

type kernelModuleRecord struct {
	Repo            string           `json:"repo"`
	ModuleDir       string           `json:"module_dir,omitempty"`
	GoModPath       string           `json:"go_mod_path"`
	Module          string           `json:"module"`
	IsNested        bool             `json:"is_nested"`
	GoVersion       string           `json:"go_version,omitempty"`
	ReleaseTag      string           `json:"release_tag,omitempty"`
	Requires        []modRequire     `json:"requires,omitempty"`
	SelectedModules []selectedModule `json:"selected_modules,omitempty"`
	BuildListError  string           `json:"build_list_error,omitempty"`
	Replaces        []modReplace     `json:"replaces,omitempty"`
	HasLocalReplace bool             `json:"has_local_replace,omitempty"`
}

type expandedTarget struct {
	ID               string   `json:"id,omitempty"`
	Repo             string   `json:"repo"`
	ModuleDir        string   `json:"module_dir,omitempty"`
	Layer            string   `json:"layer"`
	Pattern          string   `json:"pattern"`
	Required         bool     `json:"required"`
	HandoffOwner     string   `json:"handoff_owner,omitempty"`
	Milestone        string   `json:"milestone,omitempty"`
	Status           string   `json:"status"`
	ExpectedPackages []string `json:"expected_packages,omitempty"`
	ExpandedPackages []string `json:"expanded_packages,omitempty"`
	MissingPackages  []string `json:"missing_packages,omitempty"`
	Error            string   `json:"error,omitempty"`
}

type kernelPackageDeps struct {
	Repo                string               `json:"repo"`
	ModuleDir           string               `json:"module_dir,omitempty"`
	Layer               string               `json:"layer"`
	Pattern             string               `json:"pattern"`
	ImportPath          string               `json:"import_path"`
	OwnerModule         string               `json:"owner_module,omitempty"`
	OwnerVersion        string               `json:"owner_version,omitempty"`
	OwnerDir            string               `json:"owner_dir,omitempty"`
	AuditedRootModule   string               `json:"audited_root_module,omitempty"`
	DirectImports       []string             `json:"direct_imports,omitempty"`
	TestDirectImports   []string             `json:"test_direct_imports,omitempty"`
	DirectEdges         []directEdge         `json:"direct_edges,omitempty"`
	OwnershipViolations []ownershipViolation `json:"ownership_violations,omitempty"`
	Deps                []string             `json:"deps,omitempty"`
	TestOnlyDeps        []string             `json:"test_only_deps,omitempty"`
	SensitiveStdlibDeps []string             `json:"sensitive_stdlib_deps,omitempty"`
	TestOnlyStdlibDeps  []string             `json:"test_only_stdlib_deps,omitempty"`
	HasProdPeer         bool                 `json:"has_prod_peer,omitempty"`
}

type kernelPackageView struct {
	Prod      []kernelPackageDeps `json:"prod,omitempty"`
	Test      []kernelPackageDeps `json:"test,omitempty"`
	ProdEdges []directEdge        `json:"prod_edges,omitempty"`
	TestEdges []directEdge        `json:"test_edges,omitempty"`
	Errors    []string            `json:"errors,omitempty"`
}

type kernelEvidenceDep struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	Repo         string   `json:"repo,omitempty"`
	Path         string   `json:"path"`
	Owner        string   `json:"owner"`
	Required     bool     `json:"required"`
	Status       string   `json:"status"`
	SHA256       string   `json:"sha256,omitempty"`
	ExpiresAt    string   `json:"expires_at,omitempty"`
	ExpiryStatus string   `json:"expiry_status,omitempty"`
	RequiredFor  []string `json:"required_for,omitempty"`
	Note         string   `json:"note,omitempty"`
}

type kernelGeneratedSource struct {
	Repo                      string        `json:"repo"`
	Path                      string        `json:"path"`
	SHA256                    string        `json:"sha256"`
	HeaderKind                string        `json:"header_kind"`
	SourceSHA256              string        `json:"source_sha256,omitempty"`
	SourceRef                 string        `json:"source_ref,omitempty"`
	SourceStatus              string        `json:"source_status,omitempty"`
	SourcePaths               []string      `json:"source_paths,omitempty"`
	SourceDigests             []namedDigest `json:"source_digests,omitempty"`
	VerificationStatus        string        `json:"verification_status"`
	VerifiedSourcePath        string        `json:"verified_source_path,omitempty"`
	RegeneratedSHA256         string        `json:"regenerated_sha256,omitempty"`
	RegeneratedCompilerSHA256 string        `json:"regenerated_compiler_sha256,omitempty"`
	Note                      string        `json:"note,omitempty"`
}

type helperLockModel struct {
	EmbedPath       string `json:"embed_path"`
	SHA256          string `json:"sha256"`
	Bytes           int64  `json:"bytes,omitempty"`
	ModelVersion    string `json:"model_version,omitempty"`
	BootstrapSHA256 string `json:"bootstrap_sha256,omitempty"`
}

type kernelHelperLock struct {
	Repo          string            `json:"repo"`
	Path          string            `json:"path"`
	Kind          string            `json:"kind,omitempty"`
	Installed     bool              `json:"installed"`
	SchemaVersion int               `json:"schema_version,omitempty"`
	SHA256        string            `json:"sha256,omitempty"`
	IndexSHA256   string            `json:"index_sha256,omitempty"`
	PackageCount  int               `json:"package_count,omitempty"`
	Packages      []helperLockPkg   `json:"packages,omitempty"`
	ModelCount    int               `json:"model_count,omitempty"`
	Models        []helperLockModel `json:"models,omitempty"`
	Error         string            `json:"error,omitempty"`
}

type promotionBlocker struct {
	RuleID  string `json:"rule_id"`
	Subject string `json:"subject"`
	Reason  string `json:"reason"`
	Detail  string `json:"detail,omitempty"`
}

type promotionVerdict struct {
	Allowed            bool               `json:"allowed"`
	EvaluatedAt        string             `json:"evaluated_at,omitempty"`
	EffectiveExpiresAt string             `json:"effective_expires_at,omitempty"`
	ExpectationName    string             `json:"expectation_name,omitempty"`
	ExpectationSHA256  string             `json:"expectation_sha256,omitempty"`
	SummaryRuleID      string             `json:"summary_rule_id"`
	SummaryReason      string             `json:"summary_reason"`
	BlockerCount       int                `json:"blocker_count"`
	Blockers           []promotionBlocker `json:"blockers,omitempty"`
	Violations         []edgeViolation    `json:"violations,omitempty"`
}

type kernelQualificationProfile struct {
	SchemaVersion         string                  `json:"schema_version"`
	ProfileName           string                  `json:"profile_name"`
	ScannedAt             string                  `json:"scanned_at,omitempty"`
	EvaluatedAt           string                  `json:"evaluated_at"`
	ExpiresAt             string                  `json:"expires_at,omitempty"`
	StructuralSHA256      string                  `json:"structural_sha256"`
	ComputedStructuralSHA string                  `json:"computed_structural_sha256,omitempty"`
	ClaimedComplete       bool                    `json:"claimed_complete,omitempty"`
	ScanOptions           scanOptions             `json:"scan_options"`
	Toolchain             toolchainInfo           `json:"toolchain"`
	CheckerPolicy         checkerPolicyIdentity   `json:"checker_policy"`
	PolicyPins            []measuredPolicyPin     `json:"policy_pins"`
	ExcludedPaths         []string                `json:"excluded_paths"`
	Repos                 []kernelRepoRecord      `json:"repos"`
	MissingRepos          []string                `json:"missing_repos,omitempty"`
	Modules               []kernelModuleRecord    `json:"modules"`
	ModuleEdges           []archEdge              `json:"module_edges,omitempty"`
	GoMinimums            map[string][]string     `json:"go_minimums"`
	Targets               []expandedTarget        `json:"targets"`
	PlannedUnavailable    []plannedTargetSpec     `json:"planned_unavailable,omitempty"`
	Packages              kernelPackageView       `json:"packages"`
	RuntimeHandoffs       []runtimeHandoff        `json:"runtime_handoffs,omitempty"`
	Evidence              []kernelEvidenceDep     `json:"evidence,omitempty"`
	ProtocolVersions      []protocolVersion       `json:"protocol_versions,omitempty"`
	GeneratedSources      []kernelGeneratedSource `json:"generated_sources,omitempty"`
	HelperLocks           []kernelHelperLock      `json:"helper_locks,omitempty"`
	AuthorityOwners       []string                `json:"authority_owners,omitempty"`
	VerificationCommands  []verificationCommand   `json:"verification_commands,omitempty"`
	CaseCounts            caseCounts              `json:"case_counts"`
	Promotion             *promotionVerdict       `json:"promotion,omitempty"`
}

func decodeStrictJSON(raw []byte, dst any) error {
	if _, err := decodeUniqueJSON(raw); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON token")
		}
		return fmt.Errorf("unexpected trailing content: %w", err)
	}
	return nil
}

func runCandidateComplete(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite candidate -complete", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var (
		complete        bool
		reposFlag       string
		specFlag        string
		expectationFlag string
		inFlag          string
		outFlag         string
		repoFlag        string
		faricFlag       string
		goWorkFlag      string
		goProxyFlag     string
		nowFlag         string
		expiresFlag     string
		noDeps          bool
		noGen           bool
		checkOnly       bool
		strict          bool
	)
	fs.BoolVar(&complete, "complete", false, "enable complete-candidate qualification mode")
	fs.StringVar(&reposFlag, "repos", "", "parent directory containing sibling checkouts")
	fs.StringVar(&specFlag, "spec", "", "path to kernel qualification spec JSON")
	fs.StringVar(&expectationFlag, "expectation", "", "path to external reviewed kernel expectation JSON")
	fs.StringVar(&inFlag, "in", "", "load and evaluate an existing kernel qualification profile JSON")
	fs.StringVar(&outFlag, "out", "", "write deterministic profile JSON atomically to this path (default: stdout)")
	fs.StringVar(&repoFlag, "repo", "", "path to Catena repository root")
	fs.StringVar(&faricFlag, "faric", "", "path to faric compiler binary for toolchain digest recording")
	fs.StringVar(&goWorkFlag, "gowork", "off", "GOWORK value passed to go list")
	fs.StringVar(&goProxyFlag, "goproxy", "off", "GOPROXY value passed to go list")
	fs.StringVar(&nowFlag, "now", "", "evaluation timestamp in RFC3339/RFC3339Nano (default: current UTC)")
	fs.StringVar(&expiresFlag, "expires", "", "optional profile expiry timestamp in RFC3339/RFC3339Nano")
	fs.BoolVar(&noDeps, "no-deps", false, "skip dependency expansion (blocks promotion)")
	fs.BoolVar(&noGen, "no-gen", false, "skip generated-source scan (blocks promotion)")
	fs.BoolVar(&checkOnly, "check", false, "evaluate profile against external expectation and Fari policy")
	fs.BoolVar(&strict, "strict", true, "accepted for compatibility; complete mode is always strict")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", fs.Args())
	}
	if !complete {
		return errors.New("-complete=false is not permitted; omit -complete for v1 partial development checks")
	}
	_ = strict

	evalTime := time.Now().UTC()
	if nowFlag != "" {
		t, err := time.Parse(time.RFC3339Nano, nowFlag)
		if err != nil {
			return fmt.Errorf("parse -now %q: %w", nowFlag, err)
		}
		evalTime = t.UTC()
	}
	var (
		expiresOverride    time.Time
		hasExpiresOverride bool
	)
	if expiresFlag != "" {
		t, err := time.Parse(time.RFC3339Nano, expiresFlag)
		if err != nil {
			return fmt.Errorf("parse -expires %q: %w", expiresFlag, err)
		}
		expiresOverride = t.UTC()
		hasExpiresOverride = true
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

	var (
		exp    *kernelExpectation
		expSHA string
	)
	if expectationFlag != "" {
		if err := guardExternalExpectationPath(expectationFlag, inFlag, outFlag, repoRoot); err != nil {
			return err
		}
		rawExp, err := os.ReadFile(expectationFlag)
		if err != nil {
			return fmt.Errorf("read expectation %s: %w", expectationFlag, err)
		}
		var e kernelExpectation
		if err := decodeStrictJSON(rawExp, &e); err != nil {
			return fmt.Errorf("decode expectation %s: %w", expectationFlag, err)
		}
		if err := validateKernelExpectation(&e); err != nil {
			return fmt.Errorf("invalid expectation %s: %w", expectationFlag, err)
		}
		exp = &e
		expSHA = sha256Hex(rawExp)
	} else if checkOnly {
		return errors.New("pass -expectation <path> when running -complete -check")
	}

	var (
		prof                     *kernelQualificationProfile
		inProcessVerifiedGen     map[string]bool
		fromInput                bool
		priorClaim               bool
		effectiveExpiresOverride string
	)
	if inFlag != "" {
		fromInput = true
		raw, err := os.ReadFile(inFlag)
		if err != nil {
			return fmt.Errorf("read profile %s: %w", inFlag, err)
		}
		var p kernelQualificationProfile
		if err := decodeStrictJSON(raw, &p); err != nil {
			return fmt.Errorf("decode profile %s: %w", inFlag, err)
		}
		if p.SchemaVersion != kernelProfileSchema {
			return fmt.Errorf("unsupported profile schema_version %q (want %q)", p.SchemaVersion, kernelProfileSchema)
		}
		priorClaim = p.ClaimedComplete || (p.Promotion != nil && p.Promotion.Allowed)
		if noDeps {
			p.ScanOptions.NoDeps = true
		}
		if noGen {
			p.ScanOptions.NoGen = true
		}
		// Preserve historical scan timestamp separately from actual evaluation time.
		if p.ScannedAt == "" && p.EvaluatedAt != "" {
			p.ScannedAt = p.EvaluatedAt
		}
		// Never overwrite loaded expires_at (preserving structural_sha256 and rejecting extension).
		if hasExpiresOverride {
			if p.ExpiresAt != "" {
				loadedExp, err := time.Parse(time.RFC3339Nano, p.ExpiresAt)
				if err != nil {
					return fmt.Errorf("cannot override malformed loaded profile expires_at %q with -expires %s", p.ExpiresAt, expiresFlag)
				}
				if expiresOverride.After(loadedExp) {
					return fmt.Errorf("cannot extend loaded profile expires_at %s to %s", loadedExp.UTC().Format(time.RFC3339Nano), expiresOverride.Format(time.RFC3339Nano))
				}
				if expiresOverride.Before(loadedExp) {
					effectiveExpiresOverride = expiresOverride.Format(time.RFC3339Nano)
				}
			} else {
				effectiveExpiresOverride = expiresOverride.Format(time.RFC3339Nano)
			}
		}
		prof = &p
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
		prof, inProcessVerifiedGen, err = buildKernelQualificationProfile(reposDir, repoRoot, &spec, goWorkFlag, goProxyFlag, faricFlag, noDeps, noGen, true, evalTime, expiresFlag)
		if err != nil {
			return err
		}
	}

	if exp != nil {
		verdict, err := evaluateKernelProfile(prof, exp, expSHA, evalTime, fromInput, priorClaim, inProcessVerifiedGen, effectiveExpiresOverride)
		if err != nil {
			return err
		}
		prof.EvaluatedAt = evalTime.UTC().Format(time.RFC3339Nano)
		prof.Promotion = verdict
	} else {
		prof.Promotion = &promotionVerdict{
			Allowed:            false,
			EffectiveExpiresAt: effectiveExpiresOverride,
			SummaryRuleID:      "unchecked",
			SummaryReason:      "profile scanned without external -expectation; promotion not evaluated",
		}
	}

	encoded, err := encodeCanonicalIndented(prof)
	if err != nil {
		return err
	}
	if outFlag != "" {
		if err := writeFileAtomic(outFlag, encoded, 0o644); err != nil {
			return err
		}
	} else {
		if _, err := stdout.Write(encoded); err != nil {
			return err
		}
	}

	if checkOnly && !prof.Promotion.Allowed {
		lines := make([]string, 0, len(prof.Promotion.Blockers))
		for _, b := range prof.Promotion.Blockers {
			if b.Detail != "" {
				lines = append(lines, fmt.Sprintf("[%s] %s: %s (%s)", b.RuleID, b.Subject, b.Reason, b.Detail))
			} else {
				lines = append(lines, fmt.Sprintf("[%s] %s: %s", b.RuleID, b.Subject, b.Reason))
			}
		}
		return fmt.Errorf("complete candidate check blocked with %d blocker(s):\n  %s", len(prof.Promotion.Blockers), strings.Join(lines, "\n  "))
	}
	return nil
}

func guardExternalExpectationPath(expPath, inPath, outPath, repoRoot string) error {
	absExp, err := filepath.Abs(expPath)
	if err != nil {
		return err
	}
	if inPath != "" {
		if absIn, err := filepath.Abs(inPath); err == nil && absIn == absExp {
			return fmt.Errorf("expectation %s must be separate from candidate profile %s", expPath, inPath)
		}
	}
	if outPath != "" {
		if absOut, err := filepath.Abs(outPath); err == nil && absOut == absExp {
			return fmt.Errorf("expectation %s must be separate from output profile %s", expPath, outPath)
		}
	}
	if err := guardProtectedOutput(expPath, repoRoot); err != nil {
		return fmt.Errorf("expectation must be held outside historical qualification records: %w", err)
	}
	return nil
}

func validateTargetList(required, optional []kernelTargetSpec) error {
	seen := map[string]bool{}
	check := func(t kernelTargetSpec, isReq bool) error {
		if strings.TrimSpace(t.Repo) == "" {
			return errors.New("target missing repo")
		}
		if strings.TrimSpace(t.Pattern) == "" {
			return fmt.Errorf("target in repo %s missing pattern", t.Repo)
		}
		ok, err := archpolicy.TryArchpolicyIsValidTargetLayer(t.Layer)
		if err != nil || !ok {
			return fmt.Errorf("target %s has unsupported layer %q (want pure_prod, provider, test, runtime)", formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern), t.Layer)
		}
		key := targetIdentityKey(t.Repo, t.ModuleDir, t.Layer, t.Pattern)
		if seen[key] {
			return fmt.Errorf("duplicate target identity: %s", formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern))
		}
		seen[key] = true
		if isReq && len(t.ExpectedPackages) == 0 {
			return fmt.Errorf("required target %s must declare at least one expected_packages entry", formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern))
		}
		if isReq && strings.TrimSpace(t.HandoffOwner) == "" {
			return fmt.Errorf("required target %s must declare handoff_owner", formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern))
		}
		return nil
	}
	for _, t := range required {
		if err := check(t, true); err != nil {
			return err
		}
	}
	for _, t := range optional {
		if err := check(t, false); err != nil {
			return err
		}
	}
	return nil
}

func validateEvidenceSpecs(lists ...[]evidenceSpec) error {
	seen := map[string]bool{}
	for _, list := range lists {
		for _, ev := range list {
			if strings.TrimSpace(ev.ID) == "" {
				return errors.New("evidence entry missing id")
			}
			if seen[ev.ID] {
				return fmt.Errorf("duplicate evidence id %q", ev.ID)
			}
			seen[ev.ID] = true
			if ev.Repo != "" {
				if err := validateCleanRepoRelPath(ev.Path); err != nil {
					return fmt.Errorf("evidence %s: %w", ev.ID, err)
				}
			}
			if ev.ExpectedSHA256 != "" && !isHexSHA256(ev.ExpectedSHA256) {
				return fmt.Errorf("evidence %s has invalid expected_sha256 %q", ev.ID, ev.ExpectedSHA256)
			}
		}
	}
	return nil
}

func validatePolicyPinSpecs(pins []policyPinSpec, requireMetadata bool) error {
	seen := map[string]bool{}
	for _, pp := range pins {
		if strings.TrimSpace(pp.ID) == "" {
			return errors.New("policy_pin missing id")
		}
		if seen[pp.ID] {
			return fmt.Errorf("duplicate policy_pin id %q", pp.ID)
		}
		seen[pp.ID] = true
		if requireMetadata {
			if strings.TrimSpace(pp.Kind) == "" || strings.TrimSpace(pp.Repo) == "" || strings.TrimSpace(pp.Owner) == "" {
				return fmt.Errorf("expected policy_pin %s must declare kind, repo, path, and owner", pp.ID)
			}
		}
		if pp.Repo != "" {
			if err := validateCleanRepoRelPath(pp.Path); err != nil {
				return fmt.Errorf("policy_pin %s: %w", pp.ID, err)
			}
			if pp.GeneratedPath != "" {
				if err := validateCleanRepoRelPath(pp.GeneratedPath); err != nil {
					return fmt.Errorf("policy_pin %s generated_path: %w", pp.ID, err)
				}
			}
		}
		for _, pair := range [][2]string{
			{"expected_sha256", pp.ExpectedSHA256},
			{"expected_generated_sha256", pp.ExpectedGeneratedSHA256},
			{"expected_interface_digest", pp.ExpectedInterfaceDigest},
			{"expected_plan_digest", pp.ExpectedPlanDigest},
		} {
			if pair[1] != "" && !isHexSHA256(pair[1]) {
				return fmt.Errorf("policy_pin %s has invalid %s %q", pp.ID, pair[0], pair[1])
			}
		}
	}
	return nil
}

func validateRuntimeHandoffSpecs(handoffs []runtimeHandoff) error {
	seen := map[string]bool{}
	for _, h := range handoffs {
		if strings.TrimSpace(h.ID) == "" {
			return errors.New("runtime_handoff missing id")
		}
		if seen[h.ID] {
			return fmt.Errorf("duplicate runtime_handoff id %q", h.ID)
		}
		seen[h.ID] = true
	}
	return nil
}

func validateKernelSpec(spec *kernelProfileSpec) error {
	if spec.SchemaVersion != kernelSpecSchema {
		return fmt.Errorf("unsupported schema_version %q (want %q)", spec.SchemaVersion, kernelSpecSchema)
	}
	if strings.TrimSpace(spec.ProfileName) == "" {
		return errors.New("missing profile_name")
	}
	if err := validateTargetList(spec.RequiredTargets, spec.OptionalTargets); err != nil {
		return err
	}
	if err := validateEvidenceSpecs(spec.Evidence); err != nil {
		return err
	}
	if err := validatePolicyPinSpecs(spec.PolicyPins, false); err != nil {
		return err
	}
	return validateRuntimeHandoffSpecs(spec.RuntimeHandoffs)
}

func validateKernelExpectation(exp *kernelExpectation) error {
	if exp.SchemaVersion != kernelExpectationSchema {
		return fmt.Errorf("unsupported schema_version %q (want %q)", exp.SchemaVersion, kernelExpectationSchema)
	}
	if strings.TrimSpace(exp.ProfileName) == "" {
		return errors.New("missing profile_name")
	}
	if err := validateTargetList(exp.RequiredTargets, exp.OptionalTargets); err != nil {
		return err
	}
	if err := validateEvidenceSpecs(exp.RequiredEvidence, exp.OptionalEvidence); err != nil {
		return err
	}
	for _, re := range exp.RequiredEvidence {
		if strings.TrimSpace(re.Kind) == "" || strings.TrimSpace(re.Owner) == "" {
			return fmt.Errorf("required_evidence %s must declare kind and owner", re.ID)
		}
	}
	if err := validatePolicyPinSpecs(exp.ExpectedPolicyPins, true); err != nil {
		return err
	}
	for _, pin := range exp.ExpectedModulePins {
		if strings.TrimSpace(pin.Module) == "" || strings.TrimSpace(pin.ExpectedVersion) == "" {
			return fmt.Errorf("expected_module_pins entry missing module or expected_version: %+v", pin)
		}
		if pin.AllowedReplace != "" {
			if _, _, ok := splitModuleAtVersion(pin.AllowedReplace); !ok {
				return fmt.Errorf("expected_module_pins %s has invalid allowed_replace %q (want non-local path@version)", pin.Module, pin.AllowedReplace)
			}
		}
	}
	seenGen := map[string]bool{}
	for _, eg := range exp.ExpectedGeneratedOutputs {
		if strings.TrimSpace(eg.Repo) == "" {
			return errors.New("expected_generated_outputs entry missing repo")
		}
		if err := validateCleanRepoRelPath(eg.Path); err != nil {
			return fmt.Errorf("expected_generated_outputs %s: %w", eg.Repo, err)
		}
		key := eg.Repo + "/" + eg.Path
		if seenGen[key] {
			return fmt.Errorf("duplicate expected_generated_outputs entry %q", key)
		}
		seenGen[key] = true
		if !isHexSHA256(eg.ExpectedSHA256) {
			return fmt.Errorf("expected_generated_outputs %s has invalid expected_sha256 %q", key, eg.ExpectedSHA256)
		}
		if !isHexSHA256(eg.ExpectedSourceSHA256) {
			return fmt.Errorf("expected_generated_outputs %s has invalid expected_source_sha256 %q", key, eg.ExpectedSourceSHA256)
		}
		for _, sp := range eg.SourcePaths {
			if err := validateCleanRepoRelPath(sp); err != nil {
				return fmt.Errorf("expected_generated_outputs %s source_path: %w", key, err)
			}
		}
	}
	if err := validateRuntimeHandoffSpecs(exp.RuntimeHandoffs); err != nil {
		return err
	}
	for _, re := range exp.RequiredEdges {
		if strings.TrimSpace(re.From) == "" || strings.TrimSpace(re.To) == "" {
			return fmt.Errorf("required_edge missing from/to: %+v", re)
		}
		switch re.Layer {
		case "module", "package", "test", "runtime":
		default:
			return fmt.Errorf("required_edge %s -> %s has invalid layer %q", re.From, re.To, re.Layer)
		}
	}
	return nil
}

func computeKernelProfileDigest(prof *kernelQualificationProfile) (string, error) {
	clone := *prof
	clone.ScannedAt = ""
	clone.EvaluatedAt = ""
	clone.StructuralSHA256 = ""
	clone.ComputedStructuralSHA = ""
	clone.Promotion = nil
	// Also normalize transient expiry_status which depends on EvaluatedAt.
	if len(prof.Evidence) > 0 {
		clone.Evidence = make([]kernelEvidenceDep, len(prof.Evidence))
		for i, e := range prof.Evidence {
			e.ExpiryStatus = ""
			clone.Evidence[i] = e
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(&clone); err != nil {
		return "", err
	}
	return sha256Hex(buf.Bytes()), nil
}

func encodeCanonicalIndented(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sortKernelProfile(prof *kernelQualificationProfile) {
	sort.Strings(prof.MissingRepos)
	sort.Strings(prof.AuthorityOwners)
	sort.Slice(prof.PolicyPins, func(i, j int) bool { return prof.PolicyPins[i].ID < prof.PolicyPins[j].ID })
	sort.Slice(prof.Repos, func(i, j int) bool { return prof.Repos[i].Name < prof.Repos[j].Name })
	sort.Slice(prof.Modules, func(i, j int) bool { return prof.Modules[i].GoModPath < prof.Modules[j].GoModPath })
	sort.Slice(prof.ModuleEdges, func(i, j int) bool {
		if prof.ModuleEdges[i].From != prof.ModuleEdges[j].From {
			return prof.ModuleEdges[i].From < prof.ModuleEdges[j].From
		}
		return prof.ModuleEdges[i].To < prof.ModuleEdges[j].To
	})
	sort.Slice(prof.Targets, func(i, j int) bool {
		return targetIdentityKey(prof.Targets[i].Repo, prof.Targets[i].ModuleDir, prof.Targets[i].Layer, prof.Targets[i].Pattern) <
			targetIdentityKey(prof.Targets[j].Repo, prof.Targets[j].ModuleDir, prof.Targets[j].Layer, prof.Targets[j].Pattern)
	})
	sort.Slice(prof.PlannedUnavailable, func(i, j int) bool {
		return targetIdentityKey(prof.PlannedUnavailable[i].Repo, prof.PlannedUnavailable[i].ModuleDir, prof.PlannedUnavailable[i].Layer, prof.PlannedUnavailable[i].Pattern) <
			targetIdentityKey(prof.PlannedUnavailable[j].Repo, prof.PlannedUnavailable[j].ModuleDir, prof.PlannedUnavailable[j].Layer, prof.PlannedUnavailable[j].Pattern)
	})
	sortPkg := func(s []kernelPackageDeps) {
		sort.Slice(s, func(i, j int) bool {
			if s[i].ImportPath != s[j].ImportPath {
				return s[i].ImportPath < s[j].ImportPath
			}
			if s[i].Layer != s[j].Layer {
				return s[i].Layer < s[j].Layer
			}
			return s[i].Pattern < s[j].Pattern
		})
	}
	sortPkg(prof.Packages.Prod)
	sortPkg(prof.Packages.Test)
	prof.Packages.ProdEdges = dedupeSortedDirectEdges(prof.Packages.ProdEdges)
	prof.Packages.TestEdges = dedupeSortedDirectEdges(prof.Packages.TestEdges)
	sort.Strings(prof.Packages.Errors)
	sort.Slice(prof.RuntimeHandoffs, func(i, j int) bool { return prof.RuntimeHandoffs[i].ID < prof.RuntimeHandoffs[j].ID })
	sort.Slice(prof.Evidence, func(i, j int) bool { return prof.Evidence[i].ID < prof.Evidence[j].ID })
	sort.Slice(prof.ProtocolVersions, func(i, j int) bool { return prof.ProtocolVersions[i].Protocol < prof.ProtocolVersions[j].Protocol })
	sort.Slice(prof.GeneratedSources, func(i, j int) bool {
		if prof.GeneratedSources[i].Repo != prof.GeneratedSources[j].Repo {
			return prof.GeneratedSources[i].Repo < prof.GeneratedSources[j].Repo
		}
		return prof.GeneratedSources[i].Path < prof.GeneratedSources[j].Path
	})
	sort.Slice(prof.HelperLocks, func(i, j int) bool {
		if prof.HelperLocks[i].Repo != prof.HelperLocks[j].Repo {
			return prof.HelperLocks[i].Repo < prof.HelperLocks[j].Repo
		}
		return prof.HelperLocks[i].Path < prof.HelperLocks[j].Path
	})
}
