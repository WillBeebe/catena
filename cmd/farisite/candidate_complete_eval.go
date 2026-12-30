package main

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

func evaluateKernelProfile(prof *kernelQualificationProfile, exp *kernelExpectation, expSHA string, evalTime time.Time, fromInput, priorClaim bool, inProcessVerifiedGen map[string]bool, expiresOverride string) (*promotionVerdict, error) {
	var blockers []promotionBlocker
	seenBlocker := map[string]bool{}
	addVerdict := func(gv archpolicy.GateVerdictF5, subject, detail string) {
		if gv.Allowed {
			return
		}
		key := gv.RuleId + "\x00" + subject + "\x00" + detail
		if seenBlocker[key] {
			return
		}
		seenBlocker[key] = true
		blockers = append(blockers, promotionBlocker{
			RuleID:  gv.RuleId,
			Subject: subject,
			Reason:  gv.Reason,
			Detail:  detail,
		})
	}
	addGate := func(kind, subject, detail string) error {
		gv, err := archpolicy.TryArchpolicyCheckGateCondition(kind, true)
		if err != nil {
			return fmt.Errorf("gate condition %q: %w", kind, err)
		}
		addVerdict(gv, subject, detail)
		return nil
	}

	// 1. Structural digest integrity check on loaded profiles.
	if fromInput {
		computed, err := computeKernelProfileDigest(prof)
		if err != nil {
			return nil, err
		}
		prof.ComputedStructuralSHA = computed
		if !isHexSHA256(prof.StructuralSHA256) || !strings.EqualFold(prof.StructuralSHA256, computed) {
			if err := addGate("structural_digest_mismatch", "profile", fmt.Sprintf("recorded=%s computed=%s", prof.StructuralSHA256, computed)); err != nil {
				return nil, err
			}
			if prof.StructuralSHA256 == "" && priorClaim {
				if err := addGate("forged_complete", "profile", "profile claims completeness without structural_sha256"); err != nil {
					return nil, err
				}
			}
		}
	}

	// 2. Scan options & profile expiry.
	if prof.ScanOptions.NoDeps {
		if err := addGate("skipped_expansion", "scan_options.no_deps", "-no-deps passed"); err != nil {
			return nil, err
		}
	}
	if prof.ScanOptions.NoGen {
		if err := addGate("skipped_gen_scan", "scan_options.no_gen", "-no-gen passed"); err != nil {
			return nil, err
		}
	}
	if prof.ScanOptions.GoWork != "" && prof.ScanOptions.GoWork != "off" {
		if err := addGate("gowork_enabled", "scan_options.gowork", "gowork="+prof.ScanOptions.GoWork); err != nil {
			return nil, err
		}
	}
	var (
		effectiveExp    time.Time
		hasEffectiveExp bool
		loadedExpValid  bool
	)
	if prof.ExpiresAt != "" {
		expT, err := time.Parse(time.RFC3339Nano, prof.ExpiresAt)
		if err != nil {
			if gerr := addGate("evidence_invalid_expiry", "profile.expires_at", prof.ExpiresAt); gerr != nil {
				return nil, gerr
			}
		} else {
			effectiveExp = expT.UTC()
			hasEffectiveExp = true
			loadedExpValid = true
		}
	}
	if expiresOverride != "" {
		ovT, err := time.Parse(time.RFC3339Nano, expiresOverride)
		if err != nil {
			if gerr := addGate("evidence_invalid_expiry", "profile.expires_override", expiresOverride); gerr != nil {
				return nil, gerr
			}
		} else {
			ovUTC := ovT.UTC()
			if prof.ExpiresAt != "" && !loadedExpValid {
				if gerr := addGate("forged_complete", "profile.expires_at", "cannot override malformed profile expires_at with "+ovUTC.Format(time.RFC3339Nano)); gerr != nil {
					return nil, gerr
				}
			} else if loadedExpValid && ovUTC.After(effectiveExp) {
				if gerr := addGate("forged_complete", "profile.expires_at", fmt.Sprintf("cannot extend expires_at %s to %s", effectiveExp.Format(time.RFC3339Nano), ovUTC.Format(time.RFC3339Nano))); gerr != nil {
					return nil, gerr
				}
			} else if !hasEffectiveExp || ovUTC.Before(effectiveExp) {
				effectiveExp = ovUTC
				hasEffectiveExp = true
			}
		}
	}
	effectiveExpStr := ""
	if hasEffectiveExp {
		effectiveExpStr = effectiveExp.Format(time.RFC3339Nano)
		ev := archpolicy.ArchpolicyCheckExpiry(true, evalTime.Unix(), int64(evalTime.Nanosecond()), effectiveExp.Unix(), int64(effectiveExp.Nanosecond()))
		if !ev.Allowed {
			if gerr := addGate("evidence_expired", "profile", fmt.Sprintf("evaluated_at=%s expires_at=%s", evalTime.UTC().Format(time.RFC3339Nano), effectiveExpStr)); gerr != nil {
				return nil, gerr
			}
		}
	}

	// 3. Repos: missing & clean/dirty state.
	reqRepos := toBoolSet(exp.RequiredRepos)
	for _, t := range exp.RequiredTargets {
		reqRepos[t.Repo] = true
	}
	optRepos := toBoolSet(exp.OptionalRepos)
	repoIdx := map[string]kernelRepoRecord{}
	dupRepo := map[string]bool{}
	for _, r := range prof.Repos {
		if _, exists := repoIdx[r.Name]; exists || dupRepo[r.Name] {
			dupRepo[r.Name] = true
			if err := addGate("duplicate_repo", r.Name, "appears more than once in profile repos"); err != nil {
				return nil, err
			}
			continue
		}
		repoIdx[r.Name] = r
	}
	for _, name := range sortedKeys(reqRepos) {
		if dupRepo[name] {
			continue
		}
		r, ok := repoIdx[name]
		if !ok {
			if err := addGate("missing_repo", name, "not present in profile repos"); err != nil {
				return nil, err
			}
			continue
		}
		if !r.Clean || r.DirtyCount > 0 {
			if err := addGate("dirty_source", name, fmt.Sprintf("dirty_count=%d clean=%v", r.DirtyCount, r.Clean)); err != nil {
				return nil, err
			}
		}
	}
	if exp.RequireCleanOptionalRepos {
		for _, name := range sortedKeys(optRepos) {
			if reqRepos[name] {
				continue
			}
			if r, ok := repoIdx[name]; ok && (!r.Clean || r.DirtyCount > 0) {
				if err := addGate("dirty_source", name, fmt.Sprintf("optional repo dirty_count=%d clean=%v", r.DirtyCount, r.Clean)); err != nil {
					return nil, err
				}
			}
		}
	}

	// 4. Modules: local replace, build list errors, checksums, pin expectations.
	excludedSet := map[string]bool{}
	for _, m := range exp.ExcludeModules {
		sl := filepath.ToSlash(m)
		excludedSet[sl] = true
		excludedSet[path.Clean(sl)] = true
	}
	seenMod := map[string]bool{}
	dupModPath := map[string]bool{}
	dupModScope := map[string]bool{}
	modByScope := map[string]kernelModuleRecord{}
	for _, m := range prof.Modules {
		modPathSlash := filepath.ToSlash(m.GoModPath)
		modPathClean := path.Clean(modPathSlash)
		if seenMod[modPathSlash] || seenMod[modPathClean] {
			dupModPath[modPathSlash] = true
			dupModPath[modPathClean] = true
			if err := addGate("duplicate_module", m.GoModPath, "appears more than once in profile modules"); err != nil {
				return nil, err
			}
		}
		seenMod[modPathSlash] = true
		seenMod[modPathClean] = true
		cleanModDir := path.Clean(filepath.ToSlash(m.ModuleDir))
		if cleanModDir == "." {
			cleanModDir = ""
		}
		scopeKey := m.Repo + "\x00" + cleanModDir
		if _, exists := modByScope[scopeKey]; exists || dupModScope[scopeKey] {
			dupModScope[scopeKey] = true
			delete(modByScope, scopeKey)
			if err := addGate("duplicate_module", m.GoModPath, fmt.Sprintf("duplicate module scope (%s, %q)", m.Repo, m.ModuleDir)); err != nil {
				return nil, err
			}
		} else if !excludedSet[modPathSlash] && !excludedSet[modPathClean] && !dupModPath[modPathClean] {
			modByScope[scopeKey] = m
		}
		if excludedSet[modPathSlash] || excludedSet[modPathClean] {
			continue
		}
		pinnedByMod := map[string][]modulePinExpectation{}
		for _, pin := range exp.ExpectedModulePins {
			if pin.Repo != "" && m.Repo != pin.Repo {
				continue
			}
			if pin.ModuleDir != "" && filepath.ToSlash(m.ModuleDir) != filepath.ToSlash(pin.ModuleDir) {
				continue
			}
			pinnedByMod[pin.Module] = append(pinnedByMod[pin.Module], pin)
		}
		emittedLocalReplace := false
		for _, rep := range m.Replaces {
			repStr := rep.New
			if rep.NewVersion != "" && !rep.Local {
				repStr = rep.New + "@" + rep.NewVersion
			}
			pins := pinnedByMod[rep.Old]
			if rep.Local {
				emittedLocalReplace = true
				gv, err := archpolicy.TryArchpolicyCheckModuleReplace(true, len(pins) > 0, false)
				if err != nil {
					return nil, err
				}
				addVerdict(gv, m.GoModPath, fmt.Sprintf("replace %s => %s", rep.Old, rep.New))
			}
			for _, pin := range pins {
				isReviewed := !rep.Local && pin.AllowedReplace != "" && repStr == pin.AllowedReplace
				gv, err := archpolicy.TryArchpolicyCheckModuleReplace(false, true, isReviewed)
				if err != nil {
					return nil, err
				}
				addVerdict(gv, m.GoModPath, fmt.Sprintf("%s replace => %s", pin.Module, repStr))
			}
		}
		for _, sm := range m.SelectedModules {
			if sm.Main {
				continue
			}
			_, _, repStr, isReplaced, isLocal := effectiveSelectedModule(sm)
			if isReplaced && isLocal && !emittedLocalReplace {
				emittedLocalReplace = true
				gv, err := archpolicy.TryArchpolicyCheckModuleReplace(true, len(pinnedByMod[sm.Path]) > 0, false)
				if err != nil {
					return nil, err
				}
				addVerdict(gv, m.GoModPath, fmt.Sprintf("replace %s => %s", sm.Path, repStr))
			}
		}
		if m.HasLocalReplace && !emittedLocalReplace {
			gv, err := archpolicy.TryArchpolicyCheckModuleReplace(true, false, false)
			if err != nil {
				return nil, err
			}
			addVerdict(gv, m.GoModPath, "has_local_replace=true")
		}
		if m.BuildListError != "" && reqRepos[m.Repo] {
			if err := addGate("build_list_error", m.GoModPath, m.BuildListError); err != nil {
				return nil, err
			}
		}
		if reqRepos[m.Repo] && !prof.ScanOptions.NoDeps && m.BuildListError == "" && !dupModPath[modPathClean] && !dupModScope[scopeKey] {
			if err := validateRequiredModuleSelection(m, exp.RequireModuleChecksums, addGate); err != nil {
				return nil, err
			}
		} else if exp.RequireModuleChecksums && reqRepos[m.Repo] {
			// Under Go 1.17+ pruned module graphs, go.sum records checksums for
			// modules present in go.mod (direct and indirect requires) and loaded
			// dependencies; unimported pruned transitive modules are omitted by go mod tidy.
			// Versioned replacements are checked against their effective path@version;
			// local filesystem replacements have no go.sum entry and are blocked above.
			reqSet := map[string]bool{}
			for _, req := range m.Requires {
				reqSet[req.Module] = true
			}
			for _, sm := range m.SelectedModules {
				if sm.Main {
					continue
				}
				effPath, effVer, _, isReplaced, isLocal := effectiveSelectedModule(sm)
				if isLocal || effVer == "" {
					continue
				}
				if (reqSet[sm.Path] || isReplaced) && sm.Checksum == "" && sm.GoModChecksum == "" {
					detail := effPath + "@" + effVer
					if isReplaced {
						detail += fmt.Sprintf(" (replaces %s@%s)", sm.Path, sm.Version)
					}
					if err := addGate("unresolved_module_checksum", m.GoModPath, detail); err != nil {
						return nil, err
					}
				}
			}
		}
		for _, pin := range exp.ExpectedModulePins {
			if pin.Repo != "" && m.Repo != pin.Repo {
				continue
			}
			if pin.ModuleDir != "" && filepath.ToSlash(m.ModuleDir) != filepath.ToSlash(pin.ModuleDir) {
				continue
			}
			for _, req := range m.Requires {
				if req.Module == pin.Module && req.Version != pin.ExpectedVersion {
					if err := addGate("pin_mismatch", m.GoModPath, fmt.Sprintf("%s declared=%s expected=%s", pin.Module, req.Version, pin.ExpectedVersion)); err != nil {
						return nil, err
					}
				}
			}
			for _, sm := range m.SelectedModules {
				if sm.Main || sm.Path != pin.Module {
					continue
				}
				if sm.Version != pin.ExpectedVersion {
					if err := addGate("pin_mismatch", m.GoModPath, fmt.Sprintf("%s selected=%s expected=%s", pin.Module, sm.Version, pin.ExpectedVersion)); err != nil {
						return nil, err
					}
				}
				effPath, effVer, repStr, isReplaced, isLocal := effectiveSelectedModule(sm)
				if isReplaced {
					isReviewed := !isLocal && pin.AllowedReplace != "" && repStr == pin.AllowedReplace
					gv, err := archpolicy.TryArchpolicyCheckModuleReplace(false, true, isReviewed)
					if err != nil {
						return nil, err
					}
					addVerdict(gv, m.GoModPath, fmt.Sprintf("%s replace => %s", pin.Module, repStr))
					wantPath, wantVer := pin.Module, pin.ExpectedVersion
					if isReviewed {
						wantPath, wantVer, _ = splitModuleAtVersion(pin.AllowedReplace)
					}
					if effPath != wantPath || effVer != wantVer {
						effDesc := effPath + "@" + effVer
						if isLocal || effVer == "" {
							effDesc = effPath + " (local replace)"
						}
						if err := addGate("pin_mismatch", m.GoModPath, fmt.Sprintf("%s effective=%s expected=%s@%s", pin.Module, effDesc, wantPath, wantVer)); err != nil {
							return nil, err
						}
					}
				}
			}
		}
	}

	// 5. Targets: duplicate identities, required coverage, missing modules, empty/error expansion, anti-downgrade.
	seenTgt := map[string]bool{}
	tgtIdx := map[string]expandedTarget{}
	for _, t := range prof.Targets {
		key := targetIdentityKey(t.Repo, t.ModuleDir, t.Layer, t.Pattern)
		label := formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern)
		if seenTgt[key] {
			if err := addGate("duplicate_target_identity", label, "appears more than once in profile"); err != nil {
				return nil, err
			}
			continue
		}
		seenTgt[key] = true
		tgtIdx[key] = t
	}
	for _, rt := range exp.RequiredTargets {
		key := targetIdentityKey(rt.Repo, rt.ModuleDir, rt.Layer, rt.Pattern)
		label := formatTargetIdentity(rt.Repo, rt.ModuleDir, rt.Layer, rt.Pattern)
		if len(rt.ExpectedPackages) == 0 {
			if err := addGate("empty_expansion", label, "expectation requires at least one expected package"); err != nil {
				return nil, err
			}
		}
		got, ok := tgtIdx[key]
		if !ok {
			if err := addGate("missing_target", label, "absent from profile targets"); err != nil {
				return nil, err
			}
			continue
		}
		if !got.Required {
			if err := addGate("forged_complete", label, "profile marked required target as optional"); err != nil {
				return nil, err
			}
		}
		if strings.TrimSpace(got.HandoffOwner) == "" {
			if err := addGate("missing_owner", label, "handoff_owner is empty"); err != nil {
				return nil, err
			}
		} else if strings.TrimSpace(rt.HandoffOwner) != "" && got.HandoffOwner != rt.HandoffOwner {
			if err := addGate("owner_mismatch", label, fmt.Sprintf("got=%s want=%s", got.HandoffOwner, rt.HandoffOwner)); err != nil {
				return nil, err
			}
		}
		switch got.Status {
		case "ok":
		case "missing_repo":
			if err := addGate("missing_repo", rt.Repo, "target "+label); err != nil {
				return nil, err
			}
		case "missing_module":
			if err := addGate("missing_module", label, got.Error); err != nil {
				return nil, err
			}
		case "empty":
			if err := addGate("empty_expansion", label, "expanded to zero packages"); err != nil {
				return nil, err
			}
		case "skipped":
			if err := addGate("skipped_expansion", label, "target expansion skipped"); err != nil {
				return nil, err
			}
		case "error":
			if err := addGate("expansion_error", label, got.Error); err != nil {
				return nil, err
			}
		default:
			if err := addGate("missing_target", label, "status="+got.Status+" "+got.Error); err != nil {
				return nil, err
			}
		}
		if got.Status == "ok" && len(got.ExpandedPackages) == 0 {
			if err := addGate("empty_expansion", label, "expanded_packages is empty"); err != nil {
				return nil, err
			}
		}
		if rt.Layer != "runtime" && got.Status != "missing_repo" && got.Status != "missing_module" {
			wantGoMod, validSpec := canonicalModuleGoModPath(rt.Repo, rt.ModuleDir)
			if !validSpec {
				if err := addGate("missing_module", label, fmt.Sprintf("invalid required module scope (repo=%q module_dir=%q)", rt.Repo, rt.ModuleDir)); err != nil {
					return nil, err
				}
			} else if excludedSet[wantGoMod] {
				if err := addGate("missing_module", label, fmt.Sprintf("required module %s is excluded", wantGoMod)); err != nil {
					return nil, err
				}
			} else {
				scopeKey := rt.Repo + "\x00" + filepath.ToSlash(rt.ModuleDir)
				if !dupModScope[scopeKey] && !dupModPath[wantGoMod] {
					m, hasMod := modByScope[scopeKey]
					if !hasMod {
						if err := addGate("missing_module", label, fmt.Sprintf("missing module record for %s", wantGoMod)); err != nil {
							return nil, err
						}
					} else if m.Repo != rt.Repo || m.ModuleDir != rt.ModuleDir || m.GoModPath != wantGoMod {
						if err := addGate("missing_module", label, fmt.Sprintf("module record for %s has non-canonical location (repo=%q module_dir=%q go_mod_path=%q)", wantGoMod, m.Repo, m.ModuleDir, m.GoModPath)); err != nil {
							return nil, err
						}
					} else if m.IsNested != (rt.ModuleDir != "") {
						if err := addGate("missing_module", label, fmt.Sprintf("module record %s has is_nested=%v for module_dir=%q", wantGoMod, m.IsNested, rt.ModuleDir)); err != nil {
							return nil, err
						}
					} else if m.Module == "" || strings.TrimSpace(m.Module) != m.Module || strings.ContainsAny(m.Module, " \t\r\n") {
						if err := addGate("missing_module", label, fmt.Sprintf("module record %s has missing or invalid module identity %q", wantGoMod, m.Module)); err != nil {
							return nil, err
						}
					} else {
						for _, sm := range m.SelectedModules {
							if sm.Main && sm.Path != m.Module {
								if err := addGate("missing_module", label, fmt.Sprintf("module record %s main selected module %q does not match %q", wantGoMod, sm.Path, m.Module)); err != nil {
									return nil, err
								}
							}
						}
						pkgsToCheck := append([]string{}, rt.ExpectedPackages...)
						if got.Status == "ok" {
							pkgsToCheck = append(pkgsToCheck, got.ExpandedPackages...)
						}
						for _, pkg := range pkgsToCheck {
							if pkg != m.Module && !strings.HasPrefix(pkg, m.Module+"/") {
								if err := addGate("missing_module", label, fmt.Sprintf("module record %s declares %q which does not match package %s", wantGoMod, m.Module, pkg)); err != nil {
									return nil, err
								}
							}
						}
					}
				}
			}
		}
		if got.Status == "ok" {
			missing := diffMissing(rt.ExpectedPackages, got.ExpandedPackages)
			for _, mp := range missing {
				if err := addGate("missing_expected_package", label, mp); err != nil {
					return nil, err
				}
			}
		}
	}

	// 6. Planned unavailable targets.
	for _, pt := range exp.PlannedUnavailable {
		label := formatTargetIdentity(pt.Repo, pt.ModuleDir, pt.Layer, pt.Pattern)
		if err := addGate("planned_unavailable", label, fmt.Sprintf("ticket=%s %s", pt.Ticket, pt.Reason)); err != nil {
			return nil, err
		}
	}

	// 7. Policy pins: verify checker identity, scanned checkout pins, and checkout-vs-checker parity independently.
	if prof.CheckerPolicy.Module != archpolicy.FariModule ||
		prof.CheckerPolicy.Edition != archpolicy.FariEdition ||
		!strings.EqualFold(prof.CheckerPolicy.SourceSHA256, archpolicy.FariSourceDigest) ||
		!strings.EqualFold(prof.CheckerPolicy.InterfaceDigest, archpolicy.FariInterfaceDigest) ||
		!strings.EqualFold(prof.CheckerPolicy.PlanDigest, archpolicy.FariPlanDigest) {
		if err := addGate("policy_pin_mismatch", "checker:archpolicy",
			fmt.Sprintf("profile checker_policy (src=%s iface=%s plan=%s) does not match running binary (src=%s iface=%s plan=%s)",
				prof.CheckerPolicy.SourceSHA256, prof.CheckerPolicy.InterfaceDigest, prof.CheckerPolicy.PlanDigest,
				archpolicy.FariSourceDigest, archpolicy.FariInterfaceDigest, archpolicy.FariPlanDigest)); err != nil {
			return nil, err
		}
	}
	pinIdx := map[string]measuredPolicyPin{}
	dupPin := map[string]bool{}
	for _, pp := range prof.PolicyPins {
		if strings.TrimSpace(pp.ID) == "" {
			if err := addGate("policy_pin_metadata_mismatch", "<empty>", "policy pin has empty id"); err != nil {
				return nil, err
			}
			continue
		}
		if _, exists := pinIdx[pp.ID]; exists || dupPin[pp.ID] {
			dupPin[pp.ID] = true
			if err := addGate("duplicate_policy_pin", pp.ID, "appears more than once in profile policy_pins"); err != nil {
				return nil, err
			}
			continue
		}
		pinIdx[pp.ID] = pp
	}
	for _, ep := range exp.ExpectedPolicyPins {
		if ep.ID == "archpolicy" {
			if ep.ExpectedSHA256 != "" && !strings.EqualFold(prof.CheckerPolicy.SourceSHA256, ep.ExpectedSHA256) {
				if err := addGate("policy_pin_mismatch", "checker:archpolicy", fmt.Sprintf("checker source_sha256 got=%s want=%s", prof.CheckerPolicy.SourceSHA256, ep.ExpectedSHA256)); err != nil {
					return nil, err
				}
			}
			if ep.ExpectedInterfaceDigest != "" && !strings.EqualFold(prof.CheckerPolicy.InterfaceDigest, ep.ExpectedInterfaceDigest) {
				if err := addGate("policy_pin_mismatch", "checker:archpolicy", fmt.Sprintf("checker interface_digest got=%s want=%s", prof.CheckerPolicy.InterfaceDigest, ep.ExpectedInterfaceDigest)); err != nil {
					return nil, err
				}
			}
			if ep.ExpectedPlanDigest != "" && !strings.EqualFold(prof.CheckerPolicy.PlanDigest, ep.ExpectedPlanDigest) {
				if err := addGate("policy_pin_mismatch", "checker:archpolicy", fmt.Sprintf("checker plan_digest got=%s want=%s", prof.CheckerPolicy.PlanDigest, ep.ExpectedPlanDigest)); err != nil {
					return nil, err
				}
			}
		}
		if dupPin[ep.ID] {
			continue
		}
		got, ok := pinIdx[ep.ID]
		if !ok || got.Status != "present" {
			st := "absent"
			if ok {
				st = "status=" + got.Status
			}
			if err := addGate("policy_pin_mismatch", ep.ID, "scanned checkout policy pin missing ("+st+")"); err != nil {
				return nil, err
			}
			continue
		}
		var metaDiffs []string
		if ep.Repo != "" && got.Repo != ep.Repo {
			metaDiffs = append(metaDiffs, fmt.Sprintf("repo got=%s want=%s", got.Repo, ep.Repo))
		}
		if ep.Path != "" && got.Path != ep.Path {
			metaDiffs = append(metaDiffs, fmt.Sprintf("path got=%s want=%s", got.Path, ep.Path))
		}
		if ep.Kind != "" && got.Kind != ep.Kind {
			metaDiffs = append(metaDiffs, fmt.Sprintf("kind got=%s want=%s", got.Kind, ep.Kind))
		}
		if ep.Owner != "" && got.Owner != ep.Owner {
			metaDiffs = append(metaDiffs, fmt.Sprintf("owner got=%s want=%s", got.Owner, ep.Owner))
		}
		if ep.GeneratedPath != "" && got.GeneratedPath != ep.GeneratedPath {
			metaDiffs = append(metaDiffs, fmt.Sprintf("generated_path got=%s want=%s", got.GeneratedPath, ep.GeneratedPath))
		}
		if len(metaDiffs) > 0 {
			if err := addGate("policy_pin_metadata_mismatch", ep.ID, strings.Join(metaDiffs, "; ")); err != nil {
				return nil, err
			}
		}
		if !isHexSHA256(got.SHA256) {
			if err := addGate("policy_pin_mismatch", ep.ID, "absent or malformed sha256="+got.SHA256); err != nil {
				return nil, err
			}
		} else if ep.ExpectedSHA256 != "" && !strings.EqualFold(got.SHA256, ep.ExpectedSHA256) {
			if err := addGate("policy_pin_mismatch", ep.ID, fmt.Sprintf("checkout sha256 got=%s want=%s", got.SHA256, ep.ExpectedSHA256)); err != nil {
				return nil, err
			}
		}
		if ep.GeneratedPath != "" || ep.ExpectedGeneratedSHA256 != "" || got.GeneratedPath != "" {
			if got.GeneratedStatus != "present" {
				if err := addGate("policy_pin_mismatch", ep.ID, "generated policy file status="+got.GeneratedStatus); err != nil {
					return nil, err
				}
			} else if !isHexSHA256(got.GeneratedSHA256) {
				if err := addGate("policy_pin_mismatch", ep.ID, "absent or malformed generated_sha256="+got.GeneratedSHA256); err != nil {
					return nil, err
				}
			} else if ep.ExpectedGeneratedSHA256 != "" && !strings.EqualFold(got.GeneratedSHA256, ep.ExpectedGeneratedSHA256) {
				if err := addGate("policy_pin_mismatch", ep.ID, fmt.Sprintf("checkout generated_sha256 got=%s want=%s", got.GeneratedSHA256, ep.ExpectedGeneratedSHA256)); err != nil {
					return nil, err
				}
			}
			if got.GeneratedSourceDigest != "" && isHexSHA256(got.SHA256) && !strings.EqualFold(got.GeneratedSourceDigest, got.SHA256) {
				if err := addGate("policy_pin_mismatch", ep.ID, fmt.Sprintf("generated FariSourceDigest=%s does not match source sha256=%s", got.GeneratedSourceDigest, got.SHA256)); err != nil {
					return nil, err
				}
			}
			if (ep.ID == "archpolicy" || ep.Kind == "archpolicy") && got.GeneratedStatus == "present" {
				if !isHexSHA256(got.GeneratedSourceDigest) || !isHexSHA256(got.InterfaceDigest) || !isHexSHA256(got.PlanDigest) {
					if err := addGate("policy_pin_mismatch", ep.ID, "scanned generated archpolicy missing FariSourceDigest/FariInterfaceDigest/FariPlanDigest"); err != nil {
						return nil, err
					}
				}
			}
		}
		if ep.ExpectedInterfaceDigest != "" && !strings.EqualFold(got.InterfaceDigest, ep.ExpectedInterfaceDigest) {
			if err := addGate("policy_pin_mismatch", ep.ID, fmt.Sprintf("checkout interface_digest got=%s want=%s", got.InterfaceDigest, ep.ExpectedInterfaceDigest)); err != nil {
				return nil, err
			}
		}
		if ep.ExpectedPlanDigest != "" && !strings.EqualFold(got.PlanDigest, ep.ExpectedPlanDigest) {
			if err := addGate("policy_pin_mismatch", ep.ID, fmt.Sprintf("checkout plan_digest got=%s want=%s", got.PlanDigest, ep.ExpectedPlanDigest)); err != nil {
				return nil, err
			}
		}
	}
	// Independently verify scanned Catena checkout archpolicy matches the running checker binary.
	_, hasCatenaRepo := repoIdx["catena"]
	_, hasArchPin := pinIdx["archpolicy"]
	if (reqRepos["catena"] || hasCatenaRepo || hasArchPin) && !dupPin["archpolicy"] {
		ap, ok := pinIdx["archpolicy"]
		if !ok || ap.Status != "present" || ap.GeneratedStatus != "present" {
			if err := addGate("policy_pin_mismatch", "checkout-vs-checker:archpolicy", "scanned catena checkout archpolicy source or generated file is missing"); err != nil {
				return nil, err
			}
		} else if !strings.EqualFold(ap.SHA256, archpolicy.FariSourceDigest) ||
			!strings.EqualFold(ap.InterfaceDigest, archpolicy.FariInterfaceDigest) ||
			!strings.EqualFold(ap.PlanDigest, archpolicy.FariPlanDigest) {
			if err := addGate("policy_pin_mismatch", "checkout-vs-checker:archpolicy",
				fmt.Sprintf("scanned checkout (src=%s iface=%s plan=%s) differs from running checker (src=%s iface=%s plan=%s)",
					ap.SHA256, ap.InterfaceDigest, ap.PlanDigest,
					archpolicy.FariSourceDigest, archpolicy.FariInterfaceDigest, archpolicy.FariPlanDigest)); err != nil {
				return nil, err
			}
		}
	}

	// 8. Evidence: unique IDs, exact reviewed metadata, digest presence/match, anti-optional-downgrade, exact-instant expiry.
	evIdx := map[string]int{}
	dupEv := map[string]bool{}
	for i, e := range prof.Evidence {
		if strings.TrimSpace(e.ID) == "" {
			if err := addGate("evidence_metadata_mismatch", "<empty>", "evidence entry has empty id"); err != nil {
				return nil, err
			}
			continue
		}
		if _, exists := evIdx[e.ID]; exists || dupEv[e.ID] {
			dupEv[e.ID] = true
			if err := addGate("duplicate_evidence_id", e.ID, "appears more than once in profile evidence"); err != nil {
				return nil, err
			}
			continue
		}
		evIdx[e.ID] = i
	}
	for i := range prof.Evidence {
		e := &prof.Evidence[i]
		if e.ExpiresAt == "" {
			e.ExpiryStatus = "no_expiry"
			continue
		}
		expT, err := time.Parse(time.RFC3339Nano, e.ExpiresAt)
		if err != nil {
			e.ExpiryStatus = "invalid"
			continue
		}
		ev := archpolicy.ArchpolicyCheckExpiry(true, evalTime.Unix(), int64(evalTime.Nanosecond()), expT.UTC().Unix(), int64(expT.UTC().Nanosecond()))
		if !ev.Allowed {
			e.ExpiryStatus = "expired"
		} else {
			e.ExpiryStatus = "valid"
		}
	}
	for _, re := range exp.RequiredEvidence {
		if dupEv[re.ID] {
			continue
		}
		idx, ok := evIdx[re.ID]
		if !ok {
			if err := addGate("evidence_missing", re.ID, "absent from profile evidence"); err != nil {
				return nil, err
			}
			continue
		}
		got := prof.Evidence[idx]
		if !got.Required {
			if err := addGate("forged_complete", "evidence:"+re.ID, "profile marked required evidence optional"); err != nil {
				return nil, err
			}
		}
		var evDiffs []string
		locationSubstituted := false
		if got.Repo != re.Repo {
			evDiffs = append(evDiffs, fmt.Sprintf("repo got=%s want=%s", got.Repo, re.Repo))
			locationSubstituted = true
		}
		if got.Path != re.Path {
			evDiffs = append(evDiffs, fmt.Sprintf("path got=%s want=%s", got.Path, re.Path))
			locationSubstituted = true
		}
		if got.Kind != re.Kind {
			evDiffs = append(evDiffs, fmt.Sprintf("kind got=%s want=%s", got.Kind, re.Kind))
		}
		if got.Owner != re.Owner {
			evDiffs = append(evDiffs, fmt.Sprintf("owner got=%s want=%s", got.Owner, re.Owner))
		}
		gotRF := sortedCopy(got.RequiredFor)
		wantRF := sortedCopy(re.RequiredFor)
		if !slices.Equal(gotRF, wantRF) {
			evDiffs = append(evDiffs, fmt.Sprintf("required_for got=%v want=%v", gotRF, wantRF))
		}
		if len(evDiffs) > 0 {
			if err := addGate("evidence_metadata_mismatch", re.ID, strings.Join(evDiffs, "; ")); err != nil {
				return nil, err
			}
			if locationSubstituted {
				if err := addGate("evidence_missing", re.ID, fmt.Sprintf("reviewed location %s/%s was not measured", re.Repo, re.Path)); err != nil {
					return nil, err
				}
			}
		}
		if got.Status != "present" {
			if err := addGate("evidence_missing", re.ID, "status="+got.Status); err != nil {
				return nil, err
			}
		} else {
			if !isHexSHA256(got.SHA256) {
				if err := addGate("evidence_digest_mismatch", re.ID, "absent or malformed sha256="+got.SHA256); err != nil {
					return nil, err
				}
			} else if re.ExpectedSHA256 != "" && !strings.EqualFold(got.SHA256, re.ExpectedSHA256) {
				if err := addGate("evidence_digest_mismatch", re.ID, fmt.Sprintf("sha256 got=%s want=%s", got.SHA256, re.ExpectedSHA256)); err != nil {
					return nil, err
				}
			}
		}
		// Check expiry from BOTH profile and expectation (profile cannot strip or extend expectation's expiry!).
		expiryToCheck := got.ExpiresAt
		if re.ExpiresAt != "" {
			if got.ExpiresAt == "" {
				if err := addGate("forged_complete", "evidence:"+re.ID, "profile stripped expectation expires_at "+re.ExpiresAt); err != nil {
					return nil, err
				}
				expiryToCheck = re.ExpiresAt
			} else if tGot, e1 := time.Parse(time.RFC3339Nano, got.ExpiresAt); e1 == nil {
				if tExp, e2 := time.Parse(time.RFC3339Nano, re.ExpiresAt); e2 == nil && tGot.After(tExp) {
					if err := addGate("forged_complete", "evidence:"+re.ID, fmt.Sprintf("profile extended expires_at %s beyond %s", got.ExpiresAt, re.ExpiresAt)); err != nil {
						return nil, err
					}
					expiryToCheck = re.ExpiresAt
				}
			}
		}
		if expiryToCheck != "" {
			expT, err := time.Parse(time.RFC3339Nano, expiryToCheck)
			if err != nil {
				if gerr := addGate("evidence_invalid_expiry", re.ID, expiryToCheck); gerr != nil {
					return nil, gerr
				}
			} else {
				ev := archpolicy.ArchpolicyCheckExpiry(true, evalTime.Unix(), int64(evalTime.Nanosecond()), expT.UTC().Unix(), int64(expT.UTC().Nanosecond()))
				if !ev.Allowed {
					if gerr := addGate("evidence_expired", re.ID, fmt.Sprintf("evaluated_at=%s expires_at=%s", evalTime.UTC().Format(time.RFC3339Nano), expT.UTC().Format(time.RFC3339Nano))); gerr != nil {
						return nil, gerr
					}
				}
			}
		}
	}

	// 9. Generated source verification: never trust profile verification_status labels.
	// Accept a generated output only when bound to a reviewed expected_generated_outputs
	// digest pair (output + matched source) or verified byte-identically in-process
	// during the current live scan (never across -in).
	genIdx := map[string]kernelGeneratedSource{}
	dupGen := map[string]bool{}
	for _, gs := range prof.GeneratedSources {
		fullPath := gs.Repo + "/" + gs.Path
		if strings.TrimSpace(gs.Repo) == "" || validateCleanRepoRelPath(gs.Path) != nil {
			if err := addGate("unverified_generated", fullPath, "invalid generated source repo or path"); err != nil {
				return nil, err
			}
			continue
		}
		if _, exists := genIdx[fullPath]; exists || dupGen[fullPath] {
			dupGen[fullPath] = true
			if err := addGate("unverified_generated", fullPath, "duplicate generated source entry in profile"); err != nil {
				return nil, err
			}
			continue
		}
		genIdx[fullPath] = gs
	}
	expGenIdx := map[string]expectedGeneratedOutput{}
	for _, eg := range exp.ExpectedGeneratedOutputs {
		key := eg.Repo + "/" + eg.Path
		expGenIdx[key] = eg
		if dupGen[key] {
			continue
		}
		gs, ok := genIdx[key]
		if !ok {
			if err := addGate("unverified_generated", key, "missing expected generated output"); err != nil {
				return nil, err
			}
			continue
		}
		var diffs []string
		if gs.SourceStatus != "matched" {
			diffs = append(diffs, fmt.Sprintf("source_status=%s (want matched)", gs.SourceStatus))
		}
		if !isHexSHA256(gs.SHA256) || !strings.EqualFold(gs.SHA256, eg.ExpectedSHA256) {
			diffs = append(diffs, fmt.Sprintf("sha256 got=%s want=%s", gs.SHA256, eg.ExpectedSHA256))
		}
		if !isHexSHA256(gs.SourceSHA256) || !strings.EqualFold(gs.SourceSHA256, eg.ExpectedSourceSHA256) {
			diffs = append(diffs, fmt.Sprintf("source_sha256 got=%s want=%s", gs.SourceSHA256, eg.ExpectedSourceSHA256))
		}
		if len(eg.SourcePaths) > 0 {
			gotSP := sortedCopy(gs.SourcePaths)
			wantSP := sortedCopy(eg.SourcePaths)
			if !slices.Equal(gotSP, wantSP) {
				diffs = append(diffs, fmt.Sprintf("source_paths got=%v want=%v", gotSP, wantSP))
			}
		}
		if len(diffs) > 0 {
			if err := addGate("unverified_generated", key, strings.Join(diffs, "; ")); err != nil {
				return nil, err
			}
		}
	}
	for _, gs := range prof.GeneratedSources {
		if !reqRepos[gs.Repo] {
			continue
		}
		fullPath := gs.Repo + "/" + gs.Path
		if isUnderExcludedModule(fullPath, excludedSet) || dupGen[fullPath] {
			continue
		}
		if _, pinned := expGenIdx[fullPath]; pinned {
			continue
		}
		liveVerified := !fromInput &&
			inProcessVerifiedGen[fullPath] &&
			gs.VerificationStatus == "verified_regenerated" &&
			gs.SourceStatus == "matched" &&
			isHexSHA256(gs.SHA256) &&
			isHexSHA256(gs.RegeneratedSHA256) &&
			strings.EqualFold(gs.SHA256, gs.RegeneratedSHA256) &&
			isHexSHA256(gs.RegeneratedCompilerSHA256) &&
			strings.EqualFold(gs.RegeneratedCompilerSHA256, prof.Toolchain.CompilerSHA256)
		if liveVerified {
			continue
		}
		detail := fmt.Sprintf("kind=%s status=%s %s", gs.HeaderKind, gs.VerificationStatus, strings.TrimSpace(gs.Note))
		if fromInput {
			detail = fmt.Sprintf("kind=%s status=%s loaded profile cannot self-attest unpinned generated output without expected_generated_outputs digest", gs.HeaderKind, gs.VerificationStatus)
		}
		if err := addGate("unverified_generated", fullPath, strings.TrimSpace(detail)); err != nil {
			return nil, err
		}
	}

	// 10. Architecture boundary rules (module, package, test, runtime, stdlib, direct imports) + required edge observation.
	var violations []edgeViolation
	wb := newWitnessGraphBuilder()
	directProd := map[string]bool{}
	directTest := map[string]bool{}
	for _, e := range prof.Packages.ProdEdges {
		wb.addProdEdge(e)
		directProd[e.From+"\x00"+e.To] = true
	}
	for _, p := range prof.Packages.Prod {
		wb.recordOwner(p.ImportPath, p.OwnerModule, p.AuditedRootModule)
		for _, e := range p.DirectEdges {
			wb.addProdEdge(e)
			directProd[e.From+"\x00"+e.To] = true
		}
		for _, d := range p.DirectImports {
			wb.addProdEdge(directEdge{From: p.ImportPath, To: d, Kind: "prod"})
			directProd[p.ImportPath+"\x00"+d] = true
		}
	}
	for _, e := range prof.Packages.TestEdges {
		wb.addTestEdge(e)
		directTest[e.From+"\x00"+e.To] = true
	}
	for _, p := range prof.Packages.Test {
		wb.recordOwner(p.ImportPath, p.OwnerModule, p.AuditedRootModule)
		for _, e := range p.DirectEdges {
			wb.addTestEdge(e)
			directTest[e.From+"\x00"+e.To] = true
		}
		for _, d := range p.DirectImports {
			wb.addTestEdge(directEdge{From: p.ImportPath, To: d, Kind: "prod"})
			directTest[p.ImportPath+"\x00"+d] = true
		}
		for _, d := range p.TestDirectImports {
			wb.addTestEdge(directEdge{From: p.ImportPath, To: d, Kind: "test"})
			directTest[p.ImportPath+"\x00"+d] = true
		}
	}
	wg := wb.build()

	seenEdge := map[string]bool{}
	observedEdges := map[string]bool{}
	recordObserved := func(layer, from, to string) {
		observedEdges[layer+"\x00"+from+"\x00"+to] = true
	}
	checkEdge := func(layer, from, to, via string, isDirect bool, fromMod, toMod string) error {
		recordObserved(layer, from, to)
		key := layer + "\x00" + from + "\x00" + to + "\x00" + fromMod + "\x00" + toMod
		if isDirect {
			key += "\x00d"
		}
		if seenEdge[key] {
			return nil
		}
		seenEdge[key] = true
		v, err := checkProfileEdge(layer, isDirect, fromMod, from, toMod, to)
		if err != nil {
			return err
		}
		if !v.Allowed {
			ev := edgeViolation{
				RuleID:            v.RuleId,
				Layer:             layer,
				From:              from,
				To:                to,
				Via:               via,
				Reason:            v.Reason,
				Message:           fmt.Sprintf("[%s] %s -> %s (%s): %s", layer, from, to, v.RuleId, v.Reason),
				AuditedRootModule: wg.rootByPkg[from],
				OwnerModule:       wg.ownerByPkg[to],
				Witness:           wg.witnessFor(layer, from, to),
			}
			violations = append(violations, ev)
			if err := addGate("arch_violation", ev.Message, v.RuleId); err != nil {
				return err
			}
		}
		return nil
	}
	seenDirect := map[string]bool{}
	checkDirect := func(layer, from, to, via string) error {
		recordObserved(layer, from, to)
		key := layer + "\x00" + from + "\x00" + to
		if seenDirect[key] {
			return nil
		}
		seenDirect[key] = true
		if len(from) > 512 || len(to) > 512 {
			return nil
		}
		v, err := archpolicy.TryArchpolicyCheckDirectImport(layer, from, to)
		if err != nil {
			return err
		}
		if !v.Allowed {
			ev := edgeViolation{
				RuleID:  v.RuleId,
				Layer:   layer,
				From:    from,
				To:      to,
				Via:     via,
				Reason:  v.Reason,
				Message: fmt.Sprintf("[%s:direct] %s -> %s (%s): %s", layer, from, to, v.RuleId, v.Reason),
			}
			violations = append(violations, ev)
			if err := addGate("arch_violation", ev.Message, v.RuleId); err != nil {
				return err
			}
		}
		return nil
	}

	for _, m := range prof.Modules {
		sl := filepath.ToSlash(m.GoModPath)
		if excludedSet[sl] || excludedSet[path.Clean(sl)] {
			continue
		}
		for _, req := range m.Requires {
			if err := checkEdge("module", m.Module, req.Module, m.GoModPath, !req.Indirect, m.Module, req.Module); err != nil {
				return nil, err
			}
		}
		for _, rep := range m.Replaces {
			if !rep.Local && rep.New != "" && rep.New != rep.Old {
				if err := checkEdge("module", m.Module, rep.New, m.GoModPath+" (replace "+rep.Old+")", true, m.Module, rep.New); err != nil {
					return nil, err
				}
			}
		}
		for _, sm := range m.SelectedModules {
			if sm.Main {
				continue
			}
			effPath, _, _, isReplaced, isLocal := effectiveSelectedModule(sm)
			if isReplaced && !isLocal && effPath != "" && effPath != sm.Path {
				if err := checkEdge("module", m.Module, effPath, m.GoModPath+" (replace "+sm.Path+")", true, m.Module, effPath); err != nil {
					return nil, err
				}
				continue
			}
			recordObserved("module", m.Module, sm.Path)
		}
	}
	for _, e := range prof.ModuleEdges {
		layer := e.Layer
		if layer == "" {
			layer = "module"
		}
		isDirect := !e.Indirect && layer != "reachable"
		fromMod, toMod := "", ""
		if layer == "module" {
			fromMod, toMod = e.From, e.To
		}
		if err := checkEdge(layer, e.From, e.To, e.Via, isDirect, fromMod, toMod); err != nil {
			return nil, err
		}
	}
	prodDepsByPeer := map[string]map[string]bool{}
	prodStdByPeer := map[string]map[string]bool{}
	prodClosureByPkg := map[string]bool{}
	seenPkgReplace := map[string]bool{}
	checkPkgOwnershipViolations := func(p kernelPackageDeps, via string) error {
		for _, v := range p.OwnershipViolations {
			switch v.Kind {
			case "module_replace":
				modPath := v.Package
				if len(v.Owners) > 0 && v.Owners[0] != "" {
					modPath = v.Owners[0]
				}
				repStr := v.ReplacePath
				if !v.ReplaceLocal && v.ReplaceVersion != "" {
					repStr = v.ReplacePath + "@" + v.ReplaceVersion
				}
				key := modPath + "\x00" + repStr
				if seenPkgReplace[key] {
					continue
				}
				seenPkgReplace[key] = true
				var pins []modulePinExpectation
				for _, pin := range exp.ExpectedModulePins {
					if pin.Module != modPath {
						continue
					}
					if pin.Repo != "" && p.Repo != pin.Repo {
						continue
					}
					if pin.ModuleDir != "" && filepath.ToSlash(p.ModuleDir) != filepath.ToSlash(pin.ModuleDir) {
						continue
					}
					pins = append(pins, pin)
				}
				isReviewed := false
				if !v.ReplaceLocal {
					for _, pin := range pins {
						if pin.AllowedReplace != "" && repStr == pin.AllowedReplace {
							isReviewed = true
							break
						}
					}
				}
				gv, err := archpolicy.TryArchpolicyCheckModuleReplace(v.ReplaceLocal, len(pins) > 0, isReviewed)
				if err != nil {
					return err
				}
				addVerdict(gv, via, v.Detail)
			case "unexpanded_pattern":
				if err := addGate("empty_expansion", via, v.Detail); err != nil {
					return err
				}
			default:
				if err := addGate("expansion_error", via, v.Kind+": "+v.Detail); err != nil {
					return err
				}
			}
		}
		return nil
	}

	for _, p := range prof.Packages.Prod {
		peerKey := p.Repo + "\x00" + filepath.ToSlash(p.ModuleDir) + "\x00" + p.ImportPath
		prodClosureByPkg[p.Repo+"\x00"+filepath.ToSlash(p.ModuleDir)+"\x00"+p.Layer+"\x00"+p.Pattern+"\x00"+p.ImportPath] = true
		via := formatTargetIdentity(p.Repo, p.ModuleDir, p.Layer, p.Pattern)
		if err := checkPkgOwnershipViolations(p, via); err != nil {
			return nil, err
		}
		dset := toBoolSet(p.Deps)
		sset := toBoolSet(p.SensitiveStdlibDeps)
		if prevDeps, exists := prodDepsByPeer[peerKey]; !exists {
			prodDepsByPeer[peerKey] = dset
			prodStdByPeer[peerKey] = sset
		} else if !boolSetEqual(prevDeps, dset) || !boolSetEqual(prodStdByPeer[peerKey], sset) {
			if err := addGate("forged_complete", via, fmt.Sprintf("conflicting prod closures for %s", p.ImportPath)); err != nil {
				return nil, err
			}
			// Retain only the intersection so a test dep is exempted only when present in every prod record.
			prodDepsByPeer[peerKey] = intersectBoolSets(prevDeps, dset)
			prodStdByPeer[peerKey] = intersectBoolSets(prodStdByPeer[peerKey], sset)
		}
		for _, d := range p.Deps {
			if err := checkEdge("package", p.ImportPath, d, via, directProd[p.ImportPath+"\x00"+d], p.OwnerModule, wg.ownerByPkg[d]); err != nil {
				return nil, err
			}
		}
		for _, d := range p.SensitiveStdlibDeps {
			if err := checkEdge("package", p.ImportPath, d, via, directProd[p.ImportPath+"\x00"+d], p.OwnerModule, ""); err != nil {
				return nil, err
			}
		}
		for _, d := range p.DirectImports {
			if err := checkDirect("package", p.ImportPath, d, via); err != nil {
				return nil, err
			}
		}
	}
	testClosureByPkg := map[string]bool{}
	for _, p := range prof.Packages.Test {
		peerKey := p.Repo + "\x00" + filepath.ToSlash(p.ModuleDir) + "\x00" + p.ImportPath
		testClosureByPkg[p.Repo+"\x00"+filepath.ToSlash(p.ModuleDir)+"\x00"+p.Pattern+"\x00"+p.ImportPath] = true
		via := formatTargetIdentity(p.Repo, p.ModuleDir, p.Layer, p.Pattern)
		if err := checkPkgOwnershipViolations(p, via); err != nil {
			return nil, err
		}
		bdeps, hasPeer := prodDepsByPeer[peerKey]
		bstd := prodStdByPeer[peerKey]
		var deps, stds []string
		if p.HasProdPeer && hasPeer {
			// Derive test-only deltas from actual prod closure; never trust recorded deltas blindly.
			derivedDeps := diffExcludingSet(p.Deps, bdeps)
			derivedStds := diffExcludingSet(p.SensitiveStdlibDeps, bstd)
			recDeps := sortedCopy(p.TestOnlyDeps)
			recStds := sortedCopy(p.TestOnlyStdlibDeps)
			if !slices.Equal(recDeps, derivedDeps) {
				if err := addGate("forged_complete", via, fmt.Sprintf("test package %s test_only_deps does not match deps minus prod closure (recorded=%d derived=%d)", p.ImportPath, len(recDeps), len(derivedDeps))); err != nil {
					return nil, err
				}
			}
			if !slices.Equal(recStds, derivedStds) {
				if err := addGate("forged_complete", via, fmt.Sprintf("test package %s test_only_stdlib_deps does not match sensitive_stdlib_deps minus prod closure (recorded=%d derived=%d)", p.ImportPath, len(recStds), len(derivedStds))); err != nil {
					return nil, err
				}
			}
			deps = unionSorted(derivedDeps, p.TestOnlyDeps)
			stds = unionSorted(derivedStds, p.TestOnlyStdlibDeps)
			for _, d := range p.Deps {
				if bdeps[d] {
					recordObserved("test", p.ImportPath, d)
				}
			}
		} else {
			if p.HasProdPeer {
				if err := addGate("forged_complete", via, fmt.Sprintf("test package %s sets has_prod_peer=true without a matching prod closure", p.ImportPath)); err != nil {
					return nil, err
				}
			}
			deps = unionSorted(p.Deps, p.TestOnlyDeps)
			stds = unionSorted(p.SensitiveStdlibDeps, p.TestOnlyStdlibDeps)
		}
		for _, d := range deps {
			toMod := wg.ownerByPkg[d]
			if toMod == "" && p.OwnerModule != "" && d == p.ImportPath+"_test" {
				toMod = p.OwnerModule
			}
			if err := checkEdge("test", p.ImportPath, d, via, directTest[p.ImportPath+"\x00"+d], p.OwnerModule, toMod); err != nil {
				return nil, err
			}
		}
		for _, d := range stds {
			if err := checkEdge("test", p.ImportPath, d, via, directTest[p.ImportPath+"\x00"+d], p.OwnerModule, ""); err != nil {
				return nil, err
			}
		}
	}
	if !prof.ScanOptions.NoDeps {
		for _, rt := range exp.RequiredTargets {
			if rt.Layer == "runtime" {
				continue
			}
			got, ok := tgtIdx[targetIdentityKey(rt.Repo, rt.ModuleDir, rt.Layer, rt.Pattern)]
			if !ok || got.Status != "ok" {
				continue
			}
			label := formatTargetIdentity(rt.Repo, rt.ModuleDir, rt.Layer, rt.Pattern)
			for _, pkg := range got.ExpandedPackages {
				if rt.Layer == "test" {
					if !testClosureByPkg[rt.Repo+"\x00"+filepath.ToSlash(rt.ModuleDir)+"\x00"+rt.Pattern+"\x00"+pkg] {
						if err := addGate("missing_package_closure", label, "missing test closure for "+pkg); err != nil {
							return nil, err
						}
					}
				} else {
					if !prodClosureByPkg[rt.Repo+"\x00"+filepath.ToSlash(rt.ModuleDir)+"\x00"+rt.Layer+"\x00"+rt.Pattern+"\x00"+pkg] {
						if err := addGate("missing_package_closure", label, "missing prod closure for "+pkg); err != nil {
							return nil, err
						}
					}
				}
			}
		}
	}
	handoffIdx := map[string]runtimeHandoff{}
	dupHandoff := map[string]bool{}
	for _, h := range prof.RuntimeHandoffs {
		if _, exists := handoffIdx[h.ID]; exists || dupHandoff[h.ID] {
			dupHandoff[h.ID] = true
			if err := addGate("duplicate_runtime_handoff", h.ID, "appears more than once in profile runtime_handoffs"); err != nil {
				return nil, err
			}
			continue
		}
		handoffIdx[h.ID] = h
		if strings.TrimSpace(h.DecisionOwner) == "" {
			if err := addGate("missing_owner", "runtime_handoff:"+h.ID, "decision_owner is empty"); err != nil {
				return nil, err
			}
		}
		recordObserved("runtime", h.From, h.To)
		hv, herr := checkRuntimeHandoffViaFari(h)
		if herr != nil {
			return nil, herr
		}
		if !hv.Allowed {
			ev := edgeViolation{
				RuleID:  hv.RuleId,
				Layer:   "runtime",
				From:    h.From,
				To:      h.To,
				Via:     h.ID,
				Reason:  hv.Reason,
				Message: fmt.Sprintf("[runtime] %s -> %s (%s): %s", h.From, h.To, hv.RuleId, hv.Reason),
			}
			violations = append(violations, ev)
			if hv.RuleId != "missing-handoff-owner" {
				if err := addGate("arch_violation", ev.Message, hv.RuleId); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, eh := range exp.RuntimeHandoffs {
		if dupHandoff[eh.ID] {
			continue
		}
		got, ok := handoffIdx[eh.ID]
		if !ok {
			if err := addGate("runtime_handoff_mismatch", eh.ID, "absent from profile runtime_handoffs"); err != nil {
				return nil, err
			}
			continue
		}
		var hDiffs []string
		if got.From != eh.From {
			hDiffs = append(hDiffs, fmt.Sprintf("from got=%s want=%s", got.From, eh.From))
		}
		if got.To != eh.To {
			hDiffs = append(hDiffs, fmt.Sprintf("to got=%s want=%s", got.To, eh.To))
		}
		if got.Protocol != eh.Protocol {
			hDiffs = append(hDiffs, fmt.Sprintf("protocol got=%s want=%s", got.Protocol, eh.Protocol))
		}
		if got.ProtocolVersion != eh.ProtocolVersion {
			hDiffs = append(hDiffs, fmt.Sprintf("protocol_version got=%s want=%s", got.ProtocolVersion, eh.ProtocolVersion))
		}
		if got.DecisionOwner != eh.DecisionOwner {
			hDiffs = append(hDiffs, fmt.Sprintf("decision_owner got=%s want=%s", got.DecisionOwner, eh.DecisionOwner))
		}
		if len(hDiffs) > 0 {
			if err := addGate("runtime_handoff_mismatch", eh.ID, strings.Join(hDiffs, "; ")); err != nil {
				return nil, err
			}
		}
	}

	for _, re := range exp.RequiredEdges {
		if !observedEdges[re.Layer+"\x00"+re.From+"\x00"+re.To] {
			if err := addGate("unobserved_required_edge", fmt.Sprintf("[%s] %s -> %s", re.Layer, re.From, re.To), re.Note); err != nil {
				return nil, err
			}
		}
	}

	// 11. Anti-forgery: if input claimed completeness while failing gates, add forged-complete-profile.
	if fromInput && priorClaim && len(blockers) > 0 {
		if err := addGate("forged_complete", "profile", fmt.Sprintf("claimed complete despite %d blocking condition(s)", len(blockers))); err != nil {
			return nil, err
		}
	}

	sort.Slice(blockers, func(i, j int) bool {
		if blockers[i].RuleID != blockers[j].RuleID {
			return blockers[i].RuleID < blockers[j].RuleID
		}
		if blockers[i].Subject != blockers[j].Subject {
			return blockers[i].Subject < blockers[j].Subject
		}
		return blockers[i].Detail < blockers[j].Detail
	})
	sort.Slice(violations, func(i, j int) bool {
		if violations[i].Layer != violations[j].Layer {
			return violations[i].Layer < violations[j].Layer
		}
		if violations[i].From != violations[j].From {
			return violations[i].From < violations[j].From
		}
		if violations[i].To != violations[j].To {
			return violations[i].To < violations[j].To
		}
		return violations[i].RuleID < violations[j].RuleID
	})

	summary, err := archpolicy.TryArchpolicyPromotionSummary(int64(len(blockers)))
	if err != nil {
		return nil, err
	}
	return &promotionVerdict{
		Allowed:            summary.Allowed,
		EvaluatedAt:        evalTime.UTC().Format(time.RFC3339Nano),
		EffectiveExpiresAt: effectiveExpStr,
		ExpectationName:    exp.ProfileName,
		ExpectationSHA256:  expSHA,
		SummaryRuleID:      summary.RuleId,
		SummaryReason:      summary.Reason,
		BlockerCount:       len(blockers),
		Blockers:           blockers,
		Violations:         violations,
	}, nil
}

func isUnderExcludedModule(fullPath string, excluded map[string]bool) bool {
	for ex := range excluded {
		dir := strings.TrimSuffix(ex, "go.mod")
		if dir != "" && strings.HasPrefix(fullPath, dir) {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]bool) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func toBoolSet(s []string) map[string]bool {
	out := make(map[string]bool, len(s))
	for _, v := range s {
		out[v] = true
	}
	return out
}

func sortedCopy(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	out := append([]string{}, s...)
	sort.Strings(out)
	return out
}

func diffMissing(expected, observed []string) []string {
	return diffExcludingSet(expected, toBoolSet(observed))
}

func diffExcludingSet(items []string, exclude map[string]bool) []string {
	if len(items) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(items))
	var out []string
	for _, item := range items {
		if exclude[item] || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}

func unionSorted(a, b []string) []string {
	if len(a) == 0 && len(b) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(a)+len(b))
	out := make([]string, 0, len(a)+len(b))
	for _, v := range a {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, v := range b {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func boolSetEqual(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func intersectBoolSets(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k := range a {
		if b[k] {
			out[k] = true
		}
	}
	return out
}
