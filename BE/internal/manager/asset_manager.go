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
	AssetNo string `json:"asset_no"`
	Model   string `json:"model"`
}

type AssignAssetInput struct {
	AssetNo             string `json:"asset_no"`
	EmployeeID          uint   `json:"employee_id"`
	AssignedAtTimestamp int64  `json:"assigned_at_timestamp"`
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

// ListAssetInput 是资产盘点页的筛选条件，所有字段可选。
type ListAssetInput struct {
	Status     string `json:"status"`
	EmployeeID uint   `json:"employee_id"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

// AssetListItem 是 admin 资产列表的单条记录，带领用人姓名。
type AssetListItem struct {
	AssetNo    string `json:"asset_no"`
	Model      string `json:"model"`
	EmployeeID *uint  `json:"employee_id"`
	RealName   string `json:"real_name"`
	AssignedAt *int64 `json:"assigned_at"`
	Status     string `json:"status"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

// List 返回资产列表，支持按 status/employee_id 筛选与分页，带领用人姓名。
func (m *AssetManager) List(in ListAssetInput) (int64, []AssetListItem, error) {
	page, size := in.Page, in.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	q := m.db.Model(&model.Asset{})
	if in.Status != "" {
		q = q.Where("status = ?", in.Status)
	}
	if in.EmployeeID > 0 {
		q = q.Where("employee_id = ?", in.EmployeeID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rows []model.Asset
	if err := q.Order("created_at DESC").Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return 0, nil, err
	}
	if len(rows) == 0 {
		return total, []AssetListItem{}, nil
	}
	empIDs := make([]uint, 0, len(rows))
	for _, a := range rows {
		if a.EmployeeID != nil {
			empIDs = append(empIDs, *a.EmployeeID)
		}
	}
	empMap := make(map[uint]string)
	if len(empIDs) > 0 {
		var emps []model.Employee
		if err := m.db.Where("id IN ?", empIDs).Find(&emps).Error; err != nil {
			return 0, nil, err
		}
		for _, e := range emps {
			empMap[e.ID] = e.RealName
		}
	}
	list := make([]AssetListItem, 0, len(rows))
	for _, a := range rows {
		realName := ""
		if a.EmployeeID != nil {
			realName = empMap[*a.EmployeeID]
		}
		list = append(list, AssetListItem{
			AssetNo: a.AssetNo, Model: a.Model, EmployeeID: a.EmployeeID,
			RealName: realName, AssignedAt: a.AssignedAt, Status: a.Status,
			CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt,
		})
	}
	return total, list, nil
}

// MyAssetItem 是员工自身名下资产记录。
type MyAssetItem struct {
	AssetNo    string `json:"asset_no"`
	Model      string `json:"model"`
	AssignedAt *int64 `json:"assigned_at"`
	Status     string `json:"status"`
}

// MyList 返回当前员工名下资产。
func (m *AssetManager) MyList(userID uint) ([]MyAssetItem, error) {
	var rows []model.Asset
	if err := m.db.Where("employee_id = ?", userID).Order("assigned_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]MyAssetItem, 0, len(rows))
	for _, a := range rows {
		out = append(out, MyAssetItem{
			AssetNo: a.AssetNo, Model: a.Model,
			AssignedAt: a.AssignedAt, Status: a.Status,
		})
	}
	return out, nil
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
