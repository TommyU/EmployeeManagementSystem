import { useEffect, useState } from 'react'
import { Card, Descriptions, Table, Skeleton, Typography, Empty, Tag, Button, Modal, Form, Input } from 'antd'
import { KeyOutlined } from '@ant-design/icons'
import { useAuth } from '../../context/AuthContext.jsx'
import { useEmployeeController } from '../../controllers/useEmployeeController.js'
import { useAssetController } from '../../controllers/useAssetController.js'
import { useLeaveController } from '../../controllers/useLeaveController.js'
import { useAuthController } from '../../controllers/useAuthController.js'
import { StatusBadge } from '../components/StatusBadge.jsx'
import { formatDate, formatDateTime } from '../../lib/time.js'

const { Title } = Typography

const PASSWORD_RULES = [
  { required: true, message: '请输入密码' },
  { min: 6, message: '密码长度至少 6 位' },
  {
    validator: (_, v) =>
      !v || (/[a-zA-Z]/.test(v) && /\d/.test(v))
        ? Promise.resolve()
        : Promise.reject(new Error('密码需同时包含字母与数字')),
  },
]

export default function MyProfilePage() {
  const { isAdmin } = useAuth()
  const { myProfile } = useEmployeeController()
  const { myList } = useAssetController()
  const { myRecords, balanceGet } = useLeaveController()
  const { changePassword } = useAuthController()

  const [profile, setProfile] = useState(null)
  const [assets, setAssets] = useState([])
  const [balances, setBalances] = useState([])
  const [records, setRecords] = useState([])
  const [loading, setLoading] = useState(true)
  const [pwOpen, setPwOpen] = useState(false)
  const [pwSubmitting, setPwSubmitting] = useState(false)
  const [pwForm] = Form.useForm()

  useEffect(() => {
    let alive = true
    ;(async () => {
      setLoading(true)
      const [p, a, b, r] = await Promise.all([
        myProfile(),
        myList(),
        balanceGet(),
        myRecords(),
      ])
      if (!alive) return
      setProfile(p)
      setAssets(a)
      setBalances(b)
      setRecords(r)
      setLoading(false)
    })()
    return () => { alive = false }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  if (loading) return <div className="ems-page"><Skeleton active /></div>

  const LABEL = { annual: '年假', sick: '病假', compensatory: '调休' }

  const handleChangePassword = async () => {
    const v = await pwForm.validateFields()
    if (v.new_password !== v.confirm_password) {
      pwForm.setFields([{ name: 'confirm_password', errors: ['两次输入的新密码不一致'] }])
      return
    }
    setPwSubmitting(true)
    const ok = await changePassword({ old_password: v.old_password, new_password: v.new_password })
    setPwSubmitting(false)
    if (ok) {
      setPwOpen(false)
      pwForm.resetFields()
    }
  }

  return (
    <div className="ems-page">
      <Title level={4}>我的详情</Title>

      {/* 个人信息 —— 依赖 NEW_API §1.2 /employee/my-profile，后端未实现时为占位 */}
      <Card
        title="个人信息"
        extra={<Button icon={<KeyOutlined />} onClick={() => setPwOpen(true)}>修改密码</Button>}
        style={{ marginBottom: 16 }}
      >
        {profile ? (
          <Descriptions column={2}>
            <Descriptions.Item label="姓名">{profile.real_name}</Descriptions.Item>
            <Descriptions.Item label="部门">{profile.department || '-'}</Descriptions.Item>
            <Descriptions.Item label="岗位">{profile.position || '-'}</Descriptions.Item>
            <Descriptions.Item label="手机">{profile.mobile}</Descriptions.Item>
            <Descriptions.Item label="身份证(脱敏)">{profile.id_card_masked || '-'}</Descriptions.Item>
            <Descriptions.Item label="状态"><StatusBadge status={profile.status} /></Descriptions.Item>
            <Descriptions.Item label="入职日期">{formatDate(profile.onboarding_timestamp)}</Descriptions.Item>
            <Descriptions.Item label="转正日期">{formatDate(profile.probation_end_timestamp)}</Descriptions.Item>
            <Descriptions.Item label="合同到期">{formatDate(profile.contract_end_timestamp)}</Descriptions.Item>
          </Descriptions>
        ) : (
          <Empty description="个人信息接口（/employee/my-profile）待后端实现" />
        )}
      </Card>

      {/* 我的资产 —— 依赖 NEW_API §4.2 /asset/my-list */}
      <Card title="我的资产" style={{ marginBottom: 16 }}>
        {assets.length === 0 ? (
          <Empty description={isAdmin ? '管理员无个人资产视图' : '我的资产接口（/asset/my-list）待后端实现，或您名下暂无资产'} />
        ) : (
          <Table
            rowKey="asset_no"
            pagination={false}
            dataSource={assets}
            columns={[
              { title: '设备编号', dataIndex: 'asset_no' },
              { title: '型号', dataIndex: 'model' },
              { title: '领用时间', dataIndex: 'assigned_at', render: (t) => formatDate(t) },
              { title: '状态', dataIndex: 'status', render: (s) => <StatusBadge status={s} /> },
            ]}
          />
        )}
      </Card>

      {/* 假期余额 */}
      <Card title="假期余额" style={{ marginBottom: 16 }}>
        {balances.length === 0 ? <Empty description="暂无余额记录" /> : (
          <Descriptions column={3}>
            {balances.map((b) => (
              <Descriptions.Item key={b.leave_type} label={LABEL[b.leave_type] || b.leave_type}>
                {b.balance_days} 天
              </Descriptions.Item>
            ))}
          </Descriptions>
        )}
      </Card>

      {/* 我的请假记录 */}
      <Card title="请假记录">
        <Table
          rowKey="leave_record_id"
          pagination={{ pageSize: 10 }}
          dataSource={records}
          locale={{ emptyText: '暂无请假记录' }}
          columns={[
            { title: '类型', dataIndex: 'leave_type', render: (t) => <Tag color="geekblue">{LABEL[t] || t}</Tag> },
            { title: '开始', dataIndex: 'start_timestamp', render: formatDateTime },
            { title: '结束', dataIndex: 'end_timestamp', render: formatDateTime },
            { title: '天数', dataIndex: 'duration_days' },
            { title: '事由', dataIndex: 'reason', ellipsis: true },
            { title: '状态', dataIndex: 'status', render: (s) => <StatusBadge status={s} /> },
          ]}
        />
      </Card>

      <Modal
        title="修改密码"
        open={pwOpen}
        onOk={handleChangePassword}
        confirmLoading={pwSubmitting}
        onCancel={() => { setPwOpen(false); pwForm.resetFields() }}
        okText="修改"
        destroyOnClose
      >
        <Form form={pwForm} layout="vertical">
          <Form.Item name="old_password" label="原密码" rules={[{ required: true, message: '请输入原密码' }]}>
            <Input.Password placeholder="请输入原密码" />
          </Form.Item>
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
