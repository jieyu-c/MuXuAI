package user

import (
	"context"
	"log/slog"
	"time"

	"jieyuc.cn/muxu/studio/internal/identity"
	"jieyuc.cn/muxu/studio/internal/token"
)

type User struct {
	ID           uint
	Phone        Phone
	PasswordHash Password
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

type Repo interface {
	FindByPhone(context.Context, Phone) (*User, error)
	Create(context.Context, *User) error
	FindById(context.Context, uint) (*User, error)
}

type Usecase struct {
	repo         Repo
	tokenManager *token.Manager
	logger       *slog.Logger
}

// NewUserUsecase 注入用户仓储、令牌管理器和日志组件，创建用户用例。
func NewUserUsecase(repo Repo, tokenManager *token.Manager, logger *slog.Logger) *Usecase {
	return &Usecase{repo: repo, tokenManager: tokenManager, logger: logger}
}

// Register 标准化手机号、检查重复注册并保存密码哈希。
func (u *Usecase) Register(ctx context.Context, phone, password string) error {
	phoneVO := Phone{phone}
	err := phoneVO.Standardize()
	if err != nil {
		return err
	}

	user, err := u.repo.FindByPhone(ctx, phoneVO)

	if err != nil {
		return err
	}
	if user != nil {
		u.logger.Warn("phone is already registered")
		return ErrUserAlreadyExists
	}

	passwordVO := Password{password}
	err = passwordVO.Hash()
	if err != nil {
		return err
	}

	registerUser := &User{
		Phone:        phoneVO,
		PasswordHash: passwordVO,
	}
	err = u.repo.Create(ctx, registerUser)
	if err != nil {
		return err
	}
	return nil
}

type LoginResult struct {
	Token    string
	ExpireAt time.Time
}

// Login 校验手机号和密码，成功后签发用户令牌。
func (u *Usecase) Login(ctx context.Context, phone, password string) (*LoginResult, error) {
	phoneVO := Phone{phone}
	err := phoneVO.Standardize()
	if err != nil {
		return nil, err
	}
	user, err := u.repo.FindByPhone(ctx, phoneVO)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUserNotExists
	}
	if !user.PasswordHash.Matches(password) {
		return nil, ErrPasswordWrong
	}
	u.logger.Info("user %s", user)

	authToken, expiredAt, err := u.tokenManager.Issue(ctx, int(user.ID))
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token:    authToken,
		ExpireAt: expiredAt,
	}, nil
}

type UserInfo struct {
	Phone string
}

// Me 读取上下文中的可信用户 ID，查询用户并返回脱敏手机号。
func (u *Usecase) Me(ctx context.Context) (*UserInfo, error) {
	userId, exists := identity.UserID(ctx)
	if !exists {
		return nil, ErrNotLogin
	}
	userVO, err := u.repo.FindById(ctx, uint(userId))
	if err != nil {
		return nil, err
	}
	if userVO == nil {
		return nil, ErrNotLogin
	}
	return &UserInfo{
		Phone: userVO.Phone.Desensitize(),
	}, nil
}
