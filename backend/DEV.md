# 乐龄旅居 — 后端开发文档

## 项目概述

乐龄旅居是为 55-75 岁银发群体打造的高端会员制定制旅游服务平台。后端负责支撑微信小程序双端（用户会员端 + 管家服务端）以及 PC 管理后台的所有业务逻辑、数据存储与实时同步。

### 核心业务模块

| 模块 | 说明 |
|------|------|
| 用户系统 | 会员注册、登录、个人信息、紧急联系人 |
| 管家系统 | 账号管理（仅后台开通）、实名认证、资质管理 |
| 会员卡系统 | 开卡、激活、续期、次数管理、退款 |
| 行程系统 | 预约、派单、接单、节点打卡、影集上传 |
| 活动系统 | 活动发布、报名管理、权益核销 |
| 评价系统 | 双维度评价（行程 + 管家）、评分联动 |
| 通知系统 | 微信服务通知、短信提醒 |
| 分销系统 | 推荐关系绑定、返点管理、体验官升级 |
| 相册系统 | 全量照片管理、AI 审核、打卡合规统计 |
| 结算系统 | 管家服务费核算、月度结算、财务台账 |
| 辅助工具 | 借用申请、归还管理、库存管理 |

---

## 技术栈

| 模块 | 技术 | 说明 |
|------|------|------|
| 语言 | Go 1.22+ | 高性能、编译型、部署简单 |
| 框架 | Gin v1.9+ | 轻量级 HTTP 框架，中间件生态完善 |
| 数据库 | PostgreSQL 16+ | 关系型，支持 JSONB / 全文检索 |
| ORM | GORM v2 | Go 主流 ORM，支持自动迁移 |
| 缓存 | Redis 7+ | 会话管理、实时推送、频控 |
| 文件存储 | 阿里云 OSS / 腾讯云 COS | 照片、头像、资质文件 |
| 实时通信 | WebSocket (gorilla/websocket) | 双端实时同步、消息推送 |
| 消息队列 | RabbitMQ | 异步任务（通知推送、照片审核） |
| 短信 | 阿里云 SMS / 腾讯云 SMS | 验证码、行程提醒 |
| 部署 | Docker + K8s | 容器化部署、CI/CD |
| 搜索 | Elasticsearch（可选） | 线路/目的地/活动搜索 |

---

## 项目结构

