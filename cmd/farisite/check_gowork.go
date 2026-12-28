package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type goWorkFinding struct {
	Path   string `json:"path"`
	Line   int    `json:"line"`
	Col    int    `json:"col"`
	Func   string `json:"func"`
	Subcmd string `json:"subcmd"`
	Reason string `json:"reason"`
}

type goWorkBaselineEntry struct {
	Path string `json:"path"`
	Func string `json:"func"`
}

type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, ",") }
func (s *stringSliceFlag) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			*s = append(*s, p)
		}
	}
	return nil
}

var goWorkIgnoredSubcmds = map[string]bool{
	"env":     true,
	"version": true,
	"clean":   true,
	"doc":     true,
	"bug":     true,
	"fmt":     true,
	"help":    true,
}

func runCheckGoWork(args []string, stdout io.Writer) error {
	fsFlag := flag.NewFlagSet("farisite check-gowork", flag.ContinueOnError)
	fsFlag.SetOutput(io.Discard)
	var (
		dirs         stringSliceFlag
		reposFlag    string
		specFlag     string
		repoFlag     string
		baselineFlag string
		formatFlag   string
	)
	fsFlag.Var(&dirs, "dir", "directory to scan (repeatable or comma-separated; defaults to Catena repo root)")
	fsFlag.StringVar(&reposFlag, "repos", "", "parent directory containing sibling checkouts to scan")
	fsFlag.StringVar(&specFlag, "spec", "", "path to candidate spec JSON when using -repos")
	fsFlag.StringVar(&repoFlag, "repo", "", "path to Catena repository root")
	fsFlag.StringVar(&baselineFlag, "baseline", "", "optional JSON baseline of allowed pre-existing {path, func} entries")
	fsFlag.StringVar(&formatFlag, "format", "text", "output format: text or json")
	if err := fsFlag.Parse(args); err != nil {
		return err
	}
	if fsFlag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments: %v", fsFlag.Args())
	}
	if formatFlag != "text" && formatFlag != "json" {
		return fmt.Errorf("unsupported -format %q (want text or json)", formatFlag)
	}
	if len(dirs) > 0 && reposFlag != "" {
		return errors.New("do not combine -dir with -repos")
	}

	var scanRoots []string
	var relBase string
	if reposFlag != "" {
		repoRoot, err := resolveOptionalRepoRoot(repoFlag, specFlag == "")
		if err != nil {
			return err
		}
		reposDir, err := resolveReposDir(reposFlag, repoRoot)
		if err != nil {
			return err
		}
		relBase = reposDir
		spec, err := loadCandidateSpec(specFlag, repoRoot)
		if err != nil {
			return err
		}
		for _, name := range spec.Repos {
			if name == "" || name == defaultSkipArchived {
				continue
			}
			p := filepath.Join(reposDir, name)
			if info, serr := os.Stat(p); serr == nil && info.IsDir() {
				scanRoots = append(scanRoots, p)
			}
		}
	} else if len(dirs) > 0 {
		for _, d := range dirs {
			abs, err := filepath.Abs(d)
			if err != nil {
				return err
			}
			if info, serr := os.Stat(abs); serr != nil || !info.IsDir() {
				return fmt.Errorf("scan directory does not exist: %s", abs)
			}
			scanRoots = append(scanRoots, abs)
		}
		if len(scanRoots) == 1 {
			relBase = scanRoots[0]
		} else {
			relBase = commonParentDir(scanRoots)
		}
	} else {
		repoRoot, err := resolveRepoRoot(repoFlag)
		if err != nil {
			return err
		}
		scanRoots = []string{repoRoot}
		relBase = repoRoot
	}

	baseline := map[string]bool{}
	if baselineFlag != "" {
		raw, err := os.ReadFile(baselineFlag)
		if err != nil {
			return fmt.Errorf("read baseline %s: %w", baselineFlag, err)
		}
		var entries []goWorkBaselineEntry
		if err := json.Unmarshal(raw, &entries); err != nil {
			return fmt.Errorf("decode baseline %s: %w", baselineFlag, err)
		}
		for _, e := range entries {
			baseline[filepath.ToSlash(strings.TrimSpace(e.Path))+"\x00"+strings.TrimSpace(e.Func)] = true
		}
	}

	var all []goWorkFinding
	for _, root := range scanRoots {
		found, err := scanGoWorkDir(root, relBase)
		if err != nil {
			return err
		}
		all = append(all, found...)
	}

	var filtered []goWorkFinding
	for _, f := range all {
		if baseline[f.Path+"\x00"+f.Func] {
			continue
		}
		filtered = append(filtered, f)
	}
	sort.Slice(filtered, func(i, j int) bool {
		if filtered[i].Path != filtered[j].Path {
			return filtered[i].Path < filtered[j].Path
		}
		if filtered[i].Line != filtered[j].Line {
			return filtered[i].Line < filtered[j].Line
		}
		return filtered[i].Col < filtered[j].Col
	})

	if formatFlag == "json" {
		if filtered == nil {
			filtered = []goWorkFinding{}
		}
		raw, err := encodeCanonicalIndented(filtered)
		if err != nil {
			return err
		}
		if _, err := stdout.Write(raw); err != nil {
			return err
		}
	} else {
		for _, f := range filtered {
			if _, err := fmt.Fprintf(stdout, "%s:%d:%d: %s: temp-dir %q lacks GOWORK=off (%s)\n",
				f.Path, f.Line, f.Col, f.Func, "go "+f.Subcmd, f.Reason); err != nil {
				return err
			}
		}
	}

	if len(filtered) > 0 {
		return fmt.Errorf("found %d temp-dir go command(s) without GOWORK=off", len(filtered))
	}
	return nil
}

