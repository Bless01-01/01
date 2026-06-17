# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**乐龄旅居** — WeChat mini-program for elderly customized travel services (55-75 age group). Dual-role system: User member + Butler service.

- **PRD**: `/乐龄旅居老龄定制旅游小程序 产品需求说明书 V2.0.docx`
- **Frontend**: `frontend/miniapp/` (uni-app 3.0 + Vue 3.4 + TypeScript + Vite)
- **Backend**: `backend/` (placeholder README only — Go/Gin/PostgreSQL/GORM planned, not started)

## Build & Run

```bash
cd frontend/miniapp

# Dev builds for specific platforms
pnpm dev:mp-weixin        # WeChat mini-program (dev)
pnpm dev:h5               # H5 web (dev)

# Production builds
pnpm build:mp-weixin      # WeChat mini-program (prod)
pnpm build:h5             # H5 web (prod)

# Type checking
pnpm type-check           # vue-tsc --noEmit
```

Open `dist/dev/mp-weixin/` in WeChat DevTools to preview.

## Project Structure

```
frontend/miniapp/
├── src/
│   ├── pages/            # Page files, each in own folder
│   │   └── index/        # Default scaffolded page
│   │       └── index.vue
│   ├── static/           # Static assets (images, etc.)
│   ├── App.vue           # App root component
│   ├── main.ts           # App entry point
│   ├── manifest.json     # uni-app manifest
│   ├── pages.json        # Page routing config
│   └── uni.scss          # Global SCSS variables/mixins
├── index.html            # Vite HTML entry (H5)
├── vite.config.ts        # Vite + uni plugin config
├── tsconfig.json         # TypeScript config
└── package.json
```

Pages must be registered in both `src/pages.json` and physically exist.

## Key Packages

- `@dcloudio/uni-app` — uni-app 3.0 framework (alpha channel `40804`)
- `@dcloudio/vite-plugin-uni` — Vite plugin for uni-app
- `@dcloudio/uni-mp-weixin` — WeChat mini-program platform target
- `vue` ^3.4.21 — Vue 3 Composition API
- `vue-i18n` ^9.1.9 — Internationalization (included by default)
- `pinia` — not yet added (planned for state management)
- `sass` — not yet added (needed if using SCSS)

## Conventions

- **Vue**: `<script setup lang="ts">` Composition API — no Options API
- **Routing**: `uni.navigateTo` / `uni.redirectTo` / `uni.reLaunch` (custom navigation)
- **TypeScript**: Strict mode enabled in tsconfig

## Dev Login (placeholder)

- User phone: `13812345678` / code `123456`
- Butler phone: `13611112222` / code `123456`
