package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type manifestEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

var hex64RE = regexp.MustCompile(`^[0-9a-f]{64}$`)

func trackedFiles(repoRoot string) ([]string, error) {
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = repoRoot
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files -z: %w", err)
	}
	seen := make(map[string]struct{})
	var names []string
	for _, part := range bytes.Split(raw, []byte{0}) {
		if len(part) == 0 {
			continue
		}
		name := string(part)
		if name == "SOURCE_MANIFEST.json" {
			continue
		}
		if _, dup := seen[name]; !dup {
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names, nil
}

func computeManifest(repoRoot string) ([]manifestEntry, error) {
	files, err := trackedFiles(repoRoot)
	if err != nil {
		return nil, err
	}
	entries := make([]manifestEntry, 0, len(files))
	for _, rel := range files {
		raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(rel)))
		if err != nil {
			return nil, fmt.Errorf("read tracked file %s: %w", rel, err)
		}
		entries = append(entries, manifestEntry{
			Path:   rel,
			SHA256: sha256Hex(raw),
		})
	}
	return entries, nil
}

func checkManifest(repoRoot string) (int, error) {
	manifestPath := filepath.Join(repoRoot, "SOURCE_MANIFEST.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return 0, fmt.Errorf("failed to read SOURCE_MANIFEST.json: %w", err)
	}
	val, err := decodeUniqueJSON(raw)
	if err != nil {
		return 0, fmt.Errorf("failed to parse SOURCE_MANIFEST.json: %w", err)
	}
	arr, ok := val.([]any)
	if !ok {
		return 0, errors.New("SOURCE_MANIFEST.json must be a JSON array")
	}
	expected, err := computeManifest(repoRoot)
	if err != nil {
		return 0, err
	}

	var errs []string
	var seen []string
	gotMap := make(map[string]string, len(arr))
	gotEntries := make([]manifestEntry, 0, len(arr))

	for idx, item := range arr {
		obj, ok := item.(map[string]any)
		if !ok || !hasExactKeys(obj, []string{"path", "sha256"}) {
			errs = append(errs, fmt.Sprintf("entry[%d] must have exact keys 'path' and 'sha256'", idx))
			continue
		}
		p, okP := obj["path"].(string)
		s, okS := obj["sha256"].(string)
		if !okP || !okS || !hex64RE.MatchString(s) {
			errs = append(errs, fmt.Sprintf("entry[%d] invalid sha256: %v", idx, obj["sha256"]))
		}
		seen = append(seen, p)
		gotMap[p] = s
		gotEntries = append(gotEntries, manifestEntry{Path: p, SHA256: s})
	}
	sortedSeen := slices.Clone(seen)
	slices.Sort(sortedSeen)
	if !slices.Equal(seen, sortedSeen) {
		errs = append(errs, "SOURCE_MANIFEST.json is not sorted lexicographically")
	}

	if !slices.Equal(gotEntries, expected) {
		expMap := make(map[string]string, len(expected))
		for _, e := range expected {
			expMap[e.Path] = e.SHA256
		}
		var missing, extra, mismatch []string
		for rel := range expMap {
			if _, ok := gotMap[rel]; !ok {
				missing = append(missing, rel)
			}
		}
		for rel := range gotMap {
			if _, ok := expMap[rel]; !ok {
				extra = append(extra, rel)
			}
		}
		for rel, expDigest := range expMap {
			if gotDigest, ok := gotMap[rel]; ok && gotDigest != expDigest {
				mismatch = append(mismatch, rel)
			}
		}
		slices.Sort(missing)
		slices.Sort(extra)
		slices.Sort(mismatch)
		for _, rel := range missing {
			errs = append(errs, "missing: "+rel)
		}
		for _, rel := range extra {
			errs = append(errs, "extra: "+rel)
		}
		for _, rel := range mismatch {
			errs = append(errs, "mismatch: "+rel)
		}
	}

	if len(errs) > 0 {
		return 0, fmt.Errorf("SOURCE_MANIFEST.json verification failed:\n  %s", strings.Join(errs, "\n  "))
	}
	return len(gotEntries), nil
}

func writeManifest(repoRoot string) (int, error) {
	entries, err := computeManifest(repoRoot)
	if err != nil {
		return 0, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(entries); err != nil {
		return 0, err
	}
	manifestPath := filepath.Join(repoRoot, "SOURCE_MANIFEST.json")
	if err := os.WriteFile(manifestPath, buf.Bytes(), 0o644); err != nil {
		return 0, err
	}
	return len(entries), nil
}

func runManifest(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite manifest", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var checkOnly bool
	var repoFlag string
	fs.BoolVar(&checkOnly, "check", false, "verify SOURCE_MANIFEST.json without writing")
	fs.StringVar(&repoFlag, "repo", "", "path to repository root")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	repoRoot, err := resolveRepoRoot(repoFlag)
	if err != nil {
		return err
	}
	if checkOnly {
		n, err := checkManifest(repoRoot)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(stdout, "Verified %d SOURCE_MANIFEST.json entries.\n", n)
		return err
	}
	n, err := writeManifest(repoRoot)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Wrote %d entries to SOURCE_MANIFEST.json.\n", n)
	return err
}
