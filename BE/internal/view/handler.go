package view

import (
	"employmanagement/ems/internal/config"
	"employmanagement/ems/internal/controller"
	"employmanagement/ems/internal/manager"
	"employmanagement/ems/internal/middleware"
	bizerr "employmanagement/ems/internal/pkg/errors"
	"employmanagement/ems/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	cfg    *config.Config
	auth   *controller.AuthController
	emp    *controller.EmployeeController
	leave  *controller.LeaveController
	payroll *controller.PayrollController
	asset  *controller.AssetController
}

func NewHandler(
	cfg *config.Config,
	auth *controller.AuthController,
	emp *controller.EmployeeController,
	leave *controller.LeaveController,
	payroll *controller.PayrollController,
	asset *controller.AssetController,
) *Handler {
	return &Handler{cfg: cfg, auth: auth, emp: emp, leave: leave, payroll: payroll, asset: asset}
}

func RegisterRoutes(r *gin.Engine, cfg *config.Config, h *Handler, authMW gin.HandlerFunc, adminMW gin.HandlerFunc) {
	v1 := r.Group("/api/v1")
	v1.POST("/auth/login", h.Login)

	authed := v1.Group("", authMW)
	admin := authed.Group("", adminMW)

	authed.POST("/auth/change-password", h.ChangePassword)
	admin.POST("/auth/reset-password", h.ResetPassword)

	admin.POST("/employee/create", h.CreateEmployee)
	admin.POST("/employee/list", h.ListEmployees)
	admin.POST("/employee/get-sensitive-info", h.GetSensitiveInfo)
	admin.GET("/employee/contract-warning-list", h.ContractWarningList)
	admin.POST("/employee/get", h.GetEmployee)

	authed.GET("/employee/my-profile", h.MyProfile)

	authed.POST("/leave/balance/get", h.GetLeaveBalance)
	admin.POST("/leave/balance/adjust", h.AdjustLeaveBalance)
	authed.POST("/leave/apply", h.ApplyLeave)
	admin.POST("/leave/review", h.ReviewLeave)
	authed.GET("/leave/my-records", h.MyLeaveRecords)
	admin.GET("/leave/pending-list", h.LeavePendingList)
	admin.POST("/leave/list", h.ListLeaveLedger)

	admin.POST("/payroll/profile/upsert", h.UpsertPayrollProfile)
	admin.POST("/payroll/profile/get", h.GetPayrollProfile)
	admin.POST("/payroll/calculate-sheet", h.CalculateSheet)
	authed.POST("/payroll/my-payslip", h.MyPayslip)
	admin.POST("/payroll/sheet/list", h.ListPayrollSheets)
	admin.POST("/payroll/sheet/detail", h.PayrollSheetDetail)

	admin.POST("/asset/create", h.CreateAsset)
	admin.POST("/asset/assign", h.AssignAsset)
	admin.POST("/asset/return-confirm", h.ReturnConfirmAsset)
	admin.POST("/asset/list", h.ListAssets)
	authed.GET("/asset/my-list", h.MyAssets)
}

func (h *Handler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	result, err := h.auth.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		writeErr(c, err)
		return
	}
	middleware.SetSessionCookie(c, h.cfg, result.Token)
	response.OK(c, gin.H{"role": result.Role, "real_name": result.RealName})
}

