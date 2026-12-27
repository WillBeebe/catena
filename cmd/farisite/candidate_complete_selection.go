package main

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
)

// validateRequiredModuleSelection enforces build-list completeness and integrity
// for a required, non-excluded module whose offline build list succeeded
// (BuildListError == "" and !NoDeps).
func validateRequiredModuleSelection(
	m kernelModuleRecord,
	requireChecksums bool,
	addGate func(kind, subject, detail string) error,
) error {
	if len(m.SelectedModules) == 0 {
		if err := addGate("forged_complete", m.GoModPath, "selected_modules is empty without build_list_error"); err != nil {
			return err
		}
	}

	mainCount := 0
	nonMainByPath := map[string]selectedModule{}
	dupNonMain := map[string]bool{}
	for _, sm := range m.SelectedModules {
		if sm.Main {
			mainCount++
			if m.Module == "" {
				if err := addGate("missing_module", m.GoModPath, "module identity is empty"); err != nil {
					return err
				}
			} else if sm.Path != m.Module {
				if err := addGate("missing_module", m.GoModPath, fmt.Sprintf("main selected module %q does not match %q", sm.Path, m.Module)); err != nil {
					return err
				}
			}
			if sm.Version != "" {
				if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("main selected module %s must not carry version %q", sm.Path, sm.Version)); err != nil {
					return err
				}
			}
			if sm.Replace != "" || sm.ReplacePath != "" || sm.ReplaceVersion != "" || sm.ReplaceLocal {
				if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("main selected module %s must not carry replace metadata", sm.Path)); err != nil {
					return err
				}
			}
			continue
		}

		if !isCleanModulePath(sm.Path) {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("non-main selected module has empty or invalid path %q", sm.Path)); err != nil {
				return err
			}
			continue
		}
		if m.Module != "" && sm.Path == m.Module {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("non-main selected module repeats main module %s", m.Module)); err != nil {
				return err
			}
		}
		if _, exists := nonMainByPath[sm.Path]; exists || dupNonMain[sm.Path] {
			dupNonMain[sm.Path] = true
			delete(nonMainByPath, sm.Path)
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("duplicate non-main selected module %s", sm.Path)); err != nil {
				return err
			}
		} else {
			nonMainByPath[sm.Path] = sm
		}

		if !isValidGoModuleVersion(sm.Version) {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected module %s has invalid version %q", sm.Path, sm.Version)); err != nil {
				return err
			}
		}

		effPath, effVer, _, isReplaced, isLocal := effectiveSelectedModule(sm)
		if sm.ReplacePath != "" && sm.EffectivePath != "" && sm.EffectivePath != sm.ReplacePath {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected module %s has inconsistent effective_path %q vs replace_path %q", sm.Path, sm.EffectivePath, sm.ReplacePath)); err != nil {
				return err
			}
		}
		if sm.ReplaceVersion != "" && sm.EffectiveVersion != "" && sm.EffectiveVersion != sm.ReplaceVersion {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected module %s has inconsistent effective_version %q vs replace_version %q", sm.Path, sm.EffectiveVersion, sm.ReplaceVersion)); err != nil {
				return err
			}
		}
		if sm.ReplaceLocal && sm.ReplaceVersion != "" {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected module %s marks replace_local=true alongside replace_version %q", sm.Path, sm.ReplaceVersion)); err != nil {
				return err
			}
		}
		if isReplaced && sm.Replace == "" && sm.ReplacePath == "" && sm.ReplaceVersion == "" && !sm.ReplaceLocal {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected module %s has effective replacement %s@%s without replace metadata", sm.Path, effPath, effVer)); err != nil {
				return err
			}
		}
		if isReplaced && !isLocal {
			if !isCleanModulePath(effPath) || !isValidGoModuleVersion(effVer) {
				if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected module %s has invalid effective replacement %q@%q", sm.Path, effPath, effVer)); err != nil {
					return err
				}
			} else if sm.Replace != "" && sm.Replace != effPath+"@"+effVer {
				if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected module %s has inconsistent replace %q vs %s@%s", sm.Path, sm.Replace, effPath, effVer)); err != nil {
					return err
				}
			}
		}

		sumLabel := effPath
		if effVer != "" {
			sumLabel += "@" + effVer
		} else if sm.Version != "" {
			sumLabel = sm.Path + "@" + sm.Version
		}
		if sm.Checksum != "" && !isValidGoSumHash(sm.Checksum) {
			if err := addGate("unresolved_module_checksum", m.GoModPath, sumLabel+" (malformed zip checksum)"); err != nil {
				return err
			}
		}
		if sm.GoModChecksum != "" && !isValidGoSumHash(sm.GoModChecksum) {
			if err := addGate("unresolved_module_checksum", m.GoModPath, sumLabel+" (malformed go.mod checksum)"); err != nil {
				return err
			}
		}
	}

	if len(m.SelectedModules) > 0 && mainCount == 0 {
		if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected_modules missing main module %s", m.Module)); err != nil {
			return err
		}
	} else if mainCount > 1 {
		if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected_modules contains %d main entries (want 1)", mainCount)); err != nil {
			return err
		}
	}

	reqByPath := map[string]modRequire{}
	dupReq := map[string]bool{}
	for _, req := range m.Requires {
		if !isCleanModulePath(req.Module) {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("declared require has empty or invalid module path %q", req.Module)); err != nil {
				return err
			}
			continue
		}
		if m.Module != "" && req.Module == m.Module {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("declared require repeats main module %s", m.Module)); err != nil {
				return err
			}
		}
		if _, exists := reqByPath[req.Module]; exists || dupReq[req.Module] {
			dupReq[req.Module] = true
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("duplicate declared require %s", req.Module)); err != nil {
				return err
			}
		} else {
			reqByPath[req.Module] = req
		}
		if !isValidGoModuleVersion(req.Version) {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("declared require %s has invalid version %q", req.Module, req.Version)); err != nil {
				return err
			}
		}
		if dupNonMain[req.Module] {
			continue
		}
		sm, hasSel := nonMainByPath[req.Module]
		if !hasSel {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("declared require %s@%s is missing from selected_modules", req.Module, req.Version)); err != nil {
				return err
			}
			continue
		}
		if isValidGoModuleVersion(sm.Version) && isValidGoModuleVersion(req.Version) && compareGoModuleVersion(sm.Version, req.Version) < 0 {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("selected version %s@%s is below declared require %s", req.Module, sm.Version, req.Version)); err != nil {
				return err
			}
		}
	}

	// Ensure declared versioned replacements are reflected on matching selected modules.
	for _, rep := range m.Replaces {
		if rep.Local {
			continue
		}
		if !isCleanModulePath(rep.New) || !isValidGoModuleVersion(rep.NewVersion) {
			if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("declared replace %s => %q@%q has invalid target", rep.Old, rep.New, rep.NewVersion)); err != nil {
				return err
			}
		}
	}
	selPaths := make([]string, 0, len(nonMainByPath))
	for p := range nonMainByPath {
		selPaths = append(selPaths, p)
	}
	sort.Strings(selPaths)
	for _, p := range selPaths {
		sm := nonMainByPath[p]
		effPath, effVer, repStr, isReplaced, isLocal := effectiveSelectedModule(sm)
		if win, ok := winningDeclaredReplace(m.Replaces, sm.Path, sm.Version); ok {
			if win.Local {
				if !isReplaced || !isLocal || effPath != win.New {
					if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("declared replace %s => %s not reflected in selected_modules (got %q)", win.Old, win.New, repStr)); err != nil {
						return err
					}
				}
			} else if isCleanModulePath(win.New) && isValidGoModuleVersion(win.NewVersion) {
				if !isReplaced || isLocal || effPath != win.New || effVer != win.NewVersion {
					if err := addGate("forged_complete", m.GoModPath, fmt.Sprintf("declared replace %s => %s@%s not reflected in selected_modules (got %q)", win.Old, win.New, win.NewVersion, repStr)); err != nil {
						return err
					}
				}
			}
		}

		if !requireChecksums || isLocal || !isValidGoModuleVersion(effVer) {
			continue
		}
		req, isReq := reqByPath[sm.Path]
		detail := effPath + "@" + effVer
		if isReplaced {
			detail += fmt.Sprintf(" (replaces %s@%s)", sm.Path, sm.Version)
		}
		if isReq && !req.Indirect {
			switch {
			case sm.Checksum == "" && sm.GoModChecksum == "":
				if err := addGate("unresolved_module_checksum", m.GoModPath, detail); err != nil {
					return err
				}
			case sm.Checksum == "":
				if err := addGate("unresolved_module_checksum", m.GoModPath, detail+" (missing zip checksum)"); err != nil {
					return err
				}
			case sm.GoModChecksum == "":
				if err := addGate("unresolved_module_checksum", m.GoModPath, detail+" (missing go.mod checksum)"); err != nil {
					return err
				}
			}
		} else if isReq || isReplaced {
			// Indirect requires in Go 1.17+ pruned graphs may record only go.mod checksums.
			if sm.Checksum == "" && sm.GoModChecksum == "" {
				if err := addGate("unresolved_module_checksum", m.GoModPath, detail); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func winningDeclaredReplace(replaces []modReplace, modPath, modVer string) (modReplace, bool) {
	var (
		exact    modReplace
		hasExact bool
		wild     modReplace
		hasWild  bool
	)
	for _, r := range replaces {
		if r.Old != modPath {
			continue
		}
		if r.OldVersion == "" {
			wild = r
			hasWild = true
		} else if r.OldVersion == modVer {
			exact = r
			hasExact = true
		}
	}
	if hasExact {
		return exact, true
	}
	return wild, hasWild
}

func isCleanModulePath(p string) bool {
	return p != "" && strings.TrimSpace(p) == p && !strings.ContainsAny(p, " \t\r\n") && !isLocalReplacePath(p)
}

func isValidGoSumHash(s string) bool {
	if !strings.HasPrefix(s, "h1:") {
		return false
	}
	rest := s[3:]
	b, err := base64.StdEncoding.DecodeString(rest)
	return err == nil && len(b) == 32 && base64.StdEncoding.EncodeToString(b) == rest
}

func isValidGoModuleVersion(v string) bool {
	if !strings.HasPrefix(v, "v") {
		return false
	}
	s := v[1:]
	if i := strings.IndexByte(s, '+'); i >= 0 {
		if !isValidSemverIdents(s[i+1:], false) {
			return false
		}
		s = s[:i]
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		if !isValidSemverIdents(s[i+1:], true) {
			return false
		}
		s = s[:i]
	}
	core := strings.Split(s, ".")
	if len(core) != 3 {
		return false
	}
	for _, part := range core {
		if part == "" || (len(part) > 1 && part[0] == '0') || !isAllDigits(part) {
			return false
		}
	}
	return true
}

func isValidSemverIdents(s string, rejectLeadingZeroNumeric bool) bool {
	if s == "" {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if part == "" {
			return false
		}
		for j := 0; j < len(part); j++ {
			c := part[j]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '-') {
				return false
			}
		}
		if rejectLeadingZeroNumeric && len(part) > 1 && part[0] == '0' && isAllDigits(part) {
			return false
		}
	}
	return true
}

func isAllDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

func compareDecimalStrings(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

func splitSemverCorePre(v string) (core [3]string, pre string) {
	s := strings.TrimPrefix(v, "v")
	if i := strings.IndexByte(s, '+'); i >= 0 {
		s = s[:i]
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		pre = s[i+1:]
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) == 3 {
		core = [3]string{parts[0], parts[1], parts[2]}
	}
	return core, pre
}

func compareGoModuleVersion(a, b string) int {
	ca, pa := splitSemverCorePre(a)
	cb, pb := splitSemverCorePre(b)
	for i := 0; i < 3; i++ {
		if c := compareDecimalStrings(ca[i], cb[i]); c != 0 {
			return c
		}
	}
	if pa == pb {
		return 0
	}
	if pa == "" {
		return 1
	}
	if pb == "" {
		return -1
	}
	ia := strings.Split(pa, ".")
	ib := strings.Split(pb, ".")
	n := len(ia)
	if len(ib) < n {
		n = len(ib)
	}
	for i := 0; i < n; i++ {
		if ia[i] == ib[i] {
			continue
		}
		na, nb := isAllDigits(ia[i]), isAllDigits(ib[i])
		switch {
		case na && nb:
			return compareDecimalStrings(ia[i], ib[i])
		case na != nb:
			if na {
				return -1
			}
			return 1
		default:
			return strings.Compare(ia[i], ib[i])
		}
	}
	if len(ia) < len(ib) {
		return -1
	}
	return 1
}
