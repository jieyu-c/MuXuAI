package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	userpkg "jieyuc.cn/muxu/studio/internal/biz/user"
)

// User 是手机号账户的数据库持久化模型。
type User struct {
	gorm.Model
	// Phone 保存包含前导加号的 E.164 格式手机号。
	Phone string `gorm:"size:16;not null;uniqueIndex:idx_users_phone"`
	// PasswordHash 保存编码后的密码哈希，不保存明文。
	PasswordHash string `gorm:"type:text;not null" json:"-"`
}

// toDomain 将数据库模型转换为领域对象，保留软删除时间。
func toDomain(user User) *userpkg.User {
	var deletedAt *time.Time
	if user.DeletedAt.Valid {
		deletedAt = &user.DeletedAt.Time
	} else {
		deletedAt = nil
	}
	return &userpkg.User{
		ID:           user.ID,
		Phone:        userpkg.Phone{Value: user.Phone},
		PasswordHash: userpkg.Password{Value: user.PasswordHash},
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		DeletedAt:    deletedAt,
	}
}

// toPO 将领域对象转换为数据库模型。
func toPO(bizUser *userpkg.User) *User {
	var deletedAt gorm.DeletedAt
	if bizUser.DeletedAt != nil {
		deletedAt = gorm.DeletedAt{Time: *bizUser.DeletedAt, Valid: true}
	}
	return &User{
		Model: gorm.Model{
			ID: bizUser.ID, CreatedAt: bizUser.CreatedAt,
			UpdatedAt: bizUser.UpdatedAt, DeletedAt: deletedAt,
		},
		Phone:        bizUser.Phone.Value,
		PasswordHash: bizUser.PasswordHash.Value,
	}
}

type UserRepo struct {
	data *Data
}

// NewUserRepo 创建实现业务仓储接口的用户仓储。
func NewUserRepo(data *Data) userpkg.Repo {
	return &UserRepo{
		data: data,
	}
}

var _ userpkg.Repo = (*UserRepo)(nil)

// FindByPhone 按标准化手机号查询用户；不存在时返回 nil，而非存储层错误。
func (u *UserRepo) FindByPhone(ctx context.Context, phone userpkg.Phone) (*userpkg.User, error) {
	user, err := gorm.G[User](u.data.db).Where("phone = ?", phone.Value).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return toDomain(user), nil
}

// Create 将用户领域对象转换后写入数据库。
func (u *UserRepo) Create(ctx context.Context, user *userpkg.User) error {
	err := gorm.G[User](u.data.db).Create(ctx, toPO(user))
	return err
}

// FindById 按用户 ID 查询领域对象；不存在时返回 nil。
func (u *UserRepo) FindById(ctx context.Context, id uint) (*userpkg.User, error) {
	userPo, err := gorm.G[User](u.data.db).Where("id = ?", id).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return toDomain(userPo), nil
}
