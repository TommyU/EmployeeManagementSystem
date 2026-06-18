import { Card, Form, Input, Button, Typography } from 'antd'
import { useNavigate } from 'react-router-dom'
import { useAuthController } from '../../controllers/useAuthController.js'

const { Title } = Typography

export default function LoginPage() {
  const [form] = Form.useForm()
  const navigate = useNavigate()
  const { doLogin } = useAuthController()

  const onFinish = async (values) => {
    try {
      const data = await doLogin(values)
      navigate('/', { replace: true })
      void data
    } catch (e) {
      // controller 已提示
    }
  }

  return (
    <div style={{ minHeight: '100vh', display: 'flex', alignItems: 'center', justifyContent: 'center', background: '#f0f2f5' }}>
      <Card style={{ width: 360, boxShadow: '0 2px 12px rgba(0,0,0,0.06)' }}>
        <Title level={3} style={{ textAlign: 'center', marginBottom: 24 }}>
          EMS · 员工管理系统
        </Title>
        <Form form={form} layout="vertical" onFinish={onFinish}>
          <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}>
            <Input placeholder="用户名" autoComplete="username" />
          </Form.Item>
          <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}>
            <Input.Password placeholder="密码" autoComplete="current-password" />
          </Form.Item>
          <Button type="primary" htmlType="submit" block size="large">
            登录
          </Button>
        </Form>
      </Card>
    </div>
  )
}
