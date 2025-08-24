package database

import (
	"fmt"
	"log"
	"os"

	"github.com/silentstar123/catcal-looking/app/models"
	"github.com/silentstar123/catcal-looking/configs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDatabase() error {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai",
		configs.GlobalConfig.Database.Host,
		configs.GlobalConfig.Database.User,
		configs.GlobalConfig.Database.Password,
		configs.GlobalConfig.Database.DB,
		configs.GlobalConfig.Database.Port,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				LogLevel:                  logger.Info,
				IgnoreRecordNotFoundError: true,
				ParameterizedQueries:      true,
				Colorful:                  false,
			},
		),
	})

	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	// 检查表是否存在
	var count int64
	DB.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = CURRENT_SCHEMA() AND table_name = 'streamers' AND table_type = 'BASE TABLE'").Scan(&count)

	if count == 0 {
		log.Println("Live tables not found, please run the SQL script first")
		log.Println("Run: psql -h localhost -U catcal -d catcal -f init_live_tables.sql")
		return fmt.Errorf("live tables not found")
	} else {
		log.Println("Database connected successfully")
	}

	// 自动迁移新表（忽略错误）
	_ = DB.AutoMigrate(
		&models.VideoSource{},
		&models.StreamLayout{},
		&models.StreamBan{},
	)
	log.Println("Database migration completed")

	return nil
}
