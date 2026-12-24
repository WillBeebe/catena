package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

const (
	tapersBundleRel   = "tapers/v1.json"
	tapersChecksumRel = "tapers/v1.sha256"
	tapersSchemaV1    = "fari/model-tapers/v1"
)

var (
	taperIntParamNames = farivalidate.FarisiteTaperIntParamNames()
	taperBoolParams    = farivalidate.FarisiteTaperBoolParamNames()
	taperModeParams    = farivalidate.FarisiteTaperModeParamNames()
)

var taperParamKeys = farivalidate.FarisiteTaperParamKeys(false)

func validateTaperParams(key string, rawParams any) error {
	params, ok := rawParams.(map[string]any)
	// Nectere omits replacement when the profile declares no substitute.
	keys := taperParamKeys
	hasRep, repValid := false, true
	if raw, present := params["replacement"]; present {
		hasRep = true
		id, valid := raw.(string)
		if !valid {
			repValid = false
		} else {
			v, _ := farivalidate.TryFarisiteValidId(id)
			repValid = v
		}
		keys = farivalidate.FarisiteTaperParamKeys(true)
	}
	intVals := make([]int64, len(taperIntParamNames))
	intOK := make([]bool, len(taperIntParamNames))
	for i, nm := range taperIntParamNames {
		if ok {
			intVals[i], intOK[i] = exactInt(params[nm])
		}
	}
	boolsOK := make([]bool, len(taperBoolParams))
	for i, nm := range taperBoolParams {
		if ok {
			_, boolsOK[i] = params[nm].(bool)
		}
	}
	modeVals := make([]string, len(taperModeParams))
	modesOK := make([]bool, len(taperModeParams))
	for i, nm := range taperModeParams {
		if ok {
			modeVals[i], modesOK[i] = params[nm].(string)
		}
	}
	var kvVal string
	var kvOK bool
	if ok {
		kvVal, kvOK = params["kv_cache_preserved"].(string)
	}
	chk, err := farivalidate.TryFarisiteValidateTaperParams(key, ok, ok && hasExactKeys(params, keys), hasRep, repValid, intVals, intOK, boolsOK, modeVals, modesOK, kvOK, kvVal)
	if err != nil {
		return err
	}
	if !chk.Ok {
		return errors.New(chk.ErrorMsg)
	}
	return nil
}

func tapersChecksum(raw []byte) []byte {
	line, err := farivalidate.TryFarisiteChecksumLine(sha256Hex(raw), filepath.Base(tapersBundleRel))
	if err != nil {
		return nil
	}
	return []byte(line)
}

