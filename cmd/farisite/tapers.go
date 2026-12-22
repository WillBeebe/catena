package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	tapersBundleRel   = "tapers/v1.json"
	tapersChecksumRel = "tapers/v1.sha256"
	tapersSchemaV1    = "fari/model-tapers/v1"
)

var (
	taperDirections    = []string{"down", "up"}
	taperCategories    = []string{"thinking_effort", "model_tier"}
	taperContextBins   = []string{"small", "medium", "large", "xlarge"}
	taperCacheStates   = []string{"warm", "cold"}
	taperRemainingBins = []string{"short", "medium", "long"}
	taperActions       = map[string]struct{}{
		"step": {}, "single_jump": {}, "preserve_kv": {}, "escalate": {}, "keep": {},
	}
	taperKVStatuses = map[string]struct{}{
		"unknown": {}, "preserve": {}, "bust": {},
	}
	taperModelModes = map[string]struct{}{
		"active": {}, "shadow": {}, "off": {},
	}
	taperModeParams = []string{
		"taper_model_mode", "cost_model_mode", "start_model_mode", "arbiter_mode",
	}
	taperBoolParams = []string{
		"single_jump_on_bust", "allow_lite_tail",
	}
	taperIntBounds = map[string][2]int64{
		"min_conf_thinking":    {50, 99},
		"min_conf_model":       {50, 99},
		"min_conf_escalate":    {50, 99},
		"cache_margin_pct":     {100, 300},
		"cache_ttl_sec":        {30, 7200},
		"max_switches_per_gen": {1, 8},
		"min_model_calls":      {1, 32},
		"min_steps":            {1, 128},
		"switch_cooldown_sec":  {5, 600},
		"base_rank":            {1, 4},
		"budget_tight_pct":     {5, 80},
		"budget_critical_pct":  {1, 50},
		"quota_tight_pct":      {5, 80},
		"quota_critical_pct":   {1, 50},
	}
	taperIDRE   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,95}$`)
	taperPairRE = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,95}->[a-z0-9][a-z0-9._-]{0,95}$`)
)

type taperState struct {
	d, c, x, k, r string
}

var (
	taperParamKeys = buildTaperParamKeys()
	taperCases     = buildTaperCases()
	taperRuleKeys  = buildTaperRuleKeys()
)

func buildTaperParamKeys() []string {
	keys := make([]string, 0, len(taperIntBounds)+len(taperBoolParams)+len(taperModeParams)+1)
	for k := range taperIntBounds {
		keys = append(keys, k)
	}
	keys = append(keys, taperBoolParams...)
	keys = append(keys, taperModeParams...)
	keys = append(keys, "kv_cache_preserved")
	slices.Sort(keys)
	return keys
}

func buildTaperCases() []taperState {
	var out []taperState
	for _, d := range taperDirections {
		for _, c := range taperCategories {
			for _, x := range taperContextBins {
				for _, k := range taperCacheStates {
					for _, r := range taperRemainingBins {
						out = append(out, taperState{d, c, x, k, r})
					}
				}
			}
		}
	}
	return out
}

func taperLookupOrder(s taperState) [16]string {
	// Match Nectere's RenderFari order. Fewer wildcards win, then the
	// lexicographically first key. Direction always stays concrete.
	masks := [...]uint8{
		0b0000,
		0b1000, 0b0100, 0b0010, 0b0001,
		0b1100, 0b1010, 0b1001, 0b0110, 0b0101, 0b0011,
		0b1110, 0b1101, 0b1011, 0b0111,
		0b1111,
	}
	var keys [len(masks)]string
	for i, mask := range masks {
		fields := [...]string{s.c, s.x, s.k, s.r}
		for j := range fields {
			if mask&(0b1000>>j) != 0 {
				fields[j] = "*"
			}
		}
		keys[i] = s.d + "/" + strings.Join(fields[:], "/")
	}
	return keys
}

func buildTaperRuleKeys() map[string]struct{} {
	out := make(map[string]struct{})
	for _, st := range taperCases {
		for _, k := range taperLookupOrder(st) {
			out[k] = struct{}{}
		}
	}
	return out
}

func validTaperReason(v any) bool {
	s, ok := v.(string)
	if !ok {
		return false
	}
	return strings.TrimSpace(s) != "" && len(s) <= 512 && !strings.ContainsAny(s, "\r\n\x00")
}

