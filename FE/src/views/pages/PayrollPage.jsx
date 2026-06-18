import { useEffect, useState } from 'react'
import { Card, Tabs, Table, Button, Modal, Form, Input, Select, InputNumber, DatePicker, Descriptions, Space, Typography, Tag } from 'antd'
import { CalculatorOutlined, EditOutlined, FileSearchOutlined } from '@ant-design/icons'
import { useAuth } from '../../context/AuthContext.jsx'
import { usePayrollController } from '../../controllers/usePayrollController.js'
import { useEmployeeController } from '../../controllers/useEmployeeController.js'
import SecureConfirm from '../components/SecureConfirm.jsx'
import { currentYearMonth, formatDate } from '../../lib/time.js'

const { Title } = Typography
const { MonthPicker } = DatePicker

// 算薪默认配置（深圳五险一金，文档 §5.5：ss 0.103 / hf 0.05）
const DEFAULT_CONFIG = { ss_rate_personal: 0.103, hf_rate_personal: 0.05 }

export default function PayrollPage() {
  const { isAdmin } = useAuth()
  const { calculateSheet, myPayslip, profileUpsert, profileGet, sheetList, sheetDetail, loading } = usePayrollController()
  const { list: empList, fetchList: fetchEmps } = useEmployeeController()

  const [payslipOpen, setPayslipOpen] = useState(false)
  const [payslipData, setPayslipData] = useState(null)
  const [payslipMonth, setPayslipMonth] = useState(currentYearMonth())
  const [calcOpen, setCalcOpen] = useState(false)
  const [profileOpen, setProfileOpen] = useState(false)
  const [profileData, setProfileData] = useState(null)
  const [sheetRows, setSheetRows] = useState([])
  const [sheetTotal, setSheetTotal] = useState(0)
  const [sheetFilter, setSheetFilter] = useState({ year_month: currentYearMonth(), page: 1 })
  const [detail, setDetail] = useState(null)
  const [calcForm] = Form.useForm()
  const [profileForm] = Form.useForm()

  useEffect(() => {
    if (isAdmin) {
      fetchEmps({ status: 'active', page: 1, page_size: 200 })
      reloadSheets(sheetFilter)
    }
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  const reloadSheets = async (f) => {
    const data = await sheetList({ ...f, page_size: 20 })
    setSheetRows(data?.list ?? [])
    setSheetTotal(data?.total ?? 0)
  }

  // ===== 员工：我的工资条 =====
  if (!isAdmin) {
    return (
      <div className="ems-page">
        <Title level={4}>我的薪酬</Title>
        <Card>
          <Space style={{ marginBottom: 16 }}>
            <MonthPicker value={payslipMonth ? undefined : undefined} onChange={(d) => setPayslipMonth(d ? d.format('YYYY-MM') : null)} />
            <Button type="primary" onClick={() => setPayslipOpen(true)}>查看工资条</Button>
          </Space>
          <p className="ems-muted">查看需输入登录密码二次确认。月份：{payslipMonth}</p>
        </Card>

        <SecureConfirm
          open={payslipOpen}
          title="查看我的工资条"
          onClose={() => setPayslipOpen(false)}
          onConfirm={async (secure_password) => {
            const data = await myPayslip({ year_month: payslipMonth, secure_password })
            if (data) setPayslipData(data)
          }}
        >
          <p className="ems-muted">将解锁 {payslipMonth} 月份工资条，离开页面即销毁。</p>
        </SecureConfirm>

        <Modal title="工资条" open={!!payslipData} footer={null} onCancel={() => setPayslipData(null)}>
          {payslipData && (
            <Descriptions column={1} bordered size="small">
              <Descriptions.Item label="月份">{payslipData.year_month}</Descriptions.Item>
              <Descriptions.Item label="基本工资">{payslipData.base_salary}</Descriptions.Item>
              <Descriptions.Item label="绩效/津贴">{payslipData.bonus}</Descriptions.Item>
              <Descriptions.Item label="社保公积金(个人)">{payslipData.deductions_ss_hf}</Descriptions.Item>
              <Descriptions.Item label="个税">{payslipData.tax}</Descriptions.Item>
              <Descriptions.Item label="实发工资"><b style={{ color: '#cf1322' }}>{payslipData.net_salary}</b></Descriptions.Item>
            </Descriptions>
          )}
        </Modal>
      </div>
    )
  }

  // ===== 管理员 =====
  const handleCalc = async () => {
    const v = await calcForm.validateFields()
    const config = v.advanced ? { ss_rate_personal: v.ss_rate_personal, hf_rate_personal: v.hf_rate_personal } : undefined
    const data = await calculateSheet({ year_month: v.year_month.format('YYYY-MM'), config: config || DEFAULT_CONFIG })
    if (data) {
      setCalcOpen(false)
      calcForm.resetFields()
      reloadSheets({ ...sheetFilter, year_month: v.year_month.format('YYYY-MM') })
    }
  }

  const openProfile = async (employee_id) => {
    const data = await profileGet(employee_id)
    setProfileData(data)
    setProfileOpen(true)
    profileForm.setFieldsValue(data ? { ...data } : { employee_id })
  }

  const handleProfileSave = async () => {
    const v = await profileForm.validateFields()
    const ok = await profileUpsert(v)
    if (ok) { setProfileOpen(false); profileForm.resetFields() }
  }

  const openDetail = async (employee_id, year_month) => {
    const data = await sheetDetail(employee_id, year_month)
    if (data) setDetail(data)
  }

  return (
    <div className="ems-page">
      <Title level={4}>薪酬管理</Title>
      <Tabs
        items={[
          {
            key: 'calc',
            label: '一键算薪',
            children: (
              <Card>
                <Button type="primary" icon={<CalculatorOutlined />} onClick={() => setCalcOpen(true)}>发起月度算薪</Button>
              </Card>
            ),
          },
          {
            key: 'profile',
            label: '薪酬档案',
            children: (
              <Card>
                <div className="ems-toolbar">
                  <Select
                    showSearch
                    optionFilterProp="label"
                    style={{ width: 280 }}
                    placeholder="选择员工维护薪酬档案"
                    options={empList.map((e) => ({ value: e.employee_id, label: `${e.real_name}·${e.department || ''}` }))}
                    onChange={openProfile}
                  />
                </div>
              </Card>
            ),
          },
          {
            key: 'audit',
            label: '工资单审计',
            children: (
              <>
                <div className="ems-toolbar">
                  <MonthPicker
                    value={undefined}
                    placeholder="选择月份筛选"
                    onChange={(d) => { const ym = d ? d.format('YYYY-MM') : undefined; setSheetFilter({ ...sheetFilter, year_month: ym, page: 1 }); reloadSheets({ ...sheetFilter, year_month: ym, page: 1 }) }}
                  />
                </div>
                <Table
                  rowKey={(r) => `${r.employee_id}-${r.year_month}`}
                  loading={loading}
                  dataSource={sheetRows}
                  pagination={{ current: sheetFilter.page, total: sheetTotal, pageSize: 20, onChange: (p) => { setSheetFilter({ ...sheetFilter, page: p }); reloadSheets({ ...sheetFilter, page: p }) } }}
                  columns={[
                    { title: '姓名', dataIndex: 'real_name' },
                    { title: '月份', dataIndex: 'year_month' },
                    { title: '实发工资', dataIndex: 'net_salary' },
                    { title: '生成时间', dataIndex: 'created_at', render: (t) => formatDate(t) },
                    {
                      title: '操作', render: (_, r) => (
                        <Button size="small" icon={<FileSearchOutlined />} onClick={() => openDetail(r.employee_id, r.year_month)}>明细</Button>
                      ),
                    },
                  ]}
                />
              </>
            ),
          },
        ]}
      />

      {/* 算薪 Modal */}
      <Modal title="月度一键算薪" open={calcOpen} onOk={handleCalc} onCancel={() => { setCalcOpen(false); calcForm.resetFields() }} okText="开始算薪" destroyOnClose>
        <Form form={calcForm} layout="vertical" initialValues={{ advanced: false }}>
          <Form.Item name="year_month" label="算薪月份" rules={[{ required: true }]}><MonthPicker style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="advanced" label="自定义社保公积金比例"><Select options={[{ value: false, label: '使用默认（深圳 0.103 / 0.05）' }, { value: true, label: '自定义' }]} /></Form.Item>
          <Form.Item shouldUpdate>
            {({ getFieldValue }) => getFieldValue('advanced') ? (
              <Space>
                <Form.Item name="ss_rate_personal" label="社保个人比例"><InputNumber min={0} max={1} step={0.001} /></Form.Item>
                <Form.Item name="hf_rate_personal" label="公积金个人比例"><InputNumber min={0} max={1} step={0.001} /></Form.Item>
              </Space>
            ) : null}
          </Form.Item>
        </Form>
      </Modal>

      {/* 薪酬档案 Modal */}
      <Modal title="薪酬档案" open={profileOpen} onOk={handleProfileSave} onCancel={() => { setProfileOpen(false); profileForm.resetFields() }} okText="保存" width={560} destroyOnClose>
        <Form form={profileForm} layout="vertical">
          <Form.Item name="employee_id" hidden><Input /></Form.Item>
          <Space style={{ display: 'flex' }}>
            <Form.Item name="base_salary" label="基本工资"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
            <Form.Item name="bonus" label="绩效/津贴"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          </Space>
          <Space style={{ display: 'flex' }}>
            <Form.Item name="deduction_child_edu" label="子女教育抵扣"><InputNumber min={0} /></Form.Item>
            <Form.Item name="deduction_elderly_support" label="赡养老人抵扣"><InputNumber min={0} /></Form.Item>
          </Space>
          <Space style={{ display: 'flex' }}>
            <Form.Item name="housing_fund_base" label="公积金基数"><InputNumber min={0} /></Form.Item>
            <Form.Item name="social_security_base" label="社保基数"><InputNumber min={0} /></Form.Item>
          </Space>
        </Form>
      </Modal>

      {/* 明细 Modal */}
      <Modal title="工资单明细" open={!!detail} footer={null} onCancel={() => setDetail(null)}>
        {detail && (
          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label="姓名">{detail.real_name}</Descriptions.Item>
            <Descriptions.Item label="月份">{detail.year_month}</Descriptions.Item>
            <Descriptions.Item label="基本工资">{detail.base_salary}</Descriptions.Item>
            <Descriptions.Item label="绩效/津贴">{detail.bonus}</Descriptions.Item>
            <Descriptions.Item label="请假扣款">{detail.leave_deduction}</Descriptions.Item>
            <Descriptions.Item label="社保公积金">{detail.deductions_ss_hf}</Descriptions.Item>
            <Descriptions.Item label="个税">{detail.tax}</Descriptions.Item>
            <Descriptions.Item label="实发"><Tag color="red">{detail.net_salary}</Tag></Descriptions.Item>
          </Descriptions>
        )}
      </Modal>
    </div>
  )
}
