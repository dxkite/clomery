package upload

import (
	v1 "clomery/api/upload/v1"
	"clomery/internal/modules/upload/repository"
	"clomery/internal/modules/upload/service"

	"github.com/google/wire"
)

// ProviderSet 文件上传模块提供者集合
var ProviderSet = wire.NewSet(
	repository.NewUploadRepository,
	repository.NewChunkRepository,
	service.NewUploadService,
	service.NewChunkUploadService,

	NewModule,
)

type Module struct {
	UploadService      v1.UploadService
	ChunkUploadService v1.ChunkUploadService
}

func NewModule(uploadService v1.UploadService, chunkUploadService v1.ChunkUploadService) *Module {
	return &Module{
		UploadService:      uploadService,
		ChunkUploadService: chunkUploadService,
	}
}
