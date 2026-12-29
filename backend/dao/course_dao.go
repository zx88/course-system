package dao

import (
	"math"

	"course-system/model"

	"gorm.io/gorm"
)

type CourseDao struct {
	db *gorm.DB
}

func NewCourseDao(db *gorm.DB) *CourseDao {
	return &CourseDao{db: db}
}

// Page 获取已上架课程， 分类，关键字可以不传，排序只认hot和new
func (d *CourseDao) Page(q *model.CourseQuery) ([]*model.FrontCourse, int64, error) {
	query := d.db.Table("course c").Where("c.status = ?", 1)
	if q.CategoryID > 0 {
		sub := d.db.Table("category").Select("id").Where("id = ? OR parent_id = ?", q.CategoryID, q.CategoryID)
		query = query.Where("c.category_id IN (?)", sub)
	}
	if q.Keyword != "" {
		query = query.Where("c.title LIKE ?", "%"+q.Keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "c.create_time DESC"
	if q.Sort == "hot" {
		order = "c.hot DESC"
	}
	var rows []*model.FrontCourse
	err := query.Select("c.id, c.title, c.cover, c.price, c.level, c.student_count, t.name AS teacher_name, g.name AS category_name").
		Joins("LEFT JOIN teacher t ON t.id = c.teacher_id").
		Joins("LEFT JOIN category g ON g.id = c.category_id").
		Order(order).
		Offset((q.Page - 1) * q.PageSize).
		Limit(q.PageSize).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// ListCategories 全部分类，按 id 升序；前端用来渲染分类筛选项
func (d *CourseDao) ListCategories() ([]model.Category, error) {
	var list []model.Category
	err := d.db.Table("category").Select("id, name, parent_id").Order("id").Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

// ListOnShelf 按 id 列表取已上架课程的 id 和标题，热门榜拼展示信息用
func (d *CourseDao) ListOnShelf(ids []int64) ([]model.Course, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.Course
	err := d.db.Table("course").
		Select("id, title").
		Where("id IN ?", ids).
		Where("status = ?", 1).
		Find(&rows).Error
	return rows, err
}

// Update 局部更新课程，只改 fields 里出现的列，返回受影响行数
func (d *CourseDao) Update(id int64, fields map[string]any) (int64, error) {
	if len(fields) == 0 {
		return 0, nil
	}
	res := d.db.Model(&model.Course{}).Where("id = ?", id).Updates(fields)
	return res.RowsAffected, res.Error
}

// bySort 章节、小节都按 sort 升序
func bySort(db *gorm.DB) *gorm.DB {
	return db.Order("sort")
}

// GetDetail 已上架的一门课：讲师、章节、小节、平均评分一起带出来
func (d *CourseDao) GetDetail(id int64) (model.Course, error) {
	var c model.Course
	err := d.db.Preload("Teacher").
		Preload("Chapters", bySort).
		Preload("Chapters.Lessons", bySort).
		Where("status = ?", 1).
		First(&c, id).Error
	if err != nil {
		return c, err
	}

	// 没有评价时 AVG 会返回 NULL，用 COALESCE 兜成 0
	var stat struct {
		AvgScore    float64
		ReviewCount int64
	}
	if err := d.db.Table("course_review").
		Select("COALESCE(AVG(score), 0) AS avg_score, COUNT(*) AS review_count").
		Where("course_id = ?", id).
		Scan(&stat).Error; err != nil {
		return c, err
	}
	c.AvgScore = math.Round(stat.AvgScore*10) / 10
	c.ReviewCount = stat.ReviewCount
	return c, nil
}