func validateTaperRule(key, caseKey string, rawRule any) error {
	rule, ok := rawRule.(map[string]any)
	if !ok {
		return fmt.Errorf("invalid ruling for %s %s", key, caseKey)
	}
	if hasExactKeys(rule, []string{"action", "reason"}) {
		action, ok := rule["action"].(string)
		if !ok {
			return fmt.Errorf("invalid grant ruling for %s %s", key, caseKey)
		}
		if _, valid := taperActions[action]; !valid || !validTaperReason(rule["reason"]) {
			return fmt.Errorf("invalid grant ruling for %s %s", key, caseKey)
		}
		return nil
	}
	if hasExactKeys(rule, []string{"deny"}) {
		if !validTaperReason(rule["deny"]) {
			return fmt.Errorf("invalid deny ruling for %s %s", key, caseKey)
		}
		return nil
	}
	return fmt.Errorf("invalid ruling fields for %s %s", key, caseKey)
}

func validateTaperParams(key string, rawParams any) error {
	params, ok := rawParams.(map[string]any)
	// Nectere omits replacement when the profile declares no substitute.
	keys := taperParamKeys
	if raw, present := params["replacement"]; present {
		id, valid := raw.(string)
		if !valid || !taperIDRE.MatchString(id) {
			return fmt.Errorf("invalid param replacement for %s", key)
		}
		keys = slices.Concat(keys, []string{"replacement"})
	}
	if !ok || !hasExactKeys(params, keys) {
		return fmt.Errorf("invalid params for %s", key)
	}
	ints := make(map[string]int64, len(taperIntBounds))
	for name, bounds := range taperIntBounds {
		val, ok := exactInt(params[name])
		if !ok || val < bounds[0] || val > bounds[1] {
			return fmt.Errorf("invalid param %s for %s", name, key)
		}
		ints[name] = val
	}
	for _, name := range taperBoolParams {
		if _, ok := params[name].(bool); !ok {
			return fmt.Errorf("invalid param %s for %s", name, key)
		}
	}
	for _, name := range taperModeParams {
		val, ok := params[name].(string)
		if !ok {
			return fmt.Errorf("invalid param %s for %s", name, key)
		}
		if _, valid := taperModelModes[val]; !valid {
			return fmt.Errorf("invalid param %s for %s", name, key)
		}
	}
	if ints["budget_critical_pct"] >= ints["budget_tight_pct"] {
		return fmt.Errorf("invalid param budget_critical_pct for %s", key)
	}
	if ints["quota_critical_pct"] >= ints["quota_tight_pct"] {
		return fmt.Errorf("invalid param quota_critical_pct for %s", key)
	}
	kvVal, ok := params["kv_cache_preserved"].(string)
	if !ok {
		return fmt.Errorf("invalid param kv_cache_preserved for %s", key)
	}
	if _, valid := taperKVStatuses[kvVal]; !valid {
		return fmt.Errorf("invalid param kv_cache_preserved for %s", key)
	}
	return nil
}

func tapersChecksum(raw []byte) []byte {
	return []byte(fmt.Sprintf("%s  %s\n", sha256Hex(raw), filepath.Base(tapersBundleRel)))
}

