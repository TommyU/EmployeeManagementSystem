# EMS 后端规格增量说明 (UPDATE.MD)

> 基于 V1.2.0 Schema 与初版 API 文档，对用户 Review 确认项的增量更新。  
> 实现时以 **原 Schema + 本文档** 为准。

---

## 1. 配置与环境

### 1.1 应用环境 `env`

| 值 | 说明 |
|----|------|
| `debug` | 本地开发：`Set-Cookie` **不带** `Secure`，HTTP 下可正常写入 Session |
| `live` | 生产：`Set-Cookie` 带 `HttpOnly; Secure; SameSite=Lax` |

配置文件示例（`config.yaml` 或环境变量均可）：

```yaml
env: debug          # debug | live
server:
  addr: ":8080"
database:
  path: "./data/ems.db"
redis:
  addr: "127.0.0.1:6379"
  db: 0
crypto:
  aes_key: "<32-byte-hex-or-base64>"   # AES-256-GCM 密钥
session:
  cookie_name: "ems_session"
  ttl_seconds: 86400
```

### 1.2 ORM

- **GORM** + **github.com/glebarez/sqlite**（纯 Go SQLite driver，无 CGO 依赖）

### 1.3 初始超级管理员（种子数据）

服务首次启动 migration 完成后，若不存在 `username=admin` 则自动插入：

| 字段 | 值 |
|------|-----|
| username | `admin` |
| password | `ems!123`（bcrypt 哈希存储） |
| real_name | `系统管理员` |
| mobile | `10000000000`（占位，可后续修改） |
| role | `admin` |
| status | `active` |
| department | `管理层` |
| position | `CEO` |
| id_card_encrypted | 占位加密值（种子流程生成） |
| onboarding_timestamp | 启动日 Unix 秒 |
| contract_end_timestamp | 启动日 + 3 年 |

---

## 2. 数据库 Schema 增量

以下 DDL 在 V1.2.0 四张核心表基础上 **追加/变更**。

### 2.1 `employees` 表 — 新增部门、岗位

```sql
ALTER TABLE employees ADD COLUMN department VARCHAR(50);
ALTER TABLE employees ADD COLUMN position VARCHAR(50);
```

> 新库可直接在建表语句中加入这两列；已有库用 ALTER。

**完整建表片段（employees 相关字段补充）：**

```sql
CREATE TABLE employees (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    real_name VARCHAR(50) NOT NULL,
    mobile VARCHAR(20) UNIQUE NOT NULL,
    id_card_encrypted TEXT NOT NULL,
    bank_card_encrypted TEXT,
    role VARCHAR(20) DEFAULT 'employee',
    status VARCHAR(20) DEFAULT 'active',
    department VARCHAR(50),                    -- 新增：部门
    position VARCHAR(50),                      -- 新增：岗位
    onboarding_timestamp INTEGER NOT NULL,
    probation_end_timestamp INTEGER,
    contract_end_timestamp INTEGER NOT NULL,
    created_at INTEGER DEFAULT (strftime('%s', 'now')),
    updated_at INTEGER DEFAULT (strftime('%s', 'now'))
);
```

### 2.2 `leave_balances` 表 — 假期额度（新增）

```sql
CREATE TABLE leave_balances (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    employee_id INTEGER NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    leave_type VARCHAR(20) NOT NULL,           -- annual | sick | compensatory
    balance_days REAL NOT NULL DEFAULT 0,      -- 剩余天数，最小步长 0.5
    updated_at INTEGER DEFAULT (strftime('%s', 'now')),
    UNIQUE(employee_id, leave_type)
);

CREATE INDEX idx_leave_balance_emp ON leave_balances(employee_id);
```

**业务规则：**

