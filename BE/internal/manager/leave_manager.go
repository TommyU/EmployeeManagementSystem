package manager

import (
	"math"
	"time"

	"employmanagement/ems/internal/model"
	bizerr "employmanagement/ems/internal/pkg/errors"

	"gorm.io/gorm"
)

type LeaveManager struct {
	db *gorm.DB
}

func NewLeaveManager(db *gorm.DB) *LeaveManager {
	return &LeaveManager{db: db}
}

type ApplyLeaveInput struct {
	EmployeeID     uint
	LeaveType      string
	StartTimestamp int64
	EndTimestamp   int64
	DurationDays   float64
	Reason         string
}

type ReviewLeaveInput struct {
	LeaveRecordID uint
	Status        string
	ApproverID    uint
}

type BalanceItem struct {
	LeaveType   string  `json:"leave_type"`
	BalanceDays float64 `json:"balance_days"`
}

func validLeaveType(t string) bool {
	return t == model.LeaveAnnual || t == model.LeaveSick || t == model.LeaveCompensatory
}

func isHalfDayStep(d float64) bool {
	steps := d * 2
	return math.Abs(steps-math.Round(steps)) < 1e-9
}

func (m *LeaveManager) Apply(in ApplyLeaveInput) error {
	if !validLeaveType(in.LeaveType) {
		return bizerr.InvalidParam("无效的假期类型")
	}
	if !isHalfDayStep(in.DurationDays) || in.DurationDays <= 0 {
		return bizerr.InvalidParam("duration_days 必须为 0.5 的倍数")
	}
	if in.StartTimestamp >= in.EndTimestamp {
		return bizerr.InvalidParam("请假时间范围无效")
	}
	if in.Reason == "" {
		return bizerr.InvalidParam("请假事由不能为空")
	}
	rec := model.LeaveRecord{
		EmployeeID: in.EmployeeID, LeaveType: in.LeaveType,
		StartTimestamp: in.StartTimestamp, EndTimestamp: in.EndTimestamp,
		DurationDays: in.DurationDays, Reason: in.Reason, Status: model.LeavePending,
	}
	rec.BeforeCreate()
	return m.db.Create(&rec).Error
}

func (m *LeaveManager) Review(in ReviewLeaveInput) error {
	if in.Status != model.LeaveApproved && in.Status != model.LeaveRejected {
		return bizerr.InvalidParam("无效的审批状态")
	}
	return m.db.Transaction(func(tx *gorm.DB) error {
		var rec model.LeaveRecord
		if err := tx.First(&rec, in.LeaveRecordID).Error; err != nil {
			return bizerr.InvalidParam("请假记录不存在")
		}
		if rec.Status != model.LeavePending {
			return bizerr.InvalidParam("该请假已审批")
		}
		if in.Status == model.LeaveApproved {
			if err := m.deductBalance(tx, rec.EmployeeID, rec.LeaveType, rec.DurationDays); err != nil {
				return err
			}
		}
		rec.Status = in.Status
		rec.ApproverID = &in.ApproverID
		return tx.Save(&rec).Error
	})
}

func (m *LeaveManager) deductBalance(tx *gorm.DB, empID uint, leaveType string, days float64) error {
	var bal model.LeaveBalance
	err := tx.Where("employee_id = ? AND leave_type = ?", empID, leaveType).First(&bal).Error
	if err == gorm.ErrRecordNotFound {
		return bizerr.New(bizerr.CodeLeaveBalance, "假期余额不足，无法批准请假")
	}
	if err != nil {
		return err
	}
	if bal.BalanceDays < days {
		return bizerr.New(bizerr.CodeLeaveBalance, "假期余额不足，无法批准请假")
	}
	bal.BalanceDays -= days
	bal.UpdatedAt = time.Now().Unix()
	return tx.Save(&bal).Error
}

func (m *LeaveManager) GetBalance(employeeID uint) ([]BalanceItem, error) {
	var rows []model.LeaveBalance
	if err := m.db.Where("employee_id = ?", employeeID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]BalanceItem, 0, len(rows))
	for _, r := range rows {
		if r.BalanceDays > 0 {
			out = append(out, BalanceItem{LeaveType: r.LeaveType, BalanceDays: r.BalanceDays})
		}
	}
	return out, nil
}

