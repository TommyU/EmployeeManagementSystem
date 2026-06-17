package controller

import (
	"context"

	"employmanagement/ems/internal/manager"
	bizerr "employmanagement/ems/internal/pkg/errors"
)

type AuthController struct {
	auth *manager.AuthManager
}

func NewAuthController(auth *manager.AuthManager) *AuthController {
	return &AuthController{auth: auth}
}

func (c *AuthController) Login(ctx context.Context, username, password string) (*manager.LoginResult, error) {
	return c.auth.Login(ctx, username, password)
}

type EmployeeController struct {
	emp  *manager.EmployeeManager
	auth *manager.AuthManager
}

func NewEmployeeController(emp *manager.EmployeeManager, auth *manager.AuthManager) *EmployeeController {
	return &EmployeeController{emp: emp, auth: auth}
}

func (c *EmployeeController) Create(in manager.CreateEmployeeInput) (uint, error) {
	return c.emp.Create(in)
}

func (c *EmployeeController) List(in manager.ListEmployeesInput) (int64, []manager.EmployeeListItem, error) {
	return c.emp.List(in)
}

func (c *EmployeeController) GetSensitiveInfo(operatorID, employeeID uint, password string) (*manager.SensitiveInfo, error) {
	if err := c.auth.VerifyPassword(operatorID, password); err != nil {
		return nil, err
	}
	return c.emp.GetSensitiveInfo(operatorID, employeeID, "CEO二次验密查看敏感信息")
}

func (c *EmployeeController) ContractWarningList() ([]manager.ContractWarningItem, error) {
	return c.emp.ContractWarningList()
}

type LeaveController struct {
	leave *manager.LeaveManager
}

func NewLeaveController(leave *manager.LeaveManager) *LeaveController {
	return &LeaveController{leave: leave}
}

func (c *LeaveController) Apply(in manager.ApplyLeaveInput) error {
	return c.leave.Apply(in)
}

func (c *LeaveController) Review(in manager.ReviewLeaveInput) error {
	return c.leave.Review(in)
}

func (c *LeaveController) GetBalance(employeeID uint) ([]manager.BalanceItem, error) {
	return c.leave.GetBalance(employeeID)
}

func (c *LeaveController) AdjustBalance(employeeID uint, leaveType string, days float64) error {
	return c.leave.AdjustBalance(employeeID, leaveType, days)
}

type PayrollController struct {
	payroll *manager.PayrollManager
	auth    *manager.AuthManager
}

func NewPayrollController(payroll *manager.PayrollManager, auth *manager.AuthManager) *PayrollController {
	return &PayrollController{payroll: payroll, auth: auth}
}

func (c *PayrollController) UpsertProfile(in manager.ProfileUpsertInput) error {
	return c.payroll.UpsertProfile(in)
}

func (c *PayrollController) GetProfile(employeeID uint) (*manager.ProfileData, error) {
	return c.payroll.GetProfile(employeeID)
}

func (c *PayrollController) CalculateSheet(yearMonth string, cfg manager.CalcConfig) (*manager.CalcSheetResult, error) {
	return c.payroll.CalculateSheet(yearMonth, cfg)
}

func (c *PayrollController) MyPayslip(userID uint, yearMonth, password string) (*manager.PayslipData, error) {
	if err := c.auth.VerifyPassword(userID, password); err != nil {
		return nil, err
	}
	return c.payroll.MyPayslip(userID, yearMonth)
}

func (c *PayrollController) ListSheets(yearMonth string, employeeID uint, page, pageSize int) (int64, []manager.SheetListItem, error) {
	return c.payroll.ListSheets(yearMonth, employeeID, page, pageSize)
}

type AssetController struct {
	asset *manager.AssetManager
}

func NewAssetController(asset *manager.AssetManager) *AssetController {
	return &AssetController{asset: asset}
}

func (c *AssetController) Create(in manager.CreateAssetInput) error {
	return c.asset.Create(in)
}

func (c *AssetController) Assign(in manager.AssignAssetInput) error {
	return c.asset.Assign(in)
}

func (c *AssetController) ReturnConfirm(assetNo string) error {
	return c.asset.ReturnConfirm(assetNo)
}

func HandleBizErr(err error) *bizerr.BizError {
	if be, ok := err.(*bizerr.BizError); ok {
		return be
	}
	return nil
}
