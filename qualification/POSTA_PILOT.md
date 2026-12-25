# Posta pilot

This pilot checks that two owners can invite each other to work while the other is offline, and that either can refuse.

## Status

| Evidence | State |
| --- | --- |
| Local rehearsal: one person, throwaway keys, one machine | Passing |
| Two independent owners on separate machines | **Not done** |
| Posta and Nectere releases with managed keys | **Not published** |

Posta is a Core companion in the catalog because its integration exists and is tested. That is not a claim that this pilot has passed. Do not describe the local rehearsal as independent qualification: one person held both keys and could see both sides.

## Local rehearsal

From a Nectere checkout with a matching Posta version:

```sh
go test -race -count=1 -run '^TestPilot' ./internal/posta
```

It uses temporary directories, invented messages and no network. It covers every drill below except the ones that need two people or two machines.

## Two-owner pilot

Each owner controls their own machine, keys, contact list, SSH access and decisions. Either can stop at any time. Follow the [general pilot rules](PILOT.md) on consent and disposable work, and set up each side with the [operator runbook](https://github.com/WillBeebe/nectere/blob/main/docs/POSTA.md).

Before you start:

- Use published, pinned releases. Record both versions.
- Exchange public identity files, then check fingerprints on a separate channel. Each owner keeps their own copy of the result.
- Agree in writing on what may be sent. Use invented work only.
- Never share private keys, SSH keys, spools or databases.
- Two steps have no command yet: creating a key change statement and leaving review-only mode after a restore. Settle how you will do the first before you start, or record that drill as not run.

### Drills

| Drill | Do this | It passes when |
| --- | --- | --- |
| Offline period | B stops their daemon. A invites and syncs. A goes offline. B returns, and A syncs again later. | B has one copy. A's item is `deposited`, with a receipt signed by B. |
| Refusal, both ways | Each owner declines one invitation with a reply. | The other owner sees the refusal. No call, job, pairing or reservation exists on either side. |
| Changed key | A changes keys. B checks the new fingerprint with A and confirms it. | New mail works. Mail signed with the old key after it retires is refused. |
| Revoked key | B revokes A while mail from A is waiting. | The waiting mail is cancelled, queued replies stop, and new mail from A is refused. |
| Provider restart | B restarts their machine while approved work is running. | The original job record says what happened. The job does not run twice. |
| Failed verification | B checks a build that was changed on purpose. | The check fails on both sides, and no success is reported. |
| Turn parts off | Each owner turns off sending, then the regular scan, then all of Posta. | Nothing is lost, and the other owner's other work is not affected. |
| Privacy | Put one invented marker word in every message. Each owner searches their own spool, logs, metrics and exports for it. | The marker is not found. |

Also record what happens with an unreachable host, a wrong host key, a locked key and an expired invitation.

### Record the result

Each owner writes their own record and signs it separately. Include versions, dates, the drills that ran, the outcome of each, and envelope digests and receipts with names removed. Include failures and drills that did not run. Leave out message text, host names, paths and keys.

The pilot is complete only when both owners publish matching records. Until then, keep the status table above as it is.
