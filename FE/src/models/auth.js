import { http } from '../lib/http.js'

// 认证 model
export const authApi = {
  login: ({ username, password }) =>
    http.post('/auth/login', { username, password }),

  // 修改当前登录用户自己的密码
  changePassword: ({ old_password, new_password }) =>
    http.post('/auth/change-password', { old_password, new_password }),

  // 管理员重置目标员工密码（员工忘记时使用）
  resetPassword: ({ employee_id, new_password }) =>
    http.post('/auth/reset-password', { employee_id, new_password }),
}
