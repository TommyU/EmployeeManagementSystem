import { http } from '../lib/http.js'

// 薪酬与社保 model
export const payrollApi = {
  // 3.1 月度全员一键算薪
  calculateSheet: ({ year_month, config }) =>
    http.post('/payroll/calculate-sheet', { year_month, config }),

  // 3.2 我的工资条（二次验密）
  myPayslip: ({ year_month, secure_password }) =>
    http.post('/payroll/my-payslip', { year_month, secure_password }),

  // 3.3 维护薪酬档案（admin upsert）
  profileUpsert: (payload) => http.post('/payroll/profile/upsert', payload),

  // 3.5 查询薪酬档案（admin）
  profileGet: (employee_id) =>
    http.post('/payroll/profile/get', { employee_id }),

  // 3.6 工资单审计列表（admin）
  sheetList: ({ year_month, employee_id, page = 1, page_size = 20 }) =>
    http.post('/payroll/sheet/list', { year_month, employee_id, page, page_size }),

  // 补充：工资单明细（admin）— NEW_API §3.1
  sheetDetail: ({ employee_id, year_month }) =>
    http.post('/payroll/sheet/detail', { employee_id, year_month }),
}
