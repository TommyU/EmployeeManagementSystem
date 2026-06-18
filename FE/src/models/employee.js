import { http } from '../lib/http.js'

// 员工花名册 model
export const employeeApi = {
  // 1.2 创建员工（除 username/password 外字段均可选）
  create: (payload) => http.post('/employee/create', payload),

  // 1.3 员工列表查询（带脱敏）
  list: ({ status, page = 1, page_size = 20 }) =>
    http.post('/employee/list', { status, page, page_size }),

  // 补充：单员工详情（脱敏）— NEW_API §1.1
  get: (employee_id) => http.post('/employee/get', { employee_id }),

  // 补充：我的个人信息 — NEW_API §1.2
  myProfile: () => http.get('/employee/my-profile'),

  // 1.4 高权查看高敏信息（二次验密）
  getSensitiveInfo: ({ employee_id, secure_password }) =>
    http.post('/employee/get-sensitive-info', { employee_id, secure_password }),

  // 1.5 合同到期 30 天预警列表
  contractWarningList: () => http.get('/employee/contract-warning-list'),
}
