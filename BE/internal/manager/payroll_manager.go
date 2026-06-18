package manager

import (
	"encoding/json"
	"fmt"
	"time"

	"employmanagement/ems/internal/model"
	"employmanagement/ems/internal/pkg/crypto"
	bizerr "employmanagement/ems/internal/pkg/errors"

	"gorm.io/gorm"
)

const (
	defaultSSRate = 0.103
	defaultHFRate = 0.05
	payrollDays   = 21.75
)

type PayrollManager struct {
	db     *gorm.DB
	crypto *crypto.Service
	leave  *LeaveManager
}

func NewPayrollManager(db *gorm.DB, cryptoSvc *crypto.Service, leaveMgr *LeaveManager) *PayrollManager {
	return &PayrollManager{db: db, crypto: cryptoSvc, leave: leaveMgr}
}

type ProfileUpsertInput struct {
	EmployeeID              uint
	BaseSalary              *float64
	Bonus                   *float64
	DeductionChildEdu       *int
	DeductionElderlySupport *int
	HousingFundBase         *float64
	SocialSecurityBase      *float64
}

type ProfileData struct {
	EmployeeID              uint    `json:"employee_id"`
	BaseSalary              float64 `json:"base_salary"`
	Bonus                   float64 `json:"bonus"`
	DeductionChildEdu       int     `json:"deduction_child_edu"`
	DeductionElderlySupport int     `json:"deduction_elderly_support"`
	HousingFundBase         float64 `json:"housing_fund_base"`
	SocialSecurityBase      float64 `json:"social_security_base"`
}

type CalcConfig struct {
	SSRatePersonal float64 `json:"ss_rate_personal"`
	HFRatePersonal float64 `json:"hf_rate_personal"`
}

type CalcSheetResult struct {
	YearMonth      string `json:"year_month"`
	ProcessedCount int    `json:"processed_count"`
	FailedCount    int    `json:"failed_count"`
}

type PayslipData struct {
	YearMonth      string  `json:"year_month"`
	BaseSalary     float64 `json:"base_salary"`
	Bonus          float64 `json:"bonus"`
	DeductionsSSHF float64 `json:"deductions_ss_hf"`
	Tax            float64 `json:"tax"`
	NetSalary      float64 `json:"net_salary"`
}

type SheetListItem struct {
	EmployeeID uint    `json:"employee_id"`
	RealName   string  `json:"real_name"`
	YearMonth  string  `json:"year_month"`
	NetSalary  float64 `json:"net_salary"`
	CreatedAt  int64   `json:"created_at"`
}

type configSnapshot struct {
	SSRatePersonal          float64 `json:"ss_rate_personal"`
	HFRatePersonal          float64 `json:"hf_rate_personal"`
	SocialSecurityBase      float64 `json:"social_security_base"`
	HousingFundBase         float64 `json:"housing_fund_base"`
	CumulativeTaxableIncome float64 `json:"cumulative_taxable_income"`
	CumulativeTaxPaid       float64 `json:"cumulative_tax_paid"`
	SpecialDeductionsMonthly float64 `json:"special_deductions_monthly"`
	LeaveDeduction          float64 `json:"leave_deduction"`
	Gross                   float64 `json:"gross"`
	ProrationFactor         float64 `json:"proration_factor"`
}

func (m *PayrollManager) UpsertProfile(in ProfileUpsertInput) error {
	if in.EmployeeID == 0 {
		return bizerr.InvalidParam("employee_id 必填")
	}
	var emp model.Employee
	if err := m.db.First(&emp, in.EmployeeID).Error; err != nil {
		return bizerr.InvalidParam("员工不存在")
	}
	var prof model.PayrollProfile
	err := m.db.First(&prof, in.EmployeeID).Error
	isNew := err == gorm.ErrRecordNotFound
	if err != nil && !isNew {
		return err
	}
	if isNew {
		if in.BaseSalary == nil {
			return bizerr.InvalidParam("首次创建薪酬档案需填写 base_salary")
		}
		enc, err := m.crypto.EncryptFloat(*in.BaseSalary)
		if err != nil {
			return err
		}
		prof = model.PayrollProfile{EmployeeID: in.EmployeeID, BaseSalaryEncrypted: enc}
	}
	if in.BaseSalary != nil {
		enc, err := m.crypto.EncryptFloat(*in.BaseSalary)
		if err != nil {
			return err
		}
		prof.BaseSalaryEncrypted = enc
	}
	if in.Bonus != nil {
		enc, err := m.crypto.EncryptFloat(*in.Bonus)
		if err != nil {
			return err
		}
		prof.BonusEncrypted = enc
	}
	if in.DeductionChildEdu != nil {
		prof.DeductionChildEdu = *in.DeductionChildEdu
	}
	if in.DeductionElderlySupport != nil {
		prof.DeductionElderlySupport = *in.DeductionElderlySupport
	}
	if in.HousingFundBase != nil {
		prof.HousingFundBase = *in.HousingFundBase
	}
	if in.SocialSecurityBase != nil {
		prof.SocialSecurityBase = *in.SocialSecurityBase
	}
	prof.TouchUpdatedAt()
	if isNew {
		return m.db.Create(&prof).Error
	}
	return m.db.Save(&prof).Error
}

