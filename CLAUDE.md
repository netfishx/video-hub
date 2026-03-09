# CLAUDE.md

## 项目概述

Video Hub — 短视频审核管理后台，纯 Go API 后端。从零构建，练习用 Go 替代 Java 管理后台架构。

- **Go 版本**：1.26
- **Module**：`github.com/ethanwang/video-hub`

## 核心技术栈

| 层 | 技术 |
|---|---|
| HTTP 框架 | chi/v5（`go-chi/chi`，标准 `net/http` 中间件） |
| 数据库 | PostgreSQL 18 + pgx/v5 |
| SQL 生成 | sqlc（查询在 `internal/db/queries/`，schema 在 `schema.sql`） |
| 缓存 | Redis（go-redis/v9） |
| 认证 | JWT（golang-jwt/v5，HS256） |
| 权限 | Casbin（pgx adapter，RBAC 模型） |
| 对象存储 | AWS S3 预签名直传（本地 MinIO） |
| 数据库迁移 | Atlas（`atlas.hcl` + `migrations/atlas/`） |
| Lint | golangci-lint（`.golangci.yml`） |

## 构建命令

```bash
go run ./cmd/server              # 运行
go build -o server ./cmd/server  # 构建
go test ./...                    # 测试
golangci-lint run                # Lint
sqlc generate                    # 生成 sqlc 代码
atlas migrate diff --env local   # Atlas 迁移
docker-compose up -d             # 本地开发（Postgres + Redis + MinIO）
```

## 项目结构

```
├── cmd/server/              # 主服务入口
├── configs/config.yaml      # 配置文件（密钥仅为开发默认值，生产用环境变量）
├── internal/
│   ├── auth/                # 登录、JWT 签发
│   ├── user/                # 管理员 CRUD
│   ├── role/                # 角色 + Casbin 策略同步
│   ├── menu/                # 树形菜单 + 按钮权限
│   ├── video/               # 视频管理 + S3 预签名
│   ├── review/              # 审核工作台
│   ├── creator/             # 创作者管理
│   ├── dashboard/           # 统计报表
│   ├── oplog/               # 操作日志（异步 worker）
│   ├── loginlog/            # 登录日志
│   ├── config/              # 配置加载
│   ├── db/                  # sqlc 生成代码（只读）+ queries/
│   └── server/              # chi Router + 路由注册
├── pkg/
│   ├── errcode/             # 错误码（按模块分文件）
│   ├── httputil/            # Bind, JSON, Error, RemoteIP, ParseOffsetPagination
│   ├── response/            # 统一响应 R{Code,Msg,Data}
│   ├── middleware/          # JWT, Casbin 权限, 审计日志
│   ├── worker/              # 后台 worker 基类
│   └── logger/              # 结构化日志（slog）
├── schema.sql               # sqlc + Atlas 共同的 schema 真实来源
├── migrations/atlas/        # Atlas 数据库迁移文件
├── docs/plans/              # 设计文档
├── Dockerfile
└── docker-compose.yaml      # Postgres + Redis + MinIO
```

## 架构约定

### 标准分层

```
handler.go      # HTTP 处理器（chi Router）+ 路由注册
service.go      # 业务逻辑
repo.go         # 数据访问（调用 sqlc 生成的 Queries）
types.go        # 请求/响应 DTO
```

### 核心模式

- **统一响应**：`httputil.JSON(w, status, response.OK(data))` / `response.FromError(w, errcode.ErrXxx)`
- **错误码**：`pkg/errcode/` 定义，按模块分文件；service 层返回 `*errcode.Error`
- **认证**：`middleware.JWTAuth` 中间件 → `middleware.GetClaims(r)` 获取 claims
- **权限控制**：Casbin `e.Enforce(userId, resource, action)` 通过 `middleware.RequirePermission("video:list", "query")`
- **SQL**：所有查询用 sqlc，schema 变更先改 `schema.sql` 再 `sqlc generate`
- **迁移**：Atlas 管理，基线在 `migrations/atlas/`
- **分页**：`httputil.ParseOffsetPagination(r)` 返回 `(offset, limit)`

### 路由层级

```
/api/v1/auth/login       — 公开
/api/v1/{protected}/*    — JWTAuth + Casbin RequirePermission
```

### 中间件栈

```
Logger → Recovery → JWTAuth → Casbin RequirePermission
```

### RBAC 权限标识格式

```
模块:资源:操作
例：video:list:query, review:task:approve, creator:status:update
```

### 预设角色

| 角色 | code | 权限范围 |
|------|------|---------|
| 超级管理员 | super_admin | 全部 |
| 审核员 | reviewer | review:*, video:query |
| 运营 | operator | video:*, creator:*, dashboard |

## 注意事项

- `schema.sql` 是 sqlc 和 Atlas 共同的 schema 真实来源，改表结构只改这里
- sqlc 生成代码在 `internal/db/`，不要手动编辑
- Casbin 策略持久化到 PostgreSQL，角色/菜单变更时调用 `e.LoadPolicy()` 刷新
- 配置中的密钥/密码仅为开发默认值，生产环境通过环境变量覆盖
- 本地开发用 MinIO 替代 S3，docker-compose 一键启动
- 操作日志通过异步 worker 写入，不阻塞请求
