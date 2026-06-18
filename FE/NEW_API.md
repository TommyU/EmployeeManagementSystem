# EMS 补充接口约定（NEW_API）

> 本文记录前端实现所必需、但原 `EMS-FE.md` 未定义的接口。
> 约定与原文档完全一致：
> - http method：查询用 GET，非查询用 POST（不用 PUT/DELETE 等）
> - 参数走 query string（GET）或 request body（POST），不放进 path
> - request body：除 id 外字段非必填，空值不更新
> - 返回结构：`{ code: int, message: string, data: object }`，HTTP 200/400/500 均如此
> - 鉴权：Cookie `ems_session`（HttpOnly + Secure + SameSite=Lax）
> - 业务错误码沿用原文档 §业务错误码（0 成功 / 101-106 业务错误 / 1-100 系统底层）

---

## 1. 员工花名册补充

### 1.1 员工详情查询（admin）
原 `/employee/list` 仅返回列表摘要（脱敏）。详情页（编辑薪酬档案、查看完整字段）需要单员工完整信息。

- **Method**: POST
- **URL**: `/api/v1/employee/get`
- **权限**: admin
- **Request Body**:
```json
{ "employee_id": 3 }
```
- **Response Body**:（敏感字段仍脱敏，明文走 `/employee/get-sensitive-info`）
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "employee_id": 3,
    "username": "zhangsan",
    "real_name": "张三",
    "department": "R&D",
    "position": "BE engineer",
    "mobile": "13800138000",
    "role": "employee",
    "status": "active",
    "id_card_masked": "440305********XXXX",
    "bank_card_masked": "622202********0000",
    "onboarding_timestamp": 1781592686,
    "probation_end_timestamp": 1789368686,
    "contract_end_timestamp": 1876114286,
    "created_at": 1781592000
  }
}
```

### 1.2 我的个人信息（employee）
员工个人详情页展示自己的花名册信息。本人查看，脱敏即可，无需二次验密。

- **Method**: GET
- **URL**: `/api/v1/employee/my-profile`
- **权限**: employee（admin 也可调用，返回自身）
- **Response Body**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "employee_id": 3,
    "real_name": "张三",
    "department": "R&D",
    "position": "BE engineer",
    "mobile": "13800138000",
    "role": "employee",
    "status": "active",
    "id_card_masked": "440305********XXXX",
    "onboarding_timestamp": 1781592686,
    "probation_end_timestamp": 1789368686,
    "contract_end_timestamp": 1876114286
  }
}
```

---

## 2. 考勤与假期补充

### 2.1 我的请假申请记录（employee）
员工查看自己提交过的请假申请及审批状态。

- **Method**: GET
- **URL**: `/api/v1/leave/my-records`
- **权限**: employee
- **Request Query**: `?status=pending`（可选，筛选审批状态；不传返回全部）
- **Response Body**:
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "leave_record_id": 105,
      "leave_type": "sick",
      "start_timestamp": 1781658000,
      "end_timestamp": 1781674200,
      "duration_days": 0.5,
      "reason": "感冒发烧去医院",
      "status": "pending",
      "created_at": 1781657000
    }
  ]
}
```

### 2.2 待审批请假列表（admin）
CEO 审批 Inbox 的数据源。

- **Method**: GET
- **URL**: `/api/v1/leave/pending-list`
- **权限**: admin
- **Response Body**:
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "leave_record_id": 105,
      "employee_id": 3,
      "real_name": "张三",
      "department": "R&D",
      "leave_type": "sick",
      "start_timestamp": 1781658000,
      "end_timestamp": 1781674200,
      "duration_days": 0.5,
      "reason": "感冒发烧去医院",
      "created_at": 1781657000
    }
  ]
}
```
> 仅返回 `status='pending'` 的记录，按 `created_at` 倒序。

### 2.3 全员请假台账（admin，可选）
admin 查看历史所有请假记录（含已审批），用于审计/月度算薪对账。可选实现。

