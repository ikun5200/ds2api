package client

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"ds2api/internal/config"
)

func TestEncryptLoginBodyRoundTrip(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate test key: %v", err)
	}
	plain := []byte(`{"email":"user@example.com","password":"secret"}`)

	body, keyHeader, err := encryptLoginBodyWithKey(plain, &priv.PublicKey)
	if err != nil {
		t.Fatalf("encryptLoginBodyWithKey: %v", err)
	}
	if len(body) == 0 || len(body)%aes.BlockSize != 0 {
		t.Fatalf("ciphertext length %d is not a positive AES block multiple", len(body))
	}
	if bytes.Contains(body, plain) {
		t.Fatal("ciphertext must not contain the plaintext")
	}

	wrapped, err := base64.StdEncoding.DecodeString(keyHeader)
	if err != nil {
		t.Fatalf("decode encryption key header: %v", err)
	}
	keyIV, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, wrapped, nil)
	if err != nil {
		t.Fatalf("decrypt wrapped key: %v", err)
	}
	if len(keyIV) != 32 {
		t.Fatalf("wrapped key length=%d want 32", len(keyIV))
	}
	block, err := aes.NewCipher(keyIV[:16])
	if err != nil {
		t.Fatalf("create test cipher: %v", err)
	}
	decrypted := make([]byte, len(body))
	cipher.NewCBCDecrypter(block, keyIV[16:]).CryptBlocks(decrypted, body)
	unpadded, err := pkcs7Unpad(decrypted, aes.BlockSize)
	if err != nil {
		t.Fatalf("unpad: %v", err)
	}
	if !bytes.Equal(unpadded, plain) {
		t.Fatalf("round trip mismatch: %q", unpadded)
	}

	body2, keyHeader2, err := encryptLoginBodyWithKey(plain, &priv.PublicKey)
	if err != nil {
		t.Fatalf("second encryptLoginBodyWithKey: %v", err)
	}
	if bytes.Equal(body, body2) || keyHeader == keyHeader2 {
		t.Fatal("each login encryption must use a fresh key and IV")
	}
}

func TestLoginDeviceUUIDStableAndShaped(t *testing.T) {
	first := loginDeviceUUID("device-a")
	if first != loginDeviceUUID("device-a") {
		t.Fatal("device UUID must be stable for the same device_id")
	}
	if first == loginDeviceUUID("device-b") {
		t.Fatal("different device_ids must produce different UUIDs")
	}
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !pattern.MatchString(first) {
		t.Fatalf("device UUID %q is not a v4-shaped UUID", first)
	}
}

func TestLoginReturnsMFARequiredError(t *testing.T) {
	t.Setenv("DS2API_DEEPSEEK_DEVICE_ID", "device-id")
	client := &Client{
		loginEncryptor: func(body []byte) ([]byte, string, error) { return body, "key", nil },
		regular: doerFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body: io.NopCloser(strings.NewReader(`{
					"code":0,
					"data":{"biz_code":14,"biz_msg":"MFA_VERIFICATION_CODE_REQUIRED","biz_data":{"mfa_session_id":"mfa-session"}}
				}`)),
				Request: req,
			}, nil
		}),
	}
	_, err := client.Login(context.Background(), config.Account{Email: "user@example.com", Password: "secret"})
	var mfaErr *LoginMFARequiredError
	if !errors.As(err, &mfaErr) {
		t.Fatalf("expected LoginMFARequiredError, got %v", err)
	}
	if mfaErr.SessionID != "mfa-session" {
		t.Fatalf("mfa session=%q want mfa-session", mfaErr.SessionID)
	}
	if !strings.Contains(err.Error(), "email verification code") {
		t.Fatalf("MFA error is not actionable: %v", err)
	}
}

func TestLoginDetectsMFAFromBizMessage(t *testing.T) {
	t.Setenv("DS2API_DEEPSEEK_DEVICE_ID", "device-id")
	client := &Client{
		loginEncryptor: func(body []byte) ([]byte, string, error) { return body, "key", nil },
		regular: doerFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body: io.NopCloser(strings.NewReader(`{
					"code":0,
					"data":{"biz_code":0,"biz_msg":"MFA_VERIFICATION_CODE_REQUIRED","biz_data":{}}
				}`)),
				Request: req,
			}, nil
		}),
	}
	_, err := client.Login(context.Background(), config.Account{Email: "user@example.com", Password: "secret"})
	var mfaErr *LoginMFARequiredError
	if !errors.As(err, &mfaErr) {
		t.Fatalf("expected LoginMFARequiredError from biz_msg, got %v", err)
	}
}

func pkcs7Unpad(in []byte, blockSize int) ([]byte, error) {
	if len(in) == 0 || len(in)%blockSize != 0 {
		return nil, errors.New("invalid padded length")
	}
	padding := int(in[len(in)-1])
	if padding == 0 || padding > blockSize || padding > len(in) {
		return nil, errors.New("invalid padding")
	}
	for _, b := range in[len(in)-padding:] {
		if int(b) != padding {
			return nil, errors.New("invalid padding bytes")
		}
	}
	return in[:len(in)-padding], nil
}
