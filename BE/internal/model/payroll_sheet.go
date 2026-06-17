package model

type PayrollSheet struct {
	ID                       uint   `gorm:"primaryKey"`
	EmployeeID               uint   `gorm:"uniqueIndex:idx_payroll_sheet_emp_month;not null"`
	YearMonth                string `gorm:"uniqueIndex:idx_payroll_sheet_emp_month;size:7;not null;index:idx_payroll_sheet_month"`
	BaseSalaryEncrypted      string `gorm:"not null"`
	BonusEncrypted           string
	LeaveDeductionEncrypted  string
	DeductionsSSHFEncrypted  string `gorm:"not null"`
	TaxEncrypted             string `gorm:"not null"`
	NetSalaryEncrypted       string `gorm:"not null"`
	ConfigSnapshot           string `gorm:"not null"`
	CreatedAt                int64
}

func (PayrollSheet) TableName() string { return "payroll_sheets" }

type AuditLog struct {
	ID               uint   `gorm:"primaryKey"`
	OperatorID       uint   `gorm:"index:idx_audit_operator;not null"`
	Action           string `gorm:"size:50;not null"`
	TargetEmployeeID *uint
	Detail           string
	CreatedAt        int64
}

func (AuditLog) TableName() string { return "audit_logs" }
