import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: `${API_BASE_URL}/api/v1`,
  headers: {
    'Content-Type': 'application/json',
  },
});

export interface SearchTopicRequest {
  query: string;
}

export interface SearchTopicResponse {
  taskId: string;
  status: string;
}

export interface TaskStatusResponse {
  id: string;
  status: string;
  timelineId?: string;
  error?: string;
  createdAt: string;
  completedAt?: string;
}

export interface TimelineResponse {
  id: string;
  query: string;
  events: NewsEvent[];
  startDate: string;
  endDate: string;
  createdAt: string;
}

export interface GenerateVideoRequest {
  topicId: string;
  template: 'timeline' | 'cards' | 'infographic';
}

export interface GenerateVideoResponse {
  videoId: string;
  status: string;
}

// API 函数
export const apiClient = {
  // 搜索话题
  async searchTopic(query: string): Promise<SearchTopicResponse> {
    const response = await api.post<SearchTopicResponse>('/topics/search', { query });
    return response.data;
  },

  // 获取任务状态
  async getTaskStatus(taskId: string): Promise<TaskStatusResponse> {
    const response = await api.get<TaskStatusResponse>(`/tasks/${taskId}`);
    return response.data;
  },

  // 获取话题详情
  async getTopic(topicId: string): Promise<TimelineResponse> {
    const response = await api.get<TimelineResponse>(`/topics/${topicId}`);
    return response.data;
  },

  // 获取事件列表
  async getTopicEvents(topicId: string): Promise<{ events: NewsEvent[] }> {
    const response = await api.get<{ events: NewsEvent[] }>(`/topics/${topicId}/events`);
    return response.data;
  },

  // 生成视频
  async generateVideo(data: GenerateVideoRequest): Promise<GenerateVideoResponse> {
    const response = await api.post<GenerateVideoResponse>('/videos/generate', data);
    return response.data;
  },

  // 获取视频状态
  async getVideoStatus(videoId: string): Promise<{ status: string; videoUrl?: string }> {
    const response = await api.get(`/videos/${videoId}`);
    return response.data;
  },
};

export default apiClient;
