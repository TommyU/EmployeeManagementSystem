import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, Select, DatePicker, Space, Typography } from 'antd'
import { PlusOutlined, SwapOutlined, RollbackOutlined } from '@ant-design/icons'
import { useSearchParams } from 'react-router-dom'
import { useAssetController } from '../../controllers/useAssetController.js'
import { useEmployeeController } from '../../controllers/useEmployeeController.js'
import { StatusBadge } from '../components/StatusBadge.jsx'
import { formatDate, dateToTs } from '../../lib/time.js'

const { Title } = Typography

const STATUS_OPTS = [
  { value: 'idle', label: '闲置' },
  { value: 'in_use', label: '使用中' },
  { value: 'repair', label: '维修中' },
  { value: 'pending_return', label: '待回收' },
]

export default function AssetsPage() {
  const { loading, list, total, fetchList, create, assign, returnConfirm } = useAssetController()
  const { list: empList, fetchList: fetchEmps } = useEmployeeController()
  const [searchParams] = useSearchParams()
  const [filter, setFilter] = useState({ status: searchParams.get('status') || undefined, page: 1 })
  const [createOpen, setCreateOpen] = useState(false)
  const [assignOpen, setAssignOpen] = useState(null) // {asset_no, model}
  const [createForm] = Form.useForm()
  const [assignForm] = Form.useForm()

  useEffect(() => {
    fetchEmps({ status: 'active', page: 1, page_size: 200 })
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    fetchList({ ...filter, page_size: 20 })
  }, [filter]) // eslint-disable-line react-hooks/exhaustive-deps

  const handleCreate = async () => {
    const v = await createForm.validateFields()
    const ok = await create(v)
    if (ok) { setCreateOpen(false); createForm.resetFields(); fetchList({ ...filter, page_size: 20 }) }
  }

  const handleAssign = async () => {
    const v = await assignForm.validateFields()
    const ok = await assign({
      asset_no: assignOpen.asset_no,
      employee_id: v.employee_id,
      assigned_at_timestamp: v.assigned_at ? dateToTs(v.assigned_at) : undefined,
    })
    if (ok) { setAssignOpen(null); assignForm.resetFields(); fetchList({ ...filter, page_size: 20 }) }
  }

  const handleReturn = async (asset_no) => {
    const ok = await returnConfirm(asset_no)
    if (ok) fetchList({ ...filter, page_size: 20 })
  }

  const columns = [
    { title: '设备编号', dataIndex: 'asset_no' },
    { title: '型号', dataIndex: 'model' },
    { title: '领用人', dataIndex: 'real_name', render: (t) => t || '-' },
    { title: '领用时间', dataIndex: 'assigned_at', render: (t) => formatDate(t) },
    { title: '状态', dataIndex: 'status', render: (s) => <StatusBadge status={s} /> },
    {
      title: '操作', render: (_, r) => (
        <Space>
          <Button size="small" icon={<SwapOutlined />} onClick={() => { setAssignOpen({ asset_no: r.asset_no, model: r.model }); assignForm.resetFields() }}>指派/变更</Button>
          <Button size="small" icon={<RollbackOutlined />} disabled={r.status === 'idle'} onClick={() => handleReturn(r.asset_no)}>收回</Button>
        </Space>
      ),
    },
  ]

  return (
    <div className="ems-page">
      <Title level={4}>资产管理</Title>
      <div className="ems-toolbar">
        <Select
          allowClear
          placeholder="按状态筛选"
          style={{ width: 160 }}
          value={filter.status}
          options={STATUS_OPTS}
          onChange={(v) => setFilter({ ...filter, status: v, page: 1 })}
        />
        <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>录入资产</Button>
      </div>
      <Table
        rowKey="asset_no"
        loading={loading}
        dataSource={list}
        columns={columns}
        pagination={{ current: filter.page, total, pageSize: 20, onChange: (p) => setFilter({ ...filter, page: p }) }}
      />

      <Modal title="录入新资产" open={createOpen} onOk={handleCreate} onCancel={() => { setCreateOpen(false); createForm.resetFields() }} okText="录入" destroyOnClose>
        <Form form={createForm} layout="vertical">
          <Form.Item name="asset_no" label="设备编号" rules={[{ required: true }]}><Input placeholder="EMS-MAC-005" /></Form.Item>
          <Form.Item name="model" label="设备型号" rules={[{ required: true }]}><Input placeholder="MacBook Pro M3 Max 32G" /></Form.Item>
        </Form>
      </Modal>

      <Modal title={`指派领用人 · ${assignOpen?.model || ''}`} open={!!assignOpen} onOk={handleAssign} onCancel={() => { setAssignOpen(null); assignForm.resetFields() }} okText="确认" destroyOnClose>
        <Form form={assignForm} layout="vertical">
          <Form.Item name="employee_id" label="领用人" rules={[{ required: true }]}>
            <Select showSearch optionFilterProp="label" options={empList.map((e) => ({ value: e.employee_id, label: `${e.real_name}·${e.department || ''}` }))} />
          </Form.Item>
          <Form.Item name="assigned_at" label="领用日期"><DatePicker style={{ width: '100%' }} /></Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
