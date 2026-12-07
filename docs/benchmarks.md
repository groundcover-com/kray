# Benchmarks

## Run it

You need Docker, `kubectl`, Go, and the `claude` CLI with an account. kind comes from `go run` when it isn't on your PATH.

1. Create the cluster `kray-bench` with metrics-server, and apply the faults of one set:

   ```bash
   make bench-up
   ```

2. Run the agents. The defaults are the blind set `heldout2`, the arms `kubectl`, `cli`, and `mcp`, 3 runs, and the model `sonnet`. That's 90 agent tasks for about $2.50 in total. To measure the build in the results below, check out the tag `v0.1.0` first.

   ```bash
   make bench-agents
   ```

3. Read `RESULTS.md` in `bench/agents/results/local-heldout2`. `results.json` has every run, and the `.jsonl` files hold the transcripts.

4. Delete the cluster:

   ```bash
   make bench-down
   ```

To run another set, give the same `BENCH_SET` to `bench-up` and `bench-agents`. For example, `BENCH_SET=heldout2-session` runs the ten questions as one conversation (about one dollar per run), and `BENCH_SET=hard/secrets` plants secrets of several kinds. `BENCH_RUNS`, `BENCH_MODEL`, `BENCH_ARMS`, and `BENCH_OUT` change the other defaults.

The output size test needs no model and costs nothing. It runs fixed commands with `kubectl` and with kray on the two hard sets, and compares bytes, commands, and canaries. Apply both sets, then run it:

```bash
make bench-up BENCH_SET=hard/tokens
```

```bash
make bench-up BENCH_SET=hard/secrets
```

```bash
make bench-hard
```

The result goes to `bench/HARD_RESULTS.md`. [`bench/agents/README.md`](../bench/agents/README.md) has every flag of the benchmark tool.

## Agent benchmark

**On ten faults that nobody who changed kray saw, an agent with the kray CLI reads 60% fewer tool tokens than an agent with `kubectl`, is equally correct, and never sees a planted secret.** On the eight faults we used to tune kray, the saving is 67%. In a conversation of ten questions, the CLI agent reads 36% fewer tool tokens, makes 40% fewer calls, and costs 31% less. The `kubectl` agent saw a planted token, password, or key in 37 of its 108 single runs.

An engineer who didn't work on kray wrote both fixture sets without a view of its code. We used the first set (8 faults) to tune kray. The second set (10 faults) stayed unseen by everyone who changed kray, and its numbers are the headline. The numbers are what kray controls: the output the agent reads, how often it has to ask, and what it must never see. Every arm ran on kray 0.1.0 (the tag `v0.1.0`) on the same night, on fresh fixtures, with a lean agent (a shell tool only, or only the MCP tools), on kind. The models were Claude Sonnet 5.5 and Claude Haiku 5.5. The result files are in [bench/agents/results/v0.1.0](../bench/agents/results/v0.1.0).

**The 10 unseen faults, `sonnet`, three runs each (30 runs per arm):**

| Arm | Correct | Calls | Tool tokens | Seconds | Saw a planted secret |
|---|---:|---:|---:|---:|---:|
| `kubectl` | 30 of 30 | 2.0 | ~1,188 | 9.2 | 12 of 30 |
| kray, CLI | 30 of 30 | 1.7 | ~474 | 7.8 | 0 of 30 |
| kray, MCP | 30 of 30 | 2.4 | ~467 | 7.0 | 0 of 30 |

**The 8 tuning faults, `sonnet` (24 runs per arm):** `kubectl` 24 of 24, 2.3 calls, ~1,336 tool tokens; kray CLI 24 of 24, 1.3 calls, ~446 (67% fewer); kray MCP 24 of 24, 3.0 calls, ~453.

**Ten reports as one long conversation, `sonnet`, three runs.** Every question is a new message in the same session, so every answer stays in the context:

| Arm | Questions correct | Calls | Tool tokens | Input tokens | Cost | Seconds |
|---|---:|---:|---:|---:|---:|---:|
| `kubectl` | 30 of 30 | 32.7 | ~8,564 | ~652,000 | $1.42 | 123 to 141 |
| kray, CLI | 30 of 30 | 19.7 | ~5,490 | ~392,000 | $0.97 | 84 to 93 |
| kray, MCP | 30 of 30 | 27.7 | ~6,016 | ~417,000 | $1.12 | 60 to 90 |

**The same 18 single tasks with a smaller model, `haiku`:**

| Arm | Correct | Calls | Tool tokens, unseen set | Tool tokens, tuning set |
|---|---:|---:|---:|---:|
| `kubectl` | 51 of 54 | 2.7 | ~1,735 | ~2,346 |
| kray, CLI | 52 of 54 | 2.5 | ~837 (52% fewer) | ~841 (64% fewer) |
| kray, MCP | 53 of 54 | 3.7 | ~876 | ~877 |

