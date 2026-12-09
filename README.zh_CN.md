<div align="center">

![new-api](/web/public/logo.png)

# NextRouter

🍥 **基于 [new-api](https://github.com/QuantumNous/new-api) 的智能 LLM 网关 — 统一 API、网关知识 Agent 与多语言模型内容**

<p align="center">
  <strong>简体中文</strong> |
  <a href="./README.zh_TW.md">繁體中文</a> |
  <a href="./README.md">English</a> |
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
  <a href="#-nextrouter-是什么">关于</a> •
  <a href="#-nextrouter-相比上游的改进">改进</a> •
  <a href="#-快速开始">快速开始</a> •
  <a href="#screenshots">项目截图</a> •
  <a href="#核心能力">核心能力</a> •
  <a href="#deployment">部署运维</a> •
  <a href="#development">开发扩展</a> •
  <a href="#documentation">文档社区</a> •
  <a href="#-维护如何跟踪上游">维护</a> •
  <a href="#-许可证">许可证</a>
</p>

</div>

> 🔄 **滚动更新，紧随上游。** NextRouter 持续合并 [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) 的 `main` 分支。滚动镜像 tag **`latest`** 指向最近一次成功发布（上游 + fork 改动）——`docker pull` 即可保持最新；固定版本 tag 可实现可复现部署。

---

## 📝 项目说明

New API 是面向应用、Agent 和团队的自托管 AI 网关。将不同厂商的模型服务接入统一入口，在同一套控制台中管理渠道、访问权限、用量与成本。

你可以用它为团队分配已授权的模型资源，在切换上游时减少客户端改动，或搭建自己的多模型服务。支持接入 OpenAI、Anthropic、Google Gemini、Azure OpenAI、AWS Bedrock、Vertex AI、DeepSeek、通义千问及其他兼容服务。

> [!IMPORTANT]
> - 本项目仅面向合法授权的 AI API 网关、组织内部鉴权、多模型管理、用量统计、成本核算和私有化部署场景。
> - 使用者必须合法取得上游 API Key、账号、模型服务或接口权限，并遵守上游服务条款及适用法律法规。
> - 面向公众提供生成式人工智能服务时，使用者应遵守适用监管要求，并自行完成所在司法辖区要求的备案、许可、内容安全、实名核验、日志留存、税务和上游授权等合规义务。

<!-- -->

> [!WARNING]
> 将本项目作为面向公众的生成式 AI 服务或 API 转售服务运营时，使用者应先完成备案、内容安全、实名、日志留存、税务、支付和上游授权等合规义务。

---

<a id="screenshots"></a>

## 项目截图

以下账号、渠道、插件安装状态、用量、价格和费用均为模拟数据，插件市场展示官方目录。点击图片可查看原图。

| 数据看板 | 插件市场 |
| --- | --- |
| [![数据看板：模拟请求量、费用和性能指标](assets/screenshots/dashboard.zh-CN.jpg)](assets/screenshots/dashboard.zh-CN.jpg) | [![插件市场：官方插件目录与模拟安装状态](assets/screenshots/plugin-marketplace.zh-CN.jpg)](assets/screenshots/plugin-marketplace.zh-CN.jpg) |
| **模型广场** | **使用日志** |
| [![模型广场：模拟模型价格与可用状态](assets/screenshots/models.zh-CN.jpg)](assets/screenshots/models.zh-CN.jpg) | [![使用日志：模拟 Token 用量、费用和响应耗时](assets/screenshots/usage-logs.zh-CN.jpg)](assets/screenshots/usage-logs.zh-CN.jpg) |

---

## 🧭 NextRouter 是什么

**NextRouter** 是一个智能 LLM 网关，也是 [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) 的社区 Fork，持续跟踪上游 `main`。它保留了 new-api 的全部能力——在统一 API 后聚合 40+ 上游 AI 提供商（OpenAI、Claude、Gemini、Azure、AWS Bedrock 等），并配套用户管理、计费、限流与管理后台——同时将网关知识接入模型辅助工作流。浏览器端 Agent 可以查询网关实际提供的模型与管理员维护的文档，回答有关模型、端点和接入方式的问题；管理员也可以调用 LLM 翻译动态的模型描述与文档，并将译文持久化（见[相比上游的改进](#-nextrouter-相比上游的改进)）。

完整功能、模型支持、API 格式与配置，请参阅**上游官方文档**：<https://docs.newapi.pro>。

<p align="center">
  <a href="https://www.cherry-ai.com/" target="_blank">
    <img src="./docs/images/cherry-studio.png" alt="Cherry Studio" height="80" />
  </a><!--
  --><a href="https://github.com/iOfficeAI/AionUi/" target="_blank">
    <img src="./docs/images/aionui.png" alt="Aion UI" height="80" />
  </a><!--
  --><a href="https://bda.pku.edu.cn/" target="_blank">
    <img src="./docs/images/pku.png" alt="北京大学" height="80" />
  </a><!--
  --><a href="https://www.aliyun.com/" target="_blank">
    <img src="./docs/images/aliyun.png" alt="阿里云" height="80" />
  </a><!--
  --><a href="https://io.net/" target="_blank">
    <img src="./docs/images/io-net.png" alt="IO.NET" height="80" />
  </a>
</p>

---

## 🌱 关于本 Fork 与上游的关系

NextRouter **基于 [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api)**（AGPLv3），后者又基于 [One API](https://github.com/songquanpeng/one-api)（MIT）。本 Fork：

- 持续跟踪上游 `main`。Fork 独有的改动自成一体，列于下方。
- 当前上游同步点：`6e40d9a`（2026-12-04）。
- 对自身修改负责，并按 AGPLv3 第 7(c) 条标注修改。
- **保留必需的署名声明：** `Frontend design and development by New API contributors.`
- **保留指向原始项目的可见链接：** <https://github.com/QuantumNous/new-api>

完整条款见[许可证](#-许可证)与 [`NOTICE`](./NOTICE)。

---

<!-- FORK-DELTA: NextRouter changes vs upstream QuantumNous/new-api.
     Update after merging any fork-only branch.
     Completeness check: git log --oneline --no-merges upstream/main..HEAD
     Last verified: 2026-12-09 -->

## ✨ NextRouter 相比上游的改进

> 下方列出与上游的主要差异，但可能并不详尽。每个已发布版本的完整变更请参见 [GitHub Releases](https://github.com/WebAgentLoop/nextrouter/releases)；上游既有功能请见官方文档。

### 🤖 网关知识 Agent

新增 **Agent** 侧边栏模块（`/agent`，在“个人资料 → 侧边栏模块”开关），实现完全在浏览器端运行的 Agent 对话循环。

- 复用 playground relay `/pg/chat/completions`，采用 OpenAI function-calling 格式；内置工具注册表与**计算器**工具（安全表达式求值）。
- **网关知识工具包**：列出网关当前实际提供的模型，并读取管理员维护的 Markdown 文档，让 Agent 能回答与本平台模型、端点和接入方式相关的问题。
- **可扩展工具包**：管理员可以启用内置网关知识和可选的 Exa MCP 联网搜索，并配置 Agent 的默认模型、分组与系统指令。
- 自动将当前网关/运行时上下文附加到提示词，并提供网关知识与实时联网搜索的起始入口；输入控制支持选择工具和清空对话。
- 流式解析 tool-call；将每个 AI 回合聚合成一张卡片，带可折叠的 **Process** 过程面板。
- 消息操作：复制 / 重新生成 / 编辑（可选是否重提） / 删除。
- 多会话历史持久化于 **IndexedDB**（最多 50 个会话），支持重命名 / 切换 / 删除。
- 迭代次数上限保护，防止工具调用死循环；7 语言本地化。

### ⚡ 渠道与 Relay 增强

- **Force Stream** 渠道设置：针对“只支持流式”的上游，当客户端发非流式请求时，网关缓冲 SSE 流并返回单条非流式 JSON 响应（含后端缓冲逻辑与单元测试）。
- **Force Format / Force Stream** 开关对**高级自定义（Advanced Custom）**渠道开放（此前仅 OpenAI 渠道）。
- `/pg/chat/completions` 作为高级自定义入站路径选项。
- **异步图片生成任务**：提供 OpenAI 兼容的提交/查询路由，并通过能力感知调度，在需要时让异步请求使用支持同步图片生成的渠道，同时在回退过程中保留异步重试约束。
- Claude 格式转换会保留 OpenAI 工具结果中的图片内容，并规范化工具结果载荷以兼容上游协议。

### 🧩 模型管理

- **厂商（Vendor）管理对话框**：列出全部模型厂商，支持编辑 / 删除 / 新增（此前仅能创建），含错误重试。
- **端点模板合并**：保存时改为合并而非整体覆盖；既有端点 JSON 非法时在合并前告警。
- **可配置的模型广场可见性**：管理员可要求模型必须存在已启用的模型配置（精确匹配或名称规则匹配）才能出现在目录中，且不影响渠道路由。
- **Markdown 模型文档**：管理员可以维护各模型的专属指南，文档会展示在模型目录中，并可供网关知识 Agent 查询。
- **模型内容持久化翻译**：管理员手动触发 LLM 翻译模型描述与文档；按语言持久化译文、源内容哈希、状态与错误，并支持配置源语言/默认语言及过期内容检测。

### 📊 性能可观测性

- **Token 级缓存命中率**：记录缓存命中的输入 Token 与总输入 Token，按模型、分组和时间段计算缓存命中率，并在模型性能徽标与性能详情中展示当前及近期缓存表现。

### 🧭 控制台易用性与分析

- 可直接从 API Key 表格复制密钥名称。
- 用量排行榜在现有时间范围之外增加全部时间维度。

### 💰 钱包与支付

- 修正自定义货币（CUSTOM）模式与 Waffo Pancake 支付方式的钱包金额展示。
- 本位币单轨账本（`decimal(24,8)`）+ 符号自定义——计费、余额与日志统一以本位币结算，彻底告别上游 quota 单位，完全分叉。
- 彻底移除 `BillingRate` 倍率——本位币即美元数值（`money = quota / 老QuotaPerUnit`），仅符号可自定义。

### 📦 发布与部署

- 手动发布工作流原生构建并签名 amd64 / arm64 Docker 镜像，仅在多架构 manifest 成功后才更新 `latest`。
- 每次发布还会在 GitHub Release 中提供带校验和的 Linux、macOS、Windows amd64 / arm64 二进制文件，以及分类变更、镜像 digest 和回滚命令。
- 维护页面的更新检查器跟踪 NextRouter Release，而非仅检查上游 Release。
- 提供可选的 Cloudflare Worker，作为轻量代理部署方式。

<!-- /FORK-DELTA -->

---

<a id="capabilities"></a>

## 核心能力

| 方向 | 可以做什么 |
| --- | --- |
| 模型接入 | 支持 OpenAI Chat Completions、Responses、Anthropic Messages 和 Gemini 协议，以及上游支持的流式输出、工具调用、推理与多模态输入 |
| 渠道调度 | 配置模型映射、渠道优先级与权重、失败重试、渠道亲和性和多密钥管理 |
| 用量与成本 | 管理额度、订阅套餐、用量日志、缓存计费，以及基于表达式的阶梯定价 |
| 访问控制 | 管理用户、分组、细粒度权限和 API Key 限制；支持 OAuth/OIDC、通行密钥、两步验证与登录会话管理 |
| 异步任务 | 通过 JavaScript 插件扩展图片、视频等任务 API，统一查询任务状态和获取产物 |
| Web 控制台 | 配置渠道与模型、查看用量和审计日志、在 Playground 中调试模型；支持简体中文、繁体中文、英语、法语、日语、俄语和越南语 |

### 协议与接口

| 接口类型 | 常用入口 |
| --- | --- |
| OpenAI Chat / Responses | `POST /v1/chat/completions`、`POST /v1/responses` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini | `POST /v1beta/models/{model}:generateContent`、`POST /v1beta/models/{model}:streamGenerateContent` |
| Realtime / Responses WebSocket | `GET /v1/realtime`、`GET /v1/responses`（WebSocket 升级） |
| 图片 / 音频 | `/v1/images/generations`、`/v1/images/edits`、`/v1/audio/speech`、`/v1/audio/transcriptions`、`/v1/audio/translations` |
| 向量 / 重排 | `POST /v1/embeddings`、`POST /v1/rerank` |
| 任务插件 | `POST /v1/tasks/{pluginKey}`、`GET /v1/tasks/{taskId}`，以及各插件声明的协议路由 |

[RelayKit](./relaykit/README.md) 提供上述四种文本协议之间的请求、响应和流式转换。实际可用能力取决于渠道、上游模型和转换路径；协议特有的工具与字段可能无法完整映射。WebSocket 同样需要上游与渠道配置支持。

本 README 描述当前源码的能力，部署时请同时查看所选版本的发布说明。

<a id="quick-start"></a>

## 快速开始

### 使用 Docker 本地体验

以下命令使用 SQLite 启动单实例，仅监听本机端口：

```bash
mkdir -p data
docker run --name new-api -d --restart unless-stopped \
  -p 127.0.0.1:3000:3000 \
  -e TZ=Asia/Shanghai \
  -v "$(pwd)/data:/data" \
  calciumion/new-api:latest
```

打开 [http://localhost:3000](http://localhost:3000)，按初始化向导创建管理员账号。SQLite 数据库存放在挂载的 `data` 目录中，更换容器后仍会保留。

### 发起第一次请求

1. 新建渠道，填写上游 API Key、可用模型和所属分组，执行渠道测试。
2. 配置模型价格，确保调用用户有可用额度或有效订阅。
3. 在控制台创建 API Key，确保它能访问对应分组和模型。
4. 对于 OpenAI 兼容客户端，将 Base URL 设为 `http://localhost:3000/v1`，密钥使用 **New API 签发的 Key**。

在终端中将 `NEW_API_KEY` 环境变量设为该密钥，查询它可以访问的模型：

```bash
curl --fail-with-body http://localhost:3000/v1/models \
  -H "Authorization: Bearer ${NEW_API_KEY}"
```

然后调用 Responses，将 `your-enabled-model` 替换为已启用且支持该接口的模型名称：

```bash
curl --fail-with-body http://localhost:3000/v1/responses \
  -H "Authorization: Bearer ${NEW_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"model":"your-enabled-model","input":"Hello!"}'
```

<a id="deployment"></a>

## 部署与运维

### Docker Compose

仓库的 [Compose 配置](./docker-compose.yml) 默认启动 **New API + PostgreSQL + Redis**，并提供 MySQL 和独立 ClickHouse 日志库的配置示例。

```bash
# 克隆本 Fork
git clone https://github.com/WebAgentLoop/nextrouter.git
cd nextrouter

# 编辑 docker-compose.yml 配置
nano docker-compose.yml

# 启动服务
docker-compose up -d
```

启动前编辑 `docker-compose.yml`：同时替换数据库、Redis 服务及对应连接串中的示例密码，并设置固定的随机 `SESSION_SECRET`（可用 `openssl rand -hex 32` 生成）。通过 HTTPS 访问控制台时，设置 `SESSION_COOKIE_SECURE=true`，并在 `SESSION_COOKIE_TRUSTED_URL` 中填写控制台对外的精确 HTTPS Origin。

```bash
# 拉取最新镜像
docker pull webagentloop/nextrouter:latest

# 使用 SQLite（默认）
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest

# 使用 MySQL
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e SQL_DSN="root:123456@tcp(localhost:3306)/oneapi" \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

> **💡 提示：** `-v ./data:/data` 会把数据保存在当前目录的 `data` 文件夹；也可使用绝对路径，如 `-v /your/custom/path:/data`。

```bash
docker compose up -d
docker compose logs -f new-api
```

### 存储与配置

| 组件 | 可选方案 |
| --- | --- |
| 主数据库 | SQLite、MySQL ≥ 5.7.8、PostgreSQL ≥ 9.6 |
| 独立日志库 | 通过 `LOG_SQL_DSN` 配置，额外支持 ClickHouse |
| 缓存 | 可选 Redis 与内存缓存；多节点需要共享限流额度时使用共享 Redis |
| 容器平台 | Linux amd64 / arm64 |

部署完成后，访问 `http://localhost:3000` 即可开始使用。

### 从 new-api（上游）迁移

正在使用 `calciumion/new-api`？切换到 NextRouter **无需数据迁移**——只需更改镜像名：

| 项目            | new-api（上游）                   | nextrouter（本 Fork）            | 影响                 |
| --------------- | --------------------------------- | -------------------------------- | -------------------- |
| **Docker 镜像** | `calciumion/new-api:latest`       | `webagentloop/nextrouter:latest` | ✅ 唯一需要改动的地方 |
| **数据卷**      | `./data:/data`（或自定义）        | `./data:/data`（或自定义）       | ✅ 不变               |
| **SQLite 文件** | `one-api.db`                      | `one-api.db`                     | ✅ 不变               |
| **端口**        | `3000`                            | `3000`                           | ✅ 不变               |
| **环境变量**    | `SQL_DSN`、`REDIS_CONN_STRING` 等 | 同一套变量                       | ✅ 不变               |
| **远程数据库**  | MySQL / PostgreSQL                | MySQL / PostgreSQL               | ✅ 不变，数据保留     |

```bash
# 停掉旧容器
docker stop new-api && docker rm new-api

# 使用相同的卷和环境启动
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

使用 Docker Compose 的用户只需将 `image: calciumion/new-api` 改为 `image: webagentloop/nextrouter:latest`，然后运行 `docker compose up -d`。GORM 在首次启动时会自动应用任何 schema 变更——您的 SQLite、MySQL 或 PostgreSQL 数据将被完整保留。

---

## 📦 镜像与部署

| 组件 | 要求 |
|------|------|
| **镜像** | `webagentloop/nextrouter:latest` |
| **本地数据库** | SQLite（Docker 必须挂载 `/data` 目录） |
| **远程数据库** | MySQL ≥ 5.7.8 或 PostgreSQL ≥ 9.6 |
| **容器引擎** | Docker / Docker Compose |
| **系统架构** | 仅 64 位（amd64 / arm64），不支持 32 位 |

> [!TIP]
> `latest` 是**滚动发布 tag**，仅在手动触发的多架构发布成功后才会移动。如需可复现部署和回滚，请固定到不可变 tag，例如 `webagentloop/nextrouter:latest-2026.07.16.1`。

> [!WARNING]
> 多机部署时**必须**设置 `SESSION_SECRET`（否则登录状态不一致）；共享 Redis **必须**设置 `CRYPTO_SECRET`（否则数据无法解密）。

📖 所有环境变量与部署方式，请见上游[环境变量](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables)与[安装](https://docs.newapi.pro/en/docs/installation)文档——它们同样适用于本 Fork。

| 环境变量 | 用途 |
| --- | --- |
| `SQL_DSN` | 主数据库连接串；未设置时使用 SQLite |
| `LOG_SQL_DSN` | 可选的独立日志数据库连接串 |
| `REDIS_CONN_STRING` | Redis 连接串 |
| `SESSION_SECRET` | 持久保存的鉴权密钥，所有节点必须一致 |
| `CRYPTO_SECRET` | 默认使用 `SESSION_SECRET`；共享 Redis 的节点必须使用相同的有效值 |
| `SESSION_COOKIE_SECURE` | HTTPS 控制台设为 `true`，启用 Secure 刷新 Cookie 和严格的刷新／退出来源校验 |
| `SESSION_COOKIE_TRUSTED_URL` | Secure 模式必填：以逗号分隔的精确 HTTPS Origin，不含路径或通配符；本地 HTTP 模式不设置 |
| `TRUSTED_PROXIES` | 可信反向代理 IP/CIDR，或 `none`；按实际网络显式配置 |

完整配置见[环境变量示例](./.env.example)、[环境变量文档](https://docs.newapi.ai/zh/docs/installation/config-maintenance/environment-variables)和[鉴权与登录会话说明](./docs/authentication.md)。容器变量应通过 Compose 的 `environment` 或 `env_file` 注入；只复制 `.env.example` 不会自动将变量传入容器。

正式部署时使用 HTTPS，并配置反向代理支持流式响应与 WebSocket 升级。持久化并备份数据库和挂载数据。多节点必须共用主数据库和鉴权密钥；独立 Redis 或内存限流器会按节点分别计数。不同拓扑下的会话传播行为见鉴权文档。

从[发布页](https://github.com/QuantumNous/new-api/releases)选择明确的镜像版本，阅读升级说明并先备份再升级。`latest` 会随发布构建变化；已有实例应按实际版本评估迁移与兼容性。

<a id="development"></a>

## 开发与扩展

上游文档涵盖了完整功能、API 参考与配置，并适用于 NextRouter：

| 分类 | 链接 |
|------|------|
| 🚀 部署指南 | [安装文档](https://docs.newapi.pro/en/docs/installation) |
| ⚙️ 环境配置 | [环境变量](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) |
| 📡 API 文档 | [API 参考](https://docs.newapi.pro/en/docs/api) |
| ❓ 常见问题 | [FAQ](https://docs.newapi.pro/en/docs/support/faq) |

---

## 🔧 维护：如何跟踪上游

NextRouter 维护长期分支 `nextrouter`，持续合并 `upstream/main`。Fork 独有功能在 feature 分支（如 `feat/frontend-agent-loop`）开发后合并进 `nextrouter`。

当合并 fork-only 分支时，必须更新[相比上游的改进](#-nextrouter-相比上游的改进)章节。确切差异始终可由以下命令推导：

```bash
git log --oneline --no-merges upstream/main..HEAD
```

完整的多语言更新清单见 `AGENTS.md` → *Fork Documentation Maintenance*。
后端使用 Go 和 Gin；控制台使用 React 19、TypeScript、Rsbuild、TanStack 与 Tailwind CSS 4。前端依赖和脚本使用 Bun；Go 语言基线见 [go.mod](./go.mod)，容器构建工具链见 [Dockerfile](./Dockerfile)。

后端会嵌入 `web/dist`，首次启动前先构建前端：

```bash
# 仓库根目录
cd web
bun install --frozen-lockfile
bun run build
cd ..
go run .
```

在另一个终端启动前端开发服务器：

```bash
cd web
bun run dev -- --port 5173
```

访问 [http://localhost:5173](http://localhost:5173)，开发服务器会将 API 请求代理到 3000 端口的后端。需要容器化开发后端时，参阅 [docker-compose.dev.yml](./docker-compose.dev.yml) 和 [makefile](./makefile) 中的 `make dev`。

| 目录 | 职责 |
| --- | --- |
| `router/`、`middleware/`、`controller/` | HTTP 路由、访问校验与 API 处理 |
| `relay/` | 上游适配与请求调度 |
| `service/`、`model/` | 业务逻辑与持久化 |
| [relaykit/](./relaykit/README.md) | 可独立构建的协议 DTO 与转换 Go 模块 |
| [plugins/tasks/](./plugins/tasks/) | JavaScript 任务插件；编写方式与宿主边界见 [Task Plugin API v1](./pluginkit/v1.md) |
| `web/` | Web 控制台，参阅[前端开发约定](./web/AGENTS.md) |
| [electron/](./electron/README.md) | 桌面封装与打包 |

贡献前请阅读 [AGENTS.md](./AGENTS.md)。按改动范围执行检查：Go 模块使用 `make test`；前端在 `web/` 下运行 `bun check -b`、`bun run lint`、`bun run test` 和 `bun run build`。修改 RelayKit 后还必须在 `relaykit/` 下执行 `GOWORK=off go build ./...`。

<a id="documentation"></a>

## 文档与社区

| 资源 | 入口 |
| --- | --- |
| 官方文档 | [使用指南](https://docs.newapi.ai/zh/docs) · [安装部署](https://docs.newapi.ai/zh/docs/installation) · [API 参考](https://docs.newapi.ai/zh/docs/api) |
| 项目导读 | [DeepWiki](https://deepwiki.com/QuantumNous/new-api) |
| 使用问题与交流 | [常见问题](https://docs.newapi.ai/zh/docs/support/faq) · [社区渠道](https://docs.newapi.ai/zh/docs/support/community-interaction) |
| 缺陷与功能建议 | [GitHub Issues](https://github.com/QuantumNous/new-api/issues) |
| 安全漏洞 | 按[安全政策](./.github/SECURITY.md)进行私下报告 |

反馈问题时请附上版本、部署方式、复现步骤及脱敏日志。欢迎贡献文档、翻译、渠道适配和有针对性的回归测试。

---

## 🤝 贡献

欢迎贡献！提交涉及 fork-only 功能的 PR 时：

1. 更新**全部**语言 README（`README.md`、`README.zh_CN.md`、`README.zh_TW.md`、`README.fr.md`、`README.ja.md`）中的 `<!-- FORK-DELTA -->` 区块——结构一致，仅语言不同。
2. 更新每个区块头部的 `Last verified` 日期。
3. 保留所有 new-api / QuantumNous 署名、上游链接与 AGPLv3 Section 7 声明。
| 项目 | 说明 |
|------|------|
| [One API](https://github.com/songquanpeng/one-api) | 原版项目基础 |
| [Midjourney-Proxy](https://github.com/novicezk/midjourney-proxy) | Midjourney 接口支持 |

### 配套工具

| 项目 | 说明 |
|------|------|
| [new-api-key-tool](https://github.com/Calcium-Ion/new-api-key-tool) | Key 额度查询工具 |
| [new-api-horizon](https://github.com/Calcium-Ion/new-api-horizon) | New API 高性能优化版 |

---

## 📜 许可证

本项目基于 [GNU Affero General Public License v3.0 (AGPLv3)](./LICENSE) 授权。

AGPLv3 Section 7 的附加条款适用（见 [`NOTICE`](./NOTICE)）。修改版**必须保留**署名声明 `Frontend design and development by New API contributors.`，置于相应的法律声明及用户界面中任何显眼的关于、法律、页脚或署名位置。

提供用户界面的修改版还必须保留指向原始项目的可见链接：<https://github.com/QuantumNous/new-api>。

本项目是基于 [One API](https://github.com/songquanpeng/one-api)（MIT License）的开源项目。

署名及依赖声明见 [NOTICE](./NOTICE) 和[第三方许可证](./THIRD-PARTY-LICENSES.md)。

---

## 🙏 致谢

NextRouter 构建于 **[new-api](https://github.com/QuantumNous/new-api)** 贡献者与 **[One API](https://github.com/songquanpeng/one-api)** 的工作之上，在此致谢。

<div align="center">

[![Star History Chart](https://api.star-history.com/svg?repos=WebAgentLoop/nextrouter&type=Date)](https://star-history.com/#WebAgentLoop/nextrouter&Date)

</div>

---

<div align="center">

<sub>构建于 [QuantumNous/new-api](https://github.com/QuantumNous/new-api) 之上 · Frontend design and development by New API contributors.</sub>

### 💖 感谢使用 New API

如果这个项目对你有帮助，欢迎给我们一个 ⭐️ Star！

**[官方文档](https://docs.newapi.ai/zh/docs)** • **[问题反馈](https://github.com/Calcium-Ion/new-api/issues)** • **[最新发布](https://github.com/Calcium-Ion/new-api/releases)**

<sub>Built with ❤️ by QuantumNous</sub>

</div>
