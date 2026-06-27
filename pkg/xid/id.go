package xid

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
)

// FormatID 将 int64 ID 格式化为字符串（固定 11 个 base64url 字符）
func FormatID(id int64) string {
	if id < 0 {
		return ""
	}

	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(id))

	return base64.RawURLEncoding.EncodeToString(buf)
}

// ParseID 将字符串 ID 解析为 int64。
// FormatID 固定输出 11 个字符（8 字节 base64url），不是 11 个字符直接拒绝，
// 避免将 slug 等任意字符串误解析为合法 ID。
func ParseID(idStr string) (int64, error) {
	if idStr == "" {
		return 0, nil
	}
	if len(idStr) != 11 {
		return 0, fmt.Errorf("invalid id: wrong length %d", len(idStr))
	}

	buf, err := base64.RawURLEncoding.DecodeString(idStr)
	if err != nil {
		return 0, err
	}

	return int64(binary.BigEndian.Uint64(buf)), nil
}
