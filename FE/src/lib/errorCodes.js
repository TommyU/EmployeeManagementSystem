// 业务错误码枚举 —— 与后端文档 §业务错误码 对齐
// 0 成功；1-100 系统底层；101+ 业务错误
export const ErrorCode = {
  OK: 0,
  AI_ERROR: 1,
  DB_ERROR: 2,
  CACHE_ERROR: 3,
  NO_PAYROLL_PROFILE: 101,
  LEAVE_BALANCE_INSUFFICIENT: 102,
  PAYSLIP_NOT_FOUND: 103,
  SECURE_PASSWORD_FAIL: 104,
  NO_PERMISSION: 105,
  PARAM_ERROR: 106,
}

// code -> 友好文案
export const ERROR_MESSAGE = {
  [ErrorCode.AI_ERROR]: 'AI 服务访问异常',
  [ErrorCode.DB_ERROR]: '数据库连接失败',
  [ErrorCode.CACHE_ERROR]: '缓存连接失败',
  [ErrorCode.NO_PAYROLL_PROFILE]: '员工未配置薪酬档案，算薪终止',
  [ErrorCode.LEAVE_BALANCE_INSUFFICIENT]: '假期余额不足，无法批准',
  [ErrorCode.PAYSLIP_NOT_FOUND]: '指定月份工资单不存在',
  [ErrorCode.SECURE_PASSWORD_FAIL]: '二次验密失败',
  [ErrorCode.NO_PERMISSION]: '无权限访问',
  [ErrorCode.PARAM_ERROR]: '参数错误',
}

export function describeError(code) {
  return ERROR_MESSAGE[code] ?? `操作失败（错误码 ${code}）`
}
