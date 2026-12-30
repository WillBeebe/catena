package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

// ownershipPolicyInput supplies the extra module-layer and runtime-handoff records
// alongside a C01 ownershipScanResult for bounded Fari archpolicy evaluation.
// Graph enumeration happens here in Go; all allow/deny verdicts come from archpolicy.
type ownershipPolicyInput struct {
	Requires        []modRequire
	Replaces        []modReplace
	RuntimeHandoffs []runtimeHandoff
	// RequiredFullProfileModules lists optional/peer modules required to be present
	// for a full profile (e.g. AV and AN when evaluating AF).
	RequiredFullProfileModules []string
	// PresentModules lists the module paths present in the evaluated stack/profile.
	// If nil when RequiredFullProfileModules is non-empty, present modules are derived
	// from res.AuditedRootModule, res.Owners, and Requires.
	PresentModules map[string]bool
	ViaPrefix      string
}

const (
	archpolicyMaxPathBytes     = 512
	archpolicyMaxProtocolBytes = 64
	archpolicyMaxVersionBytes  = 32
)

// checkOwnedEdgeViaFari delegates import-edge verdicts to bounded Fari 5.
// Callers supply toIsStdlib from Go's authoritative isStdlibPkg / `go list`
// Standard metadata; Fari's looks_non_stdlib_module_pkg is defense-in-depth
// for common dotted module prefixes only.
func checkOwnedEdgeViaFari(layer string, isDirect bool, fromMod, fromPkg, toMod, toPkg string, toIsStdlib bool) (archpolicy.EdgeVerdictF5, error) {
	if len(fromMod) > archpolicyMaxPathBytes || len(fromPkg) > archpolicyMaxPathBytes || len(toMod) > archpolicyMaxPathBytes || len(toPkg) > archpolicyMaxPathBytes {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("edge path exceeds %d-byte policy bound: [%s] %s (%s) -> %s (%s)", archpolicyMaxPathBytes, layer, fromPkg, fromMod, toPkg, toMod)
	}
	v, err := archpolicy.TryArchpolicyCheckOwnedEdge(layer, isDirect, fromMod, fromPkg, toMod, toPkg, toIsStdlib)
	if err != nil {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("policy check [%s] %s -> %s: %w", layer, fromPkg, toPkg, err)
	}
	return v, nil
}

func checkRuntimeHandoffViaFari(h runtimeHandoff) (archpolicy.EdgeVerdictF5, error) {
	if len(h.From) > archpolicyMaxPathBytes || len(h.To) > archpolicyMaxPathBytes {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("runtime handoff endpoint exceeds %d-byte policy bound: %s -> %s", archpolicyMaxPathBytes, h.From, h.To)
	}
	if len(h.Protocol) > archpolicyMaxProtocolBytes {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("runtime handoff protocol exceeds %d-byte policy bound: %q", archpolicyMaxProtocolBytes, h.Protocol)
	}
	if len(h.ProtocolVersion) > archpolicyMaxVersionBytes {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("runtime handoff protocol_version exceeds %d-byte policy bound: %q", archpolicyMaxVersionBytes, h.ProtocolVersion)
	}
	hasOwner := strings.TrimSpace(h.DecisionOwner) != ""
	v, err := archpolicy.TryArchpolicyCheckRuntimeHandoff(h.From, h.To, h.Protocol, h.ProtocolVersion, hasOwner)
	if err != nil {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("runtime handoff policy check %s (%s -> %s): %w", h.ID, h.From, h.To, err)
	}
	return v, nil
}

// checkProfileEdge evaluates a candidate-profile import edge, preferring actual
// Go module ownership metadata (from C01) whenever fromMod is populated and
// falling back to the legacy path-inferred 3-arg Fari check for historical
// profiles that omit owner_module.
func checkProfileEdge(layer string, isDirect bool, fromMod, fromPkg, toMod, toPkg string) (archpolicy.EdgeVerdictF5, error) {
	if fromMod != "" {
		return checkOwnedEdgeViaFari(layer, isDirect, fromMod, fromPkg, toMod, toPkg, isStdlibPkg(toPkg))
	}
	if len(fromPkg) > archpolicyMaxPathBytes || len(toPkg) > archpolicyMaxPathBytes {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("edge path exceeds %d-byte policy bound: [%s] %s -> %s", archpolicyMaxPathBytes, layer, fromPkg, toPkg)
	}
	v, err := archpolicy.TryArchpolicyCheckEdge(layer, fromPkg, toPkg)
	if err != nil {
		return archpolicy.EdgeVerdictF5{}, fmt.Errorf("policy check [%s] %s -> %s: %w", layer, fromPkg, toPkg, err)
	}
	return v, nil
}

