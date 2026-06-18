import { App } from 'antd'
import { authApi } from '../models/auth.js'
import { useAuth } from '../context/AuthContext.jsx'
import { ApiError } from '../lib/http.js'

// 认证 controller：登录编排 + 会话写入
export function useAuthController() {
  const { message } = App.useApp()
  const { login, logout } = useAuth()

  const doLogin = async ({ username, password }) => {
    try {
      const data = await authApi.login({ username, password })
      login(data)
      message.success(`欢迎，${data.real_name}`)
      return data
    } catch (e) {
      const msg = e instanceof ApiError ? e.message : '登录失败'
      message.error(msg)
      throw e
    }
  }

  const doLogout = () => {
    logout()
    message.success('已退出登录')
  }

  return { doLogin, doLogout }
}
