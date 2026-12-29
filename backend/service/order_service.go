package service

import (
	"context"
	dao "course-system/dao"
	"course-system/model"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	"gorm.io/gorm"
)

type OrderService struct {
	db    *gorm.DB
	cache *dao.CourseCache
}

func NewOrderService(db *gorm.DB, cache *dao.CourseCache) *OrderService {
	return &OrderService{
		db:    db,
		cache: cache,
	}
}

// Buy 购买课程，所有步骤放在一个事务中，任何一步失败都回滚；免费课程只报名不建订单
func (s *OrderService) Buy(ctx context.Context, userID, courseID int64) (string, error) {
	var orderOn string
	var free bool // 免费课程：只报名，不生成订单也不扣钱
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// 1.课程是否存在且上架
		var course model.Course
		err := tx.Where("id = ? AND status = ?", courseID, 1).First(&course).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCourseNotFound
		}
		if err != nil {
			return err
		}
		// 2. 检查用户是否已购买
		var n int64
		err = tx.Model(&model.Enrollment{}).Where("user_id = ? AND course_id = ?", userID, courseID).Count(&n).Error
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrBought
		}
		// 3. 免费课程：跳过扣余额和建订单，直接报名
		if course.Price <= 0 {
			free = true
			if err := tx.Create(&model.Enrollment{
				UserID:   userID,
				CourseID: courseID,
			}).Error; err != nil {
				return err
			}
			return tx.Model(&model.Course{}).Where("id = ?", courseID).
				Update("student_count", gorm.Expr("student_count + ?", 1)).Error
		}
		// 4. 扣余额，够不够由数据库在一条语句中判断
		res := tx.Model(&model.User{}).Where("id = ? AND balance >= ?", userID, course.Price).
			Update("balance", gorm.Expr("balance - ?", course.Price))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotMoney
		}
		// 5. 生成订单：保存下单这一刻的标题和价格
		now := time.Now()
		orderOn = now.Format("20060102150405") + fmt.Sprintf("%04d", rand.IntN(10000))
		order := &model.CourseOrder{
			OrderNo:     orderOn,
			UserID:      userID,
			CourseID:    courseID,
			CourseTitle: course.Title,
			CoursePrice: course.Price,
			PayAmount:   course.Price,
			Status:      1,
			PayTime:     now,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		// 6. 加入我的课程
		if err := tx.Create(&model.Enrollment{
			UserID:   userID,
			CourseID: courseID,
		}).Error; err != nil {
			return err
		}
		//7. 学习人数加一
		return tx.Model(&model.Course{}).Where("id = ?", courseID).
			Update("student_count", gorm.Expr("student_count + ?", 1)).Error
	})
	// 两个请求同时买一门课程：选课表唯一索引兜底
	if isDuplicate(err, "uk_user_course") {
		return "", ErrBought
	}
	if err != nil {
		return "", err
	}
	// 学习人数变了，先改数据库，再删除缓存
	if err := s.cache.DeleteDetail(ctx, courseID); err != nil {
		slog.Error("删除课程详情缓存失败", "id", courseID, "err", err)
	}
	if free {
		slog.Info("免费课程报名成功", "courseID", courseID, "userID", userID)
		return "", nil
	}
	slog.Info("购买课程成功", "orderNo", orderOn, "courseID", courseID, "userID", userID)
	return orderOn, nil
}
