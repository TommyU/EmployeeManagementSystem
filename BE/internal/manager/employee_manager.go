package manager

import (
	"time"

	"employmanagement/ems/internal/model"
	"employmanagement/ems/internal/pkg/crypto"
	bizerr "employmanagement/ems/internal/pkg/errors"

	"gorm.io/gorm"
)

type EmployeeManager struct {
	db     *gorm.DB
	crypto *crypto.Service
}

func NewEmployeeManager(db *gorm.DB, cryptoSvc *crypto.Service) *EmployeeManager {
	return &EmployeeManager{db: db, crypto: cryptoSvc}
}

type CreateEmployeeInput struct {
	Username              string  `json:"username"`
	Password              string  `json:"password"`
	RealName              string  `json:"real_name"`
	Mobile                string  `json:"mobile"`
	IDCard                string  `json:"id_card"`
	BankCard              string  `json:"bank_card"`
	Role                  string  `json:"role"`
	Department            string  `json:"department"`
	Position              string  `json:"position"`
	OnboardingTimestamp   int64   `json:"onboarding_timestamp"`
	ProbationEndTimestamp *int64  `json:"probation_end_timestamp"`
	ContractEndTimestamp  int64   `json:"contract_end_timestamp"`
}

type EmployeeListItem struct {
	EmployeeID            uint   `json:"employee_id"`
	RealName              string `json:"real_name"`
	Mobile                string `json:"mobile"`
	Status                string `json:"status"`
	Department            string `json:"department"`
	Position              string `json:"position"`
	IDCardMasked          string `json:"id_card_masked"`
	OnboardingTimestamp   int64  `json:"onboarding_timestamp"`
}

