---
title: "Published packages"
description: "How the portal finds the packages a repository publishes, per package manager, and how to configure private registries and their credentials."
group: The portal
order: 36
---

# Published packages

A repository's release is often a package, not a GitHub release: a Java library published to a Maven repository by a CI server, a
TypeScript one to npm. This page tells repository owners what the portal reads to find a package, and operators how to add their own
registries.

## What the portal does

The portal reads the repository's build files and asks the registries for the newest release, which then shows where a GitHub release
would: as the release, with its registry (`3.0.21`, from Maven), in the repository page's *Packages* panel, in the product's released
count and in the health's unreleased check ([Health](health.md)). The [Releases](releases.md) page lists it too.

The newest release is the newest stable one: no pre-release, nothing yanked.

## What is read, per package manager

| Build file | The package | Where it is looked up |
|---|---|---|
| `pom.xml` | `groupId:artifactId` | its `distributionManagement` repository (or its parent POM's), the configured Maven registries, Maven Central |
| `build.gradle(.kts)` with `maven-publish` (each subproject's, or every subproject's when the root applies it in `subprojects` or `allprojects`) | `group` (its own, its `gradle.properties`' or the root's) and the publication's `artifactId`, else `rootProject.name` for the root and the directory's name for a subproject | the repositories of its `publishing` block, the configured Maven registries, Maven Central |
| `package.json` | `name`, unless `"private": true` | its `publishConfig.registry`, the configured npm registries, registry.npmjs.org |
| `pyproject.toml`, `setup.cfg` | the project's name, unless a `Private ::` classifier or Poetry's `package-mode = false` | the configured indexes, pypi.org (the Simple API) |
| `Cargo.toml` | the package, unless `publish = false` | the registries `publish` names (the configured Cargo registries' sparse indexes, crates.io) |
| `go.mod` | the module path | the configured proxies and proxy.golang.org; else the repository's tags for the module's directory and major version |
| `Package.swift` (at the root or below it) | the package's name | the repository's tags |
| `*.podspec` (at the root or below it) | the pod's name | CocoaPods trunk |
| `*.csproj`, `*.fsproj`, `*.vbproj` that pack (`PackageId`, `IsPackable` or `GeneratePackageOnBuild`), `*.nuspec` | the `PackageId` (else the project's file name), the nuspec's `id` | the configured NuGet feeds, nuget.org |
| `*.gemspec` at the root | the gem's `name` | the configured gem servers (the compact index), rubygems.org |
| `composer.json`, unless `"type": "project"` | `name` | the configured Composer repositories (`p2` metadata), Packagist |
| `pubspec.yaml`, unless `publish_to: none` | `name` | the configured pub servers, pub.dev |
| `mix.exs` with a `package` section | the package's `name`, else the application's | the configured Hex servers, hex.pm |

- **Maven.** The package is looked up where the POM publishes it, its `distributionManagement` repository, inherited through its
  `parent` POMs when it has none of its own (each parent read from the repositories the POM lists, the configured ones, then Maven
  Central for a public repository, at most five levels; a released parent is read once and kept), then in the configured Maven
  registries, then Maven Central. The newest release is the one `maven-metadata.xml` names.
- **npm.** The newest release is the `latest` tag.
- **Cargo.** A crate whose `publish = ["acme"]` names a registry is looked up in the configured Cargo registry of that `id`.
- Build files that are code (Gradle builds, `Package.swift`, podspecs, gemspecs, `mix.exs`) are read as text and never run.

Build files are read up to 12 directories deep, the shallowest first: at most 100 build files of at most 256 KiB each and 100 packages
a repository. Symbolic links, hidden directories and the directories `node_modules`, `vendor`, `testdata`, `test`, `tests`, `example`,
`examples`, `fixtures`, `samples` and `docs` are skipped.

## Where a package is looked up

1. The registries the build file names, in its order.
2. The registries you configure for that package manager (`packages.registries[]`), in their order.
3. The package manager's public registry, for a public repository only.

The first registry that knows the package answers. A **private** repository's packages are never named to a public registry (Maven
Central, npm, PyPI, crates.io, the Go proxy, CocoaPods trunk, nuget.org, rubygems.org, Packagist, pub.dev, hex.pm): only to the
registries its build files name and those the portal is configured with; a private Go module's versions are its tags.

## How lookups behave

A registry a build file names is reached only over https and only at public addresses: a repository cannot make the portal call into
your network. Lookups run at most four at a time per registry host; a registry that answers 429 or 503 is paused (its `Retry-After`,
else one minute doubling to fifteen), and one that fails keeps the release last known and is asked again 30 minutes later. Packages
are looked up every six hours and on every push and tag ([how soon a change shows](repository-guide.md#how-soon-a-change-shows)).

## Your own registries

```yaml
packages:
  registries:
    - { id: example, ecosystem: maven, url: https://maven.example.org/repository/releases/ }
  public: true
```

| Key | Default | Meaning |
|---|---|---|
| `packages.registries[].id` | required | names the registry in the pages: `[a-z0-9-]`, at most 40 characters, used once |
| `packages.registries[].ecosystem` | required | `maven`, `npm`, `pypi`, `cargo`, `go`, `nuget`, `rubygems`, `packagist`, `pub` or `hex` |
| `packages.registries[].url` | required | the registry's root, https: `maven` a repository root, `npm` a registry, `pypi` a Simple API root, `cargo` a sparse index, `go` a module proxy, `nuget` the feed whose `index.json` is the service index, `rubygems` a gem server, `packagist` a Composer repository, `pub` a pub server, `hex` a Hex server (both with Hex's and pub.dev's `api/packages/<name>`) |
| `packages.registries[].network` | `public` | `public`: reached through the public-only guard; `private`: on your network (http allowed, without credentials) |
| `packages.registries[].auth` | none | `user` and `password_file` (Basic; the password may be an access token), or `token_file` (a bearer token), with `header` to send it in another header (`X-JFrog-Art-Api`, or `Authorization` for Cargo's raw token) |
| `packages.public` | `true` | ask the public registries too for public repositories; `false`: only the configured ones and those the build files name |

Swift packages and CocoaPods have no registry to configure: their versions are the repository's tags and CocoaPods trunk.

`scp config check` refuses a registry without an ecosystem the portal reads, with credentials over http, or with both kinds of
credentials.

## Private registries

Configure each registry the portal should sign in to. Its credentials are files, like every secret, and are sent only to URLs under
the registry's own `url` (scheme, host, port and path): never to a registry a build file names, never to another path on the same
host, and never across a redirect that leaves it. Use a read-only account or token.

```yaml
packages:
  registries:
    # Nexus or Reposilite: a user and its password or a user token
    - { id: nexus, ecosystem: maven, url: https://nexus.example.org/repository/maven-releases/,
        auth: { user: scp-reader, password_file: /run/secrets/nexus-password } }
    # Artifactory: an identity token as a bearer token, or an API key in its own header
    - { id: art-npm, ecosystem: npm, url: https://example.jfrog.io/artifactory/api/npm/npm/,
        auth: { token_file: /run/secrets/artifactory-token } }
    - { id: art-pypi, ecosystem: pypi, url: https://example.jfrog.io/artifactory/api/pypi/pypi/simple/,
        auth: { token_file: /run/secrets/artifactory-key, header: X-JFrog-Art-Api } }
    # GitHub Packages: a classic token with read:packages (Basic for Maven, bearer for npm)
    - { id: github-maven, ecosystem: maven, url: https://maven.pkg.github.com/example/,
        auth: { user: scp, password_file: /run/secrets/github-packages-token } }
    - { id: github-npm, ecosystem: npm, url: https://npm.pkg.github.com/,
        auth: { token_file: /run/secrets/github-packages-token } }
    # A Cargo registry's sparse index: the token as it is, in Authorization
    - { id: acme, ecosystem: cargo, url: https://cargo.example.org/index/,
        auth: { token_file: /run/secrets/cargo-token, header: Authorization } }
    # Verdaccio, devpi or Athens on your network, without credentials
    - { id: lan-npm, ecosystem: npm, url: http://verdaccio.internal:4873/, network: private }
    - { id: athens, ecosystem: go, url: https://athens.internal/, network: private }
    # NuGet (Nexus, Artifactory, GitHub Packages): the feed's root, where its index.json is
    - { id: nuget, ecosystem: nuget, url: https://nexus.example.org/repository/nuget-hosted/,
        auth: { user: scp-reader, password_file: /run/secrets/nexus-password } }
    # A gem server (Artifactory, Nexus, Gemstash) with a user and its password
    - { id: gems, ecosystem: rubygems, url: https://gems.example.org/, auth: { user: scp-reader, password_file: /run/secrets/gems-password } }
    # Private Packagist: Basic with the user "token" and the token as its password
    - { id: php, ecosystem: packagist, url: https://repo.packagist.com/example/, auth: { user: token, password_file: /run/secrets/packagist-token } }
```

GitHub Packages does not take the portal's GitHub App: its registries need a token with `read:packages`.

The [security model](security-model.md) has the guarantees these rules give.
