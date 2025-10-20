package aes

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// Encrypt :
func Encrypt(plaintext, bKey []byte) (string, error) {

	block, err := aes.NewCipher(bKey)
	if err != nil {
		return "", err
	}
	bPlaintext := PKCS7Padding([]byte(plaintext), block.BlockSize())
	ciphertext := make([]byte, aes.BlockSize+len(bPlaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext[aes.BlockSize:], bPlaintext)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// PKCS7Padding adds padding to data
func PKCS7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := make([]byte, padding)
	for i := range padtext {
		padtext[i] = byte(padding)
	}
	return append(data, padtext...)
}

// PKCS7UnPadding removes padding from data
func PKCS7UnPadding(data []byte) ([]byte, error) {
	length := len(data)
	unpadding := int(data[length-1])

	if unpadding > length {
		return nil, errors.New("unpadding size is greater than length of data")
	}

	return data[:(length - unpadding)], nil
}

// Decrypt :
func Decrypt(cipherText string, bKey []byte) (decryptedString string, err error) {
	cipherTextDecoded, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}
	if len(cipherTextDecoded) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}
	iv := cipherTextDecoded[:aes.BlockSize]
	cipherTextDecoded = cipherTextDecoded[aes.BlockSize:]

	block, err := aes.NewCipher(bKey)
	if err != nil {
		return "", err
	}
	mode := cipher.NewCBCDecrypter(block, []byte(iv))
	if len(cipherTextDecoded)%aes.BlockSize != 0 {
		return "", errors.New("ciphertext is not a multiple of the block size")
	}
	mode.CryptBlocks(cipherTextDecoded, cipherTextDecoded)
	result, err := PKCS7UnPadding(cipherTextDecoded)
	if err != nil {
		return "", err
	}
	return string(result), nil
}
