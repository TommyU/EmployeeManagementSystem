package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	RoleAdmin    = "admin"
	RoleEmployee = "employee"

	StatusActive     = "active"
	StatusPending    = "pending"
	StatusTerminated = "terminated"
)

type Employee struct {
	ID                    uint   `gorm:"primaryKey"`
	Username              string `gorm:"uniqueIndex;size:50;not null"`
	PasswordHash          string `gorm:"size:255;not null"`
	RealName              string `gorm:"size:50;not null"`
	Mobile                string `gorm:"uniqueIndex;size:20;not null"`
	IDCardEncrypted       string `gorm:"not null"`
	BankCardEncrypted     string
	Role                  string `gorm:"size:20;default:employee"`
	Status                string `gorm:"size:20;default:active;index:idx_emp_status"`
	Department            string `gorm:"size:50"`
	Position              string `gorm:"size:50"`
	OnboardingTimestamp   int64  `gorm:"not null"`
	ProbationEndTimestamp *int64
	ContractEndTimestamp  int64 `gorm:"not null"`
	CreatedAt             int64
	UpdatedAt             int64
}

func (Employee) TableName() string { return "employees" }

func (e *Employee) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().Unix()
	if e.CreatedAt == 0 {
		e.CreatedAt = now
	}
	e.UpdatedAt = now
	return nil
}

func (e *Employee) BeforeUpdate(tx *gorm.DB) error {
	e.UpdatedAt = time.Now().Unix()
	return nil
}
