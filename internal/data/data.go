package data

import (
	"fmt"
	"gorm.io/gorm"
	"notice-service/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/driver/mysql"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewDB, NewData, NewGreeterRepo, NewNoticeRepo)

// Data .
type Data struct {
	// TODO wrapped database client
	db *gorm.DB
}

// NewData .
func NewData(db *gorm.DB, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
	}
	return &Data{db: db}, cleanup, nil
}

// NewDB .
func NewDB(c *conf.Data, logger log.Logger) (*gorm.DB, func(), error) {
	database := c.Database
	if database.Driver == "mysql" {
		db, err := gorm.Open(mysql.Open(database.Source), &gorm.Config{})
		if err != nil {
			return nil, nil, err
		}
		// 获取通用数据库对象 sql.DB 以设置连接池
		sqlDB, err := db.DB()
		if err != nil {
			return nil, nil, err
		}
		// 设置连接池配置
		sqlDB.SetMaxIdleConns(int(database.Idle))
		sqlDB.SetMaxOpenConns(int(database.Active))
		cleanup := func() {
			sqlDB.Close()
			log.NewHelper(logger).Info("closing the data resources")
		}
		return db, cleanup, nil
	}
	panic(fmt.Sprintf("unsupport database drive %s", database.Driver))
}
