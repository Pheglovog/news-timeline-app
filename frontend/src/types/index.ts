// 新闻事件
export interface NewsEvent {
  id: string;
  title: string;
  summary: string;
  source: string;
  url: string;
  date: string;
  category: EventCategory;
  sentiment: 'positive' | 'negative' | 'neutral';
  relatedEvents?: string[]; // 关联事件 ID
}

// 事件分类
export type EventCategory =
  | 'politics'
  | 'technology'
  | 'business'
  | 'sports'
  | 'entertainment'
  | 'science'
  | 'health'
  | 'other';

// 时间线数据
export interface Timeline {
  id: string;
  query: string;
  events: NewsEvent[];
  startDate: string;
  endDate: string;
  createdAt: string;
  updatedAt: string;
}

// 话题总结
export interface TopicSummary {
  id: string;
  topicId: string;
  overview: string;
  keyPoints: string[];
  trends: string[];
  sources: string[];
  generatedAt: string;
}

// 搜索任务
export interface SearchTask {
  id: string;
  query: string;
  status: 'pending' | 'processing' | 'completed' | 'failed';
  createdAt: string;
  completedAt?: string;
  result?: Timeline;
  error?: string;
}

// 视频生成任务
export interface VideoTask {
  id: string;
  topicId: string;
  template: VideoTemplate;
  status: 'pending' | 'processing' | 'completed' | 'failed';
  videoUrl?: string;
  createdAt: string;
  completedAt?: string;
}

// 视频模板
export type VideoTemplate = 'timeline' | 'cards' | 'infographic';

// API 响应
export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: string;
}

// 分页
export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  pageSize: number;
}
