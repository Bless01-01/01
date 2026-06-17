# 乐龄旅居 后端服务

> 本目录为后端服务占位，待前端 MVP 完成后进行详细设计。

## 技术选型

| 模块 | 技术 | 说明 |
|------|------|------|
| 语言 | Go 1.22+ | 高性能、编译型、部署简单 |
| 框架 | Gin / Echo / Fiber | 轻量级 HTTP 框架 |
| 数据库 | PostgreSQL 16+ | 关系型、支持 JSON/全文检索 |
| ORM | GORM / sqlx | Go 主流数据库操作库 |
| 缓存 | Redis 7+ | 会话管理、实时同步 |
| 文件存储 | 阿里云 OSS / 腾讯云 COS | 照片、头像等 |
| 即时通讯 | WebSocket (gorilla/websocket) | 双端实时同步 |
| 消息队列 | RabbitMQ / Redis Stream | 异步任务、通知推送 |
| 短信 | 阿里云 SMS / 腾讯云 SMS | 验证码、通知推送 |
| 部署 | Docker + K8s | 容器化部署 |

## 接口设计规范

- 基础路径：`/api/v1`
- 认证方式：JWT Token（Bearer）
- 响应格式：`{ success: boolean, data: T, message?: string }`
- 分页格式：`{ list: T[], total: number, page: number, pageSize: number }`

## 数据库设计（待补充）

### 核心表
- `users` - 用户表
- `butlers` - 管家表
- `member_cards` - 会员卡表
- `trips` - 行程订单表
- `trip_nodes` - 行程节点表
- `trip_photos` - 行程照片表
- `activities` - 活动表
- `notifications` - 通知表
- `reviews` - 评价表
- `borrow_tools` - 辅助工具借用表
- `referral_records` - 推荐记录表
- `settlements` - 结算表

### ER 图（待补充）

## 接口文档（待补充）

- [ ] `POST /auth/login` - 登录
- [ ] `POST /auth/send-code` - 发送验证码
- [ ] `GET /user/profile` - 获取用户信息
- [ ] `PUT /user/profile` - 更新用户信息
- [ ] `GET /user/member-card` - 获取会员卡信息
- [ ] `GET /trips/my` - 获取我的行程列表
- [ ] `GET /trips/detail` - 获取行程详情
- [ ] `POST /trips/checkin` - 节点打卡
- [ ] `POST /trips/photo/upload` - 上传照片
- [ ] `GET /butler/profile` - 获取管家信息
- [ ] `GET /butler/today-stats` - 获取今日数据
- [ ] `GET /butler/trip-orders` - 获取管家行程订单
- [ ] `GET /activities` - 获取活动列表
- [ ] `GET /user/notifications` - 获取通知列表

> 完整接口定义将在前端 MVP 完成后补充。
