import { http } from '../lib/http.js'

// 轻量级资产管理 model
export const assetApi = {
  // 4.1 录入新资产
  create: ({ asset_no, model }) => http.post('/asset/create', { asset_no, model }),

  // 4.2 指派或变更领用人
  assign: ({ asset_no, employee_id, assigned_at_timestamp }) =>
    http.post('/asset/assign', { asset_no, employee_id, assigned_at_timestamp }),

  // 4.3 资产交接核对与确认收回
  returnConfirm: ({ asset_no }) => http.post('/asset/return-confirm', { asset_no }),

  // 补充：资产列表查询（admin）— NEW_API §4.1
  list: (params) => http.post('/asset/list', params),

  // 补充：我的资产列表（employee）— NEW_API §4.2
  myList: () => http.get('/asset/my-list'),
}
