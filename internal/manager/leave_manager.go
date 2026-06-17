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

func (m *LeaveManager) ApprovedLeaveDaysInMonth(employeeID uint, yearMonth string) (float64, error) {
	start, end, err := monthRange(yearMonth)
	if err != nil {
		return 0, err
	}
	var total float64
	err = m.db.Model(&model.LeaveRecord{}).
		Where("employee_id = ? AND status = ? AND start_timestamp >= ? AND start_timestamp < ?",
			employeeID, model.LeaveApproved, start, end).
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
