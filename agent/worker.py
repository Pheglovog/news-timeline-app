"""
Agent Worker
监听任务队列，处理新闻搜索任务
"""

import asyncio
import json
import logging
import os
from typing import Dict

import asyncpg
import redis.asyncio as redis
from dotenv import load_dotenv

from src.searcher.web_search import NewsAgent

# 加载环境变量
load_dotenv()

# 配置日志
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)


class AgentWorker:
    """Agent 工作器"""

    def __init__(self):
        self.redis_client = None
        self.db_pool = None
        self.news_agent = None

    async def connect(self):
        """连接到 Redis 和 PostgreSQL"""
        # 连接 Redis
        redis_url = os.getenv("REDIS_URL", "redis://localhost:6379")
        self.redis_client = redis.from_url(redis_url, decode_responses=True)
        logger.info("Connected to Redis")

        # 连接 PostgreSQL
        database_url = os.getenv("DATABASE_URL", "postgresql://news_user:news_password@localhost:5432/news_timeline")
        self.db_pool = await asyncpg.connect(database_url)
        logger.info("Connected to PostgreSQL")

        # 初始化 News Agent
        openai_api_key = os.getenv("OPENAI_API_KEY")
        self.news_agent = NewsAgent(openai_api_key)
        logger.info("Initialized News Agent")

    async def process_task(self, task_data: Dict):
        """
        处理搜索任务

        Args:
            task_data: 任务数据
        """
        task_id = task_data.get("taskId")
        query = task_data.get("query")

        logger.info(f"Processing task {task_id}: {query}")

        try:
            # 更新任务状态为 processing
            await self.db_pool.execute(
                "UPDATE search_tasks SET status = 'processing' WHERE id = $1",
                task_id
            )

            # 使用 Agent 处理查询
            result = await self.news_agent.process_query(query)

            # 保存时间线
            timeline_id = await self.save_timeline(task_id, query, result)

            # 保存事件
            await self.save_events(timeline_id, result["timeline"]["events"])

            # 保存总结
            await self.save_summary(timeline_id, result["summary"])

            # 更新任务状态为 completed
            await self.db_pool.execute(
                "UPDATE search_tasks SET status = 'completed', timeline_id = $1, completed_at = NOW() WHERE id = $2",
                timeline_id, task_id
            )

            logger.info(f"Task {task_id} completed successfully")

        except Exception as e:
            logger.error(f"Error processing task {task_id}: {e}")
            
            # 更新任务状态为 failed
            await self.db_pool.execute(
                "UPDATE search_tasks SET status = 'failed', error = $1 WHERE id = $2",
                str(e), task_id
            )

    async def save_timeline(self, task_id: str, query: str, result: Dict) -> str:
        """保存时间线到数据库"""
        timeline_id = await self.db_pool.fetchval(
            """
            INSERT INTO timelines (query, status, start_date, end_date, created_at, updated_at)
            VALUES ($1, 'completed', $2, $3, NOW(), NOW())
            RETURNING id
            """,
            query,
            result["timeline"]["start_date"],
            result["timeline"]["end_date"]
        )
        return timeline_id

    async def save_events(self, timeline_id: str, events: list):
        """保存事件到数据库"""
        for event in events:
            await self.db_pool.execute(
                """
                INSERT INTO news_events 
                (timeline_id, title, summary, source, url, event_date, category, sentiment, created_at, updated_at)
                VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
                """,
                timeline_id,
                event["title"],
                event["summary"],
                event.get("source", ""),
                event.get("url", ""),
                event["date"],
                event["category"],
                event["sentiment"]
            )

    async def save_summary(self, timeline_id: str, summary: Dict):
        """保存总结到数据库"""
        await self.db_pool.execute(
            """
            INSERT INTO topic_summaries 
            (timeline_id, overview, key_points, trends, sources, created_at, updated_at)
            VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
            """,
            timeline_id,
            summary["overview"],
            summary["key_points"],
            summary["trends"],
            summary["sources"]
        )

    async def listen_for_tasks(self):
        """监听任务队列"""
        logger.info("Starting to listen for tasks...")

        while True:
            try:
                # 从 Redis 队列获取任务
                result = await self.redis_client.brpop("asynq:{default}:pending", timeout=5)
                
                if result:
                    _, task_json = result
                    task_data = json.loads(task_json)
                    
                    # 处理任务
                    await self.process_task(task_data)

            except Exception as e:
                logger.error(f"Error in task listener: {e}")
                await asyncio.sleep(1)

    async def close(self):
        """关闭连接"""
        if self.redis_client:
            await self.redis_client.close()
        if self.db_pool:
            await self.db_pool.close()
        logger.info("Connections closed")


async def main():
    """主函数"""
    worker = AgentWorker()
    
    try:
        await worker.connect()
        await worker.listen_for_tasks()
    except KeyboardInterrupt:
        logger.info("Shutting down worker...")
    finally:
        await worker.close()


if __name__ == "__main__":
    asyncio.run(main())
