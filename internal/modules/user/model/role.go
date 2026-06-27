package model

const (
	RoleTypeUser   = "user"
	RoleTypeSystem = "system"
)

// Role 角色模型（PO）
type Role struct {
	Model
	Name        string   `gorm:"type:varchar(50);uniqueIndex;not null" json:"name"` // 角色名称，如：admin, user, guest
	DisplayName string   `gorm:"type:varchar(100);not null" json:"display_name"`    // 显示名称，如：管理员，普通用户
	Description string   `gorm:"type:varchar(255)" json:"description"`              // 角色描述
	Permissions []string `gorm:"type:text;serializer:json" json:"permission_id"`    // 权限列表
	Type        string   `gorm:"type:varchar(20);default:'user'" json:"type"`       // 权限类型
	Status      string   `gorm:"type:varchar(20);default:'active'" json:"status"`   // active:启用 disabled:禁用
}

// TableName 指定表名
func (Role) TableName() string {
	return "roles"
}

func (r *Role) HasPermission(permission string) bool {
	for _, p := range r.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}
