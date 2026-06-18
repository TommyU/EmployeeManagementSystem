import { http } from '../lib/http.js'

// 考勤与假期 model
export const leaveApi = {
  // 2.1 提交请假申请
  apply: (payload) => http.post('/leave/apply', payload),

  // 2.2 审批请假申请
  review: ({ leave_record_id, status }) =>
    http.post('/leave/review', { leave_record_id, status }),

  // 2.3 查询假期余额（employee 查本人；admin 指定 employee_id）
  balanceGet: (employee_id) => http.post('/leave/balance/get', { employee_id }),

  // 2.4 调整假期余额（admin，设置绝对值）
  balanceAdjust: ({ employee_id, leave_type, balance_days }) =>
    http.post('/leave/balance/adjust', { employee_id, leave_type, balance_days }),

  // 补充：我的请假申请记录 — NEW_API §2.1
  myRecords: (status) => http.get('/leave/my-records', { status }),

  // 补充：待审批请假列表（admin）— NEW_API §2.2
  pendingList: () => http.get('/leave/pending-list'),

  // 补充：全员请假台账（admin，可选）— NEW_API §2.3
  list: (params) => http.post('/leave/list', params),
}
