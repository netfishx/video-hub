# Video Hub Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a short video review admin backend in Go, covering RBAC (Casbin), video management with S3 presign upload, review workflow, and operation logging.

**Architecture:** Per-feature packages under `internal/`, shared utilities in `pkg/`. Standard handler→service→repo layering. sqlc for all SQL, Casbin for RBAC, async worker for operation logs.

**Tech Stack:** Go 1.26, chi/v5, PostgreSQL/pgx/v5, sqlc, Redis, Casbin, AWS S3 (MinIO local), Atlas, slog, golangci-lint

**Reference codebase:** `/Users/ethanwang/projects/FangKaServer/` — reuse patterns from `pkg/` layer

---

## Task 1: Project Scaffold

**Goal:** `go run ./cmd/server` starts and responds to health check.

**Files:**
- Create: `go.mod`, `go.sum`
- Create: `cmd/server/main.go`
- Create: `configs/config.yaml`
- Create: `docker-compose.yaml`
- Create: `.golangci.yml`
- Create: `.gitignore`

**Step 1: Initialize Go module**

```bash
cd /Users/ethanwang/projects/video-hub
go mod init github.com/ethanwang/video-hub
```

**Step 2: Create docker-compose.yaml**

```yaml
services:
  postgres:
    image: postgres:18
    ports:
      - "5432:5432"
    environment:
      POSTGRES_DB: video_hub
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    volumes:
      - pgdata:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  minio:
    image: minio/minio
    ports:
      - "9000:9000"
      - "9001:9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    command: server /data --console-address ":9001"
    volumes:
      - miniodata:/data

volumes:
  pgdata:
  miniodata:
```

**Step 3: Create configs/config.yaml**

```yaml
server:
  port: 8080

database:
  host: localhost
  port: 5432
  name: video_hub
  user: postgres
  password: postgres
  max_open_conns: 25
  max_idle_conns: 5

redis:
  addr: localhost:6379

jwt:
  secret: dev-secret-change-in-production
  expire: 24h

s3:
  endpoint: http://localhost:9000
  bucket: video-hub
  region: us-east-1
  access_key: minioadmin
  secret_key: minioadmin
  presign_expire: 15m

casbin:
  model_path: configs/casbin_model.conf
```

**Step 4: Create configs/casbin_model.conf**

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

**Step 5: Create cmd/server/main.go (minimal)**

```go
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	addr := ":8080"
	fmt.Printf("server starting on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
```

**Step 6: Create .golangci.yml**

```yaml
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

**Step 7: Create .gitignore**

```
server
*.exe
.env
*.log
tmp/
```

**Step 8: Install dependencies and verify**

```bash
go get github.com/go-chi/chi/v5
go mod tidy
go run ./cmd/server &
curl http://localhost:8080/health
# Expected: ok
kill %1
```

**Step 9: Run lint**

```bash
golangci-lint run
# Expected: no issues
```

**Step 10: Commit**

```bash
git add -A
git commit -m "feat: project scaffold — go mod, docker-compose, config, health check"
```

---

## Task 2: pkg Layer — Shared Utilities

**Goal:** Port core utilities from FangKaServer, adapted for video-hub.

**Files:**
- Create: `pkg/logger/logger.go`
- Create: `pkg/errcode/errcode.go`
- Create: `pkg/errcode/codes.go`
- Create: `pkg/response/response.go`
- Create: `pkg/httputil/httputil.go`
- Create: `pkg/httputil/pagination.go`
- Test: `pkg/errcode/errcode_test.go`
- Test: `pkg/response/response_test.go`
- Test: `pkg/httputil/httputil_test.go`

**Reference:** `/Users/ethanwang/projects/FangKaServer/pkg/`

**Step 1: Write tests for errcode**

```go
// pkg/errcode/errcode_test.go
func TestErrorInterface(t *testing.T) {
    e := New(400, 1001, "bad request")
    assert e.Error() == "1001: bad request"
    assert e.HTTPStatus == 400
}
```

**Step 2: Implement pkg/errcode/errcode.go**

Port `Error` struct + `New()` from FangKaServer `pkg/errcode/errcode.go`.

**Step 3: Implement pkg/errcode/codes.go**

Define error codes for video-hub modules:

```go
// 通用 1xxx
ErrBadRequest, ErrUnauthorized, ErrForbidden, ErrNotFound, ErrInternal

// 认证 2xxx
ErrWrongPassword, ErrTokenExpired, ErrTokenInvalid, ErrUserDisabled

// 用户/角色/菜单 3xxx
ErrUserNotFound, ErrUserExists, ErrRoleNotFound, ErrRoleInUse, ErrMenuNotFound

// 视频 4xxx
ErrVideoNotFound, ErrInvalidVideoStatus, ErrPresignFailed

// 审核 5xxx
ErrReviewNotFound, ErrAlreadyReviewed

