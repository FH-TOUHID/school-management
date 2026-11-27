package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// PBKDF2-HMAC-SHA256 is implemented with Go's standard library to avoid
// third-party dependencies in this local university project.
const iterations = 600000
const saltSize = 16
const keySize = 32

func ValidateNewPassword(password string) error {
	if len(password) < 12 || len(password) > 128 {
		return errors.New("password must be between 12 and 128 characters")
	}
	return nil
}

func HashPassword(password string) (string, error) {
	if err := ValidateNewPassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := pbkdf2SHA256([]byte(password), salt, iterations, keySize)
	return fmt.Sprintf("pbkdf2_sha256$%d$%s$%s", iterations,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func VerifyPassword(encoded, password string) bool {
	if len(password) > 128 {
		return false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	count, err := strconv.Atoi(parts[1])
	// Bounded so corrupted data cannot trigger extreme CPU work.
	if err != nil || count < 100000 || count > 1000000 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(salt) != saltSize {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(expected) != keySize {
		return false
	}
	candidate := pbkdf2SHA256([]byte(password), salt, count, len(expected))
	return subtle.ConstantTimeCompare(expected, candidate) == 1
}

// RFC 8018 PBKDF2, HMAC-SHA256. Only a single output block is needed for 32 bytes.
func pbkdf2SHA256(password, salt []byte, count, length int) []byte {
	result := make([]byte, 0, length)
	for block := uint32(1); len(result) < length; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < count; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		result = append(result, t...)
	}
	return result[:length]
}
