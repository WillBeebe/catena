"""Mirror and verify Nectere's public Fari guides. No network or private config."""

import argparse
from hashlib import sha256
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parent
BUNDLE = Path("guides/v1.json")
CHECKSUM = Path("guides/v1.sha256")
ROLES = ("implement", "review", "plan", "design", "research")
TIERS = ("", "trivial", "standard", "complex", "critical")
PREFIXES = tuple(f"{role}/{mode}/" for role in ROLES for mode in ("read", "write"))
RULE_KEYS = {prefix + tier for prefix in PREFIXES for tier in (*TIERS, "*")}


def unique_keys(pairs):
    result = {}
    for name, value in pairs:
        if name in result:
            raise ValueError(f"Duplicate JSON field {name!r}")
        result[name] = value
    return result


def validate(raw: bytes) -> dict:
    """Check the public v1 format independently of Nectere's Go loader."""
    bundle = json.loads(raw.decode("utf-8"), object_pairs_hook=unique_keys)
    if not isinstance(bundle, dict) or set(bundle) != {"schema", "guides"} or bundle["schema"] != "fari/model-guides/v1":
        raise ValueError("Expected fari/model-guides/v1")
    guides = bundle["guides"]
    if not isinstance(guides, dict) or "default" not in guides:
        raise ValueError("Missing default guide")
    names = set()
    for key, guide in guides.items():
        if not re.fullmatch(r"[a-z0-9][a-z0-9-]{0,95}", key) or not isinstance(guide, dict) or set(guide) != {"source", "sha256", "aliases", "rules"}:
            raise ValueError(f"Invalid guide {key!r}")
        src = guide["source"]
        if not isinstance(src, str) or not src or sha256(src.encode()).hexdigest() != guide["sha256"]:
            raise ValueError(f"Source digest mismatch for {key}")
        if not isinstance(guide["aliases"], list):
            raise ValueError(f"Invalid aliases for {key}")
        for alias in [key, *guide["aliases"]]:
            name = alias.strip().lower().replace("_", "-").replace(" ", "-").strip("-") if isinstance(alias, str) else ""
            if not name or name in names:
                raise ValueError(f"Invalid or duplicate model alias in {key}")
            names.add(name)
        rules = guide["rules"]
        if not isinstance(rules, dict) or rules.keys() - RULE_KEYS:
            raise ValueError(f"Invalid rules for {key}")
        for prefix in PREFIXES:
            if prefix + "*" not in rules and any(prefix + tier not in rules for tier in TIERS):
                raise ValueError(f"Missing case for {key} {prefix}")
        for case, rule in rules.items():
            if not isinstance(rule, dict) or set(rule) not in ({"score", "brief"}, {"score", "deny"}):
                raise ValueError(f"Invalid ruling for {key} {case}")
            score = rule["score"]
            if type(score) is not int or not 0 <= score <= 100 or ("deny" in rule and score != 0):
                raise ValueError(f"Invalid score for {key} {case}")
            reason = rule.get("brief", rule.get("deny"))
            if not isinstance(reason, str) or not reason.strip() or len(reason.encode()) > 1024 or any(c in reason for c in "\r\n\0"):
                raise ValueError(f"Invalid brief for {key} {case}")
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
    package = checkout / "internal/modelguide"
    raw = (package / "bundle.json").read_bytes()
    guides = validate(raw)["guides"]
    sources = package / "guides"
    catalog = json.loads((sources / "catalog.json").read_bytes(), object_pairs_hook=unique_keys)
    if guides.keys() != catalog.keys() or set(guides) != {path.stem for path in sources.glob("*.fari")}:
        raise ValueError("Bundle differs from the public guide inventory")
    for key, guide in guides.items():
        if guide["aliases"] != sorted(catalog[key]) or guide["source"].encode() != (sources / f"{key}.fari").read_bytes():
            raise ValueError(f"Bundle differs from public guide {key}")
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
                    raise ValueError("Catena's guide bundle is stale")
            else:
                (ROOT / BUNDLE).parent.mkdir(exist_ok=True)
                (ROOT / BUNDLE).write_bytes(raw)
                (ROOT / CHECKSUM).write_bytes(checksum(raw))
        raw, bundle = load()
        print(f"Verified {len(bundle['guides'])} public guides, SHA-256 {sha256(raw).hexdigest()}")
    except (OSError, ValueError) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
