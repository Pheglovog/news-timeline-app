# 🐛 代码审查报告 - 潜在问题分析

**审查时间**: 2026-02-28 21:35  
**审查人**: 🎯 团队协调员

---

## ⚠️ 发现的潜在问题

### 🔴 高优先级（P0 - 必须修复）

#### 1. **前端：内存泄漏风险**
**位置**: `frontend/src/App.tsx`  
**问题**: `pollTaskStatus` 中使用 `setTimeout` 但没有清理机制

```typescript
// 当前代码
const pollTaskStatus = async (taskId: string) => {
  const poll = async () => {
    // ...
    setTimeout(() => poll(), 2000); // ❌ 没有清理
  };
  poll();
};
```

**影响**: 组件卸载后仍然会继续轮询，导致内存泄漏和不必要的 API 调用

**修复方案**:
```typescript
useEffect(() => {
  let timeoutId: NodeJS.Timeout;
  
  const poll = async () => {
    const status = await apiClient.getTaskStatus(taskId);
    if (status.status === 'processing') {
      timeoutId = setTimeout(() => poll(), 2000);
    }
  };
  
  poll();
  
  // 清理函数
  return () => {
    if (timeoutId) clearTimeout(timeoutId);
  };
}, [taskId]);
```

---

#### 2. **Agent：API Key 硬编码**
**位置**: `agent/src/searcher/web_search.py`  
**问题**: API Key 硬编码在代码中

```python
# 当前代码
payload = {
    "api_key": "YOUR_TAVILY_API_KEY",  # ❌ 硬编码
    ...
}
```

**影响**: 
- 安全风险：API Key 泄露
- 难以维护：每个环境需要修改代码

**修复方案**:
```python
import os

payload = {
    "api_key": os.getenv("TAVILY_API_KEY"),  # ✅ 从环境变量读取
    ...
}
```

---

#### 3. **后端：缺少数据库事务**
**位置**: `backend/internal/services/topic_service.go`  
**问题**: 创建时间线和任务没有使用事务

**影响**: 如果中间步骤失败，可能导致数据不一致

**修复方案**: 使用数据库事务包裹整个操作

---

### 🟡 中优先级（P1 - 应该修复）

#### 4. **前端：缺少错误边界**
**位置**: `frontend/src/App.tsx`  
**问题**: 没有全局错误边界处理

**影响**: 组件错误会导致整个应用崩溃

**修复方案**: 添加 ErrorBoundary 组件

---

#### 5. **前端：TypeScript 类型不完整**
**位置**: `frontend/src/App.tsx`  
**问题**: `searchMutation.mutate` 没有明确的类型定义

**修复方案**: 定义完整的 mutation 类型

---

#### 6. **Agent：缺少重试机制**
**位置**: `agent/src/searcher/web_search.py`  
**问题**: 网络请求失败时没有重试

**修复方案**: 添加指数退避重试机制

---

### 🟢 低优先级（P2 - 可以优化）

#### 7. **前端：轮询间隔固定**
**位置**: `frontend/src/App.tsx`  
**问题**: 固定 2 秒轮询，没有自适应调整

**优化方案**: 根据任务状态动态调整轮询间隔

---

#### 8. **后端：缺少请求限流**
**位置**: `backend/internal/api/routes.go`  
**问题**: 没有实现 API 限流

**影响**: 可能被恶意请求攻击

**优化方案**: 使用中间件实现限流

---

#### 9. **Agent：缺少并发控制**
**位置**: `agent/worker.py`  
**问题**: 没有并发任务数量限制

**优化方案**: 使用信号量控制并发数

---

## 🔧 建议的修复顺序

### Phase 1 - 立即修复（今天）
1. ✅ 修复前端内存泄漏（P0）
2. ✅ 修复 Agent API Key 硬编码（P0）
3. ✅ 添加数据库事务（P0）

### Phase 2 - 尽快修复（明天）
4. 添加前端错误边界（P1）
5. 完善 TypeScript 类型（P1）
6. 添加 Agent 重试机制（P1）

### Phase 3 - 优化（后续）
7. 优化轮询策略（P2）
8. 添加 API 限流（P2）
9. 添加并发控制（P2）

---

## 📝 代码质量建议

### 前端
- ✅ 添加 ESLint 和 Prettier
- ✅ 添加 Husky pre-commit hooks
- ✅ 添加更多单元测试
- ✅ 添加 E2E 测试

### 后端
- ✅ 添加 Go lint 检查
- ✅ 添加 API 文档（Swagger）
- ✅ 添加集成测试
- ✅ 添加性能监控

### Agent
- ✅ 添加类型注解（mypy）
- ✅ 添加单元测试（pytest）
- ✅ 添加日志记录
- ✅ 添加配置验证

---

## 🎯 下一步行动

### 立即执行
1. **前端工程师**: 修复内存泄漏 + 完善错误处理
2. **后端工程师**: 添加数据库事务
3. **Agent**: 修复 API Key 问题

### 代码审查
- 定期进行代码审查
- 使用自动化工具（ESLint, golangci-lint, mypy）
- 添加 CI/CD 检查

---

**报告完成！建议按优先级逐步修复这些问题。** 🚀
