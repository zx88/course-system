package dao

import (
	"course-system/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type StudyDao struct {
	db *gorm.DB
}

func NewStudyDao(db *gorm.DB) *StudyDao {
	return &StudyDao{db: db}
}

// GetLesson 小节表里没有课程编号，连着章节表查出来
func (d *StudyDao) GetLesson(lessonID int64) (model.LessonInfo, error) {
	var lesson model.LessonInfo
	err := d.db.Table("lesson").
		Select("lesson.id, chapter.course_id, lesson.duration, lesson.is_free, lesson.video_url").
		Joins("JOIN chapter ON chapter.id = lesson.chapter_id").
		Where("lesson.id = ?", lessonID).
		Take(&lesson).Error
	return lesson, err
}

// Save 这一节已经有记录就更新；看完过的往回拖也还算看完
func (d *StudyDao) Save(r *model.StudyRecord) error {
	return d.db.Clauses(clause.OnConflict{
		DoUpdates: clause.Assignments(map[string]any{
			"position": r.Position,
			"finished": gorm.Expr("GREATEST(finished, ?)", r.Finished),
		}),
	}).Create(r).Error
}

// CountFinished 这个用户在这门课里看完的小节数
func (d *StudyDao) CountFinished(userID, courseID int64) (int64, error) {
	var n int64
	err := d.db.Model(&model.StudyRecord{}).
		Where("user_id = ? AND course_id = ? AND finished = ?", userID, courseID, 1).Count(&n).Error
	return n, err
}

// CountLessons 这门课一共有多少小节，小节表没有课程编号，要连章节表
func (d *StudyDao) CountLessons(courseID int64) (int64, error) {
	var n int64
	err := d.db.Table("lesson l").Joins("JOIN chapter h ON h.id = l.chapter_id").
		Where("h.course_id = ?", courseID).Count(&n).Error
	return n, err
}

// LastStudy 最近学的那一节，课程名和小节名一起带出来；没记录返回 gorm.ErrRecordNotFound
func (d *StudyDao) LastStudy(userID int64) (model.ContinueRow, error) {
	var row model.ContinueRow
	err := d.db.Table("study_record s").
		Select("s.course_id, c.title AS course_title, s.lesson_id, l.title AS lesson_title, s.position, l.duration, s.update_time AS last_learn_time").
		Joins("JOIN course c ON c.id = s.course_id").
		Joins("JOIN lesson l ON l.id = s.lesson_id").
		Where("s.user_id = ?", userID).
		Order("s.update_time DESC").
		Take(&row).Error
	return row, err
}
