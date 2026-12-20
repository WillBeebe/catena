package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var blueprintSyncAssets = []string{"tokens.css", "blueprint.css", "shell.css", "ecosystem.js"}

func runSyncBlueprints(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite sync-blueprints", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var write bool
	var stylesFrom, repoFlag string
	fs.BoolVar(&write, "write", false, "write updated blueprint assets")
	fs.StringVar(&stylesFrom, "styles-from", "", "directory providing .css styles (default: <repo>/site)")
	fs.StringVar(&repoFlag, "repo", "", "Catena repository root")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("specify one or more target site directories")
	}
	repoRoot, err := resolveRepoRoot(repoFlag)
	if err != nil {
		return err
	}
	if stylesFrom == "" {
		stylesFrom = filepath.Join(repoRoot, "site")
	}

	var stale []string
	for _, siteDir := range fs.Args() {
		if info, err := os.Stat(filepath.Join(siteDir, "engineering.html")); err != nil || info.IsDir() {
			return fmt.Errorf("not an engineering site: %s", siteDir)
		}
		for _, name := range blueprintSyncAssets {
			var src string
			if strings.HasSuffix(name, ".css") {
				src = filepath.Join(stylesFrom, name)
			} else {
				src = filepath.Join(repoRoot, "site", name)
			}
			dst := filepath.Join(siteDir, name)
			if linfo, err := os.Lstat(dst); err == nil && linfo.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("refusing to update symlink: %s", dst)
			}
			srcBytes, err := os.ReadFile(src)
			if err != nil {
				return err
			}
			if dstBytes, err := os.ReadFile(dst); err == nil && bytes.Equal(dstBytes, srcBytes) {
				continue
			}
			if write {
				if strings.HasSuffix(dst, ".css") {
					fariPath := strings.TrimSuffix(dst, ".css") + ".fari"
					if _, err := os.Stat(fariPath); err == nil {
						return fmt.Errorf("regenerate %s with faric css instead of overwriting it", dst)
					}
				}
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(dst, srcBytes, 0o644); err != nil {
					return err
				}
				_, _ = fmt.Fprintf(stdout, "Refreshed %s\n", dst)
			} else {
				stale = append(stale, dst)
			}
		}
	}
	if len(stale) > 0 {
		return fmt.Errorf("out of date: %s", strings.Join(stale, ", "))
	}
	return nil
}
