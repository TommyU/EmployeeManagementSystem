import { createContext, useContext, useState, useCallback, useMemo } from 'react'

// 鉴权上下文。
// 文档未提供"查询当前会话"接口，登录成功后 role/real_name 暂存 sessionStorage，
// 刷新后保持登录态；遇 401（会话失效）统一清退跳登录。

const STORAGE_KEY = 'ems_auth'

const AuthContext = createContext(null)

function readStored() {
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : null
  } catch {
    return null
  }
}

export function AuthProvider({ children }) {
  const [user, setUser] = useState(readStored)

  const login = useCallback((data) => {
    const next = { role: data.role, real_name: data.real_name }
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify(next))
    setUser(next)
    return next
  }, [])

  const logout = useCallback(() => {
    sessionStorage.removeItem(STORAGE_KEY)
    setUser(null)
  }, [])

  // 供 http 401 拦截后调用
  const expire = useCallback(() => {
    sessionStorage.removeItem(STORAGE_KEY)
    setUser(null)
  }, [])

  const value = useMemo(
    () => ({
      user,
      role: user?.role,
      isAdmin: user?.role === 'admin',
      login,
      logout,
      expire,
    }),
    [user, login, logout, expire],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
