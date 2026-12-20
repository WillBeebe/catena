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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	guidesBundleRel   = "guides/v1.json"
	guidesChecksumRel = "guides/v1.sha256"
	guidesSchemaV1    = "fari/model-guides/v1"
)

var (
	guideRoles = []string{"implement", "review", "plan", "design", "research"}
	guideTiers = []string{"", "trivial", "standard", "complex", "critical"}
	guideIDRE  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,95}$`)
)

var (
	guidePrefixes = buildGuidePrefixes()
	guideRuleKeys = buildGuideRuleKeys()
)

func buildGuidePrefixes() []string {
	var out []string
	for _, role := range guideRoles {
		for _, mode := range []string{"read", "write"} {
			out = append(out, role+"/"+mode+"/")
		}
	}
	return out
}

func buildGuideRuleKeys() map[string]struct{} {
	out := make(map[string]struct{})
	for _, prefix := range guidePrefixes {
		for _, tier := range append(slices.Clone(guideTiers), "*") {
			out[prefix+tier] = struct{}{}
		}
	}
	return out
}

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
	s := num.String()
	if strings.ContainsAny(s, ".eE") {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	return n, err == nil
}

func normalizeModelAlias(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	return strings.Trim(s, "-")
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func guidesChecksum(raw []byte) []byte {
	return []byte(fmt.Sprintf("%s  %s\n", sha256Hex(raw), filepath.Base(guidesBundleRel)))
}

// validateGuides validates the public fari/model-guides/v1 JSON bundle independently.
func validateGuides(raw []byte) (map[string]any, error) {
	rootVal, err := decodeUniqueJSON(raw)
	if err != nil {
		return nil, err
	}
	bundle, ok := rootVal.(map[string]any)
	if !ok || !hasExactKeys(bundle, []string{"schema", "guides"}) || bundle["schema"] != guidesSchemaV1 {
		return nil, errors.New("expected fari/model-guides/v1")
	}
	guides, ok := bundle["guides"].(map[string]any)
	if !ok {
		return nil, errors.New("missing default guide")
	}
	if _, ok := guides["default"]; !ok {
		return nil, errors.New("missing default guide")
	}

	names := make(map[string]struct{})
	for key, rawGuide := range guides {
		guide, ok := rawGuide.(map[string]any)
		if !guideIDRE.MatchString(key) || !ok || !hasExactKeys(guide, []string{"source", "sha256", "aliases", "rules"}) {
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
		allAliases := make([]any, 0, 1+len(aliasArr))
		allAliases = append(allAliases, key)
		allAliases = append(allAliases, aliasArr...)
		for _, a := range allAliases {
			str, ok := a.(string)
			name := ""
			if ok {
				name = normalizeModelAlias(str)
			}
			if name == "" {
				return nil, fmt.Errorf("invalid or duplicate model alias in %s", key)
			}
			if _, dup := names[name]; dup {
				return nil, fmt.Errorf("invalid or duplicate model alias in %s", key)
			}
			names[name] = struct{}{}
		}
		rules, ok := guide["rules"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid rules for %s", key)
		}
		for rk := range rules {
			if _, allowed := guideRuleKeys[rk]; !allowed {
				return nil, fmt.Errorf("invalid rules for %s", key)
			}
		}
		for _, prefix := range guidePrefixes {
			if _, hasWild := rules[prefix+"*"]; !hasWild {
				for _, tier := range guideTiers {
					if _, hasExact := rules[prefix+tier]; !hasExact {
						return nil, fmt.Errorf("missing case for %s %s", key, prefix)
					}
				}
			}
		}
		for caseKey, rawRule := range rules {
			rule, ok := rawRule.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("invalid ruling for %s %s", key, caseKey)
			}
			isBrief := hasExactKeys(rule, []string{"score", "brief"})
			isDeny := hasExactKeys(rule, []string{"score", "deny"})
			if !isBrief && !isDeny {
				return nil, fmt.Errorf("invalid ruling for %s %s", key, caseKey)
			}
			score, ok := exactInt(rule["score"])
			if !ok || score < 0 || score > 100 || (isDeny && score != 0) {
				return nil, fmt.Errorf("invalid score for %s %s", key, caseKey)
			}
			var reasonVal any
			if isBrief {
				reasonVal = rule["brief"]
			} else {
				reasonVal = rule["deny"]
			}
			reason, ok := reasonVal.(string)
			if !ok || strings.TrimSpace(reason) == "" || len(reason) > 1024 || strings.ContainsAny(reason, "\r\n\x00") {
				return nil, fmt.Errorf("invalid brief for %s %s", key, caseKey)
			}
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
	if !bytes.Equal(guidesChecksum(raw), wantSum) {
		return nil, nil, errors.New("bundle checksum mismatch")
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
	if len(guides) != len(catalog) || len(guides) != len(fariSet) {
		return nil, errors.New("bundle differs from the public guide inventory")
	}
	for key, rawGuide := range guides {
		rawCatAliases, ok := catalog[key]
		if !ok {
			return nil, errors.New("bundle differs from the public guide inventory")
		}
		if _, hasFari := fariSet[key]; !hasFari {
			return nil, errors.New("bundle differs from the public guide inventory")
		}
		guide := rawGuide.(map[string]any)
		catAliases, ok := toSortedStringSlice(rawCatAliases)
		if !ok {
			return nil, fmt.Errorf("bundle differs from public guide %s", key)
		}
		guideAliases, ok := toStringSlice(guide["aliases"])
		if !ok || !slices.Equal(guideAliases, catAliases) {
			return nil, fmt.Errorf("bundle differs from public guide %s", key)
		}
		srcBytes, err := os.ReadFile(filepath.Join(sourcesDir, key+".fari"))
		if err != nil {
			return nil, err
		}
		if !bytes.Equal([]byte(guide["source"].(string)), srcBytes) {
			return nil, fmt.Errorf("bundle differs from public guide %s", key)
		}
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
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if !checkOnly && importFrom == "" {
		return errors.New("specify -check or -import-from NECTERE")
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
			if !bytes.Equal(raw, existing) {
				return errors.New("Catena's guide bundle is stale")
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
	_, err = fmt.Fprintf(stdout, "Verified %d public guides, SHA-256 %s\n", len(guides), sha256Hex(raw))
	return err
}