// 创作者 6xxx
ErrCreatorNotFound, ErrCreatorBanned
```

**Step 4: Write tests for response**

```go
// pkg/response/response_test.go
func TestOK(t *testing.T) { ... }
func TestFromError(t *testing.T) { ... }
func TestNewPage(t *testing.T) { ... }
```

**Step 5: Implement pkg/response/response.go**

Port `R`, `OK()`, `Fail()`, `FailCode()`, `FromError()`, `FromServiceErr()`, `Page`, `NewPage()`, `ParseIDParam()`, `ParsePagination()` from FangKaServer.

**Step 6: Write tests for httputil**

```go
// pkg/httputil/httputil_test.go
func TestBind(t *testing.T) { ... }
func TestJSON(t *testing.T) { ... }
func TestRemoteIP(t *testing.T) { ... }
func TestParseOffsetPagination(t *testing.T) { ... }
```

**Step 7: Implement pkg/httputil/**

Port `Bind()`, `JSON()`, `String()`, `Error()`, `RemoteIP()`, `RealIP()` from FangKaServer `pkg/httputil/httputil.go`.
Port `ParseOffsetPagination()` from FangKaServer `pkg/httputil/pagination.go`.

**Step 8: Implement pkg/logger/logger.go**

Port `Init()` from FangKaServer — slog JSON handler with service/version attributes.

**Step 9: Run all tests**

```bash
go test ./pkg/... -v
# Expected: all PASS
```

**Step 10: Lint and commit**

```bash
golangci-lint run
git add pkg/
git commit -m "feat: add pkg layer — errcode, response, httputil, logger"
```

---

## Task 3: Database Schema + sqlc

**Goal:** `schema.sql` with all tables, sqlc generates query code.

**Files:**
- Create: `schema.sql`
- Create: `sqlc.yaml`
- Create: `internal/db/queries/user.sql`
- Create: `internal/db/queries/role.sql`
- Create: `internal/db/queries/menu.sql`
- Create: `internal/db/queries/video.sql`
- Create: `internal/db/queries/review.sql`
- Create: `internal/db/queries/creator.sql`
- Create: `internal/db/queries/oplog.sql`
- Create: `internal/db/queries/loginlog.sql`
- Create: `internal/db/queries/dashboard.sql`
- Generated: `internal/db/*.go` (sqlc output, read-only)

**Step 1: Create schema.sql**

Copy all CREATE TABLE statements from the design document (sys_user, sys_role, sys_menu, sys_user_role, sys_role_menu, creator, video, review_record, sys_op_log, sys_login_log). Add indexes:

```sql
-- Indexes
CREATE INDEX idx_video_status ON video(status);
CREATE INDEX idx_video_creator_id ON video(creator_id);
CREATE INDEX idx_video_created_at ON video(created_at DESC);
CREATE INDEX idx_review_record_video_id ON review_record(video_id);
CREATE INDEX idx_sys_op_log_created_at ON sys_op_log(created_at DESC);
CREATE INDEX idx_sys_login_log_created_at ON sys_login_log(created_at DESC);
```

**Step 2: Create sqlc.yaml**

```yaml
version: "2"
sql:
  - engine: "postgresql"
    queries: "internal/db/queries/"
    schema: "schema.sql"
    gen:
      go:
        package: "db"
        out: "internal/db"
        sql_package: "pgx/v5"
        emit_json_tags: true
        emit_empty_slices: true
```

**Step 3: Write sqlc queries for user**

```sql
-- internal/db/queries/user.sql

-- name: GetUserByUsername :one
SELECT * FROM sys_user WHERE username = $1;

-- name: GetUserByID :one
SELECT * FROM sys_user WHERE id = $1;

-- name: ListUsers :many
SELECT * FROM sys_user ORDER BY id DESC LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT count(*) FROM sys_user;

-- name: CreateUser :one
INSERT INTO sys_user (username, password_hash, nickname, email, phone, status)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: UpdateUser :exec
UPDATE sys_user SET nickname = $2, email = $3, phone = $4, status = $5, updated_at = now()
WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE sys_user SET password_hash = $2, updated_at = now() WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM sys_user WHERE id = $1;

-- name: GetUserRoleIDs :many
SELECT role_id FROM sys_user_role WHERE user_id = $1;

-- name: SetUserRoles :exec
DELETE FROM sys_user_role WHERE user_id = $1;

-- name: AddUserRole :exec
INSERT INTO sys_user_role (user_id, role_id) VALUES ($1, $2);
```

**Step 4: Write sqlc queries for role**

```sql
-- internal/db/queries/role.sql

-- name: GetRoleByID :one
SELECT * FROM sys_role WHERE id = $1;

-- name: GetRoleByCode :one
SELECT * FROM sys_role WHERE code = $1;

-- name: ListRoles :many
SELECT * FROM sys_role ORDER BY sort, id;

-- name: CountRoles :one
SELECT count(*) FROM sys_role;

-- name: CreateRole :one
INSERT INTO sys_role (name, code, sort, status) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateRole :exec
UPDATE sys_role SET name = $2, code = $3, sort = $4, status = $5, updated_at = now()
WHERE id = $1;

-- name: DeleteRole :exec
DELETE FROM sys_role WHERE id = $1;

-- name: GetRoleMenuIDs :many
SELECT menu_id FROM sys_role_menu WHERE role_id = $1;

-- name: DeleteRoleMenus :exec
DELETE FROM sys_role_menu WHERE role_id = $1;

-- name: AddRoleMenu :exec
INSERT INTO sys_role_menu (role_id, menu_id) VALUES ($1, $2);

-- name: CountUsersByRoleID :one
SELECT count(*) FROM sys_user_role WHERE role_id = $1;

-- name: GetRolePermissions :many
SELECT m.perms FROM sys_role_menu rm
JOIN sys_menu m ON rm.menu_id = m.id
WHERE rm.role_id = $1 AND m.type = 3 AND m.status = 1 AND m.perms != '';

-- name: GetUserPermissions :many
SELECT DISTINCT m.perms FROM sys_user_role ur
JOIN sys_role_menu rm ON ur.role_id = rm.role_id
JOIN sys_role r ON ur.role_id = r.id
JOIN sys_menu m ON rm.menu_id = m.id
WHERE ur.user_id = $1 AND r.status = 1 AND m.type = 3 AND m.status = 1 AND m.perms != '';
```

**Step 5: Write sqlc queries for menu**

```sql
-- internal/db/queries/menu.sql

-- name: GetMenuByID :one
SELECT * FROM sys_menu WHERE id = $1;

-- name: ListMenus :many
SELECT * FROM sys_menu ORDER BY sort, id;

-- name: CreateMenu :one
INSERT INTO sys_menu (parent_id, name, type, path, icon, sort, perms, status)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: UpdateMenu :exec
UPDATE sys_menu SET parent_id = $2, name = $3, type = $4, path = $5, icon = $6,
    sort = $7, perms = $8, status = $9, updated_at = now()
WHERE id = $1;

-- name: DeleteMenu :exec
DELETE FROM sys_menu WHERE id = $1;

-- name: CountChildMenus :one
SELECT count(*) FROM sys_menu WHERE parent_id = $1;

-- name: CountRoleMenusByMenuID :one
SELECT count(*) FROM sys_role_menu WHERE menu_id = $1;
```

**Step 6: Write sqlc queries for video**

```sql
-- internal/db/queries/video.sql

-- name: GetVideoByID :one
SELECT * FROM video WHERE id = $1;

-- name: ListVideos :many
SELECT v.*, c.nickname as creator_name FROM video v
JOIN creator c ON v.creator_id = c.id
ORDER BY v.created_at DESC LIMIT $1 OFFSET $2;

-- name: ListVideosByStatus :many
SELECT v.*, c.nickname as creator_name FROM video v
JOIN creator c ON v.creator_id = c.id
WHERE v.status = $3
ORDER BY v.created_at DESC LIMIT $1 OFFSET $2;

-- name: CountVideos :one
SELECT count(*) FROM video;

-- name: CountVideosByStatus :one
SELECT count(*) FROM video WHERE status = $1;

-- name: CreateVideo :one
INSERT INTO video (s3_key, file_url, file_name, file_size, mime_type, title, description,
    thumbnail_url, duration, tags, status, creator_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING *;

-- name: UpdateVideoStatus :exec
UPDATE video SET status = $2, updated_at = now() WHERE id = $1;
```

**Step 7: Write sqlc queries for review**

```sql
-- internal/db/queries/review.sql

-- name: ListPendingVideos :many
SELECT v.*, c.nickname as creator_name FROM video v
JOIN creator c ON v.creator_id = c.id
WHERE v.status = 1
ORDER BY v.created_at ASC LIMIT $1 OFFSET $2;

-- name: CountPendingVideos :one
SELECT count(*) FROM video WHERE status = 1;

-- name: CreateReviewRecord :one
INSERT INTO review_record (video_id, reviewer_id, action, reason)
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: ListReviewRecordsByVideoID :many
SELECT rr.*, su.nickname as reviewer_name FROM review_record rr
JOIN sys_user su ON rr.reviewer_id = su.id
WHERE rr.video_id = $1
ORDER BY rr.created_at DESC;
```

**Step 8: Write sqlc queries for creator**

```sql
-- internal/db/queries/creator.sql

-- name: GetCreatorByID :one
SELECT * FROM creator WHERE id = $1;

-- name: ListCreators :many
SELECT * FROM creator ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CountCreators :one
SELECT count(*) FROM creator;

-- name: CreateCreator :one
INSERT INTO creator (username, nickname, avatar_url, phone, status)
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: UpdateCreatorStatus :exec
UPDATE creator SET status = $2, updated_at = now() WHERE id = $1;

-- name: IncrCreatorVideoCount :exec
UPDATE creator SET video_count = video_count + 1, updated_at = now() WHERE id = $1;

-- name: IncrCreatorPublishedCount :exec
UPDATE creator SET published_count = published_count + 1, updated_at = now() WHERE id = $1;
```

**Step 9: Write sqlc queries for oplog + loginlog**

```sql
-- internal/db/queries/oplog.sql

-- name: CreateOpLog :exec
INSERT INTO sys_op_log (user_id, username, nickname, module, action, method, path, ip,
    user_agent, request_body, status_code, duration_ms)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: ListOpLogs :many
SELECT * FROM sys_op_log ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CountOpLogs :one
SELECT count(*) FROM sys_op_log;
```

```sql
-- internal/db/queries/loginlog.sql

-- name: CreateLoginLog :exec
INSERT INTO sys_login_log (username, ip, user_agent, status, message)
VALUES ($1, $2, $3, $4, $5);

-- name: ListLoginLogs :many
SELECT * FROM sys_login_log ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: CountLoginLogs :one
SELECT count(*) FROM sys_login_log;
```

**Step 10: Write sqlc queries for dashboard**

```sql
-- internal/db/queries/dashboard.sql

-- name: CountTodayPendingVideos :one
SELECT count(*) FROM video WHERE status = 1 AND created_at >= CURRENT_DATE;

-- name: CountTodayReviewed :one
SELECT count(*) FROM review_record WHERE created_at >= CURRENT_DATE;

-- name: CountTodayApproved :one
SELECT count(*) FROM review_record WHERE action = 'approve' AND created_at >= CURRENT_DATE;

-- name: CountVideosByStatusGroup :many
SELECT status, count(*) as count FROM video GROUP BY status;
```

**Step 11: Install sqlc deps, generate**

```bash
go get github.com/jackc/pgx/v5
sqlc generate
```

**Step 12: Verify generation, commit**

```bash
ls internal/db/*.go
# Expected: db.go, models.go, querier.go, user.sql.go, role.sql.go, etc.
golangci-lint run
git add schema.sql sqlc.yaml internal/db/ go.mod go.sum
git commit -m "feat: add schema.sql + sqlc queries for all modules"
```

---

## Task 4: Config Loading

**Goal:** `internal/config` loads YAML config with env override.

**Files:**
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

**Reference:** `/Users/ethanwang/projects/FangKaServer/internal/config/`

**Step 1: Write test for config loading**

Test that YAML file is parsed correctly and env vars override values.

**Step 2: Implement config.go**

```go
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    Redis    RedisConfig
    JWT      JWTConfig
    S3       S3Config
    Casbin   CasbinConfig
}

func Load(path string) (*Config, error)
```

Use `gopkg.in/yaml.v3` + `os.Getenv` overrides for sensitive fields (database password, jwt secret, s3 keys).

**Step 3: Run test, lint, commit**

```bash
go test ./internal/config/ -v
golangci-lint run
git add internal/config/
git commit -m "feat: add config loading with YAML + env override"
```

---

## Task 5: Auth + JWT + Login

**Goal:** POST /api/v1/auth/login returns JWT token. Login log is recorded.

**Files:**
- Create: `internal/auth/jwt.go`
- Create: `internal/auth/claims.go`
- Create: `internal/auth/handler.go`
- Create: `internal/auth/service.go`
- Create: `internal/auth/types.go`
- Create: `internal/loginlog/service.go`
- Create: `pkg/middleware/jwt.go`
- Create: `pkg/middleware/context.go`
- Test: `internal/auth/jwt_test.go`
- Test: `internal/auth/handler_test.go`
- Test: `pkg/middleware/jwt_test.go`

**Reference:**
- `/Users/ethanwang/projects/FangKaServer/internal/auth/jwt.go` — JWT service
- `/Users/ethanwang/projects/FangKaServer/pkg/middleware/auth.go` — JWT middleware
- `/Users/ethanwang/projects/FangKaServer/pkg/middleware/context.go` — context helpers

**Step 1: Write JWT service tests**

Test `Generate()` and `Parse()` round-trip, expired token, invalid signature.

**Step 2: Implement internal/auth/claims.go**

```go
type Claims struct {
    UserID   int64  `json:"user_id"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}
```

Simpler than FangKaServer — no UserType/TenantID (Casbin handles permissions).

**Step 3: Implement internal/auth/jwt.go**

Port from FangKaServer `internal/auth/jwt.go`. `NewJWTService()`, `Generate()`, `Parse()`.

**Step 4: Run JWT tests**

```bash
go test ./internal/auth/ -run TestJWT -v
```

**Step 5: Write JWT middleware tests**

Test: valid token → next called with claims in context. Missing/invalid token → 401.

**Step 6: Implement pkg/middleware/jwt.go + context.go**

Port from FangKaServer. `JWTAuth(parser)`, `GetClaims(r)`, `SetClaims(r, c)`.

**Step 7: Run middleware tests**

```bash
go test ./pkg/middleware/ -v
```

**Step 8: Implement loginlog/service.go**

```go
type Service struct { q *db.Queries }
func (s *Service) Record(ctx context.Context, params db.CreateLoginLogParams) error
```

**Step 9: Implement auth handler + service**

```go
// types.go
type LoginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}
type LoginResponse struct {
    Token string `json:"token"`
}

// service.go — Authenticate(): verify password (bcrypt), return token
// handler.go — POST /login: bind, authenticate, record login log, return token
```

**Step 10: Write auth handler test**

Use httptest. Mock db queries. Test login success → 200 + token. Wrong password → 401.

**Step 11: Run all tests, commit**

```bash
go test ./internal/auth/ ./internal/loginlog/ ./pkg/middleware/ -v
golangci-lint run
git add internal/auth/ internal/loginlog/ pkg/middleware/
git commit -m "feat: add auth — JWT login, middleware, login log"
```

---

## Task 6: Casbin RBAC Middleware

**Goal:** `RequirePermission("video:list", "query")` middleware that checks Casbin.

**Files:**
- Create: `pkg/middleware/casbin.go`
- Test: `pkg/middleware/casbin_test.go`

**Step 1: Install Casbin deps**

```bash
go get github.com/casbin/casbin/v2
go get github.com/casbin/casbin/v2/model
```

Note: For pgx adapter, evaluate `github.com/cychiuae/casbin-pgx-adapter` or `github.com/pckhoi/casbin-pgx-adapter`. If neither supports pgx/v5 well, use file adapter for dev and add DB adapter later.

**Step 2: Write middleware test**

Test with in-memory Casbin model + string adapter:
- User with permission → 200
- User without permission → 403
- super_admin role → always passes

**Step 3: Implement pkg/middleware/casbin.go**

```go
func RequirePermission(e *casbin.Enforcer, obj, act string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims := GetClaims(r)
            if claims == nil {
                response.FromError(w, errcode.ErrUnauthorized)
                return
            }
            sub := fmt.Sprintf("user:%d", claims.UserID)
            ok, err := e.Enforce(sub, obj, act)
            if err != nil || !ok {
                response.FromError(w, errcode.ErrForbidden)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

**Step 4: Run tests, commit**

```bash
go test ./pkg/middleware/ -v
golangci-lint run
git add pkg/middleware/casbin.go pkg/middleware/casbin_test.go
git commit -m "feat: add Casbin RequirePermission middleware"
```

---

## Task 7: Async Worker + OpLog

**Goal:** Operation log middleware that writes via async worker.

**Files:**
- Create: `pkg/worker/worker.go`
- Create: `internal/oplog/service.go`
- Create: `internal/oplog/handler.go`
- Create: `internal/oplog/types.go`
- Create: `pkg/middleware/oplog.go`
- Test: `pkg/worker/worker_test.go`
- Test: `internal/oplog/handler_test.go`

**Reference:** `/Users/ethanwang/projects/FangKaServer/pkg/worker/worker.go`

**Step 1: Write worker tests**

Test: submit items → handler receives batch. Flush on timeout. Graceful shutdown drains.

**Step 2: Implement pkg/worker/worker.go**

Port generic `Worker[T]` from FangKaServer. `New()`, `Start()`, `Submit()`, `Done()`.

**Step 3: Run worker tests**

```bash
go test ./pkg/worker/ -v
```

**Step 4: Implement oplog service**

```go
type Service struct {
    q *db.Queries
    w *worker.Worker[db.CreateOpLogParams]
}

func NewService(q *db.Queries) *Service  // creates worker, bufSize=256, batchSize=50, flush=5s
func (s *Service) Start(ctx context.Context)
func (s *Service) Record(entry db.CreateOpLogParams)  // calls w.Submit
```

**Step 5: Implement oplog handler**

```go
// GET /api/v1/op-logs — list with pagination
func (h *Handler) List(w http.ResponseWriter, r *http.Request)
```

**Step 6: Implement oplog middleware**

```go
// pkg/middleware/oplog.go
// Wraps ResponseWriter to capture status code + duration.
// After response, submits log entry to oplog.Service.Record().
// Extracts user info from claims, method/path/ip from request.
```

**Step 7: Run tests, commit**

```bash
go test ./pkg/worker/ ./internal/oplog/ -v
golangci-lint run
git add pkg/worker/ internal/oplog/ pkg/middleware/oplog.go
git commit -m "feat: add async worker + operation log middleware"
```

---

## Task 8: User Management (CRUD)

**Goal:** Full admin user CRUD with role assignment.

**Files:**
- Create: `internal/user/handler.go`
- Create: `internal/user/service.go`
- Create: `internal/user/types.go`
- Test: `internal/user/handler_test.go`
- Test: `internal/user/service_test.go`

**Step 1: Define types.go**

```go
type CreateUserRequest struct {
    Username string  `json:"username"`
    Password string  `json:"password"`
    Nickname string  `json:"nickname"`
    Email    string  `json:"email"`
    Phone    string  `json:"phone"`
    Status   int16   `json:"status"`
    RoleIDs  []int64 `json:"role_ids"`
}

type UpdateUserRequest struct {
    Nickname string  `json:"nickname"`
    Email    string  `json:"email"`
    Phone    string  `json:"phone"`
    Status   int16   `json:"status"`
    RoleIDs  []int64 `json:"role_ids"`
}

type ResetPasswordRequest struct {
    Password string `json:"password"`
}

type UserResponse struct { /* fields from sys_user + role_ids */ }
```

**Step 2: Write service tests**

Test Create (bcrypt hash, assign roles), Update, Delete, ResetPassword. Use pgxmock.

**Step 3: Implement service.go**

- `List(ctx, offset, limit)` → `([]UserResponse, int64, error)`
- `GetByID(ctx, id)` → `(*UserResponse, error)`
- `Create(ctx, req)` → `(*UserResponse, error)` — bcrypt password, insert user, assign roles, sync Casbin
- `Update(ctx, id, req)` → error — update user, reassign roles, reload Casbin
- `Delete(ctx, id)` → error — check not self-delete
- `ResetPassword(ctx, id, req)` → error

**Step 4: Run service tests**

**Step 5: Write handler tests**

Use httptest. Test each endpoint returns correct status and body.

**Step 6: Implement handler.go**

```go
func (h *Handler) Routes() chi.Router {
    r := chi.NewRouter()
    r.Get("/", h.List)
    r.Post("/", h.Create)
    r.Get("/{id}", h.GetByID)
    r.Put("/{id}", h.Update)
    r.Delete("/{id}", h.Delete)
    r.Put("/{id}/password", h.ResetPassword)
    return r
}
```

**Step 7: Run all tests, commit**

```bash
go test ./internal/user/ -v
golangci-lint run
git add internal/user/
git commit -m "feat: add user management — CRUD + role assignment"
```

---

## Task 9: Role Management (CRUD + Casbin Sync)

**Goal:** Role CRUD. Updating role-menu bindings syncs Casbin policies.

**Files:**
- Create: `internal/role/handler.go`
- Create: `internal/role/service.go`
- Create: `internal/role/types.go`
- Test: `internal/role/handler_test.go`
- Test: `internal/role/service_test.go`

**Step 1: Define types**

```go
type CreateRoleRequest struct {
    Name    string  `json:"name"`
    Code    string  `json:"code"`
    Sort    int     `json:"sort"`
    Status  int16   `json:"status"`
    MenuIDs []int64 `json:"menu_ids"`
}
```

**Step 2: Write service tests**

Key test: after Create/Update role with menu_ids, Casbin `e.GetPermissionsForUser("role:<code>")` returns correct policies.

**Step 3: Implement service.go**

- `Create()` — insert role, bind menus, sync Casbin policies from menu perms
- `Update()` — update role, rebind menus, `e.RemoveFilteredPolicy(0, "role:<code>")` then re-add, `e.LoadPolicy()`
- `Delete()` — check no users assigned (`CountUsersByRoleID`), delete role + menu bindings, remove Casbin policies

**Step 4: Implement handler.go with Routes()**

**Step 5: Run tests, commit**

```bash
go test ./internal/role/ -v
golangci-lint run
git add internal/role/
git commit -m "feat: add role management — CRUD + Casbin policy sync"
```

---

## Task 10: Menu Management (Tree CRUD)

**Goal:** Tree-structured menu CRUD. Returns nested tree for frontend.

**Files:**
- Create: `internal/menu/handler.go`
- Create: `internal/menu/service.go`
- Create: `internal/menu/types.go`
- Test: `internal/menu/service_test.go`

**Step 1: Define types**

```go
type MenuTree struct {
    ID       int64      `json:"id"`
    ParentID int64      `json:"parent_id"`
    Name     string     `json:"name"`
    Type     int16      `json:"type"`
    Path     string     `json:"path"`
    Icon     string     `json:"icon"`
    Sort     int        `json:"sort"`
    Perms    string     `json:"perms"`
    Status   int16      `json:"status"`
    Children []MenuTree `json:"children"`
}
```

**Step 2: Write tree-building test**

Flat list → nested tree. Test root nodes, children ordering by sort.

**Step 3: Implement service.go**

- `List()` — fetch all menus, build tree in memory (parent_id=0 are roots)
- `Create()` — insert menu
- `Update()` — update menu
- `Delete()` — check no children (`CountChildMenus`), check no role bindings (`CountRoleMenusByMenuID`)

**Step 4: Implement handler.go**

**Step 5: Run tests, commit**

```bash
go test ./internal/menu/ -v
golangci-lint run
git add internal/menu/
git commit -m "feat: add menu management — tree CRUD"
```

---

## Task 11: Video Management + S3 Presign

**Goal:** Video CRUD + S3 presigned URL generation + confirm upload.

**Files:**
- Create: `internal/video/handler.go`
- Create: `internal/video/service.go`
- Create: `internal/video/s3.go`
- Create: `internal/video/types.go`
- Test: `internal/video/handler_test.go`
- Test: `internal/video/s3_test.go`

**Step 1: Install AWS SDK**

```bash
go get github.com/aws/aws-sdk-go-v2
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/s3
go get github.com/aws/aws-sdk-go-v2/credentials
```

**Step 2: Implement s3.go**

```go
type S3Client struct {
    client       *s3.Client
    presignClient *s3.PresignClient
    bucket       string
    presignTTL   time.Duration
}