func (m *LeaveManager) AdjustBalance(employeeID uint, leaveType string, balanceDays float64) error {
	if !validLeaveType(leaveType) {
		return bizerr.InvalidParam("无效的假期类型")
	}
	if !isHalfDayStep(balanceDays) || balanceDays < 0 {
		return bizerr.InvalidParam("balance_days 必须为不小于 0 的 0.5 倍数")
	}
	var bal model.LeaveBalance
	err := m.db.Where("employee_id = ? AND leave_type = ?", employeeID, leaveType).First(&bal).Error
	now := time.Now().Unix()
	if err == gorm.ErrRecordNotFound {
		bal = model.LeaveBalance{
			EmployeeID: employeeID, LeaveType: leaveType,
			BalanceDays: balanceDays, UpdatedAt: now,
		}
		return m.db.Create(&bal).Error
	}
	if err != nil {
		return err
	}
	bal.BalanceDays = balanceDays
	bal.UpdatedAt = now
	return m.db.Save(&bal).Error
}

// MyLeaveRecord 是员工自身的请假申请记录。
type MyLeaveRecord struct {
	LeaveRecordID  uint    `json:"leave_record_id"`
	LeaveType      string  `json:"leave_type"`
	StartTimestamp int64   `json:"start_timestamp"`
	EndTimestamp   int64   `json:"end_timestamp"`
	DurationDays   float64 `json:"duration_days"`
	Reason         string  `json:"reason"`
	Status         string  `json:"status"`
	CreatedAt      int64   `json:"created_at"`
}