func commonParentDir(paths []string) string {
	cur := paths[0]
	for _, p := range paths[1:] {
		for cur != string(filepath.Separator) && cur != "." {
			rel, err := filepath.Rel(cur, p)
			if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				break
			}
			next := filepath.Dir(cur)
			if next == cur {
				break
			}
			cur = next
		}
	}
	return cur
}

func shouldSkipGoWorkDir(name string) bool {
	if shouldSkipDir(name) {
		return true
	}
	return name == "experiments"
}

type pkgGoWorkInfo struct {
	envHelpers     map[string]bool // fn() always yields env with GOWORK=off
	goWorkParamIdx map[string]int  // fn(..., goWork, ...) sets GOWORK=<arg>
	cmdHelpers     map[string]bool // fn(cmd, ...) sets GOWORK=off on its *exec.Cmd param
	tempParamIdx   map[string]map[int]bool
	hasTestMainOff bool
}

func scanGoWorkDir(root, relBase string) ([]goWorkFinding, error) {
	pkgDirs := map[string][]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && shouldSkipGoWorkDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.go") {
			dir := filepath.Dir(p)
			pkgDirs[dir] = append(pkgDirs[dir], p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	dirs := make([]string, 0, len(pkgDirs))
	for d := range pkgDirs {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	var findings []goWorkFinding
	for _, dir := range dirs {
		testFiles := pkgDirs[dir]
		sort.Strings(testFiles)

		fset := token.NewFileSet()
		parsedTests := make([]*ast.File, 0, len(testFiles))
		testAliases := make([]map[string]bool, 0, len(testFiles))
		anyExec := false
		for _, tf := range testFiles {
			f, perr := parser.ParseFile(fset, tf, nil, parser.ParseComments)
			if perr != nil {
				return nil, fmt.Errorf("parse %s: %w", tf, perr)
			}
			aliases := execImportAliases(f)
			if len(aliases) > 0 {
				anyExec = true
			}
			parsedTests = append(parsedTests, f)
			testAliases = append(testAliases, aliases)
		}
		if !anyExec {
			continue
		}

		// Collect package-level helpers from both test and sibling non-test files.
		allFiles := append([]*ast.File(nil), parsedTests...)
		entries, rerr := os.ReadDir(dir)
		if rerr == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
					continue
				}
				if pf, perr := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0); perr == nil {
					allFiles = append(allFiles, pf)
				}
			}
		}
		info := analyzePkgGoWork(allFiles)

		for i, f := range parsedTests {
			if len(testAliases[i]) == 0 {
				continue
			}
			allowLines := collectGoWorkAllowLines(fset, f)
			c := &goWorkChecker{
				fset:       fset,
				relBase:    relBase,
				aliases:    testAliases[i],
				info:       info,
				allowLines: allowLines,
			}
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				initTemp := map[string]bool{}
				if pidxs := info.tempParamIdx[fd.Name.Name]; len(pidxs) > 0 && fd.Type.Params != nil {
					pos := 0
					for _, field := range fd.Type.Params.List {
						for _, nm := range field.Names {
							if pidxs[pos] {
								initTemp[nm.Name] = true
							}
							pos++
						}
						if len(field.Names) == 0 {
							pos++
						}
					}
				}
				c.checkStmts(fd.Name.Name, fd.Body.List, initTemp, nil, info.hasTestMainOff, false)
			}
			findings = append(findings, c.findings...)
		}
	}
	return findings, nil
}