func NewS3Client(cfg S3Config) (*S3Client, error)

func (c *S3Client) GeneratePresignURL(key, contentType string) (uploadURL, fileURL string, err error)
// key format: "videos/source/{creator_id}/{uuid}/{filename}"
```

**Step 3: Write S3 presign test**

Test with MinIO (if docker-compose up) or mock. Verify returned URL is valid.

**Step 4: Define types**

```go
type UploadURLRequest struct {
    FileName    string `json:"file_name"`
    ContentType string `json:"content_type"`
    CreatorID   int64  `json:"creator_id"`
}
type UploadURLResponse struct {
    UploadURL string `json:"upload_url"`
    FileURL   string `json:"file_url"`
    S3Key     string `json:"s3_key"`
}

type ConfirmUploadRequest struct {
    S3Key       string   `json:"s3_key"`
    FileName    string   `json:"file_name"`
    FileSize    int64    `json:"file_size"`
    MimeType    string   `json:"mime_type"`
    Title       string   `json:"title"`
    Description string   `json:"description"`
    Duration    int      `json:"duration"`
    Tags        []string `json:"tags"`
    CreatorID   int64    `json:"creator_id"`
}
```

**Step 5: Implement service.go**

- `GenerateUploadURL(req)` → generate s3Key, call s3Client.GeneratePresignURL
- `ConfirmUpload(req)` → insert video (status=1 待审核), increment creator.video_count
- `List(offset, limit, status)` → videos with creator name
- `GetByID(id)` → video detail
- `UpdateStatus(id, status)` → validate status transition, update

**Step 6: Implement handler.go**

```go
func (h *Handler) Routes() chi.Router {
    r := chi.NewRouter()
    r.Post("/upload-url", h.GenerateUploadURL)
    r.Post("/confirm", h.ConfirmUpload)
    r.Get("/", h.List)
    r.Get("/{id}", h.GetByID)
    r.Put("/{id}/status", h.UpdateStatus)
    return r
}
```

**Step 7: Write handler tests, run all tests, commit**

```bash
go test ./internal/video/ -v
golangci-lint run
git add internal/video/
git commit -m "feat: add video management — CRUD + S3 presign upload"
```

---

## Task 12: Review Module

**Goal:** Review work queue — list pending, approve/reject with reason.

**Files:**
- Create: `internal/review/handler.go`
- Create: `internal/review/service.go`
- Create: `internal/review/types.go`
- Test: `internal/review/service_test.go`
- Test: `internal/review/handler_test.go`

**Step 1: Define types**

```go
type ReviewRequest struct {
    Action string `json:"action"` // "approve" or "reject"
    Reason string `json:"reason"` // required when reject
}

