# Poker Den

Play poker against a Monte-Carlo based bot written using a Go backend and a React + Vite frontend.

## Tech stack

| Part     | Tools                                             |
| -------- | ------------------------------------------------- |
| Frontend | React 19, TypeScript, Vite 8, React Router 8, Axios, SCSS |
| Backend  | Go 1.26, `net/http`, `rs/cors`                    |

## Prerequisites

- [Node.js](https://nodejs.org/) 22.22 or newer, with npm
- [Go](https://go.dev/dl/) 1.26 or newer

## Setup

Install the frontend dependencies:

```bash
cd frontend
npm install
```

Create `frontend/.env` so the frontend knows where the API is:

```
VITE_API_BASE_URL=http://localhost:8080
```

## Running locally

Use two terminals.

```bash
# Terminal 1: API on http://localhost:8080
cd backend
go run .
```

```bash
# Terminal 2: web app on http://localhost:3000
cd frontend
npm run dev
```

The backend only accepts browser requests from `http://localhost:3000`. If Vite reports that it has picked another port, free up port 3000 or update `AllowedOrigins` in `backend/main.go`.

## Frontend scripts

Run these from `frontend/`.

| Command           | What it does                          |
| ----------------- | ------------------------------------- |
| `npm run dev`     | Starts the development server         |
| `npm run build`   | Type-checks, then builds into `dist/` |
| `npm run preview` | Serves the production build locally   |
| `npm run lint`    | Runs ESLint                           |

## Project structure

```
backend/
  main.go              Server entry point and CORS settings
frontend/
  vite.config.ts       Dev server settings (port 3000)
  src/
    main.tsx           App entry point
    axios.ts           Shared API client
    pages/
      Router.tsx       List of routes
      home/            Home page
    scss/
      _variables.scss  Theme: colours, type, spacing
      index.scss       Loads the other stylesheets
      text.scss        Text styles
      components.scss  Component styles
```