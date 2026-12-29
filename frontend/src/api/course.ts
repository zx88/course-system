import { get, post, del } from './request'
import type { Category, CourseDetail, FrontCourse, HotCourse, PageResult, Review } from '@/types'

export interface CourseQuery {
  page: number
  pageSize: number
  keyword?: string
  categoryId?: number
  sort?: string
}

/** 课程列表 */
export function fetchCourses(params: CourseQuery) {
  return get<PageResult<FrontCourse>>('/user/courses', params)
}

/** 课程分类列表 */
export function fetchCategories() {
  return get<Category[]>('/user/categories')
}

/** 热门课程 */
export function fetchHotCourses(limit = 10) {
  return get<HotCourse[]>('/user/courses/hot', { limit })
}

/** 课程详情：讲师 + 章节课时 */
export function fetchCourseDetail(id: number) {
  return get<CourseDetail>(`/user/courses/${id}`)
}

/** 课程评价列表 */
export function fetchReviews(courseId: number, params: { page: number; limit: number }) {
  return get<PageResult<Review>>(`/user/courses/${courseId}/reviews`, params)
}

/** 发表评价 */
export function createReview(data: { courseId: number; score: number; content: string }) {
  return post<void>('/user/reviews', data)
}

/** 删除自己的评价 */
export function deleteReview(id: number) {
  return del<void>(`/user/reviews/${id}`)
}
