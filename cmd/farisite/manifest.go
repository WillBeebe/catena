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
	"strings"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

type manifestEntry struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

func trackedFiles(repoRoot string) ([]string, error) {
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = repoRoot
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files -z: %w", err)
	}
	parts := bytes.Split(raw, []byte{0})
	rawNames := make([]string, 0, len(parts))
	for _, part := range parts {
		if len(part) > 0 {
			rawNames = append(rawNames, string(part))
		}
	}
	return farivalidate.TryFarisiteFilterSortManifestPaths(rawNames)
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

	gotPaths := make([]string, len(arr))
	gotShas := make([]string, len(arr))
	gotKeysOK := make([]bool, len(arr))
	for idx, item := range arr {
		obj, ok := item.(map[string]any)
		if !ok || !hasExactKeys(obj, []string{"path", "sha256"}) {
			continue
		}
		p, okP := obj["path"].(string)
		s, okS := obj["sha256"].(string)
		if okP && okS {
			gotKeysOK[idx] = true
			gotPaths[idx] = p
			gotShas[idx] = s
		}
	}
	expPaths := make([]string, len(expected))
	expShas := make([]string, len(expected))
	for i, e := range expected {
		expPaths[i] = e.Path
		expShas[i] = e.SHA256
	}
	res, ferr := farivalidate.TryFarisiteCheckManifestEntries(gotPaths, gotShas, gotKeysOK, expPaths, expShas)
	if ferr != nil {
		return 0, ferr
	}
	if !res.F0 {
		return 0, fmt.Errorf("SOURCE_MANIFEST.json verification failed:\n  %s", strings.Join(res.F1, "\n  "))
	}
	return len(arr), nil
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
	if chk, cerr := farivalidate.TryFarisiteCheckManifestArgsValid(int64(fs.NArg()), fitUTF8Prefix(fs.Arg(0), 128)); cerr != nil {
		return cerr
	} else if !chk.Ok {
		return errors.New(chk.ErrorMsg)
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
