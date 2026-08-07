# Spire

基于 Go 的 REST API 后端服务，提供用户注册、登录、JWT 认证及用户管理功能。

## 技术栈

| 层级 | 技术 |
|------|------|
| 语言 | Go 1.26+ |
| HTTP 框架 | [Gin](https://github.com/gin-gonic/gin) |
| ORM | [GORM](https://gorm.io/) + MySQL |
| 缓存 | [go-redis](https://github.com/go-redis/redis) |
| 认证 | [golang-jwt](https://github.com/golang-jwt/jwt) + bcrypt |
| API 文档 | [Swaggo](https://github.com/swaggo/swag) |
| 日志 | `log/slog`（按日滚动） |

## 项目结构

```
├── server/                     # 后端服务
│   ├── cmd/server/main.go      # 入口
│   ├── internal/
│   │   ├── configs/            # 配置加载
│   │   ├── router/             # 路由定义
│   │   ├── handler/            # HTTP 处理
│   │   ├── service/            # 业务逻辑
│   │   ├── repository/         # 数据访问
│   │   ├── models/             # 数据模型
│   │   ├── middleware/         # 中间件（JWT、CORS）
│   │   ├── dtos/               # 请求/响应结构体
│   │   └── utils/              # 工具函数
│   ├── pkg/
│   │   ├── database/           # MySQL、Redis 连接
│   │   └── logger/             # 日志
│   ├── docs/                   # Swagger 文档
│   └── Makefile
└── front/                      # 前端（规划中）
```

## 快速开始

### 前置依赖

- Go 1.26+
- MySQL
- Redis

### 启动

```bash
cd server

# 复制并编辑配置
cp .env.example .env

# 运行
make run
# 或者
go run ./cmd/server/main.go
```

服务启动后访问 `http://localhost:8080`，Swagger 文档位于 `/swagger/index.html`。

## API 接口

### 公开接口

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/health` | 健康检查 |
| `POST` | `/api/v1/auth/register` | 用户注册 |
| `POST` | `/api/v1/auth/login` | 用户登录 |
| `POST` | `/api/v1/auth/refresh` | 刷新令牌 |

### 认证接口（需 Bearer Token）

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/v1/profile` | 获取用户信息 |
| `POST` | `/api/v1/logout` | 退出登录 |

## 配置说明

所有配置通过 `server/.env` 管理：

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `SERVER_PORT` | 服务端口 | `8080` |
| `SERVER_MODE` | Gin 模式 | `debug` |
| `DB_HOST` / `DB_PORT` / `DB_USER` / `DB_PASSWORD` / `DB_NAME` | MySQL 连接 | `localhost:3306` |
| `REDIS_HOST` / `REDIS_PORT` / `REDIS_PASSWORD` / `REDIS_DB` | Redis 连接 | `localhost:6379` |
| `JWT_SECRET` | JWT 签名密钥 | `default-secret` |
| `ACCESS_TOKEN_EXPIRE` | 访问令牌过期（分钟） | `15` |
| `REFRESH_TOKEN_EXPIRE` | 刷新令牌过期（小时） | `720` |

## Makefile 命令

```bash
make build     # 编译
make run       # 编译并运行
make test      # 运行测试
make swagger   # 生成 Swagger 文档
make clean     # 清理构建产物
```

## License

[MIT](LICENSE)
