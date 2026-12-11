package helpers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"math/big"
	"os"
)

func GenerateRandomOTP() (string, error) {
	length := 6
	otp := ""

	chars := os.Getenv("CHARS")

	for range length {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		otp += string(chars[int(n.Int64())])
	}

	return otp, nil
}

func Encrypt(value []byte) ([]byte, error) {
	aesBlock, err := aes.NewCipher([]byte(os.Getenv("ENCRYPTION_KEY")))
	if err != nil {
		return nil, err
	}

	gcmInstance, err := cipher.NewGCM(aesBlock)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcmInstance.NonceSize())
	_, err = io.ReadFull(rand.Reader, nonce)
	if err != nil {
		return nil, err
	}

	cipheredText := gcmInstance.Seal(nonce, nonce, value, nil)

	return cipheredText, nil
}

func Decrypt(ciphered []byte) (string, error) {
	hashedPhrase := os.Getenv("ENCRYPTION_KEY")
	aesBlock, err := aes.NewCipher([]byte(hashedPhrase))
	if err != nil {
		return "", err
	}

	gcmInstance, err := cipher.NewGCM(aesBlock)
	if err != nil {
		return "", err
	}
	nonceSize := gcmInstance.NonceSize()
	if len(ciphered) < nonceSize {
		return "", errors.New("encrypted value is too short")
	}
	nonce, cipheredText := ciphered[:nonceSize], ciphered[nonceSize:]
	originalText, err := gcmInstance.Open(nil, nonce, cipheredText, nil)
	if err != nil {
		return "", err
	}
	return string(originalText), nil
}
