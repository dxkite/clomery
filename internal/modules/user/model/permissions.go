package model

// RolePermission 角色权限关联模型（PO）
type Permission struct {
	Model
	Name        string `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"` // 权限名称 (add_user)
	DisplayName string `gorm:"type:varchar(100);not null" json:"display_name"`    // 显示名称 (添加用户)
	Description string `gorm:"type:varchar(255)" json:"description"`              // 权限描述
}

// TableName 指定表名
func (Permission) TableName() string {
	return "permissions"
}
