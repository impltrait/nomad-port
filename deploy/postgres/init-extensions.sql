-- 初始化 PostgreSQL 扩展（需在建表迁移之前执行）
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS vector;
