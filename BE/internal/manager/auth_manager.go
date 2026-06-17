package manager

import (
	"context"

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

func (m *AuthManager) GetEmployee(userID uint) (*model.Employee, error) {
	var emp model.Employee
	if err := m.db.First(&emp, userID).Error; err != nil {
		return nil, bizerr.InvalidParam("用户不存在")
	}
	return &emp, nil
}