func sortEdgeViolations(s []edgeViolation) {
	sort.Slice(s, func(i, j int) bool {
		if s[i].Layer != s[j].Layer {
			return s[i].Layer < s[j].Layer
		}
		if s[i].From != s[j].From {
			return s[i].From < s[j].From
		}
		if s[i].To != s[j].To {
			return s[i].To < s[j].To
		}
		if s[i].RuleID != s[j].RuleID {
			return s[i].RuleID < s[j].RuleID
		}
		if s[i].Via != s[j].Via {
			return s[i].Via < s[j].Via
		}
		return s[i].Reason < s[j].Reason
	})
}

func gateConditionViolation(kind, layer, from, to, via, auditedRoot, ownerMod, detail string) (edgeViolation, error) {
	gv, err := archpolicy.TryArchpolicyCheckGateCondition(kind, true)
	if err != nil {
		return edgeViolation{}, fmt.Errorf("gate condition %q: %w", kind, err)
	}
	ruleID := gv.RuleId
	if ruleID == "" || ruleID == "unknown-gate-condition" {
		ruleID = strings.ReplaceAll(kind, "_", "-")
	}
	reason := strings.TrimSpace(detail)
	if reason == "" {
		reason = gv.Reason
	}
	return edgeViolation{
		RuleID:            ruleID,
		Layer:             layer,
		From:              from,
		To:                to,
		Via:               via,
		Reason:            reason,
		Message:           fmt.Sprintf("[%s] %s -> %s (%s): %s", layer, from, to, ruleID, reason),
		AuditedRootModule: auditedRoot,
		OwnerModule:       ownerMod,
	}, nil
}

func prefixVia(prefix, via string) string {
	if prefix == "" {
		return via
	}
	if via == "" {
		return prefix
	}
	return prefix + ":" + via
}

// bfsReachableWithWitnesses returns the lexicographically deterministic shortest
// witness path from `start` to every reachable node (excluding `start` itself).
// Only `start`'s edges in `startExtras` are included (matching C01's test-layer
// isolation so transitive dependencies' uncompiled tests are never traversed).
func bfsReachableWithWitnesses(adj, startExtras map[string][]string, start string) map[string][]string {
	type node struct {
		pkg    string
		parent int
	}
	out := map[string][]string{}
	if start == "" {
		return out
	}
	queue := []node{{pkg: start, parent: -1}}
	visited := map[string]bool{start: true}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		neighbors := adj[cur.pkg]
		if head == 0 && len(startExtras[start]) > 0 {
			set := make(map[string]bool, len(neighbors)+len(startExtras[start]))
			for _, n := range neighbors {
				set[n] = true
			}
			for _, n := range startExtras[start] {
				set[n] = true
			}
			neighbors = sortedKeys(set)
		}
		for _, next := range neighbors {
			if visited[next] {
				continue
			}
			visited[next] = true
			witness := []string{next}
			for idx := head; idx >= 0; idx = queue[idx].parent {
				witness = append(witness, queue[idx].pkg)
			}
			for i, j := 0, len(witness)-1; i < j; i, j = i+1, j-1 {
				witness[i], witness[j] = witness[j], witness[i]
			}
			out[next] = witness
			queue = append(queue, node{pkg: next, parent: head})
		}
	}
	return out
}

