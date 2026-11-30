// Package token 签发并验证使用 AES-256-GCM 加密的访问令牌。
package token

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"jieyuc.cn/muxu/studio/internal/identity"
)

const maxTokenLength = 256

var decimalPattern = regexp.MustCompile(`^[0-9]+$`)

// ErrInvalidToken 统一表示无效或过期令牌，不暴露具体校验失败原因。
var ErrInvalidToken = errors.New("invalid or expired token")

// Manager 通过 New 构造，可安全并发使用。
// 令牌格式为 RawURLEncoding(nonce || GCM 密文及认证标签)。
// 明文格式为用户 ID|过期时间，时间使用 Unix 秒。
type Manager struct {
	aead cipher.AEAD
	ttl  time.Duration
	now  func() time.Time
}

// New 使用 32 字节随机密钥和至少一秒的有效期创建令牌管理器。
// 密钥应从安全配置加载，不应写入源代码。
func New(key []byte, ttl time.Duration) (*Manager, error) {
	if len(key) != 32 {
		return nil, errors.New("token key must contain exactly 32 bytes")
	}
	if ttl < time.Second {
		return nil, errors.New("token TTL must be at least one second")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Manager{aead: aead, ttl: ttl, now: time.Now}, nil
}

// Issue 为正整数用户 ID 签发令牌，返回与令牌一致的秒级过期时间。
// 每次签发使用新的随机 nonce，避免重复使用同一加密随机数。
func (m *Manager) Issue(ctx context.Context, userID int) (string, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return "", time.Time{}, err
	}
	if userID <= 0 {
		return "", time.Time{}, errors.New("user ID must be positive")
	}
	expiresAt := time.Unix(m.now().Add(m.ttl).Unix(), 0).UTC()
	plaintext := strconv.Itoa(userID) + "|" + strconv.FormatInt(expiresAt.Unix(), 10)
	nonce := make([]byte, m.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", time.Time{}, err
	}
	// 将 nonce 前置到密文，校验端可直接拆分；GCM 同时生成认证标签。
	sealed := m.aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.RawURLEncoding.EncodeToString(sealed), expiresAt, nil
}

// 在编译期检查是否实现 TokenVerifier 接口。
var _ identity.TokenVerifier = (*Manager)(nil)

// Verify 实现 identity.TokenVerifier，先认证解密，再解析用户 ID 与有效期。
// 拒绝超出平台 int 范围的用户 ID。
func (m *Manager) Verify(ctx context.Context, token string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if len(token) == 0 || len(token) > maxTokenLength {
		return "", ErrInvalidToken
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || base64.RawURLEncoding.EncodeToString(raw) != token {
		return "", ErrInvalidToken
	}
	nonceSize := m.aead.NonceSize()
	if len(raw) < nonceSize+m.aead.Overhead() {
		return "", ErrInvalidToken
	}
	plaintext, err := m.aead.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", ErrInvalidToken
	}
	idText, expiryText, ok := strings.Cut(string(plaintext), "|")
	if !ok || !decimalPattern.MatchString(idText) || !decimalPattern.MatchString(expiryText) {
		return "", ErrInvalidToken
	}
	id, err := strconv.Atoi(idText)
	if err != nil || id <= 0 {
		return "", ErrInvalidToken
	}
	expiry, err := strconv.ParseInt(expiryText, 10, 64)
	if err != nil || expiry <= 0 || m.now().Unix() >= expiry {
		return "", ErrInvalidToken
	}
	return strconv.Itoa(id), nil
}
