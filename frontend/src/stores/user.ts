import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { getInfo, login as loginApi, type LoginParams } from '@/api/user'
import type { LoginResult, UserInfo } from '@/types'

const TOKEN_KEY = 'course_token'
const USER_KEY = 'course_user'

export type AuthMode = 'login' | 'register'

function readUser(): UserInfo | null {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as UserInfo) : null
  } catch {
    return null
  }
}

export const useUserStore = defineStore('user', () => {
  /** JWT，持久化到 localStorage，刷新页面不掉登录 */
  const token = ref(localStorage.getItem(TOKEN_KEY) || '')
  const user = ref<UserInfo | null>(readUser())

  /** 登录 / 注册弹窗状态，全局共用 */
  const authVisible = ref(false)
  const authMode = ref<AuthMode>('login')

  /** 刚购买完让顶栏余额闪一下橙色 */
  const balanceFlash = ref(false)
  let flashTimer = 0

  const isLogin = computed(() => Boolean(token.value))
  const nickname = computed(() => user.value?.nickname || '')
  const balance = computed(() => user.value?.balance ?? 0)

  function openAuth(mode: AuthMode = 'login') {
    authMode.value = mode
    authVisible.value = true
  }

  function closeAuth() {
    authVisible.value = false
  }

  /** 登录成功后保存 token 并拉一次用户信息 */
  async function login(params: LoginParams) {
    const data: LoginResult = await loginApi(params)
    token.value = data.token
    localStorage.setItem(TOKEN_KEY, data.token)
    await fetchInfo()
    closeAuth()
  }

  async function fetchInfo() {
    if (!token.value) return
    try {
      const info = await getInfo()
      user.value = info
      localStorage.setItem(USER_KEY, JSON.stringify(info))
    } catch {
      // 失败提示与登录态清理已由请求拦截器处理
    }
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }

  function flashBalance() {
    balanceFlash.value = true
    window.clearTimeout(flashTimer)
    flashTimer = window.setTimeout(() => {
      balanceFlash.value = false
    }, 3000)
  }

  return {
    token,
    user,
    authVisible,
    authMode,
    balanceFlash,
    isLogin,
    nickname,
    balance,
    openAuth,
    closeAuth,
    login,
    fetchInfo,
    logout,
    flashBalance,
  }
})