func validateTapers(raw []byte) (map[string]any, error) {
	rootVal, err := decodeUniqueJSON(raw)
	if err != nil {
		return nil, err
	}
	bundle, ok := rootVal.(map[string]any)
	schemaStr := ""
	hasDefault := false
	if ok {
		schemaStr = fitUTF8Prefix(fmt.Sprint(bundle["schema"]), 128)
		if t, tok := bundle["tapers"].(map[string]any); tok {
			_, hasDefault = t["default"]
		}
	}
	if hchk, herr := farivalidate.TryFarisiteVerifyTaperBundleHeader(ok, ok && hasExactKeys(bundle, []string{"schema", "tapers"}), schemaStr, hasDefault); herr != nil {
		return nil, herr
	} else if !hchk.Ok {
		return nil, errors.New(hchk.ErrorMsg)
	}
	tapers := bundle["tapers"].(map[string]any)

	requiredKeys := farivalidate.FarisiteTaperRequiredEntryKeys()
	allowedKeys := fromF5Set(farivalidate.FarisiteTaperAllowedEntryKeys())
	seenAliases := farivalidate.F5Set[string]{}

	for key, rawTaper := range tapers {
		taper, ok := rawTaper.(map[string]any)
		validID, idErr := farivalidate.TryFarisiteValidId(key)
		if idErr != nil {
			return nil, idErr
		}
		keysOK := ok
		for _, req := range requiredKeys {
			if _, exists := taper[req]; !exists {
				keysOK = false
			}
		}
		for k := range taper {
			if _, allowed := allowedKeys[k]; !allowed {
				keysOK = false
			}
		}
		src, okS := taper["source"].(string)
		digest, okD := taper["sha256"].(string)
		_, aliasesIsArr := taper["aliases"].([]any)
		echk, eerr := farivalidate.TryFarisiteValidateTaperEntryHeader(
			key, validID, ok, keysOK, okS && src != "", okS && okD && sha256Hex([]byte(src)) == digest, aliasesIsArr,
		)
		if eerr != nil {
			return nil, eerr
		}
		if !echk.Ok {
			return nil, errors.New(echk.ErrorMsg)
		}
		aliasArr := taper["aliases"].([]any)
		aliasStrs := make([]string, 0, 1+len(aliasArr))
		aliasStrs = append(aliasStrs, key)
		allStr := true
		for _, a := range aliasArr {
			if str, ok := a.(string); ok {
				aliasStrs = append(aliasStrs, str)
			} else {
				allStr = false
			}
		}
		alChk, aErr := farivalidate.TryFarisiteCheckAliasInventory(key, aliasStrs, seenAliases, allStr)
		if aErr != nil {
			return nil, aErr
		}
		if !alChk.Ok {
			return nil, errors.New(alChk.ErrorMsg)
		}
		seenAliases = alChk.SeenNames

		if err := validateTaperParams(key, taper["params"]); err != nil {
			return nil, err
		}
		rules, rOK := taper["rules"].(map[string]any)
		rawPairs, hasPairs := taper["pairs"]
		pairs, pairsOK := rawPairs.(map[string]any)
		if rpChk, rpErr := farivalidate.TryFarisiteValidateTaperRulesPairsPre(key, rOK, hasPairs, pairsOK, int64(len(pairs))); rpErr != nil {
			return nil, rpErr
		} else if !rpChk.Ok {
			return nil, errors.New(rpChk.ErrorMsg)
		}
		rKeys := make([]string, 0, len(rules))
		for rk := range rules {
			rKeys = append(rKeys, rk)
		}
		slices.Sort(rKeys)
		nR := len(rKeys)
		rIsMap, rIsGrant, rIsDeny, rActStr, rReasonOK := make([]bool, nR), make([]bool, nR), make([]bool, nR), make([]bool, nR), make([]bool, nR)
		rActions := make([]string, nR)
		for idx, rk := range rKeys {
			if rule, ok := rules[rk].(map[string]any); ok {
				rIsMap[idx] = true
				rIsGrant[idx] = hasExactKeys(rule, []string{"action", "reason"})
				rIsDeny[idx] = hasExactKeys(rule, []string{"deny"})
				if rIsGrant[idx] {
					rActions[idx], rActStr[idx] = rule["action"].(string)
					rs, isStr := rule["reason"].(string)
					rReasonOK[idx], _ = farivalidate.TryFarisiteValidReasonText(rs, isStr, 512)
				} else if rIsDeny[idx] {
					rs, isStr := rule["deny"].(string)
					rReasonOK[idx], _ = farivalidate.TryFarisiteValidReasonText(rs, isStr, 512)
				}
			}
		}
		rChk, rErr := farivalidate.TryFarisiteValidateTaperRules(key, rKeys, rIsMap, rIsGrant, rIsDeny, rActStr, rActions, rReasonOK)
		if rErr != nil {
			return nil, rErr
		}
		if !rChk.Ok {
			return nil, errors.New(rChk.ErrorMsg)
		}
		if rawPairs, hasPairs := taper["pairs"]; hasPairs {
			pairs := rawPairs.(map[string]any)
			for pairKey, rawPairRule := range pairs {
				pairRule, ok := rawPairRule.(map[string]any)
				stVal, stOK := "", false
				var rOK bool
				if ok {
					stVal, stOK = pairRule["status"].(string)
					rs, isStr := pairRule["reason"].(string)
					rOK, _ = farivalidate.TryFarisiteValidReasonText(rs, isStr, 512)
				}
				pChk, pErr := farivalidate.TryFarisiteValidateTaperPairEntry(key, pairKey, ok && hasExactKeys(pairRule, []string{"status", "reason"}), stOK, stVal, rOK)
				if pErr != nil {
					return nil, pErr
				}
				if !pChk.Ok {
					return nil, errors.New(pChk.ErrorMsg)
				}
			}
		}
	}
	return bundle, nil
}

func loadTapers(siteRoot string) ([]byte, map[string]any, error) {
	raw, err := os.ReadFile(filepath.Join(siteRoot, filepath.FromSlash(tapersBundleRel)))
	if err != nil {
		return nil, nil, err
	}
	wantSum, err := os.ReadFile(filepath.Join(siteRoot, filepath.FromSlash(tapersChecksumRel)))
	if err != nil {
		return nil, nil, err
	}
	if chk, cerr := farivalidate.TryFarisiteCheckChecksumMatch(bytes.Equal(tapersChecksum(raw), wantSum), false, "tapers"); cerr != nil {
		return nil, nil, cerr
	} else if !chk.Ok {
		return nil, nil, errors.New(chk.ErrorMsg)
	}
	bundle, err := validateTapers(raw)
	if err != nil {
		return nil, nil, err
	}
	return raw, bundle, nil
}