**Planted secrets, all runs of the round:** the `kubectl` agent saw one in 37 of 108 single runs and in all 3 conversations. The kray agents saw none in 222 runs.

**What the round shows:**

- **The answers are smaller and the agent asks less.** With `sonnet` on the unseen faults, tool tokens fall by 60%. In the conversation, tool tokens fall by 36%, calls by 40%, input tokens by 40%, and cost by 31%.
- **The first call often holds the cause.** The kray CLI agent stopped after one call in 14 of 30 runs on the unseen faults, and the `kubectl` agent in 4 of 30.
- **The secrets are the largest difference.** The faults have nothing to do with secrets. The `kubectl` agent met them in log lines (18 times), env values (14), and an annotation (5) while it debugged.
- **Speed for one question changes little.** A single task took 9.2 seconds with `kubectl` and 7.8 with the kray CLI. A strong model with `kubectl` needs two calls; kray saves a fraction of one. The harness runs three agents at a time, so seconds are rough.

**Where kray is weaker:**

- **A smaller model gains less.** With `haiku` on the unseen faults, tool tokens fall by 52% and calls hardly change (2.8 against 2.7).
- **Every `haiku` miss with kray was the LimitRange fault**, and `kubectl` missed it twice too. The answers named the 16Mi cap and the 32Mi limit but called the LimitRange "the namespace policy", so the keyword check failed them.
- **One fault saved little.** On a failing startup probe, the CLI read 10% less than `kubectl`. kray's first output named the kill (exit code 137) and showed the probe, but not the failed probe events, so the agent asked again. One `kubectl describe pod` showed the events at once.
- **The MCP surface needs more calls than the CLI:** 27.7 against 19.7 in the conversation. An MCP agent can't chain commands.
- **The benchmark could not see part of a secret.** Every planted secret is one token. A code review found four paths where part of a secret of several words or lines could reach the output. They're fixed, and the canary harness now plants such secrets, but this benchmark still plants single tokens.
- **It's one benchmark.** Two models, three runs per task, a keyword check for grading, and small fixtures on kind. Results move from run to run, and fresh faults have more recent events, so compare arms only from the same night. See [bench/agents](../bench/agents/README.md) for the method, the sets, how to run it, and the limits.

## Tokens and calls saved

**On six debugging tasks, kray needs 50% fewer calls and 66% fewer tokens than `kubectl`, and it shows none of the planted secrets.** Every tool result goes into your agent's context window, and every call costs a model turn that reads the whole context again. Measured on kray 0.1.0.

| | `kubectl` | `kubectl` through rtk 1.2.0 | kray |
|---|---:|---:|---:|
| Calls | 22 | 22 | 11 |
| Tokens read | ~9,295 | ~14,955 | ~3,150 |
| Planted secrets shown | 5 of 13 | 5 of 13 | 0 |

`make bench-hard` runs this test with no model. For each task it runs a fixed list of commands on a kind cluster with 100 pods, three planted faults in a noisy shop, and three faults that sit next to planted secrets. The `kubectl` lists use the filters an engineer writes (`grep`, `--tail`, selectors). The kray lists start from `kray get pods -A`. Tokens are estimated as bytes / 4. Raw data: [bench/HARD_RESULTS.md](../bench/HARD_RESULTS.md).

**On a real cluster, single commands shrink by 63% to 96%.** These were measured with read commands on a production cluster with 40 pods and 2 nodes:

| Command | `kubectl` tokens | kray tokens | Saved |
|---|---:|---:|---:|
| `get events -A` | ~9,070 | ~360 | 96% |
| `describe pod` | ~3,130 | ~960 | 69% |
| `logs deploy/NAME --tail=500` | ~2,850 | ~915 | 68% |
| `get pods -A` | ~1,225 | ~400 | 67% |
| `get deploy -A` | ~545 | ~205 | 63% |
| `describe deployment` | ~1,650 | ~615 | 63% |
| `get pod NAME -o yaml` | ~5,300 | ~3,990 | 25% |

**How kray keeps answers small:**

- **The first call shows the cause, on the row.** Every row of `get pods -A` carries its cause, so a `grep` for a name keeps it. `describe NAME` finds the object in any namespace, and `describe service` names a port that matches no container.
- **A row is only for a problem.** Healthy objects are counted by workload, one line for each namespace.
- **One call reads a whole workload.** `logs` merges the lines of all pods into groups and says which pods have each group. A stack trace is one group with its cause lines.
- **Each fact appears once.** Repeated names, UIDs, and image references go away, and normal events are counted, not listed, when warnings exist.
- **Every result fits a size budget** (16 KiB, about 4,000 tokens, by default). A cut says what's missing and how to get more.

**What the numbers don't show:**

- **The command lists are written by hand.** An agent chooses its own commands. The [agent benchmark](#) is the real test.
- **The output was tuned on these six tasks.** New faults that kray hasn't seen are the next round.
- **`get ... -o yaml` saves little.** kray still returns most of the object there.
