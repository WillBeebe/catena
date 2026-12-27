package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

func loadWorkspaceLock(path string) (*workspaceLock, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read lock %s: %w", path, err)
	}
	var lock workspaceLock
	if err := decodeStrictJSON(raw, &lock); err != nil {
		return nil, fmt.Errorf("decode lock %s: %w", path, err)
	}
	if lock.SchemaVersion != workspaceLockSchema {
		return nil, fmt.Errorf("unsupported lock schema_version %q (want %q)", lock.SchemaVersion, workspaceLockSchema)
	}
	if err := validateAndSortLock(&lock); err != nil {
		return nil, err
	}
	return &lock, nil
}

func validateAndSortLock(lock *workspaceLock) error {
	seen := map[string]bool{}
	for i := range lock.Components {
		c := &lock.Components[i]
		if strings.TrimSpace(c.ID) == "" {
			return errors.New("lock component missing id")
		}
		if seen[c.ID] {
			return fmt.Errorf("duplicate lock component id %q", c.ID)
		}
		seen[c.ID] = true
		for _, r := range c.Relations {
			ok, err := archpolicy.TryArchpolicyIsValidRelation(r.Kind)
			if err != nil || !ok {
				return fmt.Errorf("component %s has unsupported relation kind %q", c.ID, r.Kind)
			}
			if strings.TrimSpace(r.Provider) == "" {
				return fmt.Errorf("component %s has relation with empty provider", c.ID)
			}
		}
		switch c.ResolutionStatus {
		case "", "resolved", "error", "skipped", "unresolved", "missing_module":
		default:
			return fmt.Errorf("component %s has unsupported resolution_status %q", c.ID, c.ResolutionStatus)
		}
		if c.ResolutionStatus != "" && c.ResolutionStatus != "resolved" && len(c.ResolvedVersions) > 0 {
			return fmt.Errorf("component %s has resolution_status %q with non-empty resolved_versions", c.ID, c.ResolutionStatus)
		}
		sort.Slice(c.ResolvedVersions, func(a, b int) bool {
			ra, rb := c.ResolvedVersions[a], c.ResolvedVersions[b]
			if ra.Module != rb.Module {
				return ra.Module < rb.Module
			}
			if ra.Version != rb.Version {
				return ra.Version < rb.Version
			}
			if ra.Replace != rb.Replace {
				return ra.Replace < rb.Replace
			}
			if ra.EffectiveModule != rb.EffectiveModule {
				return ra.EffectiveModule < rb.EffectiveModule
			}
			if ra.EffectiveVersion != rb.EffectiveVersion {
				return ra.EffectiveVersion < rb.EffectiveVersion
			}
			if ra.ReplaceLocal != rb.ReplaceLocal {
				return !ra.ReplaceLocal && rb.ReplaceLocal
			}
			if ra.Checksum != rb.Checksum {
				return ra.Checksum < rb.Checksum
			}
			if ra.GoModChecksum != rb.GoModChecksum {
				return ra.GoModChecksum < rb.GoModChecksum
			}
			return !ra.Indirect && rb.Indirect
		})
		sort.Slice(c.DeclaredRequires, func(a, b int) bool {
			ra, rb := c.DeclaredRequires[a], c.DeclaredRequires[b]
			if ra.Module != rb.Module {
				return ra.Module < rb.Module
			}
			if ra.Version != rb.Version {
				return ra.Version < rb.Version
			}
			return !ra.Indirect && rb.Indirect
		})
		sort.Slice(c.DeclaredReplaces, func(a, b int) bool {
			ra, rb := c.DeclaredReplaces[a], c.DeclaredReplaces[b]
			if ra.Old != rb.Old {
				return ra.Old < rb.Old
			}
			if ra.OldVersion != rb.OldVersion {
				return ra.OldVersion < rb.OldVersion
			}
			if ra.New != rb.New {
				return ra.New < rb.New
			}
			if ra.NewVersion != rb.NewVersion {
				return ra.NewVersion < rb.NewVersion
			}
			return !ra.Local && rb.Local
		})
		sortNamedDigests(c.PolicyDigests)
		sortNamedDigests(c.GeneratedDigests)
		sort.Strings(c.RuntimeHandoffs)
		c.RuntimeHandoffs = slices.Compact(c.RuntimeHandoffs)
		sort.Strings(c.TestIDs)
		c.TestIDs = slices.Compact(c.TestIDs)
		sort.Strings(c.EvidenceDeps)
		c.EvidenceDeps = slices.Compact(c.EvidenceDeps)
		sort.Slice(c.Relations, func(a, b int) bool {
			if c.Relations[a].Kind != c.Relations[b].Kind {
				return c.Relations[a].Kind < c.Relations[b].Kind
			}
			if c.Relations[a].Provider != c.Relations[b].Provider {
				return c.Relations[a].Provider < c.Relations[b].Provider
			}
			return c.Relations[a].Reason < c.Relations[b].Reason
		})
		c.Relations = slices.Compact(c.Relations)
	}
	seenHandoff := map[string]bool{}
	for _, h := range lock.RuntimeHandoffs {
		if strings.TrimSpace(h.ID) == "" {
			return errors.New("lock runtime_handoffs entry missing id")
		}
		if seenHandoff[h.ID] {
			return fmt.Errorf("duplicate lock runtime_handoff id %q", h.ID)
		}
		seenHandoff[h.ID] = true
	}
	sort.Slice(lock.Components, func(i, j int) bool { return lock.Components[i].ID < lock.Components[j].ID })
	sort.Slice(lock.RuntimeHandoffs, func(i, j int) bool { return lock.RuntimeHandoffs[i].ID < lock.RuntimeHandoffs[j].ID })
	return nil
}

