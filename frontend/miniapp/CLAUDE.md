# CLAUDE.md — 小程序端

## 项目概述

乐龄旅居微信小程序（uni-app 3.0 + Vue 3.4），双角色架构：
- **用户会员端**: 线路浏览、行程预约、在途服务、足迹纪念
- **管家服务端**: 行程服务、节点打卡、影集上传、用户对接

## 技术栈

- **框架**: uni-app 3.0 (`@dcloudio` alpha 40804)
- **语言**: Vue 3.4 + Composition API (`<script setup lang="ts">`)
- **构建**: Vite 5.2 + `@dcloudio/vite-plugin-uni`
- **平台**: 微信小程序 (mp-weixin)
- **状态管理**: Pinia（待接入）
- **国际化**: vue-i18n ^9.1.9
- **TypeScript**: Strict 模式

## 开发命令

```bash
pnpm dev:mp-weixin          # 微信小程序开发
pnpm dev:h5                 # H5 开发
pnpm build:mp-weixin        # 生产构建
pnpm type-check             # 类型检查
```

开发后打开 `dist/dev/mp-weixin/` 在微信开发者工具中预览。

## 页面结构

用户端：首页(home) / 行程(trip) / 活动(activity) / 我的(my)
管家端：登录(butler/login) / 工作台(butler/dashboard) / 行程管理(butler/trips) / 个人中心(butler/profile)

详细页面清单见 `DEV.md`。

## 编码规范

- **Vue**: `<script setup lang="ts">` Composition API，禁止 Options API
- **路由**: `uni.navigateTo` / `uni.redirectTo` / `uni.reLaunch`
- **样式**: 遵循 PRD 设计规范（暖棕红主色、88px 热区、单栏布局）
- **组件**: 可复用组件放 `src/components/`，页面组件放各自文件夹
- **状态**: 用户/管家身份存 Pinia store（待接入）
- **API**: 统一通过 `src/utils/request.ts` 封装

## 设计规范要点

- 主色 `#B8775A`（暖棕红），米白 `#F7F3EE` 背景
- 点击热区 ≥ 88×88px，元素间距 ≥ 20px
- 主按钮 88px 高、圆角 16px
- 卡片圆角 20px，内边距 24px
- 国风线性图标（2px 线宽），搭配文字说明
- 无过渡动画，直接页面切换
- 所有不可逆操作需二次确认弹窗

## 相关文档

- [DEV.md](./DEV.md) — 完整开发文档
- [产品需求说明书](../../1715乐龄旅居老龄定制旅游小程序%20产品需求说明书%20V2.0.docx)
- [Root CLAUDE.md](../../CLAUDE.md) — 项目级说明
