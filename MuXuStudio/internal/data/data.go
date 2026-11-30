package data

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"jieyuc.cn/muxu/studio/internal/conf"

	"github.com/go-kratos/kratos/v3/log"
	_ "github.com/go-sql-driver/mysql"
	"github.com/google/wire"
)

// ProviderSet 声明数据层的依赖注入构造函数。
var ProviderSet = wire.NewSet(NewData, NewUserRepo)

// Data 保存各仓储共用的长生命周期存储客户端。
type Data struct {
	db *gorm.DB
}

// NewData 初始化数据库连接，并返回释放连接的清理函数。
func NewData(c *conf.Data) (*Data, func(), error) {
	dc := c.GetDatabase()
	db, err := gorm.Open(postgres.Open(DSN(dc)), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}
	if dc.GetDebug() {
		db = db.Debug()
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	// 自动迁移仅用于方便本地开发；生产环境的表结构变更应单独审核并执行。
	if dc.GetAutoMigrate() {
		if err := migrate(db); err != nil {
			defer func() {
				err := sqlDB.Close()
				if err != nil {
					log.Error("close database error, %s", err.Error())
				}
			}()

			return nil, nil, err
		}
	}
	cleanup := func() {
		log.Info("closing the data resources")
		if err := sqlDB.Close(); err != nil {
			log.Error("failed closing the database", "err", err)
		}
	}
	return &Data{db: db}, cleanup, nil
}

// DSN 整理数据库配置为PostgreSQL对应的格式
func DSN(database *conf.Data_Database) string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Shanghai",
		database.GetHost(), database.GetUser(), database.GetPassword(), database.GetDbname(), database.GetPort())
}

// migrate 同步用户模型的数据库表结构。
func migrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}
