"""
新闻搜索 Agent
负责搜索、提取和总结新闻内容
"""

from typing import List, Dict, Optional
from dataclasses import dataclass
from datetime import datetime
import requests
from bs4 import BeautifulSoup
from openai import OpenAI
import json

@dataclass
class NewsEvent:
    """新闻事件数据结构"""
    title: str
    summary: str
    source: str
    url: str
    date: datetime
    category: str
    sentiment: str
    related_events: Optional[List[str]] = None


class NewsSearcher:
    """新闻搜索器"""

    def __init__(self, api_key: str):
        self.client = OpenAI(api_key=api_key)
        self.search_api_url = "https://api.tavily.com/search"  # 或使用 SerpAPI

    async def search_topic(self, query: str, max_results: int = 10) -> List[Dict]:
        """
        搜索话题相关的新闻

        Args:
            query: 搜索关键词
            max_results: 最大结果数

        Returns:
            搜索结果列表
        """
        # 使用搜索 API
        payload = {
            "api_key": "YOUR_TAVILY_API_KEY",
            "query": query,
            "search_depth": "advanced",
            "max_results": max_results,
        }

        response = requests.post(self.search_api_url, json=payload)
        results = response.json()

        return results.get("results", [])

    async def extract_content(self, url: str) -> str:
        """
        从 URL 提取正文内容

        Args:
            url: 网页 URL

        Returns:
            提取的文本内容
        """
        try:
            response = requests.get(url, timeout=10)
            soup = BeautifulSoup(response.content, 'html.parser')

            # 提取正文
            paragraphs = soup.find_all('p')
            text = '\n'.join([p.get_text() for p in paragraphs])

            return text
        except Exception as e:
            print(f"Error extracting content from {url}: {e}")
            return ""


class EventExtractor:
    """事件提取器"""

    def __init__(self, api_key: str):
        self.client = OpenAI(api_key=api_key)

    async def extract_events(self, content: str, query: str) -> List[NewsEvent]:
        """
        从内容中提取事件

        Args:
            content: 新闻内容
            query: 原始查询

        Returns:
            事件列表
        """
        prompt = f"""
        从以下新闻内容中提取关键事件，以 JSON 格式返回。

        查询主题: {query}

        新闻内容:
        {content[:2000]}  # 限制长度

        返回格式:
        {{
          "events": [
            {{
              "title": "事件标题",
              "summary": "事件摘要",
              "date": "YYYY-MM-DD",
              "category": "分类",
              "sentiment": "positive/negative/neutral"
            }}
          ]
        }}
        """

        response = self.client.chat.completions.create(
            model="gpt-4-turbo-preview",
            messages=[
                {"role": "system", "content": "你是一个新闻分析专家，擅长提取和结构化新闻事件。"},
                {"role": "user", "content": prompt}
            ],
            temperature=0.3,
        )

        result = json.loads(response.choices[0].message.content)
        events = []

        for event_data in result.get("events", []):
            event = NewsEvent(
                title=event_data["title"],
                summary=event_data["summary"],
                source="",
                url="",
                date=datetime.strptime(event_data["date"], "%Y-%m-%d"),
                category=event_data["category"],
                sentiment=event_data["sentiment"],
            )
            events.append(event)

        return events


class TimelineGenerator:
    """时间线生成器"""

    async def generate_timeline(self, events: List[NewsEvent]) -> Dict:
        """
        生成时间线数据

        Args:
            events: 事件列表

        Returns:
            时间线数据结构
        """
        # 按日期排序
        sorted_events = sorted(events, key=lambda e: e.date)

        # 构建时间线
        timeline = {
            "events": [
                {
                    "id": f"event_{i}",
                    "title": event.title,
                    "summary": event.summary,
                    "date": event.date.isoformat(),
                    "category": event.category,
                    "sentiment": event.sentiment,
                }
                for i, event in enumerate(sorted_events)
            ],
            "start_date": sorted_events[0].date.isoformat() if sorted_events else None,
            "end_date": sorted_events[-1].date.isoformat() if sorted_events else None,
        }

        return timeline


class NewsSummarizer:
    """新闻总结器"""

    def __init__(self, api_key: str):
        self.client = OpenAI(api_key=api_key)

    async def summarize_topic(self, events: List[NewsEvent], query: str) -> Dict:
        """
        总结话题

        Args:
            events: 事件列表
            query: 查询主题

        Returns:
            总结数据
        """
        events_text = "\n\n".join([
            f"{e.date.strftime('%Y-%m-%d')}: {e.title}\n{e.summary}"
            for e in events
        ])

        prompt = f"""
        基于以下事件，生成关于"{query}"的总结报告。

        事件列表:
        {events_text}

        请返回 JSON 格式:
        {{
          "overview": "整体概述",
          "key_points": ["要点1", "要点2", ...],
          "trends": ["趋势1", "趋势2", ...],
          "sources": ["来源1", "来源2", ...]
        }}
        """

        response = self.client.chat.completions.create(
            model="gpt-4-turbo-preview",
            messages=[
                {"role": "system", "content": "你是一个新闻分析专家，擅长总结和分析新闻事件。"},
                {"role": "user", "content": prompt}
            ],
            temperature=0.5,
        )

        summary = json.loads(response.choices[0].message.content)

        return summary


# 主 Agent 类
class NewsAgent:
    """新闻处理 Agent"""

    def __init__(self, openai_api_key: str):
        self.searcher = NewsSearcher(openai_api_key)
        self.extractor = EventExtractor(openai_api_key)
        self.timeline_gen = TimelineGenerator()
        self.summarizer = NewsSummarizer(openai_api_key)

    async def process_query(self, query: str) -> Dict:
        """
        处理查询：搜索 -> 提取 -> 生成时间线 -> 总结

        Args:
            query: 查询字符串

        Returns:
            完整的处理结果
        """
        # 1. 搜索新闻
        search_results = await self.searcher.search_topic(query)

        # 2. 提取内容
        all_events = []
        for result in search_results[:5]:  # 处理前 5 个结果
            content = await self.searcher.extract_content(result["url"])
            if content:
                events = await self.extractor.extract_events(content, query)
                # 补充 source 和 url
                for event in events:
                    event.source = result.get("source", "")
                    event.url = result["url"]
                all_events.extend(events)

        # 3. 生成时间线
        timeline = await self.timeline_gen.generate_timeline(all_events)

        # 4. 总结
        summary = await self.summarizer.summarize_topic(all_events, query)

        return {
            "query": query,
            "timeline": timeline,
            "summary": summary,
            "events_count": len(all_events),
            "processed_at": datetime.now().isoformat(),
        }


# 使用示例
if __name__ == "__main__":
    import asyncio

    async def main():
        agent = NewsAgent("YOUR_OPENAI_API_KEY")
        result = await agent.process_query("AI行业发展")
        print(json.dumps(result, indent=2, ensure_ascii=False))

    asyncio.run(main())