type ReviewTaskDetail struct {
    Video         VideoInfo      `json:"video"`
    Creator       CreatorInfo    `json:"creator"`
    ReviewRecords []ReviewRecord `json:"review_records"`
}
```

**Step 2: Write service tests**

Key tests:
- Approve → video status changes to 2, creator.published_count + 1, review_record created
- Reject → video status changes to 4, review_record created with reason
- Approve non-pending video → error

**Step 3: Implement service.go**

- `ListPending(offset, limit)` → pending videos queue
- `GetDetail(videoID)` → video + creator + review history
- `Review(videoID, reviewerID, req)` → validate video is pending, update status, create record, update creator counts

Use a transaction for Review: `BEGIN → update video status → insert review_record → update creator counts → COMMIT`.

**Step 4: Implement handler.go**

```go
func (h *Handler) Routes() chi.Router {
    r := chi.NewRouter()
    r.Get("/tasks", h.ListPending)
    r.Get("/tasks/{id}", h.GetDetail)
    r.Post("/tasks/{id}", h.Review)
    return r
}
```

**Step 5: Run tests, commit**

```bash
go test ./internal/review/ -v
golangci-lint run
git add internal/review/
git commit -m "feat: add review module — pending queue, approve/reject"
```

---

## Task 13: Creator + Dashboard + LoginLog Handler

**Goal:** Creator management, dashboard stats, login log list.

**Files:**
- Create: `internal/creator/handler.go`
- Create: `internal/creator/service.go`
- Create: `internal/creator/types.go`
- Create: `internal/dashboard/handler.go`
- Create: `internal/dashboard/service.go`
- Create: `internal/dashboard/types.go`
- Create: `internal/loginlog/handler.go`
- Create: `internal/loginlog/types.go`
- Test: `internal/creator/service_test.go`
- Test: `internal/dashboard/service_test.go`

**Step 1: Implement creator module**

Straightforward CRUD:
- `List(offset, limit)` — creators list
- `GetByID(id)` — creator detail
- `UpdateStatus(id, status)` — ban/unban

**Step 2: Implement dashboard module**

```go
type StatsResponse struct {
    TodayPending   int64           `json:"today_pending"`
    TodayReviewed  int64           `json:"today_reviewed"`
    TodayApproved  int64           `json:"today_approved"`
    ApprovalRate   float64         `json:"approval_rate"`   // today_approved / today_reviewed
    StatusCounts   []StatusCount   `json:"status_counts"`
}
```

Single handler: `GET /dashboard/stats` → aggregate from dashboard queries.

**Step 3: Implement loginlog handler**

Add `List` handler to existing loginlog service: `GET /login-logs` with pagination.

**Step 4: Run tests, commit**

```bash
go test ./internal/creator/ ./internal/dashboard/ ./internal/loginlog/ -v
golangci-lint run
git add internal/creator/ internal/dashboard/ internal/loginlog/
git commit -m "feat: add creator management, dashboard stats, login log list"
```

---

## Task 14: Server Wiring + Route Registration

**Goal:** Wire everything in `internal/server/` and `cmd/server/main.go`. Server starts and all routes are registered.

**Files:**
- Create: `internal/server/server.go`
- Create: `internal/server/routes.go`
- Modify: `cmd/server/main.go`

**Step 1: Implement internal/server/server.go**

```go
type Server struct {
    cfg      *config.Config
    db       *pgxpool.Pool
    rdb      *redis.Client
    enforcer *casbin.Enforcer
    jwt      *auth.JWTService
    s3       *video.S3Client
    oplogSvc *oplog.Service
    router   chi.Router
}

