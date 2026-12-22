# Independent operator pilot

Two owners each control a separate Nectere worker, its trusted identities, its local files and whether to sign. Each can stop at any point. Agree on what may be shared, use disposable tasks and preserve each worker's matching state backup. Never send private keys or copy the other operator's working directory.

## Prepare each machine

Use a reviewed Catena commit, Go 1.26.0, Bash, Git, shasum, jq and cached Go dependencies. Use a native [Speculum](https://github.com/WillBeebe/speculum/tree/2d3527fc122b13185c5c23af567e2227a91bc03a/cmd/speculum) and the native [Nectere 1.29.1](https://github.com/WillBeebe/nectere/releases/tag/v1.29.1) tools. The comparison targets are Linux amd64 files. Never execute a received binary.

From the Catena root set `REPOS` to the absolute parent of the [seven trusted clones](../collection.json). Check the [qualification evidence and expiry](../QUALIFICATION.md) before relying on previous results. Both owners run the following locally.

```bash
set -euo pipefail
umask 077
work=$(mktemp -d)
work=$(cd "$work" && pwd -P)
go run ./cmd/farisite pins "$REPOS" | LC_ALL=C sort > "$work/reviewed.txt"
bash qualification/pilot-inputs.sh "$work/cases"
cmp "$work/reviewed.txt" "$work/cases/source.txt"
cat "$work/cases/INPUTS.sha256"
```

Review the sorted revisions, expected hashes, [build script](rebuild.sh) and each recipe. Confirm the exact Catena commit and input digests with the other operator over an authenticated channel. Retain an independent local copy. After agreeing to build, use the same shell.

```bash
bash qualification/rebuild.sh "$REPOS" "$work/build"
export NECTERE_REPRODUCTION_DIR="$work/store"
mkdir "$NECTERE_REPRODUCTION_DIR"
cd "$work/cases"
shasum -a 256 -c INPUTS.sha256
```

Configure the disposable daemon to use the same absolute staging directory as its local CLI. Set `KEY` to your own approved private key path. Exchange **only** the two public files, named `owner.pub` and `witness.pub`. Independently authenticate the two public IDs as `OWNER_ID` and `WITNESS_ID`. Both operators create the same ordered pair locally.

```bash
speculum pair create --owner owner.pub --owner-id "$OWNER_ID" \
  --witness witness.pub --witness-id "$WITNESS_ID" --out pair.json
shasum -a 256 pair.json
```

Compare the fingerprints out of band. Set `PAIR_PIN` from your own retained approved value. Stop on any disagreement.

## Run one case at a time

Set `item` to `nex`, `comlink`, `dag-ctl`, `altered`, `offline` or `declined`. Use a new request and task per case. Both owners prepare the arguments locally.

```bash
shasum -a 256 -c INPUTS.sha256
speculum pair verify --pair pair.json --pair-sha256 "$PAIR_PIN" > verified.json
args=(--pair pair.json --pair-sha256 "$PAIR_PIN" --source source.txt
      --recipe "$item/recipe" --request "$item/request")
case "$item" in
  nex|comlink|dag-ctl) binary=$item ;;
  altered|offline|declined) binary=nex ;;
  *) exit 2 ;;
esac
```

The owner runs `speculum challenge request "${args[@]}" --key "$KEY"` and sends only the resulting request file to the witness. Both inspect and stage it, using the same relative path on their own machines.

```bash
speculum challenge inspect "${args[@]}" > "$item/inspect.json"
jq -n --slurpfile p pair.json --slurpfile ids verified.json \
  --slurpfile r "$item/request" --slurpfile i "$item/inspect.json" \
  '{pair:$p[0],inputs:$i[0].result.inputs,request:$r[0],
    owner_id:$ids[0].result.owner_id,witness_id:$ids[0].result.witness_id}' > "$item/policy.json"
dag-ctl reproduce --dir "$NECTERE_REPRODUCTION_DIR" --policy "$item/policy.json"
```

Compare the request ID and returned `reproduction_sha256`. Bind the latter to the [disposable Nectere task](https://github.com/WillBeebe/nectere/blob/d931f63adb6444f0e7e7cffc46ff4eb814e36e15/docs/COOPERATION_CLI.md#reproduce-a-build). After 24 hours start over with a fresh request and task.

Each operator decides whether to participate. The owner goes first. Set `role` to your own role, `owner` or `witness`, and `file` to `"$work/build/bin/$binary"`. For the control cases apply the changes below **before** signing. Only an approving operator runs the following.

```bash
speculum challenge respond "${args[@]}" --role "$role" --key "$KEY" \
  --artifact "$file" --reply "$item/$role.reply"
```

Exchange the approved replies and corresponding files as `$item/owner.reply`, `$item/owner.bin`, `$item/witness.reply` and `$item/witness.bin`. Keep both files distinct. Each owner checks both locally.

```bash
speculum challenge compare "${args[@]}" --owner-reply "$item/owner.reply" \
  --witness-reply "$item/witness.reply" --owner-file "$item/owner.bin" \
  --witness-file "$item/witness.bin"
jq -n --slurpfile a "$item/owner.reply" --slurpfile b "$item/witness.reply" \
  '{owner:$a[0],witness:$b[0]}' > "$item/evidence.json"
dag-ctl reproduce --dir "$NECTERE_REPRODUCTION_DIR" --policy "$item/policy.json" \
  --evidence "$item/evidence.json" --owner "$item/owner.bin" --witness "$item/witness.bin"
```

## Required outcomes

- **Three commands.** Both verifiers must return `reproduced` and both hashes must match the reviewed recipe. Report only the approved hash using `sha256:<digest>`. Verify the signed task, artifacts, review and acceptance at both ends.
- **Altered.** The witness uses a disposable copy of `nex` with its first byte set to zero. Confirm the copy differs before signing it as a control. Speculum must exit 2 with `signed_mismatch`. Run the Nectere check separately after this expected nonzero exit. Expect `attention`, the same verdict and no acceptance.
- **Offline.** Withhold the witness reply and file. Speculum must exit 3 with `unavailable`. For Nectere use only the owner envelope in the evidence and omit `--witness`. Require `attention`, `unavailable` and no acceptance. An invalid signature or a missing file for a signed reply is a verification failure.
- **Declined.** The witness explicitly declines, records the choice locally and sends no signed reply. Verify the same blocked outcome and check neither operator can act for the refusing party. Repeat with roles exchanged using a newly approved pair and fresh request. The verdict alone cannot distinguish silence from refusal.

Record each owner's decision, retained fingerprints, request IDs, artifact digests, task outcomes and rejection checks separately. Compare these records before agreeing to disclose any results. A mismatch in a normal build, an unapproved input, an expired request, or acceptance without both signatures stops the pilot.
