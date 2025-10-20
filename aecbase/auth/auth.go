package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/xdg-go/pbkdf2"
)

const (
	saltLength = 8
	iterations = 50000
	charLength = 64
	saltChars  = "abcdefghfdsdsdsdsdddddrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

// CheckPassword check given password is correct or not
func CheckPassword(userPassword, inputPassword string) bool {
	if strings.Count(userPassword, "$") < 2 {
		return false
	}
	pwdHashList := strings.Split(userPassword, "$")
	return pwdHashList[2] == hashInternal(pwdHashList[1], inputPassword)
}

func hashInternal(salt string, password string) string {
	hash := pbkdf2.Key([]byte(password), []byte(salt), iterations, charLength/2, sha256.New)
	return hex.EncodeToString(hash)
}

// MakePassword generates a password hash using the PBKDF2 algorithm with SHA256 hashing.
// It takes a password string as input and returns the generated password hash.
func MakePassword(password string) string {
	salt := genSalt()
	hash := hashInternal(salt, password)
	return fmt.Sprintf("pbkdf2:sha256:%v$%s$%s", iterations, salt, hash)
}

func genSalt() string {
	var bytes = make([]byte, saltLength)
	rand.Read(bytes)
	for k, v := range bytes {
		bytes[k] = saltChars[v%byte(len(saltChars))]
	}
	return string(bytes)
}
