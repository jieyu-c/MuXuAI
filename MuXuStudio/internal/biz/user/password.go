package user

import (
	"golang.org/x/crypto/bcrypt"
)

const maxPasswordBytes = 72

type Password struct {
	Value string
}

// Hash 将明文密码转换为加盐哈希，供持久化保存。
func (p *Password) Hash() error {
	hash, err := bcrypt.GenerateFromPassword([]byte(p.Value), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	p.Value = string(hash)
	return nil
}

// Matches 检查明文密码是否与已保存的哈希匹配。
func (p *Password) Matches(plaintext string) bool {
	if len(plaintext) == 0 || len(plaintext) > maxPasswordBytes {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(p.Value), []byte(plaintext)) == nil
}
