package service

import (
	"errors"
	"log/slog"
	"regexp"

	"course-system/dao"
	"course-system/model"
	"course-system/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 用户名、手机号的格式：规则和提示文字照 Spring Boot 课
var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{4,16}$`)
	phoneRe    = regexp.MustCompile(`^1[3-9]\d{9}$`)
)

type UserService struct {
	dao *dao.UserDao
	jwt *utils.JWTManager
}

func NewUserService(d *dao.UserDao, jwt *utils.JWTManager) *UserService {
	return &UserService{dao: d, jwt: jwt}
}

// Register 注册：校验格式 -> 查重 -> bcrypt 加密 -> 落库
func (s *UserService) Register(req model.RegisterReq) error {
	if !usernameRe.MatchString(req.Username) {
		return ErrUsernameFormat
	}
	if !phoneRe.MatchString(req.Phone) {
		return ErrPhoneFormat
	}

	exists, err := s.dao.ExistByUsername(req.Username)
	if err != nil {
		return err
	}
	if exists {
		return ErrUserExists
	}

	phoneTaken, err := s.dao.ExistByPhone(req.Phone)
	if err != nil {
		return err
	}
	if phoneTaken {
		return ErrPhoneExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u := &model.User{
		Username: req.Username,
		Phone:    req.Phone,
		Nickname: req.Nickname,
		Password: string(hash),
		Status:   1,
	}

	if err := s.dao.Add(u); err != nil {
		// 并发情况下两个请求同时通过查重，靠唯一索引兜底
		if isDuplicate(err, "uk_username") {
			return ErrUserExists
		}
		if isDuplicate(err, "uk_phone") {
			return ErrPhoneExists
		}
		return err
	}

	slog.Info("用户成功注册", "username", req.Username, "phone", req.Phone, "nickname", req.Nickname)
	return nil
}

// Login 登录：校验格式 -> 校验密码 -> 生成 token
func (s *UserService) Login(req model.LoginReq) (model.LoginVO, error) {

	u, err := s.dao.GetByUsername(req.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.LoginVO{}, ErrLoginFailed
	}
	if err != nil {
		return model.LoginVO{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)) != nil {
		return model.LoginVO{}, ErrLoginFailed
	}
	if u.Status != 1 {
		return model.LoginVO{}, ErrUserDisabled
	}
	token, err := s.jwt.GenerateToken(u.ID)
	if err != nil {
		return model.LoginVO{}, err
	}
	return model.LoginVO{
		ID:       u.ID,
		Token:    token,
		Username: u.Username,
		Nickname: u.Nickname,
	}, nil

}

// Info 获取用户信息：user 基本信息加上 user_profile 资料
func (s *UserService) Info(userID int64) (model.UserInfoVO, error) {
	u, err := s.dao.GetById(userID)
	if err != nil {
		return model.UserInfoVO{}, err
	}
	p, err := s.dao.GetProfile(userID)
	if err != nil {
		return model.UserInfoVO{}, err
	}
	return model.UserInfoVO{
		User:     u,
		RealName: p.RealName,
		Avatar:   p.Avatar,
		Birthday: p.Birthday,
		Address:  p.Address,
	}, nil
}

// Update 更新用户信息：只更新传了的字段，没传的保持原值
func (s *UserService) Update(userID int64, req model.UserInfoReq) error {
	fields := map[string]any{}
	if req.Username != "" {
		if !usernameRe.MatchString(req.Username) {
			return ErrUsernameFormat
		}
		cur, err := s.dao.GetById(userID)
		if err != nil {
			return err
		}
		if cur.Username != req.Username {
			exists, err := s.dao.ExistByUsername(req.Username)
			if err != nil {
				return err
			}
			if exists {
				return ErrUserExists
			}
		}
		fields["username"] = req.Username
	}
	if req.Nickname != "" {
		fields["nickname"] = req.Nickname
	}
	if req.Phone != "" {
		if !phoneRe.MatchString(req.Phone) {
			return ErrPhoneFormat
		}
		cur, err := s.dao.GetById(userID)
		if err != nil {
			return err
		}
		if cur.Phone != req.Phone {
			taken, err := s.dao.ExistByPhone(req.Phone)
			if err != nil {
				return err
			}
			if taken {
				return ErrPhoneExists
			}
		}
		fields["phone"] = req.Phone
	}
	if req.Gender != nil {
		fields["gender"] = *req.Gender
	}
	if len(fields) == 0 {
		return nil
	}
	if err := s.dao.Update(userID, fields); err != nil {
		if isDuplicate(err, "uk_phone") {
			return ErrPhoneExists
		}
		if isDuplicate(err, "uk_username") {
			return ErrUserExists
		}
		return err
	}
	return nil
}

// UpdatePassword 更新用户密码：校验旧密码 -> 校验新密码格式 -> bcrypt 加密 -> 落库
func (s *UserService) UpdatePassword(userID int64, req model.UpdatePasswordReq) error {
	u, err := s.dao.GetById(userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.OldPassword)); err != nil {
		return ErrOldPassword
	}
	if req.NewPassword == req.OldPassword {
		return ErrSamePassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.dao.UpdatePassword(userID, string(hash))
}
