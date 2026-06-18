import { useEffect, useState } from 'react'
import { Card, Col, Row, Statistic, List, Tag, Typography, Empty, Skeleton, Space } from 'antd'
import { useNavigate } from 'react-router-dom'
import { WarningOutlined, FileDoneOutlined, WalletOutlined, LaptopOutlined } from '@ant-design/icons'
import { useAuth } from '../../context/AuthContext.jsx'
import { useEmployeeController } from '../../controllers/useEmployeeController.js'
import { useLeaveController } from '../../controllers/useLeaveController.js'
import { useAssetController } from '../../controllers/useAssetController.js'
import { formatDate, currentYearMonth } from '../../lib/time.js'

const { Title } = Typography

// 管理员首页：四张待办卡
function AdminDashboard() {
  const navigate = useNavigate()
  const { contractWarningList } = useEmployeeController()
  const { pendingList } = useLeaveController()
  const { fetchList } = useAssetController()

  const [warnings, setWarnings] = useState([])
  const [pendings, setPendings] = useState([])
  const [idleAssets, setIdleAssets] = useState(0)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let alive = true
    ;(async () => {
      setLoading(true)
      const [w, p, a] = await Promise.all([
        contractWarningList(),
        pendingList(),
        fetchList({ status: 'idle', page: 1, page_size: 1 }),
      ])
      if (!alive) return
      setWarnings(w)
      setPendings(p)
      setIdleAssets(a?.total ?? 0)
      setLoading(false)
    })()
    return () => { alive = false }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  if (loading) return <Skeleton active />

  return (
    <div className="ems-page">
      <Title level={4}>今日待办</Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable onClick={() => navigate('/employees?tab=warning')}>
            <Statistic
              title="合同到期预警（30天内）"
              value={warnings.length}
              prefix={<WarningOutlined style={{ color: '#cf1322' }} />}
            />
            <List
              size="small"
              dataSource={warnings.slice(0, 3)}
              locale={{ emptyText: '暂无到期预警' }}
              renderItem={(i) => (
                <List.Item>
                  <Space>{i.real_name}<Tag color="red">{formatDate(i.contract_end_timestamp)}</Tag></Space>
                </List.Item>
              )}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable onClick={() => navigate('/leave?tab=approve')}>
            <Statistic title="待审批请假" value={pendings.length} prefix={<FileDoneOutlined />} />
            <List
              size="small"
              dataSource={pendings.slice(0, 3)}
              locale={{ emptyText: '暂无待审批' }}
              renderItem={(i) => (
                <List.Item>
                  <Space>{i.real_name} · {i.duration_days}天</Space>
                </List.Item>
              )}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable onClick={() => navigate('/payroll')}>
            <Statistic title="本月算薪" value={currentYearMonth()} prefix={<WalletOutlined />} />
            <div className="ems-muted" style={{ marginTop: 8 }}>点击进入一键算薪</div>
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card hoverable onClick={() => navigate('/assets?status=idle')}>
            <Statistic title="闲置资产" value={idleAssets} prefix={<LaptopOutlined />} />
            <div className="ems-muted" style={{ marginTop: 8 }}>点击盘点闲置设备</div>
          </Card>
        </Col>
      </Row>
    </div>
  )
}

// 员工首页：余额 + 近期申请 + 工资条入口
function EmployeeDashboard() {
  const navigate = useNavigate()
  const { balanceGet, myRecords } = useLeaveController()
  const [balances, setBalances] = useState([])
  const [records, setRecords] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let alive = true
    ;(async () => {
      setLoading(true)
      const [b, r] = await Promise.all([balanceGet(), myRecords()])
      if (!alive) return
      setBalances(b)
      setRecords(r)
      setLoading(false)
    })()
    return () => { alive = false }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  if (loading) return <Skeleton active />

  const LABEL = { annual: '年假', sick: '病假', compensatory: '调休' }

  return (
    <div className="ems-page">
      <Title level={4}>我的概览</Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} lg={12}>
          <Card title="假期余额">
            {balances.length === 0 ? <Empty description="暂无余额记录" /> : (
              <Row gutter={16}>
                {balances.map((b) => (
                  <Col span={8} key={b.leave_type}>
                    <Statistic title={LABEL[b.leave_type] || b.leave_type} value={b.balance_days} suffix="天" />
                  </Col>
                ))}
              </Row>
            )}
          </Card>
        </Col>
        <Col xs={24} lg={12}>
          <Card title="近期请假申请" extra={<a onClick={() => navigate('/me')}>查看全部</a>}>
            <List
              size="small"
              dataSource={records.slice(0, 5)}
              locale={{ emptyText: '暂无申请' }}
              renderItem={(i) => (
                <List.Item>
                  <Space>
                    <Tag color="geekblue">{LABEL[i.leave_type] || i.leave_type}</Tag>
                    {i.duration_days}天 · {formatDate(i.start_timestamp)}
                  </Space>
                  <Tag color={i.status === 'approved' ? 'green' : i.status === 'rejected' ? 'red' : 'gold'}>
                    {i.status === 'approved' ? '已批准' : i.status === 'rejected' ? '已拒绝' : '审批中'}
                  </Tag>
                </List.Item>
              )}
            />
          </Card>
        </Col>
      </Row>
      <Card title="我的工资条" style={{ marginTop: 16 }} hoverable onClick={() => navigate('/payroll')}>
        <div className="ems-muted">点击查看本月工资条（需二次验密）</div>
      </Card>
    </div>
  )
}

export default function DashboardPage() {
  const { isAdmin } = useAuth()
  return isAdmin ? <AdminDashboard /> : <EmployeeDashboard />
}
