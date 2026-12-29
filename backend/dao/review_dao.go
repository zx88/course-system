package dao

import (
	"course-system/model"

	"gorm.io/gorm"
)

type ReviewDao struct {
	db *gorm.DB
}

func NewReviewDao(db *gorm.DB) *ReviewDao {
	return &ReviewDao{db: db}
}

// Exists 这个学员给这门课写没写过评价
func (d *ReviewDao) Exists(userID, courseID int64) (bool, error) {
	var n int64
	err := d.db.Model(&model.CourseReview{}).
		Where("user_id = ? AND course_id = ?", userID, courseID).Count(&n).Error
	return n > 0, err
}

// Add 新增一条评价，create_time 由数据库默认值填
func (d *ReviewDao) Add(r *model.CourseReview) error {
	return d.db.Create(r).Error
}

// PageByCourse 一门课的评价：新的在前面，带着学员的昵称
func (d *ReviewDao) PageByCourse(courseID int64, page, pageSize int) ([]model.Review, int64, error) {
	query := d.db.Table("course_review r").Where("r.course_id = ?", courseID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.Review
	err := query.Select("r.id, r.user_id, r.score, r.content, u.nickname, r.create_time").
		Joins("JOIN user u ON u.id = r.user_id").
		Order("r.id DESC").Offset((page - 1) * pageSize).Limit(pageSize).
		Scan(&rows).Error
	return rows, total, err
}

// Delete 删除一条评价
func (d *ReviewDao) Delete(id int64, userID int64) (int64, error) {
	res := d.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.CourseReview{})
	return res.RowsAffected, res.Error
}