func validateTapers(raw []byte) (map[string]any, error) {
	rootVal, err := decodeUniqueJSON(raw)
	if err != nil {
		return nil, err
	}
	bundle, ok := rootVal.(map[string]any)
	if !ok || !hasExactKeys(bundle, []string{"schema", "tapers"}) || bundle["schema"] != tapersSchemaV1 {
		return nil, errors.New("expected fari/model-tapers/v1")
	}
	tapers, ok := bundle["tapers"].(map[string]any)
	if !ok {
		return nil, errors.New("missing default taper")
	}
	if _, ok := tapers["default"]; !ok {
		return nil, errors.New("missing default taper")
	}

	requiredKeys := []string{"source", "sha256", "aliases", "rules", "params"}
	allowedKeys := map[string]struct{}{
		"source": {}, "sha256": {}, "aliases": {}, "rules": {}, "params": {}, "pairs": {},
	}
	names := make(map[string]struct{})

	for key, rawTaper := range tapers {
		taper, ok := rawTaper.(map[string]any)
		if !taperIDRE.MatchString(key) || !ok {
			return nil, fmt.Errorf("invalid taper %q", key)
		}
		for _, req := range requiredKeys {
			if _, exists := taper[req]; !exists {
				return nil, fmt.Errorf("invalid taper %q", key)
			}
		}
		for k := range taper {
			if _, allowed := allowedKeys[k]; !allowed {
				return nil, fmt.Errorf("invalid taper %q", key)
			}
		}
		src, ok := taper["source"].(string)
		digest, okD := taper["sha256"].(string)
		if !ok || !okD || src == "" || sha256Hex([]byte(src)) != digest {
			return nil, fmt.Errorf("source digest mismatch for %s", key)
		}
		aliasArr, ok := taper["aliases"].([]any)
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
		if err := validateTaperParams(key, taper["params"]); err != nil {
			return nil, err
		}
		rules, ok := taper["rules"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("invalid rules for %s", key)
		}
		for rk, rv := range rules {
			if _, allowed := taperRuleKeys[rk]; !allowed {
				return nil, fmt.Errorf("invalid rules for %s", key)
			}
			if err := validateTaperRule(key, rk, rv); err != nil {
				return nil, err
			}
		}
		for _, st := range taperCases {
			var matched map[string]any
			for _, cand := range taperLookupOrder(st) {
				if rv, exists := rules[cand]; exists {
					matched = rv.(map[string]any)
					break
				}
			}
			if matched == nil {
				return nil, fmt.Errorf("missing case for %s %s/%s/%s/%s/%s", key, st.d, st.c, st.x, st.k, st.r)
			}
			if st.d == "up" {
				if _, denied := matched["deny"]; denied {
					return nil, fmt.Errorf("taper %s denies upward escalation for %s/%s/%s/%s/%s", key, st.d, st.c, st.x, st.k, st.r)
				}
			}
		}
		if rawPairs, hasPairs := taper["pairs"]; hasPairs {
			pairs, ok := rawPairs.(map[string]any)
			if !ok || len(pairs) > 256 {
				return nil, fmt.Errorf("invalid pairs for %s", key)
			}
			for pairKey, rawPairRule := range pairs {
				pairRule, ok := rawPairRule.(map[string]any)
				if !taperPairRE.MatchString(pairKey) || !ok || !hasExactKeys(pairRule, []string{"status", "reason"}) {
					return nil, fmt.Errorf("invalid pair rule %q for %s", pairKey, key)
				}
				status, ok := pairRule["status"].(string)
				if !ok {
					return nil, fmt.Errorf("invalid pair rule %q for %s", pairKey, key)
				}
				if _, valid := taperKVStatuses[status]; !valid || !validTaperReason(pairRule["reason"]) {
					return nil, fmt.Errorf("invalid pair rule %q for %s", pairKey, key)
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
	if !bytes.Equal(tapersChecksum(raw), wantSum) {
		return nil, nil, errors.New("bundle checksum mismatch")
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
	if len(tapers) != len(catalog) || len(tapers) != len(fariSet) {
		return nil, errors.New("bundle differs from the public taper inventory")
	}
	for key, rawTaper := range tapers {
		rawCatAliases, ok := catalog[key]
		if !ok {
			return nil, errors.New("bundle differs from the public taper inventory")
		}
		if _, hasFari := fariSet[key]; !hasFari {
			return nil, errors.New("bundle differs from the public taper inventory")
		}
		taper := rawTaper.(map[string]any)
		catAliases, ok := toSortedStringSlice(rawCatAliases)
		if !ok {
			return nil, fmt.Errorf("bundle differs from public taper %s", key)
		}
		taperAliases, ok := toStringSlice(taper["aliases"])
		if !ok || !slices.Equal(taperAliases, catAliases) {
			return nil, fmt.Errorf("bundle differs from public taper %s", key)
		}
		srcBytes, err := os.ReadFile(filepath.Join(sourcesDir, key+".fari"))
		if err != nil {
			return nil, err
		}
		if !bytes.Equal([]byte(taper["source"].(string)), srcBytes) {
			return nil, fmt.Errorf("bundle differs from public taper %s", key)
		}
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
			if !bytes.Equal(raw, existing) {
				return errors.New("Catena's taper bundle is stale")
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
	_, err = fmt.Fprintf(stdout, "Verified %d public tapers, SHA-256 %s\n", len(tapers), sha256Hex(raw))
	return err
}
