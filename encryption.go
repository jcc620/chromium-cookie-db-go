package chromiumcookiedbgo

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha1"
	"crypto/sha256"
)

var (
	password   = "peanuts"
	salt       = []byte("saltysalt")
	length     = 16
	iterations = 1
	iv         = []byte("                ")
)

// chromiumEncryptValue encrypts a cookie value using the same algorithm as chromium
func chromiumEncryptValue(hostName, value string) ([]byte, error) {
	key, err := pbkdf2.Key(sha1.New, password, salt, iterations, length)
	if err != nil {
		return nil, err
	}

	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	cipher := cipher.NewCBCEncrypter(b, iv)

	valueBytes := []byte(value)
	m := sha256.New()
	_, err = m.Write([]byte(hostName))
	if err != nil {
		return nil, err
	}
	prefixBytes := m.Sum(nil)
	valueBytes = append(prefixBytes, valueBytes...)

	padLen := 16 - (len(valueBytes) % 16)
	for i := 0; i < padLen; i++ {
		valueBytes = append(valueBytes, byte(padLen))
	}

	encrypted := make([]byte, len(valueBytes))
	cipher.CryptBlocks(encrypted, valueBytes)
	encrypted = append([]byte("v10"), encrypted...)
	return encrypted, nil
}