func runtimeHandoffDigest(h runtimeHandoff) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(h)
	return sha256Hex(buf.Bytes())
}

func diffRuntimeHandoffFields(a, b runtimeHandoff) []string {
	var fields []string
	if a.From != b.From {
		fields = append(fields, "runtime_handoff:from")
	}
	if a.To != b.To {
		fields = append(fields, "runtime_handoff:to")
	}
	if a.Protocol != b.Protocol {
		fields = append(fields, "runtime_handoff:protocol")
	}
	if a.ProtocolVersion != b.ProtocolVersion {
		fields = append(fields, "runtime_handoff:protocol_version")
	}
	if a.DecisionOwner != b.DecisionOwner {
		fields = append(fields, "runtime_handoff:decision_owner")
	}
	if a.AuthorityNote != b.AuthorityNote {
		fields = append(fields, "runtime_handoff:authority_note")
	}
	if a.Status != b.Status {
		fields = append(fields, "runtime_handoff:status")
	}
	sort.Strings(fields)
	return fields
}

func normalizeHandoffEndpoint(ep string) string {
	switch strings.TrimSpace(ep) {
	case "nectere-sdk", "nectere/sdk":
		return "nectere/sdk"
	case "nectere-host", "nectere/internal":
		return "nectere"
	case "tatrix":
		return "ada"
	default:
		return strings.TrimSpace(ep)
	}
}

func sortNamedDigests(s []namedDigest) {
	sort.Slice(s, func(i, j int) bool {
		if s[i].ID != s[j].ID {
			return s[i].ID < s[j].ID
		}
		if s[i].Path != s[j].Path {
			return s[i].Path < s[j].Path
		}
		return s[i].SHA256 < s[j].SHA256
	})
}

func computeWorkspaceLockDigest(lock *workspaceLock) (string, error) {
	clone := *lock
	clone.StructuralSHA256 = ""
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(&clone); err != nil {
		return "", err
	}
	return sha256Hex(buf.Bytes()), nil
}

