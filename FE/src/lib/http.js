import { describeError, ErrorCode } from './errorCodes'

// 统一 HTTP client。
// 约定（来自文档 §API约定）：
//  - Cookie 鉴权（ems_session, HttpOnly），故 credentials:'include'
//  - 查询 GET，其余 POST；参数走 query string / body
//  - 返回结构 { code, message, data }，HTTP 200/400/500 均如此
//  - code === 0 业务正常；非 0 业务错误

const BASE = '/api/v1'

// 统一抛出带业务语义的 ApiError，供 controller 捕获
export class ApiError extends Error {
  constructor(code, message, httpStatus) {
    super(message || describeError(code))
    this.code = code
    this.httpStatus = httpStatus
  }
}

async function request(method, path, { query, body } = {}) {
  const url = new URL(BASE + path, window.location.origin)
  if (query) {
    Object.entries(query).forEach(([k, v]) => {
      if (v !== undefined && v !== null && v !== '') url.searchParams.set(k, v)
    })
  }

  const opts = {
    method,
    credentials: 'include',
    headers: {},
  }
  if (body !== undefined && method !== 'GET') {
    opts.headers['Content-Type'] = 'application/json'
    opts.body = JSON.stringify(body)
  }

  let resp
  try {
    resp = await fetch(url, opts)
  } catch (e) {
    throw new ApiError(-1, '网络异常，请检查连接', 0)
  }

  // 401/会话失效：交由 AuthContext 全局处理（这里抛出，由拦截回调跳登录）
  if (resp.status === 401) {
    throw new ApiError(ErrorCode.NO_PERMISSION, '会话已失效，请重新登录', 401)
  }

  let payload
  try {
    payload = await resp.json()
  } catch (e) {
    throw new ApiError(-1, '响应解析失败', resp.status)
  }

  if (payload.code !== 0) {
    throw new ApiError(payload.code, payload.message, resp.status)
  }
  return payload.data
}

export const http = {
  get: (path, query) => request('GET', path, { query }),
  post: (path, body) => request('POST', path, { body }),
}
