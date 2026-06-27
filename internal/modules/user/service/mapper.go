package service

import (
	v1 "clomery/api/user/v1"
	"clomery/internal/modules/user/model"
	"clomery/pkg/xid"
)

// convertUserToVo 将 model.User 转换为 UserResp
func convertUserToVo(user *model.User) *v1.User {
	if user == nil {
		return nil
	}
	return &v1.User{
		ID:       xid.FormatID(user.ID),
		Username: user.Username,
		Email:    user.Email,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Status:   user.Status,
	}
}

func convertPermissionsToVo(permissions []*v1.Permission) []*v1.Permission {
	result := make([]*v1.Permission, 0, len(permissions))
	for _, permission := range permissions {
		result = append(result, &v1.Permission{
			Name:        permission.Name,
			DisplayName: permission.DisplayName,
		})
	}
	return result
}
