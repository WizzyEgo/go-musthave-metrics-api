// Package hash считает и проверяет HMAC-SHA256 подпись тела HTTP-запроса.
package hash

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

// Header — имя HTTP-заголовка с подписью тела запроса или ответа.
const Header = "HashSHA256"

const encodedSumLen = 44 // base64.StdEncoding.EncodedLen(sha256.Size)

// Sum считает HMAC-SHA256 от тела и возвращает его в base64.
// Ключ — секрет, переданный агенту и серверу на старте.
func Sum(body []byte, key string) string {
	return SumKey(body, []byte(key))
}

// SumKey считает HMAC-SHA256 от тела и ключа в виде байт.
func SumKey(body, key []byte) string {
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	var sum [sha256.Size]byte
	mac.Sum(sum[:0])

	var encoded [encodedSumLen]byte
	base64.StdEncoding.Encode(encoded[:], sum[:])
	return string(encoded[:])
}

// Valid сообщает, совпадает ли полученная base64-подпись с HMAC тела.
func Valid(body []byte, key, sum string) bool {
	return ValidKey(body, []byte(key), sum)
}

// ValidKey проверяет подпись, используя ключ в виде байт.
func ValidKey(body, key []byte, sum string) bool {
	if len(sum) != encodedSumLen {
		return false
	}
	var got [sha256.Size]byte
	n, err := base64.StdEncoding.Decode(got[:], []byte(sum))
	if err != nil || n != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(body)
	var expected [sha256.Size]byte
	mac.Sum(expected[:0])
	return hmac.Equal(expected[:], got[:])
}
