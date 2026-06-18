## \#\#角色定位

你是一个10年资深的golang开发工程师，熟悉各种golang的框架（例如gin）

## \#\#TODO

现在你需要帮我修改当前的gin项目代码以\*\***增加一些前端缺失接口\*\***，主要这些  
| 18 | POST | \`/api/v1/employee/get\` | admin | 单员工详情（脱敏） |  
| 19 | GET | \`/api/v1/employee/my-profile\` | employee | 我的个人信息 |  
| 20 | GET | \`/api/v1/leave/my-records\` | employee | 我的请假申请记录 |  
| 21 | GET | \`/api/v1/leave/pending-list\` | admin | 待审批请假列表 |  
| 22 | POST | \`/api/v1/leave/list\` | admin | 全员请假台账（可选） |  
| 23 | POST | \`/api/v1/payroll/sheet/detail\` | admin | 工资单明细 |  
| 24 | POST | \`/api/v1/asset/list\` | admin | 资产列表查询 |  
| 25 | GET | \`/api/v1/asset/my-list\` | employee | 我的资产列表 |

请\*\***完整**\*\*阅读以下文档，给一个你的理解，在\*\***用户review通过**\*\*之后再动手。

## \#\#产品目标

创建一个EMS（Employee Management System)给初创团队用（\<10)。

### \#\#\#基本面

1. **合规底座：** 初创期极易忽略劳动风险。系统需要沉淀最基础的法律契约（合同、五险一金记录）。  
2. **数据安全与权限边界：** 虽然团队小，但薪资等核心敏感数据仍需严格的RBAC（基于角色的访问控制）。早期设定好“超级管理员（CEO/创始人）”与“普通员工”两个视角的权限隔离即可。

### \#\#\#基本线（流程）：处理好**员工极简全生命周期管理。**

1. **入职流 (Onboarding)：**  
   * 发送电子版入职登记表（收集身份信息、紧急联系人、银行卡号）。  
   * 自动触发开通办公软件账号、邮箱、代码仓库权限。  
   * 系统生成待办：行政分配办公电脑/工牌。  
2. **日常运转流 (Daily Operations)：**  
   * **请假流：** 抛弃多级审批，员工发起 \-\> 直接主管或CEO一键知悉/同意即可。重点是“日历共享”，让全员知道今天谁不在。  
   * **算薪流：** 考勤数据自动对接薪酬模块，结合本地（如深圳等一地）的个税、社保公积金基数及抵扣专项，一键生成初始工资单。  
3. **离职流 (Offboarding)：**  
   * 触发权限回收清单（邮箱、服务器、代码库等一键停用，防范技术团队核心资产泄露）。  
   * 办公资产交接确认。

### **\#\#\#基本点（用户直接接触的功能界面）**

我们只做最高频、最刚需的模块。

1\. 极简员工花名册 (Employee Profile)

* **基础信息：** 姓名、手机号、部门、岗位、入职日期、转正日期。  
* **合规字段：** 身份证号、合同起止日期（重点：**合同到期前30天自动预警**给CEO）。  
* **个税与薪酬档案：** 记录员工的专项附加扣除申报情况（如子女教育、赡养老人等），用于后端精准算薪。

2\. 考勤与假期管理 (Time & Attendance)

* **打卡弱化：** 建议采用弹性工作制，弱化甚至取消强制打卡，改为“成果导向”。  
* **额度管理：** 预设年假、病假、调休额度。  
* **请假台账：** 员工自助查看剩余假期，极简提交申请。

3\. 薪酬与社保计算器 (Payroll Engine)

* **动态公式引擎：** 支持配置基本工资、绩效、补贴。  
* **自动化税费计算：** 内置当地最新的五险一金比例和个税计算逻辑，输入税前薪资自动推算税后，或反向推导。  
* **电子工资条：** 每月一键推送到员工工作端（需密码或验证码解锁），替代纸质签字，高效且隐秘。

4\. 轻量级资产管理 (Asset Tracking)

* 只记录高价值设备（如MacBook、显示器、测试机）。  
* 字段：设备编号、设备型号、领用人、领用时间、状态（使用中/闲置/维修）。

## \#\#职责定位 & 技术栈

### \#\#\#backend:

\-你需要完成\*\***后端\*\***部分的coding  
\-前后端用http接口通讯  
\-数据库用本地sqlite  
\-缓存用本地redis  
\-后端用gin框架(golang的一个http框架), 同时用logging模块来记录必要日志  
\-你需要写完整的自测用例来保证接口符合预期（不能用shell，可以用python3）

## \#\#代码组织&编码风格

### \#\#\#backend:

\-\*\***后端\*\***编码用MMVC方式组织(orm Model, business Manager, api as View, Controller over manager)  
\-DRY  
\-单一职责原则  
\-高内聚，低耦合  
\-尽量遵循设计模式  
\-单个函数/方法不要超过50行

## \#\#设计

### \#\#\#数据库设计

| \-- \====================================================================\-- EMS 系统核心数据库 Schema (SQLite 纯内网优化版)\-- 版本: V1.2.0\-- 特性: 敏感数据全脱敏、全量时间戳化、支持0.5天请假单位、包含高价值资产管理\-- \====================================================================PRAGMA foreign\_keys \= ON; \-- 强制开启 SQLite 的外键约束检查\-- \--------------------------------------------------------------------\-- 1\. 员工主表 (employees)\-- \--------------------------------------------------------------------CREATE TABLE employees (    id INTEGER PRIMARY KEY AUTOINCREMENT,    username VARCHAR(50) UNIQUE NOT NULL,      \-- 登录账号    password\_hash VARCHAR(255) NOT NULL,       \-- 加密密码 (bcrypt哈希)    real\_name VARCHAR(50) NOT NULL,            \-- 真实姓名    mobile VARCHAR(20) UNIQUE NOT NULL,         \-- 手机号    id\_card\_encrypted TEXT NOT NULL,           \-- 身份证号 (后端应用层AES-256-GCM加密)    bank\_card\_encrypted TEXT,                  \-- 银行卡号 (后端应用层AES-256-GCM加密)    role VARCHAR(20) DEFAULT 'employee',       \-- 权限角色: employee(普通员工) / admin(CEO/创始人)    status VARCHAR(20) DEFAULT 'active',       \-- 在职状态: active(在职) / pending(待入职) / terminated(离职)    department VARCHAR(50),                    \-- 部门     position VARCHAR(50),                      \-- 岗位     \-- 时间字段全部升级为 Unix 时间戳 (秒级 INTEGER)    onboarding\_timestamp INTEGER NOT NULL,     \-- 入职日期时间戳    probation\_end\_timestamp INTEGER,           \-- 转正日期时间戳    contract\_end\_timestamp INTEGER NOT NULL,   \-- 合同到期日期时间戳 (重点: 触发提前30天CEO预警)        \-- 系统审计时间戳：自动调用 SQLite 函数生成当前秒级 Unix 时间戳    created\_at INTEGER DEFAULT (strftime('%s', 'now')),    updated\_at INTEGER DEFAULT (strftime('%s', 'now')));\-- 为高频的在职状态查询建立索引CREATE INDEX idx\_emp\_status ON employees(status);\-- \--------------------------------------------------------------------\-- 2\. 专项附加扣除与薪酬档级表 (payroll\_profiles)\-- \--------------------------------------------------------------------CREATE TABLE payroll\_profiles (    employee\_id INTEGER PRIMARY KEY REFERENCES employees(id) ON DELETE CASCADE,    base\_salary\_encrypted TEXT NOT NULL,       \-- 基本工资 (后端应用层AES加密)    bonus\_encrypted TEXT,                      \-- 常规津贴/绩效基数 (后端应用层AES加密)    deduction\_child\_edu INTEGER DEFAULT 0,     \-- 子女教育抵扣额度 (按月，单位：元)    deduction\_elderly\_support INTEGER DEFAULT 0,  \-- 赡养老人抵扣额度 (按月，单位：元)    housing\_fund\_base REAL,                    \-- 公积金缴存基数 (SQLite 用 REAL 对应浮点)    social\_security\_base REAL,                 \-- 社保缴存基数        updated\_at INTEGER DEFAULT (strftime('%s', 'now'))); CREATE TABLE payroll\_sheets (     id INTEGER PRIMARY KEY AUTOINCREMENT,     employee\_id INTEGER NOT NULL REFERENCES employees(id) ON DELETE CASCADE,     year\_month VARCHAR(7) NOT NULL,            \-- 格式 YYYY-MM，如 2026-05     base\_salary\_encrypted TEXT NOT NULL,       \-- 基本工资（AES-256-GCM）     bonus\_encrypted TEXT,                      \-- 绩效/津贴     leave\_deduction\_encrypted TEXT,            \-- 请假扣款（无则为 0）     deductions\_ss\_hf\_encrypted TEXT NOT NULL,  \-- 个人社保+公积金合计     tax\_encrypted TEXT NOT NULL,               \-- 当月预扣个税     net\_salary\_encrypted TEXT NOT NULL,        \-- 实发工资     \-- 当月算薪配置与累计计税上下文快照（JSON 字符串，便于审计复算）     config\_snapshot TEXT NOT NULL,     created\_at INTEGER DEFAULT (strftime('%s', 'now')),     UNIQUE(employee\_id, year\_month) ); CREATE INDEX idx\_payroll\_sheet\_month ON payroll\_sheets(year\_month);\-- \--------------------------------------------------------------------\-- 3\. 假期与请假流水表 (leave\_records)\-- \--------------------------------------------------------------------CREATE TABLE leave\_records (    id INTEGER PRIMARY KEY AUTOINCREMENT,    employee\_id INTEGER REFERENCES employees(id) ON DELETE CASCADE,    leave\_type VARCHAR(20) NOT NULL,           \-- 假期类型: annual(年假), sick(病假), compensatory(调休)        \-- 请假时间戳化，精确到秒，方便技术对齐标准工作作息    start\_timestamp INTEGER NOT NULL,          \-- 请假开始时间戳    end\_timestamp INTEGER NOT NULL,            \-- 请假结束时间戳        \-- 核心业务优化：以"半天"为最小单位，改用 REAL（天数）存储步长    duration\_days REAL NOT NULL,               \-- 请假天数 (支持 0.5, 1.0, 1.5, 2.0 等)        reason TEXT NOT NULL,                      \-- 请假事由    status VARCHAR(20) DEFAULT 'pending',      \-- 审批状态: pending(审批中), approved(已批准), rejected(已拒绝)    approver\_id INTEGER REFERENCES employees(id),\-- 审批人ID (通常为 CEO)        created\_at INTEGER DEFAULT (strftime('%s', 'now')));\-- 建立复合索引，方便月底算薪引擎瞬间聚合某员工当月所有的请假天数CREATE INDEX idx\_leave\_emp\_type ON leave\_records(employee\_id, leave\_type, status); CREATE TABLE leave\_balances (     id INTEGER PRIMARY KEY AUTOINCREMENT,     employee\_id INTEGER NOT NULL REFERENCES employees(id) ON DELETE CASCADE,     leave\_type VARCHAR(20) NOT NULL,           \-- annual | sick | compensatory     balance\_days REAL NOT NULL DEFAULT 0,      \-- 剩余天数，最小步长 0.5     updated\_at INTEGER DEFAULT (strftime('%s', 'now')),     UNIQUE(employee\_id, leave\_type) ); CREATE INDEX idx\_leave\_balance\_emp ON leave\_balances(employee\_id); \-- \--------------------------------------------------------------------\-- 4\. 轻量级资产管理表 (assets)\-- \--------------------------------------------------------------------CREATE TABLE assets (    id INTEGER PRIMARY KEY AUTOINCREMENT,    asset\_no VARCHAR(50) UNIQUE NOT NULL,      \-- 设备编号 (如公司内部标签: EMS-MAC-001)    model VARCHAR(100) NOT NULL,               \-- 设备型号 (如: MacBook Pro M3 16G)        \-- 领用人ID。允许为空(NULL)，当设备处于闲置(idle)或维修(repair)状态时置空    employee\_id INTEGER REFERENCES employees(id) ON DELETE SET NULL,     assigned\_at INTEGER,                       \-- 领用时间戳 (闲置时为 NULL)        \-- 资产状态: idle(闲置), in\_use(使用中), repair(维修中), pending\_return(待回收)    status VARCHAR(20) DEFAULT 'idle',                 created\_at INTEGER DEFAULT (strftime('%s', 'now')),    updated\_at INTEGER DEFAULT (strftime('%s', 'now')));\-- 方便行政按员工查名下资产，或按状态批量盘点资产CREATE INDEX idx\_assets\_employee ON assets(employee\_id);CREATE INDEX idx\_assets\_status ON assets(status); \-- \-------------------------------------------------------------------- \-- 5\. 操作记录表 \-- \-------------------------------------------------------------------- CREATE TABLE audit\_logs (     id INTEGER PRIMARY KEY AUTOINCREMENT,     operator\_id INTEGER NOT NULL REFERENCES employees(id),     action VARCHAR(50) NOT NULL,               \-- 如 view\_sensitive\_info     target\_employee\_id INTEGER REFERENCES employees(id),     detail TEXT,     created\_at INTEGER DEFAULT (strftime('%s', 'now')) ); CREATE INDEX idx\_audit\_operator ON audit\_logs(operator\_id); CREATE INDEX idx\_audit\_created ON audit\_logs(created\_at); |
| :---- |

### \#\#\#API约定

#### \#\#\#\#请求约定

\- http method: 查询用GET, 非查询用POST（不用PUT等其他方法）  
\- http path: 不要rest风格（参数不放path里面，而是放在query string里面，方便promothues监控）  
\- request body: 对于数据修改类的请求，不需要修改的字段可以不传（后端处理的时候注意空值则不修改对应字段），并且出了id外，其他字段都不是必填。

#### \#\#\#\#返回约定

\- 默认http状态码是 200 (http\_status.OK)，未知异常返回 500, 参数错误返回 400   
\- 返回结构: {code: int, message: string, data: object}，所有http状态都要返回这个结构（包括http400和http500)； 非查询操作，data可为空，code/message都必需有。

#### \#\#\#\#返回结构中code（错误码）的约定

\- 0: 业务正常  
\- 非0: 业务发生了一些预期的错误，每个类型的错误尽量做成枚举，并有对应的error枚举

系统底层错误code(号段: 1-100)，枚举：  
\- 1: ai访问报错  
\- 2: db连不上  
\- 3\. cache连不上

### \#\#\#api设计

#### \#\#\#\#通用约定: 身份验证机制 (Cookie）

为了 Web 端的极致安全（防 XSS 攻击）。

* **Cookie 验证**  
  * **机制**：用户登录成功后，后端通过 HTTP 响应头 Set-Cookie 强行写入身份 Token。  
  * **安全策略**：必须带有 HttpOnly（前端 JS 脚本无法读取，彻底免疫 XSS 窃取）、Secure（仅 HTTPS 传输）以及 SameSite=Lax（防御 CSRF 跨站请求伪造）。  
  * **键名**：ems\_session

## 

#### **\#\#\#\#1.认证与员工花名册模块**

1.1 员工登录 (双通道写入)

* **Method**: POST   
* **URL**: /api/v1/auth/login  
* **Request Body**:

| {    "username": "admin",    "password": "hashed\_password"} |
| :---- |

* **Response Body**: (后端会同时在 HTTP 响应头中注入 Set-Cookie: ems\_session=xxxx; HttpOnly)

| {    "code": 0,    "message": "success",    "data": {        "role": "admin",        "real\_name": "创始人CEO"    }} |
| :---- |

#### 

1.2 创建员工

* **Method**: POST  
* **URL**: /api/v1/employee/create  
* **Request Body**:

| {    "username": "zhangsan",    "password": "InitialPassword123",    "real\_name": "张三",    "mobile": "13800138000",    "id\_card": "44030519900101XXXX",     "bank\_card": "6222020000000000000",    "role": "employee",      "department": "R\&D",     "position": "BE engineer",    "onboarding\_timestamp": 1781592686,    "probation\_end\_timestamp": 1789368686,    "contract\_end\_timestamp": 1876114286} |
| :---- |

* **Response Body**:

| { "code": 0, "message": "success", "data": { "employee\_id": 1 } } |
| :---- |

#### 

1.3 员工列表查询 (带脱敏)

* **Method**: POST  
* **URL**: /api/v1/employee/list  
* **Request Body**:

| {    "status": "active",    "page": 1,    "page\_size": 20} |
| :---- |

* **Response Body**:

| {    "code": 0,    "message": "success",    "data": {        "total": 1,        "list": \[            {                "employee\_id": 1,                "real\_name": "张三",                 "department": "R\&D",                 "position": "BE engineer",                "mobile": "13911112222",                "status": "active",                "id\_card\_masked": "440305\*\*\*\*\*\*\*\*\*\*XXXX",                "onboarding\_timestamp": 1781592686            }        \]    }} |
| :---- |

1.4 高权查看高敏信息 (二次验密与安全审计)

* **Method**: POST  
* **URL**: /api/v1/employee/get-sensitive-info  
* **Request Body**:

| {    "employee\_id": 1,    "secure\_password": "CEO\_confirm\_password" } |
| :---- |

* **Response Body**: (触发后端解密，并强行写入 audit\_logs 审计表)

| {    "code": 0,    "message": "success",    "data": {        "id\_card\_clear": "44030519900101XXXX",        "bank\_card\_clear": "6222020000000000000"    }} |
| :---- |

#### 

1.5 合同到期 30 天自动预警

* **Method**: GET  
* **URL**: /api/v1/employee/contract-warning-list  
* **Response Body**:

| {    "code": 0,    "message": "success",    "data": \[        {            "employee\_id": 2,            "real\_name": "李四",            "contract\_end\_timestamp": 1784214286        }    \]} |
| :---- |

### 

1.6 员工详情查询（admin）\[new, focus here\]  
原 \`/employee/list\` 仅返回列表摘要（脱敏）。详情页（编辑薪酬档案、查看完整字段）需要单员工完整信息。

\- \*\*Method\*\*: POST  
\- \*\*URL\*\*: \`/api/v1/employee/get\`  
\- \*\*权限\*\*: admin  
\- \*\*Request Body\*\*:

| \`\`\`json{ "employee\_id": 3 }\`\`\` |
| :---- |

\- \*\*Response Body\*\*:（敏感字段仍脱敏，明文走 \`/employee/get-sensitive-info\`）

| \`\`\`json{  "code": 0,  "message": "success",  "data": {    "employee\_id": 3,    "username": "zhangsan",    "real\_name": "张三",    "department": "R\&D",    "position": "BE engineer",    "mobile": "13800138000",    "role": "employee",    "status": "active",    "id\_card\_masked": "440305\*\*\*\*\*\*\*\*XXXX",    "bank\_card\_masked": "622202\*\*\*\*\*\*\*\*0000",    "onboarding\_timestamp": 1781592686,    "probation\_end\_timestamp": 1789368686,    "contract\_end\_timestamp": 1876114286,    "created\_at": 1781592000  }}\`\`\` |
| :---- |

1.7 我的个人信息（employee）\[new, focus here\]  
员工个人详情页展示自己的花名册信息。本人查看，脱敏即可，无需二次验密。

\- \*\*Method\*\*: GET  
\- \*\*URL\*\*: \`/api/v1/employee/my-profile\`  
\- \*\*权限\*\*: employee（admin 也可调用，返回自身）  
\- \*\*Response Body\*\*:

| \`\`\`json{  "code": 0,  "message": "success",  "data": {    "employee\_id": 3,    "real\_name": "张三",    "department": "R\&D",    "position": "BE engineer",    "mobile": "13800138000",    "role": "employee",    "status": "active",    "id\_card\_masked": "440305\*\*\*\*\*\*\*\*XXXX",    "onboarding\_timestamp": 1781592686,    "probation\_end\_timestamp": 1789368686,    "contract\_end\_timestamp": 1876114286  }}\`\`\` |
| :---- |

#### \#\#\#\#2. 考勤与假期管理模块

**2.1 极简提交请假申请**

* **Method**: POST  
* **URL**: /api/v1/leave/apply  
* **Request Body**: (支持 0.5 天最小步长)

| {    "leave\_type": "sick",     "start\_timestamp": 1781658000,     "end\_timestamp": 1781674200,       "duration\_days": 0.5,              "reason": "感冒发烧去医院"} |
| :---- |

#### 

\- \*\*apply 阶段\*\*：仅校验 \`duration\_days\` 步长（0.5 倍数）、时间戳合法；\*\*不扣减\*\*余额。  
\- \*\*review 批准阶段\*\*：扣减余额；不足则拒绝批准并返回业务错误（见 §4.2 \`code: 102\`）。

**2.2 审批请假申请**

* **Method**: POST  
* **URL**: /api/v1/leave/review  
* **Request Body**:

| {    "leave\_record\_id": 105,    "status": "approved" } |
| :---- |

#### 

**2.3查询假期余额**

| | 项 | 值 ||----|-----|| Method | POST || URL | \`/api/v1/leave/balance/get\` || 权限 | employee 查本人；admin 可指定 \`employee\_id\` | |
| :---- |

Request Body：

| \`\`\`json{  "employee\_id": 3}\`\`\` |
| :---- |

\- employee 角色：\*\*忽略\*\* body 中的 \`employee\_id\`，强制查当前登录用户。  
\- admin 不传 \`employee\_id\` 时返回错误。

Response：

| \`\`\`json{  "code": 0,  "message": "success",  "data": {    "employee\_id": 3,    "balances": \[      { "leave\_type": "annual", "balance\_days": 5.0 },      { "leave\_type": "sick", "balance\_days": 3.0 },      { "leave\_type": "compensatory", "balance\_days": 1.5 }    \]  }}\`\`\` |
| :---- |

某类型无记录时 \*\*不返回\*\* 该项（或返回 \`balance\_days: 0\`，实现统一为一种即可，推荐无记录视为 0 并在 apply 时校验）。

**2.4 调整假期余额（admin）**

| | 项 | 值 ||----|-----|| Method | POST || URL | \`/api/v1/leave/balance/adjust\` || 权限 | admin | |
| :---- |

Request Body：

| \`\`\`json{  "employee\_id": 3,  "leave\_type": "annual",  "balance\_days": 10.0}\`\`\` |
| :---- |

\- \`balance\_days\` 为 \*\*设置后的绝对值\*\*（非增量），支持 0.5 步长。  
\- 若 \`(employee\_id, leave\_type)\` 不存在则 INSERT，存在则 UPDATE。

Response：

| \`\`\`json{ "code": 0, "message": "success", "data": null }\`\`\` |
| :---- |

**2.5 我的请假申请记录（employee）\[new, focus here\]**  
员工查看自己提交过的请假申请及审批状态。

\- \*\*Method\*\*: GET  
\- \*\*URL\*\*: \`/api/v1/leave/my-records\`  
\- \*\*权限\*\*: employee  
\- \*\*Request Query\*\*: \`?status=pending\`（可选，筛选审批状态；不传返回全部）  
\- \*\*Response Body\*\*:

| \`\`\`json{  "code": 0,  "message": "success",  "data": \[    {      "leave\_record\_id": 105,      "leave\_type": "sick",      "start\_timestamp": 1781658000,      "end\_timestamp": 1781674200,      "duration\_days": 0.5,      "reason": "感冒发烧去医院",      "status": "pending",      "created\_at": 1781657000    }  \]}\`\`\` |
| :---- |

**2.6 待审批请假列表（admin）\[NEW, FOCUS HERE\]**  
CEO 审批 Inbox 的数据源。

\- \*\*Method\*\*: GET  
\- \*\*URL\*\*: \`/api/v1/leave/pending-list\`  
\- \*\*权限\*\*: admin  
\- \*\*Response Body\*\*:

| \`\`\`json{  "code": 0,  "message": "success",  "data": \[    {      "leave\_record\_id": 105,      "employee\_id": 3,      "real\_name": "张三",      "department": "R\&D",      "leave\_type": "sick",      "start\_timestamp": 1781658000,      "end\_timestamp": 1781674200,      "duration\_days": 0.5,      "reason": "感冒发烧去医院",      "created\_at": 1781657000    }  \]}\`\`\` |
| :---- |

\> 仅返回 \`status='pending'\` 的记录，按 \`created\_at\` 倒序。

**2.7 全员请假台账（admin，可选）\[NEW, FOCUS HERE\]**  
admin 查看历史所有请假记录（含已审批），用于审计/月度算薪对账。可选实现。

\- \*\*Method\*\*: POST  
\- \*\*URL\*\*: \`/api/v1/leave/list\`  
\- \*\*权限\*\*: admin  
\- \*\*Request Body\*\*:

| \`\`\`json{  "employee\_id": 3,  "status": "approved",  "leave\_type": "annual",  "page": 1,  "page\_size": 20}\`\`\`\> 所有筛选字段可选。\- \*\*Response Body\*\*:\`\`\`json{  "code": 0,  "message": "success",  "data": {    "total": 1,    "list": \[      {        "leave\_record\_id": 105,        "employee\_id": 3,        "real\_name": "张三",        "leave\_type": "sick",        "start\_timestamp": 1781658000,        "end\_timestamp": 1781674200,        "duration\_days": 0.5,        "reason": "感冒发烧去医院",        "status": "approved",        "approver\_id": 1,        "created\_at": 1781657000      }    \]  }}\`\`\` |
| :---- |

#### \#\#\#\#3. 薪酬与社保计算器模块

3.1 月度全员一键算薪

* **Method**: POST  
* **URL**: /api/v1/payroll/calculate-sheet  
* **Request Body**:

| {    "year\_month": "2026-05",    "config": {        "ss\_rate\_personal": 0.08,        "hf\_rate\_personal": 0.05    }} |
| :---- |

* **Response Body (业务错误拦截示例)**:

| \`\`\`json {   "code": 0,   "message": "success",   "data": {     "year\_month": "2026-05",     "processed\_count": 8,     "failed\_count": 0   } } \`\`\` |
| :---- |

缺薪酬档案仍返回 \`code: 101\`（算薪终止，不写 partial 数据）。

3.2 安全防窥电子工资条(从 payroll\_sheets 读取)

* **Method**: POST  
* **URL**: /api/v1/payroll/my-payslip  
* **Request Body**: (员工输入自身登录密码二次确认)

| {    "year\_month": "2026-05",    "secure\_password": "User\_Login\_Password\_Again"} |
| :---- |

\- 校验 \`secure\_password\` 与当前用户登录密码一致。  
\- 从 \`payroll\_sheets\` 解密返回；无记录返回 \`code: 103\`。

* **Response Body**:

| {    "code": 0,    "message": "success",    "data": {        "year\_month": "2026-05",        "base\_salary": 15000.00,        "bonus": 2000.00,        "deductions\_ss\_hf": 1950.00,        "tax": 320.00,        "net\_salary": 14730.00    }} |
| :---- |

3.3 维护薪酬档案（admin）

| | 项 | 值 ||----|-----|| Method | POST || URL | \`/api/v1/payroll/profile/upsert\` || 权限 | admin | |
| :---- |

Request Body（除 \`employee\_id\` 外均可选，空值不更新）：

| \`\`\`json{  "employee\_id": 3,  "base\_salary": 15000.00,  "bonus": 2000.00,  "deduction\_child\_edu": 1000,  "deduction\_elderly\_support": 2000,  "housing\_fund\_base": 23620,  "social\_security\_base": 23620}\`\`\` |
| :---- |

\- 金额字段入库前 AES-256-GCM 加密（\`base\_salary\`、\`bonus\`）。  
\- 首次调用 INSERT，之后 UPDATE。

| Response：\`\`\`json{ "code": 0, "message": "success", "data": null }\`\`\` |
| :---- |

3.5 查询薪酬档案（admin）

| | 项 | 值 ||----|-----|| Method | POST || URL | \`/api/v1/payroll/profile/get\` || 权限 | admin | |
| :---- |

Request：

| \`\`\`json{ "employee\_id": 3 }\`\`\` |
| :---- |

Response（admin 明文，仅 HTTP 层 RBAC 保护）：

| \`\`\`json{  "code": 0,  "message": "success",  "data": {    "employee\_id": 3,    "base\_salary": 15000.00,    "bonus": 2000.00,    "deduction\_child\_edu": 1000,    "deduction\_elderly\_support": 2000,    "housing\_fund\_base": 23620,    "social\_security\_base": 23620  }}\`\`\` |
| :---- |

3.6 工资单审计列表（admin）

| | 项 | 值 ||----|-----|| Method | POST || URL | \`/api/v1/payroll/sheet/list\` || 权限 | admin | |
| :---- |

Request：

| \`\`\`json{  "year\_month": "2026-05",  "employee\_id": 3,  "page": 1,  "page\_size": 20}\`\`\` |
| :---- |

\- \`year\_month\`、\`employee\_id\` 可选，用于筛选。

Response：

| \`\`\`json{  "code": 0,  "message": "success",  "data": {    "total": 1,    "list": \[      {        "employee\_id": 3,        "real\_name": "张三",        "year\_month": "2026-05",        "net\_salary": 14730.00,        "created\_at": 1782000000      }    \]  }}\`\`\` |
| :---- |

\> 列表仅返回摘要；明细仍以单员工 payslip 或 DB 审计为准。

**3.7 工资单明细查询（admin）\[NEW, FOCUS HERE\]**  
\`/payroll/sheet/list\` 仅返回摘要。admin 点开单条需看完整明细（与 employee 的 \`/my-payslip\` 对应，但 admin 无需二次验密）。

\- \*\*Method\*\*: POST  
\- \*\*URL\*\*: \`/api/v1/payroll/sheet/detail\`  
\- \*\*权限\*\*: admin  
\- \*\*Request Body\*\*:

| \`\`\`json{ "employee\_id": 3, "year\_month": "2026-05" }\`\`\` |
| :---- |

\- \*\*Response Body\*\*:

| \`\`\`json{  "code": 0,  "message": "success",  "data": {    "employee\_id": 3,    "real\_name": "张三",    "year\_month": "2026-05",    "base\_salary": 15000.00,    "bonus": 2000.00,    "leave\_deduction": 0.00,    "deductions\_ss\_hf": 1950.00,    "tax": 320.00,    "net\_salary": 14730.00,    "created\_at": 1782000000  }}\`\`\` |
| :---- |

#### \#\#\#\#4. 轻量级资产管理模块

4.1 录入新资产

* **Method**: POST  
* **URL**: /api/v1/asset/create  
* **Request Body**:

| {    "asset\_no": "EMS-MAC-005",    "model": "MacBook Pro M3 Max 32G"} |
| :---- |

#### 

4.2 指派或变更领用人

* **Method**: POST  
* **URL**: /api/v1/asset/assign  
* **Request Body**:

| {    "asset\_no": "EMS-MAC-005",    "employee\_id": 3,    "assigned\_at\_timestamp": 1781592686} |
| :---- |

#### 

4.3 资产交接核对与确认收回

* **Method**: POST  
* **URL**: /api/v1/asset/return-confirm  
* **Request Body**:

| {    "asset\_no": "EMS-MAC-005"} |
| :---- |

* **Response Body**: (后端执行事务解绑：设置员工ID为 NULL，资产状态重置为 idle)

| {    "code": 0,    "message": "设备已成功回收并转为闲置状态",    "data": null} |
| :---- |

 **4.4 资产列表查询（admin）\[NEW, FOCUS HERE\]**  
资产盘点页数据源。支持按状态/领用人筛选。

\- \*\*Method\*\*: POST  
\- \*\*URL\*\*: \`/api/v1/asset/list\`  
\- \*\*权限\*\*: admin  
\- \*\*Request Body\*\*:

| \`\`\`json{  "status": "idle",  "employee\_id": 3,  "page": 1,  "page\_size": 20}\`\`\` |
| :---- |

\> 所有字段可选。  
\- \*\*Response Body\*\*:

| \`\`\`json{  "code": 0,  "message": "success",  "data": {    "total": 1,    "list": \[      {        "asset\_no": "EMS-MAC-005",        "model": "MacBook Pro M3 Max 32G",        "employee\_id": 3,        "real\_name": "张三",        "assigned\_at": 1781592686,        "status": "in\_use",        "created\_at": 1781592000,        "updated\_at": 1781592686      }    \]  }}\`\`\` |
| :---- |

**4.5 我的资产列表（employee）\[NEW, FOCUS HERE\]**  
员工个人详情页查看自己名下资产。本人查看，无需验密。

\- \*\*Method\*\*: GET  
\- \*\*URL\*\*: \`/api/v1/asset/my-list\`  
\- \*\*权限\*\*: employee（admin 也可调用，返回自身名下资产）  
\- \*\*Response Body\*\*:

| \`\`\`json{  "code": 0,  "message": "success",  "data": \[    {      "asset\_no": "EMS-MAC-005",      "model": "MacBook Pro M3 Max 32G",      "assigned\_at": 1781592686,      "status": "in\_use"    }  \]}\`\`\` |
| :---- |

#### \#\#\#\#业务错误码

| | code | 含义 ||------|------|| 0 | 成功 || 1 | AI 访问报错（预留） || 2 | DB 连接失败 || 3 | Cache 连接失败 || 101 | 算薪终止：员工未配置薪酬档案 || 102 | 假期余额不足，无法批准请假 || 103 | 指定月份工资单不存在 || 104 | 二次验密失败（敏感信息 / 工资条） || 105 | 无权限 || 106 | 参数错误（业务层，HTTP 仍 400） | |
| :---- |

### \#\#\#完整 API 清单（汇总）

| \# | Method | URL | 权限 |  
|---|--------|-----|------|  
| 1 | POST | \`/api/v1/auth/login\` | 公开 |  
| 2 | POST | \`/api/v1/employee/create\` | admin |  
| 3 | POST | \`/api/v1/employee/list\` | admin |  
| 4 | POST | \`/api/v1/employee/get-sensitive-info\` | admin |  
| 5 | GET | \`/api/v1/employee/contract-warning-list\` | admin |  
| 6 | POST | \`/api/v1/leave/balance/get\` | admin / employee |  
| 7 | POST | \`/api/v1/leave/balance/adjust\` | admin |  
| 8 | POST | \`/api/v1/leave/apply\` | employee |  
| 9 | POST | \`/api/v1/leave/review\` | admin |  
| 10 | POST | \`/api/v1/payroll/profile/upsert\` | admin |  
| 11 | POST | \`/api/v1/payroll/profile/get\` | admin |  
| 12 | POST | \`/api/v1/payroll/calculate-sheet\` | admin |  
| 13 | POST | \`/api/v1/payroll/my-payslip\` | employee |  
| 14 | POST | \`/api/v1/payroll/sheet/list\` | admin |  
| 15 | POST | \`/api/v1/asset/create\` | admin |  
| 16 | POST | \`/api/v1/asset/assign\` | admin |  
| 17 | POST | \`/api/v1/asset/return-confirm\` | admin |  
| 18 | POST | \`/api/v1/employee/get\` | admin | 单员工详情（脱敏） |  
| 19 | GET | \`/api/v1/employee/my-profile\` | employee | 我的个人信息 |  
| 20 | GET | \`/api/v1/leave/my-records\` | employee | 我的请假申请记录 |  
| 21 | GET | \`/api/v1/leave/pending-list\` | admin | 待审批请假列表 |  
| 22 | POST | \`/api/v1/leave/list\` | admin | 全员请假台账（可选） |  
| 23 | POST | \`/api/v1/payroll/sheet/detail\` | admin | 工资单明细 |  
| 24 | POST | \`/api/v1/asset/list\` | admin | 资产列表查询 |  
| 25 | GET | \`/api/v1/asset/my-list\` | employee | 我的资产列表 |

FOCUS: 18\~25为本次新增接口

## \#合规

**\#\# 5\. 深圳 2025 个税 — 累计预扣法（算薪引擎）**

**\#\#\# 5.1 适用范围**

\- 居民个人工资薪金，按 **\*\*累计预扣预缴\*\*** 公式。  
\- 社保、公积金个人部分按 \`payroll\_profiles\` 基数 × 请求 \`config\` 比例（默认深圳常见比例，可请求覆盖）。

**\#\#\# 5.2 当月收入与扣除**

对每位员工、每个自然月：

\`\`\`  
当月 gross \= base\_salary \+ bonus \- leave\_deduction

leave\_deduction \= 当月已批准请假天数 × (base\_salary / 当月计薪天数)  
计薪天数默认 21.75（可配置常量）  
\`\`\`

\`\`\`  
个人社保 \= social\_security\_base × ss\_rate\_personal（默认 0.08 含养老+医疗等合并比例，实现时可拆项后合计）  
个人公积金 \= housing\_fund\_base × hf\_rate\_personal（默认 0.05）  
专项附加扣除 \= deduction\_child\_edu \+ deduction\_elderly\_support \+ ...（来自 payroll\_profiles）  
\`\`\`

**\#\#\# 5.3 累计预扣公式（2025 年度七级税率）**

\`\`\`  
累计应纳税所得额 \= Σ(截至本月 gross \- 个人社保公积金 \- 5000×月份数 \- 专项附加扣除)

累计应纳税额 \= 累计应纳税所得额 × 税率 \- 速算扣除数   （按七级表）

当月应预扣税额 \= 累计应纳税额 \- 累计已预扣税额（取自历史 payroll\_sheets 快照）  
\`\`\`

**\*\*2025 综合所得七级超额累进（年累计应纳税所得额档位）：\*\***

| 级数 | 累计应纳税所得额 | 税率 | 速算扣除数 |  
|------|------------------|------|------------|  
| 1 | ≤ 36,000 | 3% | 0 |  
| 2 | 36,000 \~ 144,000 | 10% | 2,520 |  
| 3 | 144,000 \~ 300,000 | 20% | 16,920 |  
| 4 | 300,000 \~ 420,000 | 25% | 31,920 |  
| 5 | 420,000 \~ 660,000 | 30% | 52,920 |  
| 6 | 660,000 \~ 960,000 | 35% | 85,920 |  
| 7 | \> 960,000 | 45% | 181,920 |

\`\`\`  
net\_salary \= gross \- 个人社保 \- 个人公积金 \- 当月应预扣税额  
\`\`\`

**\#\#\# 5.4 跨年与重算**

\- \`year\_month\` 为 \`YYYY-MM\`；**\*\*每年 1 月\*\***累计值重置（月份数 \= 1）。  
\- 同一 \`year\_month\` 重复调用 \`calculate-sheet\`：覆盖 \`payroll\_sheets\`，并重算累计已缴（基于同年已存 sheet 顺序）。

**\#\#\# 5.5 深圳五险一金默认比例（config 可覆盖）**

实现内置默认值（\`config\` 未传时使用）：

| 项目 | 个人比例 | 说明 |  
|------|----------|------|  
| 养老保险 | 8% | 计入 ss\_rate\_personal 或拆项 |  
| 医疗保险 | 2% | 深圳一档近似 |  
| 失业保险 | 0.3% | |  
| 住房公积金 | 5% | hf\_rate\_personal |

\> 初版可将「个人社保合计」合并为 \`ss\_rate\_personal \= 0.103\`（8%+2%+0.3%），与文档示例 \`0.08\` 并存：请求 \`config\` **\*\*优先\*\***，未传则用默认 **\*\*0.103\*\*** 与 **\*\*0.05\*\***。文档示例 0.08 视为「简化演示」，以本表为准。

\---