func New(cfg *config.Config) (*Server, error)
// Initialize: pgxpool, redis, casbin enforcer, jwt service, s3 client, oplog worker

func (s *Server) Start(ctx context.Context) error
// Start oplog worker, listen on cfg.Server.Port

func (s *Server) Shutdown(ctx context.Context) error
// Graceful shutdown: HTTP server, oplog worker, DB pool, Redis
```

**Step 2: Implement internal/server/routes.go**

```go
func (s *Server) setupRoutes() {
    r := chi.NewRouter()

    // Global middleware
    r.Use(chimw.Logger)
    r.Use(chimw.Recoverer)

    r.Get("/health", healthCheck)

    r.Route("/api/v1", func(r chi.Router) {
        // Public
        r.Post("/auth/login", authHandler.Login)

        // Protected
        r.Group(func(r chi.Router) {
            r.Use(middleware.JWTAuth(s.jwt))
            r.Use(middleware.OpLog(s.oplogSvc))

            r.Post("/auth/logout", authHandler.Logout)

            r.Route("/videos", videoHandler.Routes())   // each with RequirePermission
            r.Route("/review", reviewHandler.Routes())
            r.Route("/creators", creatorHandler.Routes())
            r.Get("/dashboard/stats", dashboardHandler.Stats)

            r.Route("/users", userHandler.Routes())
            r.Route("/roles", roleHandler.Routes())
            r.Route("/menus", menuHandler.Routes())

            r.Get("/op-logs", oplogHandler.List)
            r.Get("/login-logs", loginlogHandler.List)
        })
    })

    s.router = r
}
```

**Step 3: Update cmd/server/main.go**

```go
func main() {
    cfg, err := config.Load("configs/config.yaml")
    // ...
    logger.Init(os.Stdout, "video-hub", "0.1.0")

    srv, err := server.New(cfg)
    // ...

    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    go func() { srv.Start(ctx) }()

    <-ctx.Done()
    srv.Shutdown(context.Background())
}
```

**Step 4: Verify compile**

```bash
go build ./cmd/server
# Expected: no errors
```

**Step 5: Start docker-compose and verify server**

```bash
docker-compose up -d
# Apply schema to postgres manually or via atlas
go run ./cmd/server &
curl http://localhost:8080/health
# Expected: ok
curl -X POST http://localhost:8080/api/v1/auth/login -d '{"username":"admin","password":"wrong"}'
# Expected: 401 or appropriate error
kill %1
```

**Step 6: Commit**

```bash
git add internal/server/ cmd/server/
git commit -m "feat: wire all modules — server startup + route registration"
```

---

## Task 15: Seed Data + Atlas Migration + E2E Smoke Test

**Goal:** Database migration works, seed data inserted, basic e2e flow passes.

**Files:**
- Create: `atlas.hcl`
- Create: `internal/e2e/setup_test.go`
- Create: `internal/e2e/auth_test.go`
- Create: `internal/e2e/review_flow_test.go`
- Create: `scripts/seed.sql`

**Step 1: Create atlas.hcl**

```hcl
env "local" {
  src = "file://schema.sql"
  url = "postgres://postgres:postgres@localhost:5432/video_hub?sslmode=disable"
  dev = "docker://postgres/18"
  migration {
    dir = "file://migrations/atlas"
  }
}
```

**Step 2: Generate initial migration**

```bash
atlas migrate diff initial --env local
atlas migrate apply --env local
```

**Step 3: Create seed.sql**

Insert:
- super_admin user (username: admin, password: bcrypt hash of "admin123")
- 3 roles (super_admin, reviewer, operator)
- Menu tree with all permission nodes
- Role-menu bindings
- Casbin policies (or let the app sync on startup)
- Sample creators + videos for testing

```bash
psql postgres://postgres:postgres@localhost:5432/video_hub -f scripts/seed.sql
```

**Step 4: Write e2e auth test**

```go
// internal/e2e/auth_test.go
func TestLoginFlow(t *testing.T) {
    // POST /auth/login with admin/admin123 → 200, has token
    // Use token to GET /users → 200
    // Use token to GET /menus → 200, returns tree
}
```

**Step 5: Write e2e review flow test**

```go
// internal/e2e/review_flow_test.go
func TestReviewFlow(t *testing.T) {
    // Login as admin
    // POST /videos/confirm (mock a video entry) → 待审核
    // GET /review/tasks → includes the video
    // POST /review/tasks/:id {action: "approve"} → 200
    // GET /videos/:id → status = 已发布
}
```

**Step 6: Run e2e tests**

```bash
docker-compose up -d
go test ./internal/e2e/ -v -tags=e2e
```

**Step 7: Final lint + commit**

```bash
golangci-lint run
go test ./... -count=1
git add -A
git commit -m "feat: add Atlas migration, seed data, e2e smoke tests"
```

---

## Summary

| Task | Module | Depends On |
|------|--------|-----------|
| 1 | Project scaffold | — |
| 2 | pkg layer (errcode, response, httputil, logger) | 1 |
| 3 | Schema + sqlc | 1 |
| 4 | Config loading | 1 |
| 5 | Auth + JWT + Login | 2, 3, 4 |
| 6 | Casbin middleware | 2, 5 |
| 7 | Async worker + OpLog | 2, 3 |
| 8 | User CRUD | 5, 6 |
| 9 | Role CRUD + Casbin sync | 6, 8 |
| 10 | Menu tree CRUD | 6 |
| 11 | Video + S3 | 5, 3 |
| 12 | Review | 11 |
| 13 | Creator + Dashboard + LoginLog handler | 3, 5 |
| 14 | Server wiring | all above |
| 15 | Seed + Migration + E2E | 14 |

**Parallel opportunities:** Tasks 2, 3, 4 can run in parallel. Tasks 8, 10, 11 can run in parallel after 6 is done. Tasks 7, 13 are independent of RBAC tasks.
