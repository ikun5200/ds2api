package client

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"sync"

	dsprotocol "ds2api/internal/deepseek/protocol"
)

var (
	loginPublicKeyOnce sync.Once
	loginPublicKey     *rsa.PublicKey
	loginPublicKeyErr  error
)

// encryptLoginBody encrypts a JSON login payload the same way the DeepSeek web
// client does: AES-CBC with a random 16-byte key/IV, then RSA-OAEP(SHA-256)
// wrapping key||iv into the x-request-encryption-key header.
func encryptLoginBody(plain []byte) ([]byte, string, error) {
	pub, err := loadLoginPublicKey()
	if err != nil {
		return nil, "", err
	}
	return encryptLoginBodyWithKey(plain, pub)
}

func encryptLoginBodyWithKey(plain []byte, pub *rsa.PublicKey) ([]byte, string, error) {
	if pub == nil {
		return nil, "", fmt.Errorf("login public key is nil")
	}
	key := make([]byte, 16)
	iv := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		return nil, "", fmt.Errorf("generate login encryption key: %w", err)
	}
	if _, err := rand.Read(iv); err != nil {
		return nil, "", fmt.Errorf("generate login encryption iv: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, "", fmt.Errorf("create login cipher: %w", err)
	}
	padded := pkcs7Pad(plain, aes.BlockSize)
	body := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(body, padded)

	keyIV := make([]byte, 32)
	copy(keyIV[:16], key)
	copy(keyIV[16:], iv)
	wrapped, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, keyIV, nil)
	if err != nil {
		return nil, "", fmt.Errorf("wrap login encryption key: %w", err)
	}
	return body, base64.StdEncoding.EncodeToString(wrapped), nil
}

func loadLoginPublicKey() (*rsa.PublicKey, error) {
	loginPublicKeyOnce.Do(func() {
		der, err := base64.StdEncoding.DecodeString(dsprotocol.DeepSeekLoginPublicKeyBase64)
		if err != nil {
			loginPublicKeyErr = fmt.Errorf("decode login public key: %w", err)
			return
		}
		parsed, err := x509.ParsePKIXPublicKey(der)
		if err != nil {
			loginPublicKeyErr = fmt.Errorf("parse login public key: %w", err)
			return
		}
		pub, ok := parsed.(*rsa.PublicKey)
		if !ok {
			loginPublicKeyErr = fmt.Errorf("login public key is not RSA")
			return
		}
		loginPublicKey = pub
	})
	return loginPublicKey, loginPublicKeyErr
}

func pkcs7Pad(in []byte, blockSize int) []byte {
	if blockSize <= 0 {
		return in
	}
	padding := blockSize - len(in)%blockSize
	out := make([]byte, len(in)+padding)
	copy(out, in)
	for i := len(in); i < len(out); i++ {
		out[i] = byte(padding)
	}
	return out
}

// loginDeviceUUID derives a stable UUID-shaped client identifier from the
// account's website device_id. DeepSeek accepts it as x-device-id while the
// device_id itself remains the value that carries device trust.
func loginDeviceUUID(deviceID string) string {
	sum := sha256.Sum256([]byte("ds2api-login-device:" + deviceID))
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
