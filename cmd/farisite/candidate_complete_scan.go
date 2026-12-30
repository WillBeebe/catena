package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/WillBeebe/catena/cmd/farisite/archpolicy"
)

func probeToolchain(faricFlag, repoRoot string) (toolchainInfo, string) {
	tc := toolchainInfo{
		GoVersion: runtime.Version(),
		GoOS:      runtime.GOOS,
		GoArch:    runtime.GOARCH,
	}
	if out, err := exec.Command("go", "version").Output(); err == nil {
		if s := strings.TrimSpace(string(out)); s != "" {
			tc.GoVersion = s
		}
	}
	if out, err := exec.Command("git", "--version").Output(); err == nil {
		tc.GitVersion = strings.TrimSpace(string(out))
	}
	var bin, source string
	if faricFlag != "" {
		if _, err := os.Stat(faricFlag); err == nil {
			bin, source = faricFlag, "faric-flag"
		}
	} else if env := os.Getenv("FARIC"); env != "" {
		if _, err := os.Stat(env); err == nil {
			bin, source = env, "FARIC-env"
		}
	} else if p, err := exec.LookPath("faric"); err == nil {
		bin, source = p, "PATH"
	} else if repoRoot != "" {
		sib := filepath.Join(filepath.Dir(repoRoot), "fari", "bin", "faric")
		if _, err := os.Stat(sib); err == nil {
			bin, source = sib, "sibling"
		}
	}
	if bin == "" {
		tc.CompilerSource = "unavailable"
		return tc, ""
	}
	if abs, err := filepath.Abs(bin); err == nil {
		bin = abs
	}
	tc.CompilerSource = source
	if raw, err := os.ReadFile(bin); err == nil {
		tc.CompilerSHA256 = sha256Hex(raw)
	}
	if out, err := exec.Command(bin, "version").CombinedOutput(); err == nil {
		tc.CompilerVersion = strings.TrimSpace(string(out))
	}
	return tc, bin
}

func goEnvWith(goWork, goProxy string) []string {
	base := os.Environ()
	out := make([]string, 0, len(base)+2)
	for _, kv := range base {
		if strings.HasPrefix(kv, "GOWORK=") || strings.HasPrefix(kv, "GOPROXY=") {
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "GOWORK="+goWork, "GOPROXY="+goProxy)
	return out
}

func selectModuleReleaseTag(rec repoRecord, modulePath, moduleDir string) string {
	wantMajor := 0
	if m := reModMajorSuffix.FindStringSubmatch(modulePath); len(m) == 2 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			wantMajor = n
		}
	}
	matchesMajor := func(ver string) bool {
		if rest, ok := strings.CutPrefix(ver, "v"); ok {
			ver = rest
		}
		dot := strings.IndexByte(ver, '.')
		if dot <= 0 {
			return false
		}
		maj, err := strconv.Atoi(ver[:dot])
		if err != nil {
			return false
		}
		if wantMajor >= 2 {
			return maj == wantMajor
		}
		return maj == 0 || maj == 1
	}
	if moduleDir == "" {
		if rec.RootTag != "" && matchesMajor(rec.RootTag) {
			return rec.RootTag
		}
		if rec.ExactTag != "" && !strings.ContainsRune(rec.ExactTag, '/') && matchesMajor(rec.ExactTag) {
			return rec.ExactTag
		}
		if rec.RootTag != "" {
			return rec.RootTag
		}
		return rec.LatestTag
	}
	prefix := filepath.ToSlash(moduleDir) + "/v"
	var best string
	for _, t := range rec.ModuleTags {
		rest, ok := strings.CutPrefix(t, prefix)
		if !ok || strings.ContainsRune(rest, '/') {
			continue
		}
		if matchesMajor("v" + rest) {
			best = t
		}
	}
	return best
}

func parseGoSum(modDir string) (map[string]string, map[string]string) {
	zipSums := map[string]string{}
	modSums := map[string]string{}
	raw, err := os.ReadFile(filepath.Join(modDir, "go.sum"))
	if err != nil {
		return zipSums, modSums
	}
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		mod, ver, sum := fields[0], fields[1], fields[2]
		if trimmed, ok := strings.CutSuffix(ver, "/go.mod"); ok {
			modSums[mod+"\x00"+trimmed] = sum
		} else {
			zipSums[mod+"\x00"+ver] = sum
		}
	}
	return zipSums, modSums
}

func readSelectedModules(modDir, goWork, goProxy string) ([]selectedModule, error) {
	cmd := exec.Command("go", "list", "-mod=readonly", "-m", "-json", "all")
	cmd.Dir = modDir
	cmd.Env = goEnvWith(goWork, goProxy)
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
	zipSums, modSums := parseGoSum(modDir)
	dec := json.NewDecoder(&stdout)
	var out []selectedModule
	for {
		var item struct {
			Path     string `json:"Path"`
			Version  string `json:"Version"`
			Main     bool   `json:"Main"`
			Indirect bool   `json:"Indirect"`
			Replace  *struct {
				Path    string `json:"Path"`
				Version string `json:"Version"`
			} `json:"Replace"`
		}
		if err := dec.Decode(&item); err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}
		sm := selectedModule{
			Path:     item.Path,
			Version:  item.Version,
			Main:     item.Main,
			Indirect: item.Indirect,
		}
		if item.Replace != nil {
			sm.ReplacePath = item.Replace.Path
			sm.ReplaceVersion = item.Replace.Version
			if item.Replace.Version != "" && !isLocalReplacePath(item.Replace.Path) {
				sm.Replace = item.Replace.Path + "@" + item.Replace.Version
				sm.EffectivePath = item.Replace.Path
				sm.EffectiveVersion = item.Replace.Version
			} else {
				sm.Replace = item.Replace.Path
				sm.ReplaceLocal = true
				sm.EffectivePath = item.Replace.Path
			}
		}
		if !item.Main {
			if item.Replace != nil {
				if item.Replace.Version != "" && !isLocalReplacePath(item.Replace.Path) {
					sm.Checksum = zipSums[item.Replace.Path+"\x00"+item.Replace.Version]
					sm.GoModChecksum = modSums[item.Replace.Path+"\x00"+item.Replace.Version]
				}
			} else if item.Version != "" {
				sm.Checksum = zipSums[item.Path+"\x00"+item.Version]
				sm.GoModChecksum = modSums[item.Path+"\x00"+item.Version]
			}
		}
		out = append(out, sm)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Path != out[j].Path {
			return out[i].Path < out[j].Path
		}
		return out[i].Version < out[j].Version
	})
	return out, nil
}

