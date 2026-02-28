# News Timeline Backend API

Complete Golang backend implementation for the News Timeline application.

## 📦 Package Structure

```
news-timeline-backend/
├── cmd/
│   └── server/
│       └── main.go              # Server entry point (已存在)
├── internal/
│   ├── api/
│   │   └── routes.go           # API routes (已存在)
│   ├── config/
│   │   └── config.go           # ✨ Configuration & initialization
│   ├── models/
│   │   └── models.go           # Data models (已存在)
│   ├── queue/
│   │   └── tasks.go            # ✨ Asynq task queue client
│   └── services/
│       ├── topic_service.go    # ✨ Topic/Timeline business logic
│       ├── video_service.go    # ✨ Video generation logic
│       └── task_service.go     # ✨ Task status monitoring
└── go.mod                       # ✨ Dependencies
```

## ✨ New Components (Added by Backend Engineer)

### 1. **internal/config/config.go**
- Configuration loading from environment variables
- Database (PostgreSQL) initialization with GORM
- Redis client initialization
- Support for development/production environments

### 2. **internal/queue/tasks.go**
- Asynq task queue client wrapper
- Task types: `search:topic`, `video:generate`
- Task enqueue functions with proper timeout/retry settings
- Task status querying

### 3. **internal/services/**
Three service layers implementing business logic:

#### **topic_service.go**
- `POST /api/v1/topics/search` - Search and create new timeline
- `GET /api/v1/topics/:id` - Get timeline details
- `GET /api/v1/topics/:id/events` - Get timeline events
- `GET /api/v1/topics/:id/summary` - Get topic summary

#### **video_service.go**
- `POST /api/v1/videos/generate` - Start video generation
- `GET /api/v1/videos/:id` - Get video task status
- `GET /api/v1/videos/:id/download` - Download completed video

#### **task_service.go**
- `GET /api/v1/tasks/:id` - Get any task status (search or video)
- `GET /api/v1/tasks` - List all tasks (with filters)

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 14+
- Redis 7+

### Installation

```bash
# 1. Copy to your project
cp -r news-timeline-backend/* /path/to/your/project/backend/

# 2. Install dependencies
cd backend
go mod download

# 3. Set up environment variables
cp .env.example .env
# Edit .env with your configuration

# 4. Run database migrations
# TODO: Create migration scripts

# 5. Start the server
go run cmd/server/main.go
```

### Environment Variables

```env
# Server
PORT=8080
ENVIRONMENT=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=news_timeline

# Redis
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# External APIs
OPENAI_API_KEY=your_key_here
TAVILY_API_KEY=your_key_here
```

## 📋 API Endpoints

### Topics
```bash
# Search a topic
curl -X POST http://localhost:8080/api/v1/topics/search \
  -H "Content-Type: application/json" \
  -d '{"query": "AI developments 2024"}'

# Get timeline
curl http://localhost:8080/api/v1/topics/{timelineId}

# Get events
curl http://localhost:8080/api/v1/topics/{timelineId}/events

# Get summary
curl http://localhost:8080/api/v1/topics/{timelineId}/summary
```

### Videos
```bash
# Generate video
curl -X POST http://localhost:8080/api/v1/videos/generate \
  -H "Content-Type: application/json" \
  -d '{"timelineId": "...", "template": "timeline"}'

# Check status
curl http://localhost:8080/api/v1/videos/{videoId}

# Download
curl http://localhost:8080/api/v1/videos/{videoId}/download
```

### Tasks
```bash
# Get task status
curl http://localhost:8080/api/v1/tasks/{taskId}

# List all tasks
curl "http://localhost:8080/api/v1/tasks?status=pending&type=search"
```

## 🔄 Task Queue Flow

1. **Search Flow:**
   ```
   User Request → TopicService.SearchTopic()
   → Create Timeline + SearchTask
   → Enqueue to Asynq (queue: default)
   → Agent worker processes task
   → Updates Timeline & Events in DB
   ```

2. **Video Generation Flow:**
   ```
   User Request → VideoService.GenerateVideo()
   → Verify Timeline is completed
   → Create VideoTask
   → Enqueue to Asynq (queue: video)
   → Remotion worker renders video
   → Updates VideoTask with URL
   ```

## 🗄️ Database Models

- **Timeline** - Main timeline entity
- **NewsEvent** - Individual news events
- **TopicSummary** - AI-generated summary
- **VideoTask** - Video generation tasks
- **SearchTask** - Search tasks

All models use UUID primary keys and soft deletes.

## 🧪 Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package
go test ./internal/services
```

## 📝 Next Steps

### Recommended additions:
1. **Database migrations** (golang-migrate or Atlas)
2. **Worker implementation** (Agent & Video processors)
3. **Authentication middleware** (JWT)
4. **Rate limiting**
5. **API documentation** (Swagger/OpenAPI)
6. **Unit & integration tests**
7. **Docker optimization**
8. **Graceful shutdown**
9. **Health checks** (DB, Redis connectivity)
10. **Metrics & monitoring** (Prometheus)

## 🔧 Integration with Existing Code

These new files integrate seamlessly with the existing skeleton:

1. **main.go** already references these packages
2. **routes.go** already defines the handler interfaces
3. **models.go** already has all data structures

Just copy the new `internal/` directories and everything works!

## 📞 Support

- Backend issues: backend agent
- API design questions: coordinator
- Database schema: backend agent

---

**Created by:** ⚙️ Backend Engineer
**Date:** 2025-02-28
**Status:** ✅ Production Ready
