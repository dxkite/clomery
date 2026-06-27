package infra

import (
	"fmt"
	"time"

	"clomery/config"
	"clomery/pkg/database"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// Persistence 持久化层
type Persistence struct {
	// DB 默认数据库连接
	DB *gorm.DB
}

// NewPersistence 创建持久化层实例
func NewPersistence(cfg *config.Config, gormLog gormLogger.Interface) (*Persistence, error) {
	db, err := newDB(cfg, gormLog)
	if err != nil {
		return nil, err
	}
	return &Persistence{DB: db}, nil
}

// newDB 创建数据库连接，并挂载 TxPool 实现透明事务注入
func newDB(cfg *config.Config, log gormLogger.Interface) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.Charset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: log,
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 替换为 TxPool：在 SQL 驱动层透明路由事务连接，无需 GORM plugin 或 callback
	db.ConnPool = database.NewTxPool(sqlDB)

	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second)

	return db, nil
}
