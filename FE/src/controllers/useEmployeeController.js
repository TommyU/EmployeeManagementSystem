import { App } from 'antd'
import { useState, useCallback } from 'react'
import { employeeApi } from '../models/employee.js'
import { ApiError } from '../lib/http.js'
import { describeError } from '../lib/errorCodes.js'

// 员工花名册 controller
export function useEmployeeController() {
  const { message } = App.useApp()
  const [loading, setLoading] = useState(false)
  const [list, setList] = useState([])
  const [total, setTotal] = useState(0)

  const fetchList = useCallback(async (params) => {
    setLoading(true)
    try {
      const data = await employeeApi.list(params)
      setList(data?.list ?? [])
      setTotal(data?.total ?? 0)
      return data
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询失败')
    } finally {
      setLoading(false)
    }
  }, [message])

  const create = useCallback(async (payload) => {
    try {
      await employeeApi.create(payload)
      message.success('员工创建成功')
      return true
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '创建失败')
      return false
    }
  }, [message])

  const get = useCallback(async (employee_id) => {
    try {
      return await employeeApi.get(employee_id)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询失败')
      return null
    }
  }, [message])

  const myProfile = useCallback(async () => {
    try {
      return await employeeApi.myProfile()
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询个人信息失败')
      return null
    }
  }, [message])

  const getSensitiveInfo = useCallback(async (employee_id, secure_password) => {
    try {
      const data = await employeeApi.getSensitiveInfo({ employee_id, secure_password })
      return data
    } catch (e) {
      message.error(describeError(e.code))
      throw e
    }
  }, [message])

  const contractWarningList = useCallback(async () => {
    try {
      return (await employeeApi.contractWarningList()) ?? []
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询预警失败')
      return []
    }
  }, [message])

  return { loading, list, total, fetchList, create, get, myProfile, getSensitiveInfo, contractWarningList }
}
