# Setting up capview on a new machine

End-to-end: install the toolchain, get a kubeconfig, build, and run. Nothing
here mutates the cluster — the only network call to the apiserver happens when
you finally launch the TUI.

---

## 1. Install Go 1.23+ (do NOT use `apt install golang-go`)

The Ubuntu apt package is Go 1.18, which is too old for this project. Install
the official tarball.

```bash
cd /tmp
curl -fsSLO https://go.dev/dl/go1.23.4.linux-amd64.tar.gz
echo "6924efde5de86fe277676e929dc9917d466efa02fb934197bc2eba35d5680971  go1.23.4.linux-amd64.tar.gz" | sha256sum -c -
# must print: go1.23.4.linux-amd64.tar.gz: OK

sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.23.4.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
export PATH=$PATH:/usr/local/go/bin
go version          # expect: go version go1.23.4 linux/amd64
```

> ARM machine? `uname -m` reports `aarch64`. Use the `go1.23.4.linux-arm64.tar.gz`
> tarball and its matching checksum from <https://go.dev/dl/>.

macOS: `brew install go` (if it gives ≥1.23) or the official pkg installer.
Windows native: the MSI from <https://go.dev/dl/> — but in WSL, use the Linux
tarball above.

---

## 2. Get a kubeconfig that reaches the cluster

### k3s (this homelab)

The server's admin kubeconfig lives at `/etc/rancher/k3s/k3s.yaml` and points at
`127.0.0.1`. Copy it and fix the address:

```bash
mkdir -p ~/.kube
scp user@SERVER_IP:/etc/rancher/k3s/k3s.yaml ~/.kube/config
# edit ~/.kube/config: change   server: https://127.0.0.1:6443
#                       to       server: https://SERVER_IP:6443
```

For this lab the API endpoint is `https://192.168.0.162:6443`.

### Verify before running the app

```bash
kubectl get nodes            # should list the cluster nodes
kubectl top nodes            # confirms metrics-server is up (used columns)
```

If `kubectl top` fails, capview still runs — it just blanks the "used"
columns and shows an amber footer warning.

---

## 3. (Optional) Least-privilege identity

Instead of an admin kubeconfig, create a read-only ServiceAccount and a
token-bound kubeconfig. Full steps in [RBAC.md](RBAC.md). Recommended if this
machine is shared or you want to guarantee the tool can't mutate anything even
in principle.

---

## 4. Build and run

```bash
cd /path/to/k8s-capview
go mod tidy                  # fetch deps (Go proxy, not the cluster)
go build ./...              # compile + type-check (no cluster contact)

# Run against the default kubeconfig:
go run ./cmd/capview

# Or install a binary on PATH:
go build -o ~/capview ./cmd/capview
~/capview
```

---

## 5. Targeting other clusters

```bash
# one-off
capview --kubeconfig ~/.kube/prod.yaml --context prod-admin

# saved clusters in ~/.capview.yaml
cat > ~/.capview.yaml <<'YAML'
default: homelab
clusters:
  homelab: { kubeconfig: ~/.kube/config,       context: default }
  prod-eu: { kubeconfig: ~/.kube/prod-eu.yaml,  context: prod-eu-admin }
YAML
capview --cluster prod-eu
```

`capview --help` prints the full flag reference and precedence rules.

---

## Troubleshooting

| Symptom | Fix |
|---|---|
| `go: command not found` | PATH not set — re-run the `export PATH` line, or open a new shell. |
| `golang-go` installed but build fails on `go 1.23` | apt's Go is 1.18. Remove it and install the tarball (step 1). |
| App opens but header says `reconnecting` | apiserver unreachable — check the `server:` IP in kubeconfig and network/firewall. It auto-recovers once reachable. |
| "used" columns blank, amber footer | metrics-server not reachable. `kubectl top nodes` to confirm; specs still render. |
| `connection refused` on launch | wrong server address in kubeconfig, or cluster down. |
