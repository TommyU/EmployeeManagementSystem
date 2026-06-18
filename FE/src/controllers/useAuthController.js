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

  // 修改自己的密码。成功返回 true。
  const changePassword = async ({ old_password, new_password }) => {
    try {
      await authApi.changePassword({ old_password, new_password })
      message.success('密码修改成功')
      return true
    } catch (e) {
      const msg = e instanceof ApiError ? e.message : '密码修改失败'
      message.error(msg)
      return false
    }
  }

  // 管理员重置员工密码。成功返回 true。
  const resetPassword = async ({ employee_id, new_password }) => {
    try {
      await authApi.resetPassword({ employee_id, new_password })
      message.success('密码已重置')
      return true
    } catch (e) {
      const msg = e instanceof ApiError ? e.message : '密码重置失败'
      message.error(msg)
      return false
    }
  }

  return { doLogin, doLogout, changePassword, resetPassword }
}
