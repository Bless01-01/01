# 乐龄旅居 — 小程序端开发文档

## 项目概述

乐龄旅居微信小程序，专为 55-75 岁银发群体打造的高端会员制定制旅游服务平台。采用「用户端 + 管家端」双角色架构：

- **用户会员端**: 线路浏览、行程预约、在途服务、足迹纪念全流程
- **管家服务端**: 行程服务落地、节点打卡、留影上传、用户对接全操作

两端数据实时同步，共同打造省心、透明、有温度的老年旅居体验。

---

## 技术栈

| 模块 | 技术 |
|------|------|
| 框架 | uni-app 3.0 (alpha `40804`) |
| 语言 | Vue 3.4 + Composition API (`<script setup lang="ts">`) |
| 构建 | Vite 5.2 + `@dcloudio/vite-plugin-uni` |
| 平台 | 微信小程序 (mp-weixin) |
| 状态管理 | Pinia（待接入） |
| 国际化 | vue-i18n ^9.1.9 |
| 样式 | SCSS（需装 sass 依赖） |
| 类型 | TypeScript Strict |

---

## 页面结构

### 用户会员端页面

| 页面 | 路径 | 说明 |
|------|------|------|
| 首页 | `pages/home/index` | 顶部导航+会员卡+出行状态+快捷入口+目的地+活动 |
| 行程页 | `pages/trip/index` | 足迹点亮城市+出行状态卡片+历史行程 |
| 行程详情 | `pages/trip/detail` | 按状态展示行程详细信息 |
| 活动页 | `pages/activity/index` | 热门目的地+分类标签+Banner+活动列表 |
| 活动详情 | `pages/activity/detail` | 活动完整信息+报名 |
| 我的页 | `pages/my/index` | 个人信息+会员数据+功能分组列表 |
| 个人资料编辑 | `pages/my/profile` | 修改个人信息、绑定紧急联系人 |
| 我的会员卡 | `pages/my/member-card` | 权益详情、续费、激活 |
| 行程记录 | `pages/my/trip-history` | 全部历史行程列表 |
| 旅行足迹 | `pages/my/footprint` | 点亮城市地图+留影相册 |
| 城市详情 | `pages/city/detail` | 城市定制线路展示 |
| 预约行程 | `pages/trip/booking` | 城市选择+路线选择+预约表单 |
| 消息通知 | `pages/notification/index` | 系统通知列表 |
| 我的评价 | `pages/my/reviews` | 历史评价+待评价 |
| 我的礼品 | `pages/my/gifts` | 礼包清单+领取记录 |
| 我的推荐 | `pages/my/referral` | 推荐记录+生成海报 |
| 出行辅助工具 | `pages/my/tools` | 借用记录+提交申请 |
| 常见问题 | `pages/help/faq` | 高频问题解答 |
| 意见反馈 | `pages/help/feedback` | 提交建议与问题 |
| 景点留影 | `pages/album/index` | 节点打卡照+管家精选影集 |

### 管家端页面

| 页面 | 路径 | 说明 |
|------|------|------|
| 管家登录 | `pages/butler/login` | 身份切换+登录表单 |
| 管家工作台 | `pages/butler/dashboard` | 个人信息+今日概览+快捷入口+待办行程 |
| 行程管理 | `pages/butler/trips` | 状态筛选+行程卡片列表 |
| 行程详情 | `pages/butler/trip-detail` | 基础信息+节点打卡+影集上传+评价入口 |
| 节点打卡 | `pages/butler/checkin` | 相机拍照+人像/定位校验+上传 |
| 行程影集 | `pages/butler/album` | 照片网格+上传/删除/备注编辑 |
| 个人中心 | `pages/butler/profile` | 个人信息+服务数据看板+功能列表 |
| 结算记录 | `pages/butler/settlements` | 服务费明细+结算状态 |
| 服务培训 | `pages/butler/training` | 培训资料列表+学习 |
| 帮助中心 | `pages/butler/help` | 常见问题+运营电话 |

---

## 路由与导航

