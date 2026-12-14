-- 画布清单按账号和业务域保存；版本号用于跨设备并发写入的 CAS 校验。
CREATE TABLE IF NOT EXISTS canvas_sync_manifests (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    domain VARCHAR(32) NOT NULL,
    version BIGINT NOT NULL DEFAULT 0,
    data JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, domain)
);

-- 二进制文件只记录私有对象存储中的位置和元数据，路径不得由客户端直接指定。
CREATE TABLE IF NOT EXISTS canvas_sync_files (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    storage_key VARCHAR(160) NOT NULL,
    object_key VARCHAR(256) NOT NULL,
    mime_type VARCHAR(128) NOT NULL,
    byte_size BIGINT NOT NULL CHECK (byte_size >= 0 AND byte_size <= 209715200),
    sha256 CHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, storage_key),
    UNIQUE (object_key)
);
