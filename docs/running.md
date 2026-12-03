---
title: "Run the portal"
description: "The scp binary, the web UI bundle and the image: commands and flags, the two listeners, a proxy in front, Docker, Kubernetes, start and stop."
group: Set up
order: 14
---

# Run the portal

Source Code Portal (SCP) is one static binary, `scp`, and a web UI bundle it runs with Node.js. It reads the repositories of one or
more GitHub organisations and user accounts, keeps a local SQLite store and serves the portal. This page is for the operator who
starts it: as a binary, as a container or in Kubernetes, with a proxy in front. One instance serves up to 1,000 repositories; several
instances can serve one portal together through Hazelcast ([Several instances](#several-instances)).

For yourself alone on your own computer, [`scp personal`](personal-edition.md) (experimental) signs you in to GitHub and needs no
configuration. The whole way from nothing to a public portal on one host is in [Production setup](production.md).

## The two listeners

- Public listener `:9090`: the web UI, the JSON API `/api/v1`, badges, `/llms.txt` and the GitHub webhook. Put it behind your proxy.
- Admin listener `:9091`: `/livez`, `/readyz`, `/metrics`, `/api/v1/status` and optional profiling
  ([Monitor and troubleshoot](monitoring.md)). Keep it inside your own network: it asks for no sign-in.

The addresses are `server.public_addr` and `server.admin_addr`, each a `host:port`, and they must differ.

## Commands and flags

| Command | What it does |
|---|---|
| `scp serve` | Runs the portal until SIGINT or SIGTERM |
| `scp enterprise` | Runs a portal read with its people's own tokens ([Enterprise](enterprise.md)) |
| `scp personal` | Runs a portal of your own on your computer ([The personal edition](personal-edition.md)) |
| `scp config check` | Validates the configuration as `serve` does and prints the effective settings ([Configuration reference](configuration.md#check-the-file)) |
| `scp config groups` | Shows which group each repository lands in, without calling GitHub ([Products and groups](groups.md#try-the-groups-before-you-deploy)) |
| `scp version` | Prints the version, the build, the Go version and the platform; `--json` prints them as JSON |

Every command takes `--config <file>` (or `-c`) and `--log-level debug|info|warn|error`. `serve` and `enterprise` also take
`--public-addr` and `--admin-addr`. A flag wins over the environment and the file
([Configuration reference](configuration.md#how-it-is-loaded)).

A command exits 0 on success, 1 on a runtime failure (a file it cannot read, an address it cannot bind, a shutdown that did not end
cleanly) and 2 on refused input (a bad command line or an invalid configuration). An error is printed once on standard error as
`scp: <error>`.

## The binary

Download the archive for your platform and the web UI bundle (`scp-web_<version>.tar.gz`, the same for every platform) from the
GitHub release, check them ([Upgrade, roll back and back up](upgrading.md#verify-what-you-download)) and run them with Node.js 26 on
the `PATH` (or `web.node`):

```bash
VERSION=2.3.1
tar xzf scp_${VERSION}_linux_amd64.tar.gz && tar xzf scp-web_${VERSION}.tar.gz   # the bundle unpacks into bundle/
./scp config check -c scp.yaml && SCP_WEB_DIR=bundle ./scp serve -c scp.yaml
```

The `scp_<version>_<os>_<arch>` archives are the full build, for Linux (amd64 and arm64) and macOS (arm64). For a shared portal you
can take `scp-server_<version>_linux_<arch>.tar.gz` instead (Linux, amd64 and arm64): the same program built with `-tags server`,
which leaves out `scp personal` (its setup page, its sign-in to GitHub, its vault and the keychain libraries are not in the binary;
`scp personal` there only says so). The container image is this build.

## The web UI bundle

The binary holds no pages: they are the bundle, the directory with `server.js` that `web.dir` names. `scp serve` starts the bundle's
server (`node server.js`, with the executable `web.node` names) on a free loopback port, gives it only the settings it needs and none
of the portal's configuration or secrets, restarts it when it exits (after 1 second, doubling up to 30) or at once when the bundle is
replaced (so a new bundle can be unpacked in place), and stops it at shutdown; its output appears in the log with `component=web`.
Every page goes through `scp`, so the public listener stays the one address to expose.

Node.js 26 is the version the image carries; 24 also runs the bundle. Without `web.dir` the pages answer 503; the API, the badges
and Markdown still work.

## The container image

The image `ghcr.io/cantara/source-code-portal` (linux/amd64 and linux/arm64) holds `scp`, Node.js and the bundle (`SCP_WEB_DIR` and
`SCP_WEB_NODE` are set). It runs as UID 65532 on a read-only root file system; `/data` is the one writable path. Each release is
tagged with its version, and `latest` follows the full releases.

```bash
docker run -d --name scp --read-only --cap-drop=ALL \
  -p 9090:9090 -p 127.0.0.1:9091:9091 \
  -v scp-data:/data -v "$PWD/scp.yaml:/etc/scp/scp.yaml:ro" -v "$PWD/secrets:/run/secrets:ro" \
  ghcr.io/cantara/source-code-portal:2.3.1 serve --config /etc/scp/scp.yaml
```

The image's default command is `serve`. Images are signed: verifying one is in
[Upgrade, roll back and back up](upgrading.md#verify-what-you-download). A whole host with Docker Compose and Caddy is in
[Production setup](production.md).

## Kubernetes

One replica with a persistent volume (the store is one SQLite file; use block or local storage, not NFS):

```yaml
apiVersion: apps/v1
kind: Deployment
metadata: { name: scp }
spec:
  replicas: 1
  strategy: { type: Recreate }
  selector: { matchLabels: { app: scp } }
  template:
    metadata: { labels: { app: scp } }
    spec:
      securityContext: { runAsNonRoot: true, fsGroup: 65532, seccompProfile: { type: RuntimeDefault } }
      containers:
        - name: scp
          image: ghcr.io/cantara/source-code-portal:2.3.1
          args: [serve, --config, /etc/scp/scp.yaml]
          ports: [{ name: public, containerPort: 9090 }, { name: admin, containerPort: 9091 }]
          securityContext: { readOnlyRootFilesystem: true, allowPrivilegeEscalation: false, capabilities: { drop: [ALL] } }
          startupProbe: { httpGet: { path: /readyz, port: admin }, periodSeconds: 10, failureThreshold: 90 }
          readinessProbe: { httpGet: { path: /readyz, port: admin }, periodSeconds: 10 }
          livenessProbe: { httpGet: { path: /livez, port: admin }, periodSeconds: 20, failureThreshold: 3 }
          resources: { requests: { cpu: 100m, memory: 256Mi }, limits: { memory: 768Mi } }
          volumeMounts:
            - { name: data, mountPath: /data }
            - { name: config, mountPath: /etc/scp, readOnly: true }
            - { name: secrets, mountPath: /run/secrets, readOnly: true }
      volumes:
        - { name: data, persistentVolumeClaim: { claimName: scp-data } }
        - { name: config, configMap: { name: scp-config } }
        - { name: secrets, secret: { secretName: scp-secrets } }
```

Expose only the `public` port through your ingress.

## Behind a proxy

Tell the portal which proxies stand in front of it and which address people use:

- `server.trusted_proxies` lists the CIDRs of your proxies. From an address in them the portal takes the client's address from
  `X-Forwarded-For`, and believes `X-Forwarded-Proto: https`; from any other address those headers are ignored. Unless
  `access.proxy_identity` is `false`, the same proxies are also believed when they name a user and groups
  ([Sign-in and administrators](sign-in.md)).
- `server.public_url` is the absolute base URL of the public listener, such as `https://scp.example.org`, without a query. The portal
  writes absolute links with it (`/llms.txt`, Markdown, the sitemap: [For search engines](search-engines.md)); an `https` address also
  turns on HSTS; sign-in through OIDC needs it, because the redirect URI is under it. Set it whenever a proxy ends TLS: the portal
  compares a browser's origin with it before it takes a change or a tool call. Empty gives root-relative links.

The proxy or ingress must pass `X-Forwarded-For` from an address in `server.trusted_proxies`, keep request bodies up to 25 MiB for
`/webhooks/github`, and pass `/api/v1/events` unbuffered with a read timeout above 30 seconds (the stream sends a `ping` event every
25 seconds; nginx honours the `X-Accel-Buffering: no` it sends).

## Outbound connections

Besides GitHub, the portal fetches the external images documents show (`https` on port 443, public addresses only, at most 5 MiB,
cached in memory for an hour). Where it may not reach the internet those images show their alt text.

What you switch on adds its own destination: the package registries ([Published packages](packages.md)), the language model provider
([The assistant](assistant.md)), the OpenID Connect provider ([Sign-in and administrators](sign-in.md)) and Plausible
([Usage analytics](analytics.md)).

## Start

A start loads the store and serves it at once, then lists every account and starts the web UI server. On the first start (empty
store) the pages say the portal is loading and fill in as data arrives; `/readyz` turns 200 once every source has a complete listing
and the web UI server answers ([Monitor and troubleshoot](monitoring.md#liveness-and-readiness)). A cold start of 1,000 repositories
needs about 5,500 GitHub requests; with a token it can wait for the hourly rate-limit reset to finish. How the rate limit is shared
out between a first read, the scheduled refreshes and the pushes is in [Connect GitHub](github.md#at-a-rate-limit).

An invalid configuration stops the start with exit code 2 and every problem listed; an address that cannot be bound, or a store that
belongs to another mode ([Upgrade, roll back and back up](upgrading.md#the-store)), stops it with exit code 1.

## Stop

SIGTERM or SIGINT: `/readyz` answers 503, in-flight requests and jobs get `server.shutdown_grace`, the web UI server is stopped, the
store is closed and the process exits 0. A job that was cut short runs again after the restart. A second signal ends the process at
once.

The default grace of 20 seconds fits inside the 30 seconds Kubernetes gives a pod.

## Several instances

Two or more instances serve one portal when they share a Hazelcast cluster (Hazelcast 5, the open-source edition is enough). One
instance leads: it alone calls GitHub, and every instance applies what it records, so all of them serve the same data with the same
ETags and the load balancer may send any request, webhooks included, to any of them. A webhook delivery is de-duplicated across the
instances. When the leader stops, another takes over within a few seconds (within about a minute when it crashed: Hazelcast's
`hazelcast.client.max.no.heartbeat.seconds`).

```yaml
cluster:
  addresses: ["hazelcast-0.hazelcast:5701", "hazelcast-1.hazelcast:5701"]
  name: dev          # the server's cluster-name
```

- Give every instance the same configuration and secrets; only `store.path` is each instance's own. A new instance fills its cache from
  the cluster, so in Kubernetes the cache may be an `emptyDir`: drop the claim and `Recreate` from the Deployment above, set `replicas`
  and use the default rolling update. The layouts and announcements administrators save are kept in the store of the instance that
  took the request and the cluster does not carry them, so keep the store of the instances that serve administrators on a volume.
- Hazelcast holds the portal's data (private repositories included when they are admitted) and has no authentication in the
  open-source edition: run it on a private network that only the instances reach.
- When Hazelcast is unreachable every instance keeps serving its last good data and stays ready, but nothing is refreshed until the
  connection is back; `/api/v1/status` warns.
- Each instance reads the images it serves itself, and its event stream announces its own snapshots; equal data has the same version on
  every instance.
