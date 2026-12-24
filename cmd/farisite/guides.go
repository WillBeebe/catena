package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/WillBeebe/catena/cmd/farisite/farivalidate"
)

const (
	guidesBundleRel   = "guides/v1.json"
	guidesChecksumRel = "guides/v1.sha256"
	guidesSchemaV1    = "fari/model-guides/v1"
)

// decodeUniqueJSON decodes a single JSON value using json.Number and rejects
// duplicate object keys at any nesting depth.
func decodeUniqueJSON(raw []byte) (any, error) {
	if !utf8.Valid(raw) {
		return nil, errors.New("JSON is not valid UTF-8")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	val, err := parseUniqueValue(dec)
	if err != nil {
		return nil, err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return nil, errors.New("unexpected trailing JSON data")
	}
	return val, nil
}

func parseUniqueValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch d := tok.(type) {
	case json.Delim:
		switch d {
		case '{':
			obj := make(map[string]any)
			for dec.More() {
				kTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := kTok.(string)
				if !ok {
					return nil, fmt.Errorf("expected JSON object key, got %T", kTok)
				}
				if _, exists := obj[key]; exists {
					return nil, fmt.Errorf("duplicate JSON field %q", key)
				}
				v, err := parseUniqueValue(dec)
				if err != nil {
					return nil, err
				}
				obj[key] = v
			}
			endTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if endTok != json.Delim('}') {
				return nil, fmt.Errorf("expected '}', got %v", endTok)
			}
			return obj, nil
		case '[':
			arr := make([]any, 0)
			for dec.More() {
				v, err := parseUniqueValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			endTok, err := dec.Token()
			if err != nil {
				return nil, err
			}
			if endTok != json.Delim(']') {
				return nil, fmt.Errorf("expected ']', got %v", endTok)
			}
			return arr, nil
		default:
			return nil, fmt.Errorf("unexpected JSON delimiter %q", d)
		}
	default:
		return tok, nil
	}
}

func exactInt(v any) (int64, bool) {
	num, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	res, err := farivalidate.TryFarisiteExactIntStr(num.String())
	if err != nil || !res.Ok {
		return 0, false
	}
	return res.Val, true
}

func normalizeModelAlias(s string) string {
	v, err := farivalidate.TryFarisiteNormalizeModelAlias(s)
	if err != nil {
		return ""
	}
	return v
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func guidesChecksum(raw []byte) []byte {
	line, err := farivalidate.TryFarisiteChecksumLine(sha256Hex(raw), filepath.Base(guidesBundleRel))
	if err != nil {
		panic(err)
	}
	return []byte(line)
}

// validateGuides validates the public fari/model-guides/v1 JSON bundle independently.
func validateGuides(raw []byte) (map[string]any, error) {
	rootVal, err := decodeUniqueJSON(raw)
	if err != nil {
		return nil, err
	}
	bundle, ok := rootVal.(map[string]any)
	schemaStr := ""
	hasDefault := false
	if ok {
		schemaStr = fitUTF8Prefix(fmt.Sprint(bundle["schema"]), 128)
		if g, gok := bundle["guides"].(map[string]any); gok {
			_, hasDefault = g["default"]
		}
	}
	if hchk, herr := farivalidate.TryFarisiteVerifyGuideBundleHeader(ok, ok && hasExactKeys(bundle, []string{"schema", "guides"}), schemaStr, hasDefault); herr != nil {
		return nil, herr
	} else if !hchk.Ok {
		return nil, errors.New(hchk.ErrorMsg)
	}
	guides := bundle["guides"].(map[string]any)

	seenAliases := farivalidate.F5Set[string]{}
	for key, rawGuide := range guides {
		guide, ok := rawGuide.(map[string]any)
		validID, idErr := farivalidate.TryFarisiteValidId(key)
		if idErr != nil || !validID || !ok || !hasExactKeys(guide, []string{"source", "sha256", "aliases", "rules"}) {
			return nil, fmt.Errorf("invalid guide %q", key)
		}
		src, ok := guide["source"].(string)
		digest, okD := guide["sha256"].(string)
		if !ok || !okD || src == "" || sha256Hex([]byte(src)) != digest {
			return nil, fmt.Errorf("source digest mismatch for %s", key)
		}
		aliasArr, ok := guide["aliases"].([]any)
		if !ok {
			return nil, fmt.Errorf("invalid aliases for %s", key)
		}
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

		rules, ok := guide["rules"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid rules for %s", key)
		}
		rKeys := make([]string, 0, len(rules))
		for rk := range rules {
			rKeys = append(rKeys, rk)
		}
		slices.Sort(rKeys)
		rIsBrief, rIsDeny, rScoresOK, rReasonOK := make([]bool, len(rKeys)), make([]bool, len(rKeys)), make([]bool, len(rKeys)), make([]bool, len(rKeys))
		rScores := make([]int64, len(rKeys))
		for idx, rk := range rKeys {
			if rule, ok := rules[rk].(map[string]any); ok {
				ib := hasExactKeys(rule, []string{"score", "brief"})
				idn := hasExactKeys(rule, []string{"score", "deny"})
				rIsBrief[idx], rIsDeny[idx] = ib, idn
				rScores[idx], rScoresOK[idx] = exactInt(rule["score"])
				var reasonVal any
				if ib {
					reasonVal = rule["brief"]
				} else if idn {
					reasonVal = rule["deny"]
				}
				rs, rIsStr := reasonVal.(string)
				rReasonOK[idx], _ = farivalidate.TryFarisiteValidReasonText(rs, rIsStr, 1024)
			}
		}
		rChk, rErr := farivalidate.TryFarisiteValidateGuideRules(key, rKeys, rIsBrief, rIsDeny, rScoresOK, rScores, rReasonOK)
		if rErr != nil {
			return nil, rErr
		}
		if !rChk.Ok {
			return nil, errors.New(rChk.ErrorMsg)
		}
	}
	return bundle, nil
}

func loadGuides(siteRoot string) ([]byte, map[string]any, error) {
	raw, err := os.ReadFile(filepath.Join(siteRoot, filepath.FromSlash(guidesBundleRel)))
	if err != nil {
		return nil, nil, err
	}
	wantSum, err := os.ReadFile(filepath.Join(siteRoot, filepath.FromSlash(guidesChecksumRel)))
	if err != nil {
		return nil, nil, err
	}
	if chk, cerr := farivalidate.TryFarisiteCheckChecksumMatch(bytes.Equal(guidesChecksum(raw), wantSum), false, "guides"); cerr != nil {
		return nil, nil, cerr
	} else if !chk.Ok {
		return nil, nil, errors.New(chk.ErrorMsg)
	}
	bundle, err := validateGuides(raw)
	if err != nil {
		return nil, nil, err
	}
	return raw, bundle, nil
}

func publicGuidesBundle(checkout string) ([]byte, error) {
	pkgDir := filepath.Join(checkout, "internal", "modelguide")
	raw, err := os.ReadFile(filepath.Join(pkgDir, "bundle.json"))
	if err != nil {
		return nil, err
	}
	bundle, err := validateGuides(raw)
	if err != nil {
		return nil, err
	}
	guides := bundle["guides"].(map[string]any)
	sourcesDir := filepath.Join(pkgDir, "guides")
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
		return nil, errors.New("invalid public guide catalog")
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
	items := make([]farivalidate.GuideCatalogItemInF5, 0, len(guides))
	for key, rawGuide := range guides {
		rawCatAliases, inCatalog := catalog[key]
		_, hasFari := fariSet[key]
		aliasesMatch, srcMatches := false, false
		if inCatalog && hasFari {
			guide := rawGuide.(map[string]any)
			if catAliases, aok := toSortedStringSlice(rawCatAliases); aok {
				if guideAliases, gok := toStringSlice(guide["aliases"]); gok && slices.Equal(guideAliases, catAliases) {
					aliasesMatch = true
					if srcBytes, rerr := os.ReadFile(filepath.Join(sourcesDir, key+".fari")); rerr != nil {
						return nil, rerr
					} else {
						srcMatches = bytes.Equal([]byte(guide["source"].(string)), srcBytes)
					}
				}
			}
		}
		items = append(items, farivalidate.GuideCatalogItemInF5{
			Key: key, InCatalog: inCatalog, HasFari: hasFari,
			AliasesMatch: aliasesMatch, SourceMatches: srcMatches,
		})
	}
	if gchk, gerr := farivalidate.TryFarisiteCheckGuideCatalogInventory(int64(len(guides)), int64(len(catalog)), int64(len(fariSet)), items); gerr != nil {
		return nil, gerr
	} else if !gchk.Ok {
		return nil, errors.New(gchk.ErrorMsg)
	}
	return raw, nil
}

func toStringSlice(v any) ([]string, bool) {
	arr, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, len(arr))
	for i, item := range arr {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		out[i] = s
	}
	return out, true
}

func toSortedStringSlice(v any) ([]string, bool) {
	out, ok := toStringSlice(v)
	if !ok {
		return nil, false
	}
	slices.Sort(out)
	return out, true
}

func runGuides(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("farisite guides", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var importFrom, siteFlag string
	var checkOnly bool
	fs.StringVar(&importFrom, "import-from", "", "Nectere checkout root")
	fs.BoolVar(&checkOnly, "check", false, "verify without writing")
	fs.StringVar(&siteFlag, "site", "", "path to site directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fchk, ferr := farivalidate.TryFarisiteCheckCliTapersGuidesFlags("guides", int64(fs.NArg()), fitUTF8Prefix(fs.Arg(0), 128), checkOnly, fitUTF8Prefix(importFrom, 256)); ferr != nil {
		return ferr
	} else if !fchk.Ok {
		return errors.New(fchk.ErrorMsg)
	}
	siteRoot, err := resolveSiteRoot(siteFlag)
	if err != nil {
		return err
	}
	if importFrom != "" {
		raw, err := publicGuidesBundle(importFrom)
		if err != nil {
			return err
		}
		bundlePath := filepath.Join(siteRoot, filepath.FromSlash(guidesBundleRel))
		sumPath := filepath.Join(siteRoot, filepath.FromSlash(guidesChecksumRel))
		if checkOnly {
			existing, err := os.ReadFile(bundlePath)
			if err != nil {
				return err
			}
			if chk, cerr := farivalidate.TryFarisiteCheckChecksumMatch(bytes.Equal(raw, existing), true, "guides"); cerr != nil {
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
			if err := os.WriteFile(sumPath, guidesChecksum(raw), 0o644); err != nil {
				return err
			}
		}
	}
	raw, bundle, err := loadGuides(siteRoot)
	if err != nil {
		return err
	}
	guides := bundle["guides"].(map[string]any)
	line, lerr := farivalidate.TryFarisiteBundleVerifiedLine("guides", int64(len(guides)), sha256Hex(raw))
	if lerr != nil {
		return lerr
	}
	_, err = fmt.Fprintln(stdout, line)
	return err
}