- 员工创建后 **不自动** 初始化额度，由 admin 通过「额度调整」接口维护。
- 请假 **审批通过** 时，在同一事务内扣减对应 `leave_type` 的 `balance_days`。
- 扣减前校验：`balance_days >= duration_days`，不足则审批失败（业务码见 §4.2）。
- 请假 **被拒绝** 不扣减；已从 pending 改为 rejected 的不重复扣减。

### 2.3 `payroll_sheets` 表 — 月度工资单存档（新增）

用于算薪结果持久化，供审计、历史查询及「我的工资条」读取。

```sql
CREATE TABLE payroll_sheets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    employee_id INTEGER NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    year_month VARCHAR(7) NOT NULL,            -- 格式 YYYY-MM，如 2026-05

    base_salary_encrypted TEXT NOT NULL,       -- 基本工资（AES-256-GCM）
    bonus_encrypted TEXT,                      -- 绩效/津贴
    leave_deduction_encrypted TEXT,            -- 请假扣款（无则为 0）
    deductions_ss_hf_encrypted TEXT NOT NULL,  -- 个人社保+公积金合计
    tax_encrypted TEXT NOT NULL,               -- 当月预扣个税
    net_salary_encrypted TEXT NOT NULL,        -- 实发工资

    -- 当月算薪配置与累计计税上下文快照（JSON 字符串，便于审计复算）
    config_snapshot TEXT NOT NULL,

    created_at INTEGER DEFAULT (strftime('%s', 'now')),
    UNIQUE(employee_id, year_month)
);

CREATE INDEX idx_payroll_sheet_month ON payroll_sheets(year_month);
```

`config_snapshot` JSON 示例：

```json
{
  "ss_rate_personal": 0.08,
  "hf_rate_personal": 0.05,
  "social_security_base": 23620,
  "housing_fund_base": 23620,
  "cumulative_taxable_income": 85000,
  "cumulative_tax_paid": 1200,
  "special_deductions_monthly": 3000
}
```

### 2.4 `audit_logs` 表 — 敏感操作审计（新增）

```sql
CREATE TABLE audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    operator_id INTEGER NOT NULL REFERENCES employees(id),
    action VARCHAR(50) NOT NULL,               -- 如 view_sensitive_info
    target_employee_id INTEGER REFERENCES employees(id),
    detail TEXT,
    created_at INTEGER DEFAULT (strftime('%s', 'now'))
);

CREATE INDEX idx_audit_operator ON audit_logs(operator_id);
CREATE INDEX idx_audit_created ON audit_logs(created_at);
```

---

## 3. API 增量与变更

通用约定不变：查询 `GET`，其余 `POST`；响应 `{code, message, data}`；Session Cookie 键名 `ems_session`。

### 3.1 认证

#### 3.1.1 员工登录

| 项 | 值 |
|----|-----|
| Method | POST |
| URL | `/api/v1/auth/login` |

Request / Response 同原稿 1.1，登录成功写入 `ems_session` Cookie。

---

### 3.2 员工花名册 — 字段变更

#### 3.2.1 创建员工（变更）

**URL:** `POST /api/v1/employee/create`  
**权限:** admin

Request Body（**新增** `department`、`position`，均可选）：

```json
{
  "username": "zhangsan",
  "password": "InitialPassword123",
  "real_name": "张三",
  "mobile": "13800138000",
  "id_card": "44030519900101XXXX",
  "bank_card": "6222020000000000000",
  "role": "employee",
  "department": "研发部",
  "position": "后端工程师",
  "onboarding_timestamp": 1781592686,
  "probation_end_timestamp": 1789368686,
  "contract_end_timestamp": 1876114286
}
```

Response 不变：`{ "employee_id": 1 }`

> **不包含** `payroll_profiles`；薪酬档案通过 §3.5 独立维护。

#### 3.2.2 员工列表（变更）

**URL:** `POST /api/v1/employee/list`

Response `list[]` 每项 **新增**：

