<div align="center">

# ⎈ capview

*repo: `k8s-capview` · binary: `capview`*

**A read-only terminal dashboard for live Kubernetes resource distribution.**

See where CPU and RAM are *reserved* vs *actually used* — per node, per pod,
and where you're over-provisioned — without ever touching the cluster.

![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)
![Read-only](https://img.shields.io/badge/cluster-read--only-success)

Built by **Nachiket@A** · [github.com/devaiops15](https://github.com/devaiops15)

</div>

---
## Run on machinee

cd /mnt/c/Users/Admin/Documents/home-labs/k8s-capview
go build ./...        # picks up the new test file
go test ./...         # should print: ok  .../internal/collector

go run ./cmd/capview

Cheat sheet — go build / run / test / vet / fmt / mod tidy.


## Why

`kubectl top` shows usage. `kubectl describe node` shows requests. Neither shows
them side by side, and neither tells you *which pods are hoarding reservations
they don't use*. `capview` does — in one live, auto-refreshing screen.

It issues only `get`/`list` calls. It cannot create, update, or delete
anything. Safe to run against production.

## Screenshots

```
⎈ capview · read-only live resource dashboard        ● live  cluster homelab · 18:47:32
 Nodes   Pods   Req-vs-Used Gap   Cluster Totals   About
──────────────────────────────────────────────────────────────────────────────────────────
  devaiops003   [worker]              Ready   29 pods
    CPU   3.08 / 4.00   ████████████████████░░░░░░░░  77%   used 374m
    RAM   6.6Gi / 7.7Gi ████████████████████████░░░░  85%   used 5.3Gi
```

*(Nodes tab. Red bar = a node tight on memory reservations.)*

## Features

- **Nodes** — per-node capacity vs reserved vs live usage, colour-coded bars.
- **Pods** — every active pod: reservation vs actual consumption.
- **Req-vs-Used Gap** — pods ranked by idle reservation: your right-sizing hit list.
- **Cluster Totals** — allocatable vs requested vs used, with schedulable headroom.
- **About** — in-app help: column meanings, prerequisites, auth setup.
- **Portable** — switch clusters with a flag, env var, or saved config. No recompile.
- **Self-healing** — auto-refreshes every 5s; a `● reconnecting` badge shows transient outages, then flips back to `● live`.

## Install

Requires **Go 1.23+** (the Ubuntu `golang-go` apt package is 1.18 — too old; use
the official tarball, see [docs/SETUP.md](docs/SETUP.md)).

```bash
git clone <repo-url> && cd k8s-capview
go build -o ~/capview ./cmd/capview
~/capview
```

Or run without installing:

```bash
go run ./cmd/capview
```

## Usage

```bash
capview                                            # default kubeconfig + current-context
capview --kubeconfig ~/.kube/prod.yaml --context prod-admin
capview --cluster prod-eu                          # a saved cluster (see below)
capview --help                                     # full flag reference
```

**Keys:** `tab` / `←→` switch · `1`–`5` jump · `r` refresh · `q` quit.

### Targeting other clusters (`~/.capview.yaml`)

```yaml
default: homelab
clusters:
  homelab: { kubeconfig: ~/.kube/config,       context: default }
  prod-eu: { kubeconfig: ~/.kube/prod-eu.yaml, context: prod-eu-admin }
```

Precedence (high → low): **flags → env (`KUBECONFIG`, `CAPVIEW_CONTEXT`) →
saved cluster → default kube resolution**.

## Requirements

| Need | Why |
|---|---|
| Go 1.23+ | to build |
| A reachable kubeconfig with read access | to connect |
| metrics-server in-cluster | for the "used" columns (k3s ships it; without it, specs still render) |

## Read-only & RBAC

The only API calls made: `nodes.list`, `pods.list`, `nodemetrics.list`,
`podmetrics.list`. For a dedicated least-privilege identity instead of admin
creds, apply the `get`/`list`/`watch`-only role in [docs/RBAC.md](docs/RBAC.md).
# APP SNAP

![app VIEW](/k8s-capview/docs/APP-VIEW.png)
![OVERVIEW](/k8s-capview/docs/OVERVIEW.png)


## Documentation

| Doc | For |
|---|---|
| [docs/SETUP.md](docs/SETUP.md) | New-machine setup: install Go, get a kubeconfig, build, run. |
| [docs/RBAC.md](docs/RBAC.md) | Least-privilege read-only ServiceAccount + kubeconfig. |
| [docs/DEVELOPING.md](docs/DEVELOPING.md) | **Don't know Go? Start here** — modify, test, and build the code. |

## Project layout

```
cmd/capview/      entrypoint, flags, --help text
internal/config/      cluster target resolution (flags / env / ~/.capview.yaml)
internal/collector/   read-only client-go + metrics-server reads → a Snapshot
internal/ui/          Bubble Tea TUI: views, About tab, formatting
docs/                 SETUP · RBAC · DEVELOPING
```

## Built with

[client-go](https://github.com/kubernetes/client-go) ·
[Bubble Tea](https://github.com/charmbracelet/bubbletea) ·
[Lip Gloss](https://github.com/charmbracelet/lipgloss)

## Author

**Nachiket@A** — [github.com/devaiops15](https://github.com/devaiops15)

## License

MIT © Nachiket@A — see [LICENSE](LICENSE).
