import { App } from 'antd'
import { useState, useCallback } from 'react'
import { leaveApi } from '../models/leave.js'
import { ApiError } from '../lib/http.js'
import { describeError } from '../lib/errorCodes.js'

// 考勤与假期 controller
export function useLeaveController() {
  const { message } = App.useApp()
  const [loading, setLoading] = useState(false)

  const balanceGet = useCallback(async (employee_id) => {
    setLoading(true)
    try {
      const data = await leaveApi.balanceGet(employee_id)
      return data?.balances ?? []
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询余额失败')
      return []
    } finally {
      setLoading(false)
    }
  }, [message])

  const apply = useCallback(async (payload) => {
    try {
      await leaveApi.apply(payload)
      message.success('请假申请已提交')
      return true
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '提交失败')
      return false
    }
  }, [message])

  const review = useCallback(async (leave_record_id, status) => {
    try {
      await leaveApi.review({ leave_record_id, status })
      message.success(status === 'approved' ? '已批准' : '已拒绝')
      return true
    } catch (e) {
      message.error(describeError(e.code))
      return false
    }
  }, [message])

  const balanceAdjust = useCallback(async (payload) => {
    try {
      await leaveApi.balanceAdjust(payload)
      message.success('余额已更新')
      return true
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '调整失败')
      return false
    }
  }, [message])

  const myRecords = useCallback(async (status) => {
    setLoading(true)
    try {
      return (await leaveApi.myRecords(status)) ?? []
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询记录失败')
      return []
    } finally {
      setLoading(false)
    }
  }, [message])

  const pendingList = useCallback(async () => {
    setLoading(true)
    try {
      return (await leaveApi.pendingList()) ?? []
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询待审批失败')
      return []
    } finally {
      setLoading(false)
    }
  }, [message])

  return { loading, balanceGet, apply, review, balanceAdjust, myRecords, pendingList }
}