func (m *PayrollManager) GetProfile(employeeID uint) (*ProfileData, error) {
	prof, err := m.loadProfile(employeeID)
	if err != nil {
		return nil, err
	}
	return m.profileToData(prof)
}

func (m *PayrollManager) loadProfile(employeeID uint) (*model.PayrollProfile, error) {
	var prof model.PayrollProfile
	if err := m.db.First(&prof, employeeID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, bizerr.New(bizerr.CodeNoPayroll, fmt.Sprintf("算薪终止：员工[%d]未配置基本薪酬档案，请先前往花名册完善。", employeeID))
		}
		return nil, err
	}
	return &prof, nil
}

func (m *PayrollManager) profileToData(prof *model.PayrollProfile) (*ProfileData, error) {
	base, err := m.crypto.DecryptFloat(prof.BaseSalaryEncrypted)
	if err != nil {
		return nil, err
	}
	bonus := 0.0
	if prof.BonusEncrypted != "" {
		bonus, err = m.crypto.DecryptFloat(prof.BonusEncrypted)
		if err != nil {
			return nil, err
		}
	}
	return &ProfileData{
		EmployeeID: prof.EmployeeID, BaseSalary: base, Bonus: bonus,
		DeductionChildEdu: prof.DeductionChildEdu, DeductionElderlySupport: prof.DeductionElderlySupport,
		HousingFundBase: prof.HousingFundBase, SocialSecurityBase: prof.SocialSecurityBase,
	}, nil
}

func (m *PayrollManager) CalculateSheet(yearMonth string, cfg CalcConfig) (*CalcSheetResult, error) {
	if _, err := time.Parse("2006-01", yearMonth); err != nil {
		return nil, bizerr.InvalidParam("year_month 格式应为 YYYY-MM")
	}
	ssRate, hfRate := cfg.SSRatePersonal, cfg.HFRatePersonal
	if ssRate == 0 {
		ssRate = defaultSSRate
	}
	if hfRate == 0 {
		hfRate = defaultHFRate
	}
	var employees []model.Employee
	if err := m.db.Where("status = ?", model.StatusActive).Find(&employees).Error; err != nil {
		return nil, err
	}
	processed, failed := 0, 0
	for _, emp := range employees {
		// 入职日期晚于计薪月末：本月尚未入职，跳过。
		employed, err := employedInMonth(emp.OnboardingTimestamp, yearMonth)
		if err != nil {
			return nil, err
		}
		if !employed {
			failed++
			continue
		}
		if err := m.calcOneEmployee(emp, yearMonth, ssRate, hfRate); err != nil {
			// 未配置薪酬档案的员工跳过，计入失败数，不中断整批算薪。
			if be, ok := err.(*bizerr.BizError); ok && be.Code == bizerr.CodeNoPayroll {
				failed++
				continue
			}
			return nil, err
		}
		processed++
	}
	return &CalcSheetResult{YearMonth: yearMonth, ProcessedCount: processed, FailedCount: failed}, nil
}

