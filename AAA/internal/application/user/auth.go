package user

import (
	"company/ipcc/AAA/internal/domain/user"
	"context"
)

func (f *Login) login(ctx context.Context) (string, string, error) {

	accessToken, refreshToken, err := user.Login(ctx, f.Key, f.Password)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func logoutUser(ctx context.Context) {
	user.Logout(ctx)
}

func refreshUserToken(ctx context.Context, refreshToken string) (string, string, error) {

	accessToken, refreshToken, err := user.RefreshToken(ctx, refreshToken)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}
