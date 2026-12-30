# Nomad Port（远程集 — 中国版 Remotive）

高信噪比、严选直招、信息透明、反“假远程 / 隐瞒外包”的中文远程工作招聘平台。

## 架构概览

- **`apps/web`**：Next.js 15 (App Router) + TypeScript + Tailwind CSS + shadcn 风格原子组件，重 SEO 页面（首页、岗位详情、分类聚合、企业信任档案）采用 SSR / ISR + `JobPosting` JSON-LD 结构化数据。
- **`apps/api`**：Go 1.24 + Gin 分层架构（`handler -> service -> repository`），使用 `pgx/v5` + `sqlc` 风格类型安全原生 SQL（无 GORM），集成：
  - L2（Ristretto 本地内存）+ L3（Redis）多级缓存 + `singleflight` 防缓存击穿
  - Redis Lua 原子滑动窗口限流
  - Asynq 异步 Worker（ISR 按需刷新、企业信任分重算、新岗订阅推送钩子、AI 向量化钩子、过期岗位定时扫描）
  - 读写分离连接池，默认兼容 PgBouncer Transaction Pooling
- **`deploy/`**：Docker Compose（PostgreSQL 16 + `pgvector` + `pg_trgm`、PgBouncer Transaction Pooling、Redis 7）、Dockerfile、Nginx 配置。

## 快速启动

```bash
# 1. 启动基础设施（会自动初始化 Schema 与种子数据）
make up

# 2. 复制环境变量
cp .env.example .env

# 3. 启动 Go API 与 Asynq Worker（另开两个终端）
make dev-api
make dev-worker

# 4. 安装并启动前端
pnpm install
make dev-web
```

访问：
- Web 主站：http://localhost:3000
- Go API 健康检查：http://localhost:8080/healthz
- 种子演示账号密码：请见 `apps/api/db/migrations/000002_seed.sql`（若修改请使用 bcrypt 重新生成）。

## 常用校验命令

```bash
make test-api
make build-api
pnpm typecheck:web
make build-web
```
