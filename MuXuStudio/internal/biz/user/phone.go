package user

import (
	"errors"
	"regexp"
	"strings"
)

type Phone struct {
	Value string
}

var mainlandChinaPhone = regexp.MustCompile(`^\+861[3-9][0-9]{9}$`)

// Valid 校验是否为带 +86 前缀的中国大陆手机号。
func (p *Phone) Valid() error {
	if p == nil || !mainlandChinaPhone.MatchString(p.Value) {
		return errors.New("phone must be a mainland China mobile number in +86 format")
	}
	return nil
}

// Standardize 去除首尾空白、补齐 +86 前缀并更新当前手机号，然后校验格式。
func (p *Phone) Standardize() error {
	if p == nil {
		return p.Valid()
	}
	number := strings.TrimSpace(p.Value)
	if !strings.HasPrefix(number, "+86") {
		number = "+86" + number
	}
	p.Value = number
	if err := p.Valid(); err != nil {
		return err
	}
	return nil
}

// Desensitize 对已校验的标准手机号隐藏中间四位。
func (p *Phone) Desensitize() string {
	return p.Value[:6] + "****" + p.Value[10:]
}
