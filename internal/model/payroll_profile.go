package model

import "time"

type PayrollProfile struct {
	EmployeeID              uint    `gorm:"primaryKey"`
	BaseSalaryEncrypted     string  `gorm:"not null"`
	BonusEncrypted          string
	DeductionChildEdu       int     `gorm:"default:0"`
	DeductionElderlySupport int     `gorm:"default:0"`
	HousingFundBase         float64
	SocialSecurityBase      float64
	UpdatedAt               int64
}

func (PayrollProfile) TableName() string { return "payroll_profiles" }

func (p *PayrollProfile) TouchUpdatedAt() {
	p.UpdatedAt = time.Now().Unix()
}
