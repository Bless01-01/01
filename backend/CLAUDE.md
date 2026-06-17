# CLAUDE.md — 后端服务

## 项目概述

乐龄旅居后端服务（Go/Gin + PostgreSQL + Redis），支撑微信小程序双端（用户端+管家端）和 PC 管理后台。

## 技术栈

- **语言**: Go 1.22+
- **框架**: Gin v1.9+
- **ORM**: GORM v2
- **数据库**: PostgreSQL 16+ + Redis 7+
- **文件存储**: 阿里云 OSS / 腾讯云 COS
- **实时通信**: WebSocket (gorilla/websocket)

## 开发命令

```bash
go run cmd/server/main.go    # 启动服务
go test ./...                 # 运行测试
go vet ./...                  # 代码检查
```

## 项目结构

```
cmd/server/main.go           # 服务入口
internal/
├── config/                   # 配置
├── middleware/                # 中间件（auth/cors/ratelimit/logger）
├── handler/                  # HTTP 控制器
│   ├── auth/  user/  butler/  trip/  activity/
│   ├── member_card/  review/  album/  notification/
│   ├── referral/  tool/  settlement/  admin/
├── service/                  # 业务逻辑
├── repository/               # 数据访问层
├── model/                    # 数据模型
├── dto/                      # 传输对象
├── router/                   # 路由注册
└── pkg/                      # 工具包（jwt/oss/sms/ws/response/validator）
migrations/                   # 数据库迁移
```

## API 规范

- 基础路径: `/api/v1`
- 认证: JWT Bearer Token
- 响应: `{ success: bool, data: T, message: string }`
- 分页: `{ list: T[], total, page, pageSize }`

## 编码规范

- Handler 只做校验和响应，业务逻辑在 service 层，数据操作在 repository 层
- 遵循 `gofmt`，提交前执行 `go vet`
- Commit: feat/fix/chore/docs/refactor/test

## 核心业务规则（详见 DEV.md）

- 会员卡 8000 元/年 3 次出行
- 管家 1 小时内接单，超时自动收回
- 节点打卡需人像 + 定位双重校验
- 评价分行程体验和管家服务双维度（4:6）
- 照片上传需 AI 内容审核

## 相关文档

- [DEV.md](./DEV.md) — 完整开发文档
- [产品需求说明书](../1715乐龄旅居老龄定制旅游小程序%20产品需求说明书%20V2.0.docx)
