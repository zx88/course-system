package dao

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var hotKey = "course:hot"

type CourseCache struct {
	rdb *redis.Client
}

func getCourseKey(id int64) string {
	return fmt.Sprintf("course:detail:%d", id)
}

func NewCourseCache(rdb *redis.Client) *CourseCache {
	return &CourseCache{rdb: rdb}
}

// GetDetail 没有这个键返回 nil
func (c *CourseCache) GetDetail(ctx context.Context, id int64) (string, error) {
	return c.rdb.Get(ctx, getCourseKey(id)).Result()
}

// SetDetail 设置课程详情
func (c *CourseCache) SetDetail(ctx context.Context, id int64, data string, ttl time.Duration) error {
	return c.rdb.Set(ctx, getCourseKey(id), data, ttl).Err()
}

// DeleteDetail 删除课程详情
func (c *CourseCache) DeleteDetail(ctx context.Context, id int64) error {
	return c.rdb.Del(ctx, getCourseKey(id)).Err()
}

// AddHot 添加热门课程到列表
func (c *CourseCache) AddHot(ctx context.Context, id int64) error {
	return c.rdb.ZIncrBy(ctx, hotKey, 1, strconv.FormatInt(id, 10)).Err()
}

// TopHot 获取热门课程列表，取热度最高的 count 条（ZRevRange 的结束下标是闭区间，所以要减 1）
func (c *CourseCache) TopHot(ctx context.Context, count int64) ([]redis.Z, error) {
	if count <= 0 {
		return nil, nil
	}
	return c.rdb.ZRevRangeWithScores(ctx, hotKey, 0, count-1).Result()
}