func (m *PayrollManager) calcOneEmployee(emp model.Employee, yearMonth string, ssRate, hfRate float64) error {
	prof, err := m.loadProfile(emp.ID)
	if err != nil {
		if _, ok := err.(*bizerr.BizError); ok {
			var e model.Employee
			_ = m.db.First(&e, emp.ID)
			return bizerr.New(bizerr.CodeNoPayroll,
				fmt.Sprintf("员工[%s]未配置基本薪酬档案，请先前往花名册完善。", e.RealName))
		}
		return err
	}
	data, err := m.profileToData(prof)
	if err != nil {
		return err
	}
	// 仅病假扣薪；年假、调休为带薪假，不扣减。
	leaveDays, err := m.leave.ApprovedDeductibleLeaveDaysInMonth(emp.ID, yearMonth)
	if err != nil {
		return err
	}
	// 入职当月按在职工作日 / 21.75 折算基本工资；整月在职则不折算。
	proration := hireProrationFactor(emp.OnboardingTimestamp, yearMonth)
	proratedBase := data.BaseSalary * proration
	leaveDed := leaveDays * (data.BaseSalary / payrollDays)
	gross := proratedBase + data.Bonus - leaveDed
	ssDed := data.SocialSecurityBase * ssRate
	hfDed := data.HousingFundBase * hfRate
	special := float64(data.DeductionChildEdu + data.DeductionElderlySupport)

	monthNum, err := parseMonthNum(yearMonth)
	if err != nil {
		return err
	}
	year := yearMonth[:4]

	cumTaxable, priorTaxPaid, err := m.priorCumulative(emp.ID, year, yearMonth, monthNum, special, ssRate, hfRate)
	if err != nil {
		return err
	}
	monthTaxable := gross - ssDed - hfDed - 5000 - special
	cumTaxable += monthTaxable
	cumTax := calcCumulativeTax(cumTaxable)
	monthTax := cumTax - priorTaxPaid
	if monthTax < 0 {
		monthTax = 0
	}
	net := gross - ssDed - hfDed - monthTax
	dedSSHF := ssDed + hfDed

	snap := configSnapshot{
		SSRatePersonal: ssRate, HFRatePersonal: hfRate,
		SocialSecurityBase: data.SocialSecurityBase, HousingFundBase: data.HousingFundBase,
		CumulativeTaxableIncome: cumTaxable, CumulativeTaxPaid: priorTaxPaid + monthTax,
		SpecialDeductionsMonthly: special, LeaveDeduction: leaveDed, Gross: gross,
		ProrationFactor: proration,
	}
	snapJSON, _ := json.Marshal(snap)
	now := time.Now().Unix()

	sheet, err := m.buildSheet(emp.ID, yearMonth, proratedBase, data.Bonus, leaveDed, dedSSHF, monthTax, net, string(snapJSON), now)
	if err != nil {
		return err
	}
	return m.upsertSheet(sheet)
}

func (m *PayrollManager) priorCumulative(empID uint, year, targetMonth string, monthNum int, special, ssRate, hfRate float64) (float64, float64, error) {
	var sheets []model.PayrollSheet
	err := m.db.Where("employee_id = ? AND year_month LIKE ?", empID, year+"-%").
		Order("year_month ASC").Find(&sheets).Error
	if err != nil {
		return 0, 0, err
	}
	var cumTaxable, priorTax float64
	for _, s := range sheets {
		if s.YearMonth >= targetMonth {
			continue
		}
		var snap configSnapshot
		if err := json.Unmarshal([]byte(s.ConfigSnapshot), &snap); err != nil {
			return 0, 0, err
		}
		cumTaxable = snap.CumulativeTaxableIncome
		tax, err := m.crypto.DecryptFloat(s.TaxEncrypted)
		if err != nil {
			return 0, 0, err
		}
		priorTax += tax
	}
	_ = monthNum
	_ = special
	_ = ssRate
	_ = hfRate
	return cumTaxable, priorTax, nil
}

func parseMonthNum(yearMonth string) (int, error) {
	t, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return 0, bizerr.InvalidParam("year_month 格式应为 YYYY-MM")
	}
	return int(t.Month()), nil
}

// employedInMonth 判断员工在指定计薪月是否已入职（入职时间早于月末）。
func employedInMonth(onboardingTs int64, yearMonth string) (bool, error) {
	_, monthEnd, err := monthRange(yearMonth)
	if err != nil {
		return false, err
	}
	return onboardingTs < monthEnd, nil
}

