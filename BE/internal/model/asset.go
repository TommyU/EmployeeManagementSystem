package model

import "time"

const (
	AssetIdle          = "idle"
	AssetInUse         = "in_use"
	AssetRepair        = "repair"
	AssetPendingReturn = "pending_return"
)

type Asset struct {
	ID         uint   `gorm:"primaryKey"`
	AssetNo    string `gorm:"uniqueIndex;size:50;not null"`
	Model      string `gorm:"size:100;not null"`
	EmployeeID *uint  `gorm:"index:idx_assets_employee"`
	AssignedAt *int64
	Status     string `gorm:"size:20;default:idle;index:idx_assets_status"`
	CreatedAt  int64
	UpdatedAt  int64
}

func (Asset) TableName() string { return "assets" }

func (a *Asset) TouchUpdated() {
	a.UpdatedAt = time.Now().Unix()
}
