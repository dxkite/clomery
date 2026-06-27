package service

import (
	"clomery/pkg/errorx"

	"github.com/samber/lo"
	"golang.org/x/crypto/bcrypt"
)

func PermissionGreatThen(permissions []string, test []string) bool {
	return lo.EveryBy(test, func(permission string) bool {
		return lo.Contains(permissions, permission)
	})
}

func HashPassword(password string) (string, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", errorx.System(err)
	}
	return string(passwordHash), nil
}

func ComparePassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
