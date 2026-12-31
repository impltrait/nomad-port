# Nomad Port

面向中国互联网与数字游民群体的高信噪比、强审核远程工作直招平台。坚持**企业营业执照 KYB 核验 + 岗前人工审帖 + 透明薪资与五险一金/EOR + 众包反假远程**。

## 技术架构

- **前端 (`apps/web`)**：Next.js 15 (App Router) + TypeScript + Tailwind CSS，遵循 `modern-web-guidance` 现代 Web 规范；重 SEO 页面采用 SSR / ISR + `JobPosting` JSON-LD 结构化数据，按角色严格隔离 C 端求职、B 端企业工作台与平台审核后台。
- **后端 (`apps/api`)**：Go 1.24 + Gin 分层架构（`handler -> service -> repository`），使用 `pgx/v5` + `sqlc` 风格类型安全原生 SQL（无 GORM），集成：
  - L2（Ristretto 本地内存）+ L3（Redis）多级缓存 + `singleflight` 防缓存击穿
  - Redis Lua 原子滑动窗口限流
  - 图形验证码（SVG + Redis 单次消费防重放）
  - 内容层防骗敏感词拦截、企业 KYB 与岗位先审后发事务状态机、不可变 `audit_logs` 审计日志与违规黑名单
  - Asynq 异步 Worker（Next.js ISR 按需刷新、企业信任分重算、新岗订阅企微推送、审核结果通知、过期岗位定时清理）
  - PostgreSQL 读写分离连接池，默认兼容 PgBouncer Transaction Pooling
- **基础设施 (`deploy/`)**：Docker Compose（PostgreSQL 16 + `pgvector` + `pg_trgm`、PgBouncer Transaction Pooling、Redis 7）、三端 Dockerfile 与 Nginx 反向代理配置。

---

## 本地命令行快速启动（Windows PowerShell）

> 前置要求：Go 1.24+、Node.js 22+、pnpm 10+、Docker Desktop（已启动）。

### 1. 启动基础设施（PostgreSQL + PgBouncer + Redis）

首次启动或需要清空重建数据库卷时执行：

```powershell
cd e:\hm-code-space\nomad-port
docker compose -f deploy/docker-compose.yml down -v
docker compose -f deploy/docker-compose.yml up -d
docker compose -f deploy/docker-compose.yml ps
```

日常重启（保留数据）直接执行：

```powershell
docker compose -f deploy/docker-compose.yml up -d
```

容器端口映射：
- PostgreSQL 16（含 `pgvector`）：`localhost:5432`
- PgBouncer（Transaction Pooling）：`localhost:16432`
- Redis 7：`localhost:16379`

### 2. 启动 Go API 服务（终端 1）

```powershell
cd e:\hm-code-space\nomad-port\apps\api
$env:ENV = "development"
$env:HTTP_ADDR = ":8080"
$env:DB_WRITER_DSN = "postgres://remotecn:remotecn_dev@localhost:16432/remotecn?sslmode=disable"
$env:DB_READER_DSN = "postgres://remotecn:remotecn_dev@localhost:16432/remotecn?sslmode=disable"
$env:DB_EXEC_MODE = "cache_describe"
$env:REDIS_ADDR = "localhost:16379"
$env:CORS_ALLOWED_ORIGINS = "http://localhost:3000"
go run ./cmd/server
```

启动后验证：`http://localhost:8080/readyz` 返回 `{"status":"ready"}`。

### 3. 启动 Asynq 异步 Worker（终端 2，可选）

```powershell
cd e:\hm-code-space\nomad-port\apps\api
$env:ENV = "development"
$env:DB_WRITER_DSN = "postgres://remotecn:remotecn_dev@localhost:16432/remotecn?sslmode=disable"
$env:DB_READER_DSN = "postgres://remotecn:remotecn_dev@localhost:16432/remotecn?sslmode=disable"
$env:DB_EXEC_MODE = "cache_describe"
$env:REDIS_ADDR = "localhost:16379"
go run ./cmd/worker
```

### 4. 启动 Next.js 前端（终端 3）

```powershell
cd e:\hm-code-space\nomad-port
pnpm install
pnpm dev:web
```

浏览器访问：`http://localhost:3000`

---

## 本地开发种子账号

以下账号仅随 `000002_seed.sql` 在本地开发环境初始化，默认密码均为 `RemoteCN@2026`（登录与注册均需填写图形验证码）：

| 角色 | 邮箱 | 说明 |
| --- | --- | --- |
| 平台管理员 (`admin`) | `admin@remotecn.local` | 可访问 `/admin/reviews/companies`、`/admin/reviews/jobs`，支持企业封禁与级联下架 |
| 内容审核员 (`reviewer`) | `reviewer@remotecn.local` | 可审核企业 KYB、岗位先审后发与众包反馈 |
| 已认证企业 HR (`seeker` + 已绑定 `approved` 企业) | `hr@xingyuncloud.local` | 顶部显示「企业工作台」与「发布远程岗」入口 |
| 普通求职者 (`seeker`) | `dev@remotecn.local` | 仅见 C 端求职页面，可通过页脚「企业招聘入驻」申请 KYB 认证 |

---

## 常用测试与构建命令

```powershell
# Go 单元测试
cd e:\hm-code-space\nomad-port\apps\api
go test -v ./...

# Go 编译服务端与 Worker
go build -o bin/server.exe ./cmd/server
go build -o bin/worker.exe ./cmd/worker

# 前端类型检查与生产构建
cd e:\hm-code-space\nomad-port
pnpm typecheck:web
pnpm build:web
```
