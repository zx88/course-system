import { get, post, put } from './request'
import type { ContinueInfo, LoginResult, MyCourse, PageResult, UserInfo } from '@/types'

export interface LoginParams {
  username: string
  password: string
}

export interface RegisterParams {
  username: string
  password: string
  nickname: string
  phone: string
}

export interface UpdateInfoParams {
  username?: string
  nickname?: string
  phone?: string
  gender?: number
}

export interface UpdatePasswordParams {
  oldPassword: string
  newPassword: string
}

/** 注册新账号 */
export function register(data: RegisterParams) {
  return post<void>('/user/register', data)
}

/** 登录，成功返回 token */
export function login(data: LoginParams) {
  return post<LoginResult>('/user/login', data)
}

/** 当前登录用户信息（含余额） */
export function getInfo() {
  return get<UserInfo>('/user/info')
}

/** 修改基本资料：只传要改的字段 */
export function updateInfo(data: UpdateInfoParams) {
  return put<void>('/user/info', data)
}

/** 修改密码：需要原密码 */
export function updatePassword(data: UpdatePasswordParams) {
  return put<void>('/user/password', data)
}

/** 购买课程，返回订单号（免费课为空串） */
export function buyCourse(courseId: number) {
  return post<string>('/user/orders', { courseId })
}

/** 上报学习进度，静默提交不打扰用户 */
export function saveProgress(lessonId: number, position: number) {
  return post<void>('/user/progress', { lessonId, position }, true)
}

/** 我的课程列表 */
export function getMyCourses(params: { page: number; limit: number }) {
  return get<PageResult<MyCourse>>('/user/my-courses', params)
}

/** 继续学习 */
export function getContinue() {
  return get<ContinueInfo | null>('/user/continue')
}

/** 取课时视频地址：免费试看或已购买才给 */
export function getLessonVideo(lessonId: number) {
  return get<string>(`/user/lessons/${lessonId}/video`)
}
