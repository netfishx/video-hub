# Video Hub 设计文档

## 概述

短视频审核管理后台 — 纯 Go API 后端。练习用 Go 从零构建 Java 管理后台的典型架构。

## 技术栈

| 层 | 技术 |
|---|---|
| HTTP 框架 | chi/v5 |
| 数据库 | PostgreSQL + pgx/v5 |
| SQL 生成 | sqlc |
| 缓存 | Redis（go-redis/v9） |
| 认证 | JWT（golang-jwt/v5，HS256） |
| 权限 | Casbin（pgx adapter） |
| 迁移 | Atlas |
| 对象存储 | AWS S3 预签名直传（本地 MinIO） |
| 日志 | slog |
| Lint | golangci-lint |

## 项目结构

```
video-hub/
├── cmd/server/              # 主入口
├── configs/config.yaml      # 开发配置
├── internal/
│   ├── auth/                # 登录、JWT 签发
│   ├── user/                # 管理员 CRUD
│   ├── role/                # 角色 + 角色-菜单绑定
│   ├── menu/                # 树形菜单 + 按钮权限
│   ├── video/               # 视频管理 + S3 预签名
│   ├── review/              # 审核工作台
│   ├── creator/             # 创作者管理
│   ├── dashboard/           # 统计
│   ├── oplog/               # 操作日志（异步 worker）
│   ├── loginlog/            # 登录日志
│   ├── config/              # 配置加载
│   ├── db/                  # sqlc 生成代码 + queries/
│   └── server/              # chi Router + 路由注册
├── pkg/
│   ├── errcode/             # 错误码
│   ├── httputil/            # Bind, JSON, Pagination, RemoteIP
│   ├── response/            # R{Code, Msg, Data}
│   ├── middleware/          # JWT + Casbin 权限 + 审计日志
│   ├── worker/              # 异步日志 worker
│   └── logger/              # slog 结构化日志
├── schema.sql               # sqlc + Atlas schema 真实来源
├── migrations/atlas/
├── Dockerfile
└── docker-compose.yaml      # Postgres + Redis + MinIO
```

## 模块设计（10 个）

### 基础设施层

#### 1. auth — 认证

- POST /api/v1/auth/login（公开）
- POST /api/v1/auth/logout
- JWT HS256，claims 包含 user_id, username
- 登录成功/失败写 loginlog

#### 2. user — 管理员管理

- CRUD: GET/POST/PUT/DELETE /api/v1/users
- PUT /api/v1/users/:id/password — 重置密码
- 关联 sys_user_role

#### 3. role — 角色管理

- CRUD: GET/POST/PUT/DELETE /api/v1/roles
- 编辑时同时绑定菜单权限（更新 Casbin 策略）
- 角色变更后调用 e.LoadPolicy() 刷新

#### 4. menu — 菜单管理

- CRUD: GET/POST/PUT/DELETE /api/v1/menus
- 树形结构，type: 1=目录, 2=菜单, 3=按钮
- perms 字段：模块:资源:操作（如 "video:list:query"）

#### 5. oplog + loginlog — 日志

操作日志：
- sys_op_log 表，异步 worker 写入
- 中间件自动采集 method/path/ip/耗时，业务层补充 module/action
- GET /api/v1/op-logs（只查询）

登录日志：
- sys_login_log 表，同步写入
- GET /api/v1/login-logs（只查询）

### 业务层

#### 6. video — 视频管理

- GET /api/v1/videos — 列表（筛选: status, creator, 时间）
- GET /api/v1/videos/:id — 详情
- PUT /api/v1/videos/:id/status — 上下架
- POST /api/v1/videos/upload-url — 签发 S3 预签名 URL
- POST /api/v1/videos/confirm — 确认上传

#### 7. review — 审核工作台

- GET /api/v1/review/tasks — 待审核队列
- GET /api/v1/review/tasks/:id — 审核详情（视频 + 创作者 + 历史审核记录）
- POST /api/v1/review/tasks/:id — 审核操作（approve/reject + reason）
- 每次操作写 review_record + oplog

#### 8. creator — 创作者管理

- GET /api/v1/creators — 列表
- GET /api/v1/creators/:id — 详情
- PUT /api/v1/creators/:id/status — 封禁/解封

#### 9. dashboard — 统计

- GET /api/v1/dashboard/stats — 今日待审核数、审核通过率、视频趋势

## 数据模型

### 系统表

