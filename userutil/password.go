package userutil

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// ErrPasswordTooLong 密码超过 bcrypt 的 72 字节限制
var ErrPasswordTooLong = errors.New("password exceeds 72 bytes, bcrypt only uses the first 72 bytes")

// Sum 加密密码
// 注意：bcrypt 仅使用密码的前 72 字节，超过部分会被静默截断。
// 注意：前后空白字符会被自动忽略。
func Sum(password string) (string, error) {
	password = strings.TrimSpace(password)
	if len(password) == 0 {
		return "", errors.New("password empty")
	}
	if len(password) > 72 {
		return "", ErrPasswordTooLong
	}

	bs, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if nil != err {
		return "", err
	}
	return string(bs), nil
}

// Check 检查明文密码是否与哈希值匹配
// input 为明文密码，hash 为 Sum 返回的哈希值
// 注意：无法区分密码错误和哈希格式损坏，如需区分请使用 CheckWithError
// 注意：前后空白字符会被自动忽略。
func Check(input, hash string) bool {
	input = strings.TrimSpace(input)
	if len(input) == 0 {
		return false
	}

	return nil == bcrypt.CompareHashAndPassword([]byte(hash), []byte(input))
}

// CheckWithError 检查明文密码是否与哈希值匹配，并返回详细错误
// 返回 (true, nil) 表示匹配，(false, nil) 表示密码不匹配，
// (false, err) 表示哈希格式损坏或其他错误
// 注意：前后空白字符会被自动忽略。
func CheckWithError(input, hash string) (bool, error) {
	input = strings.TrimSpace(input)
	if len(input) == 0 {
		return false, nil
	}

	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(input))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	return false, err
}
