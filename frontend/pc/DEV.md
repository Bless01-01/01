# 乐龄旅居 — PC 管理后台开发文档

## 项目概述

乐龄旅居 PC 管理后台，为运营人员提供完整的平台管理能力，覆盖会员、管家、内容、相册、运营、系统六大管理模块。

### 核心管理模块

| 模块 | 说明 |
|------|------|
| 会员管理 | 用户账户、会员卡、订单管理 |
| 管家管理 | 账号管理、派单调度、服务监控、评分管理、结算管理 |
| 内容管理 | 城市/线路/景点/酒店/餐饮信息维护、活动发布、首页配置 |
| 相册管理 | 全量照片查看、违规下架、合规统计 |
| 运营管理 | 分销管理、礼品兑换、消息推送 |
| 系统设置 | 权限管理、操作日志、数据看板 |

---

## 技术栈

| 模块 | 技术 | 说明 |
|------|------|------|
| 框架 | Vue 3.5 + TypeScript | Composition API |
| 构建 | Vite 8.x | 高速开发服务器 |
| UI | Element Plus 2.9 | 企业级组件库 |
| 状态管理 | Pinia 3.x | 轻量状态管理 |
| 路由 | Vue Router 4.x | 路由守卫+懒加载 |
| 样式 | SCSS | 全局变量+主题定制 |
| 自动导入 | unplugin-auto-import / unplugin-vue-components | Element Plus 按需加载 |

---

## 项目结构

```
frontend/pc/
├── public/
│   └── icons.svg               # SVG 图标
├── src/
│   ├── assets/
│   │   ├── hero.png
│   │   └── vite.svg
│   ├── layouts/
│   │   └── MainLayout.vue      # 主布局（侧边栏+顶栏+内容区）
│   ├── views/
│   │   ├── dashboard/          # 数据看板首页
│   │   ├── login/              # 登录页
│   │   └── error/              # 404 页面
│   ├── router/
│   │   └── index.ts            # 路由配置
│   ├── stores/
│   │   ├── index.ts            # Pinia 实例
│   │   └── user.ts             # 用户/权限 store
│   ├── components/             # 全局组件
│   ├── composables/            # 组合式函数
│   ├── utils/                  # 工具函数
│   ├── api/                    # API 接口封装
│   ├── types/                  # TypeScript 类型
│   ├── App.vue
│   ├── main.ts                 # 入口
│   └── style.css               # 全局样式
├── dist/                       # 构建产物
├── index.html
├── vite.config.ts
├── tsconfig.json / tsconfig.app.json / tsconfig.node.json
└── package.json
```

---

## 页面路由设计

```typescript
const routes: RouteRecordRaw[] = [
  { path: '/', redirect: '/dashboard' },
  { path: '/login', component: LoginView, meta: { title: '登录', noAuth: true } },
  {
    path: '/',
    component: MainLayout,
    redirect: '/dashboard',
    children: [
      // 数据看板
      { path: 'dashboard', component: DashboardView, meta: { title: '首页' } },

      // 会员管理
      { path: 'users', component: UserList, meta: { title: '用户列表' } },
      { path: 'users/:id', component: UserDetail, meta: { title: '用户详情' } },
      { path: 'member-cards', component: MemberCardMgmt, meta: { title: '会员卡管理' } },
      { path: 'orders', component: OrderList, meta: { title: '订单管理' } },

      // 管家管理
      { path: 'butlers', component: ButlerList, meta: { title: '管家列表' } },
      { path: 'butlers/:id', component: ButlerDetail, meta: { title: '管家详情' } },
      { path: 'dispatch', component: DispatchCenter, meta: { title: '派单调度' } },
      { path: 'service-monitor', component: ServiceMonitor, meta: { title: '服务监控' } },
      { path: 'review-mgmt', component: ReviewMgmt, meta: { title: '评价管理' } },
      { path: 'settlements', component: SettlementMgmt, meta: { title: '结算管理' } },

      // 内容管理
      { path: 'cities', component: CityMgmt, meta: { title: '城市管理' } },
      { path: 'routes', component: RouteMgmt, meta: { title: '线路管理' } },
      { path: 'poi', component: POIMgmt, meta: { title: '景点/酒店/餐饮' } },
      { path: 'activities', component: ActivityMgmt, meta: { title: '活动管理' } },
      { path: 'home-config', component: HomeConfig, meta: { title: '首页配置' } },

      // 相册管理
      { path: 'albums', component: AlbumMgmt, meta: { title: '全量相册' } },
      { path: 'album-review', component: AlbumReview, meta: { title: '照片审核' } },
      { path: 'album-stats', component: AlbumStats, meta: { title: '合规统计' } },

      // 运营管理
      { path: 'referrals', component: ReferralMgmt, meta: { title: '分销管理' } },
      { path: 'gifts', component: GiftMgmt, meta: { title: '礼品兑换' } },
      { path: 'notifications', component: PushMgmt, meta: { title: '消息推送' } },

      // 系统设置
      { path: 'admins', component: AdminMgmt, meta: { title: '管理员管理' } },
      { path: 'roles', component: RoleMgmt, meta: { title: '角色权限' } },
      { path: 'audit-log', component: AuditLog, meta: { title: '操作日志' } },
      { path: 'system-config', component: SystemConfig, meta: { title: '系统配置' } },
      { path: 'data-board', component: DataBoard, meta: { title: '数据看板' } },
    ],
  },
  { path: '/:pathMatch(.*)*', component: NotFound404, meta: { title: '404' } },
]
```

