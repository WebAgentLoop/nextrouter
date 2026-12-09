<div align="center">

![new-api](/web/public/logo.png)

# NextRouter

🍥 **[new-api](https://github.com/QuantumNous/new-api) を基盤とするインテリジェント LLM ゲートウェイ — 統一 API、ゲートウェイ対応 Agent、多言語のモデル情報**

<p align="center">
  <a href="./README.zh_CN.md">简体中文</a> |
  <a href="./README.zh_TW.md">繁體中文</a> |
  <a href="./README.md">English</a> |
  <a href="./README.fr.md">Français</a> |
  <strong>日本語</strong>
</p>

<p align="center">
  <a href="./LICENSE">
    <img src="https://img.shields.io/badge/license-AGPLv3-brightgreen" alt="license">
  </a><!--
  --><a href="https://hub.docker.com/r/webagentloop/nextrouter">
    <img src="https://img.shields.io/badge/docker-webagentloop%2Fnextrouter-blue" alt="docker">
  </a><!--
  --><a href="https://github.com/QuantumNous/new-api">
    <img src="https://img.shields.io/badge/fork%20of-QuantumNous%2Fnew--api-orange" alt="QuantumNous/new-api の fork">
  </a>
</p>

<p align="center">
  <a href="#-nextrouter-とは">概要</a> •
  <a href="#-nextrouter-の新機能">新機能</a> •
  <a href="#-クイックスタート">クイックスタート</a> •
  <a href="#capabilities">主な機能</a> •
  <a href="#deployment">デプロイ</a> •
  <a href="#development">開発</a> •
  <a href="#documentation">ドキュメント</a> •
  <a href="#-メンテナンス上流の追跡">メンテナンス</a> •
  <a href="#-ライセンス">ライセンス</a>
</p>

</div>

> 🔄 **ローリングアップデート、上流を追跡。** NextRouter は [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) の `main` を継続的にマージします。ローリングイメージタグ **`latest`** は直近の成功したリリース（上流 + fork の変更）を指します — `docker pull` で最新を維持し、再現可能なデプロイにはバージョン付きタグで固定してください。

---

## 📝 プロジェクト説明

New API は、アプリケーション、Agent、チーム向けのセルフホスト型 AI ゲートウェイです。各社のモデルサービスを共通の入口に接続し、ルーティング、アクセス権、使用量、コストを一つの管理画面で扱えます。

チーム内で許可済みのモデルを共有する、クライアントの再設定を減らしてプロバイダーを切り替える、複数モデルを扱うプライベートサービスを構築するといった用途に使えます。OpenAI、Anthropic、Google Gemini、Azure OpenAI、AWS Bedrock、Vertex AI、DeepSeek、Qwen などに対応しています。

> [!IMPORTANT]
> - 本プロジェクトは、合法的に許可された AI API ゲートウェイ、組織レベルの認証、マルチモデル管理、利用量分析、コスト管理、プライベートデプロイのシナリオのみを対象としています。
> - ユーザーは、上流の API キー、アカウント、モデルサービス、インターフェース権限を合法的に取得し、上流のサービス利用規約および適用される法律法規を遵守する必要があります。
> - 生成 AI サービスを公衆に提供する場合、ユーザーは適用される規制要件を遵守し、管轄区域で求められる届出、ライセンス、コンテンツセキュリティ、本人確認、ログ保持、税務、上流認可などのすべての義務を履行してください。

<!-- -->

> [!WARNING]
> 本プロジェクトを公衆向け生成 AI サービスまたは API 再販サービスとして運営する場合、ユーザーは届出、コンテンツセキュリティ、本人確認、ログ保持、税務、決済、上流認可などの必要なコンプライアンス義務を先に完了してください。

---

## 🧭 NextRouter とは

**NextRouter** はインテリジェント LLM ゲートウェイであり、[`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) のコミュニティ Fork として上流の `main` を継続的に追跡します。new-api が提供するすべての機能—統一 API の背後での 40 以上の上流 AI プロバイダー（OpenAI、Claude、Gemini、Azure、AWS Bedrock など）の集約、ユーザー管理、課金、レート制限、管理ダッシュボード—を維持しながら、ゲートウェイの知識をモデル支援ワークフローへ接続します。ブラウザ側 Agent は、ゲートウェイが公開するモデルと管理者が整備したドキュメントを参照し、モデル、エンドポイント、導入方法に関する質問に回答できます。また管理者は LLM を使い、動的なモデル説明とドキュメントの翻訳を生成して永続化できます（[新機能](#-nextrouter-の新機能) を参照）。

完全な機能セット、モデルサポート、API 形式、設定については、**上流ドキュメント**を参照してください：<https://docs.newapi.pro/en/docs>。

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
    <img src="./docs/images/aliyun.png" alt="Alibaba Cloud" height="80" />
  </a><!--
  --><a href="https://io.net/" target="_blank">
    <img src="./docs/images/io-net.png" alt="IO.NET" height="80" />
  </a>
</p>

---

## 🌓 本 Fork について・上流との関係

NextRouter は [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api)（AGPLv3）をベースにしており、これはさらに [One API](https://github.com/songquanpeng/one-api)（MIT）をベースとしています。本 Fork は次の通りです：

- 上流の `main` を継続的に追跡しています。Fork 固有の変更は自己完結しており、以下に列挙します。
- 現在の上流同期地点：`6e40d9a`（2026-12-04）。
- 自身の変更に責任を持ち、AGPLv3 第 7(c) 条に従って変更を明示します。
- **必須の帰属表示を保持します：** `Frontend design and development by New API contributors.`
- **オリジナルプロジェクトへの可視リンクを保持します：** <https://github.com/QuantumNous/new-api>

完全な条件は [ライセンス](#-ライセンス) と [`NOTICE`](./NOTICE) を参照してください。

---

<!-- FORK-DELTA: NextRouter changes vs upstream QuantumNous/new-api.
     Update after merging any fork-only branch.
     Completeness check: git log --oneline --no-merges upstream/main..HEAD
     Last verified: 2026-12-09 -->

## ✨ NextRouter の新機能

> 以下は上流との主な差分であり、すべてを網羅しているとは限りません。各リリースの完全な変更内容は [GitHub Releases](https://github.com/WebAgentLoop/nextrouter/releases) を、上流の機能については公式ドキュメントを参照してください。

### 🤖 ゲートウェイ対応ブラウザー Agent

新しい **Agent** サイドバーモジュール（`/agent`、*Profile → Sidebar modules* で切替可能）は、完全にブラウザ内で動作するエージェント会話ループを実装します。

- playground relay `/pg/chat/completions` を OpenAI function-calling 形式で再利用し、ビルトインのツールレジストリと**電卓**ツール（安全な式評価）を同梱。
- **ゲートウェイ知識ツールパック**：現在ゲートウェイが公開しているモデルを一覧化し、管理者が整備した Markdown ドキュメントを読み込むことで、Agent がモデル、エンドポイント、導入方法に関するプラットフォーム固有の質問へ回答できます。
- **拡張可能なツールパック**：管理者は組み込みのゲートウェイ知識と任意の Exa MCP Web 検索を有効化し、Agent のデフォルトモデル、グループ、システム指示を設定できます。
- 現在のゲートウェイ/実行時コンテキストをプロンプトへ自動追加し、ゲートウェイ知識とリアルタイム Web 検索の開始候補を表示します。入力コントロールではツール選択と会話のクリアが可能です。
- ツール呼び出しをストリーミング解析し、各アシスタントターンを折りたたみ可能な **Process** パネル付きの 1 枚のカードに集約。
- メッセージ操作：コピー / 再生成 / 編集（再送の有無を選択可） / 削除。
- 複数セッションの履歴を **IndexedDB** に永続化（最大 50 セッション）、リネーム / 切替 / 削除に対応。
- 反復回数の上限がツール呼び出しの無限ループを防止し、7 言語にローカライズ。

### ⚡ チャネル・Relay の強化

- **Force Stream**（チャネル設定）：ストリーミングのみをサポートする上流向けに、クライアントが非ストリーミングリクエストを送信した際、ゲートウェイが SSE ストリームをバッファリングして単一の非ストリーミング JSON レスポンスを返します（バックエンドのバッファリングロジック + ユニットテスト付き）。
- **Force Format / Force Stream** の切替が **Advanced Custom** チャネルでも利用可能になりました（以前は OpenAI チャネルのみ）。
- `/pg/chat/completions` が Advanced Custom の受信パスオプションとして追加されました。
- **非同期画像生成タスク**：OpenAI 互換の送信/照会ルートを提供し、必要に応じて非同期リクエストを同期画像対応チャネルへ送る機能対応ルーティングを行い、フォールバック時も非同期リトライの制約を保持します。
- Claude 形式への変換では OpenAI ツール結果内の画像を保持し、上流プロトコルとの互換性のためにツール結果を正規化します。

### 🧩 モデル管理

- **ベンダー管理ダイアログ**：全モデルベンダーを一覧表示し、編集 / 削除 / 追加に対応（以前は作成のみ）、エラー時のリトライ付き。
- **エンドポイントテンプレートのマージ**：保存時にすべて置換ではなくマージするよう変更し、既存のエンドポイント JSON が不正な場合はマージ前に警告します。
- **設定可能なモデル広場の表示制御**：管理者は、有効なモデル設定（完全一致または名前ルール一致）があるモデルだけをカタログに表示でき、チャネルルーティングには影響しません。
- **Markdown モデルドキュメント**：管理者はモデルごとのガイドを整備でき、カタログに表示するとともにゲートウェイ対応 Agent から参照できます。
- **モデルコンテンツの永続翻訳**：管理者がモデル説明とドキュメントの LLM 翻訳を手動で開始し、翻訳、ソースハッシュ、状態、エラーを言語ごとに保存します。ソース言語/デフォルト言語の設定と古いコンテンツの検出にも対応します。

### 📊 パフォーマンス可観測性

- **Token 単位のキャッシュヒット率**：キャッシュ済み入力 Token と総入力 Token を記録し、モデル・グループ・時間帯ごとのキャッシュヒット率を算出して、モデルのパフォーマンスバッジと詳細画面に現在および直近のキャッシュ性能を表示します。

### 🧭 コンソール操作性と分析

- API キー名をキーテーブルから直接コピーできます。
- 利用ランキングで既存の期間に加えて全期間を選択できます。

### 💰 ウォレットと決済

- カスタム通貨（CUSTOM）モードと Waffo Pancake 決済プロバイダーのウォレット金額表示を修正。
- 基軸通貨単一元帳（`decimal(24,8)`）＋記号カスタマイズ——課金・残高・ログを基軸通貨で統一決済し、上流の quota 単位から完全に分岐。
- `BillingRate` 倍率を完全撤廃——基軸通貨は米ドル数値と等価（`money = quota / legacy QuotaPerUnit`）、記号のみカスタマイズ可能。

### 📦 リリースとデプロイ

- 手動リリースワークフローは amd64 / arm64 Docker イメージをネイティブにビルドして署名し、マルチアーキテクチャ manifest の成功後にのみ `latest` を更新します。
- 各リリースでは、チェックサム付きの Linux、macOS、Windows 向け amd64 / arm64 バイナリも、分類済みの変更、イメージ digest、ロールバックコマンドとともに GitHub Release で公開します。
- メンテナンス画面の更新チェッカーは上流だけでなく NextRouter のリリースを追跡します。
- オプションの Cloudflare Worker により、軽量なプロキシとしてデプロイできます。

<!-- /FORK-DELTA -->

---

### Docker Compose を使う（推奨）

```bash
# Fork をクローン
git clone https://github.com/WebAgentLoop/nextrouter.git
cd nextrouter

# docker-compose.yml の設定を編集
nano docker-compose.yml

# サービスを起動
docker-compose up -d
```

<details>
<summary><strong>Docker コマンドを使う</strong></summary>

```bash
# 最新イメージを取得
docker pull webagentloop/nextrouter:latest

# SQLite を使う場合（デフォルト）
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest

# MySQL を使う場合
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e SQL_DSN="root:123456@tcp(localhost:3306)/oneapi" \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

> **💡 ヒント：** `-v ./data:/data` はデータを現在のディレクトリの `data` フォルダに保存します。`-v /your/custom/path:/data` のように絶対パスも使用できます。

<a id="capabilities"></a>

## 主な機能

| 分野 | できること |
| --- | --- |
| モデル接続 | OpenAI Chat Completions、Responses、Anthropic Messages、Gemini に対応。上流が対応するストリーミング、ツール呼び出し、推論、マルチモーダル入力を利用可能 |
| ルーティング | モデル名のマッピング、チャネルの優先度と重み、再試行、チャネルアフィニティ、複数キーの管理 |
| 使用量とコスト | クォータ、サブスクリプション、使用ログ、キャッシュの課金、式による段階的な料金設定 |
| アクセス制御 | ユーザー、グループ、詳細な権限、API キーの制限。OAuth/OIDC、パスキー、二要素認証、ログインセッション管理 |
| 非同期タスク | JavaScript プラグインで画像・動画などのタスク API を拡張し、状態の確認と成果物の取得に対応 |
| Web 管理画面 | チャネルとモデルの設定、使用・監査ログの確認、Playground でのモデル検証。英語、簡体字中国語、繁体字中国語、フランス語、日本語、ロシア語、ベトナム語に対応 |

### プロトコルとエンドポイント

| インターフェース | 主なエンドポイント |
| --- | --- |
| OpenAI Chat / Responses | `POST /v1/chat/completions`、`POST /v1/responses` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini | `POST /v1beta/models/{model}:generateContent`、`POST /v1beta/models/{model}:streamGenerateContent` |
| Realtime / Responses WebSocket | `GET /v1/realtime`、`GET /v1/responses`（WebSocket アップグレード） |
| 画像 / 音声 | `/v1/images/generations`、`/v1/images/edits`、`/v1/audio/speech`、`/v1/audio/transcriptions`、`/v1/audio/translations` |
| 埋め込み / リランク | `POST /v1/embeddings`、`POST /v1/rerank` |
| タスクプラグイン | `POST /v1/tasks/{pluginKey}`、`GET /v1/tasks/{taskId}`、各プラグインが宣言するルート |

[RelayKit](./relaykit/README.md) は、上記 4 種類のテキストプロトコル間でリクエスト、レスポンス、ストリームを変換します。利用できる機能はチャネル、上流モデル、変換経路に依存し、固有のツールやフィールドを完全には変換できない場合があります。WebSocket も対応する上流とチャネル設定が必要です。

この README は現在のソースコードを説明しています。デプロイするバージョンのリリースノートも確認してください。

<a id="quick-start"></a>

## クイックスタート

### Docker でローカル実行

SQLite を使う単一インスタンスを、ローカルホスト限定で起動します。

```bash
mkdir -p data
docker run --name new-api -d --restart unless-stopped \
  -p 127.0.0.1:3000:3000 \
  -e TZ=Asia/Shanghai \
  -v "$(pwd)/data:/data" \
  calciumion/new-api:latest
```

[http://localhost:3000](http://localhost:3000) を開き、初期設定ウィザードで管理者アカウントを作成します。SQLite データベースはマウントした `data` ディレクトリに保存され、コンテナを置き換えても残ります。

### 最初のリクエスト

1. 上流の API キー、利用するモデル、グループを設定してチャネルを追加し、チャネルテストを実行します。
2. モデルの料金を設定し、ユーザーに利用可能なクォータまたは有効なサブスクリプションがあることを確認します。
3. 管理画面で、同じグループとモデルにアクセスできる API キーを作成します。
4. OpenAI 互換クライアントでは Base URL を `http://localhost:3000/v1` に設定し、**New API が発行したキー**を使います。

シェルの `NEW_API_KEY` にそのキーを設定し、アクセス可能なモデルを確認します。

```bash
curl --fail-with-body http://localhost:3000/v1/models \
  -H "Authorization: Bearer ${NEW_API_KEY}"
```

次に Responses を呼び出します。`your-enabled-model` は、このインターフェースに対応する有効なモデル名に置き換えてください。

```bash
curl --fail-with-body http://localhost:3000/v1/responses \
  -H "Authorization: Bearer ${NEW_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"model":"your-enabled-model","input":"Hello!"}'
```

<a id="deployment"></a>

## デプロイと運用

### Docker Compose

リポジトリの [Compose 設定](./docker-compose.yml) は、既定で **New API + PostgreSQL + Redis** を起動します。MySQL と独立した ClickHouse ログデータベースの設定例も含まれます。

```bash
git clone https://github.com/QuantumNous/new-api.git
cd new-api
```

起動前に `docker-compose.yml` を編集し、データベースと Redis のサービスおよび接続文字列にあるサンプルパスワードを変更します。永続的に使うランダムな `SESSION_SECRET` も設定してください（`openssl rand -hex 32` で生成可能）。HTTPS の管理画面には `SESSION_COOKIE_SECURE=true` を設定し、公開 HTTPS オリジンを `SESSION_COOKIE_TRUSTED_URL` に正確に指定します。

```bash
docker compose up -d
docker compose logs -f new-api
```

### ストレージと設定

| コンポーネント | 選択肢 |
| --- | --- |
| メインデータベース | SQLite、MySQL ≥ 5.7.8、PostgreSQL ≥ 9.6 |
| 独立したログデータベース | `LOG_SQL_DSN` で設定。ClickHouse にも対応 |
| キャッシュ | 任意の Redis とメモリキャッシュ。ノード間でレート制限を共有する場合は Redis を共有 |
| コンテナのプラットフォーム | Linux amd64 / arm64 |

デプロイ完了後、`http://localhost:3000` にアクセスして利用を開始します。

### new-api（上流）からの移行

`calciumion/new-api` をお使いですか？NextRouter への移行には **データ移行は一切不要** です——変更するのはイメージ名だけです：

| 項目                     | new-api（上流）                   | nextrouter（Fork）               | 影響                   |
| ------------------------ | --------------------------------- | -------------------------------- | ---------------------- |
| **Docker イメージ**      | `calciumion/new-api:latest`       | `webagentloop/nextrouter:latest` | ✅ 唯一の変更点         |
| **データボリューム**     | `./data:/data`（またはカスタム）  | `./data:/data`（またはカスタム） | ✅ 変更なし             |
| **SQLite ファイル**      | `one-api.db`                      | `one-api.db`                     | ✅ 変更なし             |
| **ポート**               | `3000`                            | `3000`                           | ✅ 変更なし             |
| **環境変数**             | `SQL_DSN`、`REDIS_CONN_STRING` 等 | 同一の変数セット                 | ✅ 変更なし             |
| **リモートデータベース** | MySQL / PostgreSQL                | MySQL / PostgreSQL               | ✅ 変更なし、データ保持 |

```bash
# 古いコンテナを停止
docker stop new-api && docker rm new-api

# 同じボリュームと環境で起動
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

Docker Compose を使用している場合は、`image: calciumion/new-api` を `image: webagentloop/nextrouter:latest` に変更し、`docker compose up -d` を実行してください。GORM が初回起動時にスキーマ変更を自動適用します——SQLite、MySQL、PostgreSQL のデータはそのまま保持されます。

---

## 📦 イメージとデプロイ

| コンポーネント | 要件 |
|------|------|
| **イメージ** | `webagentloop/nextrouter:latest` |
| **ローカルデータベース** | SQLite（Docker は `/data` ディレクトリをマウント必須） |
| **リモートデータベース** | MySQL ≥ 5.7.8 または PostgreSQL ≥ 9.6 |
| **コンテナエンジン** | Docker / Docker Compose |
| **アーキテクチャ** | 64 ビットのみ（amd64 / arm64）、32 ビットは非対応 |

> [!TIP]
> `latest` は、手動で開始したマルチアーキテクチャリリースが成功した場合にのみ移動する**ローリングリリースタグ**です。再現可能なデプロイとロールバックには、`webagentloop/nextrouter:latest-2026.07.16.1` のような不変タグで固定してください。

> [!WARNING]
> マルチマシンデプロイでは `SESSION_SECRET` を**必ず**設定してください（そうしないとログイン状態が不整合になります）。共有 Redis では `CRYPTO_SECRET` を**必ず**設定してください（そうしないとデータを復号できません）。

📖 すべての環境変数とデプロイ方法については、上流の [環境変数](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) および [インストール](https://docs.newapi.pro/en/docs/installation) ガイドを参照してください—これらは本 Fork にも適用されます。
| 環境変数 | 用途 |
| --- | --- |
| `SQL_DSN` | メインデータベースへの接続。未設定なら SQLite |
| `LOG_SQL_DSN` | 任意の独立ログデータベースへの接続 |
| `REDIS_CONN_STRING` | Redis 接続文字列 |
| `SESSION_SECRET` | 永続的な認証用シークレット。全ノードで同じ値を使用 |
| `CRYPTO_SECRET` | 既定は `SESSION_SECRET`。Redis を共有するノードは同じ実効値を使用 |
| `SESSION_COOKIE_SECURE` | HTTPS の管理画面では `true`。Secure な更新用 Cookie と、更新・ログアウト時の厳格なオリジン検証を有効化 |
| `SESSION_COOKIE_TRUSTED_URL` | Secure モードでは必須。パスやワイルドカードを含まない正確な HTTPS オリジンをカンマ区切りで指定。ローカル HTTP では未設定にする |
| `TRUSTED_PROXIES` | 信頼するリバースプロキシの IP/CIDR、または `none`。実際のネットワークに合わせて明示的に設定 |

詳細は[環境変数の例](./.env.example)、[環境変数リファレンス](https://docs.newapi.ai/ja/docs/installation/config-maintenance/environment-variables)、[認証とセッションの説明](./docs/authentication.md)を参照してください。コンテナの変数は Compose の `environment` または `env_file` で渡します。`.env.example` のコピーだけではコンテナに反映されません。

本番環境では HTTPS を使い、リバースプロキシでストリーミングと WebSocket アップグレードを有効にします。データベースとマウントデータを永続化し、バックアップしてください。複数ノードはメインデータベースと認証シークレットを共有します。独立した Redis やメモリ内のレート制限はノードごとに計数します。構成別のセッション伝播については認証の説明を参照してください。

[リリース一覧](https://github.com/QuantumNous/new-api/releases)からイメージのバージョンを固定し、更新内容を読んでバックアップしてからアップグレードしてください。`latest` は公開ビルドに応じて変わります。既存環境の移行と互換性は、利用中のバージョンに応じて確認してください。

<a id="development"></a>

## 開発と拡張

上流ドキュメントは完全な機能セット、API リファレンス、設定を網羅しており、NextRouter にも適用されます：

| カテゴリ | リンク |
|------|------|
| 🚀 デプロイガイド | [インストール](https://docs.newapi.pro/en/docs/installation) |
| ⚙️ 環境設定 | [環境変数](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) |
| 📡 API ドキュメント | [API リファレンス](https://docs.newapi.pro/en/docs/api) |
| ❓ FAQ | [FAQ](https://docs.newapi.pro/en/docs/support/faq) |

---

## 🔧 メンテナンス：上流の追跡

NextRouter は `upstream/main` を継続的にマージする長期ブランチ `nextrouter` を維持します。Fork 固有の機能は feature ブランチ（例：`feat/frontend-agent-loop`）で開発され、`nextrouter` にマージされます。

Fork 専用ブランチをマージする際、[新機能](#-nextrouter-の新機能) セクションを更新する必要があります。正確な差分は常に以下から導出できます：

```bash
git log --oneline --no-merges upstream/main..HEAD
```

完全な多言語更新チェックリストは `AGENTS.md` → *Fork Documentation Maintenance* を参照してください。
バックエンドは Go と Gin、管理画面は React 19、TypeScript、Rsbuild、TanStack、Tailwind CSS 4 を使用します。フロントエンドの依存関係とスクリプトには Bun を使います。Go 言語の基準バージョンは [go.mod](./go.mod)、コンテナのビルドツールチェーンは [Dockerfile](./Dockerfile) を参照してください。

バックエンドは `web/dist` を埋め込むため、先にフロントエンドをビルドします。

```bash
# リポジトリのルート
cd web
bun install --frozen-lockfile
bun run build
cd ..
go run .
```

別のターミナルでフロントエンド開発サーバーを起動します。

```bash
cd web
bun run dev -- --port 5173
```

[http://localhost:5173](http://localhost:5173) を開きます。API リクエストはポート 3000 のバックエンドに転送されます。開発用バックエンドをコンテナで動かす場合は [docker-compose.dev.yml](./docker-compose.dev.yml) と [makefile](./makefile) の `make dev` を参照してください。

| 場所 | 役割 |
| --- | --- |
| `router/`、`middleware/`、`controller/` | HTTP ルート、アクセス検証、API ハンドラー |
| `relay/` | 上流アダプターとリクエストのルーティング |
| `service/`、`model/` | ビジネスロジックと永続化 |
| [relaykit/](./relaykit/README.md) | プロトコル DTO と変換を提供する、独立してビルド可能な Go モジュール |
| [plugins/tasks/](./plugins/tasks/) | JavaScript タスクプラグイン。作成方法とホストの境界は [Task Plugin API v1](./pluginkit/v1.md) を参照 |
| `web/` | Web 管理画面。[フロントエンドの規約](./web/AGENTS.md)を参照 |
| [electron/](./electron/README.md) | デスクトップアプリのラッパーとパッケージング |

貢献前に [AGENTS.md](./AGENTS.md) を確認してください。変更に応じて、Go モジュールは `make test`、フロントエンドは `web/` で `bun check -b`、`bun run lint`、`bun run test`、`bun run build` を実行します。RelayKit を変更した場合は、`relaykit/` で `GOWORK=off go build ./...` も実行してください。

<a id="documentation"></a>

## ドキュメントとコミュニティ

| リソース | リンク |
| --- | --- |
| 公式ドキュメント | [ガイド](https://docs.newapi.ai/ja/docs) · [インストール](https://docs.newapi.ai/ja/docs/installation) · [API リファレンス](https://docs.newapi.ai/ja/docs/api) |
| プロジェクトの解説 | [DeepWiki](https://deepwiki.com/QuantumNous/new-api) |
| 質問と交流 | [FAQ](https://docs.newapi.ai/ja/docs/support/faq) · [コミュニティ](https://docs.newapi.ai/ja/docs/support/community-interaction) |
| 不具合と機能提案 | [GitHub Issues](https://github.com/QuantumNous/new-api/issues) |
| 脆弱性 | [セキュリティポリシー](./.github/SECURITY.md)に従って非公開で報告 |

不具合の報告には、バージョン、デプロイ方法、再現手順、機密情報を除いたログを添えてください。ドキュメント、翻訳、プロバイダー連携、対象を絞った回帰テストへの貢献も歓迎します。

---

## 🤝 コントリビュート

コントリビューションを歓迎します！Fork 専用機能を追加・変更する PR を開く際は：

1. **すべて**の言語の README（`README.md`、`README.zh_CN.md`、`README.zh_TW.md`、`README.fr.md`、`README.ja.md`）の `<!-- FORK-DELTA -->` ブロックを更新してください—構造は同じで、言語のみ異なります。
2. 各ブロックの `Last verified` 日付を更新してください。
3. すべての new-api / QuantumNous の帰属、上流リンク、AGPLv3 Section 7 の通知を保持してください。
| プロジェクト | 説明 |
|------|------|
| [One API](https://github.com/songquanpeng/one-api) | オリジナルプロジェクトベース |
| [Midjourney-Proxy](https://github.com/novicezk/midjourney-proxy) | Midjourneyインターフェースサポート |

### 補助ツール

| プロジェクト | 説明 |
|------|------|
| [new-api-key-tool](https://github.com/Calcium-Ion/new-api-key-tool) | キー使用量クォータ照会ツール |
| [new-api-horizon](https://github.com/Calcium-Ion/new-api-horizon) | New API高性能最適化版 |

---

## 📜 ライセンス

本プロジェクトは [GNU Affero General Public License v3.0 (AGPLv3)](./LICENSE) の下でライセンスされています。

AGPLv3 Section 7 に基づく追加条項が適用されます（[`NOTICE`](./NOTICE) を参照）。修正版は、適切な法的通知およびユーザーインターフェースに表示される目立つ「について」、法的、フッター、帰属の各場所に、帰属表示 `Frontend design and development by New API contributors.` を**保持しなければなりません**。

ユーザーインターフェースを表示する修正版は、オリジナルプロジェクトへの可視リンクも保持しなければなりません：<https://github.com/QuantumNous/new-api>。

本プロジェクトは [One API](https://github.com/songquanpeng/one-api)（MIT License）をベースとしたオープンソースプロジェクトです。

著作者と依存関係の表示については [NOTICE](./NOTICE) と[サードパーティライセンス](./THIRD-PARTY-LICENSES.md)を参照してください。

---

## 🙏 謝辞

NextRouter は **[new-api](https://github.com/QuantumNous/new-api)** のコントリビューターと **[One API](https://github.com/songquanpeng/one-api)** の成果の上に構築されています。感謝いたします。

<div align="center">

[![Star History Chart](https://api.star-history.com/svg?repos=WebAgentLoop/nextrouter&type=Date)](https://star-history.com/#WebAgentLoop/nextrouter&Date)

</div>

---

<div align="center">

<sub>[QuantumNous/new-api](https://github.com/QuantumNous/new-api) 上に構築 · Frontend design and development by New API contributors.</sub>

### 💖 New APIをご利用いただきありがとうございます

このプロジェクトがあなたのお役に立てたなら、ぜひ ⭐️ スターをください！

**[公式ドキュメント](https://docs.newapi.ai/ja/docs)** • **[問題フィードバック](https://github.com/Calcium-Ion/new-api/issues)** • **[最新リリース](https://github.com/Calcium-Ion/new-api/releases)**

<sub>❤️ で構築された QuantumNous</sub>

</div>