```json
{
  "employee_id": 1,
  "real_name": "张三",
  "mobile": "13911112222",
  "status": "active",
  "department": "研发部",
  "position": "后端工程师",
  "id_card_masked": "440305**********XXXX",
  "onboarding_timestamp": 1781592686
}
```

#### 3.2.3 ~ 3.2.5

`get-sensitive-info`、`contract-warning-list` 路径与行为不变。

---

### 3.3 考勤与假期 — 额度 API（新增）

#### 3.3.1 查询假期余额

| 项 | 值 |
|----|-----|
| Method | POST |
| URL | `/api/v1/leave/balance/get` |
| 权限 | employee 查本人；admin 可指定 `employee_id` |

Request Body：

```json
{
  "employee_id": 3
}
```

- employee 角色：**忽略** body 中的 `employee_id`，强制查当前登录用户。
- admin 不传 `employee_id` 时返回错误。

Response：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "employee_id": 3,
    "balances": [
      { "leave_type": "annual", "balance_days": 5.0 },
      { "leave_type": "sick", "balance_days": 3.0 },
      { "leave_type": "compensatory", "balance_days": 1.5 }
    ]
  }
}
```

某类型无记录时 **不返回** 该项（或返回 `balance_days: 0`，实现统一为一种即可，推荐无记录视为 0 并在 apply 时校验）。

#### 3.3.2 调整假期余额（admin）

| 项 | 值 |
|----|-----|
| Method | POST |
| URL | `/api/v1/leave/balance/adjust` |
| 权限 | admin |

Request Body：

```json
{
  "employee_id": 3,
  "leave_type": "annual",
  "balance_days": 10.0
}
```

- `balance_days` 为 **设置后的绝对值**（非增量），支持 0.5 步长。
- 若 `(employee_id, leave_type)` 不存在则 INSERT，存在则 UPDATE。

Response：

```json
{ "code": 0, "message": "success", "data": null }
```

#### 3.3.3 提交请假（变更 — 增加余额校验时机说明）

**URL:** `POST /api/v1/leave/apply` — Request 不变。

- **apply 阶段**：仅校验 `duration_days` 步长（0.5 倍数）、时间戳合法；**不扣减**余额。
- **review 批准阶段**：扣减余额；不足则拒绝批准并返回业务错误（见 §4.2 `code: 102`）。

#### 3.3.4 审批请假

**URL:** `POST /api/v1/leave/review` — 不变；批准时事务内扣减 `leave_balances`。

---

### 3.4 薪酬 — 档案维护 & 算薪存档（新增/变更）

#### 3.4.1 维护薪酬档案（新增）

| 项 | 值 |
|----|-----|
| Method | POST |
| URL | `/api/v1/payroll/profile/upsert` |
| 权限 | admin |

Request Body（除 `employee_id` 外均可选，空值不更新）：

```json
{
  "employee_id": 3,
  "base_salary": 15000.00,
  "bonus": 2000.00,
  "deduction_child_edu": 1000,
  "deduction_elderly_support": 2000,
  "housing_fund_base": 23620,
  "social_security_base": 23620
}
```

- 金额字段入库前 AES-256-GCM 加密（`base_salary`、`bonus`）。
- 首次调用 INSERT，之后 UPDATE。

Response：

```json
{ "code": 0, "message": "success", "data": null }
```

#### 3.4.2 查询薪酬档案（admin，新增）

| 项 | 值 |
|----|-----|
| Method | POST |
| URL | `/api/v1/payroll/profile/get` |
| 权限 | admin |

Request：

```json
{ "employee_id": 3 }
```

Response（admin 明文，仅 HTTP 层 RBAC 保护）：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "employee_id": 3,
    "base_salary": 15000.00,
    "bonus": 2000.00,
    "deduction_child_edu": 1000,
    "deduction_elderly_support": 2000,
    "housing_fund_base": 23620,
    "social_security_base": 23620
  }
}
```

#### 3.4.3 月度全员算薪（变更 — 写入 payroll_sheets）

