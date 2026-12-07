# Security model

**No tool can write to the cluster, read a Secret, or change which cluster it talks to.** Tests enforce each rule below; see [Testing](testing.md) and [docs/architecture.md](architecture.md).

1. **Read only by construction.** Every request goes through one transport. It allows only GET, with no body and no protocol upgrade, to the configured API server, on paths without `proxy`, `exec`, `attach`, `portforward`, or `secrets`. There's no code path for a write.
2. **No shelling out.** kray uses the Kubernetes client library. It never builds a `kubectl` or `helm` command line.
3. **Six tools.** There's no passthrough, no exec, and no port forward.
4. **Stdio only.** There's no HTTP or SSE transport and no listening port.
5. **Never reads Secret objects.** References to them appear by name only.
6. **Never uses `nodes/proxy`.** A GET on `nodes/proxy` can run commands in pods.
7. **No telemetry, no LLM calls, and no network calls except to the cluster.**

## Cluster identity

**kray uses the identity of your kubeconfig context.** Whatever that identity can do, kray sends only GET requests and never reads Secret objects. `kray serve` prints `not a read-only identity` when it starts, and a CLI command prints it when the output goes to a terminal.

To make the API server enforce read access as well, run kray with a kubeconfig whose identity can only get and list. Pick it with `--kubeconfig` and `--context`. This ClusterRole covers the default kinds:

<details>
<summary>The ClusterRole</summary>

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: kray-reader
rules:
- apiGroups: [""]
  resources: [configmaps, events, limitranges, namespaces, nodes, persistentvolumeclaims,
              persistentvolumes, pods, resourcequotas, services]
  verbs: [get, list]
- apiGroups: [apps]
  resources: [daemonsets, deployments, replicasets, statefulsets]
  verbs: [get, list]
- apiGroups: [autoscaling]
  resources: [horizontalpodautoscalers]
  verbs: [get, list]
- apiGroups: [batch]
  resources: [cronjobs, jobs]
  verbs: [get, list]
- apiGroups: [discovery.k8s.io]
  resources: [endpointslices]
  verbs: [get, list]
- apiGroups: [networking.k8s.io]
  resources: [ingressclasses, ingresses, networkpolicies]
  verbs: [get, list]
- apiGroups: [policy]
  resources: [poddisruptionbudgets]
  verbs: [get, list]
- apiGroups: [storage.k8s.io]
  resources: [storageclasses]
  verbs: [get, list]
- apiGroups: [""]
  resources: [pods/log]
  verbs: [get]
- apiGroups: [metrics.k8s.io]
  resources: [nodes, pods]
  verbs: [get, list]
```

Bind it to a ServiceAccount or a user. It grants no Secrets, no watch, and no wildcards. If you add custom resources in the config file, add them to the role with the same verbs.

</details>

## Audit log

**kray writes one JSON line per call to `~/.local/state/kray/audit.jsonl`.** The path follows `$XDG_STATE_HOME`; on Windows it's `%LocalAppData%\kray`. The file mode is 0600.

Each line records the tool, the redacted arguments, the context, namespace, and identity, the result size, the redaction count, blocked requests, the duration, and any error. It never holds result content. If kray can't write the line, the call fails, and `serve` won't start without an audit log.

```json
{"time":"2026-11-13T09:12:44.183Z","surface":"mcp","tool":"logs","args":{"namespace":"shop","pod":"api-7f9c8-x2k","previous":true},"context":"prod-eu","namespace":"shop","identity":"system:serviceaccount:kray:kray-reader","result_bytes":9214,"truncated":true,"redactions":3,"blocked_requests":0,"duration_ms":182,"error":"","session":"b41c09d2e5a7f318","version":"0.1.0"}
```