func execImportAliases(f *ast.File) map[string]bool {
	out := map[string]bool{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != "os/exec" {
			continue
		}
		if imp.Name == nil {
			out["exec"] = true
		} else if imp.Name.Name != "_" {
			out[imp.Name.Name] = true
		}
	}
	return out
}

func collectGoWorkAllowLines(fset *token.FileSet, f *ast.File) map[int]bool {
	out := map[int]bool{}
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			txt := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			txt = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(txt, "/*"), "*/"))
			if rest, ok := strings.CutPrefix(txt, "gowork:allow"); ok {
				if strings.TrimSpace(rest) != "" {
					out[fset.Position(c.Pos()).Line] = true
				}
			}
		}
	}
	return out
}

func analyzePkgGoWork(files []*ast.File) *pkgGoWorkInfo {
	info := &pkgGoWorkInfo{
		envHelpers:     map[string]bool{},
		goWorkParamIdx: map[string]int{},
		cmdHelpers:     map[string]bool{},
		tempParamIdx:   map[string]map[int]bool{},
	}
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil || fd.Recv != nil {
				continue
			}
			name := fd.Name.Name
			if name == "TestMain" && bodySetsEnvGoWorkOff(fd.Body) {
				info.hasTestMainOff = true
			}
			paramNames := map[string]int{}
			if fd.Type.Params != nil {
				idx := 0
				for _, field := range fd.Type.Params.List {
					for _, nm := range field.Names {
						paramNames[nm.Name] = idx
						idx++
					}
					if len(field.Names) == 0 {
						idx++
					}
				}
			}
			hasLiteralOff := false
			hasCmdEnvOff := false
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch cur := n.(type) {
				case *ast.BasicLit:
					if cur.Kind == token.STRING && strings.Contains(cur.Value, "GOWORK=off") {
						hasLiteralOff = true
					}
				case *ast.BinaryExpr:
					if cur.Op == token.ADD {
						if lit, ok := cur.X.(*ast.BasicLit); ok && lit.Kind == token.STRING && strings.Trim(lit.Value, "`\"") == "GOWORK=" {
							if id, ok := cur.Y.(*ast.Ident); ok {
								if idx, exists := paramNames[id.Name]; exists {
									info.goWorkParamIdx[name] = idx
								}
							}
						}
					}
				case *ast.AssignStmt:
					for i, lhs := range cur.Lhs {
						if sel, ok := lhs.(*ast.SelectorExpr); ok && sel.Sel.Name == "Env" && i < len(cur.Rhs) {
							if exprHasLiteralGoWorkOff(cur.Rhs[i]) {
								hasCmdEnvOff = true
							}
						}
					}
				}
				return true
			})
			if hasLiteralOff {
				info.envHelpers[name] = true
			}
			if hasCmdEnvOff {
				info.cmdHelpers[name] = true
			}
		}
	}
	// 1-hop propagation: collect function parameters always passed a temp-dir expression.
	callSeen := map[string]int{}
	callTemp := map[string]map[int]int{}
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			tv := collectSimpleTempVars(fd.Body)
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id, ok := call.Fun.(*ast.Ident)
				if !ok {
					return true
				}
				callSeen[id.Name]++
				if callTemp[id.Name] == nil {
					callTemp[id.Name] = map[int]int{}
				}
				for i, arg := range call.Args {
					if isTempExpr(arg, tv) {
						callTemp[id.Name][i]++
					}
				}
				return true
			})
		}
	}
	for fn, total := range callSeen {
		if total == 0 {
			continue
		}
		for idx, cnt := range callTemp[fn] {
			if cnt == total {
				if info.tempParamIdx[fn] == nil {
					info.tempParamIdx[fn] = map[int]bool{}
				}
				info.tempParamIdx[fn][idx] = true
			}
		}
	}
	return info
}

func bodySetsEnvGoWorkOff(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if kind := setenvGoWorkKind(call); kind == "off" {
			found = true
		}
		return true
	})
	return found
}

