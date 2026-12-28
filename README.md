[🇬🇧 English](README.md) | [🇯🇵 日本語](README.ja.md)

# Training Scheduler

[![CI](https://github.com/yktsnet/training-scheduler/actions/workflows/ci.yml/badge.svg)](https://github.com/yktsnet/training-scheduler/actions/workflows/ci.yml)

A training support tool that encourages new employees to work autonomously. It combines automated management by the system with hands-on input that feels like handwriting. Rather than tracking progress rigidly, it lets mentors quietly watch over new hires based on each one's **subjective sense of progress**.

## Screenshots

`docker compose up --build` reproduces the same screens locally, showing the bundled dummy data.

| Login | Curriculum selection |
|---|---|
| ![Login screen](src/animals.png) | ![Curriculum selection screen](src/menu.png) |
| Picking an animal emoji is all it takes to identify you. No password or account sign-up, so you can get started while sitting side by side | Choose from a list of training menus after reading each one's overview, estimated days, prerequisites, and skills gained. The roadmap lists them in the same order as this menu list |

| Training plan | Dashboard |
|---|---|
| ![Training plan screen](src/plan.png) | ![Dashboard screen](src/overview.png) |
| Each menu item gets one row per day. Click a card to write, and click outside it to save. The trainee fills in what to do on each day. Daily reports work the same way, one card per day | Progress on two axes: days and the trainee's own sense of it. Nobody else judges whether the trainee is behind. The mentor looks at the note and at the slider the trainee set between "struggling" and "flying" |

---

## Quick Start

### Docker (Recommended)

```bash
docker compose up --build
```

Open http://localhost:5000. SQLite data persists in the `db-data` named volume.

### Native Build

**Prerequisites**: [Go 1.25+](https://go.dev/), [Node.js 20+](https://nodejs.org/)

```bash
make build
DEMO_MODE=true ADMIN_PASSWORD=admin123 ./backend/training-app
```

- App URL: http://localhost:5000
  - To change the port, set the `PORT` environment variable (e.g., `PORT=8080 ./backend/training-app`).
- Initial password for admin login: `admin123`

---

## Overview

This is a training planner for small teams whose members trust each other. Unlike strict Gantt-chart-style progress trackers, it focuses on supporting new hires' proactive self-reflection and mentors' light-touch oversight.

- **Proactive Planning**: The system provides only the framework; new hires write their specific plans in their own words.
- **Visible Reflection**: Instead of calculating a mechanical completion percentage, the tool shares each person's "subjective sense of drift" (how the work feels to them) with the manager.
- **Non-intrusive Monitoring**: Managers don't get in the way of new hires' autonomy. They watch quietly from the dashboard and step in only when needed.
- **Loose Identification (Animal Login)**: Instead of strict password authentication, you log in just by picking an animal emoji. This playful approach to accounts assumes that team members trust each other. Each animal can be taken by only one user, and at registration you also enter an initial (e.g., "YT") so that others can tell whose animal it is.

### Demo Mode

The app has a "Demo Mode" for demonstrations (enabled by default).
- **Auto Data Reset**: To guard against tampering in public demos, the DB is automatically restored to the initial dummy data (🐶 user, plans, reports, progress) every 30 minutes.
- **Auto Login**: The first visit skips animal selection, so you can try the features right away as the dummy user (🐶).
- **Disabling via Environment Variables**:
  For production use, start with `DEMO_MODE=false` and specify the admin login password `ADMIN_PASSWORD`.
  ```bash
  DEMO_MODE=false ADMIN_PASSWORD=your_secure_password ./backend/training-app
  ```

### Admin & Mentor Operations

- **Editing Training Menus**:
  - Add, edit, and delete training menus from the admin panel (password-authenticated). Changes are automatically synced to `menu_config.json`.
- **Checking Progress (Oversight)**:
  - The Dashboard (Overview) shows, for the current animal, the start date, sense of progress, status note, and completion state of each selected training menu. To check another trainee, switch to their animal with the 🐾 button. Their past reports are on the Daily Log tab.

---

## User Interface

### User (Animal Login)

- **Role**: Identifies each person using the app (new hires, mentors).
- **Fields**: `emoji` (unique emoji like 🦁 or 🐰), initials (required, 1–3 characters; letters are converted to uppercase).

### Menu (Curriculum)

- **Role**: Master data for the training curriculum (shared by all users).
- **Fields**: Name, estimated days, overview, reference URL.
- `internal/database/menu_config.json` is the source of truth and is synced automatically at startup.

### Plan (Training Plan)

- **Role**: A concrete learning plan for each menu item.
- **Fields**: `content` (free-form text), `user_id`.

### Report (Daily Log)

- **Role**: Daily records of facts and reflections.
- **Fields**: `date` (YYYY-MM-DD), `content` (report content), `user_id`.

### Progress (Status & Condition)

- **Role**: Metadata shown on the dashboard.
- **Fields**: Start date, target days, `offset_days` (subjective drift value 1–5), status notes.

---

## Architecture

```mermaid
graph TD
    %% 1. Stakeholders at the top
    subgraph Roles [" "]
        Admin["Admin"]
        Newcomer["New Hire (Animal Login)"]
        Mentor["Mentor (Observer)"]
    end

    %% 2. Data lifecycle at the bottom (flows left to right)
    Menu["Training Menu <br>(Common Curriculum)"] --> Plan["① Individual Plan <br>(Free-form Goals)"]
    Plan -->|Daily execution and reflection| Report["② Daily Report <br>(Facts and Reflections)"]
    Report -->|Subjective self-assessment| Progress["③ Sense of Progress / Drift <br>(Self-assessment 1–5)"]
    Progress -->|Shown per menu item| Dashboard["④ Dashboard <br>(Overview)"]

    %% 3. How stakeholders act on the data flow (top-to-bottom arrows)
    Admin -->|Register/edit curriculum| Menu
    
    Newcomer -->|Select training items and plan| Plan
    Newcomer -->|Record daily events| Report
    Newcomer -->|Evaluate sense of progress| Progress
    
    Mentor -->|Check each trainee on the dashboard| Dashboard
```

---

## Tech Stack

| Layer | Technology | Reason |
|---|---|---|
| **Frontend** | Vue 3, Vite, Vue Router | Combines reactive UI building and single-page application (SPA) routing in a simple way. |
| **Backend** | Go (Gin), GORM | Go's performance and static type safety make for lightweight, fast web APIs. |
| **Database** | SQLite (Pure Go driver) | No external database server to set up or run. Everything lives in a single file. |
| **Embedding** | go:embed | Embeds the frontend build assets (HTML/JS/CSS) in the Go binary, so that one binary is enough to distribute and run the app. |
| **Container** | Docker, Docker Compose | A multi-stage build produces a small production image, and `docker compose up` is all it takes to start. |

---

## Design Decisions

- **Animal Login (Loose Identification)**:  
  The app deliberately skips strict password authentication: you just pick an animal emoji. Assuming trust within the team, this is a casual way to share who is working on what.
- **SQLite + JSON Hybrid Sync**:  
  Edits in the admin screen go straight to SQLite and are also written to `menu_config.json` to keep development environments and deployments consistent. It also lets you manage the menu settings with Git.
- **Dynamic Date Seeder in Demo Mode**:  
  At demo startup, dates are computed relative to the current time (e.g., "now - 3 days"), so reports and progress always look realistically like they're from "the last few days."

---

## Scope

### In Scope
- Simple login via individual animal (emoji) and initials (e.g., "YT")
- Writing and editing your own learning plans (Plan) based on the training curriculum
- A simple daily report (Daily Log), one per day
- A dashboard (Overview) that shares new hires' subjective drift (sense of progress 1–5) and notes
- Creating, reading, updating, and deleting training menus from the admin screen, with automatic saving to a JSON file

### Out of Scope
- Password authentication for regular users (animal login only)
- Direct editing of regular users' data by mentors or admins (read-only)

The API behaviors this project guarantees, and the tests that enforce them, are listed in [Guarantees](docs/guarantees.md). The list is generated from the `Guarantee:` comments placed right before the tests.

---

## Deploy

To deploy to your own server, use `.github/workflows/deploy.yml`. It builds a single Linux amd64 binary, SSHes over Tailscale to swap it in, and restarts the systemd service. The frontend is embedded in the Go binary, so that one file is all there is to place.

Run it manually from the Actions tab. The required secrets are:

| Secret | Purpose |
|---|---|
| `TS_OAUTH_CLIENT_ID` / `TS_OAUTH_SECRET` | Joining the tailnet the target host is on (`tag:ci`) |
| `DEPLOY_HOST` / `DEPLOY_USER` / `SSH_PRIVATE_KEY` | SSH into the target host |

Destination path and service name are set in the `env` block at the top of the workflow. The target host needs a systemd unit that the deploy user may `sudo systemctl restart`.

---

## Development

### Local Run
For development, start the frontend and backend separately, each with hot reload.

```bash
# First time only: create go:embed stub
make dev-dist

# Terminal 1: Backend (port 5000)
make dev-back

# Terminal 2: Frontend (port 5173, HMR enabled)
make dev-front
```

### Running Tests

```bash
make test
```

No external dependencies (in-memory SQLite). Runs with Go's standard library only.

## How this was built

Development follows an issue-driven workflow that separates design (interactive AI), implementation (autonomous AI), and verification (human merge). An AI agent implements each change starting from an issue file, and dangerous operations are blocked by configuration rather than by convention. The workflow lives in [sdlc-kit](https://github.com/yktsnet/sdlc-kit), and the hooks and settings that stop dangerous operations in [dotfiles-public](https://github.com/yktsnet/dotfiles-public); the process itself is visible in this repository's issues and PRs.
