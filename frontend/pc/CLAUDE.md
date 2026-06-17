# CLAUDE.md — PC 管理后台

## 项目概述

乐龄旅居管理后台（Vue 3 + Element Plus + Pinia），供运营人员管理会员、管家、内容、相册、运营、系统配置。

## 技术栈

- **框架**: Vue 3.5 + TypeScript (Composition API)
- **构建**: Vite 8.x
- **UI 库**: Element Plus 2.9
- **状态管理**: Pinia 3.x
- **路由**: Vue Router 4.x（懒加载 + 路由守卫）
- **样式**: SCSS

## 开发命令

```bash
pnpm dev              # 开发 → http://localhost:5173
pnpm build            # 生产构建
pnpm preview          # 预览构建产物
pnpm type-check       # 类型检查
```

## 页面结构

```
登录 → 数据看板首页
      ├── 会员管理（用户列表 / 会员卡 / 订单）
      ├── 管家管理（管家列表 / 派单调度 / 服务监控 / 评价 / 结算）
      ├── 内容管理（城市 / 线路 / POI / 活动 / 首页配置）
      ├── 相册管理（全量相册 / 照片审核 / 合规统计）
      ├── 运营管理（分销 / 礼品 / 消息推送）
      └── 系统设置（管理员 / 角色权限 / 操作日志 / 系统配置 / 数据看板）
```

## 编码规范

- `<script setup lang="ts">` Composition API，禁止 Options API
- 组件 PascalCase，文件 kebab-case
- Element Plus 已按需自动导入
- 路由懒加载，严格模式 TypeScript
- API 调用统一放在 `src/api/` 目录，按模块拆分

## 设计要点

- 后端 API 基础路径 `/api/v1`
- 开发环境 `/api` 代理到 `localhost:8080`
- 响应格式 `{ success, data, message }`
- 401 自动跳转登录页

## 相关文档

- [DEV.md](./DEV.md) — 完整开发文档
- [产品需求说明书](../../1715乐龄旅居老龄定制旅游小程序%20产品需求说明书%20V2.0.docx)
- [Root CLAUDE.md](../../CLAUDE.md) — 项目级说明