```
backend/
├── cmd/
│   └── server/           # 服务入口
│       └── main.go
├── internal/
│   ├── config/           # 配置管理
│   │   └── config.go
│   ├── middleware/       # Gin 中间件
│   │   ├── auth.go       # JWT 认证
│   │   ├── cors.go
│   │   ├── ratelimit.go  # 频率限制
│   │   └── logger.go
│   ├── handler/          # HTTP 处理器（Controller）
│   │   ├── auth/         # 登录/注册
│   │   ├── user/         # 用户信息
│   │   ├── butler/       # 管家端
│   │   ├── trip/         # 行程
│   │   ├── activity/     # 活动
│   │   ├── member_card/  # 会员卡
│   │   ├── review/       # 评价
│   │   ├── album/        # 相册/影集
│   │   ├── notification/ # 通知
│   │   ├── referral/     # 分销推荐
│   │   ├── tool/         # 辅助工具
│   │   ├── settlement/   # 结算
│   │   └── admin/        # 管理后台 API
│   ├── service/          # 业务逻辑层
│   ├── repository/       # 数据访问层(DAL)
│   ├── model/            # 数据模型(DO)
│   ├── dto/              # 数据传输对象
│   ├── router/           # 路由注册
│   │   └── router.go
│   └── pkg/              # 公共工具包
│       ├── response/     # 统一响应格式
│       ├── jwt/          # JWT 工具
│       ├── oss/          # 文件存储
│       ├── sms/          # 短信网关
│       ├── ws/           # WebSocket
│       └── validator/    # 参数校验
├── migrations/           # 数据库迁移脚本
├── scripts/              # 运维脚本
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

---

## 数据库设计

### 核心表结构

```sql
-- 用户表
CREATE TABLE users (
    id              BIGSERIAL PRIMARY KEY,
    phone           VARCHAR(11) NOT NULL UNIQUE,
    name            VARCHAR(50),
    avatar_url      VARCHAR(255),
    gender          SMALLINT DEFAULT 0,    -- 0未知 1男 2女
    birthday        DATE,                   -- 用于触发生日权益
    emergency_contact JSONB,               -- {name, phone, relation}
    member_card_id  BIGINT,                 -- 关联会员卡
    register_source VARCHAR(20) DEFAULT 'miniapp',
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 管家表
CREATE TABLE butlers (
    id              BIGSERIAL PRIMARY KEY,
    phone           VARCHAR(11) NOT NULL UNIQUE,
    name            VARCHAR(50),
    avatar_url      VARCHAR(255),
    employee_no     VARCHAR(20) UNIQUE,    -- 工号
    city            VARCHAR(50),            -- 所属城市
    status          SMALLINT DEFAULT 1,     -- 1在职 2暂停 3禁用
    certification   JSONB,                  -- 资质档案
    avg_score       DECIMAL(3,2) DEFAULT 5.00, -- 综合评分
    service_count   INT DEFAULT 0,          -- 累计服务订单
    checkin_ratio   DECIMAL(5,2) DEFAULT 100.00, -- 打卡合规率
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 会员卡表
CREATE TABLE member_cards (
    id              BIGSERIAL PRIMARY KEY,
    card_type       VARCHAR(20) DEFAULT 'joy', -- 乐享卡
    user_id         BIGINT NOT NULL REFERENCES users(id),
    price           DECIMAL(10,2) DEFAULT 8000.00,
    total_trips     INT DEFAULT 3,
    used_trips      INT DEFAULT 0,
    status          SMALLINT DEFAULT 0,     -- 0未激活 1激活 2已过期 3已退款
    activated_at    TIMESTAMPTZ,
    expired_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 行程订单表
CREATE TABLE trips (
    id              BIGSERIAL PRIMARY KEY,
    order_no        VARCHAR(32) UNIQUE,    -- 订单编号
    user_id         BIGINT NOT NULL REFERENCES users(id),
    butler_id       BIGINT REFERENCES butlers(id),
    type            VARCHAR(20),           -- fixed_route / free_route
    city            VARCHAR(50) NOT NULL,
    destination     VARCHAR(100),
    days            INT,
    people_count    INT DEFAULT 1,
    status          SMALLINT DEFAULT 0,    -- 0待接单 1待出行 2进行中 3已完成 4已取消
    start_date      DATE,
    end_date        DATE,
    special_needs   JSONB,                 -- 饮食禁忌、健康注意、工具借用
    pickup_info     JSONB,                 -- 接站信息
    dropoff_info    JSONB,                 -- 送站信息
    companion_info  JSONB,                 -- 同行人信息
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 行程节点表
CREATE TABLE trip_nodes (
    id              BIGSERIAL PRIMARY KEY,
    trip_id         BIGINT NOT NULL REFERENCES trips(id),
    day_index       INT,                   -- 第几天
    sort_order      INT,                   -- 当日排序
    name            VARCHAR(100),
    location        JSONB,                 -- {lat, lng, address}
    status          SMALLINT DEFAULT 0,    -- 0未完成 1进行中 2已完成
    checkin_time    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 行程照片表
CREATE TABLE trip_photos (
    id              BIGSERIAL PRIMARY KEY,
    trip_id         BIGINT NOT NULL REFERENCES trips(id),
    node_id         BIGINT REFERENCES trip_nodes(id),  -- NULL 则为影集照片
    butler_id       BIGINT NOT NULL REFERENCES butlers(id),
    type            VARCHAR(20),           -- checkin / album
    url             VARCHAR(500) NOT NULL,
    thumbnail_url   VARCHAR(500),
    remark          VARCHAR(100),          -- 备注
    review_status   SMALLINT DEFAULT 0,    -- 0待审核 1通过 2不通过
    sort_order      INT DEFAULT 0,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 活动表
CREATE TABLE activities (
    id              BIGSERIAL PRIMARY KEY,
    title           VARCHAR(100),
    category        VARCHAR(20),           -- 康养休闲、节日专属、周边短途
    city            VARCHAR(50),
    cover_url       VARCHAR(500),
    status          SMALLINT DEFAULT 1,    -- 1进行中 2已结束 3已下架
    start_date      DATE,
    end_date        DATE,
    max_participants INT,
    description     TEXT,
    benefits        JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 评价表
CREATE TABLE reviews (
    id              BIGSERIAL PRIMARY KEY,
    trip_id         BIGINT NOT NULL REFERENCES trips(id) UNIQUE,
    user_id         BIGINT NOT NULL REFERENCES users(id),
    butler_id       BIGINT REFERENCES butlers(id),
    overall_score   SMALLINT,              -- 1-5 行程整体体验
    butler_score    SMALLINT,              -- 1-5 管家服务
    dimension_scores JSONB,                -- 各维度细分评分
    content         TEXT,
    status          SMALLINT DEFAULT 0,    -- 0待评价 1已评价 2已申诉
    appeal_reason   TEXT,
    appeal_status   SMALLINT,              -- 0待处理 1已通过 2已驳回
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 通知表
CREATE TABLE notifications (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT REFERENCES users(id),
    butler_id       BIGINT REFERENCES butlers(id),
    type            VARCHAR(30),           -- trip_reminder / checkin / album / system
    title           VARCHAR(100),
    content         TEXT,
    is_read         BOOLEAN DEFAULT FALSE,
    extra_data      JSONB,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 辅助工具借用表
CREATE TABLE borrow_tools (
    id              BIGSERIAL PRIMARY KEY,
    trip_id         BIGINT NOT NULL REFERENCES trips(id),
    user_id         BIGINT NOT NULL REFERENCES users(id),
    tool_type       VARCHAR(20),           -- wheelchair / crutch / glasses
    status          SMALLINT DEFAULT 0,    -- 0待领取 1已领取 2已归还
    borrow_time     TIMESTAMPTZ,
    return_time     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 分销推荐记录表
CREATE TABLE referral_records (
    id              BIGSERIAL PRIMARY KEY,
    referrer_id     BIGINT NOT NULL REFERENCES users(id),
    referee_id      BIGINT NOT NULL REFERENCES users(id),
    card_id         BIGINT REFERENCES member_cards(id),
    reward_amount   DECIMAL(10,2) DEFAULT 0,
    status          SMALLINT DEFAULT 0,    -- 0待结算 1已结算
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- 结算表
CREATE TABLE settlements (
    id              BIGSERIAL PRIMARY KEY,
    butler_id       BIGINT NOT NULL REFERENCES butlers(id),
    month           VARCHAR(7) NOT NULL,   -- 2026-06
    order_count     INT,
    total_amount    DECIMAL(12,2),
    status          SMALLINT DEFAULT 0,    -- 0未结算 1已结算 2已到账
    paid_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
```

---

## API 接口设计

### 规范

- **基础路径**: `/api/v1`
- **认证**: JWT Token（Bearer 方式）
- **响应格式**:
  ```json
  {
    "success": true,
    "data": {},
    "message": "操作成功"
  }
  ```
- **分页格式**:
  ```json
  {
    "list": [],
    "total": 100,
    "page": 1,
    "pageSize": 20
  }
  ```
- **错误码**: 4xx 客户端错误 / 5xx 服务端错误，message 返回中文提示

### 接口清单

#### 认证模块
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/send-code | 发送验证码（60s 频控） |
| POST | /api/v1/auth/login | 验证码登录 |
| POST | /api/v1/auth/refresh | 刷新 Token |
| POST | /api/v1/auth/logout | 退出登录 |

#### 用户端 API
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/user/profile | 获取用户信息 |
| PUT | /api/v1/user/profile | 更新用户信息 |
| GET | /api/v1/user/member-card | 获取会员卡信息 |
| POST | /api/v1/user/member-card/activate | 激活会员卡 |
| POST | /api/v1/user/member-card/renew | 续费会员卡 |
| GET | /api/v1/trips | 行程列表（分状态） |
| GET | /api/v1/trips/:id | 行程详情 |
| POST | /api/v1/trips | 预约行程 |
| POST | /api/v1/trips/:id/cancel | 取消行程 |
| GET | /api/v1/trips/:id/nodes | 行程节点列表 |
| GET | /api/v1/trips/:id/photos | 行程照片列表 |
| GET | /api/v1/activities | 活动列表 |
| GET | /api/v1/activities/:id | 活动详情 |
| POST | /api/v1/activities/:id/signup | 报名活动 |
| GET | /api/v1/user/reviews | 我的评价 |
| POST | /api/v1/reviews | 提交评价 |
| GET | /api/v1/user/notifications | 通知列表 |
| GET | /api/v1/user/footprint | 旅行足迹数据 |
| GET | /api/v1/tools | 辅助工具清单 |
| POST | /api/v1/tools/borrow | 申请借用工具 |
| GET | /api/v1/referral/info | 推荐信息 |
| POST | /api/v1/referral/bind | 绑定推荐关系 |

#### 管家端 API
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/v1/butler/profile | 管家信息 |
| GET | /api/v1/butler/today-stats | 今日概览数据 |
| GET | /api/v1/butler/orders | 行程订单列表 |
| PUT | /api/v1/butler/orders/:id/accept | 接单 |
| PUT | /api/v1/butler/orders/:id/reject | 拒单（需原因） |
| GET | /api/v1/butler/orders/:id | 订单详情 |
| POST | /api/v1/butler/nodes/:id/checkin | 节点打卡（拍照+定位+人像） |
| POST | /api/v1/butler/photos/upload | 上传影集照片 |
| DELETE | /api/v1/butler/photos/:id | 删除照片 |
| PUT | /api/v1/butler/photos/remark | 编辑影集备注 |
| POST | /api/v1/butler/report | 异常上报 |
| GET | /api/v1/butler/settlements | 结算记录 |
| GET | /api/v1/butler/training | 培训资料列表 |

#### 管理后台 API
| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/admin/login | 管理员登录 |
| GET | /api/v1/admin/dashboard | 数据看板 |
| GET | /api/v1/admin/users | 用户列表 |
| GET | /api/v1/admin/users/:id | 用户详情 |
| POST | /api/v1/admin/member-cards | 开卡/激活/退款 |
| GET | /api/v1/admin/orders | 订单管理（查询/导出） |
| PUT | /api/v1/admin/orders/:id/status | 修改订单状态 |
| GET | /api/v1/admin/butlers | 管家列表 |
| POST | /api/v1/admin/butlers | 新增/编辑管家 |
| PUT | /api/v1/admin/butlers/:id/status | 启用/禁用管家 |
| POST | /api/v1/admin/assign | 手动派单/改派 |
| GET | /api/v1/admin/reviews | 评价管理 |
| PUT | /api/v1/admin/reviews/:id/appeal | 处理差评申诉 |
| GET | /api/v1/admin/photos | 全量照片管理 |
| DELETE | /api/v1/admin/photos | 批量下架照片 |
| GET | /api/v1/admin/activities | 活动管理（CRUD） |
| GET | /api/v1/admin/settlements | 结算管理 |
| POST | /api/v1/admin/notifications/push | 推送通知 |
| GET | /api/v1/admin/stats | 数据统计 |

---

## 核心业务规则（来自 PRD）

### 会员卡规则
- 乐享卡 8000 元/年，含 3 次出行，每次最多 2 人
- 费用包含：接站、住宿、餐饮、交通、首道门票、特产礼包、管家服务
- 续卡 95 折，生日月赠送蛋糕 + 纪念礼品
- 7 天内未激活可无理由退款，激活后按使用次数折算

### 派单规则
- 用户预约成功后，系统根据目的地/管家档期/评分自动派单
- 管家 1 小时内确认接单，超时自动收回重新派单
- 改派需提交申请，运营审核通过

### 打卡规则
- 每个节点至少上传 1 张游客照，最多 9 张
- 双重校验：人像校验（需含游客）+ 定位校验（需匹配景点）
- 固定线路需按顺序打卡，不可跳节点
- 累计 3 次违规打卡暂停派单，5 次解除合作

### 评价规则
- 分「行程体验」和「管家服务」双维度，权重 4:6
- 管家评分取近 30 天平均分，低于 4.2 降优先级，低于 3.8 暂停派单
- 3 星及以下自动预警，专人跟进

### 照片审核
- 上传后 AI 自动审核，拦截违规/敏感内容
- 人工每日抽检，不合格照片下架

---

## 开发规范

### 代码规范
- 遵循 `gofmt` / `golint` / `go vet`
- 所有业务逻辑在 service 层，handler 只做参数校验和响应
- 数据库操作通过 repository 层封装，禁止在 handler/service 中直接写 SQL

### Commit 规范
- `feat:` 新功能
- `fix:` 修复
- `chore:` 构建/工具
- `docs:` 文档
- `refactor:` 重构
- `test:` 测试

### 错误处理
- 业务错误使用定义好的错误码，统一在 middleware 中处理
- 数据库错误、第三方调用错误记录日志后转换友好提示

---

## 环境配置

```yaml
# config.yaml
server:
  port: 8080
  mode: debug  # debug / release / test

database:
  host: localhost
  port: 5432
  user: le0lvj
  password: ""
  dbname: le0lvj

redis:
  host: localhost
  port: 6379

jwt:
  secret: ""
  expire_hours: 168  # 7天

oss:
  provider: aliyun   # aliyun / tencent
  bucket: le0lvj
  endpoint: ""
  access_key: ""
  access_secret: ""

sms:
  provider: aliyun
  sign_name: 乐龄旅居
  template_code: ""
```

---

## 关键业务流程

### 用户预约 → 派单 → 出行
```
用户预约 → 系统自动派单 → 管家接单(1h内)
  → 出发前1天系统通知双方
  → 接站 → 行程进行 → 节点打卡(逐日/逐点)
  → 影集上传（任意时间） → 行程结束
  → 评价(7天内) → 结算
```

### 管家打卡流程
```
到达节点 → 点击「去打卡」
  → 唤起相机拍照（强制，不可选相册）
  → 人像校验（需含游客） + 定位校验（匹配景点）
  → 可选添加备注 → 确认上传
  → 用户端同步点亮 + 微信通知
```

---

## 部署

```bash
# 本地开发
go run cmd/server/main.go

# Docker
docker-compose up -d

# 数据库迁移
go run cmd/migrate/main.go
```

