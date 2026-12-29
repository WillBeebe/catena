package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const maxFariManifestBytes = 1 << 20

var (
	reFariGoIdent = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reFariGoRoute = regexp.MustCompile(`^/[A-Za-z0-9_./-]+$`)
	reGoGenFunc   = regexp.MustCompile(`(?:^|[\s"'])-func(?:=|\s+)([A-Za-z_][A-Za-z0-9_]*)(?:$|[\s"'])`)
	reGoGenRoute  = regexp.MustCompile(`(?:^|[\s"'])-route(?:=|\s+)(/[A-Za-z0-9_./-]+)(?:$|[\s"'])`)
)

type fariGenSpec struct {
	srcRel string
	fn     string
	route  string
}

type fariGenManifest struct {
	Programs []struct {
		Source string `json:"source"`
		Func   string `json:"func"`
		Route  string `json:"route"`
		Output string `json:"output"`
	} `json:"programs"`
}

func isFariGenManifestName(name string) bool {
	if name == "fari.gen.json" {
		return true
	}
	if strings.HasSuffix(name, ".fari.gen.json") && name != ".fari.gen.json" {
		return true
	}
	if strings.HasPrefix(name, "fari.") && strings.HasSuffix(name, ".gen.json") && len(name) > len("fari..gen.json") {
		return true
	}
	return false
}

func isFari5EmitGo(raw []byte) bool {
	head := raw
	if len(head) > 512 {
		head = head[:512]
	}
	return bytes.Contains(head, []byte("fari5app/emitgo"))
}

func fari4GoTargetFlag(raw []byte) string {
	if tm := reFari5Target.FindSubmatch(raw); len(tm) == 2 && string(tm[1]) == "go_html" {
		return "-html"
	}
	if bytes.Contains(raw, []byte("\nconst CustodyABI = \"fari.custody/")) {
		return "-custody"
	}
	if bytes.Contains(raw, []byte("\nfunc OpenActor[T any](ctx context.Context, epoch uint64, project func(Reply, error) T) (chan<- Event, <-chan T) {")) {
		return "-async"
	}
	return ""
}

func cleanRepoRel(repoDir, baseDir, relPath string) (string, bool) {
	trimmed := strings.TrimSpace(relPath)
	if trimmed == "" || filepath.IsAbs(trimmed) {
		return "", false
	}
	joined := filepath.Clean(filepath.Join(baseDir, filepath.FromSlash(trimmed)))
	rel, err := filepath.Rel(repoDir, joined)
	if err != nil {
		return "", false
	}
	rel = filepath.Clean(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func indexFariGenManifest(repoDir, manifestAbs string, out map[string]fariGenSpec, dups map[string]bool) {
	fi, err := os.Lstat(manifestAbs)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() <= 0 || fi.Size() > maxFariManifestBytes {
		return
	}
	raw, err := os.ReadFile(manifestAbs)
	if err != nil {
		return
	}
	var m fariGenManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return
	}
	dir := filepath.Dir(manifestAbs)
	for _, p := range m.Programs {
		outRel, ok := cleanRepoRel(repoDir, dir, p.Output)
		if !ok {
			continue
		}
		srcRel, ok := cleanRepoRel(repoDir, dir, p.Source)
		if !ok {
			continue
		}
		fn := strings.TrimSpace(p.Func)
		if fn != "" && !reFariGoIdent.MatchString(fn) {
			continue
		}
		route := strings.TrimSpace(p.Route)
		if route != "" && !reFariGoRoute.MatchString(route) {
			continue
		}
		spec := fariGenSpec{srcRel: srcRel, fn: fn, route: route}
		if dups[outRel] {
			continue
		}
		if prev, exists := out[outRel]; exists && prev != spec {
			delete(out, outRel)
			dups[outRel] = true
			continue
		}
		out[outRel] = spec
	}
}

// lookupSiblingGoGenerateFlags extracts strictly validated -func and -route
// tokens from a non-symlink sibling //go:generate directive referencing
// "faric go" and outBase. It never executes shell commands.
func lookupSiblingGoGenerateFlags(dir, outBase string) fariGenSpec {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fariGenSpec{}
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || name == outBase || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxFariManifestBytes {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(raw)) {
			if !strings.HasPrefix(line, "//go:generate ") {
				continue
			}
			if !strings.Contains(line, "faric go ") || !strings.Contains(line, outBase) {
				continue
			}
			var spec fariGenSpec
			if m := reGoGenFunc.FindStringSubmatch(line); len(m) == 2 {
				spec.fn = m[1]
			}
			if m := reGoGenRoute.FindStringSubmatch(line); len(m) == 2 {
				spec.route = m[1]
			}
			if spec.fn != "" || spec.route != "" {
				return spec
			}
		}
	}
	return fariGenSpec{}
}
