# How mcpx compares

mcpx has two parts: `mcpx scan` (a scanner for the MCP servers you already use) and a gateway that enforces policy in front of them. This page compares each part with projects people already know.

Star counts and facts were checked with the GitHub API and each project's README on 2026-12-14 and will drift. Anything we could not verify is marked "not verified". If you spot a mistake, please [open an issue](https://github.com/rohitgollarahalli/mcpx/issues/new/choose).

mcpx itself is small: 4 stars at the time of writing, one maintainer, a 0.x release. The projects below are bigger, older or backed by companies. Pick on fit, not on size.

## Scanners

| | mcpx scan | [Snyk agent-scan](https://github.com/snyk/agent-scan) | [Cisco mcp-scanner](https://github.com/cisco-ai-defense/mcp-scanner) | [mcp-shield](https://github.com/riseandignite/mcp-shield) |
|---|---|---|---|---|
| **Stars** | 4 | 3,347 | 1,148 | 555 |
| **Language** | Go | Python | Python | TypeScript |
| **License** | MIT | Apache-2.0 | Apache-2.0 | MIT |
| **Run it** | Install script, release binary, Docker, `go install` | `uvx snyk-agent-scan` or a standalone binary | `uv add cisco-ai-mcp-scanner` (Python package) | `npx mcp-shield` |
| **Account or key** | None | A Snyk API token is required before a scan (README); free tier has a daily limit | Optional: Cisco AI Defense key, LLM key | Optional: Anthropic API key for AI analysis |
| **Analysis** | Fixed rules, no LLM | Not verified how much runs locally; the README ties scans to a Snyk token and the Snyk "Evo" platform | YARA rules, optional LLM analysis and optional Cisco AI Defense API | Pattern checks, plus optional Claude analysis |
| **Scope** | MCP servers in your client configs | Agents, MCP servers and agent skills | MCP servers; also has static/offline scanning of saved JSON, PyPI package scanning and a dependency check | Installed MCP servers |
| **CI** | Exit codes, SARIF, a GitHub Action | `--ci` flag (README) | Static/offline mode aimed at CI (README) | Not verified |
| **Rug pull detection** | `--baseline` pins tool hashes | Not verified | Not verified | Not verified |
| **Last push** | 2026-12-14 | 2026-12-11 | 2026-12-14 | 2025-04-26 |

Honest differences:

- The three others are older and far more widely used. Snyk and Cisco are company projects with dedicated security teams. If you need vendor support, a broader scope (skills for Snyk) or LLM-based analysis (Cisco, mcp-shield with a key), choose one of them.
- mcpx is rules only. That makes it fast, repeatable and free of API keys, but it matches known patterns: a paraphrased attack or a new technique can pass. A clean scan is not proof (see [limits](limits.md)).
- mcpx is a single Go binary, so there is no Python or Node runtime to install.
- mcpx can turn findings into a blocking policy: `mcpx scan --emit-config` writes a gateway config that denies every tool with a high or critical finding. We did not find an equivalent in the other three READMEs.
- All of these tools start your stdio servers to read their tool lists. Run any of them on configs you trust, or inside a sandbox.

## Gateways

| | mcpx gateway | [agentgateway](https://github.com/agentgateway/agentgateway) | [ThinkWatch](https://github.com/ThinkWatchProject/ThinkWatch) |
|---|---|---|---|
| **Stars** | 4 | 6,826 | 818 |
| **Language** | Go | Rust | Rust |
| **License** | MIT | Apache-2.0 | Business Source License 1.1 (source-available) |
| **What it is** | An MCP-only gateway: one binary, one YAML file | A proxy for LLM, MCP and A2A traffic with RBAC (CEL policies), rate limits and OpenTelemetry | A self-hosted AI API and MCP gateway for organizations: SSO, RBAC, per-user identity, budgets, cost accounting, audit logs, content guards |
| **Aimed at** | Developers and small teams | Platform teams | Organizations that want one AI gateway |

- agentgateway and ThinkWatch cover much more than MCP (LLM routing, agent-to-agent traffic, budgets). mcpx does only MCP and keeps setup to one file.
- ThinkWatch's license has commercial limits above certain thresholds (see its README); mcpx is plain MIT.
- Not verified: performance of any gateway, and how the setups compare in practice. We have not run the others.

## Other MCP gateways (earlier comparison)

Our summary of each project's public documentation, from before this page was extended. These may be out of date.

| | mcpx | Microsoft MCP Gateway | Docker MCP Gateway | Kong AI MCP Proxy |
|---|---|---|---|---|
| **Setup time** | 5 minutes | Hours (K8s required) | Docker Desktop | Kong cluster |
| **Dependencies** | Single static binary | Kubernetes, Azure | Docker | Kong, Lua runtime |
| **Config** | One YAML file | CRDs + Helm charts | UI + profiles | kong.yaml + plugins |
| **Binary size** | About 16 MB | Cluster | Docker image | Full gateway |
| **Target users** | Devs & small teams | Enterprise Azure | Docker users | Existing Kong users |
| **Prometheus metrics** | Built-in | Via adapter | Via Docker | Via plugin |
| **Deep health checks** | Per-backend | No | No | Via plugin |
| **License** | MIT | MIT | Apache 2.0 | Apache 2.0 |
