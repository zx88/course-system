/** 价格：0 元显示「免费」 */
export function formatPrice(price: number): string {
  return price > 0 ? `¥${price.toFixed(2)}` : '免费'
}

/** 秒数格式化成 mm:ss */
export function formatDuration(seconds: number): string {
  const total = Math.max(0, Math.floor(seconds || 0))
  const minutes = Math.floor(total / 60)
  const rest = total % 60
  return `${String(minutes).padStart(2, '0')}:${String(rest).padStart(2, '0')}`
}

/** 后端时间字符串（2026-10-29T15:04:05+08:00）只取日期 */
export function formatDate(value?: string | null): string {
  if (!value) return ''
  return value.slice(0, 10)
}

/** 后端时间字符串转成日期+时间展示（2026-09-29 19:06:40） */
export function formatDateTime(value?: string | null): string {
  if (!value) return ''
  return value.replace('T', ' ').slice(0, 19)
}

/** 昵称首字，用作头像占位 */
export function firstChar(name?: string | null): string {
  return (name || '学').trim().charAt(0)
}

/** 后端返回的相对路径（/uploads/x.jpg）统一走 /api 代理 */
export function resolveAsset(path?: string | null): string {
  if (!path) return ''
  if (/^(https?:)?\/\//.test(path) || path.startsWith('data:')) return path
  return `/api${path.startsWith('/') ? path : `/${path}`}`
}

/** 余额：两位小数 */
export function formatBalance(value?: number | null): string {
  return (value ?? 0).toFixed(2)
}

const JUST_BOUGHT_KEY = 'just_bought_course'

/** 记住刚购买的课程，用于「我的课程」列表上的「刚购买」标记 */
export function markJustBought(courseId: number): void {
  sessionStorage.setItem(JUST_BOUGHT_KEY, String(courseId))
}

/** 读取刚购买的课程 id，没有则返回 0 */
export function readJustBought(): number {
  return Number(sessionStorage.getItem(JUST_BOUGHT_KEY) || 0)
}