**URL:** `POST /api/v1/payroll/calculate-sheet`

Request 不变。成功时：

1. 按深圳 2025 **累计预扣法** 计算每位在职员工当月工资（§5）。
2. 结果写入 `payroll_sheets`（同 `employee_id + year_month` 已存在则 **覆盖** 并更新 `created_at`）。
3. Response `data` **新增**汇总：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "year_month": "2026-05",
    "processed_count": 8,
    "failed_count": 0
  }
}
```

缺薪酬档案仍返回 `code: 101`（算薪终止，不写 partial 数据）。

#### 3.4.4 我的工资条（变更 — 从 payroll_sheets 读取）

**URL:** `POST /api/v1/payroll/my-payslip`

- 校验 `secure_password` 与当前用户登录密码一致。
- 从 `payroll_sheets` 解密返回；无记录返回 `code: 103`。

Response 字段不变。

#### 3.4.5 工资单审计列表（admin，新增）

| 项 | 值 |
|----|-----|
| Method | POST |
| URL | `/api/v1/payroll/sheet/list` |
| 权限 | admin |

Request：

```json
{
  "year_month": "2026-05",
  "employee_id": 3,
  "page": 1,
  "page_size": 20
}
```

- `year_month`、`employee_id` 可选，用于筛选。

Response：

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total": 1,
    "list": [
      {
        "employee_id": 3,
        "real_name": "张三",
        "year_month": "2026-05",
        "net_salary": 14730.00,
        "created_at": 1782000000
      }
    ]
  }
}
```

> 列表仅返回摘要；明细仍以单员工 payslip 或 DB 审计为准。

---

### 3.5 资产管理

路径与行为 **不变**（create / assign / return-confirm）。

---

## 4. 业务错误码增量

| code | 含义 |
|------|------|
| 0 | 成功 |
| 1 | AI 访问报错（预留） |
| 2 | DB 连接失败 |
| 3 | Cache 连接失败 |
| 101 | 算薪终止：员工未配置薪酬档案 |
| 102 | 假期余额不足，无法批准请假 |
| 103 | 指定月份工资单不存在 |
| 104 | 二次验密失败（敏感信息 / 工资条） |
| 105 | 无权限 |
| 106 | 参数错误（业务层，HTTP 仍 400） |

---

## 5. 深圳 2025 个税 — 累计预扣法（算薪引擎）

### 5.1 适用范围

- 居民个人工资薪金，按 **累计预扣预缴** 公式。
- 社保、公积金个人部分按 `payroll_profiles` 基数 × 请求 `config` 比例（默认深圳常见比例，可请求覆盖）。

### 5.2 当月收入与扣除

对每位员工、每个自然月：

```
当月 gross = base_salary + bonus - leave_deduction

leave_deduction = 当月已批准请假天数 × (base_salary / 当月计薪天数)
计薪天数默认 21.75（可配置常量）
```

```
个人社保 = social_security_base × ss_rate_personal（默认 0.08 含养老+医疗等合并比例，实现时可拆项后合计）
个人公积金 = housing_fund_base × hf_rate_personal（默认 0.05）
专项附加扣除 = deduction_child_edu + deduction_elderly_support + ...（来自 payroll_profiles）
```

### 5.3 累计预扣公式（2025 年度七级税率）

```
累计应纳税所得额 = Σ(截至本月 gross - 个人社保公积金 - 5000×月份数 - 专项附加扣除) 

累计应纳税额 = 累计应纳税所得额 × 税率 - 速算扣除数   （按七级表）

当月应预扣税额 = 累计应纳税额 - 累计已预扣税额（取自历史 payroll_sheets 快照）
```

**2025 综合所得七级超额累进（年累计应纳税所得额档位）：**