func isSensitiveStdlib(pkg string) bool {
	if pkg == "net" || strings.HasPrefix(pkg, "net/") {
		return true
	}
	if pkg == "database/sql" || strings.HasPrefix(pkg, "database/sql/") {
		return true
	}
	switch pkg {
	case "os/exec", "plugin", "syscall", "unsafe", "time":
		return true
	}
	return false
}

func runGoListTargetDetails(tgt kernelTargetSpec, modDir, reposDir, goWork, goProxy string, includeTests, required bool) ([]string, []kernelPackageDeps, error) {
	expanded, out, _, err := runGoListTargetDetailsWithEdges(tgt, modDir, reposDir, goWork, goProxy, includeTests, required)
	return expanded, out, err
}

func runGoListTargetDetailsWithEdges(tgt kernelTargetSpec, modDir, reposDir, goWork, goProxy string, includeTests, required bool) ([]string, []kernelPackageDeps, []directEdge, error) {
	if fi, err := os.Stat(filepath.Join(modDir, "go.mod")); err != nil || fi.IsDir() {
		return nil, nil, nil, fmt.Errorf("missing go.mod in %s", filepath.ToSlash(tgt.ModuleDir))
	}
	env := goEnvWith(goWork, goProxy)

	rootCmd := exec.Command("go", "list", "-mod=readonly", "-f", `{{.ImportPath}}`, tgt.Pattern)
	rootCmd.Dir = modDir
	rootCmd.Env = env
	var rootOut, rootErr bytes.Buffer
	rootCmd.Stdout = &rootOut
	rootCmd.Stderr = &rootErr
	if err := rootCmd.Run(); err != nil {
		msg := strings.TrimSpace(rootErr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, nil, nil, errors.New(msg)
	}
	roots := map[string]bool{}
	var expanded []string
	for _, line := range strings.Split(strings.TrimSpace(rootOut.String()), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !roots[line] {
			roots[line] = true
			expanded = append(expanded, line)
		}
	}
	sort.Strings(expanded)
	if len(expanded) == 0 {
		if required {
			return nil, nil, nil, fmt.Errorf("unexpanded_pattern: required pattern %q expanded to zero packages", tgt.Pattern)
		}
		return nil, nil, nil, nil
	}

	args := []string{"list", "-mod=readonly", "-deps"}
	if includeTests {
		args = append(args, "-test")
	}
	args = append(args, "-json", tgt.Pattern)
	cmd := exec.Command("go", args...)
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
		return expanded, nil, nil, errors.New(msg)
	}

	type acc struct {
		direct     map[string]bool
		testDirect map[string]bool
		deps       map[string]bool
		sensStd    map[string]bool
	}
	byPkg := map[string]*acc{}
	getAcc := func(k string) *acc {
		a := byPkg[k]
		if a == nil {
			a = &acc{
				direct:     map[string]bool{},
				testDirect: map[string]bool{},
				deps:       map[string]bool{},
				sensStd:    map[string]bool{},
			}
			byPkg[k] = a
		}
		return a
	}

	var rawPkgs []goListPkgMeta
	dec := json.NewDecoder(&stdout)
	for {
		var p goListPkgMeta
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return expanded, nil, nil, err
		}
		rawPkgs = append(rawPkgs, p)
	}

	goModCache, err := queryGoEnvField(modDir, env, "GOMODCACHE")
	if err != nil {
		return expanded, nil, nil, fmt.Errorf("go env GOMODCACHE: %w", err)
	}
	var auditedRoot moduleOwner
	for _, p := range rawPkgs {
		if p.Module != nil && p.Module.Main && (roots[p.ImportPath] || (p.ForTest != "" && roots[p.ForTest])) {
			auditedRoot = convertModuleMeta(p.Module, reposDir, modDir, goModCache)
			break
		}
	}
	own := resolveOwnershipFromGoList(rawPkgs, roots, auditedRoot, ownershipScanOptions{
		ModDir:        modDir,
		ReposDir:      reposDir,
		GoWork:        goWork,
		GoProxy:       goProxy,
		Pattern:       tgt.Pattern,
		IncludeTests:  includeTests,
		Required:      required,
		FailOnReplace: true,
		Repo:          tgt.Repo,
		ModuleDir:     tgt.ModuleDir,
	}, goModCache)
	var replaceViolations []ownershipViolation
	for _, v := range own.Violations {
		if v.Kind == "module_replace" {
			replaceViolations = append(replaceViolations, v)
			continue
		}
		return expanded, nil, nil, fmt.Errorf("%s: %s", v.Kind, v.Detail)
	}

	for _, p := range rawPkgs {
		baseImp := normalizePkgName(p.ImportPath)
		if !includeTests {
			if !roots[p.ImportPath] {
				continue
			}
		} else {
			if !roots[baseImp] && !roots[p.ForTest] {
				continue
			}
			if p.ForTest != "" && roots[p.ForTest] {
				baseImp = p.ForTest
			}
		}
		a := getAcc(baseImp)
		if p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test") {
			for _, d := range p.Imports {
				d = normalizePkgName(d)
				if d != "" && d != baseImp {
					a.direct[d] = true
				}
			}
		}
		for _, d := range p.TestImports {
			d = normalizePkgName(d)
			if d != "" && d != baseImp {
				a.testDirect[d] = true
			}
		}
		for _, d := range p.XTestImports {
			d = normalizePkgName(d)
			if d != "" && d != baseImp {
				a.testDirect[d] = true
			}
		}
		for _, d := range p.Deps {
			d = normalizePkgName(d)
			if d == "" || d == baseImp {
				continue
			}
			if isStdlibPkg(d) {
				if isSensitiveStdlib(d) {
					a.sensStd[d] = true
				}
				continue
			}
			a.deps[d] = true
		}
	}

	out := make([]kernelPackageDeps, 0, len(byPkg))
	matchedReplace := make([]bool, len(replaceViolations))
	for imp, a := range byPkg {
		owner := own.Owners[imp]
		var pkgEdges []directEdge
		for _, e := range own.DirectEdges {
			if e.From == imp {
				pkgEdges = append(pkgEdges, e)
			}
		}
		var pkgViolations []ownershipViolation
		for i, v := range replaceViolations {
			if v.Package == imp || a.deps[v.Package] {
				pkgViolations = append(pkgViolations, v)
				matchedReplace[i] = true
			}
		}
		out = append(out, kernelPackageDeps{
			Repo:                tgt.Repo,
			ModuleDir:           filepath.ToSlash(tgt.ModuleDir),
			Layer:               tgt.Layer,
			Pattern:             tgt.Pattern,
			ImportPath:          imp,
			OwnerModule:         owner.Path,
			OwnerVersion:        owner.Version,
			OwnerDir:            owner.Dir,
			AuditedRootModule:   auditedRoot.Path,
			DirectImports:       sortedKeys(a.direct),
			TestDirectImports:   sortedKeys(a.testDirect),
			DirectEdges:         pkgEdges,
			OwnershipViolations: pkgViolations,
			Deps:                sortedKeys(a.deps),
			SensitiveStdlibDeps: sortedKeys(a.sensStd),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ImportPath < out[j].ImportPath })
	if len(out) > 0 {
		for i, v := range replaceViolations {
			if !matchedReplace[i] {
				out[0].OwnershipViolations = append(out[0].OwnershipViolations, v)
			}
		}
	}
	return expanded, out, own.DirectEdges, nil
}

