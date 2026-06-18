import { Layout, Menu, Button, Typography, Space } from 'antd'
import { Outlet, useNavigate, useLocation } from 'react-router-dom'
import {
  HomeOutlined,
  TeamOutlined,
  CalendarOutlined,
  WalletOutlined,
  LaptopOutlined,
  UserOutlined,
  LogoutOutlined,
} from '@ant-design/icons'
import { useAuth } from '../context/AuthContext.jsx'
import { useAuthController } from '../controllers/useAuthController.js'

const { Header, Sider, Content } = Layout
const { Text } = Typography

// 导航项：label / key / icon / adminOnly
const NAV = [
  { key: '/', label: '首页', icon: <HomeOutlined /> },
  { key: '/employees', label: '员工花名册', icon: <TeamOutlined />, adminOnly: true },
  { key: '/leave', label: '假期与考勤', icon: <CalendarOutlined /> },
  { key: '/payroll', label: '薪酬', icon: <WalletOutlined /> },
  { key: '/assets', label: '资产管理', icon: <LaptopOutlined />, adminOnly: true },
  { key: '/me', label: '我的详情', icon: <UserOutlined /> },
]

export default function AppLayout() {
  const navigate = useNavigate()
  const location = useLocation()
  const { user, isAdmin } = useAuth()
  const { doLogout } = useAuthController()

  const items = NAV.filter((n) => !n.adminOnly || isAdmin).map((n) => ({
    key: n.key,
    icon: n.icon,
    label: n.label,
  }))

  // 高亮：取一级路径
  const selectedKey = ['/', '/employees', '/leave', '/payroll', '/assets', '/me']
    .filter((k) => location.pathname.startsWith(k) && k !== '/')
    .concat(location.pathname === '/' ? ['/'] : [])[0]

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Header style={{ background: '#fff', padding: '0 24px', display: 'flex', alignItems: 'center', justifyContent: 'space-between', borderBottom: '1px solid #f0f0f0' }}>
        <Text strong style={{ fontSize: 18 }}>EMS</Text>
        <Space>
          <Text>{user?.real_name} · {isAdmin ? '管理员' : '员工'}</Text>
          <Button type="text" icon={<LogoutOutlined />} onClick={() => { doLogout(); navigate('/login') }}>
            退出
          </Button>
        </Space>
      </Header>
      <Layout>
        <Sider width={200} style={{ background: '#fff' }} breakpoint="lg" collapsedWidth={0}>
          <Menu
            mode="inline"
            selectedKeys={[selectedKey]}
            style={{ height: '100%', borderRight: 0, paddingTop: 8 }}
            items={items}
            onClick={({ key }) => navigate(key)}
          />
        </Sider>
        <Content style={{ background: '#f5f6f8' }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  )
}