| 级数 | 累计应纳税所得额 | 税率 | 速算扣除数 |
|------|------------------|------|------------|
| 1 | ≤ 36,000 | 3% | 0 |
| 2 | 36,000 ~ 144,000 | 10% | 2,520 |
| 3 | 144,000 ~ 300,000 | 20% | 16,920 |
| 4 | 300,000 ~ 420,000 | 25% | 31,920 |
| 5 | 420,000 ~ 660,000 | 30% | 52,920 |
| 6 | 660,000 ~ 960,000 | 35% | 85,920 |
| 7 | > 960,000 | 45% | 181,920 |

```
net_salary = gross - 个人社保 - 个人公积金 - 当月应预扣税额
```

### 5.4 跨年与重算

- `year_month` 为 `YYYY-MM`；**每年 1 月**累计值重置（月份数 = 1）。
- 同一 `year_month` 重复调用 `calculate-sheet`：覆盖 `payroll_sheets`，并重算累计已缴（基于同年已存 sheet 顺序）。

### 5.5 深圳五险一金默认比例（config 可覆盖）

实现内置默认值（`config` 未传时使用）：

| 项目 | 个人比例 | 说明 |
|------|----------|------|
| 养老保险 | 8% | 计入 ss_rate_personal 或拆项 |
| 医疗保险 | 2% | 深圳一档近似 |
| 失业保险 | 0.3% | |
| 住房公积金 | 5% | hf_rate_personal |

> 初版可将「个人社保合计」合并为 `ss_rate_personal = 0.103`（8%+2%+0.3%），与文档示例 `0.08` 并存：请求 `config` **优先**，未传则用默认 **0.103** 与 **0.05**。文档示例 0.08 视为「简化演示」，以本表为准。

---

## 6. 延后项（V2+）

以下仍 **不在 V1 实现范围**：

- 入职登记表发送、第三方账号开通、行政待办
- 离职权限回收清单、资产批量待回收流程
- 全员请假日历共享视图
- 强制打卡

---

## 7. V1 完整 API 清单（汇总）

| # | Method | URL | 权限 |
|---|--------|-----|------|
| 1 | POST | `/api/v1/auth/login` | 公开 |
| 2 | POST | `/api/v1/employee/create` | admin |
| 3 | POST | `/api/v1/employee/list` | admin |
| 4 | POST | `/api/v1/employee/get-sensitive-info` | admin |
| 5 | GET | `/api/v1/employee/contract-warning-list` | admin |
| 6 | POST | `/api/v1/leave/balance/get` | admin / employee |
| 7 | POST | `/api/v1/leave/balance/adjust` | admin |
| 8 | POST | `/api/v1/leave/apply` | employee |
| 9 | POST | `/api/v1/leave/review` | admin |
| 10 | POST | `/api/v1/payroll/profile/upsert` | admin |
| 11 | POST | `/api/v1/payroll/profile/get` | admin |
| 12 | POST | `/api/v1/payroll/calculate-sheet` | admin |
| 13 | POST | `/api/v1/payroll/my-payslip` | employee |
| 14 | POST | `/api/v1/payroll/sheet/list` | admin |
| 15 | POST | `/api/v1/asset/create` | admin |
| 16 | POST | `/api/v1/asset/assign` | admin |
| 17 | POST | `/api/v1/asset/return-confirm` | admin |

---

## 8. 实现确认 checklist

- [x] 登录 path: `/api/v1/auth/login`
- [x] employees 增加 `department`、`position`
- [x] 新增 `leave_balances` + 余额查询/调整 API
- [x] 新增 `payroll_sheets` + 算薪落库 + 审计列表
- [x] 深圳 2025 累计预扣个税
- [x] `payroll_profiles` 独立 upsert/get
- [x] 种子 admin: `admin` / `ems!123`
- [x] Cookie Secure 随 `env=debug|live`
- [x] GORM + SQLite
- [x] V2 流程类功能延后

**用户确认「可以开始实现」后，按本文档与原始需求开始编码。**
