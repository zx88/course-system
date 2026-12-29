package service

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"course-system/dao"
	"course-system/model"
	"course-system/response"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type CourseService struct {
	dao   *dao.CourseDao
	cache *dao.CourseCache
}

func NewCourseService(d *dao.CourseDao, c *dao.CourseCache) *CourseService {
	return &CourseService{dao: d, cache: c}
}

func (s *CourseService) Page(q *model.CourseQuery) (response.PageResult, error) {
	rows, total, err := s.dao.Page(q)
	if err != nil {
		return response.PageResult{}, err
	}
	return response.PageResult{
		Total: total,
		Rows:  rows,
	}, nil
}

// Categories 分类树：一级分类把子分类挂在 children 上
func (s *CourseService) Categories() ([]model.Category, error) {
	list, err := s.dao.ListCategories()
	if err != nil {
		return nil, err
	}
	return buildCategoryTree(list), nil
}

// buildCategoryTree 把平铺的分类列表组装成两级树
func buildCategoryTree(list []model.Category) []model.Category {
	childrenOf := make(map[int64][]model.Category)
	for _, item := range list {
		if item.ParentID != nil && *item.ParentID > 0 {
			// 子分类目前没有下级，children 给空数组，前端不用再判空
			item.Children = []model.Category{}
			childrenOf[*item.ParentID] = append(childrenOf[*item.ParentID], item)
		}
	}
	roots := make([]model.Category, 0, len(list))
	for _, item := range list {
		if item.ParentID != nil && *item.ParentID > 0 {
			continue
		}
		item.Children = childrenOf[item.ID]
		if item.Children == nil {
			item.Children = []model.Category{}
		}
		roots = append(roots, item)
	}
	return roots
}

// cacheDetail 缓存课程详情
func (s *CourseService) cacheDetail(ctx context.Context, id int64) (model.Course, error) {
	v, err := s.cache.GetDetail(ctx, id)
	if err == nil {
		if v == "" {
			return model.Course{}, ErrCourseNotFound
		}
		var course model.Course
		if err := json.Unmarshal([]byte(v), &course); err == nil {
			return course, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		slog.Error("读取缓存课程详情失败", "id", id, "err", err)
		return model.Course{}, err

	}

	course, err := s.dao.GetDetail(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 课程不存在，缓存一个空字符串，过期 1 分钟
		s.cache.SetDetail(ctx, id, "", time.Minute)
		return course, ErrCourseNotFound
	}
	if err != nil {
		return course, err
	}
	data, err := json.Marshal(course)
	if err != nil {
		return course, err
	}
	if err := s.cache.SetDetail(ctx, id, string(data), 30*time.Minute); err != nil {
		slog.Error("缓存课程详情失败", "id", id, "err", err)
	}
	return course, nil
}

// Detail 课程不存在或者没上架，都返回同一句提示
func (s *CourseService) Detail(ctx context.Context, id int64) (model.Course, error) {
	course, err := s.cacheDetail(ctx, id)
	if err != nil {
		return course, err
	}
	if err := s.cache.AddHot(ctx, id); err != nil {
		return course, nil
	}
	return course, nil
}

// Hot 获取热门课程列表，取热度前 limit 名，跳过未上架的课程
func (s *CourseService) Hot(ctx context.Context, limit int64) ([]model.HotCourse, error) {
	zs, err := s.cache.TopHot(ctx, limit)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(zs))
	for _, z := range zs {
		id, _ := strconv.ParseInt(z.Member.(string), 10, 64)
		ids = append(ids, id)
	}
	courses, err := s.dao.ListOnShelf(ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]model.Course)
	for _, c := range courses {
		byID[c.ID] = c
	}
	hotCourses := make([]model.HotCourse, 0, len(zs))
	for i, z := range zs {
		c, ok := byID[ids[i]]
		if !ok {
			continue
		}
		hotCourses = append(hotCourses, model.HotCourse{
			ID:    c.ID,
			Title: c.Title,
			Hot:   int(z.Score),
		})
	}
	return hotCourses, nil
}

// Update 后台改课程：写库成功后删掉详情缓存
func (s *CourseService) Update(ctx context.Context, id int64, req model.CourseEditReq) error {
	fields := map[string]any{}
	if req.Title != nil {
		fields["title"] = *req.Title
	}
	if req.Subtitle != nil {
		fields["subtitle"] = *req.Subtitle
	}
	if req.Cover != nil {
		fields["cover"] = *req.Cover
	}
	if req.Price != nil {
		fields["price"] = *req.Price
	}
	if req.Level != nil {
		fields["level"] = *req.Level
	}
	if req.CategoryID != nil {
		fields["category_id"] = *req.CategoryID
	}
	if req.TeacherID != nil {
		fields["teacher_id"] = *req.TeacherID
	}
	if req.Status != nil {
		fields["status"] = *req.Status
	}

	affected, err := s.dao.Update(id, fields)
	if err != nil {
		return err
	}
	// MySQL 的 RowsAffected：值没变化也是 0，所以还要确认课程本身在不在
	if affected == 0 {
		if _, err := s.dao.GetDetail(id); errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrCourseNotFound
		} else if err != nil {
			return err
		}
	}

	if err := s.cache.DeleteDetail(ctx, id); err != nil {
		slog.Error("删除课程详情缓存失败", "id", id, "err", err)
	}
	return nil
}