// MyRecords 返回当前员工的请假申请记录，status 为空时返回全部，按 created_at 倒序。
func (m *LeaveManager) MyRecords(employeeID uint, status string) ([]MyLeaveRecord, error) {
	q := m.db.Where("employee_id = ?", employeeID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var rows []model.LeaveRecord
	if err := q.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]MyLeaveRecord, 0, len(rows))
	for _, r := range rows {
		out = append(out, MyLeaveRecord{
			LeaveRecordID: r.ID, LeaveType: r.LeaveType,
			StartTimestamp: r.StartTimestamp, EndTimestamp: r.EndTimestamp,
			DurationDays: r.DurationDays, Reason: r.Reason,
			Status: r.Status, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// PendingLeaveItem 是 admin 审批 Inbox 的待审批记录，带员工姓名/部门。
type PendingLeaveItem struct {
	LeaveRecordID  uint    `json:"leave_record_id"`
	EmployeeID     uint    `json:"employee_id"`
	RealName       string  `json:"real_name"`
	Department     string  `json:"department"`
	LeaveType      string  `json:"leave_type"`
	StartTimestamp int64   `json:"start_timestamp"`
	EndTimestamp   int64   `json:"end_timestamp"`
	DurationDays   float64 `json:"duration_days"`
	Reason         string  `json:"reason"`
	Status         string  `json:"status"`
	CreatedAt      int64   `json:"created_at"`
}

// PendingList 返回所有 status=pending 的请假记录，按 created_at 倒序。
func (m *LeaveManager) PendingList() ([]PendingLeaveItem, error) {
	var rows []model.LeaveRecord
	if err := m.db.Where("status = ?", model.LeavePending).
		Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []PendingLeaveItem{}, nil
	}
	empIDs := make([]uint, 0, len(rows))
	for _, r := range rows {
		empIDs = append(empIDs, r.EmployeeID)
	}
	var emps []model.Employee
	if err := m.db.Where("id IN ?", empIDs).Find(&emps).Error; err != nil {
		return nil, err
	}
	empMap := make(map[uint]model.Employee, len(emps))
	for _, e := range emps {
		empMap[e.ID] = e
	}
	out := make([]PendingLeaveItem, 0, len(rows))
	for _, r := range rows {
		emp := empMap[r.EmployeeID]
		out = append(out, PendingLeaveItem{
			LeaveRecordID: r.ID, EmployeeID: r.EmployeeID,
			RealName: emp.RealName, Department: emp.Department,
			LeaveType: r.LeaveType, StartTimestamp: r.StartTimestamp,
			EndTimestamp: r.EndTimestamp, DurationDays: r.DurationDays,
			Reason: r.Reason, Status: r.Status, CreatedAt: r.CreatedAt,
		})
	}
	return out, nil
}

// ListLeaveInput 是全员请假台账的筛选条件，所有字段可选。
type ListLeaveInput struct {
	EmployeeID uint   `json:"employee_id"`
	Status     string `json:"status"`
	LeaveType  string `json:"leave_type"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

// LeaveLedgerItem 是全员请假台账的单条记录，带员工姓名与审批人。
type LeaveLedgerItem struct {
	LeaveRecordID  uint    `json:"leave_record_id"`
	EmployeeID     uint    `json:"employee_id"`
	RealName       string  `json:"real_name"`
	LeaveType      string  `json:"leave_type"`
	StartTimestamp int64   `json:"start_timestamp"`
	EndTimestamp   int64   `json:"end_timestamp"`
	DurationDays   float64 `json:"duration_days"`
	Reason         string  `json:"reason"`
	Status         string  `json:"status"`
	ApproverID     *uint   `json:"approver_id"`
	CreatedAt      int64   `json:"created_at"`
}

// List 返回全员请假台账（含已审批），支持 employee_id/status/leave_type 筛选与分页。
func (m *LeaveManager) List(in ListLeaveInput) (int64, []LeaveLedgerItem, error) {
	page, size := in.Page, in.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	q := m.db.Model(&model.LeaveRecord{})
	if in.EmployeeID > 0 {
		q = q.Where("employee_id = ?", in.EmployeeID)
	}
	if in.Status != "" {
		q = q.Where("status = ?", in.Status)
	}
	if in.LeaveType != "" {
		q = q.Where("leave_type = ?", in.LeaveType)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rows []model.LeaveRecord
	if err := q.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return 0, nil, err
	}
	if len(rows) == 0 {
		return total, []LeaveLedgerItem{}, nil
	}
	empIDs := make([]uint, 0, len(rows))
	for _, r := range rows {
		empIDs = append(empIDs, r.EmployeeID)
	}
	var emps []model.Employee
	if err := m.db.Where("id IN ?", empIDs).Find(&emps).Error; err != nil {
		return 0, nil, err
	}
	empMap := make(map[uint]string, len(emps))
	for _, e := range emps {
		empMap[e.ID] = e.RealName
	}
	list := make([]LeaveLedgerItem, 0, len(rows))
	for _, r := range rows {
		list = append(list, LeaveLedgerItem{
			LeaveRecordID: r.ID, EmployeeID: r.EmployeeID,
			RealName: empMap[r.EmployeeID], LeaveType: r.LeaveType,
			StartTimestamp: r.StartTimestamp, EndTimestamp: r.EndTimestamp,
			DurationDays: r.DurationDays, Reason: r.Reason,
			Status: r.Status, ApproverID: r.ApproverID, CreatedAt: r.CreatedAt,
		})
	}
	return total, list, nil
}

// deductibleLeaveTypes 是需从当月工资中扣减的假期类型。
// 年假(annual)、调休(compensatory)为带薪假，不扣减；仅病假(sick)扣减。
var deductibleLeaveTypes = []string{model.LeaveSick}

// ApprovedDeductibleLeaveDaysInMonth 返回员工在指定月份已批准的、需扣薪的请假天数
// （仅病假）。年假与调休为带薪假，不计入扣薪。
func (m *LeaveManager) ApprovedDeductibleLeaveDaysInMonth(employeeID uint, yearMonth string) (float64, error) {
	start, end, err := monthRange(yearMonth)
	if err != nil {
		return 0, err
	}
	var total float64
	err = m.db.Model(&model.LeaveRecord{}).
		Where("employee_id = ? AND status = ? AND leave_type IN ? AND start_timestamp >= ? AND start_timestamp < ?",
			employeeID, model.LeaveApproved, deductibleLeaveTypes, start, end).
		Select("COALESCE(SUM(duration_days), 0)").Scan(&total).Error
	return total, err
}

func monthRange(yearMonth string) (int64, int64, error) {
	t, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return 0, 0, bizerr.InvalidParam("year_month 格式应为 YYYY-MM")
	}
	start := t.Unix()
	end := t.AddDate(0, 1, 0).Unix()
	return start, end, nil
}
