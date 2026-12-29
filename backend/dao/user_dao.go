package dao

import (
	"course-system/model"
	"errors"

	"gorm.io/gorm"
)

type UserDao struct {
	db *gorm.DB
}

func NewUserDao(db *gorm.DB) *UserDao {
	return &UserDao{db: db}
}

// ExistByUsername 根据用户名查询用户是否存在
func (d *UserDao) ExistByUsername(username string) (bool, error) {
	var n int64
	err := d.db.Model(&model.User{}).Where("username = ?", username).Count(&n).Error
	return n > 0, err
}

// ExistByPhone 根据手机号查询用户是否存在
func (d *UserDao) ExistByPhone(phone string) (bool, error) {
	var n int64
	err := d.db.Model(&model.User{}).Where("phone = ?", phone).Count(&n).Error
	return n > 0, err
}

// GetByUsername 根据用户名查询用户信息
func (d *UserDao) GetByUsername(username string) (*model.User, error) {
	var user model.User
	err := d.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

// GetById 根据用户ID查询用户信息
func (d *UserDao) GetById(id int64) (model.User, error) {
	var user model.User
	err := d.db.First(&user, id).Error
	return user, err
}

// GetProfile 查学员的资料行，没填过资料时返回零值不算错
func (d *UserDao) GetProfile(userID int64) (model.UserProfile, error) {
	var p model.UserProfile
	err := d.db.Where("user_id = ?", userID).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.UserProfile{}, nil
	}
	return p, err
}

// Add 添加用户
func (d *UserDao) Add(user *model.User) error {
	return d.db.Create(user).Error
}

// Update 更新用户信息
func (d *UserDao) Update(id int64, fields map[string]any) error {
	return d.db.Model(&model.User{ID: id}).Updates(fields).Error
}

// UpdatePassword 更新用户密码
func (d *UserDao) UpdatePassword(id int64, password string) error {
	return d.db.Model(&model.User{ID: id}).Update("password", password).Error
}
