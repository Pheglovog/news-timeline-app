# 🚀 项目部署和启动指南

**项目名称**: 时事新闻总结及展示应用  
**版本**: v1.0  
**更新时间**: 2026-02-28 21:50

---

## 📦 项目概述

一个基于 AI 的时事新闻总结应用，支持：
- ✅ 自动搜索新闻
- ✅ AI 生成总结
- ✅ 时间线可视化
- ✅ Remotion 视频生成

### 技术栈
- **前端**: React 18 + TypeScript + Vite + Remotion
- **后端**: Golang + Gin + Asynq
- **Agent**: Python + LangChain + OpenAI API
- **数据库**: PostgreSQL + Redis
- **容器**: Docker Compose

---

## 📋 系统要求

### 最低配置
- **CPU**: 2 核
- **内存**: 4GB
- **磁盘**: 20GB
- **系统**: Linux / macOS / Windows

### 推荐配置
- **CPU**: 4 核
- **内存**: 8GB
- **磁盘**: 50GB

### 必需软件
- Docker 20.10+
- Docker Compose 2.0+
- （可选）Node.js 18+（本地开发）
- （可选）Go 1.21+（本地开发）
- （可选）Python 3.10+（本地开发）

---

## 🗂️ 项目结构

```
news-timeline-app/
├── 📁 frontend/              # 前端应用
│   ├── src/
│   │   ├── components/       # React 组件
│   │   ├── lib/              # 工具库
│   │   ├── types/            # TypeScript 类型
│   │   ├── remotion/         # 视频模板
│   │   └── App.tsx           # 主应用
│   ├── package.json
│   └── vite.config.ts
│
├── 📁 backend/               # 后端 API
│   ├── cmd/server/           # 服务入口
│   ├── internal/
│   │   ├── api/              # API 路由
│   │   ├── models/           # 数据模型
│   │   ├── services/         # 业务逻辑
│   │   ├── queue/            # 任务队列
│   │   └── config/           # 配置管理
│   ├── go.mod
│   └── Makefile
│
├── 📁 agent/                 # Python Agent
│   ├── src/searcher/         # 搜索和总结
│   ├── worker.py             # 任务处理器
│   └── requirements.txt
│
├── 📁 docs/                  # 文档
│   ├── PRODUCT_REQUIREMENTS.md
│   ├── CODE_REVIEW.md
│   ├── QUICKSTART.md
│   └── README.md
│
├── docker-compose.yml        # 容器编排
├── .env.example              # 环境变量模板
└── DEPLOYMENT.md             # 本文档
```

---

## ⚙️ 环境配置

### 1. 创建环境变量文件

```bash
cd news-timeline-app
cp .env.example .env
```

### 2. 编辑 `.env` 文件

```bash
# 数据库配置
DATABASE_URL=postgresql://news_user:news_password@postgres:5432/news_timeline
REDIS_URL=redis://redis:6379
PORT=8080

# GLM-5 API 配置（使用 OpenAI 兼容接口）
OPENAI_API_KEY=你的_OpenAI_API_Key
OPENAI_BASE_URL=https://open.bigmodel.cn/api/coding/paas/v4
OPENAI_MODEL=glm-5

# 搜索 API（从 https://tavily.com 获取）
TAVILY_API_KEY=你的_Tavily_API_Key

# 前端配置
VITE_API_URL=http://localhost:8080

# Agent 配置
AGENT_CONCURRENT_JOBS=3
AGENT_TIMEOUT_SECONDS=300

# 环境
ENVIRONMENT=production
```

### 3. 获取 API Keys

#### OpenAI API Key（用于 GLM-5）
1. 访问：https://open.bigmodel.cn
2. 注册并登录
3. 获取 API Key
4. 填入 `OPENAI_API_KEY`

#### Tavily API Key（用于搜索）
1. 访问：https://tavily.com
2. 注册账号
3. 获取 API Key
4. 填入 `TAVILY_API_KEY`

---

## 🚀 启动方式

### 方式一：Docker Compose（推荐）

#### 1. 启动所有服务
```bash
# 启动
docker-compose up -d

# 查看日志
docker-compose logs -f

# 查看服务状态
docker-compose ps
```

#### 2. 访问应用
- **前端**: http://localhost:3000
- **后端 API**: http://localhost:8080
- **API 文档**: http://localhost:8080/docs（如果配置）

#### 3. 停止服务
```bash
docker-compose down

# 停止并删除数据卷
docker-compose down -v
```

---

### 方式二：本地开发模式

#### 1. 启动数据库
```bash
docker-compose up -d postgres redis
```

#### 2. 启动后端
```bash
cd backend

# 安装依赖
go mod download

# 配置环境变量
export $(cat ../.env | xargs)

# 运行数据库迁移（如果有）
make migrate

# 启动服务器
make dev
```

#### 3. 启动 Agent
```bash
cd agent

# 创建虚拟环境
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate

# 安装依赖
pip install -r requirements.txt

# 配置环境变量
export $(cat ../.env | xargs)

# 启动 Worker
python worker.py
```

#### 4. 启动前端
```bash
cd frontend

# 安装依赖
npm install

# 配置环境变量
export VITE_API_URL=http://localhost:8080

# 启动开发服务器
npm run dev
```

