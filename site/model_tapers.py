"""Mirror and verify Nectere's public Fari model tapers. No network or private config."""

import argparse
from hashlib import sha256
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parent
BUNDLE = Path("tapers/v1.json")
CHECKSUM = Path("tapers/v1.sha256")
DIRECTIONS = ("down", "up")
CATEGORIES = ("thinking_effort", "model_tier")
CONTEXT_BINS = ("small", "medium", "large", "xlarge")
CACHE_STATES = ("warm", "cold")
REMAINING_BINS = ("short", "medium", "long")
ACTIONS = {"step", "single_jump", "preserve_kv", "escalate", "keep"}
KV_STATUSES = {"unknown", "preserve", "bust"}
MODEL_MODES = {"active", "shadow", "off"}
MODE_PARAMS = {
    "taper_model_mode",
    "cost_model_mode",
    "start_model_mode",
    "arbiter_mode",
}
INT_PARAM_BOUNDS = {
    "min_conf_thinking": (50, 99),
    "min_conf_model": (50, 99),
    "min_conf_escalate": (50, 99),
    "cache_margin_pct": (100, 300),
    "cache_ttl_sec": (30, 7200),
    "max_switches_per_gen": (1, 8),
    "min_model_calls": (1, 32),
    "min_steps": (1, 128),
    "switch_cooldown_sec": (5, 600),
    "base_rank": (1, 4),
    "budget_tight_pct": (5, 80),
    "budget_critical_pct": (1, 50),
    "quota_tight_pct": (5, 80),
    "quota_critical_pct": (1, 50),
}
BOOL_PARAMS = {"single_jump_on_bust", "allow_lite_tail"}
PARAM_KEYS = set(INT_PARAM_BOUNDS) | BOOL_PARAMS | MODE_PARAMS | {"kv_cache_preserved"}
REQUIRED_TAPER_KEYS = {"source", "sha256", "aliases", "rules", "params"}
ALLOWED_TAPER_KEYS = REQUIRED_TAPER_KEYS | {"pairs"}
ID_RE = re.compile(r"^[a-z0-9][a-z0-9-]{0,95}$")
PAIR_RE = re.compile(r"^[a-z0-9][a-z0-9._-]{0,95}->[a-z0-9][a-z0-9._-]{0,95}$")
CASES = tuple(
    (d, c, x, k, r)
    for d in DIRECTIONS
    for c in CATEGORIES
    for x in CONTEXT_BINS
    for k in CACHE_STATES
    for r in REMAINING_BINS
)


def lookup_order(d: str, c: str, x: str, k: str, r: str) -> tuple[str, ...]:
    return (
        f"{d}/{c}/{x}/{k}/{r}",
        f"{d}/{c}/{x}/{k}/*",
        f"{d}/{c}/*/{k}/{r}",
        f"{d}/{c}/*/{k}/*",
        f"{d}/{c}/*/*/*",
        f"{d}/*/*/*/*",
    )


RULE_KEYS = {key for state in CASES for key in lookup_order(*state)}


def unique_keys(pairs):
    result = {}
    for name, value in pairs:
        if name in result:
            raise ValueError(f"Duplicate JSON field {name!r}")
        result[name] = value
    return result


def _valid_reason(value: object) -> bool:
    return (
        isinstance(value, str)
        and bool(value.strip())
        and len(value.encode("utf-8")) <= 512
        and not any(ch in value for ch in "\r\n\0")
    )


def _validate_rule(key: str, case: str, rule: object) -> None:
    if not isinstance(rule, dict):
        raise ValueError(f"Invalid ruling for {key} {case}")
    fields = set(rule)
    if fields == {"action", "reason"}:
        if rule["action"] not in ACTIONS or not _valid_reason(rule["reason"]):
            raise ValueError(f"Invalid grant ruling for {key} {case}")
    elif fields == {"deny"}:
        if not _valid_reason(rule["deny"]):
            raise ValueError(f"Invalid deny ruling for {key} {case}")
    else:
        raise ValueError(f"Invalid ruling fields for {key} {case}")


def _validate_params(key: str, params: object) -> None:
    if not isinstance(params, dict) or set(params) != PARAM_KEYS:
        raise ValueError(f"Invalid params for {key}")
    for name, (lo, hi) in INT_PARAM_BOUNDS.items():
        val = params[name]
        if type(val) is not int or not lo <= val <= hi:
            raise ValueError(f"Invalid param {name} for {key}")
    for name in BOOL_PARAMS:
        if type(params[name]) is not bool:
            raise ValueError(f"Invalid param {name} for {key}")
    for name in MODE_PARAMS:
        val = params[name]
        if type(val) is not str or val not in MODEL_MODES:
            raise ValueError(f"Invalid param {name} for {key}")
    if params["budget_critical_pct"] >= params["budget_tight_pct"]:
        raise ValueError(f"Invalid param budget_critical_pct for {key}")
    if params["quota_critical_pct"] >= params["quota_tight_pct"]:
        raise ValueError(f"Invalid param quota_critical_pct for {key}")
    val_kv = params["kv_cache_preserved"]
    if type(val_kv) is not str or val_kv not in KV_STATUSES:
        raise ValueError(f"Invalid param kv_cache_preserved for {key}")


