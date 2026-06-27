package storage

import "errors"

var (
	// ErrObjectNotFound 对象不存在
	ErrObjectNotFound = errors.New("对象不存在")

	// ErrUploadNotFound 上传会话不存在
	ErrUploadNotFound = errors.New("上传会话不存在")

	// ErrPartNotFound 分片不存在
	ErrPartNotFound = errors.New("分片不存在")

	// ErrInvalidPartNumber 无效的分片编号
	ErrInvalidPartNumber = errors.New("无效的分片编号")

	// ErrInvalidUploadID 无效的上传会话ID
	ErrInvalidUploadID = errors.New("无效的上传会话ID")

	// ErrPartsMismatch 分片不匹配
	ErrPartsMismatch = errors.New("分片不匹配")
)
