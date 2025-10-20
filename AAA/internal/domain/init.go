package domain

import (
	"company/ipcc/AAA/internal/domain/user"
	"context"
)

// CreateIndex :
func CreateIndex() {
	user.CreateUserIndex(context.Background())
}

// CreateAdminUsers :
func CreateAdminUsers() {
	user.CreateAdminUsers()
}