func hasSymlinkWithinRepo(repoDir, relSlash string) bool {
	cur := repoDir
	for _, part := range strings.Split(relSlash, "/") {
		if part == "" || part == "." {
			continue
		}
		cur = filepath.Join(cur, part)
		fi, err := os.Lstat(cur)
		if err != nil || fi.Mode()&os.ModeSymlink != 0 {
			return true
		}
	}
	return false
}

func stripStrictCSSHeader(raw []byte) (headerPrefix, body []byte, ok bool) {
	idx := bytes.IndexByte(raw, '\n')
	var line []byte
	if idx < 0 {
		line = raw
		headerPrefix = raw
	} else {
		line = raw[:idx]
		headerPrefix = raw[:idx+1]
		body = raw[idx+1:]
	}
	line = bytes.TrimSuffix(line, []byte("\r"))
	if !bytes.HasPrefix(line, []byte("/* Code generated by faricss.")) || !bytes.HasSuffix(line, []byte("*/")) {
		return nil, nil, false
	}
	if bytes.Index(line, []byte("*/")) != len(line)-2 {
		return nil, nil, false
	}
	if !reCSSCodeGenMarker.Match(line) {
		return nil, nil, false
	}
	return headerPrefix, body, true
}

func sanitizeFaricErr(stderr []byte, err error, tmpDir, srcAbs, srcRel string) string {
	msg := strings.TrimSpace(string(stderr))
	if msg == "" && err != nil {
		msg = err.Error()
	}
	if tmpDir != "" {
		msg = strings.ReplaceAll(msg, tmpDir, "<tmp>")
	}
	if srcAbs != "" && srcRel != "" {
		msg = strings.ReplaceAll(msg, srcAbs, srcRel)
	}
	if nl := strings.IndexByte(msg, '\n'); nl >= 0 {
		msg = strings.TrimSpace(msg[:nl])
	}
	if len(msg) > 160 {
		msg = msg[:160]
	}
	return msg
}

func regenerateWithFaric(faricBin, headerKind, srcAbs, srcRel, pkgName string, raw []byte) (status, regenSHA, note string) {
	return regenerateWithFaricSpec(faricBin, headerKind, srcAbs, srcRel, pkgName, fariGenSpec{}, raw)
}

func regenerateWithFaricSpec(faricBin, headerKind, srcAbs, srcRel, pkgName string, spec fariGenSpec, raw []byte) (status, regenSHA, note string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var (
		regen    []byte
		stderr   bytes.Buffer
		tmpDir   string
		err      error
		isEmitGo = headerKind == "fari5-go" && isFari5EmitGo(raw)
	)
	switch {
	case isEmitGo:
		target := ""
		if tm := reFari5Target.FindSubmatch(raw); len(tm) == 2 {
			target = string(tm[1])
		}
		if target != "go_lib" && target != "go_app" {
			return "header_only_unverified", "", "unsupported Fari 5 target " + target
		}
		tmpDir, err = os.MkdirTemp("", "farisite-regen-*")
		if err != nil {
			return "regeneration_failed", "", "mktemp failed"
		}
		defer os.RemoveAll(tmpDir)
		outFile := filepath.Join(tmpDir, "out.go")
		cmd := exec.CommandContext(ctx, faricBin, "app", "-experimental-app", "-target", target, "-package", pkgName, "-o", outFile, filepath.Base(srcAbs))
		cmd.Dir = filepath.Dir(srcAbs)
		cmd.Stderr = &stderr
		if err = cmd.Run(); err != nil {
			return "regeneration_failed", "", "faric app failed: " + sanitizeFaricErr(stderr.Bytes(), err, tmpDir, srcAbs, srcRel)
		}
		regen, err = os.ReadFile(outFile)
		if err != nil {
			return "regeneration_failed", "", "read regenerated output failed"
		}
		regenSHA = sha256Hex(regen)
		if bytes.Equal(regen, raw) {
			return "verified_regenerated", regenSHA, ""
		}
		return "regeneration_mismatch", regenSHA, "regenerated bytes differ from committed file"

	case headerKind == "fari1-go" || headerKind == "fari2-go" || headerKind == "fari4-go" || headerKind == "fari5-go":
		args := []string{"go"}
		targetFlag := ""
		if headerKind == "fari4-go" {
			targetFlag = fari4GoTargetFlag(raw)
			if targetFlag != "" {
				args = append(args, targetFlag)
			}
		}
		args = append(args, "-package", pkgName)
		if targetFlag == "" && spec.fn != "" {
			args = append(args, "-func", spec.fn)
		}
		if (targetFlag == "" || targetFlag == "-html") && spec.route != "" {
			args = append(args, "-route", spec.route)
		}
		args = append(args, filepath.Base(srcAbs))
		cmd := exec.CommandContext(ctx, faricBin, args...)
		cmd.Dir = filepath.Dir(srcAbs)
		var stdout bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err = cmd.Run(); err != nil {
			return "regeneration_failed", "", "faric go failed: " + sanitizeFaricErr(stderr.Bytes(), err, "", srcAbs, srcRel)
		}
		regen = stdout.Bytes()
		regenSHA = sha256Hex(regen)
		if bytes.Equal(regen, raw) {
			return "verified_regenerated", regenSHA, ""
		}
		return "regeneration_mismatch", regenSHA, "regenerated bytes differ from committed file"

	case headerKind == "fari4-css":
		hdr, body, ok := stripStrictCSSHeader(raw)
		if !ok {
			return "regeneration_mismatch", "", "CSS line 1 header is malformed or contains trailing content"
		}
		cmd := exec.CommandContext(ctx, faricBin, "css", filepath.Base(srcAbs))
		cmd.Dir = filepath.Dir(srcAbs)
		var stdout bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err = cmd.Run(); err != nil {
			return "regeneration_failed", "", "faric css failed: " + sanitizeFaricErr(stderr.Bytes(), err, "", srcAbs, srcRel)
		}
		regen = stdout.Bytes()
		full := make([]byte, 0, len(hdr)+len(regen))
		full = append(full, hdr...)
		full = append(full, regen...)
		regenSHA = sha256Hex(full)
		if bytes.Equal(regen, body) {
			return "verified_regenerated", regenSHA, ""
		}
		return "regeneration_mismatch", regenSHA, "regenerated CSS body differs from committed file"

	default:
		return "header_only_unverified", "", "no live regenerator for header kind " + headerKind
	}
}

