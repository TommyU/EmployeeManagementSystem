import { Modal, Input, Form } from 'antd'
import { useState } from 'react'

// 统一二次验密组件：用于高敏信息查看、工资条解锁等需要二次确认密码的场景。
// onConfirm(secure_password) => Promise<data>；由调用方负责真正调接口。
// DRY：所有验密交互收敛到这一处。
export default function SecureConfirm({ open, title = '二次验密确认', onClose, onConfirm, children }) {
  const [form] = Form.useForm()
  const [loading, setLoading] = useState(false)

  const handleOk = async () => {
    try {
      const { secure_password } = await form.validateFields()
      setLoading(true)
      await onConfirm(secure_password)
      form.resetFields()
      onClose()
    } catch (e) {
      // 表单校验失败 或 onConfirm 内部已自行提示错误，此处静默
    } finally {
      setLoading(false)
    }
  }

  const handleCancel = () => {
    form.resetFields()
    onClose()
  }

  return (
    <Modal open={open} title={title} onOk={handleOk} onCancel={handleCancel} confirmLoading={loading} destroyOnClose>
      {children}
      <Form form={form} layout="vertical" style={{ marginTop: 12 }}>
        <Form.Item
          name="secure_password"
          label="请输入您的登录密码以确认"
          rules={[{ required: true, message: '请输入密码' }]}
        >
          <Input.Password placeholder="登录密码" autoFocus />
        </Form.Item>
      </Form>
    </Modal>
  )
}
