# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

**乐龄旅居** — 专为 55-75 岁银发群体打造的高端会员制定制旅游服务平台。以「慢行程、暖服务、强安全、重陪伴」为核心价值。

### 三端架构

| 端 | 目录 | 技术栈 | 状态 |
|------|------|--------|------|
| 微信小程序 | `frontend/miniapp/` | uni-app 3.0 + Vue 3.4 + TypeScript + Vite | 开发中 |
| PC 管理后台 | `frontend/pc/` | Vue 3.5 + Element Plus + Pinia + Vite | 开发中 |
| 后端服务 | `backend/` | Go + Gin + PostgreSQL + GORM + Redis | 待开发 |

小程序含双角色：**用户会员端**（线路浏览、行程预约、在途服务、足迹纪念）+ **管家服务端**（接单、节点打卡、影集上传、用户对接），两端数据实时同步。

## 开发命令

### 小程序端

```bash
cd frontend/miniapp

pnpm dev:mp-weixin        # 微信小程序开发
pnpm dev:h5               # H5 开发
pnpm build:mp-weixin      # 微信小程序生产构建
pnpm build:h5             # H5 生产构建
pnpm type-check           # 类型检查
```

打开 `dist/dev/mp-weixin/` 在微信开发者工具中预览。

### PC 管理后台

```bash
cd frontend/pc

pnpm dev                  # 开发 → http://localhost:5173
pnpm build                # 生产构建
pnpm preview              # 预览构建产物
pnpm type-check           # 类型检查
```

### 后端服务

```bash
cd backend

go run cmd/server/main.go # 启动服务
go test ./...              # 运行测试
go vet ./...               # 代码检查
```

## 项目结构

```
le0lvj/
├── CLAUDE.md              # 项目级 CLAUDE 指引
├── README.md              # 项目说明文档
├── .gitignore
├── 1715乐龄旅居老龄定制旅游小程序 产品需求说明书 V2.0.docx  # PRD
│
├── backend/               # 后端服务 (Go/Gin/PostgreSQL)
│   ├── CLAUDE.md          # 后端专用指引
│   ├── DEV.md             # 后端开发文档（含数据库设计、API 清单）
│   ├── cmd/server/        # 服务入口
│   ├── internal/          # 业务代码
│   │   ├── handler/       # HTTP 控制器
│   │   ├── service/       # 业务逻辑
│   │   ├── repository/    # 数据访问
│   │   ├── model/         # 数据模型
│   │   └── middleware/    # 中间件
│   └── migrations/        # 数据库迁移
│
├── frontend/
│   ├── miniapp/           # 微信小程序 (uni-app 3.0 + Vue 3.4)
│   │   ├── CLAUDE.md      # 小程序端专用指引
│   │   ├── DEV.md         # 小程序端开发文档
│   │   ├── src/
│   │   │   ├── pages/     # 页面组件
│   │   │   │   ├── home/         # 首页
│   │   │   │   ├── trip/         # 行程
│   │   │   │   ├── activity/     # 活动
│   │   │   │   ├── my/           # 我的
│   │   │   │   ├── city/         # 城市
│   │   │   │   ├── album/        # 留影
│   │   │   │   ├── notification/ # 通知
│   │   │   │   ├── help/         # 帮助
│   │   │   │   └── butler/       # 管家端页面
│   │   │   ├── components/  # 全局组件
│   │   │   ├── stores/      # Pinia 状态管理
│   │   │   ├── utils/       # 工具函数
│   │   │   ├── static/      # 静态资源
│   │   │   ├── App.vue
│   │   │   ├── main.ts
│   │   │   └── pages.json   # 路由配置
│   │   ├── vite.config.ts
│   │   ├── tsconfig.json
│   │   └── package.json
│   │
│   └── pc/                 # PC 管理后台 (Vue 3.5 + Element Plus)
│       ├── CLAUDE.md       # PC 端专用指引
│       ├── DEV.md          # PC 端开发文档
│       ├── src/
│       │   ├── views/      # 页面（dashboard/login/error + 六大管理模块）
│       │   ├── layouts/    # 布局组件
│       │   ├── router/     # 路由配置
│       │   ├── stores/     # Pinia 状态管理
│       │   ├── api/        # API 接口封装
│       │   ├── App.vue
│       │   └── main.ts
│       ├── vite.config.ts
│       ├── tsconfig.json
│       └── package.json
└── 后端开发文档参考 backend/DEV.md
```

## 技术栈

### 小程序端
- `@dcloudio/uni-app` 3.0 (alpha `40804`)
- `@dcloudio/vite-plugin-uni`
- `@dcloudio/uni-mp-weixin`
- `vue` ^3.4.21
- `vue-i18n` ^9.1.9
- `pinia` — 待接入
- `sass` — 待接入

### PC 管理后台
- `vue` ^3.5.34 + TypeScript Strict
- `element-plus` ^2.9.10
- `pinia` ^3.0.2
- `vue-router` ^4.5.1
- `vite` ^8.0.12
- `sass` ^1.87.0

### 后端服务
- `Go` 1.22+
- `Gin` v1.9+
- `PostgreSQL` 16+ / `GORM` v2
- `Redis` 7+
- `阿里云OSS / 腾讯云COS`

## 编码规范

### 通用
- TypeScript Strict 模式
- 遵循各子项目 CLAUDE.md / DEV.md 中的详细规范
- Commit: `feat:` / `fix:` / `chore:` / `docs:` / `refactor:` / `test:`

### Vue 项目（miniapp + pc）
- `<script setup lang="ts">` Composition API，禁止 Options API
- 组件 PascalCase，文件 kebab-case

### Go 项目
- 遵循 `gofmt` / `go vet`
- handler 只做校验和响应，业务逻辑在 service 层

## 开发登录（测试用）

| 角色 | 手机号 | 验证码 |
|------|--------|--------|
| 用户会员 | `13812345678` | `123456` |
| 专属管家 | `13611112222` | `123456` |

## 相关文档

- [小程序端开发文档](./frontend/miniapp/DEV.md)
- [PC 端开发文档](./frontend/pc/DEV.md)
- [后端开发文档](./backend/DEV.md)
- [产品需求说明书](./1715%E4%B9%90%E9%BE%84%E6%97%85%E5%B1%85%E8%80%81%E9%BE%84%E5%AE%9A%E5%88%B6%E6%97%85%E6%B8%B8%E5%B0%8F%E7%A8%8B%E5%BA%8F%20%E4%BA%A7%E5%93%81%E9%9C%80%E6%B1%82%E8%AF%B4%E6%98%8E%E4%B9%A6%20V2.0.docx)