func scanKernelGeneratedSources(repoName, repoDir, faricBin, compilerSHA string, verifyRegen bool) ([]kernelGeneratedSource, map[string]bool, error) {
	fariBySHA := map[string][]string{}
	manifestByOut := map[string]fariGenSpec{}
	manifestDups := map[string]bool{}
	type genCand struct {
		abs       string
		rel       string
		ext       string
		head      []byte
		isSymlink bool
	}
	var cands []genCand
	err := filepath.WalkDir(repoDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		isSym := d.Type()&os.ModeSymlink != 0
		if d.IsDir() {
			if shouldSkipDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(d.Name())
		if ext == ".fari" {
			if isSym {
				// Never index symlinked .fari sources as matching source evidence.
				return nil
			}
			raw, rerr := os.ReadFile(p)
			if rerr != nil {
				return rerr
			}
			rel, rerr := filepath.Rel(repoDir, p)
			if rerr != nil {
				return rerr
			}
			sum := sha256Hex(raw)
			fariBySHA[sum] = append(fariBySHA[sum], filepath.ToSlash(rel))
			return nil
		}
		if ext == ".json" && !isSym && isFariGenManifestName(d.Name()) {
			indexFariGenManifest(repoDir, p, manifestByOut, manifestDups)
			return nil
		}
		if ext != ".go" && ext != ".css" {
			return nil
		}
		if isSym {
			if fi, serr := os.Stat(p); serr != nil || fi.IsDir() {
				return nil
			}
		}
		f, oerr := os.Open(p)
		if oerr != nil {
			return oerr
		}
		head := make([]byte, 2048)
		n, rerr := f.Read(head)
		_ = f.Close()
		if rerr != nil && !errors.Is(rerr, io.EOF) {
			return rerr
		}
		head = head[:n]
		if ext == ".go" {
			if !reGoCodeGenMarker.Match(head) {
				return nil
			}
		} else {
			isCSSGen := reCSSCodeGenMarker.Match(head) ||
				(bytes.Contains(head, []byte("Code generated by faricss")) && bytes.Contains(head, []byte("DO NOT EDIT")))
			if !isCSSGen {
				return nil
			}
		}
		rel, rerr := filepath.Rel(repoDir, p)
		if rerr != nil {
			return rerr
		}
		cands = append(cands, genCand{abs: p, rel: filepath.ToSlash(rel), ext: ext, head: head, isSymlink: isSym})
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	for k := range fariBySHA {
		sort.Strings(fariBySHA[k])
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].rel < cands[j].rel })

	type regenJob struct {
		idx        int
		headerKind string
		srcAbs     string
		srcRel     string
		pkgName    string
		spec       fariGenSpec
		raw        []byte
	}
	out := make([]kernelGeneratedSource, len(cands))
	var jobs []regenJob

	for i, c := range cands {
		if c.isSymlink {
			out[i] = kernelGeneratedSource{
				Repo:               repoName,
				Path:               c.rel,
				HeaderKind:         "generated",
				SourceStatus:       "invalid_path",
				VerificationStatus: "invalid_path",
				Note:               "generated file is a symlink",
			}
			continue
		}
		raw, rerr := os.ReadFile(c.abs)
		if rerr != nil {
			return nil, nil, rerr
		}
		gs := kernelGeneratedSource{
			Repo:       repoName,
			Path:       c.rel,
			SHA256:     sha256Hex(raw),
			HeaderKind: "generated",
		}
		if c.ext == ".css" && bytes.Contains(c.head, []byte("faricss")) {
			gs.HeaderKind = "fari4-css"
		} else if c.ext == ".go" && bytes.Contains(c.head, []byte("fari5app/emitgo")) {
			gs.HeaderKind = "fari5-go"
		} else if c.ext == ".go" {
			if m := reFariAnyEditionGo.FindSubmatch(c.head); len(m) == 2 {
				gs.HeaderKind = "fari" + string(m[1]) + "-go"
			}
		}
		if m := reFari5SourceSHA.FindSubmatch(raw); len(m) == 2 {
			gs.SourceSHA256 = strings.ToLower(string(m[1]))
		} else if m := reFari4SourceSHA.FindSubmatch(c.head); len(m) == 2 {
			gs.SourceSHA256 = strings.ToLower(string(m[1]))
		}
		if m := reFariCSSSources.FindSubmatch(c.head); len(m) == 2 {
			gs.SourceRef = strings.TrimSpace(string(m[1]))
		}

		switch {
		case gs.SourceSHA256 != "":
			if paths := fariBySHA[gs.SourceSHA256]; len(paths) > 0 {
				gs.SourceStatus = "matched"
				gs.SourcePaths = append([]string{}, paths...)
				gs.VerifiedSourcePath = paths[0]
				gs.SourceDigests = make([]namedDigest, len(paths))
				for pi, sp := range paths {
					gs.SourceDigests[pi] = namedDigest{ID: sp, Path: sp, SHA256: gs.SourceSHA256}
				}
				gs.VerificationStatus = "header_only_unverified"
				gs.Note = "source digest matched; output bytes not verified by regeneration or reviewed digest pin"
				spec, hasSpec := manifestByOut[c.rel]
				matchedSrc := ""
				if len(paths) == 1 {
					matchedSrc = paths[0]
				} else if hasSpec && slices.Contains(paths, spec.srcRel) {
					matchedSrc = spec.srcRel
					gs.VerifiedSourcePath = spec.srcRel
				}
				if verifyRegen && faricBin != "" && isHexSHA256(compilerSHA) && matchedSrc != "" {
					eligible := false
					switch gs.HeaderKind {
					case "fari1-go", "fari2-go", "fari4-go":
						eligible = true
					case "fari5-go":
						if isFari5EmitGo(raw) {
							if tm := reFari5Target.FindSubmatch(raw); len(tm) == 2 && (string(tm[1]) == "go_lib" || string(tm[1]) == "go_app") {
								eligible = true
							}
						} else {
							eligible = true
						}
					}
					if eligible {
						if !hasSpec && (gs.HeaderKind == "fari1-go" || gs.HeaderKind == "fari2-go") {
							spec = lookupSiblingGoGenerateFlags(filepath.Dir(c.abs), filepath.Base(c.abs))
						}
						if pm := reGoPackageDecl.FindSubmatch(raw); len(pm) == 2 {
							jobs = append(jobs, regenJob{
								idx:        i,
								headerKind: gs.HeaderKind,
								srcAbs:     filepath.Join(repoDir, filepath.FromSlash(matchedSrc)),
								srcRel:     matchedSrc,
								pkgName:    string(pm[1]),
								spec:       spec,
								raw:        raw,
							})
						}
					}
				} else if len(paths) > 1 {
					gs.Note = "multiple .fari files match source_sha256; pin reviewed expected_generated_outputs"
				}
			} else {
				gs.SourceStatus = "source_digest_mismatch"
				gs.VerificationStatus = "source_digest_mismatch"
				gs.Note = "no .fari source in repo matches recorded source_sha256"
			}
		case gs.SourceRef != "":
			refs := strings.Split(gs.SourceRef, ",")
			var missing, invalid, found []string
			digByRel := map[string]string{}
			baseDir := filepath.Dir(c.abs)
			for _, ref := range refs {
				ref = strings.TrimSpace(ref)
				if ref == "" {
					continue
				}
				target := filepath.Join(baseDir, filepath.FromSlash(ref))
				rel, rerr := filepath.Rel(repoDir, target)
				if rerr != nil {
					invalid = append(invalid, ref)
					continue
				}
				relSlash := filepath.ToSlash(rel)
				if err := validateCleanRepoRelPath(relSlash); err != nil {
					invalid = append(invalid, ref)
					continue
				}
				if hasSymlinkWithinRepo(repoDir, relSlash) {
					if _, lerr := os.Lstat(target); lerr != nil {
						missing = append(missing, ref)
					} else {
						invalid = append(invalid, ref)
					}
					continue
				}
				fi, serr := os.Stat(target)
				if serr != nil || fi.IsDir() {
					missing = append(missing, ref)
					continue
				}
				sraw, srerr := os.ReadFile(target)
				if srerr != nil {
					missing = append(missing, ref)
					continue
				}
				if _, dup := digByRel[relSlash]; !dup {
					digByRel[relSlash] = sha256Hex(sraw)
					found = append(found, relSlash)
				}
			}
			sort.Strings(found)
			sort.Strings(missing)
			sort.Strings(invalid)
			if len(invalid) > 0 {
				gs.SourceStatus = "invalid_path"
				gs.VerificationStatus = "invalid_path"
				gs.Note = "invalid or symlinked referenced source(s): " + strings.Join(invalid, ", ")
			} else if len(missing) == 0 && len(found) > 0 {
				gs.SourceStatus = "matched"
				gs.SourcePaths = found
				gs.VerifiedSourcePath = strings.Join(found, ", ")
				gs.SourceDigests = make([]namedDigest, len(found))
				var bundle strings.Builder
				for fi, sp := range found {
					gs.SourceDigests[fi] = namedDigest{ID: sp, Path: sp, SHA256: digByRel[sp]}
					bundle.WriteString(sp)
					bundle.WriteByte('\t')
					bundle.WriteString(digByRel[sp])
					bundle.WriteByte('\n')
				}
				if len(found) == 1 {
					gs.SourceSHA256 = digByRel[found[0]]
				} else {
					gs.SourceSHA256 = sha256Hex([]byte(bundle.String()))
				}
				if _, _, hdrOK := stripStrictCSSHeader(raw); !hdrOK {
					gs.VerificationStatus = "regeneration_mismatch"
					gs.Note = "CSS line 1 header is malformed or contains trailing content"
				} else {
					gs.VerificationStatus = "header_only_unverified"
					gs.Note = "CSS source(s) exist; output bytes not verified by regeneration or reviewed digest pin"
					if verifyRegen && faricBin != "" && isHexSHA256(compilerSHA) && gs.HeaderKind == "fari4-css" && len(found) == 1 {
						jobs = append(jobs, regenJob{
							idx:        i,
							headerKind: gs.HeaderKind,
							srcAbs:     filepath.Join(repoDir, filepath.FromSlash(found[0])),
							srcRel:     found[0],
							raw:        raw,
						})
					}
				}
			} else {
				gs.SourceStatus = "source_missing"
				gs.VerificationStatus = "source_missing"
				gs.Note = "missing referenced source(s): " + strings.Join(missing, ", ")
			}
		default:
			gs.SourceStatus = "no_source_digest"
			gs.VerificationStatus = "no_source_digest"
			gs.Note = "generated file does not declare a verifiable source digest"
		}
		out[i] = gs
	}

	verifiedFlags := make([]bool, len(cands))
	if len(jobs) > 0 {
		workers := runtime.GOMAXPROCS(0)
		if workers < 1 {
			workers = 1
		}
		if workers > 4 {
			workers = 4
		}
		if workers > len(jobs) {
			workers = len(jobs)
		}
		ch := make(chan regenJob, len(jobs))
		for _, j := range jobs {
			ch <- j
		}
		close(ch)
		var wg sync.WaitGroup
		wg.Add(workers)
		for w := 0; w < workers; w++ {
			go func() {
				defer wg.Done()
				for j := range ch {
					st, rsha, note := regenerateWithFaricSpec(faricBin, j.headerKind, j.srcAbs, j.srcRel, j.pkgName, j.spec, j.raw)
					out[j.idx].VerificationStatus = st
					out[j.idx].RegeneratedSHA256 = rsha
					out[j.idx].RegeneratedCompilerSHA256 = compilerSHA
					out[j.idx].Note = note
					if st == "verified_regenerated" {
						verifiedFlags[j.idx] = true
					}
				}
			}()
		}
		wg.Wait()
	}

	inProcessVerified := map[string]bool{}
	for i, ok := range verifiedFlags {
		if ok {
			inProcessVerified[repoName+"/"+out[i].Path] = true
		}
	}
	return out, inProcessVerified, nil
}

