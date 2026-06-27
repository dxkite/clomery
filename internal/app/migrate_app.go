package app

import (
	"context"
	"clomery/internal/infra"
	friendmodel "clomery/internal/modules/friend/model"
	postmodel "clomery/internal/modules/post/model"
	sitecfgmodel "clomery/internal/modules/sitecfg/model"
	uploadmodel "clomery/internal/modules/upload/model"
	"clomery/internal/modules/user/model"
)

// MigrateApp 数据库迁移脚本
type MigrateApp struct {
	external *infra.Persistence
}

// NewMigrateApp 创建数据库迁移脚本实例
func NewMigrateApp(external *infra.Persistence) *MigrateApp {
	return &MigrateApp{
		external: external,
	}
}

// Run 等同于 AutoMigrate，实现 Runner。
func (m *MigrateApp) Run(ctx context.Context) error {
	return m.AutoMigrate(ctx)
}

// AutoMigrate 自动迁移数据库表结构
func (m *MigrateApp) AutoMigrate(ctx context.Context) error {
	db := m.external.DB
	return db.AutoMigrate(
		// 用户相关模型
		&model.User{},
		&model.Role{},
		&model.Permission{},
		&model.Token{},
		// 文件上传模型
		&uploadmodel.Upload{},
		&uploadmodel.ChunkUploadSession{},
		&uploadmodel.ChunkUploadPart{},
		// 博客文章相关模型
		&postmodel.Post{},
		&postmodel.Category{},
		&postmodel.Tag{},
		&postmodel.PostTag{},
		// 友链
		&friendmodel.FriendLink{},
		// 站点配置
		&sitecfgmodel.SiteConfig{},
	)
}
