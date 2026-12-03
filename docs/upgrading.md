---
title: "Upgrade, roll back and back up"
description: "Releases and their signed artifacts, how to upgrade and go back, what the store holds, what to back up and what survives a crash."
group: Set up
order: 15
---

# Upgrade, roll back and back up

This page is for the operator who keeps a portal running over time. It covers the releases and how to verify them, the upgrade and
the way back, the store (the one SQLite file the portal keeps), what to back up, and what a crash can and cannot lose.

## Releases and versions

Versions follow semantic versioning: a fix bumps the patch number, new features the minor. Each release is a tag `v<version>` with a
GitHub release, and [`CHANGELOG.md`](https://github.com/Cantara/source-code-portal/blob/main/CHANGELOG.md) says for each one what
changed and whether a configuration key, the store's schema or a GitHub permission changes with it. Read its section before you
upgrade.

A release holds:

| Artifact | What it is |
|---|---|
| `scp_<version>_<os>_<arch>.tar.gz` | The full build: Linux (amd64, arm64) and macOS (arm64) |
| `scp-server_<version>_linux_<arch>.tar.gz` | The server build, without `scp personal` (amd64, arm64) |
| `scp-web_<version>.tar.gz` | The web UI bundle, the same for every platform |
| `scp_<version>_checksums.txt` | The SHA-256 checksums of the archives and the bundle, with its signature `scp_<version>_checksums.txt.sigstore.json` |
| `ghcr.io/cantara/source-code-portal:<version>` | The container image (linux/amd64 and linux/arm64); `latest` follows the full releases |

`scp version` prints the version and the build of a binary, the pages' header shows the running release, and the metric
`scp_build_info` carries it ([Monitor and troubleshoot](monitoring.md#metrics)).

## Verify what you download

Images and checksum files are signed keyless by the release workflow. Check the archives against the checksum file with `sha256sum`,
and the checksum file against its signature with cosign:

```bash
VERSION=2.3.1
sha256sum -c scp_${VERSION}_checksums.txt --ignore-missing
cosign verify-blob scp_${VERSION}_checksums.txt --bundle scp_${VERSION}_checksums.txt.sigstore.json \
  --certificate-identity https://github.com/Cantara/source-code-portal/.github/workflows/release.yml@refs/tags/v${VERSION} \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Verify an image with cosign:

```bash
cosign verify ghcr.io/cantara/source-code-portal:${VERSION} \
  --certificate-identity https://github.com/Cantara/source-code-portal/.github/workflows/release.yml@refs/tags/v${VERSION} \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## Upgrade

Replace the binary and the bundle together (or the image tag) and restart. The new version starts from the store and serves what it
held at once. A page left open in a browser says *A new version is available.* and offers *Reload*.

Most of the store holds only what GitHub can give again: if it is lost, deleted or unreadable, the portal rebuilds it like a first
start. Back up the configuration, the secrets and what administrators changed in the store ([Back up](#back-up)), or download
`scp.yaml` with their changes written in ([The admin page](admin.md#download-scpyaml)). A release that replaces the store's schema
says so in the changelog; the store of an earlier generation is moved aside and read again from GitHub.

When a release changes how the build files, the documents or the descriptors are read, the portal reads those again from GitHub at
the start, behind new work and pushes, so the pages show the new reading without waiting for each repository's next refresh.

## The store

The SQLite file at `store.path` (with its `-wal` and `-shm` files beside it while the portal runs) holds:

- what GitHub can give again, and the portal rebuilds on its own: the catalogue, documents, commits, manifests, packages, releases,
  pull requests, issues and their timers;
- what the portal was told and has not acted on yet: parked webhook events (the poll behind each subject repairs a lost one);
- what people save in the portal and GitHub cannot give back: the changes administrators make to who sees what, the layouts and the
  announcements (until `scp.yaml` has them: [The admin page](admin.md#download-scpyaml)), in the personal edition the sealed GitHub
  credential, and in the enterprise mode the sealed tokens people linked.

Memory only loads the store: every start is a warm start from it. Keep the file on block or local storage, not NFS.

A store belongs to one way of running, for good: `scp serve`, `scp personal` or `scp enterprise`. The portal writes that into the
store the first time it opens it, and refuses to start on a store that belongs to another, which it leaves where it is. Give each
its own `store.path`.

## Back up

Back up the third group of [The store](#the-store): stop the portal and copy the three files, or copy a consistent file while it
runs (`sqlite3 <store.path> ".backup <copy>"`, or `VACUUM INTO '<copy>'`); a plain copy of a running portal's file may miss what is
still in the `-wal` file. Everything else comes back from GitHub.

Back up the configuration file and the secret files with it. A copy of the store holds the sealed credentials where the portal keeps
any: keep it as private as the store itself.

## Roll back

Before a version migrates a store that holds data, it copies it to `<store.path>.pre-NNNN` (mode 0600, once; `NNNN` is the number
of the migration, and the log says `store: copied before the migration`). To go back, stop, put the copy at `store.path` and start
the older version. What administrators saved after the upgrade is not in the copy.

An older version that meets a store with a newer schema does not use it: it moves the store aside
([below](#when-the-portal-moves-a-store-aside)) and reads the catalogue again from GitHub. That works without the copy, and loses
what administrators saved in the portal, so put the copy back first.

A release that did not change the schema needs none of this: start the older version on the same store.

## When the portal moves a store aside

The portal moves a store aside by itself when it cannot use it: a file that is damaged (`quick_check` fails), one whose schema is
newer than the running version or cannot be migrated, or one made by an earlier generation of the schema (it carries no `SCP1` mark
in its header). It is renamed `<store.path>.quarantine-<time>` (the newest two are kept) and a new store is started; the log says
`store unusable; moved aside, starting empty`.

A store made by a release before 2.2.10 is of an earlier generation and is not migrated: the first start moves it aside and reads the
catalogue again from GitHub, which takes a minute or two for a few hundred repositories. To go back to such a release, stop the portal
and rename the moved-aside file back to `store.path`.

Delete the moved-aside files and the copies when the new version has proved itself; they are not read again.

## Reset a store

Reset a store that misbehaves: stop the portal, move `scp.db` (and `-wal`, `-shm`) aside, start it. The first start is a cold start
([Run the portal](running.md#start)). What administrators saved in the moved file (who sees what, the layouts, the announcements) is
not in the new one; move the file back (with the portal stopped) to get it again.

## What survives a crash

A process that dies or is killed comes back with everything it had acknowledged:

- What the portal acknowledged to someone is synced to disk before it answers: a webhook event it took, a change an administrator
  saved, a sealed credential or token.
- What the jobs read from GitHub is written as it arrives. A killed process loses none of it; a power cut can lose the last seconds,
  which the next read of GitHub fills in again.
- A job that was running is run again after the restart.
- A sign-in survives a restart: a session is a sealed cookie in the browser, valid for as long as `auth.session_key_file` stays the
  same ([Sign-in and administrators](sign-in.md)).

## Settings that once lived in files

`layout.dir` is only for an upgrade: a directory with the `dashboard.json`, `present.json` and `announcements.json` an administrator
saved before they lived in the store. Each one the store does not hold yet is imported once at the start (the log says which); after
that the store is the truth and the files are not read. Remove the key afterwards. A directory that is no longer there is not an
error.

## Replacing the Java portal

On the same host name, the Java portal's addresses keep working: `/dashboard`, `/group/{id}`, `/contents/...` and `/commits/...`
redirect (308) to the new pages, and the badges in other repositories' READMEs redirect to their new addresses
([Badges](badges.md#badge-addresses-of-the-java-portal)). A group
is found by its old id with case and dashes ignored, a repository by its name. Jenkins and Snyk badges and the wiki answer 410 Gone.
The old webhook `POST /github/webhook` answers 410: point the GitHub webhook at `/webhooks/github` with a new secret (SHA-256
signatures). Moving the Java portal's `config.json` to `scp.yaml` is in
[Products and groups](groups.md#move-from-the-java-portals-configjson).
