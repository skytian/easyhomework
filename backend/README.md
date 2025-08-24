# 家庭作业管理平台后端服务

基于 Golang + Gin + Supabase 的后端API服务。

## 技术栈

- **语言**: Go 1.21+
- **框架**: Gin Web Framework
- **数据库**: Supabase (PostgreSQL)
- **认证**: JWT
- **文件存储**: Supabase Storage
- **AI服务**: 支持第三方AI API集成

## 项目结构

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # 应用入口
├── internal/
│   ├── config/
│   │   └── config.go            # 配置管理
│   ├── middleware/
│   │   ├── auth.go              # JWT认证中间件
│   │   ├── cors.go              # CORS中间件
│   │   └── logger.go            # 日志中间件
│   ├── handler/
│   │   ├── auth.go              # 认证相关处理器
│   │   ├── homework.go          # 作业相关处理器
│   │   ├── file.go              # 文件上传处理器
│   │   └── ai.go                # AI服务处理器
│   ├── service/
│   │   ├── auth.go              # 认证服务
│   │   ├── homework.go          # 作业服务
│   │   ├── file.go              # 文件服务
│   │   └── ai.go                # AI服务
│   ├── repository/
│   │   ├── user.go              # 用户数据访问
│   │   ├── homework.go          # 作业数据访问
│   │   └── family.go            # 家庭数据访问
│   ├── model/
│   │   ├── user.go              # 用户模型
│   │   ├── homework.go          # 作业模型
│   │   └── response.go          # 响应模型
│   └── database/
│       └── supabase.go          # Supabase连接
├── pkg/
│   ├── jwt/
│   │   └── jwt.go               # JWT工具
│   └── utils/
│       └── response.go          # 响应工具
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

## 快速开始

### 1. 环境要求

- Go 1.21 或更高版本
- Supabase 项目

### 2. 安装依赖

```bash
cd backend
go mod tidy
```

### 3. 配置环境变量

```bash
cp .env.example .env
```

编辑 `.env` 文件，填入实际的配置信息：

```env
# Supabase配置
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=your-anon-key
SUPABASE_SERVICE_KEY=your-service-key

# JWT密钥
JWT_SECRET=your-jwt-secret-key

# AI API配置（可选）
AI_API_KEY=your-ai-api-key

# 服务器配置
PORT=8080
```

### 4. 运行服务

```bash
go run cmd/server/main.go
```

服务将在 `http://localhost:8080` 启动。

## API 接口

### 认证相关

- `POST /api/auth/login` - 用户登录
- `GET /api/auth/me` - 获取当前用户信息

### 作业管理

- `GET /api/homework` - 获取作业列表
- `POST /api/homework` - 创建作业（仅父母）
- `GET /api/homework/:id` - 获取作业详情
- `POST /api/homework/:id/submit` - 提交作业
- `POST /api/homework/:id/review` - 批改作业（仅父母）

### 文件上传

- `POST /api/files/upload` - 上传文件

### AI服务

- `POST /api/ai/generate-homework` - AI生成作业（仅父母）

### 健康检查

- `GET /health` - 服务健康状态

## 开发指南

### 添加新的API接口

1. 在 `internal/model/` 中定义数据模型
2. 在 `internal/repository/` 中实现数据访问层
3. 在 `internal/service/` 中实现业务逻辑
4. 在 `internal/handler/` 中实现HTTP处理器
5. 在 `cmd/server/main.go` 中注册路由

### 数据库迁移

数据库表结构和初始数据请参考 Supabase 配置指南。

### 测试

```bash
# 运行测试
go test ./...

# 运行测试并显示覆盖率
go test -cover ./...
```

## 部署

### Docker 部署

```bash
# 构建镜像
docker build -t easyhomework-backend .

# 运行容器
docker run -p 8080:8080 --env-file .env easyhomework-backend
```

### 云平台部署

支持部署到 Railway、Vercel、Heroku 等云平台。具体配置请参考部署文档。

## 环境变量说明

| 变量名 | 说明 | 必需 | 默认值 |
|--------|------|------|--------|
| SUPABASE_URL | Supabase项目URL | 是 | - |
| SUPABASE_ANON_KEY | Supabase匿名密钥 | 是 | - |
| SUPABASE_SERVICE_KEY | Supabase服务密钥 | 否 | - |
| JWT_SECRET | JWT签名密钥 | 是 | - |
| AI_API_KEY | AI服务API密钥 | 否 | - |
| PORT | 服务端口 | 否 | 8080 |
| GIN_MODE | Gin运行模式 | 否 | debug |

## 故障排除

### 常见问题

1. **数据库连接失败**
   - 检查 Supabase URL 和密钥是否正确
   - 确认网络连接正常

2. **JWT认证失败**
   - 检查 JWT_SECRET 是否设置
   - 确认token格式正确

3. **文件上传失败**
   - 检查文件大小是否超过限制
   - 确认文件类型是否支持

### 日志查看

服务运行时会输出详细的日志信息，包括：
- HTTP请求日志
- 数据库操作日志
- 错误信息

## 贡献指南

1. Fork 项目
2. 创建功能分支
3. 提交更改
4. 推送到分支
5. 创建 Pull Request

## 许可证

MIT License