// evaluateOwnershipScan adapts a C01 ownershipScanResult plus module-layer and
// runtime-handoff inputs into bounded Fari archpolicy verdicts across all four
// import layers (module, package, test, reachable) plus the separate runtime
// handoff protocol check.
func evaluateOwnershipScan(res *ownershipScanResult, in ownershipPolicyInput) ([]edgeViolation, error) {
	var violations []edgeViolation
	seen := map[string]bool{}
	addViolation := func(ev edgeViolation) {
		k := ev.RuleID + "\x00" + ev.Layer + "\x00" + ev.From + "\x00" + ev.To + "\x00" + ev.Via + "\x00" + ev.Reason
		if seen[k] {
			return
		}
		seen[k] = true
		violations = append(violations, ev)
	}

	// Runtime handoffs are always evaluated separately from import edges.
	for _, h := range in.RuntimeHandoffs {
		v, err := checkRuntimeHandoffViaFari(h)
		if err != nil {
			return nil, err
		}
		if !v.Allowed {
			via := prefixVia(in.ViaPrefix, h.ID)
			addViolation(edgeViolation{
				RuleID:  v.RuleId,
				Layer:   "runtime",
				From:    h.From,
				To:      h.To,
				Via:     via,
				Reason:  v.Reason,
				Message: fmt.Sprintf("[runtime] %s -> %s (%s): %s", h.From, h.To, v.RuleId, v.Reason),
			})
		}
	}

	if res == nil {
		ev, err := gateConditionViolation("expansion_error", "module", "", "", prefixVia(in.ViaPrefix, "scan"), "", "", "ownership scan result is nil")
		if err != nil {
			return nil, err
		}
		addViolation(ev)
		sortEdgeViolations(violations)
		return violations, nil
	}

	rootMod := strings.TrimSpace(res.AuditedRootModule)
	if rootMod == "" {
		v, err := checkOwnedEdgeViaFari("module", true, "", "", "", "", false)
		if err != nil {
			return nil, err
		}
		addViolation(edgeViolation{
			RuleID:  v.RuleId,
			Layer:   "module",
			From:    res.GoModPath,
			To:      "",
			Via:     prefixVia(in.ViaPrefix, "root"),
			Reason:  "audited root module path is empty",
			Message: fmt.Sprintf("[module] %s ->  (%s): audited root module path is empty", res.GoModPath, v.RuleId),
		})
	}

	// 1. Propagate fail-closed C01 ownership and loader violations.
	for _, ov := range res.Violations {
		if ov.Kind == "" {
			continue
		}
		from := rootMod
		if from == "" {
			from = ov.Package
		}
		to := ov.Package
		ownerMod := to
		if len(ov.Owners) > 0 && ov.Owners[0] != "" {
			ownerMod = ov.Owners[0]
			if to == "" {
				to = ov.Owners[0]
			}
		}
		via := prefixVia(in.ViaPrefix, "ownership")
		if ov.Kind == "module_replace" {
			gv, err := archpolicy.TryArchpolicyCheckModuleReplace(ov.ReplaceLocal, false, false)
			if err != nil {
				return nil, err
			}
			ruleID := "module-replace"
			if !gv.Allowed && gv.RuleId != "" {
				ruleID = gv.RuleId
			}
			addViolation(edgeViolation{
				RuleID:            ruleID,
				Layer:             "module",
				From:              from,
				To:                to,
				Via:               via,
				Reason:            ov.Detail,
				Message:           fmt.Sprintf("[module] %s -> %s (%s): %s", from, to, ruleID, ov.Detail),
				AuditedRootModule: rootMod,
				OwnerModule:       ownerMod,
			})
			continue
		}
		ev, err := gateConditionViolation(ov.Kind, "module", from, to, via, rootMod, ownerMod, ov.Detail)
		if err != nil {
			return nil, err
		}
		addViolation(ev)
	}
	if len(res.Violations) == 0 {
		for _, errMsg := range res.Errors {
			if strings.TrimSpace(errMsg) == "" {
				continue
			}
			ev, err := gateConditionViolation("expansion_error", "module", rootMod, "", prefixVia(in.ViaPrefix, "loader"), rootMod, "", errMsg)
			if err != nil {
				return nil, err
			}
			addViolation(ev)
		}
	}

	// 2. Module requirement and replace layer.
	goModVia := res.GoModPath
	if goModVia == "" {
		goModVia = "go.mod"
	}
	goModVia = prefixVia(in.ViaPrefix, goModVia)
	for _, req := range in.Requires {
		if rootMod == "" {
			break
		}
		v, err := checkOwnedEdgeViaFari("module", !req.Indirect, rootMod, rootMod, req.Module, req.Module, false)
		if err != nil {
			return nil, err
		}
		if !v.Allowed {
			addViolation(edgeViolation{
				RuleID:            v.RuleId,
				Layer:             "module",
				From:              rootMod,
				To:                req.Module,
				Via:               goModVia,
				Reason:            v.Reason,
				Message:           fmt.Sprintf("[module] %s -> %s (%s): %s", rootMod, req.Module, v.RuleId, v.Reason),
				AuditedRootModule: rootMod,
				OwnerModule:       req.Module,
			})
		}
	}
	// Standalone evaluateOwnershipScan enforces local replaces, cross-path replace
	// targets, and C01 module_replace violations (when FailOnReplace is set);
	// pinned/reviewed same-path replaces are evaluated by evaluateCompleteCandidate.
	for _, rep := range in.Replaces {
		gv, err := archpolicy.TryArchpolicyCheckModuleReplace(rep.Local, false, false)
		if err != nil {
			return nil, err
		}
		if !gv.Allowed {
			addViolation(edgeViolation{
				RuleID:            gv.RuleId,
				Layer:             "module",
				From:              rootMod,
				To:                rep.Old,
				Via:               goModVia,
				Reason:            fmt.Sprintf("local replace %s => %s", rep.Old, rep.New),
				Message:           fmt.Sprintf("[module] %s -> %s (%s): local replace %s => %s", rootMod, rep.Old, gv.RuleId, rep.Old, rep.New),
				AuditedRootModule: rootMod,
				OwnerModule:       rep.Old,
			})
		}
		if rootMod != "" && !rep.Local && rep.New != "" && rep.New != rep.Old {
			v, err := checkOwnedEdgeViaFari("module", true, rootMod, rootMod, rep.New, rep.New, false)
			if err != nil {
				return nil, err
			}
			if !v.Allowed {
				via := goModVia + " (replace " + rep.Old + ")"
				addViolation(edgeViolation{
					RuleID:            v.RuleId,
					Layer:             "module",
					From:              rootMod,
					To:                rep.New,
					Via:               via,
					Reason:            v.Reason,
					Message:           fmt.Sprintf("[module] %s -> %s (%s): %s", rootMod, rep.New, v.RuleId, v.Reason),
					AuditedRootModule: rootMod,
					OwnerModule:       rep.New,
				})
			}
		}
	}

	// 3. Required full-profile optional modules.
	if len(in.RequiredFullProfileModules) > 0 {
		present := in.PresentModules
		if present == nil {
			present = map[string]bool{}
			if rootMod != "" {
				present[rootMod] = true
			}
			for _, o := range res.Owners {
				if o.Path != "" {
					present[o.Path] = true
				}
			}
			for _, req := range in.Requires {
				if req.Module != "" {
					present[req.Module] = true
				}
			}
		}
		for _, reqMod := range in.RequiredFullProfileModules {
			if !present[reqMod] {
				ev, err := gateConditionViolation("missing_optional_module", "module", rootMod, reqMod, prefixVia(in.ViaPrefix, "full-profile"), rootMod, reqMod, fmt.Sprintf("required optional module %s is absent from full profile", reqMod))
				if err != nil {
					return nil, err
				}
				addViolation(ev)
			}
		}
	}

	// 4. Collect package ownership map and verify slash-boundary ownership (catches
	// missing metadata or forged lookalike ownership such as ada claiming ada-conversation).
	ownerOf := map[string]string{}
	ownerConflict := map[string]bool{}
	recordOwner := func(pkg, mod string) {
		if pkg == "" || mod == "" || isStdlibPkg(pkg) {
			return
		}
		if prev, ok := ownerOf[pkg]; ok && prev != mod {
			ownerConflict[pkg] = true
			return
		}
		ownerOf[pkg] = mod
	}
	for pkg, o := range res.Owners {
		recordOwner(pkg, o.Path)
	}
	syntheticSet := map[string]bool{}
	for _, pr := range res.Packages {
		if pr.IsSynthetic {
			syntheticSet[pr.ImportPath] = true
		}
		if isStdlibPkg(pr.ImportPath) {
			continue
		}
		if strings.TrimSpace(pr.OwnerModule) == "" {
			v, err := checkOwnedEdgeViaFari("package", true, rootMod, pr.ImportPath, "", pr.ImportPath, false)
			if err != nil {
				return nil, err
			}
			if !v.Allowed {
				addViolation(edgeViolation{
					RuleID:            v.RuleId,
					Layer:             "package",
					From:              pr.ImportPath,
					To:                pr.ImportPath,
					Via:               prefixVia(in.ViaPrefix, "metadata"),
					Reason:            v.Reason,
					Message:           fmt.Sprintf("[package] %s -> %s (%s): %s", pr.ImportPath, pr.ImportPath, v.RuleId, v.Reason),
					AuditedRootModule: rootMod,
				})
			}
			continue
		}
		checkPath := pr.ImportPath
		if pr.IsSynthetic && pr.ForTest != "" && pr.ImportPath == pr.ForTest+"_test" {
			checkPath = pr.ForTest
		} else if pr.IsSynthetic && strings.HasSuffix(pr.ImportPath, ".test") {
			checkPath = strings.TrimSuffix(pr.ImportPath, ".test")
		}
		if !moduleOwnsPath(pr.OwnerModule, checkPath) {
			ev, err := gateConditionViolation("unknown_owner", "package", pr.ImportPath, pr.ImportPath, prefixVia(in.ViaPrefix, "boundary"), rootMod, pr.OwnerModule, fmt.Sprintf("package %s does not lie within declared module %s slash boundary", pr.ImportPath, pr.OwnerModule))
			if err != nil {
				return nil, err
			}
			addViolation(ev)
		}
		recordOwner(pr.ImportPath, pr.OwnerModule)
	}
	for _, e := range res.DirectEdges {
		if e.FromModule != "" && !isStdlibPkg(e.From) && !syntheticSet[e.From] && !moduleOwnsPath(e.FromModule, e.From) {
			ev, err := gateConditionViolation("unknown_owner", "package", e.From, e.From, prefixVia(in.ViaPrefix, "boundary"), rootMod, e.FromModule, fmt.Sprintf("package %s does not lie within declared module %s slash boundary", e.From, e.FromModule))
			if err != nil {
				return nil, err
			}
			addViolation(ev)
		}
		if e.ToModule != "" && !isStdlibPkg(e.To) && !syntheticSet[e.To] && !moduleOwnsPath(e.ToModule, e.To) {
			ev, err := gateConditionViolation("unknown_owner", "package", e.To, e.To, prefixVia(in.ViaPrefix, "boundary"), rootMod, e.ToModule, fmt.Sprintf("package %s does not lie within declared module %s slash boundary", e.To, e.ToModule))
			if err != nil {
				return nil, err
			}
			addViolation(ev)
		}
		recordOwner(e.From, e.FromModule)
		recordOwner(e.To, e.ToModule)
	}
	for pkg := range ownerConflict {
		ev, err := gateConditionViolation("ambiguous_owner", "package", pkg, pkg, prefixVia(in.ViaPrefix, "ownership"), rootMod, "", fmt.Sprintf("package %s has conflicting module owner records", pkg))
		if err != nil {
			return nil, err
		}
		addViolation(ev)
	}

	// 5. Direct package and test edges, plus witness-graph construction.
	wb := newWitnessGraphBuilder()
	for pkg, mod := range ownerOf {
		wb.recordOwner(pkg, mod, rootMod)
	}
	directProd := map[string]bool{}
	directTest := map[string]bool{}

	for _, e := range res.DirectEdges {
		if e.From == "" || e.To == "" || e.From == e.To {
			continue
		}
		fromMod := strings.TrimSpace(e.FromModule)
		if fromMod == "" {
			fromMod = ownerOf[e.From]
		}
		toMod := strings.TrimSpace(e.ToModule)
		if toMod == "" {
			toMod = ownerOf[e.To]
		}
		toIsStd := isStdlibPkg(e.To)
		layer := "package"
		if e.Kind == "test" || e.Kind == "xtest" {
			layer = "test"
			directTest[e.From+"\x00"+e.To] = true
			wb.addTestEdge(directEdge{From: e.From, To: e.To, FromModule: fromMod, ToModule: toMod, Kind: e.Kind})
		} else {
			directProd[e.From+"\x00"+e.To] = true
			wb.addProdEdge(directEdge{From: e.From, To: e.To, FromModule: fromMod, ToModule: toMod, Kind: "prod"})
		}
		v, err := checkOwnedEdgeViaFari(layer, true, fromMod, e.From, toMod, e.To, toIsStd)
		if err != nil {
			return nil, err
		}
		if !v.Allowed {
			via := prefixVia(in.ViaPrefix, "direct")
			if e.Kind == "xtest" {
				via = prefixVia(in.ViaPrefix, "direct-xtest")
			}
			addViolation(edgeViolation{
				RuleID:            v.RuleId,
				Layer:             layer,
				From:              e.From,
				To:                e.To,
				Via:               via,
				Reason:            v.Reason,
				Message:           fmt.Sprintf("[%s] %s -> %s (%s): %s", layer, e.From, e.To, v.RuleId, v.Reason),
				AuditedRootModule: rootMod,
				OwnerModule:       toMod,
				Witness:           []string{e.From, e.To},
			})
		}
		if layer == "package" {
			dv, derr := archpolicy.TryArchpolicyCheckDirectImport("package", e.From, e.To)
			if derr != nil {
				return nil, fmt.Errorf("direct import check [package] %s -> %s: %w", e.From, e.To, derr)
			}
			if !dv.Allowed {
				addViolation(edgeViolation{
					RuleID:            dv.RuleId,
					Layer:             "package",
					From:              e.From,
					To:                e.To,
					Via:               prefixVia(in.ViaPrefix, "direct"),
					Reason:            dv.Reason,
					Message:           fmt.Sprintf("[package:direct] %s -> %s (%s): %s", e.From, e.To, dv.RuleId, dv.Reason),
					AuditedRootModule: rootMod,
					OwnerModule:       toMod,
					Witness:           []string{e.From, e.To},
				})
			}
		}
	}

	// 6. Reachable dependency closures for every audited root package (whole closure
	// of a forbidden root is evaluated even if an intermediate/final hop is legal).
	wg := wb.build()
	roots := append([]string{}, res.Expanded...)
	if len(roots) == 0 && rootMod != "" {
		for _, pr := range res.Packages {
			if pr.OwnerModule == rootMod && !pr.IsSynthetic {
				roots = append(roots, pr.ImportPath)
			}
		}
		sort.Strings(roots)
	}
	for _, rootPkg := range roots {
		fromMod := ownerOf[rootPkg]
		if fromMod == "" {
			fromMod = rootMod
		}
		if fromMod == "" {
			continue
		}
		prodReach := bfsReachableWithWitnesses(wg.prod, nil, rootPkg)
		prodDsts := make([]string, 0, len(prodReach))
		for dst := range prodReach {
			prodDsts = append(prodDsts, dst)
		}
		sort.Strings(prodDsts)
		for _, dst := range prodDsts {
			if directProd[rootPkg+"\x00"+dst] {
				continue
			}
			toIsStd := isStdlibPkg(dst)
			toMod := ownerOf[dst]
			v, err := checkOwnedEdgeViaFari("reachable", false, fromMod, rootPkg, toMod, dst, toIsStd)
			if err != nil {
				return nil, err
			}
			if !v.Allowed {
				addViolation(edgeViolation{
					RuleID:            v.RuleId,
					Layer:             "reachable",
					From:              rootPkg,
					To:                dst,
					Via:               prefixVia(in.ViaPrefix, "transitive"),
					Reason:            v.Reason,
					Message:           fmt.Sprintf("[reachable] %s -> %s (%s): %s", rootPkg, dst, v.RuleId, v.Reason),
					AuditedRootModule: rootMod,
					OwnerModule:       toMod,
					Witness:           prodReach[dst],
				})
			}
		}
		if res.IncludeTests || len(wg.testOnly[rootPkg]) > 0 {
			testReach := bfsReachableWithWitnesses(wg.testProd, wg.testOnly, rootPkg)
			testDsts := make([]string, 0, len(testReach))
			for dst := range testReach {
				testDsts = append(testDsts, dst)
			}
			sort.Strings(testDsts)
			for _, dst := range testDsts {
				if directTest[rootPkg+"\x00"+dst] || directProd[rootPkg+"\x00"+dst] || len(prodReach[dst]) > 0 {
					continue
				}
				toIsStd := isStdlibPkg(dst)
				toMod := ownerOf[dst]
				v, err := checkOwnedEdgeViaFari("test", false, fromMod, rootPkg, toMod, dst, toIsStd)
				if err != nil {
					return nil, err
				}
				if !v.Allowed {
					addViolation(edgeViolation{
						RuleID:            v.RuleId,
						Layer:             "test",
						From:              rootPkg,
						To:                dst,
						Via:               prefixVia(in.ViaPrefix, "test-transitive"),
						Reason:            v.Reason,
						Message:           fmt.Sprintf("[test] %s -> %s (%s): %s", rootPkg, dst, v.RuleId, v.Reason),
						AuditedRootModule: rootMod,
						OwnerModule:       toMod,
						Witness:           testReach[dst],
					})
				}
			}
		}
	}

	sortEdgeViolations(violations)
	return violations, nil
}