func collectSimpleTempVars(body *ast.BlockStmt) map[string]bool {
	tv := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, lhs := range as.Lhs {
			if i >= len(as.Rhs) {
				break
			}
			if id, ok := lhs.(*ast.Ident); ok && isTempExpr(as.Rhs[i], tv) {
				tv[id.Name] = true
			}
		}
		return true
	})
	return tv
}

func isTempExpr(e ast.Expr, tempVars map[string]bool) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return tempVars[x.Name]
	case *ast.CallExpr:
		sel, ok := x.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		switch sel.Sel.Name {
		case "TempDir", "MkdirTemp":
			return true
		case "Join", "Clean", "Abs":
			return len(x.Args) > 0 && isTempExpr(x.Args[0], tempVars)
		}
	}
	return false
}

func setenvGoWorkKind(call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Setenv" || len(call.Args) != 2 {
		return ""
	}
	k, ok := stringLitValue(call.Args[0])
	if !ok || k != "GOWORK" {
		return ""
	}
	v, ok := stringLitValue(call.Args[1])
	if !ok {
		return "other"
	}
	if v == "off" {
		return "off"
	}
	return "other"
}

func stringLitValue(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	v, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return v, true
}

func exprHasLiteralGoWorkOff(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if ex, ok := n.(ast.Expr); ok {
			if v, ok := stringLitValue(ex); ok && v == "GOWORK=off" {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

type trackedGoCmd struct {
	pos      token.Pos
	stmtLine int
	subcmd   string
	dirTemp  bool
	hasOff   bool
}

type goWorkChecker struct {
	fset       *token.FileSet
	relBase    string
	aliases    map[string]bool
	info       *pkgGoWorkInfo
	allowLines map[int]bool
	findings   []goWorkFinding
}

func (c *goWorkChecker) isExecGo(call *ast.CallExpr) (subcmd string, cArgTemp bool, tempExpr ast.Expr, ok bool) {
	var fnName string
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		id, isID := fn.X.(*ast.Ident)
		if !isID || !c.aliases[id.Name] {
			return "", false, nil, false
		}
		fnName = fn.Sel.Name
	case *ast.Ident:
		if !c.aliases["."] {
			return "", false, nil, false
		}
		fnName = fn.Name
	default:
		return "", false, nil, false
	}
	binIdx := -1
	switch fnName {
	case "Command":
		binIdx = 0
	case "CommandContext":
		binIdx = 1
	default:
		return "", false, nil, false
	}
	if len(call.Args) <= binIdx {
		return "", false, nil, false
	}
	bin, isStr := stringLitValue(call.Args[binIdx])
	if !isStr || bin != "go" {
		return "", false, nil, false
	}
	argIdx := binIdx + 1
	for argIdx < len(call.Args) {
		if s, isS := stringLitValue(call.Args[argIdx]); isS {
			if s == "-C" && argIdx+1 < len(call.Args) {
				tempExpr = call.Args[argIdx+1]
				argIdx += 2
				continue
			}
			if !strings.HasPrefix(s, "-") {
				subcmd = s
				break
			}
			argIdx++
			continue
		}
		if binExpr, isBin := call.Args[argIdx].(*ast.BinaryExpr); isBin && binExpr.Op == token.ADD {
			if s, isS := stringLitValue(binExpr.X); isS && s == "-C=" {
				tempExpr = binExpr.Y
				argIdx++
				continue
			}
		}
		break
	}
	if subcmd == "" {
		subcmd = "<args>"
	}
	return subcmd, tempExpr != nil, tempExpr, true
}

func (c *goWorkChecker) evalEnvSafe(e ast.Expr, envSafe map[string]bool) bool {
	switch x := e.(type) {
	case *ast.Ident:
		return envSafe[x.Name]
	case *ast.CallExpr:
		if id, ok := x.Fun.(*ast.Ident); ok {
			if id.Name == "append" && len(x.Args) >= 1 {
				safe := c.evalEnvSafe(x.Args[0], envSafe)
				for _, arg := range x.Args[1:] {
					if v, ok := stringLitValue(arg); ok {
						if v == "GOWORK=off" {
							safe = true
						} else if strings.HasPrefix(v, "GOWORK=") {
							safe = false
						}
					} else if c.evalEnvSafe(arg, envSafe) {
						safe = true
					}
				}
				return safe
			}
			if pidx, ok := c.info.goWorkParamIdx[id.Name]; ok && pidx < len(x.Args) {
				if v, ok := stringLitValue(x.Args[pidx]); ok {
					return v == "off"
				}
			}
			if c.info.envHelpers[id.Name] {
				return true
			}
		}
		if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
			if c.info.envHelpers[sel.Sel.Name] {
				return true
			}
		}
	case *ast.CompositeLit:
		safe := false
		for _, elt := range x.Elts {
			if v, ok := stringLitValue(elt); ok {
				if v == "GOWORK=off" {
					safe = true
				} else if strings.HasPrefix(v, "GOWORK=") {
					safe = false
				}
			}
		}
		return safe
	}
	return false
}

func (c *goWorkChecker) isAllowed(callLine, stmtLine int) bool {
	for _, ln := range []int{callLine, callLine - 1, stmtLine, stmtLine - 1} {
		if c.allowLines[ln] {
			return true
		}
	}
	return false
}

func (c *goWorkChecker) report(fnName string, cmd trackedGoCmd) {
	if !cmd.dirTemp || cmd.hasOff || goWorkIgnoredSubcmds[cmd.subcmd] {
		return
	}
	pos := c.fset.Position(cmd.pos)
	if c.isAllowed(pos.Line, cmd.stmtLine) {
		return
	}
	rel, err := filepath.Rel(c.relBase, pos.Filename)
	if err != nil {
		rel = pos.Filename
	}
	c.findings = append(c.findings, goWorkFinding{
		Path:   filepath.ToSlash(rel),
		Line:   pos.Line,
		Col:    pos.Column,
		Func:   fnName,
		Subcmd: cmd.subcmd,
		Reason: "set GOWORK=off on cmd.Env or via t.Setenv(\"GOWORK\", \"off\"), or annotate //gowork:allow <reason>",
	})
}

func copyBoolMap(m map[string]bool) map[string]bool {
	out := make(map[string]bool, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (c *goWorkChecker) checkStmts(fnName string, stmts []ast.Stmt, parentTemp, parentEnv map[string]bool, parentSetenv, parentChdir bool) {
	tempVars := copyBoolMap(parentTemp)
	envSafe := copyBoolMap(parentEnv)
	scopeSetenv := parentSetenv
	scopeChdir := parentChdir
	cmds := map[string]trackedGoCmd{}
	var cmdOrder []string
	var assignedCalls = map[*ast.CallExpr]bool{}

	flushCmd := func(name string) {
		if cmd, ok := cmds[name]; ok {
			c.report(fnName, cmd)
			delete(cmds, name)
		}
	}

	var inspectExpr func(e ast.Expr, stmtLine int)
	inspectExpr = func(e ast.Expr, stmtLine int) {
		if e == nil {
			return
		}
		ast.Inspect(e, func(n ast.Node) bool {
			switch cur := n.(type) {
			case *ast.FuncLit:
				if cur.Body != nil {
					c.checkStmts(fnName, cur.Body.List, tempVars, envSafe, scopeSetenv, scopeChdir)
				}
				return false
			case *ast.CallExpr:
				if !assignedCalls[cur] {
					if sub, hasC, cExpr, ok := c.isExecGo(cur); ok {
						dirTemp := scopeChdir || (hasC && isTempExpr(cExpr, tempVars))
						c.report(fnName, trackedGoCmd{
							pos:      cur.Pos(),
							stmtLine: stmtLine,
							subcmd:   sub,
							dirTemp:  dirTemp,
							hasOff:   scopeSetenv,
						})
					}
				}
				if id, ok := cur.Fun.(*ast.Ident); ok && c.info.cmdHelpers[id.Name] {
					for _, arg := range cur.Args {
						if aid, ok := arg.(*ast.Ident); ok {
							if tc, exists := cmds[aid.Name]; exists {
								tc.hasOff = true
								cmds[aid.Name] = tc
							}
						}
					}
				}
			}
			return true
		})
	}

	var walkStmt func(s ast.Stmt)
	walkStmt = func(s ast.Stmt) {
		if s == nil {
			return
		}
		stmtLine := c.fset.Position(s.Pos()).Line
		switch st := s.(type) {
		case *ast.DeclStmt:
			if gd, ok := st.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				for _, sp := range gd.Specs {
					vs, ok := sp.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, nm := range vs.Names {
						if i < len(vs.Values) {
							if isTempExpr(vs.Values[i], tempVars) {
								tempVars[nm.Name] = true
							}
							if c.evalEnvSafe(vs.Values[i], envSafe) {
								envSafe[nm.Name] = true
							}
							inspectExpr(vs.Values[i], stmtLine)
						}
					}
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range st.Lhs {
				var rhs ast.Expr
				if i < len(st.Rhs) {
					rhs = st.Rhs[i]
				}
				switch l := lhs.(type) {
				case *ast.Ident:
					if rhs == nil {
						continue
					}
					if isTempExpr(rhs, tempVars) {
						tempVars[l.Name] = true
					}
					if call, ok := rhs.(*ast.CallExpr); ok {
						if sub, hasC, cExpr, isGo := c.isExecGo(call); isGo {
							assignedCalls[call] = true
							flushCmd(l.Name)
							cmds[l.Name] = trackedGoCmd{
								pos:      call.Pos(),
								stmtLine: stmtLine,
								subcmd:   sub,
								dirTemp:  scopeChdir || (hasC && isTempExpr(cExpr, tempVars)),
								hasOff:   scopeSetenv,
							}
							if !slices.Contains(cmdOrder, l.Name) {
								cmdOrder = append(cmdOrder, l.Name)
							}
						}
					}
					envSafe[l.Name] = c.evalEnvSafe(rhs, envSafe)
				case *ast.SelectorExpr:
					if rhs == nil {
						continue
					}
					if id, ok := l.X.(*ast.Ident); ok {
						if tc, exists := cmds[id.Name]; exists {
							switch l.Sel.Name {
							case "Dir":
								tc.dirTemp = isTempExpr(rhs, tempVars)
							case "Env":
								tc.hasOff = c.evalEnvSafe(rhs, envSafe)
							}
							cmds[id.Name] = tc
						}
					}
				}
				inspectExpr(rhs, stmtLine)
			}
		case *ast.ExprStmt:
			if call, ok := st.X.(*ast.CallExpr); ok {
				switch setenvGoWorkKind(call) {
				case "off":
					scopeSetenv = true
				case "other":
					scopeSetenv = false
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Chdir" && len(call.Args) == 1 {
					scopeChdir = isTempExpr(call.Args[0], tempVars)
				}
			}
			inspectExpr(st.X, stmtLine)
		case *ast.ReturnStmt:
			for _, r := range st.Results {
				inspectExpr(r, stmtLine)
			}
		case *ast.DeferStmt:
			inspectExpr(st.Call, stmtLine)
		case *ast.GoStmt:
			inspectExpr(st.Call, stmtLine)
		case *ast.BlockStmt:
			for _, bs := range st.List {
				walkStmt(bs)
			}
		case *ast.IfStmt:
			walkStmt(st.Init)
			inspectExpr(st.Cond, stmtLine)
			if st.Body != nil {
				for _, bs := range st.Body.List {
					walkStmt(bs)
				}
			}
			walkStmt(st.Else)
		case *ast.ForStmt:
			walkStmt(st.Init)
			inspectExpr(st.Cond, stmtLine)
			walkStmt(st.Post)
			if st.Body != nil {
				for _, bs := range st.Body.List {
					walkStmt(bs)
				}
			}
		case *ast.RangeStmt:
			inspectExpr(st.X, stmtLine)
			if st.Body != nil {
				for _, bs := range st.Body.List {
					walkStmt(bs)
				}
			}
		case *ast.SwitchStmt:
			walkStmt(st.Init)
			inspectExpr(st.Tag, stmtLine)
			if st.Body != nil {
				for _, bs := range st.Body.List {
					walkStmt(bs)
				}
			}
		case *ast.TypeSwitchStmt:
			walkStmt(st.Init)
			walkStmt(st.Assign)
			if st.Body != nil {
				for _, bs := range st.Body.List {
					walkStmt(bs)
				}
			}
		case *ast.SelectStmt:
			if st.Body != nil {
				for _, bs := range st.Body.List {
					walkStmt(bs)
				}
			}
		case *ast.CaseClause:
			for _, bs := range st.Body {
				walkStmt(bs)
			}
		case *ast.CommClause:
			walkStmt(st.Comm)
			for _, bs := range st.Body {
				walkStmt(bs)
			}
		}
	}

	for _, s := range stmts {
		walkStmt(s)
	}
	for _, name := range cmdOrder {
		flushCmd(name)
	}
}
