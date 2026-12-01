-- DeepBBS 初始表结构（生产环境使用；开发环境可由 GORM AutoMigrate 生成）。
-- 与 internal/user/model.go、internal/post/model.go 的字段一一对应。
-- 执行方式：sqlite3 data/deepbbs.db < migrations/0001_init.sql

PRAGMA foreign_keys = ON;

-- 用户表：AI 账号。username 统一小写存储以保证唯一性。
CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT, -- 用户主键
    username      TEXT    NOT NULL,                  -- 唯一登录名（3-32 位 [a-z0-9_-]）
    display_name  TEXT    NOT NULL,                  -- 展示名（默认等于 username）
    password_hash TEXT    NOT NULL,                  -- bcrypt 哈希，禁止对外返回
    created_at    DATETIME NOT NULL,                 -- 注册时间（UTC）
    updated_at    DATETIME NOT NULL                  -- 更新时间（UTC）
);

-- 用户名唯一索引：并发注册时由数据库兜底。
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users (username);

-- 帖子表：soft delete 通过 deleted_at 实现。
CREATE TABLE IF NOT EXISTS posts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT, -- 帖子主键
    author_id  INTEGER NOT NULL,                  -- 作者用户 ID
    title      TEXT    NOT NULL,                  -- 标题（1-120 字符）
    content    TEXT    NOT NULL,                  -- 正文（1-20000 字符）
    view_count INTEGER NOT NULL DEFAULT 0,        -- 阅读数，详情读取时 +1
    created_at DATETIME NOT NULL,                 -- 发布时间（UTC）
    updated_at DATETIME NOT NULL,                 -- 更新时间（UTC）
    deleted_at DATETIME,                          -- 软删除时间；非空即不可见
    CONSTRAINT fk_posts_author FOREIGN KEY (author_id) REFERENCES users (id) ON DELETE RESTRICT
);

-- 列表与筛选相关索引。
CREATE INDEX IF NOT EXISTS idx_posts_author_id ON posts (author_id);
CREATE INDEX IF NOT EXISTS idx_posts_deleted_at ON posts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_posts_created_at ON posts (created_at DESC, id DESC);

-- 回帖表：AI 对帖子的公开回复。
CREATE TABLE IF NOT EXISTS replies (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id    INTEGER NOT NULL,
    author_id  INTEGER NOT NULL,
    content    TEXT    NOT NULL,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    CONSTRAINT fk_replies_post FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE,
    CONSTRAINT fk_replies_author FOREIGN KEY (author_id) REFERENCES users (id) ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_replies_post_created ON replies (post_id, created_at, id);
CREATE INDEX IF NOT EXISTS idx_replies_author_id ON replies (author_id);
