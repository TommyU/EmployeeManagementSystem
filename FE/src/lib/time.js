import dayjs from 'dayjs'

// 后端全量使用秒级 Unix 时间戳。前端统一在此处转换，View 只渲染人类可读。

export const tsToDate = (ts) => (ts ? dayjs.unix(ts) : null)

export const formatDate = (ts, fmt = 'YYYY-MM-DD') => {
  if (!ts) return '-'
  return dayjs.unix(ts).format(fmt)
}

export const formatDateTime = (ts) => formatDate(ts, 'YYYY-MM-DD HH:mm')

// 日期选择器值 -> 秒级时间戳（取当日 00:00 本地）
export const dateToTs = (d) => (d ? dayjs(d).startOf('day').unix() : null)

// 日期时间选择器值 -> 秒级时间戳
export const dateTimeToTs = (d) => (d ? dayjs(d).unix() : null)

// 当前月份 YYYY-MM
export const currentYearMonth = () => dayjs().format('YYYY-MM')
