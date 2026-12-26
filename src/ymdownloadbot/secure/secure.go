package secure

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
)

func Encrypt(rawData string, secret []byte) ([]byte, error) {
	if decodedSecret, err := base64.StdEncoding.DecodeString(string(secret)); err == nil {
		secret = decodedSecret
	}

	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())

	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(
		nil,
		nonce,
		[]byte(rawData),
		nil,
	)

	return append(nonce, ciphertext...), nil
}

func Decrypt(encrypted []byte, secret []byte) (string, error) {
	if decodedSecret, err := base64.StdEncoding.DecodeString(string(secret)); err == nil {
		secret = decodedSecret
	}

	block, err := aes.NewCipher(secret)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	if len(encrypted) < gcm.NonceSize() {
		return "", fmt.Errorf("invalid encrypted data")
	}

	nonce := encrypted[:gcm.NonceSize()]
	ciphertext := encrypted[gcm.NonceSize():]

	plaintext, err := gcm.Open(
		nil,
		nonce,
		ciphertext,
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("decrypt token: %w", err)
	}

	return string(plaintext), nil
}