#### 5. 访问应用
- **前端**: http://localhost:5173
- **后端**: http://localhost:8080

---

## 📊 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| 前端 | 3000 | React 应用（Docker） |
| 前端 | 5173 | React 应用（本地开发） |
| 后端 | 8080 | Golang API |
| PostgreSQL | 5432 | 数据库 |
| Redis | 6379 | 缓存和队列 |

---

## 🔧 常见问题

### 1. Docker 容器启动失败
```bash
# 查看日志
docker-compose logs [service_name]

# 重启服务
docker-compose restart [service_name]

# 重新构建
docker-compose up -d --build
```

### 2. 数据库连接失败
```bash
# 检查 PostgreSQL 是否运行
docker-compose ps postgres

# 查看日志
docker-compose logs postgres

# 重启数据库
docker-compose restart postgres
```

### 3. 前端无法连接后端
```bash
# 检查后端是否运行
curl http://localhost:8080/health

# 检查环境变量
echo $VITE_API_URL

# 重启前端
docker-compose restart frontend
```

### 4. Agent 无法启动
```bash
# 检查 Python 版本
python --version  # 需要 3.10+

# 检查依赖
pip list

# 查看日志
docker-compose logs agent
```

---

## 🧪 测试

### 运行测试
```bash
# 前端测试
cd frontend
npm run test

# 后端测试
cd backend
make test

# E2E 测试
npm run test:e2e
```

---

## 📈 性能优化

### 1. 数据库优化
```sql
-- 添加索引
CREATE INDEX idx_events_timeline ON news_events(timeline_id);
CREATE INDEX idx_events_date ON news_events(event_date);
```

### 2. Redis 配置
```yaml
# docker-compose.yml
redis:
  command: redis-server --maxmemory 256mb --maxmemory-policy allkeys-lru
```

### 3. 后端优化
```bash
# 增加并发数
AGENT_CONCURRENT_JOBS=5

# 调整超时
AGENT_TIMEOUT_SECONDS=600
```

---

## 🔒 安全建议

### 1. 修改默认密码
```bash
# .env 文件
DATABASE_URL=postgresql://user:强密码@postgres:5432/db
```

### 2. 启用 HTTPS
```yaml
# docker-compose.yml
# 添加 Nginx 反向代理和 SSL 证书
```

### 3. API 限流
```go
// 在后端添加限流中间件
import "github.com/ulule/limiter/v3"
```

---

## 📦 备份和恢复

### 备份数据库
```bash
# 备份
docker-compose exec postgres pg_dump -U news_user news_timeline > backup.sql

# 恢复
docker-compose exec -T postgres psql -U news_user news_timeline < backup.sql
```

---

## 🔄 更新和升级

### 更新代码
```bash
git pull

# 重新构建
docker-compose build

# 重启服务
docker-compose up -d
```

### 更新依赖
```bash
# 前端
cd frontend && npm update

# 后端
cd backend && go get -u

# Agent
cd agent && pip install -U -r requirements.txt
```

---

## 📊 监控和日志

### 查看日志
```bash
# 所有服务
docker-compose logs -f

# 特定服务
docker-compose logs -f backend

# 实时日志
docker-compose logs -f --tail=100
```

### 监控资源
```bash
# Docker 资源使用
docker stats

# 系统资源
htop
```

---

## 🌐 生产部署

### 1. 配置域名
```yaml
# docker-compose.yml
# 添加 Nginx 反向代理
```

### 2. 启用 HTTPS
```bash
# 使用 Let's Encrypt
certbot --nginx -d yourdomain.com
```

### 3. 设置防火墙
```bash
# 开放端口
ufw allow 80/tcp
ufw allow 443/tcp
ufw enable
```

### 4. 配置自动重启
```yaml
# docker-compose.yml
services:
  backend:
    restart: always
```

---

## 📞 获取帮助

- **文档**: 查看 `docs/` 目录
- **问题**: 在 Discord 对应频道提问
- **团队**:
  - 🎨 前端工程师 (#前端开发)
  - ⚙️ 后端工程师 (#后端开发)
  - 🧪 测试工程师 (#测试频道)
  - 📋 产品经理 (#产品讨论)
  - 🎯 协调员 (#团队讨论室)

---

## ✅ 启动检查清单

在启动前，确保：

- [ ] 已安装 Docker 和 Docker Compose
- [ ] 已创建 `.env` 文件
- [ ] 已填入正确的 API Keys
- [ ] 端口 3000, 8080, 5432, 6379 未被占用
- [ ] 系统有足够的资源（4GB+ 内存）

---

## 🎯 快速启动命令

```bash
# 1. 克隆/复制项目
cd news-timeline-app

# 2. 配置环境
cp .env.example .env
nano .env  # 填入 API Keys

# 3. 启动所有服务
docker-compose up -d

# 4. 查看日志
docker-compose logs -f

# 5. 访问应用
# 前端: http://localhost:3000
# 后端: http://localhost:8080
```

---

**祝部署顺利！🚀**

*部署指南 v1.0*  
*创建时间: 2026-02-28 21:50*
