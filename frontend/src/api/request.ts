import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

declare module 'axios' {
  export interface AxiosRequestConfig {
    /** 静默请求：业务失败时不弹全局提示（比如学习进度上报） */
    silent?: boolean
  }
}

const instance = axios.create({
  baseURL: '/api',
  timeout: 15000,
})

// 请求拦截：带上 JWT
instance.interceptors.request.use((config) => {
  const userStore = useUserStore()
  if (userStore.token) {
    config.headers.Authorization = `Bearer ${userStore.token}`
  }
  return config
})

// 响应拦截：后端 HTTP 恒 200，业务状态看 body.code
instance.interceptors.response.use(
  (response) => {
    const body = response.data
    if (body && typeof body.code === 'number') {
      if (body.code !== 0) {
        if (!response.config.silent) {
          ElMessage.error(body.msg || '请求失败')
        }
        // 401 = 未登录 / token 失效：清掉本地登录态
        if (body.code === 401) {
          useUserStore().logout()
        }
        return Promise.reject(new Error(body.msg || '请求失败'))
      }
      return body.data
    }
    return body
  },
  (error) => {
    if (!error?.config?.silent) {
      ElMessage.error('网络异常，请检查后端服务是否已启动')
    }
    return Promise.reject(error)
  },
)

export function get<T>(url: string, params?: object): Promise<T> {
  return instance.get(url, { params }) as unknown as Promise<T>
}

export function post<T>(url: string, data?: unknown, silent = false): Promise<T> {
  return instance.post(url, data, { silent }) as unknown as Promise<T>
}

export function put<T>(url: string, data?: unknown): Promise<T> {
  return instance.put(url, data) as unknown as Promise<T>
}

export function del<T>(url: string): Promise<T> {
  return instance.delete(url) as unknown as Promise<T>
}