```sql
-- 管理员
CREATE TABLE sys_user (
    id          BIGSERIAL PRIMARY KEY,
    username    VARCHAR(64)  NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    nickname    VARCHAR(64)  NOT NULL DEFAULT '',
    email       VARCHAR(128) NOT NULL DEFAULT '',
    phone       VARCHAR(20)  NOT NULL DEFAULT '',
    status      SMALLINT     NOT NULL DEFAULT 1,  -- 1=正常, 2=停用
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- 角色
CREATE TABLE sys_role (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(64)  NOT NULL,
    code        VARCHAR(64)  NOT NULL UNIQUE,
    sort        INT          NOT NULL DEFAULT 0,
    status      SMALLINT     NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- 菜单/权限
CREATE TABLE sys_menu (
    id          BIGSERIAL PRIMARY KEY,
    parent_id   BIGINT       NOT NULL DEFAULT 0,
    name        VARCHAR(64)  NOT NULL,
    type        SMALLINT     NOT NULL,  -- 1=目录, 2=菜单, 3=按钮
    path        VARCHAR(255) NOT NULL DEFAULT '',
    icon        VARCHAR(64)  NOT NULL DEFAULT '',
    sort        INT          NOT NULL DEFAULT 0,
    perms       VARCHAR(128) NOT NULL DEFAULT '',  -- 权限标识
    status      SMALLINT     NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- 用户-角色
CREATE TABLE sys_user_role (
    user_id     BIGINT NOT NULL REFERENCES sys_user(id),
    role_id     BIGINT NOT NULL REFERENCES sys_role(id),
    PRIMARY KEY (user_id, role_id)
);

-- 角色-菜单
CREATE TABLE sys_role_menu (
    role_id     BIGINT NOT NULL REFERENCES sys_role(id),
    menu_id     BIGINT NOT NULL REFERENCES sys_menu(id),
    PRIMARY KEY (role_id, menu_id)
);
```

### 业务表

```sql
-- 创作者
CREATE TABLE creator (
    id              BIGSERIAL PRIMARY KEY,
    username        VARCHAR(64)  NOT NULL UNIQUE,
    nickname        VARCHAR(64)  NOT NULL DEFAULT '',
    avatar_url      VARCHAR(512) NOT NULL DEFAULT '',
    phone           VARCHAR(20)  NOT NULL DEFAULT '',
    status          SMALLINT     NOT NULL DEFAULT 1,  -- 1=正常, 2=封禁
    video_count     INT          NOT NULL DEFAULT 0,
    published_count INT          NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- 视频
CREATE TABLE video (
    id              BIGSERIAL PRIMARY KEY,
    s3_key          VARCHAR(512) NOT NULL,
    file_url        VARCHAR(512) NOT NULL,
    file_name       VARCHAR(255) NOT NULL,
    file_size       BIGINT       NOT NULL DEFAULT 0,
    mime_type       VARCHAR(64)  NOT NULL DEFAULT '',
    title           VARCHAR(200) NOT NULL DEFAULT '',
    description     TEXT         NOT NULL DEFAULT '',
    thumbnail_url   VARCHAR(512) NOT NULL DEFAULT '',
    duration        INT          NOT NULL DEFAULT 0,
    tags            TEXT[]       NOT NULL DEFAULT '{}',
    status          SMALLINT     NOT NULL DEFAULT 1,  -- 1=待审核, 2=已发布, 3=已下架, 4=已驳回
    creator_id      BIGINT       NOT NULL REFERENCES creator(id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- 审核记录
CREATE TABLE review_record (
    id              BIGSERIAL PRIMARY KEY,
    video_id        BIGINT       NOT NULL REFERENCES video(id),
    reviewer_id     BIGINT       NOT NULL REFERENCES sys_user(id),
    action          VARCHAR(16)  NOT NULL,  -- 'approve' / 'reject'
    reason          TEXT         NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
```

### 日志表

```sql
-- 操作日志
CREATE TABLE sys_op_log (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT       NOT NULL DEFAULT 0,
    username        VARCHAR(64)  NOT NULL DEFAULT '',
    nickname        VARCHAR(64)  NOT NULL DEFAULT '',
    module          VARCHAR(32)  NOT NULL DEFAULT '',
    action          VARCHAR(128) NOT NULL DEFAULT '',
    method          VARCHAR(8)   NOT NULL DEFAULT '',
    path            VARCHAR(255) NOT NULL DEFAULT '',
    ip              VARCHAR(64)  NOT NULL DEFAULT '',
    user_agent      VARCHAR(512) NOT NULL DEFAULT '',
    request_body    TEXT         NOT NULL DEFAULT '',
    status_code     INT          NOT NULL DEFAULT 0,
    duration_ms     INT          NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- 登录日志
CREATE TABLE sys_login_log (
    id              BIGSERIAL PRIMARY KEY,
    username        VARCHAR(64)  NOT NULL DEFAULT '',
    ip              VARCHAR(64)  NOT NULL DEFAULT '',
    user_agent      VARCHAR(512) NOT NULL DEFAULT '',
    status          SMALLINT     NOT NULL DEFAULT 1,  -- 1=成功, 2=失败
    message         VARCHAR(255) NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);
```

