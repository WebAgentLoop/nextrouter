<div align="center">

![new-api](/web/public/logo.png)

# NextRouter

🍥 **基於 [new-api](https://github.com/QuantumNous/new-api) 的智慧 LLM 閘道 — 統一 API、閘道知識 Agent 與多語言模型內容**

<p align="center">
  <a href="./README.zh_CN.md">简体中文</a> |
  <strong>繁體中文</strong> |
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
  <a href="#-nextrouter-是什麼">關於</a> •
  <a href="#-nextrouter-相比上游的改進">改進</a> •
  <a href="#-快速開始">快速開始</a> •
  <a href="#capabilities">核心能力</a> •
  <a href="#deployment">部署維運</a> •
  <a href="#development">開發擴充</a> •
  <a href="#documentation">文件社群</a> •
  <a href="#-維護如何追蹤上游">維護</a> •
  <a href="#-授權條款">授權</a>
</p>

</div>

> 🔄 **滾動更新，緊隨上游。** NextRouter 持續合併 [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) 的 `main` 分支。滾動映像 tag **`latest`** 指向最近一次成功發布（上游 + fork 改動）——`docker pull` 即可保持最新；固定版本 tag 可實現可重現部署。

---

## 📝 項目說明

New API 是面向應用程式、Agent 和團隊的自託管 AI 閘道。將不同供應商的模型服務接入統一入口，在同一套控制台中管理渠道、存取權限、用量與成本。

你可以用它為團隊分配已授權的模型資源，在切換上游時減少用戶端改動，或建置自己的多模型服務。支援接入 OpenAI、Anthropic、Google Gemini、Azure OpenAI、AWS Bedrock、Vertex AI、DeepSeek、通義千問及其他相容服務。

> [!IMPORTANT]
> - 本專案僅面向合法授權的 AI API 閘道、組織內部鑑權、多模型管理、用量統計、成本核算和私有化部署場景。
> - 使用者必須合法取得上游 API Key、帳號、模型服務或介面權限，並遵守上游服務條款及適用法律法規。
> - 面向公眾提供生成式人工智慧服務時，使用者應遵守適用監管要求，並自行完成所在司法轄區要求的備案、許可、內容安全、實名核驗、日誌留存、稅務和上游授權等合規義務。

<!-- -->

> [!WARNING]
> 將本專案作為面向公眾的生成式 AI 服務或 API 轉售服務運營時，使用者應先完成備案、內容安全、實名、日誌留存、稅務、支付和上游授權等合規義務。

---

## 🧭 NextRouter 是什麼

**NextRouter** 是一個智慧 LLM 閘道，也是 [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) 的社群 Fork，持續追蹤上游 `main`。它保留了 new-api 的全部能力——在統一 API 後聚合 40+ 上游 AI 提供商（OpenAI、Claude、Gemini、Azure、AWS Bedrock 等），並配套使用者管理、計費、限流與管理後台——同時將閘道知識接入模型輔助工作流程。瀏覽器端 Agent 可以查詢閘道實際提供的模型與管理員維護的文件，回答有關模型、端點和接入方式的問題；管理員也可以呼叫 LLM 翻譯動態的模型描述與文件，並將譯文持久化（見[相比上游的改進](#-nextrouter-相比上游的改進)）。

完整功能、模型支援、API 格式與設定，請參閱**上游官方文件**：<https://docs.newapi.pro>。

<p align="center">
  <a href="https://www.cherry-ai.com/" target="_blank">
    <img src="./docs/images/cherry-studio.png" alt="Cherry Studio" height="80" />
  </a><!--
  --><a href="https://github.com/iOfficeAI/AionUi/" target="_blank">
    <img src="./docs/images/aionui.png" alt="Aion UI" height="80" />
  </a><!--
  --><a href="https://bda.pku.edu.cn/" target="_blank">
    <img src="./docs/images/pku.png" alt="北京大學" height="80" />
  </a><!--
  --><a href="https://www.aliyun.com/" target="_blank">
    <img src="./docs/images/aliyun.png" alt="阿里雲" height="80" />
  </a><!--
  --><a href="https://io.net/" target="_blank">
    <img src="./docs/images/io-net.png" alt="IO.NET" height="80" />
  </a>
</p>

---

## 🌱 關於本 Fork 與上游的關係

NextRouter **基於 [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api)**（AGPLv3），後者又基於 [One API](https://github.com/songquanpeng/one-api)（MIT）。本 Fork：

- 持續追蹤上游 `main`。Fork 獨有的改動自成一套，列於下方。
- 目前上游同步點：`6e40d9a`（2026-12-04）。
- 對自身修改負責，並依 AGPLv3 第 7(c) 條標註修改。
- **保留必要的署名聲明：** `Frontend design and development by New API contributors.`
- **保留指向原始專案的可見連結：** <https://github.com/QuantumNous/new-api>

完整條款見[授權條款](#-授權條款)與 [`NOTICE`](./NOTICE)。

---

<!-- FORK-DELTA: NextRouter changes vs upstream QuantumNous/new-api.
     Update after merging any fork-only branch.
     Completeness check: git log --oneline --no-merges upstream/main..HEAD
     Last verified: 2026-12-09 -->

## ✨ NextRouter 相比上游的改進

> 下方列出與上游的主要差異，但可能並不詳盡。每個已發布版本的完整變更請參見 [GitHub Releases](https://github.com/WebAgentLoop/nextrouter/releases)；上游既有功能請見官方文件。

### 🤖 閘道知識 Agent

新增 **Agent** 側邊欄模組（`/agent`，在「個人資料 → 側邊欄模組」開關），實作完全在瀏覽器端執行的 Agent 對話迴圈。

- 複用 playground relay `/pg/chat/completions`，採用 OpenAI function-calling 格式；內建工具登錄表與**計算機**工具（安全運算式求值）。
- **閘道知識工具包**：列出閘道目前實際提供的模型，並讀取管理員維護的 Markdown 文件，讓 Agent 能回答與本平台模型、端點和接入方式相關的問題。
- **可擴充工具包**：管理員可以啟用內建閘道知識和可選的 Exa MCP 網路搜尋，並設定 Agent 的預設模型、分組與系統指令。
- 自動將目前閘道/執行階段上下文附加至提示詞，並提供閘道知識與即時網路搜尋的起始入口；輸入控制支援選擇工具和清空對話。
- 串流解析 tool-call；將每個 AI 回合聚合成一張卡片，附可摺疊的 **Process** 過程面板。
- 訊息操作：複製 / 重新生成 / 編輯（可選擇是否重新提交） / 刪除。
- 多會話歷史持久化於 **IndexedDB**（最多 50 個會話），支援重新命名 / 切換 / 刪除。
- 迭代次數上限保護，防止工具呼叫死迴圈；7 語言在地化。

### ⚡ 通道與 Relay 增強

- **Force Stream** 通道設定：針對「只支援串流」的上游，當客戶端發非串流請求時，閘道緩衝 SSE 串流並回傳單一非串流 JSON 回應（含後端緩衝邏輯與單元測試）。
- **Force Format / Force Stream** 開關對**進階自訂（Advanced Custom）**通道開放（此前僅 OpenAI 通道）。
- `/pg/chat/completions` 作為進階自訂入站路徑選項。
- **非同步圖片生成任務**：提供 OpenAI 相容的提交/查詢路由，並透過能力感知調度，在需要時讓非同步請求使用支援同步圖片生成的通道，同時在回退過程中保留非同步重試約束。
- Claude 格式轉換會保留 OpenAI 工具結果中的圖片內容，並正規化工具結果載荷以相容上游協定。

### 🧩 模型管理

- **廠商（Vendor）管理對話框**：列出全部模型廠商，支援編輯 / 刪除 / 新增（此前僅能建立），含錯誤重試。
- **端點範本合併**：儲存時改為合併而非整體覆蓋；既有端點 JSON 非法時於合併前告警。
- **可設定的模型廣場可見性**：管理員可要求模型必須具備已啟用的模型設定（精確比對或名稱規則比對）才能顯示於目錄中，且不影響通道路由。
- **Markdown 模型文件**：管理員可以維護各模型的專屬指南，文件會顯示於模型目錄中，並可供閘道知識 Agent 查詢。
- **模型內容持久化翻譯**：管理員手動觸發 LLM 翻譯模型描述與文件；依語言持久化譯文、來源內容雜湊、狀態與錯誤，並支援設定來源語言/預設語言及過期內容偵測。

### 📊 效能可觀測性

- **Token 級快取命中率**：記錄快取命中的輸入 Token 與總輸入 Token，依模型、分組和時間區段計算快取命中率，並在模型效能徽章與效能詳情中顯示目前及近期快取表現。

### 🧭 控制台易用性與分析

- 可直接從 API Key 表格複製金鑰名稱。
- 用量排行榜在既有時間範圍之外新增全部時間維度。

### 💰 錢包與支付

- 修正自訂貨幣（CUSTOM）模式與 Waffo Pancake 支付方式的錢包金額顯示。
- 本位幣單軌帳本（`decimal(24,8)`）+ 符號自訂——計費、餘額與日誌統一以本位幣結算，徹底告別上游 quota 單位，完全分叉。
- 徹底移除 `BillingRate` 倍率——本位幣即美元數值（`money = quota / 老QuotaPerUnit`），僅符號可自訂。

### 📦 發布與部署

- 手動發布工作流程原生建構並簽署 amd64 / arm64 Docker 映像，僅在多架構 manifest 成功後才更新 `latest`。
- 每次發布也會在 GitHub Release 中提供附校驗和的 Linux、macOS、Windows amd64 / arm64 二進位檔，以及分類變更、映像 digest 和回滾指令。
- 維護頁面的更新檢查器追蹤 NextRouter Release，而非僅檢查上游 Release。
- 提供可選的 Cloudflare Worker，作為輕量代理部署方式。

<!-- /FORK-DELTA -->

---

<a id="capabilities"></a>

## 核心能力

| 方向 | 可以做什麼 |
| --- | --- |
| 模型接入 | 支援 OpenAI Chat Completions、Responses、Anthropic Messages 和 Gemini 協定，以及上游支援的串流輸出、工具呼叫、推理與多模態輸入 |
| 渠道調度 | 設定模型映射、渠道優先順序與權重、失敗重試、渠道親和性和多金鑰管理 |
| 用量與成本 | 管理額度、訂閱方案、用量日誌、快取計費，以及基於運算式的階梯定價 |
| 存取控制 | 管理使用者、群組、細粒度權限和 API Key 限制；支援 OAuth/OIDC、通行密鑰、兩步驟驗證與登入工作階段管理 |
| 非同步任務 | 透過 JavaScript 外掛擴充圖片、影片等任務 API，統一查詢任務狀態和取得產物 |
| Web 控制台 | 設定渠道與模型、查看用量和稽核日誌、在 Playground 中測試模型；支援簡體中文、繁體中文、英語、法語、日語、俄語和越南語 |

### 協定與介面

| 介面類型 | 常用入口 |
| --- | --- |
| OpenAI Chat / Responses | `POST /v1/chat/completions`、`POST /v1/responses` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini | `POST /v1beta/models/{model}:generateContent`、`POST /v1beta/models/{model}:streamGenerateContent` |
| Realtime / Responses WebSocket | `GET /v1/realtime`、`GET /v1/responses`（WebSocket 升級） |
| 圖片 / 音訊 | `/v1/images/generations`、`/v1/images/edits`、`/v1/audio/speech`、`/v1/audio/transcriptions`、`/v1/audio/translations` |
| 向量 / 重排 | `POST /v1/embeddings`、`POST /v1/rerank` |
| 任務外掛 | `POST /v1/tasks/{pluginKey}`、`GET /v1/tasks/{taskId}`，以及各外掛宣告的協定路由 |

[RelayKit](./relaykit/README.md) 提供上述四種文字協定之間的請求、回應和串流轉換。實際可用能力取決於渠道、上游模型和轉換路徑；協定特有的工具與欄位可能無法完整映射。WebSocket 同樣需要上游與渠道設定支援。

本 README 描述目前原始碼的能力，部署時請同時查看所選版本的發行說明。

<a id="quick-start"></a>

## 快速開始

### 使用 Docker 本機體驗

以下指令使用 SQLite 啟動單一執行個體，僅監聽本機連接埠：

```bash
mkdir -p data
docker run --name new-api -d --restart unless-stopped \
  -p 127.0.0.1:3000:3000 \
  -e TZ=Asia/Shanghai \
  -v "$(pwd)/data:/data" \
  calciumion/new-api:latest
```

開啟 [http://localhost:3000](http://localhost:3000)，依初始化精靈建立管理員帳號。SQLite 資料庫存放在掛載的 `data` 目錄中，更換容器後仍會保留。

### 發起第一次請求

1. 新增渠道，填寫上游 API Key、可用模型和所屬群組，執行渠道測試。
2. 設定模型價格，確保呼叫使用者有可用額度或有效訂閱。
3. 在控制台建立 API Key，確保它能存取對應群組和模型。
4. 對於 OpenAI 相容用戶端，將 Base URL 設為 `http://localhost:3000/v1`，金鑰使用 **New API 簽發的 Key**。

在終端機中將 `NEW_API_KEY` 環境變數設為該金鑰，查詢它可以存取的模型：

```bash
curl --fail-with-body http://localhost:3000/v1/models \
  -H "Authorization: Bearer ${NEW_API_KEY}"
```

然後呼叫 Responses，將 `your-enabled-model` 替換為已啟用且支援該介面的模型名稱：

```bash
curl --fail-with-body http://localhost:3000/v1/responses \
  -H "Authorization: Bearer ${NEW_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"model":"your-enabled-model","input":"Hello!"}'
```

<a id="deployment"></a>

## 部署與維運

### Docker Compose

儲存庫的 [Compose 設定](./docker-compose.yml) 預設啟動 **New API + PostgreSQL + Redis**，並提供 MySQL 和獨立 ClickHouse 日誌資料庫的設定範例。

```bash
# 複製本 Fork
git clone https://github.com/WebAgentLoop/nextrouter.git
cd nextrouter

# 編輯 docker-compose.yml 設定
nano docker-compose.yml

# 啟動服務
docker-compose up -d
```

<details>
<summary><strong>使用 Docker 指令</strong></summary>

```bash
# 拉取最新映像
docker pull webagentloop/nextrouter:latest

# 使用 SQLite（預設）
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

> **💡 提示：** `-v ./data:/data` 會將資料保存在目前目錄的 `data` 資料夾；也可使用絕對路徑，如 `-v /your/custom/path:/data`。

啟動前編輯 `docker-compose.yml`：同時替換資料庫、Redis 服務及對應連線字串中的範例密碼，並設定固定的隨機 `SESSION_SECRET`（可用 `openssl rand -hex 32` 產生）。透過 HTTPS 存取控制台時，設定 `SESSION_COOKIE_SECURE=true`，並在 `SESSION_COOKIE_TRUSTED_URL` 中填寫控制台對外的精確 HTTPS Origin。

```bash
docker compose up -d
docker compose logs -f new-api
```

### 儲存與設定

| 元件 | 可選方案 |
| --- | --- |
| 主資料庫 | SQLite、MySQL ≥ 5.7.8、PostgreSQL ≥ 9.6 |
| 獨立日誌資料庫 | 透過 `LOG_SQL_DSN` 設定，額外支援 ClickHouse |
| 快取 | 可選 Redis 與記憶體快取；多節點需要共享限流額度時使用共享 Redis |
| 容器平台 | Linux amd64 / arm64 |

部署完成後，造訪 `http://localhost:3000` 即可開始使用。

### 從 new-api（上游）遷移

正在使用 `calciumion/new-api`？切換到 NextRouter **無需資料遷移**——只需變更映像名稱：

| 項目            | new-api（上游）                   | nextrouter（本 Fork）            | 影響                 |
| --------------- | --------------------------------- | -------------------------------- | -------------------- |
| **Docker 映像** | `calciumion/new-api:latest`       | `webagentloop/nextrouter:latest` | ✅ 唯一需要改動的地方 |
| **資料卷**      | `./data:/data`（或自訂）          | `./data:/data`（或自訂）         | ✅ 不變               |
| **SQLite 檔案** | `one-api.db`                      | `one-api.db`                     | ✅ 不變               |
| **連接埠**      | `3000`                            | `3000`                           | ✅ 不變               |
| **環境變數**    | `SQL_DSN`、`REDIS_CONN_STRING` 等 | 同一套變數                       | ✅ 不變               |
| **遠端資料庫**  | MySQL / PostgreSQL                | MySQL / PostgreSQL               | ✅ 不變，資料保留     |

```bash
# 停掉舊容器
docker stop new-api && docker rm new-api

# 使用相同的磁碟區和環境啟動
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

使用 Docker Compose 的使用者只需將 `image: calciumion/new-api` 改為 `image: webagentloop/nextrouter:latest`，然後執行 `docker compose up -d`。GORM 在首次啟動時會自動套用任何 schema 變更——您的 SQLite、MySQL 或 PostgreSQL 資料將被完整保留。

---

## 📦 映像與部署

| 元件 | 要求 |
|------|------|
| **映像** | `webagentloop/nextrouter:latest` |
| **本地資料庫** | SQLite（Docker 必須掛載 `/data` 目錄） |
| **遠端資料庫** | MySQL ≥ 5.7.8 或 PostgreSQL ≥ 9.6 |
| **容器引擎** | Docker / Docker Compose |
| **系統架構** | 僅 64 位元（amd64 / arm64），不支援 32 位元 |

> [!TIP]
> `latest` 是**滾動發布 tag**，僅在手動觸發的多架構發布成功後才會移動。如需可重現部署和回滾，請固定到不可變 tag，例如 `webagentloop/nextrouter:latest-2026.07.16.1`。

> [!WARNING]
> 多機部署時**必須**設定 `SESSION_SECRET`（否則登入狀態不一致）；共享 Redis **必須**設定 `CRYPTO_SECRET`（否則資料無法解密）。

📖 所有環境變數與部署方式，請見上游[環境變數](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables)與[安裝](https://docs.newapi.pro/en/docs/installation)文件——它們同樣適用於本 Fork。

| 環境變數 | 用途 |
| --- | --- |
| `SQL_DSN` | 主資料庫連線字串；未設定時使用 SQLite |
| `LOG_SQL_DSN` | 可選的獨立日誌資料庫連線字串 |
| `REDIS_CONN_STRING` | Redis 連線字串 |
| `SESSION_SECRET` | 持久保存的驗證金鑰，所有節點必須一致 |
| `CRYPTO_SECRET` | 預設使用 `SESSION_SECRET`；共享 Redis 的節點必須使用相同的有效值 |
| `SESSION_COOKIE_SECURE` | HTTPS 控制台設為 `true`，啟用 Secure 更新 Cookie 和嚴格的更新／登出來源驗證 |
| `SESSION_COOKIE_TRUSTED_URL` | Secure 模式必填：以逗號分隔的精確 HTTPS Origin，不含路徑或萬用字元；本機 HTTP 模式不設定 |
| `TRUSTED_PROXIES` | 可信反向代理 IP/CIDR，或 `none`；依實際網路明確設定 |

完整設定見[環境變數範例](./.env.example)、[環境變數文件](https://docs.newapi.ai/zh/docs/installation/config-maintenance/environment-variables)和[驗證與登入工作階段說明](./docs/authentication.md)。容器變數應透過 Compose 的 `environment` 或 `env_file` 注入；只複製 `.env.example` 不會自動將變數傳入容器。

正式部署時使用 HTTPS，並設定反向代理支援串流回應與 WebSocket 升級。持久化並備份資料庫和掛載資料。多節點必須共用主資料庫和驗證金鑰；獨立 Redis 或記憶體限流器會按節點分別計數。不同拓撲下的工作階段傳播行為見驗證文件。

從[發行頁](https://github.com/QuantumNous/new-api/releases)選擇明確的映像版本，閱讀升級說明並先備份再升級。`latest` 會隨發行建置變動；既有執行個體應依實際版本評估遷移與相容性。

<a id="development"></a>

## 開發與擴充

上游文件涵蓋了完整功能、API 參考與設定，並適用於 NextRouter：

| 分類 | 連結 |
|------|------|
| 🚀 部署指南 | [安裝文件](https://docs.newapi.pro/en/docs/installation) |
| ⚙️ 環境設定 | [環境變數](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) |
| 📡 API 文件 | [API 參考](https://docs.newapi.pro/en/docs/api) |
| ❓ 常見問題 | [FAQ](https://docs.newapi.pro/en/docs/support/faq) |

---

## 🔧 維護：如何追蹤上游

NextRouter 維護長期分支 `nextrouter`，持續合併 `upstream/main`。Fork 獨有功能在 feature 分支（如 `feat/frontend-agent-loop`）開發後合併進 `nextrouter`。

當合併 fork-only 分支時，必須更新[相比上游的改進](#-nextrouter-相比上游的改進)章節。確切差異始終可由以下指令推導：

```bash
git log --oneline --no-merges upstream/main..HEAD
```

完整的多語言更新清單見 `AGENTS.md` → *Fork Documentation Maintenance*。
後端使用 Go 和 Gin；控制台使用 React 19、TypeScript、Rsbuild、TanStack 與 Tailwind CSS 4。前端相依套件和指令碼使用 Bun；Go 語言基線見 [go.mod](./go.mod)，容器建置工具鏈見 [Dockerfile](./Dockerfile)。

後端會嵌入 `web/dist`，首次啟動前先建置前端：

```bash
# 儲存庫根目錄
cd web
bun install --frozen-lockfile
bun run build
cd ..
go run .
```

在另一個終端機啟動前端開發伺服器：

```bash
cd web
bun run dev -- --port 5173
```

存取 [http://localhost:5173](http://localhost:5173)，開發伺服器會將 API 請求代理到 3000 連接埠的後端。需要容器化開發後端時，參閱 [docker-compose.dev.yml](./docker-compose.dev.yml) 和 [makefile](./makefile) 中的 `make dev`。

| 目錄 | 職責 |
| --- | --- |
| `router/`、`middleware/`、`controller/` | HTTP 路由、存取驗證與 API 處理 |
| `relay/` | 上游介接與請求調度 |
| `service/`、`model/` | 業務邏輯與持久化 |
| [relaykit/](./relaykit/README.md) | 可獨立建置的協定 DTO 與轉換 Go 模組 |
| [plugins/tasks/](./plugins/tasks/) | JavaScript 任務外掛；編寫方式與宿主邊界見 [Task Plugin API v1](./pluginkit/v1.md) |
| `web/` | Web 控制台，參閱[前端開發約定](./web/AGENTS.md) |
| [electron/](./electron/README.md) | 桌面封裝與打包 |

貢獻前請閱讀 [AGENTS.md](./AGENTS.md)。依改動範圍執行檢查：Go 模組使用 `make test`；前端在 `web/` 下執行 `bun check -b`、`bun run lint`、`bun run test` 和 `bun run build`。修改 RelayKit 後還必須在 `relaykit/` 下執行 `GOWORK=off go build ./...`。

<a id="documentation"></a>

## 文件與社群

| 資源 | 入口 |
| --- | --- |
| 官方文件 | [使用指南](https://docs.newapi.ai/zh/docs) · [安裝部署](https://docs.newapi.ai/zh/docs/installation) · [API 參考](https://docs.newapi.ai/zh/docs/api) |
| 專案導讀 | [DeepWiki](https://deepwiki.com/QuantumNous/new-api) |
| 使用問題與交流 | [常見問題](https://docs.newapi.ai/zh/docs/support/faq) · [社群管道](https://docs.newapi.ai/zh/docs/support/community-interaction) |
| 缺陷與功能建議 | [GitHub Issues](https://github.com/QuantumNous/new-api/issues) |
| 安全漏洞 | 依[安全政策](./.github/SECURITY.md)私下回報 |

回報問題時請附上版本、部署方式、重現步驟及去識別化日誌。歡迎貢獻文件、翻譯、渠道介接和有針對性的回歸測試。

---

## 🔗 相關項目

### 上游項目

| 項目 | 說明 |
|------|------|
| [One API](https://github.com/songquanpeng/one-api) | 原版項目基礎 |
| [Midjourney-Proxy](https://github.com/novicezk/midjourney-proxy) | Midjourney 接口支援 |

### 配套工具

| 項目 | 說明 |
|------|------|
| [new-api-key-tool](https://github.com/Calcium-Ion/new-api-key-tool) | Key 額度查詢工具 |
| [new-api-horizon](https://github.com/Calcium-Ion/new-api-horizon) | New API 高性能優化版 |

---

## 🤝 貢獻

歡迎貢獻！提交涉及 fork-only 功能的 PR 時：

1. 更新**全部**語言 README（`README.md`、`README.zh_CN.md`、`README.zh_TW.md`、`README.fr.md`、`README.ja.md`）中的 `<!-- FORK-DELTA -->` 區塊——結構一致，僅語言不同。
2. 更新每個區塊頭部的 `Last verified` 日期。
3. 保留所有 new-api / QuantumNous 署名、上游連結與 AGPLv3 Section 7 聲明。

---

## 📜 授權條款

本專案基於 [GNU Affero General Public License v3.0 (AGPLv3)](./LICENSE) 授權。

AGPLv3 Section 7 的附加條款適用（見 [`NOTICE`](./NOTICE)）。修改版本**必須保留**署名聲明 `Frontend design and development by New API contributors.`，置於相應的法律聲明及使用者介面中任何顯眼的關於、法律、頁尾或署名位置。

提供使用者介面的修改版本還必須保留指向原始專案的可見連結：<https://github.com/QuantumNous/new-api>。

本專案是基於 [One API](https://github.com/songquanpeng/one-api)（MIT License）的開源專案。

如果您所在的組織政策不允許使用 AGPLv3 許可的軟體，或您希望規避 AGPLv3 的開源義務，請發送郵件至：[support@quantumnous.com](mailto:support@quantumnous.com)

署名及相依套件聲明見 [NOTICE](./NOTICE) 和[第三方授權條款](./THIRD-PARTY-LICENSES.md)。

---

## 🙏 致謝

NextRouter 建構於 **[new-api](https://github.com/QuantumNous/new-api)** 貢獻者與 **[One API](https://github.com/songquanpeng/one-api)** 的工作之上，在此致謝。

---

## 🌟 Star History

<div align="center">

[![Star History Chart](https://api.star-history.com/svg?repos=WebAgentLoop/nextrouter&type=Date)](https://star-history.com/#WebAgentLoop/nextrouter&Date)

</div>

---

<div align="center">

<sub>建構於 [QuantumNous/new-api](https://github.com/QuantumNous/new-api) 之上 · Frontend design and development by New API contributors.</sub>

### 💖 感謝使用 New API

如果這個項目對你有幫助，歡迎給我們一個 ⭐️ Star！

**[官方文件](https://docs.newapi.ai/zh/docs)** • **[問題回饋](https://github.com/Calcium-Ion/new-api/issues)** • **[最新發布](https://github.com/Calcium-Ion/new-api/releases)**

<sub>Built with ❤️ by QuantumNous</sub>

</div>
