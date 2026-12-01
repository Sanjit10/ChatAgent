# ChatWebUI

Modern standalone web client for Musak (`ChatServer`), built with Vite, TypeScript, semantic HTML, and modern CSS primitives.

## Features

- **Authentication**: Sign up and sign in flows against `user-management` (`/api/signup`, `/api/login`, `/api/refresh`, `/api/revoke`) with accessible forms, autofill metadata, password visibility toggles, and post-interaction validation feedback (`:user-invalid` synced with `aria-invalid` and live announcements).
- **Real-time channels**: WebSocket messaging against `ws-management` (`/ws?token=...`), automatic token refresh on expired/rejected access tokens, server-confirmed channel switching (`room_changed`), database-ID message deduplication (`message_id`), and 4096 UTF-8 byte enforcement.
- **Modern web UX**: Native `<dialog>` endpoint settings, responsive sidebar / top-layer mobile drawer, IME-safe `Enter`-to-submit auto-growing composer (`field-sizing: content`), View Transitions between auth and chat views with programmatic focus routing, and Forced Colors / reduced-motion support.

## Prerequisites

- Node.js 22+ and `pnpm`
- Running `ChatServer` services (`user-management`, `ws-management`, `message-delivery`)

## Configuration

Copy `.env.example` to `.env` if you want to customize defaults:

```bash
cp .env.example .env
```

Environment variables:

- `VITE_AUTH_BASE_URL` — `user-management` base URL (default: `https://localhost:8060`)
- `VITE_WS_BASE_URL` — `ws-management` base URL (default: `wss://localhost:8080`)
- `VITE_DEFAULT_ROOM` — initial channel name (default: `general`)
- `VITE_TLS_CERT_FILE` / `VITE_TLS_KEY_FILE` — optional local HTTPS cert/key paths for Vite (automatically reuses `../ChatServer/secrets/server.{crt,key}` when present)
- `VITE_DEV_HTTPS` — set to `false` to disable HTTPS in local dev

You can also override the Auth API URL, WebSocket Gateway URL, and default channel at runtime from the **Servers** dialog in the UI (stored in `sessionStorage`).

In local development (`pnpm dev`), the UI defaults to same-origin requests and Vite proxies `/api` to `https://localhost:8060` and `/ws` to `wss://localhost:8080` so browsers do not fail cross-origin self-signed TLS handshakes. If you prefer direct cross-origin connections, run `../ChatServer/scripts/generate-dev-cert.sh --trust` to trust the local development CA in your browser.

## Commands

```bash
pnpm install       # Install dependencies
pnpm dev           # Start Vite dev server (https://localhost:5173 when dev cert is present)
pnpm build         # Type-check and build production bundle to dist/
pnpm preview       # Preview built bundle
pnpm typecheck     # Run TypeScript compiler checks
pnpm test          # Run unit and UI tests with Vitest
```