func (h *Handler) ChangePassword(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	if err := h.auth.ChangePassword(sess.UserID, req.OldPassword, req.NewPassword); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var req struct {
		EmployeeID uint   `json:"employee_id"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	if req.EmployeeID == 0 {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	if err := h.auth.ResetPassword(req.EmployeeID, req.NewPassword); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) CreateEmployee(c *gin.Context) {
	var req manager.CreateEmployeeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	id, err := h.emp.Create(req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, gin.H{"employee_id": id})
}

func (h *Handler) ListEmployees(c *gin.Context) {
	var req manager.ListEmployeesInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	total, list, err := h.emp.List(req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, gin.H{"total": total, "list": list})
}

func (h *Handler) GetSensitiveInfo(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		EmployeeID      uint   `json:"employee_id"`
		SecurePassword  string `json:"secure_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	data, err := h.emp.GetSensitiveInfo(sess.UserID, req.EmployeeID, req.SecurePassword)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) ContractWarningList(c *gin.Context) {
	list, err := h.emp.ContractWarningList()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) GetEmployee(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		EmployeeID uint `json:"employee_id"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.EmployeeID == 0 {
		req.EmployeeID = sess.UserID
	}
	data, err := h.emp.Get(req.EmployeeID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) MyProfile(c *gin.Context) {
	sess := middleware.GetSession(c)
	data, err := h.emp.MyProfile(sess.UserID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) GetLeaveBalance(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		EmployeeID uint `json:"employee_id"`
	}
	_ = c.ShouldBindJSON(&req)
	targetID := req.EmployeeID
	if sess.Role != "admin" || targetID == 0 {
		targetID = sess.UserID
	}
	balances, err := h.leave.GetBalance(targetID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, gin.H{"employee_id": targetID, "balances": balances})
}

func (h *Handler) AdjustLeaveBalance(c *gin.Context) {
	var req struct {
		EmployeeID  uint    `json:"employee_id"`
		LeaveType   string  `json:"leave_type"`
		BalanceDays float64 `json:"balance_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	if err := h.leave.AdjustBalance(req.EmployeeID, req.LeaveType, req.BalanceDays); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) ApplyLeave(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		LeaveType      string  `json:"leave_type"`
		StartTimestamp int64   `json:"start_timestamp"`
		EndTimestamp   int64   `json:"end_timestamp"`
		DurationDays   float64 `json:"duration_days"`
		Reason         string  `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	err := h.leave.Apply(manager.ApplyLeaveInput{
		EmployeeID: sess.UserID, LeaveType: req.LeaveType,
		StartTimestamp: req.StartTimestamp, EndTimestamp: req.EndTimestamp,
		DurationDays: req.DurationDays, Reason: req.Reason,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) ReviewLeave(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		LeaveRecordID uint   `json:"leave_record_id"`
		Status        string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	err := h.leave.Review(manager.ReviewLeaveInput{
		LeaveRecordID: req.LeaveRecordID, Status: req.Status, ApproverID: sess.UserID,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) MyLeaveRecords(c *gin.Context) {
	sess := middleware.GetSession(c)
	status := c.Query("status")
	list, err := h.leave.MyRecords(sess.UserID, status)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, list)
}

func (h *Handler) LeavePendingList(c *gin.Context) {
	list, err := h.leave.PendingList()
	if err != nil {
		response.InternalError(c)
		return
	}
	response.OK(c, list)
}

func (h *Handler) ListLeaveLedger(c *gin.Context) {
	var req manager.ListLeaveInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	total, list, err := h.leave.List(req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, gin.H{"total": total, "list": list})
}

func (h *Handler) UpsertPayrollProfile(c *gin.Context) {
	var req struct {
		EmployeeID              uint     `json:"employee_id"`
		BaseSalary              *float64 `json:"base_salary"`
		Bonus                   *float64 `json:"bonus"`
		DeductionChildEdu       *int     `json:"deduction_child_edu"`
		DeductionElderlySupport *int     `json:"deduction_elderly_support"`
		HousingFundBase         *float64 `json:"housing_fund_base"`
		SocialSecurityBase      *float64 `json:"social_security_base"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	err := h.payroll.UpsertProfile(manager.ProfileUpsertInput{
		EmployeeID: req.EmployeeID, BaseSalary: req.BaseSalary, Bonus: req.Bonus,
		DeductionChildEdu: req.DeductionChildEdu, DeductionElderlySupport: req.DeductionElderlySupport,
		HousingFundBase: req.HousingFundBase, SocialSecurityBase: req.SocialSecurityBase,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) GetPayrollProfile(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		EmployeeID uint `json:"employee_id"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.EmployeeID == 0 {
		req.EmployeeID = sess.UserID
	}
	data, err := h.payroll.GetProfile(req.EmployeeID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) CalculateSheet(c *gin.Context) {
	var req struct {
		YearMonth string `json:"year_month"`
		Config    struct {
			SSRatePersonal float64 `json:"ss_rate_personal"`
			HFRatePersonal float64 `json:"hf_rate_personal"`
		} `json:"config"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	result, err := h.payroll.CalculateSheet(req.YearMonth, manager.CalcConfig{
		SSRatePersonal: req.Config.SSRatePersonal,
		HFRatePersonal: req.Config.HFRatePersonal,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, result)
}

func (h *Handler) MyPayslip(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		YearMonth       string `json:"year_month"`
		SecurePassword  string `json:"secure_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	data, err := h.payroll.MyPayslip(sess.UserID, req.YearMonth, req.SecurePassword)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) ListPayrollSheets(c *gin.Context) {
	var req struct {
		YearMonth  string `json:"year_month"`
		EmployeeID uint   `json:"employee_id"`
		Page       int    `json:"page"`
		PageSize   int    `json:"page_size"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	total, list, err := h.payroll.ListSheets(req.YearMonth, req.EmployeeID, req.Page, req.PageSize)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, gin.H{"total": total, "list": list})
}

func (h *Handler) PayrollSheetDetail(c *gin.Context) {
	sess := middleware.GetSession(c)
	var req struct {
		EmployeeID uint   `json:"employee_id"`
		YearMonth  string `json:"year_month"`
	}
	_ = c.ShouldBindJSON(&req)
	if req.EmployeeID == 0 {
		req.EmployeeID = sess.UserID
	}
	data, err := h.payroll.SheetDetail(req.EmployeeID, req.YearMonth)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, data)
}

func (h *Handler) CreateAsset(c *gin.Context) {
	var req manager.CreateAssetInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	if err := h.asset.Create(req); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) AssignAsset(c *gin.Context) {
	var req manager.AssignAssetInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	if err := h.asset.Assign(req); err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, nil)
}

func (h *Handler) ReturnConfirmAsset(c *gin.Context) {
	var req struct {
		AssetNo string `json:"asset_no"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	if err := h.asset.ReturnConfirm(req.AssetNo); err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "设备已成功回收并转为闲置状态", "data": nil})
}

func (h *Handler) ListAssets(c *gin.Context) {
	var req manager.ListAssetInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, bizerr.CodeInvalidParam, "参数错误")
		return
	}
	total, list, err := h.asset.List(req)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, gin.H{"total": total, "list": list})
}

func (h *Handler) MyAssets(c *gin.Context) {
	sess := middleware.GetSession(c)
	list, err := h.asset.MyList(sess.UserID)
	if err != nil {
		writeErr(c, err)
		return
	}
	response.OK(c, list)
}

func writeErr(c *gin.Context, err error) {
	if be, ok := err.(*bizerr.BizError); ok {
		response.BizFail(c, be)
		return
	}
	response.InternalError(c)
}