type ListEmployeesInput struct {
	Status   string `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

func (m *EmployeeManager) Create(in CreateEmployeeInput) (uint, error) {
	if in.Username == "" || in.Password == "" || in.RealName == "" || in.Mobile == "" {
		return 0, bizerr.InvalidParam("缺少必填字段")
	}
	if in.IDCard == "" || in.ContractEndTimestamp == 0 || in.OnboardingTimestamp == 0 {
		return 0, bizerr.InvalidParam("缺少必填字段")
	}
	idEnc, err := m.crypto.Encrypt(in.IDCard)
	if err != nil {
		return 0, err
	}
	var bankEnc string
	if in.BankCard != "" {
		bankEnc, err = m.crypto.Encrypt(in.BankCard)
		if err != nil {
			return 0, err
		}
	}
	hash, err := crypto.HashPassword(in.Password)
	if err != nil {
		return 0, err
	}
	role := in.Role
	if role == "" {
		role = model.RoleEmployee
	}
	emp := model.Employee{
		Username: in.Username, PasswordHash: hash, RealName: in.RealName,
		Mobile: in.Mobile, IDCardEncrypted: idEnc, BankCardEncrypted: bankEnc,
		Role: role, Status: model.StatusActive, Department: in.Department,
		Position: in.Position, OnboardingTimestamp: in.OnboardingTimestamp,
		ProbationEndTimestamp: in.ProbationEndTimestamp,
		ContractEndTimestamp: in.ContractEndTimestamp,
	}
	if err := m.db.Create(&emp).Error; err != nil {
		return 0, bizerr.InvalidParam("创建失败，用户名或手机号可能已存在")
	}
	return emp.ID, nil
}

func (m *EmployeeManager) List(in ListEmployeesInput) (int64, []EmployeeListItem, error) {
	page, size := in.Page, in.PageSize
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	q := m.db.Model(&model.Employee{})
	if in.Status != "" {
		q = q.Where("status = ?", in.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var rows []model.Employee
	if err := q.Offset((page - 1) * size).Limit(size).Find(&rows).Error; err != nil {
		return 0, nil, err
	}
	list := make([]EmployeeListItem, 0, len(rows))
	for _, e := range rows {
		idPlain, _ := m.crypto.Decrypt(e.IDCardEncrypted)
		list = append(list, EmployeeListItem{
			EmployeeID: e.ID, RealName: e.RealName, Mobile: e.Mobile,
			Status: e.Status, Department: e.Department, Position: e.Position,
			IDCardMasked: crypto.MaskIDCard(idPlain), OnboardingTimestamp: e.OnboardingTimestamp,
		})
	}
	return total, list, nil
}

type SensitiveInfo struct {
	IDCardClear  string `json:"id_card_clear"`
	BankCardClear string `json:"bank_card_clear"`
}

func (m *EmployeeManager) GetSensitiveInfo(operatorID, employeeID uint, detail string) (*SensitiveInfo, error) {
	var emp model.Employee
	if err := m.db.First(&emp, employeeID).Error; err != nil {
		return nil, bizerr.InvalidParam("员工不存在")
	}
	idPlain, err := m.crypto.Decrypt(emp.IDCardEncrypted)
	if err != nil {
		return nil, err
	}
	bankPlain := ""
	if emp.BankCardEncrypted != "" {
		bankPlain, _ = m.crypto.Decrypt(emp.BankCardEncrypted)
	}
	log := model.AuditLog{
		OperatorID: operatorID, Action: "view_sensitive_info",
		TargetEmployeeID: &employeeID, Detail: detail, CreatedAt: time.Now().Unix(),
	}
	_ = m.db.Create(&log).Error
	return &SensitiveInfo{IDCardClear: idPlain, BankCardClear: bankPlain}, nil
}

// EmployeeDetail 是 admin 视角的单员工完整信息，敏感字段仍脱敏。
type EmployeeDetail struct {
	EmployeeID            uint   `json:"employee_id"`
	Username              string `json:"username"`
	RealName              string `json:"real_name"`
	Department            string `json:"department"`
	Position              string `json:"position"`
	Mobile                string `json:"mobile"`
	Role                  string `json:"role"`
	Status                string `json:"status"`
	IDCardMasked          string `json:"id_card_masked"`
	BankCardMasked        string `json:"bank_card_masked"`
	OnboardingTimestamp   int64  `json:"onboarding_timestamp"`
	ProbationEndTimestamp *int64 `json:"probation_end_timestamp"`
	ContractEndTimestamp  int64  `json:"contract_end_timestamp"`
	CreatedAt             int64  `json:"created_at"`
}

// MyProfileData 是员工自身视角的脱敏花名册子集。
type MyProfileData struct {
	EmployeeID            uint   `json:"employee_id"`
	RealName              string `json:"real_name"`
	Department            string `json:"department"`
	Position              string `json:"position"`
	Mobile                string `json:"mobile"`
	Role                  string `json:"role"`
	Status                string `json:"status"`
	IDCardMasked          string `json:"id_card_masked"`
	OnboardingTimestamp   int64  `json:"onboarding_timestamp"`
	ProbationEndTimestamp *int64 `json:"probation_end_timestamp"`
	ContractEndTimestamp  int64  `json:"contract_end_timestamp"`
}

func (m *EmployeeManager) loadEmployee(employeeID uint) (*model.Employee, error) {
	var emp model.Employee
	if err := m.db.First(&emp, employeeID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, bizerr.InvalidParam("员工不存在")
		}
		return nil, err
	}
	return &emp, nil
}

func (m *EmployeeManager) maskIDCard(emp *model.Employee) string {
	plain, err := m.crypto.Decrypt(emp.IDCardEncrypted)
	if err != nil {
		return ""
	}
	return crypto.MaskIDCard(plain)
}

func (m *EmployeeManager) maskBankCard(emp *model.Employee) string {
	if emp.BankCardEncrypted == "" {
		return ""
	}
	plain, err := m.crypto.Decrypt(emp.BankCardEncrypted)
	if err != nil {
		return ""
	}
	return crypto.MaskBankCard(plain)
}

// Get 返回单员工完整字段（admin 用），敏感字段脱敏，明文走 GetSensitiveInfo。
func (m *EmployeeManager) Get(employeeID uint) (*EmployeeDetail, error) {
	emp, err := m.loadEmployee(employeeID)
	if err != nil {
		return nil, err
	}
	return &EmployeeDetail{
		EmployeeID: emp.ID, Username: emp.Username, RealName: emp.RealName,
		Department: emp.Department, Position: emp.Position, Mobile: emp.Mobile,
		Role: emp.Role, Status: emp.Status,
		IDCardMasked: m.maskIDCard(emp), BankCardMasked: m.maskBankCard(emp),
		OnboardingTimestamp: emp.OnboardingTimestamp,
		ProbationEndTimestamp: emp.ProbationEndTimestamp,
		ContractEndTimestamp: emp.ContractEndTimestamp, CreatedAt: emp.CreatedAt,
	}, nil
}

// MyProfile 返回当前登录员工自身的脱敏花名册子集。
func (m *EmployeeManager) MyProfile(userID uint) (*MyProfileData, error) {
	emp, err := m.loadEmployee(userID)
	if err != nil {
		return nil, err
	}
	return &MyProfileData{
		EmployeeID: emp.ID, RealName: emp.RealName, Department: emp.Department,
		Position: emp.Position, Mobile: emp.Mobile, Role: emp.Role, Status: emp.Status,
		IDCardMasked: m.maskIDCard(emp),
		OnboardingTimestamp: emp.OnboardingTimestamp,
		ProbationEndTimestamp: emp.ProbationEndTimestamp,
		ContractEndTimestamp: emp.ContractEndTimestamp,
	}, nil
}

type ContractWarningItem struct {
	EmployeeID           uint   `json:"employee_id"`
	RealName             string `json:"real_name"`
	ContractEndTimestamp int64  `json:"contract_end_timestamp"`
}

func (m *EmployeeManager) ContractWarningList() ([]ContractWarningItem, error) {
	deadline := time.Now().AddDate(0, 0, 30).Unix()
	now := time.Now().Unix()
	var rows []model.Employee
	err := m.db.Where("status = ? AND contract_end_timestamp <= ? AND contract_end_timestamp >= ?",
		model.StatusActive, deadline, now).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]ContractWarningItem, 0, len(rows))
	for _, e := range rows {
		out = append(out, ContractWarningItem{
			EmployeeID: e.ID, RealName: e.RealName, ContractEndTimestamp: e.ContractEndTimestamp,
		})
	}
	return out, nil
}
