package xid

import (
	"encoding/base64"
	"encoding/binary"
)

// FormatID 将 int64 ID 格式化为字符串
func FormatID(id int64) string {
	if id < 0 {
		return ""
	}

	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(id))

	return base64.RawURLEncoding.EncodeToString(buf)
}

// ParseID 将字符串 ID 解析为 int64
func ParseID(idStr string) (int64, error) {
	if idStr == "" {
		return 0, nil
	}

	buf, err := base64.RawURLEncoding.DecodeString(idStr)
	if err != nil {
		return 0, err
	}

	return int64(binary.BigEndian.Uint64(buf)), nil
}
