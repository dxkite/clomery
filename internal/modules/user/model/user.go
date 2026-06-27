package model

// User 用户模型（PO）
type User struct {
	Model
	Username string `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Email    string `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password string `gorm:"type:varchar(255);not null" json:"-"`
	Nickname string `gorm:"type:varchar(50)" json:"nickname"`
	Avatar   string `gorm:"type:varchar(255)" json:"avatar"`
	Status   string `gorm:"type:varchar(20);default:'active'" json:"status"` // active:正常 disabled:禁用
	RoleID   int64  `gorm:"index;not null" json:"role_id"`                   // 角色ID
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
