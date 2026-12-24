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

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

var blueprintSyncAssets = farivalidate.FarisiteBlueprintSyncAssetsList()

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
			linfo, lerr := os.Lstat(dst)
			isSym := lerr == nil && linfo.Mode()&os.ModeSymlink != 0
			var srcBytes []byte
			var bytesEq bool
			if !isSym {
				srcBytes, err = os.ReadFile(src)
				if err != nil {
					return err
				}
				if dstBytes, rerr := os.ReadFile(dst); rerr == nil && bytes.Equal(dstBytes, srcBytes) {
					bytesEq = true
				}
			}
			hasFari := false
			if strings.HasSuffix(dst, ".css") {
				if _, serr := os.Stat(strings.TrimSuffix(dst, ".css") + ".fari"); serr == nil {
					hasFari = true
				}
			}
			plan, perr := farivalidate.TryFarisitePlanSyncAsset(farivalidate.SyncAssetPlanInF5{
				Name: name, DstIsSymlink: isSym, DstPath: fitUTF8Prefix(dst, 512),
				BytesEqual: bytesEq, WriteMode: write, HasFariSource: hasFari,
			})
			if perr != nil {
				return perr
			}
			if !plan.Ok {
				return errors.New(plan.ErrorMsg)
			}
			switch plan.Action {
			case "skip":
				continue
			case "write":
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					return err
				}
				if err := os.WriteFile(dst, srcBytes, 0o644); err != nil {
					return err
				}
				_, _ = fmt.Fprintf(stdout, "Refreshed %s\n", dst)
			case "stale":
				stale = append(stale, dst)
			}
		}
	}
	fchk, ferr := farivalidate.TryFarisiteSyncFinishCheck(strings.Join(stale, ", "), len(stale) > 0)
	if ferr != nil {
		return ferr
	}
	if !fchk.F0 {
		return errors.New(fchk.F1)
	}
	return nil
}
