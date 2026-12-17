#!/usr/bin/env python3
"""Generate or verify SOURCE_MANIFEST.json for all git-tracked files."""
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MANIFEST = ROOT / "SOURCE_MANIFEST.json"
HEX64 = re.compile(r"^[0-9a-f]{64}$")


def tracked_files() -> list[str]:
    raw = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT)
    names = {p.decode("utf-8") for p in raw.split(b"\0") if p}
    names.discard("SOURCE_MANIFEST.json")
    return sorted(names)


def compute() -> list[dict[str, str]]:
    entries = []
    for rel in tracked_files():
        digest = hashlib.sha256((ROOT / rel).read_bytes()).hexdigest()
        entries.append({"path": rel, "sha256": digest})
    return entries


def check() -> int:
    try:
        entries = json.loads(MANIFEST.read_text(encoding="utf-8"))
    except Exception as exc:
        print(f"Failed to parse {MANIFEST.name}: {exc}", file=sys.stderr)
        return 1
    if not isinstance(entries, list):
        print(f"{MANIFEST.name} must be a JSON array", file=sys.stderr)
        return 1

    expected = compute()
    errors: list[str] = []
    seen: list[str] = []
    for idx, entry in enumerate(entries):
        if not isinstance(entry, dict) or set(entry.keys()) != {"path", "sha256"}:
            errors.append(f"entry[{idx}] must have exact keys 'path' and 'sha256'")
            continue
        if not HEX64.match(str(entry["sha256"])):
            errors.append(f"entry[{idx}] invalid sha256: {entry['sha256']!r}")
        seen.append(entry["path"])
    if seen != sorted(seen):
        errors.append(f"{MANIFEST.name} is not sorted lexicographically")
    if entries != expected:
        got_map = {e["path"]: e["sha256"] for e in entries if isinstance(e, dict) and "path" in e}
        exp_map = {e["path"]: e["sha256"] for e in expected}
        for rel in sorted(set(exp_map) - set(got_map)):
            errors.append(f"missing: {rel}")
        for rel in sorted(set(got_map) - set(exp_map)):
            errors.append(f"extra: {rel}")
        for rel in sorted(set(exp_map) & set(got_map)):
            if got_map[rel] != exp_map[rel]:
                errors.append(f"mismatch: {rel}")
    if errors:
        print("SOURCE_MANIFEST.json verification failed:\n  " + "\n  ".join(errors), file=sys.stderr)
        return 1
    print(f"Verified {len(entries)} SOURCE_MANIFEST.json entries.")
    return 0


def main() -> int:
    if "--check" in sys.argv[1:]:
        return check()
    entries = compute()
    MANIFEST.write_text(json.dumps(entries, indent=2) + "\n", encoding="utf-8")
    print(f"Wrote {len(entries)} entries to {MANIFEST.name}.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
