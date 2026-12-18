#!/usr/bin/env python3
"""Exercise the actual five CLIs using ephemeral keys and fresh local builds.

Supports both legacy five-binary directories (tessera, forma, testis, portus,
casus) and catena-kit builds (catena-kit/speculum providing tessera/forma/testis,
catena-kit/portus providing portus, and optional --builtin-check when the
archived casus binary is not built).
"""

import argparse
import hashlib
import json
from pathlib import Path
import re
import subprocess
import tempfile

HEX64 = re.compile(r"^[0-9a-f]{64}$")


def _is_int(value):
    return isinstance(value, int) and not isinstance(value, bool)


def digest(path):
    with path.open("rb") as handle:
        return hashlib.file_digest(handle, "sha256").hexdigest()


def require(condition, detail):
    if not condition:
        raise RuntimeError(detail)


def check_observations(observations):
    """Mirror casus.Check invariants for --builtin-check conformance runs."""
    failures = []

    def expect(ok, problem):
        if not ok:
            failures.append(problem)

    artifact_bytes = observations["artifact_bytes"]
    artifact_sha = observations["artifact_sha256"]
    received_sha = observations["received_sha256"]
    resumed_bytes = observations["resumed_bytes"]
    interruption_exit = observations["interruption_exit"]
    duplicate_exit = observations["duplicate_exit"]
    bad_input_exit = observations["bad_input_exit"]

    expect(observations["schema"] == "casus/observations/v1", "unsupported observations schema")
    expect(_is_int(artifact_bytes) and artifact_bytes > 0,
           "artifact must be nonempty")
    expect(isinstance(artifact_sha, str) and bool(HEX64.match(artifact_sha)),
           "invalid artifact SHA-256")
    expect(isinstance(received_sha, str) and received_sha == artifact_sha,
           "received bytes differ from the approved artifact")
    expect(_is_int(interruption_exit) and interruption_exit == 2,
           "transfer did not report a controlled interruption")
    expect(_is_int(resumed_bytes) and _is_int(artifact_bytes)
           and 0 < resumed_bytes < artifact_bytes,
           "resume must reuse a proper prefix")
    expect(_is_int(duplicate_exit) and duplicate_exit == 1,
           "duplicate publication was not refused")
    expect(observations["duplicate_unchanged"] is True,
           "duplicate publication changed the destination")
    expect(_is_int(bad_input_exit) and bad_input_exit == 1,
           "corrupt input was not rejected")
    expect(observations["missing_verdict"] == "unavailable",
           "missing worker was not reported as unavailable")
    expect(observations["conflict_verdict"] == "signed_mismatch",
           "conflicting signed results were not distinguished")
    expect(observations["final_verdict"] == "reproduced",
           "final comparison did not reproduce the result")
    return {
        "accepted": len(failures) == 0,
        "observations": observations,
        "failures": failures,
    }


def resolve_commands(bin_dir, overrides=None, builtin_check=False):
    """Resolve CLI command prefixes for each conformance tool."""
    overrides = overrides or {}
    commands = {}

    for tool in ("tessera", "forma", "testis", "portus"):
        explicit = overrides.get(tool)
        if explicit is not None:
            commands[tool] = [explicit.resolve()]
        elif bin_dir is not None:
            commands[tool] = [bin_dir / tool]
        else:
            raise ValueError(f"missing executable for {tool}: pass --bin-dir or --{tool}-bin")

    if not builtin_check:
        explicit_casus = overrides.get("casus")
        if explicit_casus is not None:
            commands["casus"] = [explicit_casus.resolve()]
        elif bin_dir is not None:
            commands["casus"] = [bin_dir / "casus"]
        else:
            raise ValueError("missing executable for casus: pass --bin-dir, --casus-bin, or --builtin-check")
    return commands


