[🇬🇧 English](README.md) | [🇯🇵 日本語](README.ja.md)

# Training Scheduler

[![CI](https://github.com/yktsnet/training-scheduler/actions/workflows/ci.yml/badge.svg)](https://github.com/yktsnet/training-scheduler/actions/workflows/ci.yml)

新入社員の自律性を促すことを目的とした研修支援ツールです。「システムによる自動管理」と「手書き感覚のアナログ操作」を融合させ、ガチガチの進捗管理ではなく、新人の「主観的な手応え」をベースにメンターが静かに見守るためのアプリケーションです。

## Screenshots

`docker compose up --build` で同じ画面をローカルに再現できる（同梱のダミーデータを表示している）。

| ログイン | カリキュラム選択 |
|---|---|
| ![ログイン画面](src/animals.png) | ![カリキュラム選択画面](src/menu.png) |
| 絵文字のアニマルを選ぶだけで本人を識別する。パスワードもアカウント登録もなく、席で隣に座ったまま始められる | 研修メニューを一覧し、概要・想定日数・前提知識・習得スキルを見てから選ぶ。ロードマップには、この一覧と同じ順に並ぶ |

| 研修計画 | ダッシュボード |
|---|---|
| ![研修計画画面](src/plan.png) | ![ダッシュボード画面](src/overview.png) |
| メニューごとに日数分の行が並ぶ。カードをクリックして書き、外をクリックして保存する。何日目に何をやるかは本人が埋める。日報も同じ操作で1日1枚ずつ残す | 進捗を日数と「手応え」の2軸で並べる。遅れているかどうかを他人が判定するのではなく、本人が苦戦〜爆速の間で置いたスライダーとメモをメンターが眺める |

---

## Quick Start

### Docker（推奨）

```bash
docker compose up --build
```

http://localhost:5000 でアクセスできます。SQLite データは named volume `db-data` に永続化されます。

### ネイティブビルド

**Prerequisites**: [Go 1.25+](https://go.dev/), [Node.js 20+](https://nodejs.org/)

```bash
make build
DEMO_MODE=true ADMIN_PASSWORD=admin123 ./backend/training-app
```

- アプリ起動URL: http://localhost:5000
  - ※起動ポートは環境変数 `PORT` を指定することで変更可能です（例: `PORT=8080 ./backend/training-app`）。
- 管理者ログイン用の初期パスワード: `admin123`

---

## Overview

本ツールは、チーム内の信頼関係を前提とした小規模チーム向けの研修プランナーです。一般的なガントチャート型の厳格な進捗管理ツールとは異なり、新人の主体的な内省と、メンターのゆるやかな見守りをサポートすることに特化しています。

- **主体的プランニング**: システムは枠組みだけを提示し、具体的な計画は新人が自身の言葉で記述します。
- **内省の可視化**: 機械的な進捗率（％）の計算ではなく、本人の「主観的なズレ（手応え）」をマネージャと共有します。
- **非干渉の監視**: マネージャは新人の自律を妨げず、ダッシュボードから状況を静かに見守り、必要な時だけサポートに入ります。
- **ゆるやかな識別（アニマル・ログイン）**: パスワード等による厳格な認証ではなく、動物の絵文字を選ぶだけのシンプルなログインを採用。チーム内の信頼関係を前提とした、遊び心のあるアカウント管理です。1つのアニマルを使えるのは1人だけです。どれが誰のアニマルか分かるよう、登録時にイニシャル（例: "YT"）も入力します。

### Demo Mode (デモモード)

本アプリにはデモ用の「デモモード」が備わっています（デフォルト有効）。
- **データ自動リセット**: デモ公開時の改ざんを防ぐため、30分ごとにDBを初期ダミーデータ（🐶 ユーザー、計画、日報、進捗）へ自動復元します。
- **自動ログイン**: 初回アクセス時のアニマル選択をバイパスし、即座にダミー（🐶）として機能を体験できます。
- **環境設定による無効化**:
  実運用時は環境変数 `DEMO_MODE=false` および管理者ログイン用のパスワード `ADMIN_PASSWORD` を指定して起動します。
  ```bash
  DEMO_MODE=false ADMIN_PASSWORD=your_secure_password ./backend/training-app
  ```

### Admin & Mentor Operations (管理者・メンター機能)

- **研修メニューの編集**:
  - 管理者パネル（パスワード認証）から、研修メニューの追加・編集・削除が行えます（変更は `menu_config.json` に自動同期されます）。
- **進捗の確認（見守り）**:
  - ダッシュボード（Overview）には、使用中のアニマルが選んだ研修メニューごとに、開始日、進捗状況（手応え）、ステータスメモ、完了状態が表示されます。ほかの受講生を確認するには、🐾 ボタンでその人のアニマルに切り替えます。過去の日報は Daily Log タブで読めます。

---

## User Interface

### User (Animal Login)

- **役割**: アプリを利用する個人（新人・メンター）の識別。
- **項目**: `emoji` (🦁や🐰などのユニークな絵文字)、イニシャル（必須、1〜3文字。英字は大文字に変換される）。

### Menu (Curriculum)

- **役割**: 研修カリキュラムのマスターデータ（全ユーザー共通）。
- **項目**: 名称、目安日数、概要、参考URL。
- ※ `internal/database/menu_config.json` をマスターとして起動時に自動同期します。

### Plan (Training Plan)

- **役割**: 各メニューに対する具体的な学習計画。
- **項目**: `content` (自由記述のテキスト)、`user_id`。

### Report (Daily Log)

- **役割**: 日付単位の事実と内省の記録。
- **項目**: `date` (YYYY-MM-DD)、`content` (日報内容)、`user_id`。

### Progress (Status & Condition)

- **役割**: ダッシュボード表示用のメタ情報。
- **項目**: 開始日、目標日数、`offset_days` (主観ズレ値 1〜5)、ステータスメモ。

---

## Architecture

```mermaid
graph TD
    %% 1. 関係者を最上部にまとめて配置 (肩書きなしのグループ枠)
    subgraph Roles [" "]
        Admin["管理者"]
        Newcomer["新人 (アニマルログイン)"]
        Mentor["メンター (見守り手)"]
    end

    %% 2. 下部のデータライフサイクル (左から右への直感的な流れ)
    Menu["研修メニュー <br>(共通カリキュラム)"] --> Plan["① 個人の計画 <br>(自由記述の目標)"]
    Plan -->|日々の実行と振り返り| Report["② 日報 <br>(事実と内省の記録)"]
    Report -->|主観による自己評価| Progress["③ 手応え・ズレ <br>(1〜5 の自己評価)"]
    Progress -->|メニューごとに表示| Dashboard["④ ダッシュボード <br>(Overview)"]

    %% 3. 関係者からデータフローへのアプローチ (上から下への矢印)
    Admin -->|カリキュラムの登録/編集| Menu
    
    Newcomer -->|研修項目を選択して計画化| Plan
    Newcomer -->|日々の出来事を記入| Report
    Newcomer -->|手応えを評価| Progress
    
    Mentor -->|ダッシュボードで各自の状況を確認| Dashboard
```

---

## Tech Stack

| Layer | Technology | Reason |
|---|---|---|
| **Frontend** | Vue 3, Vite, Vue Router | リアクティブなUI構築と、シングルページアプリケーション（SPA）のルーティングをシンプルに統合するため。 |
| **Backend** | Go (Gin), GORM | 高パフォーマンスかつ静的なGoの型安全性を活かし、Web APIを軽量かつ高速に提供するため。 |
| **Database** | SQLite (Pure Go driver) | 外部データベースサーバーの設定や運用管理コストをゼロにし、単一ファイルのみで動作を完結させるため。 |
| **Embedding** | go:embed | フロントエンドのビルド資産（HTML/JS/CSS）をGoのバイナリ自体に埋め込み、単一バイナリだけで配布・起動できるようにするため。 |
| **Container** | Docker, Docker Compose | マルチステージビルドで軽量な本番イメージを生成し、`docker compose up` だけで起動できるようにするため。 |

---

## Design Decisions

- **アニマルログイン（ゆるやかな識別）**: 
  パスワードによる厳格な認証をあえて排し、動物の絵文字を選ぶだけのカジュアルなアカウント管理を採用しています。これはチーム内の信頼関係を前提に、誰がどの作業をしているかを気楽に共有するための設計です。
- **SQLite + JSONのハイブリッド同期**:
  管理画面からの編集はSQLiteへ直接書き込まれますが、開発環境やデプロイ時の整合性を担保するため、同時に `menu_config.json` にも書き出されます。これにより、メニュー設定がGit管理可能になります。
- **デモモードでの動的日付 Seeder**:
  デモ起動時に日付を `現在日時 - 3日` などと相対計算し、日報や進捗が常に「直近数日間」のものとしてリアルに再現されるように設計しています。

---

## Scope

### In Scope
- 各自のアニマル（絵文字）とイニシャル（例: "YT"）による簡易ログイン
- 研修カリキュラムに応じた学習計画（Plan）の作成と自己編集
- 1日単位のシンプルな日報（Daily Log）入力
- 新人の主観的なズレ（手応え 1〜5）とメモを共有するダッシュボード（Overview）
- 管理者画面からの研修メニューのCRUD操作およびJSONファイルの自動保存

### Out of Scope
- パスワードを用いた一般ユーザー認証（アニマルログインのみ）
- メンターや管理者による一般ユーザーデータの直接編集（読み取りのみ可）

API が約束する振る舞いとそれを守るテストは [Guarantees](docs/guarantees.md)（英語）にまとめている。この一覧は、テストの直前の `Guarantee:` コメントから書き出している。

---

## Deploy

自前のサーバーへ配信する場合は `.github/workflows/deploy.yml` を使う。Linux amd64 の単一バイナリをビルドし、Tailscale 経由で SSH して差し替え、systemd サービスを再起動する。フロントエンドは Go バイナリに埋め込まれているため、置くファイルはこの1つだけでよい。

Actions タブから手動で実行する。必要な secrets は次のとおり。

| Secret | 用途 |
|---|---|
| `TS_OAUTH_CLIENT_ID` / `TS_OAUTH_SECRET` | 配信先が属する tailnet への接続（`tag:ci`） |
| `DEPLOY_HOST` / `DEPLOY_USER` / `SSH_PRIVATE_KEY` | 配信先ホストへの SSH |

配置先・サービス名は workflow 冒頭の `env` で変える。配信先には `sudo systemctl restart` を許可した systemd ユニットを用意しておく。

---

## Development

### Local Run
開発用にフロントエンドとバックエンドをそれぞれホットリロード有効で起動します。

```bash
# 初回のみ: go:embed 用のスタブ作成
make dev-dist

# ターミナル1: バックエンド (port 5000)
make dev-back

# ターミナル2: フロントエンド (port 5173, HMR有効)
make dev-front
```

### Running Tests

```bash
make test
```

外部依存なし（in-memory SQLite）。Go の標準ライブラリのみで動作します。

## How this was built

設計（対話型 AI）・実装（自律型 AI）・検証（人間のマージ）を分離した Issue 駆動で開発している。実装は Issue ファイルを起点に AI エージェントが行い、危険な操作は運用ルールではなく設定で遮断する。進め方は [sdlc-kit](https://github.com/yktsnet/sdlc-kit) に、危険な操作を止めるフックと設定は [dotfiles-public](https://github.com/yktsnet/dotfiles-public) に、過程は本リポジトリの Issue と PR に残している。
