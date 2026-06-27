package infra

import (
	"errors"
	"strings"

	"clomery/config"
	"clomery/internal/infra/storage"
)

// NewStorage 创建存储驱动
func NewStorage(cfg *config.Config) (storage.StorageDriver, error) {
	if cfg == nil {
		return nil, errors.New("配置不能为空")
	}

	uploadCfg := &cfg.Upload

	switch strings.ToLower(uploadCfg.Driver) {
	case "s3":
		if uploadCfg.S3 == nil {
			return nil, errors.New("S3 配置不能为空")
		}
		// 将 config.S3Config 转换为 storage.S3Config
		driverCfg := &storage.S3Config{
			Provider:        uploadCfg.S3.Provider,
			Bucket:          uploadCfg.S3.Bucket,
			Region:          uploadCfg.S3.Region,
			AccessKeyID:     uploadCfg.S3.AccessKeyID,
			SecretAccessKey: uploadCfg.S3.SecretAccessKey,
			Endpoint:        uploadCfg.S3.Endpoint,
			UsePathStyle:    uploadCfg.S3.UsePathStyle,
			BaseURL:         uploadCfg.S3.BaseURL,
		}
		return storage.NewS3Driver(driverCfg)
	default:
		return nil, errors.New("不支持的存储驱动类型: " + uploadCfg.Driver)
	}
}
