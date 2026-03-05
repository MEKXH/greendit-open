-- =============================================================================
-- Greendit 数据库初始化脚本
-- 此脚本在 PostgreSQL 容器首次启动时自动执行
-- =============================================================================

-- 启用常用扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "btree_gin";

-- 创建应用专用 schema (可选)
-- CREATE SCHEMA IF NOT EXISTS greendit;

-- 设置默认时区
SET timezone = 'UTC';

-- 优化配置 (针对容器环境)
ALTER SYSTEM SET log_statement = 'none';
ALTER SYSTEM SET log_min_duration_statement = 1000;

-- 输出初始化完成信息
DO $$
BEGIN
    RAISE NOTICE 'Greendit database initialized successfully!';
END $$;
