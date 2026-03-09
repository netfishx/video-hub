# Video Hub

短视频审核管理后台 — Go API 服务。

## 技术栈

- **Go 1.26** + chi/v5
- **PostgreSQL** + pgx/v5 + sqlc
- **Redis** (go-redis/v9)
- **Casbin** — RBAC 权限控制
- **AWS S3** — 预签名直传（本地 MinIO）
- **Atlas** — 数据库迁移
- **JWT** — 认证

## 功能模块

### 基础设施

| 模块 | 说明 |
|------|------|
| 用户管理 | 管理员 CRUD、密码重置 |
| 角色管理 | 角色 CRUD、菜单权限绑定 |
| 菜单管理 | 树形菜单、按钮级权限标识 |
| 操作日志 | 异步记录操作行为 |
| 登录日志 | 登录成功/失败记录 |

### 业务

| 模块 | 说明 |
|------|------|
| 视频管理 | 视频列表、详情、上下架 |
| 视频上传 | S3 预签名 URL 签发 + 确认回调 |
| 审核工作台 | 待审核队列、通过/驳回 |
| 创作者管理 | 创作者列表、封禁/解封 |
| Dashboard | 审核统计、视频趋势 |

## 快速开始

```bash
# 启动依赖（Postgres + Redis + MinIO）
docker-compose up -d

# 运行服务
go run ./cmd/server
```

## 开发命令

```bash
go run ./cmd/server              # 运行
go build -o server ./cmd/server  # 构建
go test ./...                    # 测试
golangci-lint run                # Lint
sqlc generate                    # 生成数据库代码
atlas migrate diff --env local   # 数据库迁移
```

## 项目结构

```
cmd/server/         主入口
internal/
  auth/             认证（JWT）
  user/             管理员
  role/             角色 + Casbin 策略
  menu/             树形菜单
  video/            视频 + S3
  review/           审核工作台
  creator/          创作者
  dashboard/        统计
  oplog/            操作日志
  loginlog/         登录日志
  config/           配置加载
  db/               sqlc 生成代码
  server/           路由注册
pkg/                公共库（errcode, httputil, response, middleware）
schema.sql          数据库 schema（真实来源）
migrations/atlas/   迁移文件
```

## API 概览

| 路径 | 说明 | 认证 |
|------|------|------|
| `POST /api/v1/auth/login` | 登录 | 无 |
| `/api/v1/videos/*` | 视频管理 + 上传 | JWT + 权限 |
| `/api/v1/review/*` | 审核工作台 | JWT + 权限 |
| `/api/v1/creators/*` | 创作者管理 | JWT + 权限 |
| `/api/v1/dashboard/*` | 统计面板 | JWT + 权限 |
| `/api/v1/users/*` | 用户管理 | JWT + 权限 |
| `/api/v1/roles/*` | 角色管理 | JWT + 权限 |
| `/api/v1/menus/*` | 菜单管理 | JWT + 权限 |
| `/api/v1/op-logs` | 操作日志 | JWT + 权限 |
| `/api/v1/login-logs` | 登录日志 | JWT + 权限 |

## 权限模型

基于 Casbin 的 RBAC，权限标识格式：`模块:资源:操作`

预设角色：

- **super_admin** — 全部权限
- **reviewer** — 审核相关
- **operator** — 视频 + 创作者 + 统计
