import { useEffect, useState } from 'react'
import { Table, Button, Modal, Form, Input, Select, DatePicker, Card, Tabs, Tag, Space, Typography } from 'antd'
import { PlusOutlined, EyeOutlined, KeyOutlined } from '@ant-design/icons'
import { useSearchParams } from 'react-router-dom'
import dayjs from 'dayjs'
import { useEmployeeController } from '../../controllers/useEmployeeController.js'
import { useAuthController } from '../../controllers/useAuthController.js'
import { StatusBadge } from '../components/StatusBadge.jsx'
import SecureConfirm from '../components/SecureConfirm.jsx'
import { formatDate, dateToTs } from '../../lib/time.js'

const { Title } = Typography

const STATUS_OPTS = [
  { value: 'active', label: '在职' },
  { value: 'pending', label: '待入职' },
  { value: 'terminated', label: '离职' },
]

const PASSWORD_RULES = [
  { required: true, message: '请输入新密码' },
  { min: 6, message: '密码长度至少 6 位' },
  {
    validator: (_, v) =>
      !v || (/[a-zA-Z]/.test(v) && /\d/.test(v))
        ? Promise.resolve()
        : Promise.reject(new Error('密码需同时包含字母与数字')),
  },
]

export default function EmployeesPage() {
  const { loading, list, total, fetchList, create, getSensitiveInfo, contractWarningList } = useEmployeeController()
  const { resetPassword } = useAuthController()
  const [searchParams, setSearchParams] = useSearchParams()
  const [status, setStatus] = useState('active')
  const [page, setPage] = useState(1)
  const [createOpen, setCreateOpen] = useState(false)
  const [sensitive, setSensitive] = useState(null) // { open, employee_id, name }
  const [sensitiveData, setSensitiveData] = useState(null)
  const [warnings, setWarnings] = useState([])
  const [reset, setReset] = useState(null) // { open, employee_id, name }
  const [resetSubmitting, setResetSubmitting] = useState(false)
  const [form] = Form.useForm()
  const [resetForm] = Form.useForm()
  const [advanced, setAdvanced] = useState(false)

  const activeTab = searchParams.get('tab') || 'list'

  const load = () => fetchList({ status, page, page_size: 20 })
  useEffect(() => { load() }, [status, page]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (activeTab === 'warning') contractWarningList().then(setWarnings)
  }, [activeTab]) // eslint-disable-line react-hooks/exhaustive-deps

  const columns = [
    { title: '姓名', dataIndex: 'real_name' },
    { title: '部门', dataIndex: 'department' },
    { title: '岗位', dataIndex: 'position' },
    { title: '手机', dataIndex: 'mobile' },
    {
      title: '状态', dataIndex: 'status',
      render: (s) => <StatusBadge status={s} />,
    },
    { title: '入职日期', dataIndex: 'onboarding_timestamp', render: (t) => formatDate(t) },
    { title: '身份证(脱敏)', dataIndex: 'id_card_masked' },
    {
      title: '操作', render: (_, row) => (
        <Space>
          <Button size="small" icon={<EyeOutlined />} onClick={() => setSensitive({ open: true, employee_id: row.employee_id, name: row.real_name })}>
            高敏信息
          </Button>
          <Button size="small" icon={<KeyOutlined />} onClick={() => setReset({ open: true, employee_id: row.employee_id, name: row.real_name })}>
            重置密码
          </Button>
        </Space>
      ),
    },
  ]

  const handleCreate = async () => {
    const v = await form.validateFields()
    const payload = {
      username: v.username,
      password: v.password,
      real_name: v.real_name,
      mobile: v.mobile,
      id_card: v.id_card,
      bank_card: v.bank_card,
      role: v.role,
      department: v.department,
      position: v.position,
      onboarding_timestamp: dateToTs(v.onboarding),
      probation_end_timestamp: v.probation_end ? dateToTs(v.probation_end) : undefined,
      contract_end_timestamp: dateToTs(v.contract_end),
    }
    const ok = await create(payload)
    if (ok) {
      setCreateOpen(false)
      form.resetFields()
      load()
    }
  }

  const handleSensitiveConfirm = async (secure_password) => {
    const data = await getSensitiveInfo(sensitive.employee_id, secure_password)
    if (data) setSensitiveData(data)
  }

  const handleResetPassword = async () => {
    const v = await resetForm.validateFields()
    if (v.new_password !== v.confirm_password) {
      resetForm.setFields([{ name: 'confirm_password', errors: ['两次输入的新密码不一致'] }])
      return
    }
    setResetSubmitting(true)
    const ok = await resetPassword({ employee_id: reset.employee_id, new_password: v.new_password })
    setResetSubmitting(false)
    if (ok) {
      setReset(null)
      resetForm.resetFields()
    }
  }

  const tabItems = [
    {
      key: 'list',
      label: '员工列表',
      children: (
        <>
          <div className="ems-toolbar">
            <Select value={status} onChange={(v) => { setStatus(v); setPage(1) }} options={STATUS_OPTS} style={{ width: 140 }} />
            <Button type="primary" icon={<PlusOutlined />} onClick={() => setCreateOpen(true)}>创建员工</Button>
          </div>
          <Table
            rowKey="employee_id"
            loading={loading}
            dataSource={list}
            columns={columns}
            pagination={{ current: page, total, pageSize: 20, onChange: setPage }}
          />
        </>
      ),
    },
    {
      key: 'warning',
      label: <span>合同到期预警 {warnings.length > 0 && <Tag color="red">{warnings.length}</Tag>}</span>,
      children: (
        <Table
          rowKey="employee_id"
          dataSource={warnings}
          pagination={false}
          columns={[
            { title: '姓名', dataIndex: 'real_name' },
            { title: '合同到期日', dataIndex: 'contract_end_timestamp', render: (t) => <Tag color="red">{formatDate(t)}</Tag> },
          ]}
        />
      ),
    },
  ]

  return (
    <div className="ems-page">
      <Title level={4}>员工花名册</Title>
      <Tabs
        activeKey={activeTab}
        onChange={(k) => setSearchParams({ tab: k })}
        items={tabItems}
      />

      <Modal
        title="创建员工"
        open={createOpen}
        onOk={handleCreate}
        onCancel={() => { setCreateOpen(false); form.resetFields() }}
        okText="创建"
        width={560}
        destroyOnClose
      >
        <Form form={form} layout="vertical" initialValues={{ role: 'employee' }}>
          <Form.Item name="username" label="登录账号" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="password" label="初始密码" rules={[{ required: true }]}><Input.Password /></Form.Item>
          <Form.Item name="real_name" label="真实姓名" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="mobile" label="手机号" rules={[{ required: true }]}><Input /></Form.Item>
          <Space style={{ display: 'flex' }}>
            <Form.Item name="department" label="部门"><Input /></Form.Item>
            <Form.Item name="position" label="岗位"><Input /></Form.Item>
          </Space>
          <Form.Item name="onboarding" label="入职日期" rules={[{ required: true }]}>
            <DatePicker style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="contract_end" label="合同到期日" rules={[{ required: true }]}>
            <DatePicker style={{ width: '100%' }} />
          </Form.Item>
          <Button type="link" onClick={() => setAdvanced((a) => !a)} style={{ padding: 0 }}>
            {advanced ? '收起高级项' : '展开高级项（身份证/银行卡/角色/转正日期）'}
          </Button>
          {advanced && (
            <>
              <Form.Item name="id_card" label="身份证号"><Input /></Form.Item>
              <Form.Item name="bank_card" label="银行卡号"><Input /></Form.Item>
              <Form.Item name="role" label="角色"><Select options={[{ value: 'employee', label: '普通员工' }, { value: 'admin', label: '管理员' }]} /></Form.Item>
              <Form.Item name="probation_end" label="转正日期"><DatePicker style={{ width: '100%' }} /></Form.Item>
            </>
          )}
        </Form>
      </Modal>

      <SecureConfirm
        open={!!sensitive?.open}
        title={`查看 ${sensitive?.name ?? ''} 的高敏信息`}
        onClose={() => setSensitive(null)}
        onConfirm={handleSensitiveConfirm}
      >
        <p className="ems-muted">此操作将触发后端解密并写入审计日志。</p>
      </SecureConfirm>

      <Modal
        title="高敏信息（明文）"
        open={!!sensitiveData}
        onCancel={() => setSensitiveData(null)}
        footer={null}
      >
        {sensitiveData && (
          <div>
            <p>身份证号：<b>{sensitiveData.id_card_clear}</b></p>
            <p>银行卡号：<b>{sensitiveData.bank_card_clear}</b></p>
          </div>
        )}
      </Modal>

      <Modal
        title={`重置 ${reset?.name ?? ''} 的密码`}
        open={!!reset?.open}
        onOk={handleResetPassword}
        confirmLoading={resetSubmitting}
        onCancel={() => { setReset(null); resetForm.resetFields() }}
        okText="重置"
        destroyOnClose
      >
        <p className="ems-muted">员工忘记密码时，管理员可直接设置新密码，无需原密码。</p>
        <Form form={resetForm} layout="vertical">
          <Form.Item name="new_password" label="新密码" rules={PASSWORD_RULES} extra="至少 6 位，需同时包含字母与数字">
            <Input.Password placeholder="请输入新密码" />
          </Form.Item>
          <Form.Item name="confirm_password" label="确认新密码" rules={[{ required: true, message: '请再次输入新密码' }]}>
            <Input.Password placeholder="请再次输入新密码" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  )
}
