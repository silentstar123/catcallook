-- 添加多视频源和管理员封禁功能的数据库迁移

-- 1. 为Streamer表添加封禁相关字段
ALTER TABLE streamers 
ADD COLUMN is_banned BOOLEAN DEFAULT FALSE,
ADD COLUMN ban_reason TEXT,
ADD COLUMN banned_at TIMESTAMP,
ADD COLUMN banned_by VARCHAR(255);

-- 2. 为live_streams表添加封禁相关字段
ALTER TABLE live_streams 
ADD COLUMN is_banned BOOLEAN DEFAULT FALSE,
ADD COLUMN ban_reason TEXT,
ADD COLUMN banned_at TIMESTAMP,
ADD COLUMN banned_by VARCHAR(255);

-- 3. 创建视频源表
CREATE TABLE IF NOT EXISTS video_sources (
    id SERIAL PRIMARY KEY,
    stream_id INTEGER NOT NULL REFERENCES live_streams(id) ON DELETE CASCADE,
    source_type VARCHAR(50) NOT NULL, -- 'camera', 'screen', 'file'
    source_name VARCHAR(255) NOT NULL,
    source_url TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    is_primary BOOLEAN DEFAULT FALSE,
    position INTEGER DEFAULT 0,
    width INTEGER DEFAULT 1920,
    height INTEGER DEFAULT 1080,
    fps INTEGER DEFAULT 30,
    bitrate INTEGER DEFAULT 1000,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 4. 创建直播布局表
CREATE TABLE IF NOT EXISTS stream_layouts (
    id SERIAL PRIMARY KEY,
    stream_id INTEGER NOT NULL REFERENCES live_streams(id) ON DELETE CASCADE,
    layout_type VARCHAR(50) NOT NULL, -- 'single', 'split', 'picture-in-picture'
    config TEXT, -- JSON配置
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 5. 创建直播封禁记录表
CREATE TABLE IF NOT EXISTS stream_bans (
    id SERIAL PRIMARY KEY,
    stream_id INTEGER NOT NULL REFERENCES live_streams(id) ON DELETE CASCADE,
    streamer_id INTEGER NOT NULL REFERENCES streamers(id) ON DELETE CASCADE,
    reason TEXT NOT NULL,
    duration INTEGER DEFAULT 0, -- 封禁时长（小时），0表示永久
    banned_by VARCHAR(255) NOT NULL,
    banned_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 6. 创建索引
CREATE INDEX idx_video_sources_stream_id ON video_sources(stream_id);
CREATE INDEX idx_video_sources_is_active ON video_sources(is_active);
CREATE INDEX idx_stream_layouts_stream_id ON stream_layouts(stream_id);
CREATE INDEX idx_stream_bans_stream_id ON stream_bans(stream_id);
CREATE INDEX idx_stream_bans_streamer_id ON stream_bans(streamer_id);
CREATE INDEX idx_stream_bans_is_active ON stream_bans(is_active);
CREATE INDEX idx_stream_bans_expires_at ON stream_bans(expires_at);

-- 7. 添加触发器更新updated_at字段
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_video_sources_updated_at BEFORE UPDATE ON video_sources
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_stream_layouts_updated_at BEFORE UPDATE ON stream_layouts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_stream_bans_updated_at BEFORE UPDATE ON stream_bans
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- 8. 插入默认布局配置
INSERT INTO stream_layouts (stream_id, layout_type, config, is_active) VALUES
(1, 'single', '{"type": "single", "primary_source": 1}', true),
(1, 'split', '{"type": "split", "sources": [1, 2], "orientation": "horizontal"}', false),
(1, 'picture-in-picture', '{"type": "pip", "primary_source": 1, "secondary_source": 2, "pip_position": "bottom-right"}', false);

-- 9. 更新现有直播流，添加默认视频源
INSERT INTO video_sources (stream_id, source_type, source_name, source_url, is_active, is_primary, position)
SELECT 
    id as stream_id,
    'camera' as source_type,
    '默认摄像头' as source_name,
    '/dev/video0' as source_url,
    true as is_active,
    true as is_primary,
    0 as position
FROM live_streams 
WHERE id NOT IN (SELECT DISTINCT stream_id FROM video_sources);