// hireProrationFactor 根据入职日期计算当月基本工资折算系数：
//   - 整月在职（入职不晚于月初）：1.0
//   - 月中入职：当月在职工作日数 / 21.75（封顶 1.0，避免因月份工作日偏多而超付）
func hireProrationFactor(onboardingTs int64, yearMonth string) float64 {
	monthStart, monthEnd, err := monthRange(yearMonth)
	if err != nil {
		return 1.0
	}
	if onboardingTs <= monthStart {
		return 1.0
	}
	if onboardingTs >= monthEnd {
		return 0.0
	}
	wd := weekdaysInRange(onboardingTs, monthEnd)
	factor := float64(wd) / payrollDays
	if factor > 1.0 {
		factor = 1.0
	}
	return factor
}

// weekdaysInRange 统计 [startUnix, endUnix)（按 UTC 自然日对齐）内的周一至周五天数。
func weekdaysInRange(startUnix, endUnix int64) int {
	start := time.Unix(startUnix, 0).UTC()
	end := time.Unix(endUnix, 0).UTC()
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	if !end.After(start) {
		return 0
	}
	count := 0
	for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
		wd := d.Weekday()
		if wd != time.Saturday && wd != time.Sunday {
			count++
		}
	}
	return count
}

func calcCumulativeTax(cumTaxable float64) float64 {
	if cumTaxable <= 0 {
		return 0
	}
	brackets := []struct {
		limit float64
		rate  float64
		quick float64
	}{
		{36000, 0.03, 0},
		{144000, 0.10, 2520},
		{300000, 0.20, 16920},
		{420000, 0.25, 31920},
		{660000, 0.30, 52920},
		{960000, 0.35, 85920},
		{1e18, 0.45, 181920},
	}
	for _, b := range brackets {
		if cumTaxable <= b.limit {
			return cumTaxable*b.rate - b.quick
		}
	}
	return 0
}

func (m *PayrollManager) buildSheet(empID uint, ym string, base, bonus, leaveDed, dedSSHF, tax, net float64, snap string, now int64) (*model.PayrollSheet, error) {
	baseEnc, err := m.crypto.EncryptFloat(base)
	if err != nil {
		return nil, err
	}
	bonusEnc, err := m.crypto.EncryptFloat(bonus)
	if err != nil {
		return nil, err
	}
	leaveEnc, err := m.crypto.EncryptFloat(leaveDed)
	if err != nil {
		return nil, err
	}
	dedEnc, err := m.crypto.EncryptFloat(dedSSHF)
	if err != nil {
		return nil, err
	}
	taxEnc, err := m.crypto.EncryptFloat(tax)
	if err != nil {
		return nil, err
	}
	netEnc, err := m.crypto.EncryptFloat(net)
	if err != nil {
		return nil, err
	}
	return &model.PayrollSheet{
		EmployeeID: empID, YearMonth: ym, BaseSalaryEncrypted: baseEnc,
		BonusEncrypted: bonusEnc, LeaveDeductionEncrypted: leaveEnc,
		DeductionsSSHFEncrypted: dedEnc, TaxEncrypted: taxEnc,
		NetSalaryEncrypted: netEnc, ConfigSnapshot: snap, CreatedAt: now,
	}, nil
}

func (m *PayrollManager) upsertSheet(sheet *model.PayrollSheet) error {
	var existing model.PayrollSheet
	err := m.db.Where("employee_id = ? AND year_month = ?", sheet.EmployeeID, sheet.YearMonth).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return m.db.Create(sheet).Error
	}
	if err != nil {
		return err
	}
	sheet.ID = existing.ID
	return m.db.Save(sheet).Error
}

func (m *PayrollManager) MyPayslip(userID uint, yearMonth string) (*PayslipData, error) {
	var sheet model.PayrollSheet
	err := m.db.Where("employee_id = ? AND year_month = ?", userID, yearMonth).First(&sheet).Error
	if err == gorm.ErrRecordNotFound {
		return nil, bizerr.New(bizerr.CodeNoPayslip, "指定月份工资单不存在")
	}
	if err != nil {
		return nil, err
	}
	return m.sheetToPayslip(&sheet, yearMonth)
}

