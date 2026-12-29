package model

import "time"

// User 学员，对应数据库中的 user 表
type User struct {
	ID       int64  `json:"id"`       // 主键
	Username string `json:"username"` // 用户名
	Password string `json:"-"`        // 密码
	Nickname string `json:"nickname"` // 昵称
	Phone    string `json:"phone"`    // 手机号
	Gender   int    `json:"gender"`   // 性别
	Balance  int    `json:"balance"`  // 钱包余额
	Status   int    `json:"-"`        // 状态
}

// UserProfile 用户资料表 user_profile，和学员一对一
type UserProfile struct {
	ID       int64      // 主键
	UserID   int64      // 学员编号
	RealName *string    // 真实姓名
	Avatar   *string    // 头像地址
	Birthday *time.Time // 生日
	Address  *string    // 收货地址
}

func (UserProfile) TableName() string { return "user_profile" }

// UserInfoVO 用户信息接口返回：user 基本信息加上 user_profile 资料
type UserInfoVO struct {
	User
	RealName *string    `json:"realName"`
	Avatar   *string    `json:"avatar"`
	Birthday *time.Time `json:"birthday"`
	Address  *string    `json:"address"`
}

// RegisterReq 注册请求参数
type RegisterReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6,max=20"`
	Nickname string `json:"nickname" binding:"required,max=20"`
	Phone    string `json:"phone" binding:"required"`
}

// LoginReq 登录请求参数
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginVO 登录成功后返回给前端的数据
type LoginVO struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Token    string `json:"token"`
}

// UserInfoReq 更新用户信息请求参数
type UserInfoReq struct {
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
	Gender   *int   `json:"gender" binding:"omitempty,min=0,max=2"`
}

// UpdatePasswordReq 更新用户密码请求参数
type UpdatePasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6,max=20"`
}