def exercise(bins, source, root, reports, *, commands=None, builtin_check=False):
    if commands is None:
        commands = resolve_commands(bins, builtin_check=builtin_check)

    def run(tool, *args, expect=0, save=False):
        expected = (expect,) if isinstance(expect, int) else tuple(expect)
        cmd = [*commands[tool], *map(str, args)]
        completed = subprocess.run(
            cmd, capture_output=True, timeout=300, cwd=root
        )
        if completed.returncode not in expected:
            raise RuntimeError(
                f"{tool} {args[0]} returned {completed.returncode}, expected {expect}. "
                f"{completed.stderr.decode(errors='replace')}"
            )
        report = json.loads(completed.stdout)
        status = {0: "ok", 1: "error", 2: "attention", 3: "attention"}[completed.returncode]
        require(report["schema"] == "agent-report/v1"
                and report["project"] == tool
                and report["status"] == status, f"unexpected {tool} report")
        if save:
            with (reports / f"{tool}.json").open("xb") as output:
                output.write(completed.stdout)
        return report["result"], completed.returncode

    # These roles share one administrator in the exercise. Separate owners
    # must confirm both IDs independently when using the tools for real work.
    roles = ("owner", "witness")
    identities = {}
    sources = {}
    artifacts = {}
    replies = {}
    for role in roles:
        directory = root / role
        key, _ = run("tessera", "keygen", "--dir", directory, "--label", role)
        identities[role] = key["public_id"]
        sources[role] = directory / "main.go"
        sources[role].write_bytes(source.read_bytes())
        artifacts[role] = directory / "output"
        replies[role] = directory / "reply.json"
    pair = root / "pair.json"
    pins, _ = run("tessera", "pair",
                  "--owner", root / "owner/public.json", "--owner-id", identities["owner"],
                  "--witness", root / "witness/public.json", "--witness-id", identities["witness"],
                  "--out", pair, save=True)
    require(digest(pair) == pins["pair_sha256"], "stored pair changed")
    recipe = root / "recipe.json"
    run("forma", "plan", "--source", sources["owner"], "--out", recipe)
    request = root / "request.json"

    def common(role, challenge=request):
        return ["--pair", pair, "--pair-sha256", pins["pair_sha256"], "--request", challenge,
                "--source", sources[role], "--recipe", recipe]

    run("testis", "request", *common("owner"), "--key", root / "owner/private.json")
    run("testis", "inspect", *common("witness"))

    altered = root / "edited.go"
    altered.write_bytes(sources["owner"].read_bytes() + b"\n// stale source\n")
    _, bad_input = run("forma", "build", "--source", altered, "--recipe", recipe,
                       "--out", root / "unapproved", expect=1)
    require(not (root / "unapproved").exists(), "changed source produced an output")

    def sign(role, artifact, reply, challenge=request):
        run("testis", "respond", *common(role, challenge), "--role", role,
            "--key", root / role / "private.json", "--artifact", artifact, "--reply", reply)

    def compare(reply, artifact, code, challenge=request, original=replies["owner"]):
        return run("testis", "compare", *common("owner", challenge),
                   "--owner-reply", original, "--owner-file", artifacts["owner"],
                   "--witness-reply", reply, "--witness-file", artifact, expect=code, save=code == 0)[0]

    for role in roles:
        build, _ = run("forma", "build", "--source", sources[role], "--recipe", recipe,
                       "--out", artifacts[role], save=role == "owner")
        require(build["artifact_sha256"] == digest(artifacts[role]), "build digest changed")
        sign(role, artifacts[role], replies[role])
        if role == "owner":
            missing = compare(replies["witness"], artifacts["witness"], 3)

    # Use a separate request for the disagreement drill. Neither signer should
    # attest two different answers to the same request.
    challenge = root / "second-request.json"
    original = root / "second-owner.json"
    run("testis", "request", *common("owner", challenge), "--key", root / "owner/private.json")
    sign("owner", artifacts["owner"], original, challenge)
    other = root / "conflict"
    other.write_bytes(artifacts["witness"].read_bytes() + b"!")
    other_reply = root / "conflict.json"
    sign("witness", other, other_reply, challenge)
    conflict = compare(other_reply, other, 2, challenge, original)
    # A signed answer from that drill cannot be replayed here.
    compare(other_reply, other, 1)
    require(conflict["first_difference"] == artifacts["owner"].stat().st_size,
            "unexpected first different byte")

    approved, _ = run("testis", "verify", *common("owner"), "--role", "witness",
                      "--reply", replies["witness"])
    require(approved["sha256"] == digest(artifacts["owner"]) and
            approved["size"] == artifacts["owner"].stat().st_size, "local approval refused")
    dest = root / "delivered"
    transfer = ["receive", "--source", artifacts["witness"], "--dest", dest,
                "--sha256", approved["sha256"], "--size", approved["size"]]
    limit = approved["size"] // 3
    _, interrupted = run("portus", *transfer, "--max-bytes", limit, expect=2)
    require(not dest.exists(), "incomplete transfer became visible")
    delivered, _ = run("portus", *transfer, save=True)
    require(delivered["resumed_bytes"] == limit, "progress lost between processes")
    before = dest.stat()
    retry_result, duplicate = run("portus", *transfer, expect=(0, 1))
    if duplicate == 0:
        # Portus v1.1+ makes same-approval retries idempotent for post-link crash
        # recovery while still refusing conflicting publications to an existing dest.
        require(retry_result.get("already_published") is True
                and retry_result.get("sha256") == approved["sha256"],
                "unexpected idempotent portus retry report")
        after_retry = dest.stat()
        require(before.st_ino == after_retry.st_ino
                and before.st_mtime_ns == after_retry.st_mtime_ns,
                "idempotent portus retry modified destination")
        conflict_transfer = [
            "receive", "--source", other, "--dest", dest,
            "--sha256", digest(other), "--size", other.stat().st_size,
        ]
        _, duplicate = run("portus", *conflict_transfer, expect=1)
    final = compare(replies["witness"], dest, 0)
    observations = {
        "schema": "casus/observations/v1",
        "artifact_bytes": approved["size"],
        "artifact_sha256": approved["sha256"],
        "received_sha256": digest(dest),
        "resumed_bytes": delivered["resumed_bytes"],
        "interruption_exit": interrupted,
        "duplicate_exit": duplicate,
        "duplicate_unchanged": before.st_ino == dest.stat().st_ino
                               and before.st_mtime_ns == dest.stat().st_mtime_ns,
        "bad_input_exit": bad_input,
        "missing_verdict": missing["verdict"],
        "conflict_verdict": conflict["verdict"],
        "final_verdict": final["verdict"],
    }
    checks = root / "observations.json"
    checks.write_text(json.dumps(observations), encoding="utf-8")
    if builtin_check:
        result = check_observations(observations)
        status = "ok" if result["accepted"] else "attention"
        summary = (
            "Submitted observations passed all transfer and reproduction checks."
            if result["accepted"]
            else "One or more fault checks failed."
        )
        casus_report = {
            "schema": "agent-report/v1",
            "project": "casus",
            "status": status,
            "summary": summary,
            "result": result,
        }
        with (reports / "casus.json").open("xb") as output:
            output.write((json.dumps(casus_report) + "\n").encode("utf-8"))
        require(result["accepted"], "built-in casus checks failed: " + "; ".join(result["failures"]))
    else:
        run("casus", "check", "--observations", checks, save=True)
    return observations


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bin-dir", type=Path, help="directory of trusted local tools")
    parser.add_argument("--source", required=True, type=Path, help="reviewed, single-file Go program")
    parser.add_argument("--reports", required=True, type=Path, help="fresh directory for five Legatus reports")
    parser.add_argument("--tessera-bin", type=Path, help="explicit path to tessera binary (e.g. catena-kit/speculum)")
    parser.add_argument("--forma-bin", type=Path, help="explicit path to forma binary (e.g. catena-kit/speculum)")
    parser.add_argument("--testis-bin", type=Path, help="explicit path to testis binary (e.g. catena-kit/speculum)")
    parser.add_argument("--portus-bin", type=Path, help="explicit path to portus binary (e.g. catena-kit/portus)")
    parser.add_argument("--casus-bin", type=Path, help="explicit path to archived casus checker binary")
    parser.add_argument(
        "--builtin-check",
        action="store_true",
        help="validate casus/observations/v1 in Python and emit casus.json without an external casus binary",
    )
    args = parser.parse_args()
    if args.casus_bin and args.builtin_check:
        parser.error("--casus-bin and --builtin-check are mutually exclusive")
    bin_dir = args.bin_dir.resolve() if args.bin_dir else None
    overrides = {
        "tessera": args.tessera_bin,
        "forma": args.forma_bin,
        "testis": args.testis_bin,
        "portus": args.portus_bin,
        "casus": args.casus_bin,
    }
    try:
        commands = resolve_commands(
            bin_dir,
            overrides=overrides,
            builtin_check=args.builtin_check,
        )
    except ValueError as exc:
        parser.error(str(exc))

    reports = args.reports.resolve()
    reports.mkdir(mode=0o700)
    with tempfile.TemporaryDirectory(prefix="casus-") as tmp:
        observations = exercise(
            bin_dir,
            args.source.resolve(),
            Path(tmp).resolve(),
            reports,
            commands=commands,
            builtin_check=args.builtin_check,
        )
    print(json.dumps(observations, indent=2))


if __name__ == "__main__":
    main()