- 底部 Tab 栏（用户端）: 首页、行程、活动、我的
- 底部 Tab 栏（管家端）: 工作台、行程管理、个人中心
- 所有二级页面左上角设 88px 大号返回按钮（图标+文字）
- 全局右侧悬浮固定一键呼叫客服按钮
- 页面切换无过渡动画，直接呈现
- 使用 `uni.navigateTo` / `uni.redirectTo` / `uni.reLaunch`

---

## 页面路由注册 (`pages.json`)

```json
{
  "pages": [
    // 用户端
    {"path": "pages/home/index", "style": {"navigationStyle": "custom"}},
    {"path": "pages/trip/index"},
    {"path": "pages/trip/detail"},
    {"path": "pages/trip/booking"},
    {"path": "pages/activity/index"},
    {"path": "pages/activity/detail"},
    {"path": "pages/my/index"},
    {"path": "pages/my/profile"},
    {"path": "pages/my/member-card"},
    {"path": "pages/my/trip-history"},
    {"path": "pages/my/footprint"},
    {"path": "pages/my/reviews"},
    {"path": "pages/my/gifts"},
    {"path": "pages/my/referral"},
    {"path": "pages/my/tools"},
    {"path": "pages/city/detail"},
    {"path": "pages/notification/index"},
    {"path": "pages/help/faq"},
    {"path": "pages/help/feedback"},
    {"path": "pages/album/index"},
    // 管家端
    {"path": "pages/butler/login"},
    {"path": "pages/butler/dashboard"},
    {"path": "pages/butler/trips"},
    {"path": "pages/butler/trip-detail"},
    {"path": "pages/butler/checkin"},
    {"path": "pages/butler/album"},
    {"path": "pages/butler/profile"},
    {"path": "pages/butler/settlements"},
    {"path": "pages/butler/training"},
    {"path": "pages/butler/help"}
  ],
  "tabBar": {
    "color": "#666",
    "selectedColor": "#B8775A",
    "list": [
      {"pagePath": "pages/home/index", "text": "首页", "iconPath": "...", "selectedIconPath": "..."},
      {"pagePath": "pages/trip/index", "text": "行程", "iconPath": "...", "selectedIconPath": "..."},
      {"pagePath": "pages/activity/index", "text": "活动", "iconPath": "...", "selectedIconPath": "..."},
      {"pagePath": "pages/my/index", "text": "我的", "iconPath": "...", "selectedIconPath": "..."}
    ]
  }
}
```

---

## 组件设计

### 全局组件

| 组件 | 说明 |
|------|------|
| `NavBar` | 自定义顶部导航栏（品牌Logo+消息+客服） |
| `FooterButton` | 底部通栏固定按钮 |
| `ServiceCard` | 白色圆角卡片容器 |
| `StatusTag` | 状态标签（待出行/进行中/已结束/限时） |
| `CityCard` | 城市卡片（实景图+遮罩+名称） |
| `ActivityCard` | 活动卡片（图片+标题+权益） |
| `TripCard` | 行程卡片（状态标签+信息+操作按钮） |
| `IconLabel` | 国风图标+文字说明组合 |
| `ConfirmDialog` | 二次确认弹窗 |
| `VoiceInput` | 语音输入组件 |
| `ReadAloud` | 朗读按钮（0.8倍速播报） |
| `LoadingText` | 加载提示文字 |

### 管家端专用组件

| 组件 | 说明 |
|------|------|
| `CheckinTimeline` | 中式时间轴打卡进度 |
| `CameraCapture` | 强制相机拍照组件 |
| `AlbumGrid` | 照片网格（3列）+ 长按删除 |
| `BatchUploader` | 批量上传+进度显示 |
| `ServiceScore` | 服务评分展示 |
| `EmergencyContact` | 紧急联系运营按钮 |

---

## 设计规范（来自 PRD）

### 色彩体系（暖调国风护眼版）
- 主色：暖棕红 `#B8775A`
- 辅色：深棕 `#8B6B5B`、米白 `#F7F3EE`、浅米杏 `#FDF8F3`
- 功能色：远山蓝（待出行）、暖橘（进行中）、浅灰（已结束）、杏黄（限时）
- 满足 WCAG 2.1 AA 级适老标准

