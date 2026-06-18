import { App } from 'antd'
import { useState, useCallback } from 'react'
import { payrollApi } from '../models/payroll.js'
import { ApiError } from '../lib/http.js'
import { describeError } from '../lib/errorCodes.js'

// 薪酬 controller
export function usePayrollController() {
  const { message } = App.useApp()
  const [loading, setLoading] = useState(false)

  const calculateSheet = useCallback(async (payload) => {
    setLoading(true)
    try {
      const data = await payrollApi.calculateSheet(payload)
      message.success(`算薪完成：成功 ${data?.processed_count ?? 0} 人`)
      return data
    } catch (e) {
      message.error(describeError(e.code))
      return null
    } finally {
      setLoading(false)
    }
  }, [message])

  const myPayslip = useCallback(async (payload) => {
    try {
      return await payrollApi.myPayslip(payload)
    } catch (e) {
      message.error(describeError(e.code))
      return null
    }
  }, [message])

  const profileUpsert = useCallback(async (payload) => {
    try {
      await payrollApi.profileUpsert(payload)
      message.success('薪酬档案已保存')
      return true
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '保存失败')
      return false
    }
  }, [message])

  const profileGet = useCallback(async (employee_id) => {
    try {
      return await payrollApi.profileGet(employee_id)
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询档案失败')
      return null
    }
  }, [message])

  const sheetList = useCallback(async (params) => {
    setLoading(true)
    try {
      const data = await payrollApi.sheetList(params)
      return data
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询失败')
      return { total: 0, list: [] }
    } finally {
      setLoading(false)
    }
  }, [message])

  const sheetDetail = useCallback(async (employee_id, year_month) => {
    try {
      return await payrollApi.sheetDetail({ employee_id, year_month })
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询明细失败')
      return null
    }
  }, [message])

  return { loading, calculateSheet, myPayslip, profileUpsert, profileGet, sheetList, sheetDetail }
}