def validate(raw: bytes) -> dict:
    """Check the public v1 format independently of Nectere's Go loader."""
    bundle = json.loads(raw.decode("utf-8"), object_pairs_hook=unique_keys)
    if not isinstance(bundle, dict) or set(bundle) != {"schema", "tapers"} or bundle["schema"] != "fari/model-tapers/v1":
        raise ValueError("Expected fari/model-tapers/v1")
    tapers = bundle["tapers"]
    if not isinstance(tapers, dict) or "default" not in tapers:
        raise ValueError("Missing default taper")
    names = set()
    for key, taper in tapers.items():
        if (
            not ID_RE.fullmatch(key)
            or not isinstance(taper, dict)
            or not REQUIRED_TAPER_KEYS.issubset(taper)
            or set(taper) - ALLOWED_TAPER_KEYS
        ):
            raise ValueError(f"Invalid taper {key!r}")
        src = taper["source"]
        if not isinstance(src, str) or not src or sha256(src.encode("utf-8")).hexdigest() != taper["sha256"]:
            raise ValueError(f"Source digest mismatch for {key}")
        if not isinstance(taper["aliases"], list):
            raise ValueError(f"Invalid aliases for {key}")
        for alias in [key, *taper["aliases"]]:
            name = alias.strip().lower().replace("_", "-").replace(" ", "-").strip("-") if isinstance(alias, str) else ""
            if not name or name in names:
                raise ValueError(f"Invalid or duplicate model alias in {key}")
            names.add(name)
        _validate_params(key, taper["params"])
        rules = taper["rules"]
        if not isinstance(rules, dict) or rules.keys() - RULE_KEYS:
            raise ValueError(f"Invalid rules for {key}")
        for case, rule in rules.items():
            _validate_rule(key, case, rule)
        for state in CASES:
            matched = next((rules[cand] for cand in lookup_order(*state) if cand in rules), None)
            if matched is None:
                raise ValueError(f"Missing case for {key} {'/'.join(state)}")
            if state[0] == "up" and "deny" in matched:
                raise ValueError(f"Taper {key} denies upward escalation for {'/'.join(state)}")
        if "pairs" in taper:
            pairs = taper["pairs"]
            if not isinstance(pairs, dict) or len(pairs) > 256:
                raise ValueError(f"Invalid pairs for {key}")
            for pair, rule in pairs.items():
                if not PAIR_RE.fullmatch(pair) or not isinstance(rule, dict) or set(rule) != {"status", "reason"}:
                    raise ValueError(f"Invalid pair rule {pair!r} for {key}")
                if rule["status"] not in KV_STATUSES or not _valid_reason(rule["reason"]):
                    raise ValueError(f"Invalid pair rule {pair!r} for {key}")
    return bundle


def checksum(raw: bytes) -> bytes:
    return f"{sha256(raw).hexdigest()}  {BUNDLE.name}\n".encode("ascii")


def load(root: Path = ROOT) -> tuple[bytes, dict]:
    raw = (root / BUNDLE).read_bytes()
    if checksum(raw) != (root / CHECKSUM).read_bytes():
        raise ValueError("Bundle checksum mismatch")
    return raw, validate(raw)


def public_bundle(checkout: Path) -> bytes:
    # Accept only the checked-out public catalog and its exact sources.
    # Never resolve user configuration or merge operator overrides here.
    package = checkout / "internal/modeltaper"
    raw = (package / "bundle.json").read_bytes()
    tapers = validate(raw)["tapers"]
    sources = package / "tapers"
    catalog = json.loads((sources / "catalog.json").read_bytes(), object_pairs_hook=unique_keys)
    if tapers.keys() != catalog.keys() or set(tapers) != {path.stem for path in sources.glob("*.fari")}:
        raise ValueError("Bundle differs from the public taper inventory")
    for key, taper in tapers.items():
        if taper["aliases"] != sorted(catalog[key]) or taper["source"].encode("utf-8") != (sources / f"{key}.fari").read_bytes():
            raise ValueError(f"Bundle differs from public taper {key}")
    return raw


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--import-from", type=Path, metavar="NECTERE", help="Nectere checkout root")
    parser.add_argument("--check", action="store_true", help="Verify without writing")
    args = parser.parse_args()
    if not args.check and not args.import_from:
        parser.error("Specify --check or --import-from NECTERE")
    try:
        if args.import_from:
            raw = public_bundle(args.import_from)
            if args.check:
                if raw != (ROOT / BUNDLE).read_bytes():
                    raise ValueError("Catena's taper bundle is stale")
            else:
                (ROOT / BUNDLE).parent.mkdir(exist_ok=True)
                (ROOT / BUNDLE).write_bytes(raw)
                (ROOT / CHECKSUM).write_bytes(checksum(raw))
        raw, bundle = load()
        print(f"Verified {len(bundle['tapers'])} public tapers, SHA-256 {sha256(raw).hexdigest()}")
    except (OSError, ValueError) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