### 字体与布局
- 思源黑体（无衬线），标题 1.4x 行高，正文 1.75x 行高
- 单栏流式纵向布局，左右 28px 边距，模块间距 36px
- 点击热区 ≥ 88×88px，元素间距 ≥ 20px

### 通用组件
- 主按钮：88px 高，圆角 16px，暖棕红渐变
- 卡片：圆角 20px，白色背景，1px 暖灰边框，内边距 24px
- 底部 Tab：96px 高，32px 图标 + 16px 文字
- 所有功能图标搭配下方文字说明，不使用纯图标

---

## API 集成

所有接口调用后端 `/api/v1/...`，通过 `request.ts` 封装的 uni.request 统一处理：

```typescript
// src/utils/request.ts
import { useUserStore } from '@/stores/user'

const BASE_URL = 'https://api.le0lvj.com/api/v1'

export async function request<T>(options: UniApp.RequestOptions): Promise<T> {
  const userStore = useUserStore()
  const token = userStore.token
  // 注入 token、统一错误处理、刷新 token
}
```

### 主要 API 端点

| 模块 | 端点 | 说明 |
|------|------|------|
| 认证 | `POST /auth/send-code` | 发送验证码 |
| 认证 | `POST /auth/login` | 验证码登录 |
| 用户 | `GET/PUT /user/profile` | 用户信息 |
| 会员卡 | `GET /user/member-card` | 会员卡信息 |
| 行程 | `GET /trips` | 行程列表 |
| 行程 | `GET /trips/:id` | 行程详情 |
| 行程 | `POST /trips` | 预约行程 |
| 活动 | `GET /activities` | 活动列表 |
| 评价 | `POST /reviews` | 提交评价 |
| 足迹 | `GET /user/footprint` | 旅行足迹 |
| 通知 | `GET /user/notifications` | 通知列表 |

---

## 开发流程

```bash
# 安装依赖
pnpm install

# 开发（微信小程序）
pnpm dev:mp-weixin

# 开发（H5）
pnpm dev:h5

# 类型检查
pnpm type-check

# 生产构建
pnpm build:mp-weixin
pnpm build:h5
```

微信开发者工具打开 `dist/dev/mp-weixin/` 预览。

---

## 文件结构

```
src/
├── pages/                  # 页面（每页独立文件夹）
│   ├── home/index.vue      # 首页
│   ├── trip/               # 行程相关页面
│   ├── activity/           # 活动相关页面
│   ├── my/                 # 我的相关页面
│   ├── city/               # 城市页面
│   ├── notification/       # 通知页面
│   ├── help/               # 帮助页面
│   ├── album/              # 留影相册
│   └── butler/             # 管家端页面
├── components/             # 全局组件
├── composables/            # 组合式函数
├── stores/                 # Pinia 状态管理
│   ├── user.ts             # 用户/管家身份
│   └── trip.ts             # 行程状态
├── utils/                  # 工具函数
│   ├── request.ts          # HTTP 请求封装
│   ├── auth.ts             # 登录/权限
│   └── format.ts           # 格式化
├── types/                  # TypeScript 类型定义
├── static/                 # 静态资源
├── App.vue                 # 根组件
├── main.ts                 # 入口
├── pages.json              # 路由配置
├── manifest.json           # 应用配置
└── uni.scss                # 全局样式变量
```

---

## 关键交互逻辑

### 双端数据联动
- 管家完成节点打卡 → 用户端对应节点自动点亮
- 管家上传影集 → 用户端同步展示
- 用户提交评价 → 管家端实时查看
- 用户预约成功 → 管家端待接单列表出现

### 行程状态流转
```
待预约 → 待接单(管家) → 待出行 → 进行中 → 已完成
                              ↘ 已取消
```

### 色彩定位（针对后端开发，为前端开发写的文档还是要有这个）

全文参考 `backend/DEV.md` 获取完整 API 定义与业务规则。