func (m *PayrollManager) sheetToPayslip(sheet *model.PayrollSheet, yearMonth string) (*PayslipData, error) {
	base, err := m.crypto.DecryptFloat(sheet.BaseSalaryEncrypted)
	if err != nil {
		return nil, err
	}
	bonus := 0.0
	if sheet.BonusEncrypted != "" {
		bonus, _ = m.crypto.DecryptFloat(sheet.BonusEncrypted)
	}
	ded, err := m.crypto.DecryptFloat(sheet.DeductionsSSHFEncrypted)
	if err != nil {
		return nil, err
	}
	tax, err := m.crypto.DecryptFloat(sheet.TaxEncrypted)
	if err != nil {
		return nil, err
	}
	net, err := m.crypto.DecryptFloat(sheet.NetSalaryEncrypted)
	if err != nil {
		return nil, err
	}
	return &PayslipData{
		YearMonth: yearMonth, BaseSalary: base, Bonus: bonus,
		DeductionsSSHF: ded, Tax: tax, NetSalary: net,
	}, nil
}

// SheetDetailData 是 admin 视角的单员工单月工资单完整明细，无需二次验密。
type SheetDetailData struct {
	EmployeeID    uint    `json:"employee_id"`
	RealName      string  `json:"real_name"`
	YearMonth     string  `json:"year_month"`
	BaseSalary    float64 `json:"base_salary"`
	Bonus         float64 `json:"bonus"`
	LeaveDeduction float64 `json:"leave_deduction"`
	DeductionsSSHF float64 `json:"deductions_ss_hf"`
	Tax           float64 `json:"tax"`
	NetSalary     float64 `json:"net_salary"`
	CreatedAt     int64   `json:"created_at"`
}

// SheetDetail 返回指定员工指定月份的工资单完整明细，无记录返回 code:103。
func (m *PayrollManager) SheetDetail(employeeID uint, yearMonth string) (*SheetDetailData, error) {
	var sheet model.PayrollSheet
	err := m.db.Where("employee_id = ? AND year_month = ?", employeeID, yearMonth).First(&sheet).Error
	if err == gorm.ErrRecordNotFound {
		return nil, bizerr.New(bizerr.CodeNoPayslip, "指定月份工资单不存在")
	}
	if err != nil {
		return nil, err
	}
	var emp model.Employee
	_ = m.db.First(&emp, employeeID)
	base, err := m.crypto.DecryptFloat(sheet.BaseSalaryEncrypted)
	if err != nil {
		return nil, err
	}
	bonus := 0.0
	if sheet.BonusEncrypted != "" {
		bonus, _ = m.crypto.DecryptFloat(sheet.BonusEncrypted)
	}
	leaveDed := 0.0
	if sheet.LeaveDeductionEncrypted != "" {
		leaveDed, _ = m.crypto.DecryptFloat(sheet.LeaveDeductionEncrypted)
	}
	ded, err := m.crypto.DecryptFloat(sheet.DeductionsSSHFEncrypted)
	if err != nil {
		return nil, err
	}
	tax, err := m.crypto.DecryptFloat(sheet.TaxEncrypted)
	if err != nil {
		return nil, err
	}
	net, err := m.crypto.DecryptFloat(sheet.NetSalaryEncrypted)
	if err != nil {
		return nil, err
	}
	return &SheetDetailData{
		EmployeeID: sheet.EmployeeID, RealName: emp.RealName, YearMonth: sheet.YearMonth,
		BaseSalary: base, Bonus: bonus, LeaveDeduction: leaveDed,
		DeductionsSSHF: ded, Tax: tax, NetSalary: net, CreatedAt: sheet.CreatedAt,
	}, nil
}

func (m *PayrollManager) ListSheets(yearMonth string, employeeID uint, page, pageSize int) (int64, []SheetListItem, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	q := m.db.Model(&model.PayrollSheet{})
	if yearMonth != "" {
		q = q.Where("year_month = ?", yearMonth)
	}
	if employeeID > 0 {
		q = q.Where("employee_id = ?", employeeID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	var sheets []model.PayrollSheet
	if err := q.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&sheets).Error; err != nil {
		return 0, nil, err
	}
	list := make([]SheetListItem, 0, len(sheets))
	for _, s := range sheets {
		var emp model.Employee
		_ = m.db.First(&emp, s.EmployeeID)
		net, _ := m.crypto.DecryptFloat(s.NetSalaryEncrypted)
		list = append(list, SheetListItem{
			EmployeeID: s.EmployeeID, RealName: emp.RealName,
			YearMonth: s.YearMonth, NetSalary: net, CreatedAt: s.CreatedAt,
		})
	}
	return total, list, nil
}
