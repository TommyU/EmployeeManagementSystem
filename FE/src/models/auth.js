import { http } from '../lib/http.js'

// 认证 model
export const authApi = {
  login: ({ username, password }) =>
    http.post('/auth/login', { username, password }),
}
