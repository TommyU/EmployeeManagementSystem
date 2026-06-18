import { Tag } from 'antd'

// 统一的状态徽标映射，DRY
const MAP = {
  // 员工状态
  active: { text: '在职', color: 'green' },
  pending: { text: '待入职', color: 'gold' },
  terminated: { text: '离职', color: 'default' },
  // 请假状态
  approved: { text: '已批准', color: 'green' },
  rejected: { text: '已拒绝', color: 'red' },
  // 资产状态
  idle: { text: '闲置', color: 'default' },
  in_use: { text: '使用中', color: 'blue' },
  repair: { text: '维修中', color: 'orange' },
  pending_return: { text: '待回收', color: 'gold' },
}

const LABEL = {
  annual: '年假',
  sick: '病假',
  compensatory: '调休',
}

export function StatusBadge({ status }) {
  const cfg = MAP[status] || { text: status, color: 'default' }
  return <Tag color={cfg.color}>{cfg.text}</Tag>
}

export function LeaveTypeTag({ type }) {
  return <Tag color="geekblue">{LABEL[type] || type}</Tag>
}
