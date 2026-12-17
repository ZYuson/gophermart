# TodoList(此项目用于个人学习)

支持网页登录的个人待办事项管理系统。

## 技术栈

- **后端**：Go、go-zero、GORM
- **数据库**：MySQL 8.4
- **前端**：HTML / CSS / JavaScript（原生）
- **部署与文档**：Docker Compose、Nginx、Apifox（OpenAPI 3.0）

## 目录结构

```text
todolist/
├── todolist.go              # 服务入口
├── todolist.api             # API 定义
├── etc/todolist-api.yaml    # 服务配置
├── internal/
│   ├── handler/             # HTTP 路由与处理器
│   ├── logic/               # 业务逻辑
│   ├── store/               # 数据库读写
│   ├── model/               # 数据表模型
│   ├── middleware/          # 鉴权中间件
│   ├── session/             # Cookie 与会话工具
│   ├── validate/            # 参数校验
│   ├── apperr/              # 错误处理
│   ├── httputil/            # 请求解析与响应封装
│   ├── svc/                 # 依赖上下文
│   └── types/               # 请求/响应结构体
├── web/                     # 前端页面
├── deploy/nginx.conf        # Nginx 配置
├── docs/
│   ├── db/schema.sql        # 建表脚本
│   └── apifox/              # 接口文档与 OpenAPI 定义
├── Dockerfile
└── compose.yaml
```

## 快速启动

环境要求：已安装 Docker 与 Docker Compose。

```bash
# 1. 复制环境变量配置（按需修改 .env 中的 MYSQL_ROOT_PASSWORD）
cp .env.example .env

# 2. 构建并启动服务（首次启动自动完成建表）
docker compose up -d --build
```

启动后：
- 前端页面：http://127.0.0.1:3001
- 后端 API（Apifox 调试地址）：http://127.0.0.1:8888

```bash
# 停止 / 重启（保留数据）
docker compose stop
docker compose start
```

## 接口一览

接口定义可直接导入 [`docs/apifox/todolist.openapi.json`](docs/apifox/todolist.openapi.json) 进行调试。

| 模块 | 方法 | 路径 | 说明 | 需要登录 |
| --- | --- | --- | --- | --- |
| 认证 | `POST` | `/api/auth/register` | 注册账号 | 否 |
| 认证 | `POST` | `/api/auth/login` | 登录并下发 `todolist_sid` Cookie | 否 |
| 认证 | `POST` | `/api/auth/logout` | 退出登录并清除 Cookie | 否（幂等） |
| 用户 | `GET` | `/api/users/me` | 查询当前用户信息 | 是 |
| 用户 | `PUT` | `/api/users/me` | 修改昵称与邮箱 | 是 |
| 用户 | `PUT` | `/api/users/password` | 修改密码（失效全部会话） | 是 |
| 待办 | `GET` | `/api/todos` | 分页查询待办（支持筛选 / 搜索 / 排序） | 是 |
| 待办 | `POST` | `/api/todos` | 创建待办 | 是 |
| 待办 | `GET` | `/api/todos/{id}` | 查询待办详情 | 是 |
| 待办 | `PUT` | `/api/todos/{id}` | 全量更新待办 | 是 |
| 待办 | `DELETE` | `/api/todos/{id}` | 删除待办 | 是 |