- **Method**: POST
- **URL**: `/api/v1/leave/list`
- **权限**: admin
- **Request Body**:
```json
{
  "employee_id": 3,
  "status": "approved",
  "leave_type": "annual",
  "page": 1,
  "page_size": 20
}
```
> 所有筛选字段可选。
- **Response Body**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total": 1,
    "list": [
      {
        "leave_record_id": 105,
        "employee_id": 3,
        "real_name": "张三",
        "leave_type": "sick",
        "start_timestamp": 1781658000,
        "end_timestamp": 1781674200,
        "duration_days": 0.5,
        "reason": "感冒发烧去医院",
        "status": "approved",
        "approver_id": 1,
        "created_at": 1781657000
      }
    ]
  }
}
```

---

## 3. 薪酬补充

### 3.1 工资单明细查询（admin）
`/payroll/sheet/list` 仅返回摘要。admin 点开单条需看完整明细（与 employee 的 `/my-payslip` 对应，但 admin 无需二次验密）。

- **Method**: POST
- **URL**: `/api/v1/payroll/sheet/detail`
- **权限**: admin
- **Request Body**:
```json
{ "employee_id": 3, "year_month": "2026-05" }
```
- **Response Body**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "employee_id": 3,
    "real_name": "张三",
    "year_month": "2026-05",
    "base_salary": 15000.00,
    "bonus": 2000.00,
    "leave_deduction": 0.00,
    "deductions_ss_hf": 1950.00,
    "tax": 320.00,
    "net_salary": 14730.00,
    "created_at": 1782000000
  }
}
```

---

## 4. 资产管理补充

### 4.1 资产列表查询（admin）
资产盘点页数据源。支持按状态/领用人筛选。

- **Method**: POST
- **URL**: `/api/v1/asset/list`
- **权限**: admin
- **Request Body**:
```json
{
  "status": "idle",
  "employee_id": 3,
  "page": 1,
  "page_size": 20
}
```
> 所有字段可选。
- **Response Body**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total": 1,
    "list": [
      {
        "asset_no": "EMS-MAC-005",
        "model": "MacBook Pro M3 Max 32G",
        "employee_id": 3,
        "real_name": "张三",
        "assigned_at": 1781592686,
        "status": "in_use",
        "created_at": 1781592000,
        "updated_at": 1781592686
      }
    ]
  }
}
```

### 4.2 我的资产列表（employee）
员工个人详情页查看自己名下资产。本人查看，无需验密。

- **Method**: GET
- **URL**: `/api/v1/asset/my-list`
- **权限**: employee（admin 也可调用，返回自身名下资产）
- **Response Body**:
```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "asset_no": "EMS-MAC-005",
      "model": "MacBook Pro M3 Max 32G",
      "assigned_at": 1781592686,
      "status": "in_use"
    }
  ]
}
```

### 4.3 资产详情/领用人变更前查询（admin，可选）
指派领用人时需选择员工，复用 `/employee/list` 即可，故本接口可选，暂不强制。

---

## 5. 接口汇总（补充部分）

| # | Method | URL | 权限 | 用途 |
|---|--------|-----|------|------|
| 18 | POST | `/api/v1/employee/get` | admin | 单员工详情（脱敏） |
| 19 | GET | `/api/v1/employee/my-profile` | employee | 我的个人信息 |
| 20 | GET | `/api/v1/leave/my-records` | employee | 我的请假申请记录 |
| 21 | GET | `/api/v1/leave/pending-list` | admin | 待审批请假列表 |
| 22 | POST | `/api/v1/leave/list` | admin | 全员请假台账（可选） |
| 23 | POST | `/api/v1/payroll/sheet/detail` | admin | 工资单明细 |
| 24 | POST | `/api/v1/asset/list` | admin | 资产列表查询 |
| 25 | GET | `/api/v1/asset/my-list` | employee | 我的资产列表 |

> 与原文档 §完整 API 清单（17 条）拼接后，共 25 条（其中 22 可选）。
> 标注"可选"的接口前端会以占位/降级方式处理，不影响核心流程。