func scanKernelHelperLock(repo, path, repoDir string) kernelHelperLock {
	hl := kernelHelperLock{Repo: repo, Path: path}
	if repoDir == "" {
		return hl
	}
	raw, err := os.ReadFile(filepath.Join(repoDir, filepath.FromSlash(path)))
	if err != nil {
		return hl
	}
	hl.Installed = true
	hl.SHA256 = sha256Hex(raw)
	var parsed struct {
		SchemaVersion int               `json:"schema_version"`
		IndexSHA256   string            `json:"index_sha256"`
		Packages      []helperLockPkg   `json:"packages"`
		Models        []helperLockModel `json:"models"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		hl.Error = err.Error()
		return hl
	}
	hl.SchemaVersion = parsed.SchemaVersion
	if len(parsed.Models) > 0 {
		hl.Kind = "models"
		sort.Slice(parsed.Models, func(i, j int) bool { return parsed.Models[i].EmbedPath < parsed.Models[j].EmbedPath })
		hl.ModelCount = len(parsed.Models)
		hl.Models = parsed.Models
	} else if parsed.IndexSHA256 != "" || len(parsed.Packages) > 0 {
		hl.Kind = "extensions"
		hl.IndexSHA256 = parsed.IndexSHA256
		sort.Slice(parsed.Packages, func(i, j int) bool { return parsed.Packages[i].Name < parsed.Packages[j].Name })
		hl.PackageCount = len(parsed.Packages)
		hl.Packages = parsed.Packages
	}
	return hl
}

func buildKernelQualificationProfile(reposDir, repoRoot string, spec *kernelProfileSpec, goWork, goProxy, faricFlag string, noDeps, noGen, verifyRegen bool, evalTime time.Time, expiresAt string) (*kernelQualificationProfile, map[string]bool, error) {
	excludedSet := map[string]bool{}
	excludedPaths := []string{"apps/", ".git/", "vendor/", "node_modules/", "dist/", "site/dist/", "target/", "testdata/"}
	for _, m := range spec.ExcludeModules {
		sl := filepath.ToSlash(m)
		excludedSet[sl] = true
		excludedPaths = append(excludedPaths, sl)
	}
	sort.Strings(excludedPaths)

	cc := caseCounts{Known: false}
	if spec.CaseCounts != nil {
		cc = *spec.CaseCounts
	}
	tc, faricBin := probeToolchain(faricFlag, repoRoot)
	inProcessVerifiedGen := map[string]bool{}
	prof := &kernelQualificationProfile{
		SchemaVersion: kernelProfileSchema,
		ProfileName:   spec.ProfileName,
		ScannedAt:     evalTime.UTC().Format(time.RFC3339Nano),
		EvaluatedAt:   evalTime.UTC().Format(time.RFC3339Nano),
		ExpiresAt:     expiresAt,
		ScanOptions:   scanOptions{GoWork: goWork, GoProxy: goProxy, NoDeps: noDeps, NoGen: noGen},
		Toolchain:     tc,
		CheckerPolicy: checkerPolicyIdentity{
			Module:          archpolicy.FariModule,
			Edition:         archpolicy.FariEdition,
			SourceSHA256:    archpolicy.FariSourceDigest,
			InterfaceDigest: archpolicy.FariInterfaceDigest,
			PlanDigest:      archpolicy.FariPlanDigest,
		},
		PolicyPins:           []measuredPolicyPin{},
		ExcludedPaths:        excludedPaths,
		Repos:                []kernelRepoRecord{},
		Modules:              []kernelModuleRecord{},
		GoMinimums:           map[string][]string{},
		Targets:              []expandedTarget{},
		PlannedUnavailable:   append([]plannedTargetSpec{}, spec.PlannedUnavailable...),
		RuntimeHandoffs:      append([]runtimeHandoff{}, spec.RuntimeHandoffs...),
		ProtocolVersions:     append([]protocolVersion{}, spec.ProtocolVersions...),
		VerificationCommands: append([]verificationCommand{}, spec.VerificationCommands...),
		CaseCounts:           cc,
	}

	repoSet := map[string]bool{}
	for _, r := range spec.Repos {
		if r != "" {
			repoSet[r] = true
		}
	}
	for _, t := range spec.RequiredTargets {
		repoSet[t.Repo] = true
	}
	for _, t := range spec.OptionalTargets {
		repoSet[t.Repo] = true
	}
	repoNames := sortedKeys(repoSet)
	installed := map[string]string{}

	for _, name := range repoNames {
		if name == "apps" || strings.Contains(name, "/") || strings.Contains(name, "..") {
			continue
		}
		dir := filepath.Join(reposDir, name)
		fi, err := os.Stat(dir)
		if err != nil || !fi.IsDir() {
			prof.MissingRepos = append(prof.MissingRepos, name)
			continue
		}
		if realDir, rerr := filepath.EvalSymlinks(dir); rerr == nil {
			dir = realDir
		} else {
			return nil, nil, fmt.Errorf("resolve repo root %s: %w", name, rerr)
		}
		installed[name] = dir
		rec := inspectRepo(name, dir)
		prof.Repos = append(prof.Repos, kernelRepoRecord{
			Name:         rec.Name,
			HeadSHA:      rec.HeadSHA,
			Branch:       rec.Branch,
			ObjectFormat: rec.ObjectFormat,
			ExactTag:     rec.ExactTag,
			LatestTag:    rec.LatestTag,
			RootTag:      rec.RootTag,
			CommitsAhead: rec.CommitsAhead,
			Clean:        rec.DirtyCount == 0,
			DirtyCount:   rec.DirtyCount,
			ModuleTags:   rec.ModuleTags,
		})

		mods, err := scanRepoModules(name, dir, rec, excludedSet)
		if err != nil {
			return nil, nil, fmt.Errorf("scan modules in %s: %w", name, err)
		}
		for _, m := range mods {
			modDir := ""
			if m.IsNested {
				rel := strings.TrimPrefix(m.GoModPath, name+"/")
				modDir = strings.TrimSuffix(rel, "/go.mod")
			}
			km := kernelModuleRecord{
				Repo:       m.Repo,
				ModuleDir:  modDir,
				GoModPath:  m.GoModPath,
				Module:     m.Module,
				IsNested:   m.IsNested,
				GoVersion:  m.GoVersion,
				ReleaseTag: selectModuleReleaseTag(rec, m.Module, modDir),
				Requires:   m.Requires,
				Replaces:   m.Replaces,
			}
			for _, rep := range m.Replaces {
				if rep.Local {
					km.HasLocalReplace = true
					break
				}
			}
			if !noDeps {
				absModDir := dir
				if modDir != "" {
					absModDir = filepath.Join(dir, filepath.FromSlash(modDir))
				}
				if sel, serr := readSelectedModules(absModDir, goWork, goProxy); serr != nil {
					km.BuildListError = serr.Error()
				} else {
					km.SelectedModules = sel
				}
			}
			prof.Modules = append(prof.Modules, km)
			gv := m.GoVersion
			if gv == "" {
				gv = "unspecified"
			}
			prof.GoMinimums[gv] = append(prof.GoMinimums[gv], m.Module)
			for _, req := range m.Requires {
				prof.ModuleEdges = append(prof.ModuleEdges, archEdge{
					Layer:    "module",
					From:     m.Module,
					To:       req.Module,
					Version:  req.Version,
					Indirect: req.Indirect,
					Via:      m.GoModPath,
				})
			}
		}

		if !noGen {
			gens, verified, err := scanKernelGeneratedSources(name, dir, faricBin, tc.CompilerSHA256, verifyRegen)
			if err != nil {
				return nil, nil, fmt.Errorf("scan generated sources in %s: %w", name, err)
			}
			prof.GeneratedSources = append(prof.GeneratedSources, gens...)
			for k := range verified {
				inProcessVerifiedGen[k] = true
			}
		}
	}
	for gv := range prof.GoMinimums {
		sort.Strings(prof.GoMinimums[gv])
	}

	// Policy pins: measure strictly from scanned repository checkouts on disk,
	// never substituting the compiled checker binary's embedded constants.
	// Checker identity is recorded separately in prof.CheckerPolicy.
	measurePolicyPin := func(pp policyPinSpec) measuredPolicyPin {
		mp := measuredPolicyPin{
			ID:            pp.ID,
			Kind:          pp.Kind,
			Repo:          pp.Repo,
			Path:          pp.Path,
			GeneratedPath: pp.GeneratedPath,
			Owner:         pp.Owner,
			Status:        "missing",
		}
		if pp.Repo == "" || pp.Path == "" {
			return mp
		}
		rdir, ok := installed[pp.Repo]
		if !ok {
			mp.Status = "not_installed"
			if pp.GeneratedPath != "" {
				mp.GeneratedStatus = "not_installed"
			}
			return mp
		}
		if err := validateCleanRepoRelPath(pp.Path); err == nil {
			full := filepath.Join(rdir, filepath.FromSlash(pp.Path))
			if lfi, lerr := os.Lstat(full); lerr == nil && lfi.Mode()&os.ModeSymlink != 0 {
				mp.Status = "invalid_path"
			} else if raw, rerr := os.ReadFile(full); rerr == nil {
				mp.SHA256 = sha256Hex(raw)
				mp.Status = "present"
			}
		} else {
			mp.Status = "invalid_path"
		}
		if pp.GeneratedPath != "" {
			mp.GeneratedStatus = "missing"
			if err := validateCleanRepoRelPath(pp.GeneratedPath); err == nil {
				gfull := filepath.Join(rdir, filepath.FromSlash(pp.GeneratedPath))
				if lfi, lerr := os.Lstat(gfull); lerr == nil && lfi.Mode()&os.ModeSymlink != 0 {
					mp.GeneratedStatus = "invalid_path"
				} else if graw, gerr := os.ReadFile(gfull); gerr == nil {
					mp.GeneratedSHA256 = sha256Hex(graw)
					mp.GeneratedStatus = "present"
					if m := reFari5Edition.FindSubmatch(graw); len(m) == 2 {
						mp.Edition = string(m[1])
					}
					if m := reFari5SourceSHA.FindSubmatch(graw); len(m) == 2 {
						mp.GeneratedSourceDigest = strings.ToLower(string(m[1]))
					}
					if m := reFari5InterfaceSHA.FindSubmatch(graw); len(m) == 2 {
						mp.InterfaceDigest = strings.ToLower(string(m[1]))
					}
					if m := reFari5PlanSHA.FindSubmatch(graw); len(m) == 2 {
						mp.PlanDigest = strings.ToLower(string(m[1]))
					}
				}
			} else {
				mp.GeneratedStatus = "invalid_path"
			}
		}
		return mp
	}
	hasArchPolicySpec := false
	for _, pp := range spec.PolicyPins {
		if pp.ID == "archpolicy" {
			hasArchPolicySpec = true
		}
		prof.PolicyPins = append(prof.PolicyPins, measurePolicyPin(pp))
	}
	if !hasArchPolicySpec && repoSet["catena"] {
		prof.PolicyPins = append(prof.PolicyPins, measurePolicyPin(policyPinSpec{
			ID:            "archpolicy",
			Kind:          "archpolicy",
			Repo:          "catena",
			Path:          "cmd/farisite/archpolicy/archpolicy.fari",
			GeneratedPath: "cmd/farisite/archpolicy/archpolicy_gen.go",
			Owner:         "catena",
		}))
	}

	// Runtime handoff lookup for runtime targets.
	handoffByID := map[string]runtimeHandoff{}
	for _, h := range spec.RuntimeHandoffs {
		handoffByID[h.ID] = h
	}

	// Expand targets: prod/provider first, then test, then runtime.
	type targetWork struct {
		spec     kernelTargetSpec
		required bool
	}
	var allTargets []targetWork
	for _, t := range spec.RequiredTargets {
		allTargets = append(allTargets, targetWork{spec: t, required: true})
	}
	for _, t := range spec.OptionalTargets {
		allTargets = append(allTargets, targetWork{spec: t, required: false})
	}
	layerRank := func(l string) int {
		switch l {
		case "pure_prod":
			return 0
		case "provider":
			return 1
		case "test":
			return 2
		default:
			return 3
		}
	}
	sort.Slice(allTargets, func(i, j int) bool {
		ri, rj := layerRank(allTargets[i].spec.Layer), layerRank(allTargets[j].spec.Layer)
		if ri != rj {
			return ri < rj
		}
		return targetIdentityKey(allTargets[i].spec.Repo, allTargets[i].spec.ModuleDir, allTargets[i].spec.Layer, allTargets[i].spec.Pattern) <
			targetIdentityKey(allTargets[j].spec.Repo, allTargets[j].spec.ModuleDir, allTargets[j].spec.Layer, allTargets[j].spec.Pattern)
	})

	prodDepsIdx := map[string]map[string]bool{}
	prodStdIdx := map[string]map[string]bool{}

	for _, tw := range allTargets {
		t := tw.spec
		et := expandedTarget{
			ID:               t.ID,
			Repo:             t.Repo,
			ModuleDir:        filepath.ToSlash(t.ModuleDir),
			Layer:            t.Layer,
			Pattern:          t.Pattern,
			Required:         tw.required,
			HandoffOwner:     t.HandoffOwner,
			Milestone:        t.Milestone,
			ExpectedPackages: append([]string{}, t.ExpectedPackages...),
		}
		sort.Strings(et.ExpectedPackages)

		if t.Layer == "runtime" {
			if h, ok := handoffByID[t.Pattern]; ok {
				et.ExpandedPackages = []string{h.ID}
				et.Status = "ok"
			} else {
				et.Status = "missing_target"
				et.Error = "runtime handoff not declared: " + t.Pattern
			}
			et.MissingPackages = diffMissing(et.ExpectedPackages, et.ExpandedPackages)
			prof.Targets = append(prof.Targets, et)
			continue
		}

		rdir, ok := installed[t.Repo]
		if !ok {
			et.Status = "missing_repo"
			et.MissingPackages = append([]string{}, et.ExpectedPackages...)
			prof.Targets = append(prof.Targets, et)
			continue
		}
		modDir := rdir
		if t.ModuleDir != "" {
			modDir = filepath.Join(rdir, filepath.FromSlash(t.ModuleDir))
		}
		if fi, err := os.Stat(filepath.Join(modDir, "go.mod")); err != nil || fi.IsDir() {
			et.Status = "missing_module"
			et.Error = "missing go.mod in " + formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern)
			et.MissingPackages = append([]string{}, et.ExpectedPackages...)
			prof.Targets = append(prof.Targets, et)
			continue
		}
		if noDeps {
			et.Status = "skipped"
			et.MissingPackages = append([]string{}, et.ExpectedPackages...)
			prof.Targets = append(prof.Targets, et)
			continue
		}
		includeTests := t.Layer == "test"
		expanded, pkgs, edges, err := runGoListTargetDetailsWithEdges(t, modDir, reposDir, goWork, goProxy, includeTests, tw.required)
		et.ExpandedPackages = expanded
		et.MissingPackages = diffMissing(et.ExpectedPackages, expanded)
		if err != nil {
			et.Status = "error"
			et.Error = err.Error()
			prof.Packages.Errors = append(prof.Packages.Errors, fmt.Sprintf("%s: %v", formatTargetIdentity(t.Repo, t.ModuleDir, t.Layer, t.Pattern), err))
		} else if len(expanded) == 0 {
			et.Status = "empty"
		} else {
			et.Status = "ok"
		}
		prof.Targets = append(prof.Targets, et)

		if !includeTests {
			prof.Packages.ProdEdges = append(prof.Packages.ProdEdges, edges...)
			for _, p := range pkgs {
				prof.Packages.Prod = append(prof.Packages.Prod, p)
				key := p.Repo + "\x00" + p.ModuleDir + "\x00" + p.ImportPath
				prodDepsIdx[key] = toBoolSet(p.Deps)
				prodStdIdx[key] = toBoolSet(p.SensitiveStdlibDeps)
			}
		} else {
			prof.Packages.TestEdges = append(prof.Packages.TestEdges, edges...)
			for _, p := range pkgs {
				key := p.Repo + "\x00" + p.ModuleDir + "\x00" + p.ImportPath
				if bdeps, has := prodDepsIdx[key]; has {
					p.HasProdPeer = true
					for _, d := range p.Deps {
						if !bdeps[d] {
							p.TestOnlyDeps = append(p.TestOnlyDeps, d)
						}
					}
					sort.Strings(p.TestOnlyDeps)
					bstd := prodStdIdx[key]
					for _, d := range p.SensitiveStdlibDeps {
						if !bstd[d] {
							p.TestOnlyStdlibDeps = append(p.TestOnlyStdlibDeps, d)
						}
					}
					sort.Strings(p.TestOnlyStdlibDeps)
				}
				prof.Packages.Test = append(prof.Packages.Test, p)
			}
		}
	}

	for _, ev := range spec.Evidence {
		dep := kernelEvidenceDep{
			ID:          ev.ID,
			Kind:        ev.Kind,
			Repo:        ev.Repo,
			Path:        ev.Path,
			Owner:       ev.Owner,
			Required:    true,
			ExpiresAt:   ev.ExpiresAt,
			RequiredFor: append([]string{}, ev.RequiredFor...),
			Note:        ev.Note,
		}
		sort.Strings(dep.RequiredFor)
		if ev.Repo != "" {
			if err := validateCleanRepoRelPath(ev.Path); err != nil {
				dep.Status = "invalid_path"
			} else if rdir, ok := installed[ev.Repo]; !ok {
				dep.Status = "not_installed"
			} else if full := filepath.Join(rdir, filepath.FromSlash(ev.Path)); func() bool {
				lfi, lerr := os.Lstat(full)
				return lerr == nil && lfi.Mode()&os.ModeSymlink != 0
			}() {
				dep.Status = "invalid_path"
			} else if raw, err := os.ReadFile(full); err != nil {
				dep.Status = "missing"
			} else {
				dep.Status = "present"
				dep.SHA256 = sha256Hex(raw)
			}
		} else {
			dep.Status = "external_ref"
		}
		prof.Evidence = append(prof.Evidence, dep)
	}

	for _, ls := range spec.HelperLocks {
		prof.HelperLocks = append(prof.HelperLocks, scanKernelHelperLock(ls.Repo, ls.Path, installed[ls.Repo]))
	}

	owners := map[string]bool{}
	for _, t := range prof.Targets {
		if strings.TrimSpace(t.HandoffOwner) != "" {
			owners[t.HandoffOwner] = true
		}
	}
	for _, h := range prof.RuntimeHandoffs {
		if strings.TrimSpace(h.DecisionOwner) != "" {
			owners[h.DecisionOwner] = true
		}
	}
	for _, e := range prof.Evidence {
		if strings.TrimSpace(e.Owner) != "" {
			owners[e.Owner] = true
		}
	}
	for _, pp := range prof.PolicyPins {
		if strings.TrimSpace(pp.Owner) != "" {
			owners[pp.Owner] = true
		}
	}
	prof.AuthorityOwners = sortedKeys(owners)

	sortKernelProfile(prof)
	digest, err := computeKernelProfileDigest(prof)
	if err != nil {
		return nil, nil, err
	}
	prof.StructuralSHA256 = digest
	return prof, inProcessVerifiedGen, nil
}