// evaluateBuildTargetInventories evaluates every GOOS/GOARCH/tags inventory entry
// (production and test separately) via evaluateOwnershipScan.
func evaluateBuildTargetInventories(invs []buildTargetInventory, baseInput ownershipPolicyInput) ([]edgeViolation, error) {
	var all []edgeViolation
	checkedGlobal := false
	for _, inv := range invs {
		seenTargetProd := map[string]bool{}
		if inv.Prod != nil {
			in := baseInput
			in.ViaPrefix = prefixVia(baseInput.ViaPrefix, inv.Key+":prod")
			if checkedGlobal {
				in.Requires = nil
				in.Replaces = nil
				in.RuntimeHandoffs = nil
				in.RequiredFullProfileModules = nil
			}
			checkedGlobal = true
			vs, err := evaluateOwnershipScan(inv.Prod, in)
			if err != nil {
				return nil, err
			}
			for _, v := range vs {
				seenTargetProd[v.RuleID+"\x00"+v.Layer+"\x00"+v.From+"\x00"+v.To] = true
				all = append(all, v)
			}
		}
		if inv.Test != nil {
			in := baseInput
			in.ViaPrefix = prefixVia(baseInput.ViaPrefix, inv.Key+":test")
			if checkedGlobal {
				in.Requires = nil
				in.Replaces = nil
				in.RuntimeHandoffs = nil
				in.RequiredFullProfileModules = nil
			}
			checkedGlobal = true
			vs, err := evaluateOwnershipScan(inv.Test, in)
			if err != nil {
				return nil, err
			}
			for _, v := range vs {
				if seenTargetProd[v.RuleID+"\x00"+v.Layer+"\x00"+v.From+"\x00"+v.To] {
					continue
				}
				all = append(all, v)
			}
		}
		var prodErrs, testErrs, otherErrs []string
		for _, errMsg := range inv.Errors {
			if strings.TrimSpace(errMsg) == "" {
				continue
			}
			switch {
			case strings.HasPrefix(errMsg, "prod: "):
				prodErrs = append(prodErrs, errMsg)
			case strings.HasPrefix(errMsg, "test: "):
				testErrs = append(testErrs, errMsg)
			default:
				otherErrs = append(otherErrs, errMsg)
			}
		}
		emitInvErr := func(side, detail string) error {
			via := prefixVia(baseInput.ViaPrefix, prefixVia(inv.Key, side))
			ev, err := gateConditionViolation("expansion_error", "module", "", "", via, "", "", detail)
			if err != nil {
				return err
			}
			all = append(all, ev)
			return nil
		}
		if inv.Prod == nil {
			if len(prodErrs) == 0 {
				if err := emitInvErr("prod", "prod ownership scan returned nil"); err != nil {
					return nil, err
				}
			} else {
				for _, errMsg := range prodErrs {
					if err := emitInvErr("prod", errMsg); err != nil {
						return nil, err
					}
				}
			}
		} else if len(inv.Prod.Violations) == 0 && len(inv.Prod.Errors) == 0 {
			for _, errMsg := range prodErrs {
				if err := emitInvErr("prod", errMsg); err != nil {
					return nil, err
				}
			}
		}
		if inv.Test == nil {
			if len(testErrs) == 0 {
				if err := emitInvErr("test", "test ownership scan returned nil"); err != nil {
					return nil, err
				}
			} else {
				for _, errMsg := range testErrs {
					if err := emitInvErr("test", errMsg); err != nil {
						return nil, err
					}
				}
			}
		} else if len(inv.Test.Violations) == 0 && len(inv.Test.Errors) == 0 {
			for _, errMsg := range testErrs {
				if err := emitInvErr("test", errMsg); err != nil {
					return nil, err
				}
			}
		}
		for _, errMsg := range otherErrs {
			if err := emitInvErr("", errMsg); err != nil {
				return nil, err
			}
		}
	}
	sortEdgeViolations(all)
	return all, nil
}
