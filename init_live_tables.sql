-- 在现有的 catcal 数据库中创建直播相关的表

-- 创建主播表
CREATE TABLE IF NOT EXISTS streamers (
    id SERIAL PRIMARY KEY,
    user_id INTEGER UNIQUE NOT NULL,
    account VARCHAR(100) UNIQUE NOT NULL,
    title VARCHAR(200),
    description TEXT,
    cover_image VARCHAR(255),
    category VARCHAR(100),
    tags TEXT,
    status INTEGER DEFAULT 0,
    viewer_count INTEGER DEFAULT 0,
    max_viewers INTEGER DEFAULT 0,
    total_views BIGINT DEFAULT 0,
    followers INTEGER DEFAULT 0,
    is_verified BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 创建直播流表
CREATE TABLE IF NOT EXISTS live_streams (
    id SERIAL PRIMARY KEY,
    streamer_id INTEGER NOT NULL REFERENCES streamers(id),
    stream_key VARCHAR(100) UNIQUE NOT NULL,
    title VARCHAR(200),
    description TEXT,
    status INTEGER DEFAULT 0,
    started_at TIMESTAMP,
    ended_at TIMESTAMP,
    duration INTEGER DEFAULT 0,
    viewer_count INTEGER DEFAULT 0,
    max_viewers INTEGER DEFAULT 0,
    total_views BIGINT DEFAULT 0,
    recorded BOOLEAN DEFAULT FALSE,
    record_path VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 创建观看者表
CREATE TABLE IF NOT EXISTS live_viewers (
    id SERIAL PRIMARY KEY,
    stream_id INTEGER NOT NULL REFERENCES live_streams(id),
    user_id INTEGER NOT NULL,
    account VARCHAR(100) NOT NULL,
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    left_at TIMESTAMP,
    duration INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 创建直播评论表
CREATE TABLE IF NOT EXISTS live_comments (
    id SERIAL PRIMARY KEY,
    stream_id INTEGER NOT NULL REFERENCES live_streams(id),
    user_id INTEGER NOT NULL,
    account VARCHAR(100) NOT NULL,
    content TEXT NOT NULL,
    type INTEGER DEFAULT 0,
    gift_id INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 创建礼物表
CREATE TABLE IF NOT EXISTS gifts (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    icon VARCHAR(255),
    price DECIMAL(10,2) NOT NULL,
    category VARCHAR(100),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- 创建关注表
CREATE TABLE IF NOT EXISTS follows (
    id SERIAL PRIMARY KEY,
    follower_id INTEGER NOT NULL,
    follower_account VARCHAR(100) NOT NULL,
    followed_id INTEGER NOT NULL,
    followed_account VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    UNIQUE(follower_id, followed_id)
);

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_streamers_user_id ON streamers(user_id);
CREATE INDEX IF NOT EXISTS idx_streamers_account ON streamers(account);
CREATE INDEX IF NOT EXISTS idx_live_streams_streamer_id ON live_streams(streamer_id);
CREATE INDEX IF NOT EXISTS idx_live_streams_stream_key ON live_streams(stream_key);
CREATE INDEX IF NOT EXISTS idx_live_streams_status ON live_streams(status);
CREATE INDEX IF NOT EXISTS idx_live_viewers_stream_id ON live_viewers(stream_id);
CREATE INDEX IF NOT EXISTS idx_live_viewers_user_id ON live_viewers(user_id);
CREATE INDEX IF NOT EXISTS idx_live_viewers_account ON live_viewers(account);
CREATE INDEX IF NOT EXISTS idx_live_comments_stream_id ON live_comments(stream_id);
CREATE INDEX IF NOT EXISTS idx_live_comments_user_id ON live_comments(user_id);
CREATE INDEX IF NOT EXISTS idx_follows_follower_id ON follows(follower_id);
CREATE INDEX IF NOT EXISTS idx_follows_followed_id ON follows(followed_id);

-- 插入默认礼物数据（如果不存在）
INSERT INTO gifts (name, description, icon, price, category) VALUES
('鲜花', '美丽的鲜花', '/gifts/flower.png', 1.00, '基础'),
('爱心', '表达爱意', '/gifts/heart.png', 5.00, '基础'),
('钻石', '珍贵的钻石', '/gifts/diamond.png', 100.00, '高级'),
('皇冠', '尊贵的皇冠', '/gifts/crown.png', 500.00, '豪华'),
('火箭', '超级火箭', '/gifts/rocket.png', 1000.00, '传说')
ON CONFLICT DO NOTHING;
