# EMS 使用手册

EMS（Employee Management System）是一个面向 <10 人初创团队的员工管理系统，覆盖员工花名册、考勤请假、薪酬算薪、轻量级资产管理四大模块，内置 RBAC 权限隔离与敏感数据加密。

## 技术栈

| 层 | 框架 / 组件 |
|----|-------------|
| 前端 | React 18 + React Router 6 + Ant Design 5，构建工具 Vite |
| 后端 | Go (Gin 框架) + SQLite + Redis，MMVC 分层（Model / Manager / View / Controller） |
| 通讯 | HTTP API（查询 GET / 非查询 POST），鉴权用 Cookie `ems_session`（HttpOnly + Secure + SameSite=Lax） |

后端用 AES-256-GCM 加密身份证、银行卡、薪资等敏感字段，明文查看需二次验密并写入审计日志。

## 默认管理员账号

```
用户名：admin
密码：  ems!123
```

> 上线后请尽快修改默认密码。

## 部署方法

### 1. 后端

前置依赖：Go 1.22+、本地 Redis（`127.0.0.1:6379`）、Python 3（运行集成测试用）。

```bash
cd BE
go mod tidy
go run ./cmd/server -config config.yaml
```

后端默认监听 `127.0.0.1:8080`。

- `config.yaml` 中 `env: debug` 时 Cookie 不带 Secure（便于本地 HTTP 调试）；
- `env: live` 时 Cookie 启用 Secure（需 HTTPS，生产环境务必使用）。

### 2. 前端

```bash
cd FE
npm install
npm run dev      # 开发模式，默认 http://localhost:5173
```

开发期 Vite 已配置代理，把 `/api` 请求转发到 `http://127.0.0.1:8080`，无需处理跨域 Cookie 问题。

生产构建：

```bash
npm run build    # 产物输出到 dist/
npm run preview  # 本地预览构建产物
```

### 3. 启动顺序

1. 启动 Redis；
2. 启动后端（`go run ./cmd/server -config config.yaml`）；
3. 启动前端（`npm run dev`）；
4. 浏览器打开 `http://localhost:5173`，用 `admin / ems!123` 登录。

## 运行测试

```bash
cd BE
# 确保 Redis 已启动；测试使用 config.test.yaml（独立 SQLite 与 Redis DB 1）
python3 tests/test_api.py

# 若后端服务已手动启动：
set EMS_SKIP_START=1
python3 tests/test_api.py
```

## 功能模块速览

- **员工花名册**：增删员工、脱敏列表、合同到期前 30 天预警、敏感信息二次验密查看。
- **考勤与请假**：年假/病假/调休额度管理，0.5 天最小步长，员工申请 + CEO 一键审批。
- **薪酬算薪**：维护薪酬档案，月度一键算薪（内置深圳五险一金比例与累计预扣个税），电子工资条二次验密查看。
- **资产管理**：录入/指派/回收高价值设备，按状态或领用人盘点。

权限角色两种：`admin`（CEO/创始人，全功能）与 `employee`（普通员工，仅看本人信息、请假、查工资条）。
