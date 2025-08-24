package configs

import (
	"fmt"
	"log"

	"github.com/spf13/viper"
)

// 主服务器配置
type MainServerConfig struct {
	APIURL     string `mapstructure:"api_url"`
	AuthSecret string `mapstructure:"auth_secret"`
}

// 数据库配置
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DB       string `mapstructure:"db"`
}

// 服务器配置
type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

// 视频编码配置
type VideoConfig struct {
	Codec   string `mapstructure:"codec"`
	Preset  string `mapstructure:"preset"`
	Tune    string `mapstructure:"tune"`
	Bitrate string `mapstructure:"bitrate"`
	FPS     int    `mapstructure:"fps"`
}

// 音频编码配置
type AudioConfig struct {
	Codec      string `mapstructure:"codec"`
	Bitrate    string `mapstructure:"bitrate"`
	SampleRate int    `mapstructure:"sample_rate"`
}

// HLS配置
type HLSConfig struct {
	SegmentTime     int  `mapstructure:"segment_time"`
	SegmentListSize int  `mapstructure:"segment_list_size"`
	DeleteSegments  bool `mapstructure:"delete_segments"`
}

// 流媒体配置
type StreamingConfig struct {
	RTMPPort    int         `mapstructure:"rtmp_port"`
	HLSPort     int         `mapstructure:"hls_port"`
	StoragePath string      `mapstructure:"storage_path"`
	FFmpegPath  string      `mapstructure:"ffmpeg_path"`
	Video       VideoConfig `mapstructure:"video"`
	Audio       AudioConfig `mapstructure:"audio"`
	HLS         HLSConfig   `mapstructure:"hls"`
}

// 直播配置
type LiveConfig struct {
	StreamKeyLength     int `mapstructure:"stream_key_length"`
	MaxViewersPerStream int `mapstructure:"max_viewers_per_stream"`
	StreamTimeout       int `mapstructure:"stream_timeout"`
}

// Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// 微信配置
type WechatConfig struct {
	AppID  string `mapstructure:"appid"`
	Secret string `mapstructure:"secret"`
}

// 邮件配置
type EmailConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	From     string `mapstructure:"from"`
}

// 存储配置
type StorageConfig struct {
	Type      string `mapstructure:"type"`
	LocalPath string `mapstructure:"local_path"`
	S3        struct {
		SecretID  string `mapstructure:"secret_id"`
		SecretKey string `mapstructure:"secret_key"`
		Region    string `mapstructure:"region"`
		Bucket    string `mapstructure:"bucket"`
	} `mapstructure:"s3"`
}

// 主配置结构
type Config struct {
	Auth struct {
		Secret string `mapstructure:"secret"`
	} `mapstructure:"auth"`
	MainServer MainServerConfig `mapstructure:"main_server"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Server     ServerConfig     `mapstructure:"server"`
	Streaming  StreamingConfig  `mapstructure:"streaming"`
	Live       LiveConfig       `mapstructure:"live"`
	Redis      RedisConfig      `mapstructure:"redis"`
	Wechat     WechatConfig     `mapstructure:"wechat"`
	Email      EmailConfig      `mapstructure:"email"`
	Storage    StorageConfig    `mapstructure:"storage"`
}

// 全局配置变量
var GlobalConfig Config

// 初始化配置
func InitConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("failed to read config file: %v", err)
	}

	if err := viper.Unmarshal(&GlobalConfig); err != nil {
		return fmt.Errorf("failed to unmarshal config: %v", err)
	}

	log.Println("Configuration loaded successfully")
	return nil
}

// 获取数据库连接字符串
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
		c.Host, c.Port, c.User, c.Password, c.DB)
}

// 获取Redis连接字符串
func (c *RedisConfig) GetAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// 获取流媒体服务配置
func (c *StreamingConfig) GetStreamConfig() map[string]interface{} {
	return map[string]interface{}{
		"rtmp_port":    c.RTMPPort,
		"hls_port":     c.HLSPort,
		"storage_path": c.StoragePath,
		"ffmpeg_path":  c.FFmpegPath,
	}
}
