/** 后端统一响应体：code 为 0 表示成功，为 1 时 msg 是中文错误提示 */
export interface ApiBody<T> {
  code: number
  msg: string
  data: T
}

/** 通用分页结果 */
export interface PageResult<T> {
  total: number
  rows: T[]
}

/** 课程列表的一行 */
export interface FrontCourse {
  id: number
  title: string
  cover: string | null
  price: number
  level: string
  studentCount: number
  teacherName: string
  categoryName: string
}

/** 课程分类树：children 为该一级分类下的子分类，一级分类 parentId 为 null */
export interface Category {
  id: number
  name: string
  parentId: number | null
  children: Category[]
}

/** 热门课程 */
export interface HotCourse {
  id: number
  title: string
  hot: number
}

/** 讲师 */
export interface Teacher {
  id: number
  name: string
  title: string
  intro: string
  avatar: string | null
}

/** 课时（详情里没有视频地址） */
export interface Lesson {
  id: number
  chapterId: number
  title: string
  duration: number
  isFree: number
}

/** 章节 */
export interface Chapter {
  id: number
  title: string
  sort: number
  lessons: Lesson[]
}

/** 课程详情 */
export interface CourseDetail {
  id: number
  title: string
  subtitle: string | null
  cover: string | null
  price: number
  level: string
  studentCount: number
  avgScore: number
  reviewCount: number
  teacher: Teacher
  chapters: Chapter[]
}

/** 课程评价 */
export interface Review {
  id: number
  /** 评价人编号，用来判断是不是自己发的 */
  userId: number
  score: number
  content: string
  nickname: string
  avatar: string | null
  createTime: string
}

/** 我的课程 */
export interface MyCourse {
  courseId: number
  title: string
  cover: string | null
  teacherName: string
  progress: number
  lastLearnTime: string | null
}

/** 继续学习 */
export interface ContinueInfo {
  courseId: number
  courseTitle: string
  lessonId: number
  lessonTitle: string
  position: number
  duration: number
  lastLearnTime: string
}

/** 当前登录用户：user 基本信息 + user_profile 资料 */
export interface UserInfo {
  id: number
  username: string
  nickname: string
  phone: string
  gender: number
  balance: number
  realName: string | null
  avatar: string | null
  birthday: string | null
  address: string | null
}

/** 登录成功后返回的数据 */
export interface LoginResult {
  id: number
  username: string
  nickname: string
  token: string
}
