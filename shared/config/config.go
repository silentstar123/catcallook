package config

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v2"
)

// GlobalConfig 全局配置
var GlobalConfig *Config

// Config 配置结构
type Config struct {
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`

	Database struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		DB       string `yaml:"db"`
	} `yaml:"database"`

	Redis struct {
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		Password string `yaml:"password"`
		DB       int    `yaml:"db"`
	} `yaml:"redis"`

	HLS struct {
		ServerURL       string `yaml:"server_url"`
		Port            int    `yaml:"port"`
		SegmentTime     int    `yaml:"segment_time"`
		SegmentListSize int    `yaml:"segment_list_size"`
		DeleteSegments  bool   `yaml:"delete_segments"`
	} `yaml:"hls"`

	WebSocket struct {
		ServerURL string `yaml:"server_url"`
		Port      int    `yaml:"port"`
	} `yaml:"websocket"`

	RTMP struct {
		Port int `yaml:"port"`
	} `yaml:"rtmp"`

	Storage struct {
		Path string `yaml:"path"`
	} `yaml:"storage"`

	FFmpeg struct {
		Path         string `yaml:"path"`
		VideoCodec   string `yaml:"video_codec"`
		AudioCodec   string `yaml:"audio_codec"`
		Preset       string `yaml:"preset"`
		Tune         string `yaml:"tune"`
		VideoBitrate string `yaml:"video_bitrate"`
		AudioBitrate string `yaml:"audio_bitrate"`
		FPS          int    `yaml:"fps"`
	} `yaml:"ffmpeg"`

	Auth struct {
		Secret string `yaml:"secret"`
	} `yaml:"auth"`
}

// InitConfig 初始化配置
func InitConfig() error {
	// 读取配置文件
	configPath := "config.yaml"
	if os.Getenv("CONFIG_PATH") != "" {
		configPath = os.Getenv("CONFIG_PATH")
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %v", err)
	}

	// 解析配置
	GlobalConfig = &Config{}
	if err := yaml.Unmarshal(data, GlobalConfig); err != nil {
		return fmt.Errorf("failed to parse config file: %v", err)
	}

	log.Println("Configuration loaded successfully")
	return nil
}

// GetDatabaseDSN 获取数据库连接字符串
func GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai",
		GlobalConfig.Database.Host,
		GlobalConfig.Database.User,
		GlobalConfig.Database.Password,
		GlobalConfig.Database.DB,
		GlobalConfig.Database.Port,
	)
}

// GetRedisAddr 获取Redis地址
func GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", GlobalConfig.Redis.Host, GlobalConfig.Redis.Port)
}
