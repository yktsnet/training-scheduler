# CLAUDE.md

## コマンド

- Docker 起動: `docker compose up --build`（:5000、SQLite は named volume に永続化）
- ビルド（frontend embed 込み単一バイナリ）: `make build`
- テスト: `make test`（in-memory SQLite、外部依存なし）
- 開発: `make dev-dist`（初回スタブ）→ `make dev-back`（:5000）/ `make dev-front`（:5173 HMR）

## アーキテクチャの要点

- 単一 Go バイナリ。frontend のビルド資産を `go:embed`（`backend/dist`）で同梱する。
- 研修メニューの原本は `backend/internal/database/menu_config.json`。起動時に DB へ同期し、管理画面の編集はこの JSON へ書き戻す。DB ファイルは生成物。
- DB は SQLite（Pure Go ドライバ）。

## 規約

### Go (backend)

- モデルのフィールドは Go 側 PascalCase、JSON タグは snake_case（例: `OffsetDays float64 json:"offset_days"`）。GORM 制約はタグで宣言する。
- 複合ユニークなど非自明な制約はフィールド直上にコメントで意図を書く（例: Report の `uniqueIndex:idx_report_user_date`）。
- テストは同パッケージの `*_test.go`。共通セットアップは `testutil_test.go` に置き、in-memory SQLite を使う（外部依存なし）。

### Vue (frontend)

- 画面は `src/views/{Name}View.vue`、再利用部品は `src/components/` に PascalCase。
- ルーティングは `src/router/index.js` に集約。
- API レスポンスの snake_case をそのまま受ける（backend の JSON タグに一致させる）。

## 保証

`backend/` が `/api` 配下に公開する HTTP エンドポイントの約束（ステータスコード・レスポンスの中身・DB に残る結果として外から観測できる振る舞い）は、それを守るテストの直前に `// Guarantee: <英語の1文>` で書く。frontend の画面や見た目、手で確かめる操作、frontend のビルド検査、管理者トークンの作り方などハンドラ内部の実装、静的ファイルの配信は保証にしない。

- 保証を追加・変更・廃止する前に、Issue の保証節に英文と日本語訳を置き、user の承認を受ける
- コメントを直したら `python3 .claude/scripts/guarantees.py list --write` で `docs/guarantees.md` を書き出す。手では直さない
- commit の前に `python3 .claude/scripts/guarantees.py changed` を実行し、承認に無い既存の保証が出たら user に聞く

## 検証手段

- backend: `make test`
- frontend: `cd frontend && npm ci && npm run build`（ビルド成功＝型/参照の静的確認）
