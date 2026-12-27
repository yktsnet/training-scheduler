# CLAUDE.md

## Commands

- Start with Docker: `docker compose up --build` (:5000; SQLite persists in a named volume)
- Build (single binary with the frontend embedded): `make build`
- Test: `make test` (in-memory SQLite, no external dependencies)
- Development: `make dev-dist` (stub, first time only) → `make dev-back` (:5000) / `make dev-front` (:5173 HMR)

## Architecture essentials

- A single Go binary. The frontend build assets are bundled with `go:embed` (`backend/dist`).
- The original of the training menus is `backend/internal/database/menu_config.json`. It is synced to the DB at startup, and edits in the admin screen are written back to this JSON. The DB file is generated.
- The DB is SQLite (pure Go driver).

## Conventions

### Go (backend)

- Model fields are PascalCase on the Go side and snake_case in JSON tags (e.g. `OffsetDays float64 json:"offset_days"`). Declare GORM constraints with tags.
- For non-obvious constraints such as compound uniqueness, write the intent in a comment right above the field (e.g. `uniqueIndex:idx_report_user_date` of Report).
- Tests are `*_test.go` in the same package. Put shared setup in `testutil_test.go` and use in-memory SQLite (no external dependencies).

### Vue (frontend)

- Screens are `src/views/{Name}View.vue`; reusable parts go in `src/components/` in PascalCase.
- Routing is gathered in `src/router/index.js`.
- Receive the snake_case of API responses as is (matching the JSON tags of the backend).

## Guarantees

The promises of the HTTP endpoints that `backend/` exposes under `/api` (behavior observable from outside as status codes, response contents, and results left in the DB) are written as `// Guarantee: <one English sentence>` right before the test that holds them. The screens and appearance of the frontend, operations checked by hand, the build check of the frontend, the internal implementation of handlers such as how the admin token is made, and the serving of static files are not guarantees.

- Before adding, changing or removing a guarantee, put the English sentence and its Japanese translation in the issue's 保証 section and get the user's approval
- After editing the comments, regenerate `docs/guarantees.md` with `python3 .claude/scripts/guarantees.py list --write`. Do not edit it by hand
- Before committing, run `python3 .claude/scripts/guarantees.py changed` and ask the user about any existing guarantee it reports that was not approved

## 検証手段

- backend: `make test`
- frontend: `cd frontend && npm ci && npm run build` (a successful build = a static check of types/references)
