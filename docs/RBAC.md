# Least-privilege read-only RBAC for capview

Your admin kubeconfig already works. This is optional hardening: a dedicated
identity that can *only* read the resources capview needs — no write verbs
anywhere. Apply it, then generate a kubeconfig bound to the ServiceAccount.

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: capview-ro
  namespace: kube-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: capview-ro
rules:
  # Specs: capacity, requests, limits, scheduling.
  - apiGroups: [""]
    resources: ["nodes", "pods"]
    verbs: ["get", "list", "watch"]
  # Live usage (kubectl top equivalent).
  - apiGroups: ["metrics.k8s.io"]
    resources: ["nodes", "pods"]
    verbs: ["get", "list"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: capview-ro
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: capview-ro
subjects:
  - kind: ServiceAccount
    name: capview-ro
    namespace: kube-system
```

No `create`, `update`, `patch`, `delete`, or `*` verb appears anywhere — the
binding is incapable of mutating the cluster.

## Generate a kubeconfig for it

```bash
# Short-lived token (k8s 1.24+). Adjust --duration as you like.
TOKEN=$(kubectl -n kube-system create token capview-ro --duration=24h)
SERVER=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')
kubectl config view --raw --minify -o jsonpath='{.clusters[0].cluster.certificate-authority-data}' \
  | base64 -d > /tmp/ca.crt

kubectl config set-cluster homelab --server="$SERVER" \
  --certificate-authority=/tmp/ca.crt --embed-certs=true \
  --kubeconfig=capview.kubeconfig
kubectl config set-credentials capview-ro --token="$TOKEN" \
  --kubeconfig=capview.kubeconfig
kubectl config set-context homelab --cluster=homelab --user=capview-ro \
  --kubeconfig=capview.kubeconfig
kubectl config use-context homelab --kubeconfig=capview.kubeconfig
```

Then run with `capview --kubeconfig ./capview.kubeconfig`.
