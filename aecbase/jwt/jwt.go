package jwt

import (
	"company/ipcc/aecbase/aes"
	"company/ipcc/aecbase/errors"
	"encoding/json"
	"time"

	jw "github.com/golang-jwt/jwt"
)

type customClaims struct {
	UserToken
	jw.StandardClaims
}

// UserToken :
type UserToken struct {
	Fullname     string            `json:"fullname,omitempty"`
	MobileNumber string            `json:"mobileNumber,omitempty"`
	ID           string            `json:"id,omitempty"`
	Email        string            `json:"email,omitempty"`
	IsAdmin      bool              `json:"isAdmin,omitempty"`
	Roles        []string          `json:"roles,omitempty"`
	Properties   map[string]string `json:"properties,omitempty"`
}

// Config :
type Config struct {
	Expiration             time.Duration
	PrivateKey             string
	EncryptKey             string
	RefreshTokenExpiration time.Duration
	RefreshTokenPrivateKey string
}

// CreatePairToken create access and refresh token
func (cnf *Config) CreatePairToken(v *UserToken) (string, string, error) {
	claims := customClaims{
		UserToken: *v,
		StandardClaims: jw.StandardClaims{
			ExpiresAt: time.Now().Add(cnf.Expiration).Unix(),
		},
	}

	t, err := jw.NewWithClaims(jw.SigningMethodHS256, claims).SignedString([]byte(cnf.PrivateKey))
	if err != nil {
		return "", "", err
	}

	claims = customClaims{
		UserToken: *v,
		StandardClaims: jw.StandardClaims{
			ExpiresAt: time.Now().Add(cnf.RefreshTokenExpiration).Unix(),
		},
	}

	rt, err := jw.NewWithClaims(jw.SigningMethodHS256, claims).SignedString([]byte(cnf.RefreshTokenPrivateKey))
	if err != nil {
		return "", "", err
	}

	encToken, err := aes.Encrypt([]byte(t), []byte(cnf.EncryptKey))
	if err != nil {
		return "", "", err
	}
	encRefreshToken, err := aes.Encrypt([]byte(rt), []byte(cnf.EncryptKey))
	if err != nil {
		return "", "", err
	}

	return encToken, encRefreshToken, nil
}

// CreateAccessToken create jwt token
func (cnf *Config) CreateAccessToken(v *UserToken) (string, error) {
	claims := customClaims{
		UserToken: *v,
		StandardClaims: jw.StandardClaims{
			ExpiresAt: time.Now().Add(cnf.Expiration).Unix(),
		},
	}

	t, err := jw.NewWithClaims(jw.SigningMethodHS256, claims).SignedString([]byte(cnf.PrivateKey))
	if err != nil {
		return "", err
	}

	return aes.Encrypt([]byte(t), []byte(cnf.EncryptKey))
}

// ParseAccessToken  parse jwt token
func (cnf *Config) ParseAccessToken(tokenString string) (*UserToken, error) {
	tokenString, err := aes.Decrypt(tokenString, []byte(cnf.EncryptKey))
	if err != nil {
		return nil, err
	}
	claims := jw.MapClaims{}
	token, err := jw.ParseWithClaims(tokenString, claims, func(token *jw.Token) (interface{}, error) {
		return []byte(cnf.PrivateKey), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.NewErrorf("invalid token")
	}

	if len(claims) == 0 {
		return nil, errors.NewErrorf("invalid token")
	}

	b, err := json.Marshal(claims)
	if err != nil {
		return nil, err
	}
	userToken := new(UserToken)
	if err := json.Unmarshal(b, userToken); err != nil {
		return nil, err
	}

	return userToken, nil
}

// ParseRefreshToken  parse jwt token
func (cnf *Config) ParseRefreshToken(tokenString string) (*UserToken, error) {
	tokenString, err := aes.Decrypt(tokenString, []byte(cnf.EncryptKey))
	if err != nil {
		return nil, err
	}
	claims := jw.MapClaims{}
	token, err := jw.ParseWithClaims(tokenString, claims, func(token *jw.Token) (interface{}, error) {
		return []byte(cnf.RefreshTokenPrivateKey), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.NewErrorf("invalid token")
	}

	if len(claims) == 0 {
		return nil, errors.NewErrorf("invalid token")
	}

	b, err := json.Marshal(claims)
	if err != nil {
		return nil, err
	}
	userToken := new(UserToken)
	if err := json.Unmarshal(b, userToken); err != nil {
		return nil, err
	}

	return userToken, nil
}

// UnmarshalBinary implements the encoding.BinaryUnmarshaler interface
func (u *UserToken) UnmarshalBinary(data []byte) error {
	return json.Unmarshal(data, u)
}
