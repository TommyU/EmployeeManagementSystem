package model

import "time"

const (
	LeaveAnnual       = "annual"
	LeaveSick         = "sick"
	LeaveCompensatory = "compensatory"

	LeavePending  = "pending"
	LeaveApproved = "approved"
	LeaveRejected = "rejected"
)

type LeaveRecord struct {
	ID             uint    `gorm:"primaryKey"`
	EmployeeID     uint    `gorm:"index:idx_leave_emp_type,priority:1;not null"`
	LeaveType      string  `gorm:"index:idx_leave_emp_type,priority:2;size:20;not null"`
	StartTimestamp int64   `gorm:"not null"`
	EndTimestamp   int64   `gorm:"not null"`
	DurationDays   float64 `gorm:"not null"`
	Reason         string  `gorm:"not null"`
	Status         string  `gorm:"index:idx_leave_emp_type,priority:3;size:20;default:pending"`
	ApproverID     *uint
	CreatedAt      int64
}

func (LeaveRecord) TableName() string { return "leave_records" }

func (l *LeaveRecord) BeforeCreate() {
	if l.CreatedAt == 0 {
		l.CreatedAt = time.Now().Unix()
	}
}

type LeaveBalance struct {
	ID          uint    `gorm:"primaryKey"`
	EmployeeID  uint    `gorm:"uniqueIndex:idx_leave_balance_emp_type;not null"`
	LeaveType   string  `gorm:"uniqueIndex:idx_leave_balance_emp_type;size:20;not null"`
	BalanceDays float64 `gorm:"not null;default:0"`
	UpdatedAt   int64
}

func (LeaveBalance) TableName() string { return "leave_balances" }