---

## 模块功能详情（基于 PRD）

### 1. 会员管理

| 子模块 | 功能 |
|--------|------|
| 用户列表 | 查询/筛选/导出用户信息、查看详情 |
| 会员卡管理 | 开卡、激活、续期、次数调整、余额变更、退款处理 |
| 订单管理 | 全量行程订单查询、筛选、导出、状态修改 |

### 2. 管家管理

| 子模块 | 功能 |
|--------|------|
| 账号管理 | 新增/编辑/禁用管家、重置密码、资质档案存档 |
| 派单调度 | 待分配订单可视化、自动/手动派单、改派、接单状态实时查看 |
| 服务监控 | 进行中行程打卡进度查看、上传照片实时查看、异常上报处理 |
| 评价管理 | 管家综合评分查看、评价详情、差评申诉处理 |
| 结算管理 | 按订单/月份核算服务费、生成结算单、记录打款状态、导出财务台账 |

### 3. 内容管理

| 子模块 | 功能 |
|--------|------|
| 城市管理 | 城市信息上下架 |
| 线路管理 | 定制线路编辑配置 |
| 景点/酒店/餐饮 | POI 信息维护 |
| 活动管理 | 活动发布、编辑、下架、报名数据统计 |
| 首页配置 | Banner、推荐位、活动位可视化编辑 |

### 4. 相册管理

| 子模块 | 功能 |
|--------|------|
| 全量相册 | 按行程/城市/时间筛选查看所有照片 |
| 照片审核 | AI 审核+人工抽检，单张/批量下架违规照片 |
| 合规统计 | 打卡合规率统计、上传数据报表 |
| 优质标记 | 优质影集标记，推荐至城市详情页作为宣传素材 |

### 5. 运营管理

| 子模块 | 功能 |
|--------|------|
| 分销管理 | 推荐记录查看、返点台账、荣誉身份管理 |
| 礼品兑换 | 礼品上下架、兑换订单处理、发放记录 |
| 消息推送 | 系统通知模板编辑、行程提醒推送 |

### 6. 系统设置

| 子模块 | 功能 |
|--------|------|
| 管理员管理 | 管理员账号分配 |
| 角色权限 | 角色管理、权限配置 |
| 操作日志 | 全量操作日志查询 |
| 系统配置 | 客服电话、平台信息、风控规则 |
| 数据看板 | 营收/售卡/出行/用户/管家等核心数据可视化 |

---

## API 集成

后端基础路径: `/api/v1`

### 认证
```typescript
POST /api/v1/admin/login   // 管理员登录，返回 token
```

### 各模块 API
- 会员: `GET/POST /api/v1/admin/users/*`、`/member-cards/*`、`/orders/*`
- 管家: `GET/POST/PUT /api/v1/admin/butlers/*`、`/assign`、`/reviews/*`、`/settlements/*`
- 内容: `CRUD /api/v1/admin/cities/*`、`/routes/*`、`/activities/*`、`/home-config/*`
- 相册: `GET/DELETE /api/v1/admin/photos/*`、`/album-stats/*`
- 运营: `GET/POST /api/v1/admin/referrals/*`、`/gifts/*`、`/notifications/push`
- 系统: `GET/POST /api/v1/admin/stats/*`、`/roles/*`、`/audit-log/*`、`/system-config/*`

---

## 开发命令

```bash
# 安装依赖
pnpm install

# 开发
pnpm dev              # http://localhost:5173

# 生产构建
pnpm build

# 预览生产构建
pnpm preview

# 类型检查
pnpm type-check
```

---

## 开发规范

### Vue / TypeScript
- `<script setup lang="ts">` Composition API，禁止 Options API
- 严格遵循 TypeScript Strict 模式
- 组件名使用 PascalCase，文件名使用 kebab-case

### Element Plus 使用
- 全局已按需引入，无需手动 import
- 使用 Element Plus 内置图标 `@element-plus/icons-vue`
- 表单统一使用 `el-form` + `el-table` 布局

### 样式
- 使用 SCSS 编写样式
- 全局变量在 `src/styles/variables.scss` 中定义
- 遵循 Element Plus 设计语言

### 路由
- 懒加载路由组件 `() => import('@/views/...')`
- 路由守卫检查登录状态（已在 router/index.ts 中配置）

### 状态管理
- Pinia store 按模块拆分：user、member、butler、order 等
- 使用 Composition API 风格的 store 定义

### 目录规范
```
src/
├── api/             # API 接口定义，按模块拆分
│   ├── user.ts
│   ├── butler.ts
│   └── ...
├── views/           # 页面组件
│   ├── users/       # 按模块分组
│   ├── butlers/
│   └── ...
├── components/      # 全局复用组件
├── composables/     # 组合式函数
├── stores/          # Pinia stores
└── types/           # 类型定义
```

---

## 与后端交互说明

1. 所有 API 请求走 Vite proxy（开发环境代理到 `localhost:8080`）
2. 响应格式 `{ success: boolean, data: T, message: string }`
3. 401 状态码自动跳转登录页
4. 分页请求参数 `page` / `pageSize`，响应 `list` / `total`
