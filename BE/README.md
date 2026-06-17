# EMS — Employee Management System (Backend)

Gin + SQLite + Redis 后端，面向 <10 人初创团队的员工管理系统。

## 前置依赖

- Go 1.22+
- Redis（本地 `127.0.0.1:6379`）
- Python 3（集成测试）

## 快速启动

```bash
go mod tidy
go run ./cmd/server -config config.yaml
```

默认管理员：`admin` / `ems!123`

## 配置

见 `config.yaml`：

- `env: debug` — Cookie 不带 Secure，便于本地 HTTP 调试
- `env: live` — Cookie 启用 Secure（需 HTTPS）

## 运行测试

```bash
# 确保 Redis 已启动
python3 tests/test_api.py
```

测试会使用 `config.test.yaml`（独立 SQLite 文件 `data/test_ems.db`、Redis DB 1），并自动启动服务。

若服务已手动启动：

```bash
set EMS_SKIP_START=1
python3 tests/test_api.py
```

## 项目结构（MMVC）

```
cmd/server/          入口
internal/model/      ORM 模型与数据库
internal/manager/    业务逻辑
internal/controller/ 编排层
internal/view/       Gin HTTP Handler
internal/middleware/ 认证与 RBAC
internal/pkg/        公共组件
tests/               Python 集成测试
```

## API 文档

完整规格见 `UPDATE.MD`。