## RBAC 权限

### Casbin Model (RBAC)

```ini
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
```

### 权限标识

```
video:list:query          video:detail:query        video:status:update
review:task:query         review:task:approve       review:task:reject
creator:list:query        creator:status:update
user:list:query           user:list:create          user:list:update          user:list:delete
role:list:query           role:list:create          role:list:update          role:list:delete
menu:list:query           menu:list:create          menu:list:update          menu:list:delete
oplog:list:query          loginlog:list:query       dashboard:stat:query
```

### 预设角色

| 角色 | code | 核心权限 |
|------|------|---------|
| 超级管理员 | super_admin | 全部 |
| 审核员 | reviewer | review:*、video:query |
| 运营 | operator | video:*、creator:*、dashboard |

## 视频上传流程

```
客户端                        Go 后端                    MinIO/S3
  │                             │                          │
  ├─ POST /videos/upload-url ──→│ 签发预签名 URL            │
  │←── { uploadUrl, s3Key } ────│                          │
  │                             │                          │
  ├─ PUT uploadUrl + file ──────┼─────────────────────────→│
  │←── 200 ─────────────────────┼──────────────────────────│
  │                             │                          │
  ├─ POST /videos/confirm ─────→│ 写入 video 表            │
  │←── { video } ───────────────│  status = 待审核          │
```

## 视频状态流转

```
                  ┌─ approve ─→ 已发布(2) ─── 下架 ─→ 已下架(3)
上传 → 待审核(1) ─┤
                  └─ reject ──→ 已驳回(4) ─── 重新上传 ─→ 待审核(1)
```

## 中间件栈

```
Logger → Recovery → JWTAuth → Casbin RequirePermission
```

## API 路由

```
POST   /api/v1/auth/login                  # 公开

[JWTAuth]
POST   /api/v1/auth/logout

POST   /api/v1/videos/upload-url
POST   /api/v1/videos/confirm
GET    /api/v1/videos
GET    /api/v1/videos/:id
PUT    /api/v1/videos/:id/status

GET    /api/v1/review/tasks
GET    /api/v1/review/tasks/:id
POST   /api/v1/review/tasks/:id

GET    /api/v1/creators
GET    /api/v1/creators/:id
PUT    /api/v1/creators/:id/status

GET    /api/v1/dashboard/stats

GET    /api/v1/users
POST   /api/v1/users
PUT    /api/v1/users/:id
DELETE /api/v1/users/:id
PUT    /api/v1/users/:id/password

GET    /api/v1/roles
POST   /api/v1/roles
PUT    /api/v1/roles/:id
DELETE /api/v1/roles/:id

GET    /api/v1/menus
POST   /api/v1/menus
PUT    /api/v1/menus/:id
DELETE /api/v1/menus/:id

GET    /api/v1/op-logs
GET    /api/v1/login-logs
```

## 配置

```yaml
server:
  port: 8080

database:
  host: localhost
  port: 5432
  name: video_hub
  user: postgres
  password: postgres

redis:
  addr: localhost:6379

jwt:
  secret: dev-secret-key
  expire: 24h

s3:
  endpoint: http://localhost:9000
  bucket: video-hub
  region: us-east-1
  access_key: minioadmin
  secret_key: minioadmin
  presign_expire: 15m
```

## Lint

```yaml
# .golangci.yml
linters:
  enable:
    - errcheck
    - govet
    - staticcheck
    - unused
    - gosimple
    - ineffassign
    - misspell
    - gofmt
    - revive
```

## 测试策略

| 层 | 方式 |
|---|---|
| handler | httptest + 请求/响应断言 |
| service | 接口 mock（repo 接口化） |
| repo | pgxmock 或 testcontainers-go |
| 集成 | e2e 测试 |

## 本地开发

```yaml
# docker-compose.yaml
services:
  postgres:  # 5432
  redis:     # 6379
  minio:     # 9000 (API) + 9001 (Console)
```

```bash
docker-compose up -d
go run ./cmd/server
```
