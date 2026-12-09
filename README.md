<div align="center">

![new-api](/web/public/logo.png)

# NextRouter

🍥 **An intelligent LLM gateway built on [new-api](https://github.com/QuantumNous/new-api) — unified APIs, a gateway-aware Agent, and multilingual model knowledge**

<p align="center">
  <a href="./README.zh_CN.md">简体中文</a> |
  <a href="./README.zh_TW.md">繁體中文</a> |
  <strong>English</strong> |
  <a href="./README.fr.md">Français</a> |
  <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="./LICENSE">
    <img src="https://img.shields.io/badge/license-AGPLv3-brightgreen" alt="license">
  </a><!--
  --><a href="https://hub.docker.com/r/webagentloop/nextrouter">
    <img src="https://img.shields.io/badge/docker-webagentloop%2Fnextrouter-blue" alt="docker">
  </a><!--
  --><a href="https://github.com/QuantumNous/new-api">
    <img src="https://img.shields.io/badge/fork%20of-QuantumNous%2Fnew--api-orange" alt="fork of QuantumNous/new-api">
  </a>
</p>

<p align="center">
  <a href="#-what-is-nextrouter">About</a> •
  <a href="#-whats-new-in-nextrouter">What's new</a> •
  <a href="#-quick-start">Quick Start</a> •
  <a href="#screenshots">Screenshots</a> •
  <a href="#capabilities">Capabilities</a> •
  <a href="#deployment">Deployment</a> •
  <a href="#development">Development</a> •
  <a href="#documentation">Documentation</a> •
  <a href="#-maintenance-tracking-upstream">Maintenance</a> •
  <a href="#-license">License</a>
</p>

</div>

> 🔄 **Rolling updates, tracking upstream.** NextRouter continuously merges [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) `main`. The rolling image tag **`latest`** points to the most recent successful release (upstream + fork changes) — `docker pull` keeps you current; pin a versioned tag for reproducible deployments.

---

## 📝 Project Description

New API is a self-hosted AI gateway for applications, agents, and teams. Connect upstream model services, expose a consistent API to your clients, and manage routing, access, usage, and costs in one place.

Use it to share authorized model access across a team, switch providers without configuring every client again, or operate a private multi-model service with a web console. Upstreams include OpenAI, Anthropic, Google Gemini, Azure OpenAI, AWS Bedrock, Vertex AI, DeepSeek, Qwen, and other compatible services.

> [!IMPORTANT]
> - This project is intended solely for lawful and authorized AI API gateway, organization-level authentication, multi-model management, usage analytics, cost accounting, and private deployment scenarios.
> - Users must lawfully obtain upstream API keys, accounts, model services, and interface permissions, and must comply with upstream terms of service and applicable laws and regulations.
> - When providing generative AI services to the public, users should comply with applicable regulatory requirements and fulfill all filing, licensing, content safety, real-name verification, log retention, tax, and upstream authorization obligations required by their jurisdiction.

<!-- -->

> [!WARNING]
> When operating this project as a public generative AI service or API resale service, users should first complete all required filing, licensing, content safety, real-name verification, log retention, tax, payment, and upstream authorization obligations.

---

<a id="screenshots"></a>

## Screenshots

Accounts, channels, plugin installation states, usage, prices, and costs shown below are simulated data. The marketplace displays the official plugin catalog. Click an image to view it at full size.

| Usage dashboard | Plugin marketplace |
| --- | --- |
| [![Usage dashboard with simulated requests, costs, and performance metrics](assets/screenshots/dashboard.en.jpg)](assets/screenshots/dashboard.en.jpg) | [![Official plugin marketplace with simulated installation status](assets/screenshots/plugin-marketplace.en.jpg)](assets/screenshots/plugin-marketplace.en.jpg) |
| **Model square** | **Usage logs** |
| [![Model square with simulated model pricing and availability](assets/screenshots/models.en.jpg)](assets/screenshots/models.en.jpg) | [![Usage logs with simulated tokens, costs, and response times](assets/screenshots/usage-logs.en.jpg)](assets/screenshots/usage-logs.en.jpg) |

---

## 🧭 What is NextRouter

**NextRouter** is an intelligent LLM gateway and community fork of [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) that tracks upstream `main` closely. It keeps everything new-api offers — aggregation of 40+ upstream AI providers (OpenAI, Claude, Gemini, Azure, AWS Bedrock, …) behind a unified API, plus user management, billing, rate limiting, and an admin dashboard — while connecting gateway knowledge to model-assisted workflows. Its browser-side Agent can inspect the models exposed by the gateway and administrator-maintained documentation to answer questions about models, endpoints, and integration. Administrators can also use an LLM to generate persistent translations for dynamic model descriptions and documentation (see [What's new](#-whats-new-in-nextrouter)).

For the full feature set, model support, API formats, and configuration, refer to the **upstream documentation**: <https://docs.newapi.pro/en/docs>.

<p align="center">
  <a href="https://www.cherry-ai.com/" target="_blank">
    <img src="./docs/images/cherry-studio.png" alt="Cherry Studio" height="80" />
  </a><!--
  --><a href="https://github.com/iOfficeAI/AionUi/" target="_blank">
    <img src="./docs/images/aionui.png" alt="Aion UI" height="80" />
  </a><!--
  --><a href="https://bda.pku.edu.cn/" target="_blank">
    <img src="./docs/images/pku.png" alt="Peking University" height="80" />
  </a><!--
  --><a href="https://www.aliyun.com/" target="_blank">
    <img src="./docs/images/aliyun.png" alt="Alibaba Cloud" height="80" />
  </a><!--
  --><a href="https://io.net/" target="_blank">
    <img src="./docs/images/io-net.png" alt="IO.NET" height="80" />
  </a>
</p>

---

## 🌱 About this fork & relationship to upstream

NextRouter is **based on [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api)** (AGPLv3), which is itself based on [One API](https://github.com/songquanpeng/one-api) (MIT). This fork:

- Continuously tracks upstream `main`. The fork-specific changes are self-contained and listed below.
- Current upstream sync point: `6e40d9a` (2026-12-04).
- Takes responsibility for its own modifications and marks them per AGPLv3 Section 7(c).
- **Preserves the required attribution notice:** `Frontend design and development by New API contributors.`
- **Preserves a visible link to the original project:** <https://github.com/QuantumNous/new-api>

See [License](#-license) and [`NOTICE`](./NOTICE) for the complete terms.

---

<!-- FORK-DELTA: NextRouter changes vs upstream QuantumNous/new-api.
     Update after merging any fork-only branch.
     Completeness check: git log --oneline --no-merges upstream/main..HEAD
     Last verified: 2026-12-09 -->

## ✨ What's new in NextRouter

> The list below highlights major differences from upstream and may not be exhaustive. See [GitHub Releases](https://github.com/WebAgentLoop/nextrouter/releases) for the complete changes in each published version; for upstream features, see the official docs.

### 🤖 Gateway-aware browser Agent

A new **Agent** sidebar module (`/agent`, toggle it under *Profile → Sidebar modules*) implements a complete agent conversation loop that runs entirely in the browser.

- Reuses the playground relay `/pg/chat/completions` with the OpenAI function-calling format; ships a built-in tool registry and a **calculator** tool (safe expression evaluation).
- **Gateway knowledge tool pack**: lists the models currently exposed by the gateway and reads administrator-maintained Markdown documentation, allowing the Agent to answer platform-specific questions about models, endpoints, and integration.
- **Extensible tool packs**: administrators can enable built-in gateway knowledge and optional Exa MCP web search, and configure the Agent's default model, group, and system instructions.
- Automatically appends current gateway/runtime context to prompts and presents gateway-knowledge and real-time web-search starters; input controls support tool selection and clearing the conversation.
- Streams and parses tool calls; aggregates each assistant turn into a single card with a collapsible **Process** panel.
- Message actions: copy / regenerate / edit (optionally re-submit) / delete.
- Multi-session history persisted in **IndexedDB** (up to 50 sessions), with rename / switch / delete.
- An iteration cap prevents runaway tool-call loops; localized into 7 languages.

### ⚡ Channel & Relay enhancements

- **Force Stream** channel setting: for upstreams that *only* support streaming, when a client sends a non-streaming request the gateway buffers the SSE stream and returns a single non-streaming JSON response (backend buffering logic + unit tests).
- **Force Format / Force Stream** toggles are now available for **Advanced Custom** channels (previously OpenAI channel only).
- `/pg/chat/completions` is now offered as an Advanced Custom incoming-path option.
- **Asynchronous image generation tasks** expose OpenAI-compatible submit/query routes and use capability-aware dispatch so async submissions can run through sync-capable image channels when required, while preserving async retry constraints during fallback.
- Claude conversion preserves image content inside OpenAI tool results and normalizes tool-result payloads for upstream compatibility.

### 🧩 Model management

- **Vendor management dialog**: lists all model vendors with edit / delete / add (previously only create), including error retry.
- **Endpoint template merge**: saving now merges instead of replacing everything; invalid existing endpoint JSON is warned about before merge.
- **Configurable Model Square visibility**: administrators can require models to have an enabled model configuration (exact or name-rule match) before they appear in the catalog, without changing channel routing.
- **Markdown model documentation**: administrators can maintain model-specific guides that are displayed in the catalog and available to the gateway-aware Agent.
- **Persistent model content translations**: administrators manually trigger LLM translation of model descriptions and documentation; results, source hashes, status, and errors are stored per locale, with configurable source/default language and stale-content detection.

### 📊 Performance observability

- **Token-level cache hit rate**: records cached and total input tokens, calculates cache hit rates by model, group, and time bucket, and displays current and recent cache performance in model badges and performance details.

### 🧭 Console usability & analytics

- API key names can be copied directly from the key table.
- Usage rankings include an all-time period alongside the existing time ranges.

### 💰 Wallet & payments

- Fixed wallet amount display for the custom-currency (CUSTOM) mode and the Waffo Pancake payment provider.
- Single-track ledger in base currency (`decimal(24,8)`) with customizable symbol — billing, balances and logs all settle in base money, fully diverging from upstream quota units.
- Removed the `BillingRate` multiplier entirely — base money equals USD numbers (`money = quota / legacy QuotaPerUnit`), only the symbol is customizable.

### 📦 Releases & deployment

- The manual release workflow builds and signs native amd64 / arm64 Docker images, then promotes `latest` only after the multi-arch manifest succeeds.
- Every release also publishes checksummed Linux, macOS, and Windows binaries for amd64 / arm64 in the GitHub Release alongside categorized changes, the image digest, and a rollback command.
- The maintenance update checker follows NextRouter releases rather than upstream-only releases.
- An optional Cloudflare Worker provides a lightweight proxy deployment path.

<!-- /FORK-DELTA -->

---

<a id="capabilities"></a>

## Capabilities

| Area | What you can do |
| --- | --- |
| Model access | Use OpenAI Chat Completions, Responses, Anthropic Messages, and Gemini APIs; stream responses and use tools, reasoning, and multimodal inputs where supported |
| Routing | Configure model mappings, channel priorities and weights, retries, channel affinity, and multiple upstream keys |
| Usage and costs | Manage quotas, subscriptions, usage logs, cache accounting, and expression-based pricing for different usage tiers |
| Access control | Manage users, groups, fine-grained permissions, and API key restrictions; use OAuth/OIDC, passkeys, two-factor authentication, and login session management |
| Asynchronous tasks | Extend image, video, and other task APIs with JavaScript plugins, including task status and output retrieval |
| Web console | Configure channels and models, inspect usage and audit logs, and try models in the playground; available in English, Simplified Chinese, Traditional Chinese, French, Japanese, Russian, and Vietnamese |

### Protocols and endpoints

| Interface | Common endpoints |
| --- | --- |
| OpenAI Chat / Responses | `POST /v1/chat/completions`, `POST /v1/responses` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini | `POST /v1beta/models/{model}:generateContent`, `POST /v1beta/models/{model}:streamGenerateContent` |
| Realtime / Responses WebSocket | `GET /v1/realtime`, `GET /v1/responses` (WebSocket upgrade) |
| Images / audio | `/v1/images/generations`, `/v1/images/edits`, `/v1/audio/speech`, `/v1/audio/transcriptions`, `/v1/audio/translations` |
| Embeddings / rerank | `POST /v1/embeddings`, `POST /v1/rerank` |
| Task plugins | `POST /v1/tasks/{pluginKey}`, `GET /v1/tasks/{taskId}`, plus routes declared by each plugin |

[RelayKit](./relaykit/README.md) provides request, response, and streaming conversion between the four text protocols. Available features depend on the channel, upstream model, and conversion path; protocol-specific tools and fields may not map exactly. WebSocket support also requires a compatible upstream and channel configuration.

This README describes the current source tree. Check the release notes for the version you deploy.

<a id="quick-start"></a>

## Quick start

### Try locally with Docker

This starts a single instance with SQLite and binds it to localhost:

```bash
mkdir -p data
docker run --name new-api -d --restart unless-stopped \
  -p 127.0.0.1:3000:3000 \
  -e TZ=Asia/Shanghai \
  -v "$(pwd)/data:/data" \
  calciumion/new-api:latest
```

Open [http://localhost:3000](http://localhost:3000) and complete the setup wizard to create the administrator account. The `data` directory persists the SQLite database across container replacements.

### Make your first request

1. Add a channel with your upstream API key, available models, and group assignment; run a channel test.
2. Configure model pricing and ensure the user has quota or a valid subscription.
3. Create an API key in the console with access to the same group and models.
4. Set your client's base URL to `http://localhost:3000/v1` for OpenAI-compatible clients and use the **New API-issued key**.

Set `NEW_API_KEY` in your shell to that key. List the models accessible to it:

```bash
curl --fail-with-body http://localhost:3000/v1/models \
  -H "Authorization: Bearer ${NEW_API_KEY}"
```

Then call Responses, replacing `your-enabled-model` with an enabled model that supports this interface:

```bash
curl --fail-with-body http://localhost:3000/v1/responses \
  -H "Authorization: Bearer ${NEW_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"model":"your-enabled-model","input":"Hello!"}'
```

<a id="deployment"></a>

## Deployment

### Docker Compose

The repository's [Compose configuration](./docker-compose.yml) starts **New API + PostgreSQL + Redis** by default. It also contains examples for MySQL and a separate ClickHouse log database.

```bash
# Clone the fork
git clone https://github.com/WebAgentLoop/nextrouter.git
cd nextrouter

# Edit docker-compose.yml configuration
nano docker-compose.yml

# Start the service
docker-compose up -d
```

Before starting, edit `docker-compose.yml`: replace the database and Redis example passwords in both the services and connection strings, and set a persistent random `SESSION_SECRET` (generate one with `openssl rand -hex 32`). For an HTTPS console, configure `SESSION_COOKIE_SECURE=true` and `SESSION_COOKIE_TRUSTED_URL` with its exact public HTTPS origin.

```bash
# Pull the latest image
docker pull webagentloop/nextrouter:latest

# Using SQLite (default)
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest

# Using MySQL
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e SQL_DSN="root:123456@tcp(localhost:3306)/oneapi" \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

> **💡 Tip:** `-v ./data:/data` saves data in the `data` folder of the current directory; use an absolute path like `-v /your/custom/path:/data` if you prefer.

```bash
docker compose up -d
docker compose logs -f new-api
```

### Storage and configuration

| Component | Options |
| --- | --- |
| Main database | SQLite, MySQL ≥ 5.7.8, or PostgreSQL ≥ 9.6 |
| Separate log database | Configure with `LOG_SQL_DSN`; also supports ClickHouse |
| Cache | Optional Redis plus in-memory caching; use shared Redis when application nodes need shared rate limits |
| Container platforms | Linux amd64 / arm64 |

After deployment, visit `http://localhost:3000` to start using it.

### Migrating from new-api (upstream)

Already running `calciumion/new-api`? Switching to NextRouter requires **zero data migration** — the only change is the image name:

| Item                      | new-api (upstream)                   | nextrouter (fork)                | Impact                       |
| ------------------------- | ------------------------------------ | -------------------------------- | ---------------------------- |
| **Docker image**          | `calciumion/new-api:latest`          | `webagentloop/nextrouter:latest` | ✅ The *only* thing to change |
| **Data volume**           | `./data:/data` (or custom)           | `./data:/data` (or custom)       | ✅ Unchanged                  |
| **SQLite file**           | `one-api.db`                         | `one-api.db`                     | ✅ Unchanged                  |
| **Port**                  | `3000`                               | `3000`                           | ✅ Unchanged                  |
| **Environment variables** | `SQL_DSN`, `REDIS_CONN_STRING`, etc. | Same set of variables            | ✅ Unchanged                  |
| **Remote DB**             | MySQL / PostgreSQL                   | MySQL / PostgreSQL               | ✅ Unchanged, data preserved  |

```bash
# Stop the old container
docker stop new-api && docker rm new-api

# Start with the same volumes and environment
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

For Docker Compose, change `image: calciumion/new-api` to `image: webagentloop/nextrouter:latest` and run `docker compose up -d`. GORM applies any schema changes automatically on first startup — your SQLite, MySQL, or PostgreSQL data is preserved as-is.

---

## 📦 Images & Deployment

| Component | Requirement |
|------|------|
| **Image** | `webagentloop/nextrouter:latest` |
| **Local database** | SQLite (Docker must mount the `/data` directory) |
| **Remote database** | MySQL ≥ 5.7.8 or PostgreSQL ≥ 9.6 |
| **Container engine** | Docker / Docker Compose |
| **Architecture** | 64-bit only (amd64 / arm64); 32-bit is not supported |

> [!TIP]
> `latest` is a **rolling release tag** and moves only after a manually triggered multi-arch release succeeds. For reproducible deployments and rollback, pin an immutable tag such as `webagentloop/nextrouter:latest-2026.07.16.1`.

> [!WARNING]
> For multi-machine deployment, you **must** set `SESSION_SECRET` (otherwise login state is inconsistent), and a shared Redis **must** set `CRYPTO_SECRET` (otherwise data cannot be decrypted).

📖 For all environment variables and deployment methods, see the upstream [Environment Variables](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) and [Installation](https://docs.newapi.pro/en/docs/installation) guides — they apply to this fork as well.

| Variable | Purpose |
| --- | --- |
| `SQL_DSN` | Main database connection; unset uses SQLite |
| `LOG_SQL_DSN` | Optional separate log database connection |
| `REDIS_CONN_STRING` | Redis connection string |
| `SESSION_SECRET` | Persistent authentication secret; all nodes must use the same value |
| `CRYPTO_SECRET` | Defaults to `SESSION_SECRET`; nodes sharing Redis must use the same effective value |
| `SESSION_COOKIE_SECURE` | Set to `true` for an HTTPS console; enables Secure refresh cookies and strict refresh/logout origin checks |
| `SESSION_COOKIE_TRUSTED_URL` | Required in Secure mode: comma-separated exact HTTPS origins, without paths or wildcards; leave unset for local HTTP |
| `TRUSTED_PROXIES` | Trusted reverse-proxy IPs/CIDRs, or `none`; explicitly configure for your network |

See the [environment example](./.env.example), [environment reference](https://docs.newapi.ai/en/docs/installation/config-maintenance/environment-variables), and [authentication and session guide](./docs/authentication.md) for full configuration. Configure container variables in Compose's `environment` or `env_file`; copying `.env.example` alone does not inject variables into the container.

For production, put the console behind HTTPS and configure your reverse proxy for streaming and WebSocket upgrades. Persist and back up the database and mounted data. Multi-node deployments must share the main database and authentication secrets; separate Redis instances or in-memory rate limiters count limits independently per node. The session guide describes propagation behavior for each topology.

Pin an image version from [Releases](https://github.com/QuantumNous/new-api/releases), review its upgrade notes, and back up before upgrading. The `latest` tag follows published builds and can change; migrations and compatibility must be assessed for your existing installation.

<a id="development"></a>

## Development and extensions

The upstream documentation covers the complete feature set, API reference, and configuration, and applies to NextRouter:

| Category | Link |
|------|------|
| 🚀 Deployment Guide | [Installation](https://docs.newapi.pro/en/docs/installation) |
| ⚙️ Environment Configuration | [Environment Variables](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) |
| 📡 API Documentation | [API Reference](https://docs.newapi.pro/en/docs/api) |
| ❓ FAQ | [FAQ](https://docs.newapi.pro/en/docs/support/faq) |

---

## 🔧 Maintenance: tracking upstream

NextRouter maintains a long-lived `nextrouter` branch that continuously merges `upstream/main`. Fork-only features are developed on feature branches (e.g. `feat/frontend-agent-loop`) and merged into `nextrouter`.

When a fork-only branch merges, the [What's new](#-whats-new-in-nextrouter) section must be updated. The exact delta is always derivable from:

```bash
git log --oneline --no-merges upstream/main..HEAD
```

See `AGENTS.md` → *Fork Documentation Maintenance* for the full multi-language update checklist.
The backend uses Go and Gin. The web console uses React 19, TypeScript, Rsbuild, TanStack, and Tailwind CSS 4. Use Bun for frontend dependencies and scripts; see [go.mod](./go.mod) for the Go language baseline and [Dockerfile](./Dockerfile) for the container build toolchain.

Build the frontend before starting the backend, which embeds `web/dist`:

```bash
# Repository root
cd web
bun install --frozen-lockfile
bun run build
cd ..
go run .
```

In a second terminal, start the frontend development server:

```bash
cd web
bun run dev -- --port 5173
```

Open [http://localhost:5173](http://localhost:5173); the development server proxies API requests to the backend on port 3000. For a containerized development backend, see [docker-compose.dev.yml](./docker-compose.dev.yml) and the `make dev` target in [makefile](./makefile).

| Location | Responsibility |
| --- | --- |
| `router/`, `middleware/`, `controller/` | HTTP routes, access checks, and API handlers |
| `relay/` | Upstream adapters and request routing |
| `service/`, `model/` | Business logic and persistence |
| [relaykit/](./relaykit/README.md) | Independently buildable Go module for protocol DTOs and conversions |
| [plugins/tasks/](./plugins/tasks/) | JavaScript task plugins; see [Task Plugin API v1](./pluginkit/v1.md) for authoring and host boundaries |
| `web/` | Web console; see [frontend conventions](./web/AGENTS.md) |
| [electron/](./electron/README.md) | Desktop wrapper and packaging |

Read [AGENTS.md](./AGENTS.md) before contributing. Run checks appropriate to your change, including `make test` for the Go modules and `bun check -b`, `bun run lint`, `bun run test`, and `bun run build` in `web/` for frontend changes. Changes to RelayKit must also pass `GOWORK=off go build ./...` from `relaykit/`.

<a id="documentation"></a>

## Documentation and community

| Resource | Link |
| --- | --- |
| Official documentation | [Guides](https://docs.newapi.ai/en/docs) · [Installation](https://docs.newapi.ai/en/docs/installation) · [API reference](https://docs.newapi.ai/en/docs/api) |
| Project exploration | [DeepWiki](https://deepwiki.com/QuantumNous/new-api) |
| Questions and discussion | [FAQ](https://docs.newapi.ai/en/docs/support/faq) · [Community](https://docs.newapi.ai/en/docs/support/community-interaction) |
| Bugs and feature requests | [GitHub Issues](https://github.com/QuantumNous/new-api/issues) |
| Security reports | Follow the [security policy](./.github/SECURITY.md) for private reporting |

For bug reports, include the version, deployment method, reproduction steps, and redacted logs. Documentation, translations, provider integrations, and focused regression tests are all welcome contributions.

---

## 🤝 Contributing

Contributions are welcome! When opening a PR that adds or changes a fork-only feature:

1. Update the `<!-- FORK-DELTA -->` block in **all** README languages (`README.md`, `README.zh_CN.md`, `README.zh_TW.md`, `README.fr.md`, `README.ja.md`) — same structure, only the language differs.
2. Update the `Last verified` date in each block.
3. Preserve all new-api / QuantumNous attribution, the upstream link, and the AGPLv3 Section 7 notice.
| Project | Description |
|------|------|
| [One API](https://github.com/songquanpeng/one-api) | Original project base |
| [Midjourney-Proxy](https://github.com/novicezk/midjourney-proxy) | Midjourney interface support |

### Supporting Tools

| Project | Description |
|------|------|
| [new-api-key-tool](https://github.com/Calcium-Ion/new-api-key-tool) | Key quota query tool |
| [new-api-horizon](https://github.com/Calcium-Ion/new-api-horizon) | New API high-performance optimized version |

---

## 📜 License

This project is licensed under the [GNU Affero General Public License v3.0 (AGPLv3)](./LICENSE).

Additional terms under AGPLv3 Section 7 apply (see [`NOTICE`](./NOTICE)). Modified versions **must preserve** the author attribution notice `Frontend design and development by New API contributors.` in the appropriate legal notices and in any prominent about, legal, footer, or attribution location presented by the user interface.

Modified versions that present a user interface must also preserve a visible link to the original project: <https://github.com/QuantumNous/new-api>.

This is an open-source project based on [One API](https://github.com/songquanpeng/one-api) (MIT License).

See [NOTICE](./NOTICE) and [third-party licenses](./THIRD-PARTY-LICENSES.md) for attribution and dependency notices.

---

## 🙏 Acknowledgements

NextRouter builds on the work of the **[new-api](https://github.com/QuantumNous/new-api)** contributors and **[One API](https://github.com/songquanpeng/one-api)**. Thank you.

<div align="center">

[![Star History Chart](https://api.star-history.com/svg?repos=WebAgentLoop/nextrouter&type=Date)](https://star-history.com/#WebAgentLoop/nextrouter&Date)

</div>

---

<div align="center">

<sub>Built on [QuantumNous/new-api](https://github.com/QuantumNous/new-api) · Frontend design and development by New API contributors.</sub>

### 💖 Thank you for using New API

If this project is helpful to you, welcome to give us a ⭐️ Star！

**[Official Documentation](https://docs.newapi.ai/en/docs)** • **[Issue Feedback](https://github.com/Calcium-Ion/new-api/issues)** • **[Latest Release](https://github.com/Calcium-Ion/new-api/releases)**

<sub>Built with ❤️ by QuantumNous</sub>

</div>
