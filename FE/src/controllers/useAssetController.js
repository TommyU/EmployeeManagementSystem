import { App } from 'antd'
import { useState, useCallback } from 'react'
import { assetApi } from '../models/asset.js'
import { ApiError } from '../lib/http.js'

// 资产 controller
export function useAssetController() {
  const { message } = App.useApp()
  const [loading, setLoading] = useState(false)
  const [list, setList] = useState([])
  const [total, setTotal] = useState(0)

  const wrap = async (fn, okMsg) => {
    setLoading(true)
    try {
      const data = await fn()
      if (okMsg) message.success(okMsg)
      return data
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '操作失败')
      return null
    } finally {
      setLoading(false)
    }
  }

  const create = useCallback((payload) => wrap(() => assetApi.create(payload), '资产已录入'), [wrap])
  const assign = useCallback((payload) => wrap(() => assetApi.assign(payload), '领用人已更新'), [wrap])
  const returnConfirm = useCallback((asset_no) => wrap(() => assetApi.returnConfirm({ asset_no }), '设备已回收'), [wrap])

  const fetchList = useCallback(async (params) => {
    setLoading(true)
    try {
      const data = await assetApi.list(params)
      setList(data?.list ?? [])
      setTotal(data?.total ?? 0)
      return data
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询失败')
      setList([])
      setTotal(0)
    } finally {
      setLoading(false)
    }
  }, [message])

  const myList = useCallback(async () => {
    setLoading(true)
    try {
      return (await assetApi.myList()) ?? []
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : '查询我的资产失败')
      return []
    } finally {
      setLoading(false)
    }
  }, [message])

  return { loading, list, total, fetchList, myList, create, assign, returnConfirm }
}