func defaultComponentID(t expandedTarget) string {
	if strings.TrimSpace(t.ID) != "" {
		return t.ID
	}
	return formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern)
}

func buildWorkspaceLockFromProfile(prof *kernelQualificationProfile) (*workspaceLock, error) {
	repoIdx := map[string]kernelRepoRecord{}
	for _, r := range prof.Repos {
		repoIdx[r.Name] = r
	}
	modIdx := map[string]kernelModuleRecord{}
	for _, m := range prof.Modules {
		modIdx[m.Repo+"\x00"+filepath.ToSlash(m.ModuleDir)] = m
	}
	modsByRepo := map[string][]kernelModuleRecord{}
	for _, m := range prof.Modules {
		modsByRepo[m.Repo] = append(modsByRepo[m.Repo], m)
	}
	findEnclosingModule := func(repo, relPath string) *kernelModuleRecord {
		if repo == "" || relPath == "" {
			return nil
		}
		dir := path.Dir(filepath.ToSlash(relPath))
		if dir == "." {
			dir = ""
		}
		bestLen := -1
		var best *kernelModuleRecord
		for i := range modsByRepo[repo] {
			m := &modsByRepo[repo][i]
			md := filepath.ToSlash(m.ModuleDir)
			if md == "" || dir == md || strings.HasPrefix(dir, md+"/") {
				if len(md) > bestLen {
					bestLen = len(md)
					best = m
				}
			}
		}
		return best
	}
	fileToGoPkg := func(repo, relPath string) string {
		if !strings.HasSuffix(relPath, ".go") || strings.HasSuffix(relPath, "_test.go") {
			return ""
		}
		best := findEnclosingModule(repo, relPath)
		if best == nil || best.Module == "" {
			return ""
		}
		dir := path.Dir(filepath.ToSlash(relPath))
		if dir == "." {
			dir = ""
		}
		md := filepath.ToSlash(best.ModuleDir)
		rel := strings.TrimPrefix(strings.TrimPrefix(dir, md), "/")
		if rel == "" {
			return best.Module
		}
		return best.Module + "/" + rel
	}

	// Map each expanded prod package to its owning component ID(s) for reverse compile edges,
	// and index prod/provider targets for runtime handoff endpoint resolution.
	pkgToComp := map[string][]string{}
	prodByScope := map[string]string{}
	testByScope := map[string][]string{}
	prodTargetByID := map[string]string{}
	targetMetaByID := map[string]expandedTarget{}
	prodTargetsByRepoMod := map[string][]string{}
	prodTargetsByRepoRoot := map[string][]string{}
	prodTargetsByRepoAll := map[string][]string{}
	for _, t := range prof.Targets {
		cid := defaultComponentID(t)
		md := filepath.ToSlash(t.ModuleDir)
		scope := t.Repo + "\x00" + md + "\x00" + t.Pattern
		targetMetaByID[cid] = t
		if t.ID != "" {
			targetMetaByID[t.ID] = t
		}
		if t.Layer == "pure_prod" || t.Layer == "provider" {
			prodByScope[scope] = cid
			prodTargetByID[cid] = cid
			if t.ID != "" {
				prodTargetByID[t.ID] = cid
			}
			prodTargetsByRepoAll[t.Repo] = append(prodTargetsByRepoAll[t.Repo], cid)
			if md == "" {
				prodTargetsByRepoRoot[t.Repo] = append(prodTargetsByRepoRoot[t.Repo], cid)
			} else {
				prodTargetsByRepoMod[t.Repo+"/"+md] = append(prodTargetsByRepoMod[t.Repo+"/"+md], cid)
			}
			for _, pkg := range t.ExpandedPackages {
				pkgToComp[pkg] = append(pkgToComp[pkg], cid)
			}
		} else if t.Layer == "test" {
			testByScope[scope] = append(testByScope[scope], cid)
		}
	}
	for k := range pkgToComp {
		sort.Strings(pkgToComp[k])
		pkgToComp[k] = slices.Compact(pkgToComp[k])
	}
	resolveEndpoints := func(raw string) []string {
		ep := normalizeHandoffEndpoint(raw)
		if ep == "" {
			return nil
		}
		if cid, ok := prodTargetByID[ep]; ok {
			return []string{cid}
		}
		if cids := prodTargetsByRepoMod[ep]; len(cids) > 0 {
			out := sortedCopy(cids)
			return slices.Compact(out)
		}
		if cids := prodTargetsByRepoRoot[ep]; len(cids) > 0 {
			out := sortedCopy(cids)
			return slices.Compact(out)
		}
		if cids := prodTargetsByRepoAll[ep]; len(cids) > 0 {
			out := sortedCopy(cids)
			return slices.Compact(out)
		}
		return nil
	}

	prodDepsByTarget := map[string][]string{}
	for _, p := range prof.Packages.Prod {
		k := targetIdentityKey(p.Repo, p.ModuleDir, p.Layer, p.Pattern)
		prodDepsByTarget[k] = append(prodDepsByTarget[k], p.Deps...)
	}
	testDepsByTarget := map[string][]string{}
	for _, p := range prof.Packages.Test {
		k := targetIdentityKey(p.Repo, p.ModuleDir, p.Layer, p.Pattern)
		testDepsByTarget[k] = append(testDepsByTarget[k], p.Deps...)
	}

	resolveEndpointProvenance := func(raw string) (repo, modDir string) {
		ep := normalizeHandoffEndpoint(raw)
		if ep == "" {
			return "", ""
		}
		if t, ok := targetMetaByID[ep]; ok {
			return t.Repo, filepath.ToSlash(t.ModuleDir)
		}
		if _, ok := repoIdx[ep]; ok {
			return ep, ""
		}
		if slash := strings.IndexByte(ep, '/'); slash > 0 {
			head, tail := ep[:slash], ep[slash+1:]
			if _, ok := repoIdx[head]; ok {
				return head, tail
			}
			if _, ok := modIdx[head+"\x00"+tail]; ok {
				return head, tail
			}
		}
		return ep, ""
	}

	// Evidence components (digest-scoped; provenance preserved, revision-only impact suppressed).
	var components []lockComponent
	for _, e := range prof.Evidence {
		eid := "evidence:" + e.ID
		srcRef := ""
		if e.Repo != "" {
			srcRef = e.Repo + "/" + e.Path
		} else if e.Path != "" {
			srcRef = "external:" + e.Path
		}
		comp := lockComponent{
			ID:          eid,
			Kind:        "evidence",
			Repo:        e.Repo,
			Pattern:     e.Path,
			SourceRef:   srcRef,
			Owner:       e.Owner,
			GraphDigest: e.SHA256,
		}
		if e.Repo != "" {
			if r, ok := repoIdx[e.Repo]; ok {
				comp.SourceRevision = r.HeadSHA
				comp.ObjectFormat = r.ObjectFormat
			}
			if m := findEnclosingModule(e.Repo, e.Path); m != nil {
				comp.ModuleDir = filepath.ToSlash(m.ModuleDir)
				comp.ModulePath = m.Module
			}
		}
		components = append(components, comp)
	}

	// Policy pin components (digest-scoped; provenance preserved, revision-only impact suppressed).
	policyBySource := map[string][]string{}
	policyByGen := map[string][]string{}
	policyOwnerByID := map[string]string{}
	polDigestByPkg := map[string][]namedDigest{}
	for _, p := range prof.PolicyPins {
		pid := "policy:" + p.ID
		policyOwnerByID[pid] = p.Owner
		nd := namedDigest{ID: p.ID, Path: p.Path, SHA256: p.SHA256}
		var polDigs, genDigs []namedDigest
		if p.Path != "" || p.SHA256 != "" {
			polDigs = append(polDigs, nd)
		}
		if p.GeneratedPath != "" || p.GeneratedSHA256 != "" {
			genDigs = append(genDigs, namedDigest{ID: p.ID + ":generated", Path: p.GeneratedPath, SHA256: p.GeneratedSHA256})
		}
		if p.Repo != "" && p.Path != "" {
			policyBySource[p.Repo+"\x00"+p.Path] = append(policyBySource[p.Repo+"\x00"+p.Path], pid)
		}
		if p.Repo != "" && p.GeneratedPath != "" {
			policyByGen[p.Repo+"\x00"+p.GeneratedPath] = append(policyByGen[p.Repo+"\x00"+p.GeneratedPath], pid)
			if pkg := fileToGoPkg(p.Repo, p.GeneratedPath); pkg != "" {
				polDigestByPkg[pkg] = append(polDigestByPkg[pkg], nd)
			}
		}
		srcRef := p.Path
		if p.Repo != "" && p.Path != "" {
			srcRef = p.Repo + "/" + p.Path
		}
		comp := lockComponent{
			ID:               pid,
			Kind:             "policy",
			Repo:             p.Repo,
			Pattern:          p.Path,
			SourceRef:        srcRef,
			Owner:            p.Owner,
			GraphDigest:      sha256Hex([]byte(p.SHA256 + "\x00" + p.GeneratedSHA256 + "\x00" + p.InterfaceDigest + "\x00" + p.PlanDigest + "\x00" + p.Status)),
			PolicyDigests:    polDigs,
			GeneratedDigests: genDigs,
		}
		if r, ok := repoIdx[p.Repo]; ok {
			comp.SourceRevision = r.HeadSHA
			comp.ObjectFormat = r.ObjectFormat
		}
		if m := findEnclosingModule(p.Repo, p.Path); m != nil {
			comp.ModuleDir = filepath.ToSlash(m.ModuleDir)
			comp.ModulePath = m.Module
		} else if m := findEnclosingModule(p.Repo, p.GeneratedPath); m != nil {
			comp.ModuleDir = filepath.ToSlash(m.ModuleDir)
			comp.ModulePath = m.Module
		}
		components = append(components, comp)
	}

	// Generated output components (digest-scoped; provenance & nested module preserved).
	pkgToGen := map[string][]string{}
	genDigestByPkg := map[string][]namedDigest{}
	for _, g := range prof.GeneratedSources {
		gid := "generated:" + g.Repo + "/" + g.Path
		nd := namedDigest{ID: g.Repo + "/" + g.Path, Path: g.Path, SHA256: g.SHA256}
		var rels []lockRelation
		owner := ""
		linkedPolicies := map[string]bool{}
		for _, pid := range policyByGen[g.Repo+"\x00"+g.Path] {
			linkedPolicies[pid] = true
			rels = append(rels, lockRelation{Kind: "generated", Provider: pid, Reason: "declared generated output of " + pid})
		}
		for _, sp := range g.SourcePaths {
			for _, pid := range policyBySource[g.Repo+"\x00"+sp] {
				if !linkedPolicies[pid] {
					linkedPolicies[pid] = true
					rels = append(rels, lockRelation{Kind: "generated", Provider: pid, Reason: "emitted from policy source " + sp})
				}
			}
		}
		for _, pid := range sortedKeys(linkedPolicies) {
			if owner == "" {
				owner = policyOwnerByID[pid]
			}
		}
		if len(linkedPolicies) == 0 {
			owner = g.Repo
		}
		srcRef := ""
		if len(g.SourcePaths) > 0 {
			sortedSP := sortedCopy(g.SourcePaths)
			refs := make([]string, len(sortedSP))
			for i, sp := range sortedSP {
				refs[i] = g.Repo + "/" + sp
			}
			srcRef = strings.Join(refs, ", ")
		} else if g.SourceRef != "" {
			srcRef = g.SourceRef
		}
		comp := lockComponent{
			ID:               gid,
			Kind:             "generated",
			Repo:             g.Repo,
			Pattern:          g.Path,
			SourceRef:        srcRef,
			Owner:            owner,
			GraphDigest:      sha256Hex([]byte(g.SHA256 + "\x00" + g.SourceSHA256 + "\x00" + g.HeaderKind)),
			GeneratedDigests: []namedDigest{nd},
			Relations:        rels,
		}
		if r, ok := repoIdx[g.Repo]; ok {
			comp.SourceRevision = r.HeadSHA
			comp.ObjectFormat = r.ObjectFormat
		}
		if m := findEnclosingModule(g.Repo, g.Path); m != nil {
			comp.ModuleDir = filepath.ToSlash(m.ModuleDir)
			comp.ModulePath = m.Module
		}
		components = append(components, comp)
		if pkg := fileToGoPkg(g.Repo, g.Path); pkg != "" {
			pkgToGen[pkg] = append(pkgToGen[pkg], gid)
			genDigestByPkg[pkg] = append(genDigestByPkg[pkg], nd)
		}
	}
	for k := range pkgToGen {
		sort.Strings(pkgToGen[k])
		pkgToGen[k] = slices.Compact(pkgToGen[k])
	}

	// Runtime handoff components (digest-scoped; provenance & source reference preserved).
	// For h: From -> To, From consumes To via handoff:<id>: To -> handoff:<id> -> From.
	handoffFromTargets := map[string][]runtimeHandoff{}
	handoffToTargets := map[string][]string{}
	handoffByID := map[string]runtimeHandoff{}
	for _, h := range prof.RuntimeHandoffs {
		handoffByID[h.ID] = h
		hid := "handoff:" + h.ID
		fromComps := resolveEndpoints(h.From)
		toComps := resolveEndpoints(h.To)
		var rels []lockRelation
		for _, tc := range toComps {
			rels = append(rels, lockRelation{Kind: "runtime", Provider: tc, Reason: fmt.Sprintf("runtime handoff %s provider %s", h.ID, h.To)})
			handoffToTargets[tc] = append(handoffToTargets[tc], h.ID)
		}
		for _, fc := range fromComps {
			handoffFromTargets[fc] = append(handoffFromTargets[fc], h)
		}
		fromRepo, fromModDir := resolveEndpointProvenance(h.From)
		comp := lockComponent{
			ID:              hid,
			Kind:            "runtime_handoff",
			Repo:            fromRepo,
			ModuleDir:       fromModDir,
			Layer:           "runtime",
			Pattern:         h.ID,
			SourceRef:       fmt.Sprintf("profile:%s#runtime_handoffs/%s", prof.ProfileName, h.ID),
			Owner:           h.DecisionOwner,
			GraphDigest:     runtimeHandoffDigest(h),
			RuntimeHandoffs: []string{h.ID},
			Relations:       rels,
		}
		if r, ok := repoIdx[fromRepo]; ok {
			comp.SourceRevision = r.HeadSHA
			comp.ObjectFormat = r.ObjectFormat
		}
		if m, ok := modIdx[fromRepo+"\x00"+fromModDir]; ok {
			comp.ModulePath = m.Module
		}
		components = append(components, comp)
	}

	// Target components.
	for _, t := range prof.Targets {
		cid := defaultComponentID(t)
		rec := repoIdx[t.Repo]
		mod, hasMod := modIdx[t.Repo+"\x00"+filepath.ToSlash(t.ModuleDir)]
		scope := t.Repo + "\x00" + filepath.ToSlash(t.ModuleDir) + "\x00" + t.Pattern
		tkey := targetIdentityKey(t.Repo, t.ModuleDir, t.Layer, t.Pattern)

		kind := "target"
		if t.Layer == "test" {
			kind = "suite"
		} else if t.Layer == "runtime" {
			kind = "runtime_handoff"
		}

		// Keep declared go.mod requires/replaces strictly separate from measured MVS
		// SelectedModules, and never substitute go_mod_checksum into checksum.
		var (
			resStatus string
			resError  string
			resolved  []resolvedVersion
			declReq   []modRequire
			declRep   []modReplace
			hasLocal  bool
		)
		if t.Layer != "runtime" {
			if !hasMod {
				resStatus = "missing_module"
				resError = t.Error
			} else {
				declReq = append([]modRequire{}, mod.Requires...)
				declRep = append([]modReplace{}, mod.Replaces...)
				hasLocal = mod.HasLocalReplace
				switch {
				case mod.BuildListError != "":
					resStatus = "error"
					resError = mod.BuildListError
				case prof.ScanOptions.NoDeps:
					resStatus = "skipped"
				case len(mod.SelectedModules) > 0:
					resStatus = "resolved"
					for _, sm := range mod.SelectedModules {
						if sm.Main {
							continue
						}
						effPath, effVer, repStr, isReplaced, isLocal := effectiveSelectedModule(sm)
						rv := resolvedVersion{
							Module:         sm.Path,
							Version:        sm.Version,
							Indirect:       sm.Indirect,
							Replace:        repStr,
							ReplacePath:    sm.ReplacePath,
							ReplaceVersion: sm.ReplaceVersion,
							ReplaceLocal:   isLocal,
							Checksum:       sm.Checksum,
							GoModChecksum:  sm.GoModChecksum,
						}
						if isReplaced {
							rv.EffectiveModule = effPath
							rv.EffectiveVersion = effVer
							if rv.ReplacePath == "" {
								rv.ReplacePath = effPath
							}
							if !isLocal && rv.ReplaceVersion == "" {
								rv.ReplaceVersion = effVer
							}
						}
						resolved = append(resolved, rv)
					}
				default:
					resStatus = "unresolved"
				}
			}
		}

		var rels []lockRelation
		var scopedPolDigs, scopedGenDigs []namedDigest
		if t.Layer == "pure_prod" || t.Layer == "provider" {
			ownPkgs := toBoolSet(t.ExpandedPackages)
			for _, pkg := range t.ExpandedPackages {
				for _, gid := range pkgToGen[pkg] {
					rels = append(rels, lockRelation{Kind: "generated", Provider: gid, Reason: "contains generated output in " + pkg})
				}
				scopedGenDigs = append(scopedGenDigs, genDigestByPkg[pkg]...)
				scopedPolDigs = append(scopedPolDigs, polDigestByPkg[pkg]...)
			}
			for _, dep := range prodDepsByTarget[tkey] {
				// Skip packages already inside this target's own expanded set so overlapping
				// wildcard/sub-package provider patterns do not create spurious compile cycles
				// (both targets already receive explicit generated edges for owned packages).
				if ownPkgs[dep] {
					continue
				}
				for _, prov := range pkgToComp[dep] {
					if prov != cid {
						rels = append(rels, lockRelation{Kind: "compile", Provider: prov, Reason: "imports " + dep})
					}
				}
				if len(pkgToComp[dep]) == 0 {
					for _, gid := range pkgToGen[dep] {
						rels = append(rels, lockRelation{Kind: "generated", Provider: gid, Reason: "imports generated package " + dep})
					}
				}
			}
			for _, h := range handoffFromTargets[cid] {
				rels = append(rels, lockRelation{Kind: "runtime", Provider: "handoff:" + h.ID, Reason: fmt.Sprintf("consumes runtime handoff %s -> %s", h.ID, h.To)})
			}
		} else if t.Layer == "test" {
			if peer, ok := prodByScope[scope]; ok && peer != cid {
				rels = append(rels, lockRelation{Kind: "test", Provider: peer, Reason: "tests " + peer})
			}
			for _, dep := range testDepsByTarget[tkey] {
				for _, prov := range pkgToComp[dep] {
					if prov != cid {
						rels = append(rels, lockRelation{Kind: "test", Provider: prov, Reason: "test imports " + dep})
					}
				}
				if len(pkgToComp[dep]) == 0 {
					for _, gid := range pkgToGen[dep] {
						rels = append(rels, lockRelation{Kind: "test", Provider: gid, Reason: "test imports generated package " + dep})
					}
				}
			}
		} else if t.Layer == "runtime" {
			if h, ok := handoffByID[t.Pattern]; ok {
				rels = append(rels, lockRelation{Kind: "runtime", Provider: "handoff:" + h.ID, Reason: "runtime target for handoff " + h.ID})
			}
		}

		var handoffs []string
		for _, h := range handoffFromTargets[cid] {
			handoffs = append(handoffs, h.ID)
		}
		handoffs = append(handoffs, handoffToTargets[cid]...)
		if t.Layer == "runtime" {
			if h, ok := handoffByID[t.Pattern]; ok {
				handoffs = append(handoffs, h.ID)
			}
		}

		var testIDs []string
		if t.Layer == "pure_prod" || t.Layer == "provider" {
			testIDs = append(testIDs, testByScope[scope]...)
		}

		var evDeps []string
		for _, e := range prof.Evidence {
			if e.Repo == t.Repo {
				evDeps = append(evDeps, "evidence:"+e.ID)
			}
		}

		// Compute graph digest from sorted expanded packages + module path + revision
		// (for runtime targets, scope digest to the declared handoff rather than repo HEAD
		// while still preserving SourceRevision/ObjectFormat).
		graphDigest := sha256Hex([]byte(strings.Join(t.ExpandedPackages, "\n") + "\n" + mod.Module + "\n" + rec.HeadSHA))
		srcRef := formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern)
		if t.Layer == "runtime" {
			if h, ok := handoffByID[t.Pattern]; ok {
				graphDigest = sha256Hex([]byte(strings.Join(t.ExpandedPackages, "\n") + "\nhandoff:" + h.ID))
				srcRef = fmt.Sprintf("profile:%s#runtime_handoffs/%s", prof.ProfileName, h.ID)
			} else {
				graphDigest = sha256Hex([]byte(strings.Join(t.ExpandedPackages, "\n") + "\nmissing:" + t.Pattern))
			}
		}
		comp := lockComponent{
			ID:               cid,
			Kind:             kind,
			Repo:             t.Repo,
			ModuleDir:        filepath.ToSlash(t.ModuleDir),
			ModulePath:       mod.Module,
			Layer:            t.Layer,
			Pattern:          t.Pattern,
			SourceRevision:   rec.HeadSHA,
			ObjectFormat:     rec.ObjectFormat,
			SourceRef:        srcRef,
			ResolutionStatus: resStatus,
			ResolutionError:  resError,
			ResolvedVersions: resolved,
			DeclaredRequires: declReq,
			DeclaredReplaces: declRep,
			HasLocalReplace:  hasLocal,
			GraphDigest:      graphDigest,
			PolicyDigests:    scopedPolDigs,
			GeneratedDigests: scopedGenDigs,
			RuntimeHandoffs:  handoffs,
			Owner:            t.HandoffOwner,
			TestIDs:          testIDs,
			EvidenceDeps:     evDeps,
			Relations:        rels,
		}
		components = append(components, comp)
	}

	lock := &workspaceLock{
		SchemaVersion:   workspaceLockSchema,
		ProfileName:     prof.ProfileName,
		GoWork:          prof.ScanOptions.GoWork,
		GoProxy:         prof.ScanOptions.GoProxy,
		Components:      components,
		RuntimeHandoffs: append([]runtimeHandoff{}, prof.RuntimeHandoffs...),
	}
	if err := validateAndSortLock(lock); err != nil {
		return nil, err
	}
	sum, err := computeWorkspaceLockDigest(lock)
	if err != nil {
		return nil, err
	}
	lock.StructuralSHA256 = sum
	return lock, nil
}
