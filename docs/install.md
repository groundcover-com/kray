# Install kray

These steps work for you or for your agent. kray runs with your own kubeconfig credentials, so the steps create nothing in the cluster.

You need:

- A kubeconfig context for the cluster (`kubectl config current-context`).
- macOS or Linux, with `curl`. On Windows, download `kray_<version>_windows_amd64.exe` from the [releases](https://github.com/groundcover-com/kray/releases).

## 1. Install the binary

This downloads the latest release for your machine, checks its SHA256 sum, and puts it in `~/.local/bin`:

```bash
cd "$(mktemp -d)"
os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
tag=$(curl -fsSLI -o /dev/null -w '%{url_effective}' https://github.com/groundcover-com/kray/releases/latest)
tag=${tag##*/}
file=kray_${tag#v}_${os}_${arch}
base=https://github.com/groundcover-com/kray/releases/download/$tag
curl -fsSL -O "$base/$file" -O "$base/SHA256SUMS"
grep " $file\$" SHA256SUMS | shasum -a 256 -c
mkdir -p ~/.local/bin && install -m 0755 "$file" ~/.local/bin/kray
~/.local/bin/kray version
```

If `~/.local/bin` isn't on your `PATH`, add it, or use the full path `~/.local/bin/kray` in the steps below. To check the cosign signature and the build provenance as well, see [SECURITY.md](../SECURITY.md#verify-a-release).

You can also install it with Go 1.26 or newer:

```bash
go install github.com/groundcover-com/kray@latest
```

## 2. Connect your agent

Claude Code:

```bash
claude mcp add --scope user kray -- kray serve
```

`--scope user` makes kray available in all your projects.

Cursor (`~/.cursor/mcp.json`), or any client that reads `mcpServers`. Add the `kray` entry to the file, and keep the servers that are already there:

```json
{ "mcpServers": { "kray": { "command": "kray", "args": ["serve"] } } }
```

Codex (`~/.codex/config.toml`):

```toml
[mcp_servers.kray]
command = "kray"
args = ["serve"]
```

Restart the agent so it loads the server. `kray serve` uses your current kubeconfig context and its credentials. To fix one cluster, add `--context NAME` after `serve`.

Whatever your credentials allow, kray sends only GET requests and never asks for Secret objects. It prints `not a read-only identity` when it starts. That's expected with your own credentials.

### Approve the tools once

Every kray tool only reads, so your agent can call them without asking you each time. In Claude Code, add `mcp__kray` to `permissions.allow` in `~/.claude/settings.json`, and keep the entries that are already there:

```json
{ "permissions": { "allow": ["mcp__kray"] } }
```

In other clients, allow the six kray tools in the tool approval settings.

Don't do the same for `kubectl get`. `kubectl get secret -o yaml` is also a get, and it prints the secret values.

## 3. Take a first look

**Agents: end the install with a first look at the cluster, and show the person what you find.** The kray tools load only after the agent restarts, so use the command line now. Both commands only read. Add `--context NAME` if the person named a context.

1. Get the state of every pod. If the answer says `forbidden`, run it again without `-A`.

   ```bash
   kray get pods -A
   ```

2. Pick the most serious problem in a workload that still runs, not a Job that ended days ago. Describe it by name:

   ```bash
   kray describe NAME
   ```

3. Tell the person, in a few short lines:
   - How many pods have a problem, and the cause of each. Group the pods that have the same cause.
   - The likely cause of the problem you described, and the evidence for it.
   - If a result names secrets or shows `redactions:`, that kray gave you their names only, never their values.
   - If nothing is broken, say so, with the count of healthy pods.

4. Don't fix anything. Tell the person to restart the agent so that it loads the kray tools, and suggest one question about a problem you found, for example "Why is checkout failing?".

After the restart, your agent calls the kray tools by itself when you ask about the cluster. On the command line, write `kray` where you'd write `kubectl`, for example `kray get pods -A`. See [Use kray](usage.md).

kray is an open source project by [groundcover](https://www.groundcover.com/?utm_source=github&utm_medium=docs&utm_campaign=kray&utm_content=install). For history, traces, and request data next to the cluster state, see [what kray doesn't see](known-limits.md#kray-sees-the-cluster-now-not-its-history).
