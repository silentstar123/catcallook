package database

import (
	"fmt"
	"log"

	"github.com/silentstar123/catcal-looking/shared/config"
)

var DB interface{}

func InitDatabase() error {
	log.Println("Initializing database connection...")

	// 检查配置
	if config.GlobalConfig == nil {
		return fmt.Errorf("configuration not initialized")
	}

	log.Printf("Database config: %s:%d/%s",
		config.GlobalConfig.Database.Host,
		config.GlobalConfig.Database.Port,
		config.GlobalConfig.Database.DB)

	// 这里暂时跳过实际的数据库连接
	// 后续会添加完整的GORM支持
	log.Println("Database initialization completed (simplified)")

	return nil
}
