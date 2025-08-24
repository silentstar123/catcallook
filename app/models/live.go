package models

import (
	"time"

	"gorm.io/gorm"
)

// Streamer 主播信息表
type Streamer struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id" gorm:"uniqueIndex;not null"` // 关联主服务器的用户ID
	Account     string         `json:"account" gorm:"uniqueIndex;not null"` // 用户账号
	Title       string         `json:"title"`
	Description string         `json:"description"`
	CoverImage  string         `json:"cover_image"`
	Category    string         `json:"category"`
	Tags        string         `json:"tags"`
	Status      int            `json:"status" gorm:"default:0"` // 0: 离线, 1: 在线, 2: 直播中
	ViewerCount int            `json:"viewer_count" gorm:"default:0"`
	MaxViewers  int            `json:"max_viewers" gorm:"default:0"`
	TotalViews  int64          `json:"total_views" gorm:"default:0"`
	Followers   int            `json:"followers" gorm:"default:0"`
	IsVerified  bool           `json:"is_verified" gorm:"default:false"`
	IsBanned    bool           `json:"is_banned" gorm:"default:false"` // 是否被封禁
	BanReason   string         `json:"ban_reason"`                     // 封禁原因
	BannedAt    *time.Time     `json:"banned_at"`                      // 封禁时间
	BannedBy    string         `json:"banned_by"`                      // 封禁管理员
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// LiveStream 直播流表
type LiveStream struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	StreamerID  uint           `json:"streamer_id" gorm:"not null"`
	Streamer    Streamer       `json:"streamer" gorm:"foreignKey:StreamerID"`
	StreamKey   string         `json:"stream_key" gorm:"uniqueIndex;not null"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Status      int            `json:"status" gorm:"default:0"` // 0: 准备中, 1: 直播中, 2: 已结束
	StartedAt   *time.Time     `json:"started_at"`
	EndedAt     *time.Time     `json:"ended_at"`
	Duration    int            `json:"duration" gorm:"default:0"` // 直播时长（秒）
	ViewerCount int            `json:"viewer_count" gorm:"default:0"`
	MaxViewers  int            `json:"max_viewers" gorm:"default:0"`
	TotalViews  int64          `json:"total_views" gorm:"default:0"`
	Recorded    bool           `json:"recorded" gorm:"default:false"`
	RecordPath  string         `json:"record_path"`
	IsBanned    bool           `json:"is_banned" gorm:"default:false"` // 是否被封禁
	BanReason   string         `json:"ban_reason"`                     // 封禁原因
	BannedAt    *time.Time     `json:"banned_at"`                      // 封禁时间
	BannedBy    string         `json:"banned_by"`                      // 封禁管理员
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// VideoSource 视频源表
type VideoSource struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	StreamID   uint           `json:"stream_id" gorm:"not null"`
	Stream     LiveStream     `json:"stream" gorm:"foreignKey:StreamID"`
	SourceType string         `json:"source_type" gorm:"not null"`     // "camera", "screen", "file"
	SourceName string         `json:"source_name" gorm:"not null"`     // 源名称，如"摄像头1", "屏幕1"
	SourceURL  string         `json:"source_url"`                      // 源URL或设备路径
	IsActive   bool           `json:"is_active" gorm:"default:true"`   // 是否激活
	IsPrimary  bool           `json:"is_primary" gorm:"default:false"` // 是否主视频源
	Position   int            `json:"position" gorm:"default:0"`       // 显示位置
	Width      int            `json:"width" gorm:"default:1920"`       // 视频宽度
	Height     int            `json:"height" gorm:"default:1080"`      // 视频高度
	FPS        int            `json:"fps" gorm:"default:30"`           // 帧率
	Bitrate    int            `json:"bitrate" gorm:"default:1000"`     // 比特率(kbps)
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

// StreamLayout 直播布局表
type StreamLayout struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	StreamID   uint           `json:"stream_id" gorm:"not null"`
	Stream     LiveStream     `json:"stream" gorm:"foreignKey:StreamID"`
	LayoutType string         `json:"layout_type" gorm:"not null"` // "single", "split", "picture-in-picture"
	Config     string         `json:"config"`                      // JSON配置，包含布局详细信息
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}

// LiveViewer 观看者表
type LiveViewer struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	StreamID  uint           `json:"stream_id" gorm:"not null"`
	Stream    LiveStream     `json:"stream" gorm:"foreignKey:StreamID"`
	UserID    uint           `json:"user_id" gorm:"not null"` // 关联主服务器的用户ID
	Account   string         `json:"account" gorm:"not null"` // 用户账号
	JoinedAt  time.Time      `json:"joined_at"`
	LeftAt    *time.Time     `json:"left_at"`
	Duration  int            `json:"duration" gorm:"default:0"` // 观看时长（秒）
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// LiveComment 直播评论表
type LiveComment struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	StreamID  uint           `json:"stream_id" gorm:"not null"`
	Stream    LiveStream     `json:"stream" gorm:"foreignKey:StreamID"`
	UserID    uint           `json:"user_id" gorm:"not null"` // 关联主服务器的用户ID
	Account   string         `json:"account" gorm:"not null"` // 用户账号
	Content   string         `json:"content" gorm:"not null"`
	Type      int            `json:"type" gorm:"default:0"` // 0: 普通评论, 1: 礼物, 2: 系统消息
	GiftID    *uint          `json:"gift_id"`
	Gift      *Gift          `json:"gift" gorm:"foreignKey:GiftID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// Gift 礼物表
type Gift struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null"`
	Description string         `json:"description"`
	Icon        string         `json:"icon"`
	Price       float64        `json:"price" gorm:"not null"`
	Category    string         `json:"category"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

// Follow 关注表
type Follow struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	FollowerID      uint           `json:"follower_id" gorm:"not null"`      // 关注者ID
	FollowerAccount string         `json:"follower_account" gorm:"not null"` // 关注者账号
	FollowedID      uint           `json:"followed_id" gorm:"not null"`      // 被关注者ID
	FollowedAccount string         `json:"followed_account" gorm:"not null"` // 被关注者账号
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}

// StreamBan 直播封禁记录表
type StreamBan struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	StreamID   uint           `json:"stream_id" gorm:"not null"`
	Stream     LiveStream     `json:"stream" gorm:"foreignKey:StreamID"`
	StreamerID uint           `json:"streamer_id" gorm:"not null"`
	Streamer   Streamer       `json:"streamer" gorm:"foreignKey:StreamerID"`
	Reason     string         `json:"reason" gorm:"not null"`    // 封禁原因
	Duration   int            `json:"duration" gorm:"default:0"` // 封禁时长（小时），0表示永久
	BannedBy   string         `json:"banned_by" gorm:"not null"` // 封禁管理员
	BannedAt   time.Time      `json:"banned_at"`
	ExpiresAt  *time.Time     `json:"expires_at"`                    // 封禁到期时间
	IsActive   bool           `json:"is_active" gorm:"default:true"` // 是否仍在生效
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-" gorm:"index"`
}
