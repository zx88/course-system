package dao

import (
	"course-system/model"

	"gorm.io/gorm"
)

type EnrollDao struct {
	db *gorm.DB
}

func NewEnrollDao(db *gorm.DB) *EnrollDao {
	return &EnrollDao{db: db}
}

// Exists 这个学员买过这门课没有
func (d *EnrollDao) Exists(userID, courseID int64) (bool, error) {
	var n int64
	err := d.db.Model(&model.Enrollment{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).Count(&n).Error
	return n > 0, err
}

// UpdateProgress 进度和最后学习时间写回选课记录
func (d *EnrollDao) UpdateProgress(userID, courseID int64, progress int) error {
	return d.db.Model(&model.Enrollment{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).
		Updates(map[string]any{"progress": progress, "last_learn_time": gorm.Expr("NOW()")}).Error
}

// ListMine 我的课程：最近学过的在前面，没学过的排在后面
func (d *EnrollDao) ListMine(userID int64, page, pageSize int) ([]model.MyCourse, int64, error) {
	query := d.db.Table("enrollment e").Where("e.user_id = ?", userID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.MyCourse
	err := query.Select("e.course_id, c.title, c.cover, t.name AS teacher_name, e.progress, e.last_learn_time").
		Joins("JOIN course c ON c.id = e.course_id").
		Joins("LEFT JOIN teacher t ON t.id = c.teacher_id").
		Order("e.last_learn_time IS NULL, e.last_learn_time DESC, e.create_time DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Scan(&rows).Error
	return rows, total, err
}
