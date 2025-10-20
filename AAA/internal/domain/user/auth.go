package user

import (
	"company/ipcc/AAA/config"
	"company/ipcc/AAA/internal/integration/grpc/client"
	"company/ipcc/aecbase/aes"
	"company/ipcc/aecbase/auth"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/errors"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/translate"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Login :
func Login(ctx context.Context, key string, password string) (string, string, error) {
	q := bson.M{"$or": []bson.M{
		{"email": key},
		{"mobileNumber": key},
	}}

	v := new(User)

	if err := db.GetDB().DefaultMongoConnection().FindOne(ctx, q, userCollectionName, v); err != nil {
		return "", "", errors.NewByError(err)
	}

	if !auth.CheckPassword(v.Password, password) {
		return "", "", errors.New(errors.WrongUserPass)
	}

	cnf := config.Get()
	dbConn, err := db.GETRedisDB("token")
	if err != nil {
		return "", "", errors.NewByError(err)
	}
	accessTokenKey := fmt.Sprintf("access-token-%s", v.ID.Hex())

	res := dbConn.Client.Get(ctx, accessTokenKey).Val()
	if res != "" && cnf.CheckUserIsLoggedIn {
		return "", "", errors.New(errors.UserAlreadyLogin, translate.Arg{Name: "user_agent", Value: res})

	}

	du, err := time.ParseDuration(cnf.JWTExpiration)
	if err != nil {
		du = time.Minute * 10
	}

	refDu, err := time.ParseDuration(cnf.RefreshTokenExpiration)
	if err != nil {
		du = time.Hour * 1
	}

	jwtConf := &jwt.Config{
		PrivateKey:             cnf.JWTPrivateKey,
		Expiration:             du,
		EncryptKey:             cnf.EncryptKey,
		RefreshTokenExpiration: refDu,
		RefreshTokenPrivateKey: cnf.RefreshTokenPrivateKey,
	}
	property := make(map[string]string)
	extensionNumber := ""
	if v.ExtensionUUID != "" {
		ex, err := getExtensionByID(ctx, v.ExtensionUUID)
		if err != nil {
			ctx = log.SetResponseBodyToLoggerContext(ctx, fmt.Sprintf("error getting extension by id: %s", v.ExtensionUUID))
			log.Error(ctx, err.Error())
		} else {
			extensionNumber = ex.ExtensionNumber
			property = map[string]string{
				extensionNumberKey:   ex.ExtensionNumber,
				extensionPasswordKey: ex.ExtensionPassword,
			}
		}

	}

	if v.AgentUUID != "" {
		property["cc_agent"] = v.AgentUUID
	}

	property["supervisorId"] = v.SupervisorUserID.Hex()
	property["supervisorFullname"] = v.SupervisorFullName
	property["agentGroupId"] = v.AgentGroupID
	property["agentGroup"] = v.AgentGroup

	jwtUser := &jwt.UserToken{
		ID:           v.ID.Hex(),
		Fullname:     v.FullName,
		Email:        v.Email,
		MobileNumber: v.MobileNumber,
		IsAdmin:      v.IsAdmin,
		Properties:   property,
	}

	accessToken, refreshToken, err := jwtConf.CreatePairToken(jwtUser)
	if err != nil {
		return "", "", errors.NewByError(err)
	}

	if extensionNumber != "" {
		rdb, err := db.GETRedisDB("user-extension")
		if err != nil {
			return "", "", errors.NewByError(err)
		}
		b, _ := json.Marshal(jwtUser)

		if err := rdb.Client.Set(ctx, extensionNumber, b, 0).Err(); err != nil {
			return "", "", errors.NewByError(err)
		}

	}

	if v.ExtensionNumber != "" {
		if err := v.loginStaff(ctx); err != nil {
			return "", "", err
		}
	}

	if err := dbConn.Client.Set(ctx, v.ID.Hex(), refreshToken, refDu).Err(); err != nil {
		return "", "", errors.NewByError(err)
	}

	if err := dbConn.Client.Set(ctx, accessTokenKey, ctx.Value("user-agent"), du).Err(); err != nil {
		return "", "", errors.NewByError(err)
	}

	v.updateLastLogin(ctx)

	return accessToken, refreshToken, nil
}

// Logout remove refresh token from redis
func Logout(ctx context.Context) error {
	user, ok := ctx.Value("user-token").(*jwt.UserToken)

	if !ok {
		return errors.New(errors.UserNotLogin)
	}

	dbConn, err := db.GETRedisDB("token")
	if err != nil {
		return (err)
	}

	if err := dbConn.Client.Del(ctx, user.ID).Err(); err != nil {
		return errors.NewByError(err)
	}

	accessTokenKey := fmt.Sprintf("access-token-%s", user.ID)
	if err := dbConn.Client.Del(ctx, accessTokenKey).Err(); err != nil {
		return errors.NewByError(err)
	}
	if err := logoutAndBreakStaff(ctx, user.Properties[extensionNumberKey], user.ID); err != nil {
		return err
	}

	return nil
}

func (v *User) updateLastLogin(ctx context.Context) error {
	v.LastLogin = time.Now()
	if err := v.update(ctx); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

// LoadByJWTToken :
func (v *User) LoadByJWTToken(ctx context.Context, token string) error {
	cnf := config.Get()
	du, err := time.ParseDuration(cnf.JWTExpiration)
	if err != nil {
		du = time.Hour * 24
	}
	jwtConf := &jwt.Config{
		PrivateKey: cnf.JWTPrivateKey,
		Expiration: du,
		EncryptKey: cnf.EncryptKey,
	}
	jwtUser, err := jwtConf.ParseAccessToken(token)
	if err != nil {
		return errors.NewByError(err)
	}
	v.ID, _ = primitive.ObjectIDFromHex(jwtUser.ID)
	if err := v.FindByID(ctx, v.ID); err != nil {
		return errors.NewByError(err)
	}

	return nil
}

// RefreshToken : refresh token and update token in redis
func RefreshToken(ctx context.Context, refreshToken string) (string, string, error) {

	cnf := config.Get()
	du, err := time.ParseDuration(cnf.JWTExpiration)
	if err != nil {
		du = time.Minute * 10
	}
	refDu, err := time.ParseDuration(cnf.RefreshTokenExpiration)
	if err != nil {
		du = time.Hour * 1
	}
	jwtConf := &jwt.Config{
		PrivateKey:             cnf.JWTPrivateKey,
		Expiration:             du,
		EncryptKey:             cnf.EncryptKey,
		RefreshTokenExpiration: refDu,
		RefreshTokenPrivateKey: cnf.RefreshTokenPrivateKey,
	}

	v, err := jwtConf.ParseRefreshToken(refreshToken)
	if err != nil {
		return "", "", (err)
	}

	dbConn, err := db.GETRedisDB("token")
	if err != nil {
		return "", "", (err)
	}
	tmp, err := dbConn.Client.Get(ctx, v.ID).Result()
	if err != nil {
		return "", "", errors.NewByError(err)
	}
	if tmp == "" {
		return "", "", errors.New(errors.NotFoundRefreshToken)
	}

	rdb, err := db.GETRedisDB("longpolling")
	if err != nil {
		return "", "", err
	}
	isLongPollingExistKey := fmt.Sprintf("exist-long-polling-%s", v.ID)
	if rdb.Client.Get(ctx, isLongPollingExistKey).Val() == "" {
		return "", "", errors.New("user has no active long polling")
	}

	user := new(User)

	//check from db if user update or removed
	id, err := primitive.ObjectIDFromHex(v.ID)
	if err != nil {
		return "", "", errors.NewByError(err)
	}

	if err := user.FindByID(ctx, id); err != nil {
		return "", "", errors.NewByError(err)
	}
	property := make(map[string]string)
	if user.ExtensionUUID != "" {
		ex, err := getExtensionByID(ctx, user.ExtensionUUID)
		if err != nil {
			ctx = log.SetResponseBodyToLoggerContext(ctx, fmt.Sprintf("error getting extension by id: %s", user.ExtensionUUID))
			log.Error(ctx, err.Error())
		} else {
			property = map[string]string{
				extensionNumberKey:   ex.ExtensionNumber,
				extensionPasswordKey: ex.ExtensionPassword,
			}
		}

	}
	if user.AgentUUID != "" {
		property["cc_agent"] = user.AgentUUID
	}
	property["supervisorId"] = user.SupervisorUserID.Hex()
	property["supervisorFullname"] = user.SupervisorFullName
	property["agentGroupId"] = user.AgentGroupID
	property["agentGroup"] = user.AgentGroup
	v = &jwt.UserToken{
		ID:           user.ID.Hex(),
		Fullname:     user.FullName,
		Email:        user.Email,
		MobileNumber: user.MobileNumber,
		IsAdmin:      user.IsAdmin,
		Properties:   property,
	}
	accessToken, refreshToken, err := jwtConf.CreatePairToken(v)
	if err != nil {
		return "", "", errors.NewByError(err)
	}

	if err := loginIfNot(ctx, user.ExtensionNumber); err != nil {
		return "", "", err
	}

	if err := dbConn.Client.Set(ctx, v.ID, refreshToken, refDu).Err(); err != nil {
		return "", "", errors.NewByError(err)
	}
	accessTokenKey := fmt.Sprintf("access-token-%s", v.ID)
	if err := dbConn.Client.Set(ctx, accessTokenKey, ctx.Value("user-agent"), du).Err(); err != nil {
		return "", "", errors.NewByError(err)
	}
	return accessToken, refreshToken, nil
}

func getExtensionByID(ctx context.Context, uuid string) (*Extension, error) {

	ex, err := client.GetExtensionByID(ctx, uuid)
	if err != nil {
		return nil, errors.NewByError(err)
	}
	pass, err := aes.Encrypt([]byte(ex.Password), []byte(extensionPasswordEncryptionKey))
	if err != nil {
		return nil, errors.NewByError(err)
	}
	return &Extension{
		ExtensionNumber:   ex.Number,
		ExtensionPassword: pass,
		ExtensionUUID:     ex.Uuid,
	}, nil
}

func (v *User) loginStaff(ctx context.Context) error {
	if err := client.LoginStaff(ctx, v.ExtensionNumber); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func logoutAndBreakStaff(ctx context.Context, extension, userID string) error {
	if err := client.LogoutAndEndBreak(ctx, extension, userID); err != nil {
		return errors.NewByError(err)
	}
	return nil
}

func loginIfNot(ctx context.Context, extension string) error {
	if err := client.LoginStaffIfNotLogin(ctx, extension); err != nil {
		return errors.NewByError(err)
	}
	return nil
}
