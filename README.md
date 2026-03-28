# ERP系统代码

基于技术架构文档和业务逻辑文档生成的完整ERP系统代码。

## 项目结构

```
erp-code/
├── backend-go/          # Go后端服务 (Gin + GORM)
│   ├── cmd/            # 主程序入口
│   ├── internal/       # 内部代码
│   │   ├── handler/    # HTTP处理器
│   │   ├── service/    # 业务逻辑层
│   │   ├── repository/ # 数据访问层
│   │   ├── model/      # 数据模型
│   │   └── middleware/ # 中间件
│   ├── pkg/            # 公共包
│   ├── config/         # 配置文件
│   ├── Dockerfile      # Docker构建文件
│   └── go.mod          # Go模块定义
│
├── ai-service/          # Python AI服务 (FastAPI)
│   ├── app/            # 应用代码
│   │   ├── api/        # API路由
│   │   ├── core/       # 核心配置
│   │   ├── models/     # 数据模型
│   │   └── services/   # AI服务实现
│   ├── Dockerfile      # Docker构建文件
│   └── requirements.txt # Python依赖
│
├── frontend/            # 前端微前端项目
│   ├── main-app/       # 基座应用 (qiankun)
│   │   ├── src/        # 源代码
│   │   ├── Dockerfile  # Docker构建文件
│   │   └── package.json
│   ├── finance-app/    # 财务模块
│   └── hr-app/         # 人力模块
│
├── docker-compose.yml   # Docker Compose配置
└── README.md           # 项目说明
```

## 技术栈

### 后端
- **语言**: Go 1.21+
- **框架**: Gin (Web框架) + Kratos (微服务)
- **ORM**: GORM
- **数据库**: PostgreSQL 15+
- **缓存**: Redis 7+
- **消息队列**: Apache Kafka

### AI服务
- **语言**: Python 3.11+
- **框架**: FastAPI
- **AI/ML**: PyTorch, Transformers, scikit-learn, XGBoost
- **NLP**: spaCy, LangChain
- **CV**: OpenCV, PaddleOCR

### 前端
- **框架**: React 18 + TypeScript
- **微前端**: qiankun
- **构建工具**: Vite 5
- **状态管理**: Zustand
- **UI组件库**: Ant Design 5
- **样式**: SCSS + CSS Modules

## 快速开始

### 1. 环境要求
- Docker 20.10+
- Docker Compose 2.0+
- Go 1.21+ (本地开发)
- Python 3.11+ (本地开发)
- Node.js 18+ (本地开发)

### 2. 使用Docker Compose启动

```bash
# 克隆项目
cd erp-code

# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f
```

### 3. 本地开发

#### 后端 (Go)
```bash
cd backend-go

# 安装依赖
go mod download

# 运行
go run cmd/main.go
```

#### AI服务 (Python)
```bash
cd ai-service

# 创建虚拟环境
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate

# 安装依赖
pip install -r requirements.txt

# 运行
uvicorn app.main:app --reload
```

#### 前端
```bash
cd frontend

# 安装所有依赖
npm run install:all

# 启动所有服务
npm run dev
```

## 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| PostgreSQL | 5432 | 数据库 |
| Redis | 6379 | 缓存 |
| Go后端 | 8080 | API服务 |
| AI服务 | 8000 | AI能力服务 |
| 前端 | 5173 | Web应用 |

## API文档

- Go后端API: http://localhost:8080/api/v1
- AI服务API: http://localhost:8000/docs

## 数据库初始化

```bash
# 进入PostgreSQL容器
docker exec -it erp-postgres psql -U postgres -d erp_db

# 执行初始化脚本（首次启动自动执行）
```

## 部署

### 生产环境部署

```bash
# 构建镜像
docker-compose -f docker-compose.yml -f docker-compose.prod.yml build

# 部署
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

## 监控

- 应用监控: Prometheus + Grafana
- 日志收集: ELK Stack
- 链路追踪: Jaeger

## 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 创建 Pull Request

## 许可证

[MIT](LICENSE)
