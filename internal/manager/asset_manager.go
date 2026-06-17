package manager

import (
	"time"

	"employmanagement/ems/internal/model"
	bizerr "employmanagement/ems/internal/pkg/errors"

	"gorm.io/gorm"
)

type AssetManager struct {
	db *gorm.DB
}

func NewAssetManager(db *gorm.DB) *AssetManager {
	return &AssetManager{db: db}
}

type CreateAssetInput struct {
	AssetNo string
	Model   string
}

type AssignAssetInput struct {
	AssetNo             string
	EmployeeID          uint
	AssignedAtTimestamp int64
}

func (m *AssetManager) Create(in CreateAssetInput) error {
	if in.AssetNo == "" || in.Model == "" {
		return bizerr.InvalidParam("asset_no 和 model 必填")
	}
	now := time.Now().Unix()
	a := model.Asset{
		AssetNo: in.AssetNo, Model: in.Model,
		Status: model.AssetIdle, CreatedAt: now, UpdatedAt: now,
	}
	if err := m.db.Create(&a).Error; err != nil {
		return bizerr.InvalidParam("资产编号可能已存在")
	}
	return nil
}

func (m *AssetManager) Assign(in AssignAssetInput) error {
	if in.AssetNo == "" || in.EmployeeID == 0 {
		return bizerr.InvalidParam("asset_no 和 employee_id 必填")
	}
	var emp model.Employee
	if err := m.db.First(&emp, in.EmployeeID).Error; err != nil {
		return bizerr.InvalidParam("员工不存在")
	}
	var a model.Asset
	if err := m.db.Where("asset_no = ?", in.AssetNo).First(&a).Error; err != nil {
		return bizerr.InvalidParam("资产不存在")
	}
	ts := in.AssignedAtTimestamp
	if ts == 0 {
		ts = time.Now().Unix()
	}
	a.EmployeeID = &in.EmployeeID
	a.AssignedAt = &ts
	a.Status = model.AssetInUse
	a.TouchUpdated()
	return m.db.Save(&a).Error
}

func (m *AssetManager) ReturnConfirm(assetNo string) error {
	var a model.Asset
	if err := m.db.Where("asset_no = ?", assetNo).First(&a).Error; err != nil {
		return bizerr.InvalidParam("资产不存在")
	}
	a.EmployeeID = nil
	a.AssignedAt = nil
	a.Status = model.AssetIdle
	a.TouchUpdated()
	return m.db.Save(&a).Error
}
