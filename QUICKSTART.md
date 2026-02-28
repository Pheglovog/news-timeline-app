# 时事新闻总结应用 - 快速开始指南

## 🚀 5分钟快速启动

### 前置要求
- Node.js 18+
- Go 1.21+
- Python 3.10+
- Docker & Docker Compose
- API Keys: OpenAI, Tavily（或其他搜索 API）

### 第一步：配置环境变量

```bash
# 复制环境变量模板
cp .env.example .env

# 编辑 .env，填入你的 API Keys
nano .env
```

### 第二步：启动基础设施

```bash
# 启动 PostgreSQL 和 Redis
docker-compose up -d postgres redis

# 等待数据库启动（约10秒）
sleep 10
```

### 第三步：启动后端

```bash
cd backend

# 安装依赖
go mod download

# 运行数据库迁移
go run cmd/migrate/main.go

# 启动服务器
go run cmd/server/main.go
```

后端将在 http://localhost:8080 启动

### 第四步：启动 Agent

```bash
cd agent

# 创建虚拟环境
python -m venv venv
source venv/bin/activate  # Windows: venv\Scripts\activate

# 安装依赖
pip install -r requirements.txt

# 启动 Agent Worker
python worker.py
```

### 第五步：启动前端

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端将在 http://localhost:3000 启动

---

## 🎬 测试完整流程

### 1. 访问前端
打开浏览器：http://localhost:3000

### 2. 搜索话题
输入查询：`"AI行业发展"`

### 3. 查看时间线
等待处理完成（约 30-60 秒），查看生成的时间线

### 4. 生成视频（可选）
点击"生成视频"按钮，等待视频生成

---

## 📊 API 测试

### 测试搜索 API

```bash
# 搜索话题
curl -X POST http://localhost:8080/api/v1/topics/search \
  -H "Content-Type: application/json" \
  -d '{"query": "AI行业发展"}'

# 返回：{"taskId": "xxx", "status": "processing"}

# 查询任务状态
curl http://localhost:8080/api/v1/tasks/xxx

# 获取结果
curl http://localhost:8080/api/v1/topics/yyy
```

---

## 🔧 常见问题

### 1. 数据库连接失败
```bash
# 检查 PostgreSQL 是否运行
docker ps | grep postgres

# 重启数据库
docker-compose restart postgres
```

### 2. Agent 超时
检查 API Keys 是否正确配置：
```bash
cat .env | grep API_KEY
```

### 3. 前端无法连接后端
确认后端是否运行：
```bash
curl http://localhost:8080/health
```

---

## 🎨 Remotion 视频预览

```bash
cd frontend

# 预览视频模板
npm run remotion:preview

# 渲染视频
npm run remotion:render
```

---

## 📝 下一步

1. **定制化**
   - 修改 `frontend/src/remotion/` 中的视频模板
   - 调整 `agent/src/searcher/` 中的搜索策略

2. **部署**
   - 参考 `docs/deployment.md`
   - 使用 Docker Compose 部署到生产环境

3. **扩展功能**
   - 添加用户认证
   - 实现话题收藏
   - 支持多语言

---

## 🆘 获取帮助

- **文档**: 查看 `docs/` 目录
- **问题**: 提交 GitHub Issue
- **讨论**: 加入 Discord 社区

---

*祝开发愉快！🎉*