func publicTapersBundle(checkout string) ([]byte, error) {
	pkgDir := filepath.Join(checkout, "internal", "modeltaper")
	raw, err := os.ReadFile(filepath.Join(pkgDir, "bundle.json"))
	if err != nil {
		return nil, err
	}
	bundle, err := validateTapers(raw)
	if err != nil {
		return nil, err
	}
	tapers := bundle["tapers"].(map[string]any)
	sourcesDir := filepath.Join(pkgDir, "tapers")
	catRaw, err := os.ReadFile(filepath.Join(sourcesDir, "catalog.json"))
	if err != nil {
		return nil, err
	}
	catVal, err := decodeUniqueJSON(catRaw)
	if err != nil {
		return nil, err
	}
	catalog, ok := catVal.(map[string]any)
	if !ok {
		return nil, errors.New("invalid public taper catalog")
	}

	fariMatches, err := filepath.Glob(filepath.Join(sourcesDir, "*.fari"))
	if err != nil {
		return nil, err
	}
	fariSet := make(map[string]struct{}, len(fariMatches))
	for _, p := range fariMatches {
		stem := strings.TrimSuffix(filepath.Base(p), ".fari")
		fariSet[stem] = struct{}{}
	}
	items := make([]farivalidate.TaperCatalogItemInF5, 0, len(tapers))
	for key, rawTaper := range tapers {
		rawCatAliases, inCatalog := catalog[key]
		_, hasFari := fariSet[key]
		aliasesMatch, srcMatches := false, false
		if inCatalog && hasFari {
			taper := rawTaper.(map[string]any)
			if catAliases, aok := toSortedStringSlice(rawCatAliases); aok {
				if taperAliases, tok := toStringSlice(taper["aliases"]); tok && slices.Equal(taperAliases, catAliases) {
					aliasesMatch = true
					if srcBytes, rerr := os.ReadFile(filepath.Join(sourcesDir, key+".fari")); rerr != nil {
						return nil, rerr
					} else {
						srcMatches = bytes.Equal([]byte(taper["source"].(string)), srcBytes)
					}
				}
			}
		}
		items = append(items, farivalidate.TaperCatalogItemInF5{
			Key: key, InCatalog: inCatalog, HasFari: hasFari,
			AliasesMatch: aliasesMatch, SourceMatches: srcMatches,
		})
	}
	if tchk, terr := farivalidate.TryFarisiteCheckTaperCatalogInventory(int64(len(tapers)), int64(len(catalog)), int64(len(fariSet)), items); terr != nil {
		return nil, terr
	} else if !tchk.Ok {
		return nil, errors.New(tchk.ErrorMsg)
	}
	return raw, nil
}

func runTapers(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite tapers", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var importFrom, siteFlag string
	var checkOnly bool
	fs.StringVar(&importFrom, "import-from", "", "Nectere checkout root")
	fs.BoolVar(&checkOnly, "check", false, "verify without writing")
	fs.StringVar(&siteFlag, "site", "", "path to site directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fchk, ferr := farivalidate.TryFarisiteCheckCliTapersGuidesFlags("tapers", int64(fs.NArg()), fitUTF8Prefix(fs.Arg(0), 128), checkOnly, fitUTF8Prefix(importFrom, 256)); ferr != nil {
		return ferr
	} else if !fchk.Ok {
		return errors.New(fchk.ErrorMsg)
	}
	siteRoot, err := resolveSiteRoot(siteFlag)
	if err != nil {
		return err
	}
	if importFrom != "" {
		raw, err := publicTapersBundle(importFrom)
		if err != nil {
			return err
		}
		bundlePath := filepath.Join(siteRoot, filepath.FromSlash(tapersBundleRel))
		sumPath := filepath.Join(siteRoot, filepath.FromSlash(tapersChecksumRel))
		if checkOnly {
			existing, err := os.ReadFile(bundlePath)
			if err != nil {
				return err
			}
			if chk, cerr := farivalidate.TryFarisiteCheckChecksumMatch(bytes.Equal(raw, existing), true, "tapers"); cerr != nil {
				return cerr
			} else if !chk.Ok {
				return errors.New(chk.ErrorMsg)
			}
		} else {
			if err := os.MkdirAll(filepath.Dir(bundlePath), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(bundlePath, raw, 0o644); err != nil {
				return err
			}
			if err := os.WriteFile(sumPath, tapersChecksum(raw), 0o644); err != nil {
				return err
			}
		}
	}
	raw, bundle, err := loadTapers(siteRoot)
	if err != nil {
		return err
	}
	tapers := bundle["tapers"].(map[string]any)
	line, lerr := farivalidate.TryFarisiteBundleVerifiedLine("tapers", int64(len(tapers)), sha256Hex(raw))
	if lerr != nil {
		return lerr
	}
	_, err = fmt.Fprintln(stdout, line)
	return err
}
