import { useEffect, useState, useCallback } from 'react'
import { Card, Tabs, Table, Button, Modal, Form, Input, Select, DatePicker, Tag, Space, Statistic, Row, Col, Typography, InputNumber } from 'antd'
import { PlusOutlined } from '@ant-design/icons'
import { useSearchParams } from 'react-router-dom'
import { useAuth } from '../../context/AuthContext.jsx'
import { useLeaveController } from '../../controllers/useLeaveController.js'
import { useEmployeeController } from '../../controllers/useEmployeeController.js'
import { StatusBadge, LeaveTypeTag } from '../components/StatusBadge.jsx'
import { formatDateTime, dateTimeToTs } from '../../lib/time.js'

const { Title } = Typography
const { RangePicker } = DatePicker

const LEAVE_TYPES = [
  { value: 'annual', label: '年假' },
  { value: 'sick', label: '病假' },
  { value: 'compensatory', label: '调休' },
]

// 计算请假天数（按 0.5 步长，按整天向上取到 0.5）
function calcDurationDays(start, end) {
  if (!start || !end) return 0
  const ms = end.valueOf() - start.valueOf()
  const days = ms / (24 * 3600 * 1000)
  return Math.max(0, Math.round(days * 2) / 2)
}

export default function LeavePage() {
  const { isAdmin } = useAuth()
  const { balanceGet, apply, review, balanceAdjust, myRecords, pendingList, loading } = useLeaveController()
  const { list: empList, fetchList: fetchEmps } = useEmployeeController()
  const [searchParams, setSearchParams] = useSearchParams()
  const [balances, setBalances] = useState([])
  const [records, setRecords] = useState([])
  const [pendings, setPendings] = useState([])
  const [applyOpen, setApplyOpen] = useState(false)
  const [adjustOpen, setAdjustOpen] = useState(false)
  const [form] = Form.useForm()
  const [adjForm] = Form.useForm()

  const activeTab = searchParams.get('tab') || (isAdmin ? 'approve' : 'balance')

  const reloadBalances = useCallback(async (empId) => setBalances(await balanceGet(empId)), [balanceGet])

  useEffect(() => {
    if (isAdmin) {
      fetchEmps({ status: 'active', page: 1, page_size: 200 })
    } else {
      reloadBalances()
      myRecords().then(setRecords)
    }
    if (isAdmin) pendingList().then(setPendings)
  }, [isAdmin]) // eslint-disable-line react-hooks/exhaustive-deps

  const handleApply = async () => {
    const v = await form.validateFields()
    const [start, end] = v.range
    const ok = await apply({
      leave_type: v.leave_type,
      start_timestamp: dateTimeToTs(start),
      end_timestamp: dateTimeToTs(end),
      duration_days: calcDurationDays(start, end),
      reason: v.reason,
    })
    if (ok) {
      setApplyOpen(false)
      form.resetFields()
      myRecords().then(setRecords)
      reloadBalances()
    }
  }

  const handleReview = async (id, status) => {
    const ok = await review(id, status)
    if (ok) pendingList().then(setPendings)
  }

  const handleAdjust = async () => {
    const v = await adjForm.validateFields()
    const ok = await balanceAdjust(v)
    if (ok) {
      setAdjustOpen(false)
      adjForm.resetFields()
    }
  }

  // 员工视图
  if (!isAdmin) {
    return (
      <div className="ems-page">
        <Title level={4}>假期与考勤</Title>
        <Card title="我的假期余额" style={{ marginBottom: 16 }}>
          <Row gutter={16}>
            {balances.length === 0 ? <Col>暂无余额记录</Col> : balances.map((b) => (
              <Col span={6} key={b.leave_type}>
                <Statistic title={LEAVE_TYPES.find((t) => t.value === b.leave_type)?.label || b.leave_type} value={b.balance_days} suffix="天" />
              </Col>
            ))}
          </Row>
        </Card>
        <div className="ems-toolbar">
          <Button type="primary" icon={<PlusOutlined />} onClick={() => setApplyOpen(true)}>申请请假</Button>
        </div>
        <Card title="我的请假申请">
          <Table
            rowKey="leave_record_id"
            loading={loading}
            dataSource={records}
            pagination={false}
            columns={[
              { title: '类型', dataIndex: 'leave_type', render: (t) => <LeaveTypeTag type={t} /> },
              { title: '开始', dataIndex: 'start_timestamp', render: formatDateTime },
              { title: '结束', dataIndex: 'end_timestamp', render: formatDateTime },
              { title: '天数', dataIndex: 'duration_days' },
              { title: '事由', dataIndex: 'reason', ellipsis: true },
              { title: '状态', dataIndex: 'status', render: (s) => <StatusBadge status={s} /> },
            ]}
          />
        </Card>

        <Modal title="申请请假" open={applyOpen} onOk={handleApply} onCancel={() => { setApplyOpen(false); form.resetFields() }} okText="提交" destroyOnClose>
          <Form form={form} layout="vertical">
            <Form.Item name="leave_type" label="假期类型" rules={[{ required: true }]}>
              <Select options={LEAVE_TYPES} />
            </Form.Item>
            <Form.Item name="range" label="起止时间" rules={[{ required: true }]}>
              <RangePicker showTime format="YYYY-MM-DD HH:mm" />
            </Form.Item>
            <Form.Item name="reason" label="事由" rules={[{ required: true }]}>
              <Input.TextArea rows={3} />
            </Form.Item>
          </Form>
        </Modal>
      </div>
    )
  }

  // 管理员视图
  return (
    <div className="ems-page">
      <Title level={4}>假期与考勤</Title>
      <Tabs
        activeKey={activeTab}
        onChange={(k) => setSearchParams({ tab: k })}
        items={[
          {
            key: 'approve',
            label: '待审批',
            children: (
              <Table
                rowKey="leave_record_id"
                loading={loading}
                dataSource={pendings}
                pagination={false}
                columns={[
                  { title: '申请人', dataIndex: 'real_name' },
                  { title: '部门', dataIndex: 'department' },
                  { title: '类型', dataIndex: 'leave_type', render: (t) => <LeaveTypeTag type={t} /> },
                  { title: '开始', dataIndex: 'start_timestamp', render: formatDateTime },
                  { title: '结束', dataIndex: 'end_timestamp', render: formatDateTime },
                  { title: '天数', dataIndex: 'duration_days' },
                  { title: '事由', dataIndex: 'reason', ellipsis: true },
                  {
                    title: '操作', render: (_, r) => (
                      <Space>
                        <Button size="small" type="primary" onClick={() => handleReview(r.leave_record_id, 'approved')}>批准</Button>
                        <Button size="small" danger onClick={() => handleReview(r.leave_record_id, 'rejected')}>拒绝</Button>
                      </Space>
                    ),
                  },
                ]}
              />
            ),
          },
          {
            key: 'balance',
            label: '额度调整',
            children: (
              <Card>
                <div className="ems-toolbar">
                  <Button type="primary" icon={<PlusOutlined />} onClick={() => setAdjustOpen(true)}>调整员工假期余额</Button>
                </div>
                <p className="ems-muted">设置后的绝对值（非增量），支持 0.5 天步长。</p>
              </Card>
            ),
          },
        ]}
      />

      <Modal title="调整假期余额" open={adjustOpen} onOk={handleAdjust} onCancel={() => { setAdjustOpen(false); adjForm.resetFields() }} okText="保存" destroyOnClose>
        <Form form={adjForm} layout="vertical">
          <Form.Item name="employee_id" label="员工" rules={[{ required: true }]}>
            <Select showSearch optionFilterProp="label" options={empList.map((e) => ({ value: e.employee_id, label: `${e.real_name}·${e.department || ''}` }))} />
          </Form.Item>
          <Form.Item name="leave_type" label="假期类型" rules={[{ required: true }]}>
            <Select options={LEAVE_TYPES} />
          </Form.Item>
          <Form.Item name="balance_days" label="设置后余额（天）" rules={[{ required: true }]}>
            <InputNumber min={0} step={0.5} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
