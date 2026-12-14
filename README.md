# PMS · 项目管理系统

从 CMDB 的 `projects` 表拆出的独立系统。**只做项目档案**：基本信息 + 测试环境 + 正式环境。
按 Assets / IPMS / HRMS 同一套架构，端口 8088，路径 `/pms/`。

> 原则：项目档案以 PMS 为权威源；运行时与 CMDB 不互连数据库，迁移脚本是唯一允许跨库的地方。

## 1. 目录

```
PMS/
├── cmd/pmsd/                  # 后端入口（-hash-password 生成口令哈希）
├── internal/{config,auth,store,api}
├── configs/config.yaml.example  # 模板（入库）
├── configs/config.yaml          # 真实配置（不入库）
├── deployment/
│   ├── mysql/init.sql             # 独立 pms 库
│   ├── migrate_from_cmdb.py       # CMDB → PMS 离线迁移
│   ├── clear_cmdb_projects.sql    # CMDB 清列脚本（不执行，待稳定后手工跑）
│   ├── nginx/pms.conf
│   ├── linux/                     # start.sh + systemd
│   └── smoketest.py
├── web/                         # Vue3 + Element Plus（服务器 yarn build）
└── docs/系统与迁移设计.md       # 边界、迁移规则、清列时机
```

## 2. 快速开始

```bash
# 1. 建库
mysql < deployment/mysql/init.sql

# 2. 配置
cp configs/config.yaml.example configs/config.yaml
go run ./cmd/pmsd -hash-password      # 输入明文口令，把哈希粘进 config.yaml

# 3. 迁移存量（可选，按实际情况）
python3 deployment/migrate_from_cmdb.py --self-test
python3 deployment/migrate_from_cmdb.py --cmdb-dsn '...' --pms-dsn '...'   # 只读预览
python3 deployment/migrate_from_cmdb.py --cmdb-dsn '...' --pms-dsn '...' --apply

# 4. 后端
go build -o bin/pmsd ./cmd/pmsd && ./deployment/linux/start.sh

# 5. 前端（服务器构建）
cd web && yarn install && yarn build && cp -r dist/* /opt/pms/web/

# 6. Nginx：include /etc/nginx/snippets/pms.conf 到默认站点 server 块
```

访问 `http://192.168.4.19/pms/`。

## 3. 数据模型

单表 `projects`，26 个业务列原样继承 CMDB，`id` 保留作跨系统关联键。
新增 `created_at` / `updated_at`（CMDB 原表没有）。

字段分三组：
- **基本信息**：项目/子项目中英文名、版本库地址、负责人、状态
- **测试环境**：设备类型、有效期、公网/NAT/宿主机/虚拟机 IP 与端口、容器名与端口
- **正式环境**：设备类型、有效期、公网/宿主机/虚拟机 IP 与端口、容器端口、域名

## 4. API

前缀 `/pms/api/v1/`：

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/health` | 健康检查 |
| GET | `/auth/status` | 认证状态 |
| POST | `/auth/login` / `/auth/logout` | 登录 / 退出 |
| GET | `/dashboard` | 概览（总数 + 按状态分组） |
| GET | `/fields` | 26 列字段定义（前端动态表单用） |
| GET | `/projects?q=&projectName=&responsiblePerson=&projectStatus=&limit=&offset=` | 列表 |
| POST | `/projects` | 新建 |
| GET | `/projects/{id}` | 详情 |
| PUT | `/projects/{id}` | 修改 |
| DELETE | `/projects/{id}` | 删除（项目允许删除，与固定资产/员工不同） |

## 5. CMDB 清列（务必看）

**不在迁移当天做**。等 PMS 稳定运行后再执行 `deployment/clear_cmdb_projects.sql`：
清掉 `cmdb.projects` 全部 26 个业务列，**只保留 id，不删行**；执行前先 dump 备份。
本脚本只是产物，**未在任何数据库执行**。

本次**未修改 CMDB 任何代码**（按约定不动原 CMDB）。清列后 CMDB 的 `/project-infor` 页面会显示空，
下一步再决定是隐藏菜单入口还是改成跳 PMS 的链接。详见 `docs/系统与迁移设计.md`。

## 6. 验证状态

- `go build` / `go vet` / `go test`：通过
- 前端 `npm install && npm run build`：通过（1687 模块，扁平产物）
- 迁移脚本 `--self-test`：通过
- **真机端到端未跑**——按约定不私自动生产库

真机测试：`PMS_PASSWORD='口令' python3 deployment/smoketest.py --base-url http://192.168.4.19/pms/api/v1`

## 7. 端口总表

| 系统 | 路径 | 端口 |
|---|---|---|
| CMDB | /cmdb/ | 8089 |
| Assets | /assets/ | 8085 |
| IPMS | /ipms/ | 8086 |
| HRMS | /hrms/ | 8087 |
| **PMS** | **/pms/** | **8088** |
