package manager

import (
	"context"
	"fmt"

	"employmanagement/ems/internal/model"
	"employmanagement/ems/internal/pkg/crypto"
	bizerr "employmanagement/ems/internal/pkg/errors"
	"employmanagement/ems/internal/pkg/session"

	"gorm.io/gorm"
)

type AuthManager struct {
	db      *gorm.DB
	sess    *session.Store
	crypto  *crypto.Service
}

func NewAuthManager(db *gorm.DB, sess *session.Store, cryptoSvc *crypto.Service) *AuthManager {
	return &AuthManager{db: db, sess: sess, crypto: cryptoSvc}
}

type LoginResult struct {
	Token    string
	Role     string
	RealName string
}

func (m *AuthManager) Login(ctx context.Context, username, password string) (*LoginResult, error) {
	var emp model.Employee
	if err := m.db.Where("username = ?", username).First(&emp).Error; err != nil {
		return nil, bizerr.InvalidParam("用户名或密码错误")
	}
	if !crypto.CheckPassword(emp.PasswordHash, password) {
		return nil, bizerr.InvalidParam("用户名或密码错误")
	}
	token, err := m.sess.Create(ctx, session.Info{UserID: emp.ID, Role: emp.Role})
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, Role: emp.Role, RealName: emp.RealName}, nil
}

func (m *AuthManager) VerifyPassword(userID uint, password string) error {
	var emp model.Employee
	if err := m.db.First(&emp, userID).Error; err != nil {
		return bizerr.InvalidParam("用户不存在")
	}
	if !crypto.CheckPassword(emp.PasswordHash, password) {
		return bizerr.New(bizerr.CodeSecurePass, "二次验密失败")
	}
	return nil
}

const minPasswordLen = 6

// validatePasswordStrength 做极简强度校验：非空、长度达标、含字母与数字。
func validatePasswordStrength(password string) error {
	if len(password) < minPasswordLen {
		return bizerr.InvalidParam(fmt.Sprintf("密码长度至少 %d 位", minPasswordLen))
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			hasLetter = true
		case r >= '0' && r <= '9':
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return bizerr.InvalidParam("密码需同时包含字母与数字")
	}
	return nil
}

// ChangePassword 修改当前登录用户自己的密码：校验旧密码 → 写入新密码哈希。
func (m *AuthManager) ChangePassword(userID uint, oldPassword, newPassword string) error {
	if err := validatePasswordStrength(newPassword); err != nil {
		return err
	}
	var emp model.Employee
	if err := m.db.First(&emp, userID).Error; err != nil {
		return bizerr.InvalidParam("用户不存在")
	}
	if !crypto.CheckPassword(emp.PasswordHash, oldPassword) {
		return bizerr.InvalidParam("原密码错误")
	}
	if crypto.CheckPassword(emp.PasswordHash, newPassword) {
		return bizerr.InvalidParam("新密码不能与原密码相同")
	}
	hash, err := crypto.HashPassword(newPassword)
	if err != nil {
		return err
	}
	emp.PasswordHash = hash
	return m.db.Save(&emp).Error
}

// ResetPassword 管理员重置目标员工密码（员工忘记时使用）：无需旧密码。
func (m *AuthManager) ResetPassword(employeeID uint, newPassword string) error {
	if err := validatePasswordStrength(newPassword); err != nil {
		return err
	}
	var emp model.Employee
	if err := m.db.First(&emp, employeeID).Error; err != nil {
		return bizerr.InvalidParam("员工不存在")
	}
	hash, err := crypto.HashPassword(newPassword)
	if err != nil {
		return err
	}
	emp.PasswordHash = hash
	return m.db.Save(&emp).Error
}

func (m *AuthManager) GetEmployee(userID uint) (*model.Employee, error) {
	var emp model.Employee
	if err := m.db.First(&emp, userID).Error; err != nil {
		return nil, bizerr.InvalidParam("用户不存在")
	}
	return &emp, nil
}
