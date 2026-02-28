import React, { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '../lib/api';
import { SearchInput } from '../components/SearchInput';
import { TimelineVisualization } from '../components/TimelineVisualization';
import { SummaryPanel } from '../components/SummaryPanel';
import { NewsEvent } from '../types';

export const App: React.FC = () => {
  const [currentTaskId, setCurrentTaskId] = useState<string | null>(null);
  const [currentTopicId, setCurrentTopicId] = useState<string | null>(null);
  const queryClient = useQueryClient();

  // 搜索话题
  const searchMutation = useMutation({
    mutationFn: apiClient.searchTopic,
    onSuccess: (data) => {
      setCurrentTaskId(data.taskId);
      // 开始轮询任务状态
      pollTaskStatus(data.taskId);
    },
  });

  // 轮询任务状态
  const pollTaskStatus = async (taskId: string) => {
    const poll = async () => {
      const status = await apiClient.getTaskStatus(taskId);
      
      if (status.status === 'completed' && status.timelineId) {
        setCurrentTopicId(status.timelineId);
        setCurrentTaskId(null);
        // 刷新数据
        queryClient.invalidateQueries({ queryKey: ['topic', status.timelineId] });
      } else if (status.status === 'failed') {
        alert(`搜索失败: ${status.error}`);
        setCurrentTaskId(null);
      } else if (status.status === 'processing') {
        // 继续轮询
        setTimeout(() => poll(), 2000);
      }
    };

    poll();
  };

  // 获取话题数据
  const { data: topicData, isLoading: topicLoading } = useQuery({
    queryKey: ['topic', currentTopicId],
    queryFn: () => apiClient.getTopic(currentTopicId!),
    enabled: !!currentTopicId,
  });

  const handleSearch = (query: string) => {
    searchMutation.mutate({ query });
  };

  return (
    <div className="min-h-screen bg-gradient-to-br from-slate-50 to-blue-50">
      {/* 头部 */}
      <header className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 py-6">
          <h1 className="text-4xl font-bold text-gray-900">
            📰 时事新闻时间线
          </h1>
          <p className="mt-2 text-gray-600">
            输入热点话题，自动生成时间线和新闻总结
          </p>
        </div>
      </header>

      {/* 主要内容 */}
      <main className="max-w-7xl mx-auto px-4 py-8">
        {/* 搜索框 */}
        <div className="mb-12">
          <SearchInput 
            onSearch={handleSearch}
            isLoading={searchMutation.isPending || !!currentTaskId}
          />
        </div>

        {/* 加载状态 */}
        {(searchMutation.isPending || currentTaskId) && (
          <div className="text-center py-12">
            <div className="inline-block animate-spin rounded-full h-12 w-12 border-4 border-blue-500 border-t-transparent" />
            <p className="mt-4 text-gray-600">正在搜索和分析新闻...</p>
          </div>
        )}

        {/* 时间线 */}
        {topicData && topicData.events && topicData.events.length > 0 && (
          <div className="mb-12">
            <h2 className="text-3xl font-bold text-gray-900 mb-6">
              时间线
            </h2>
            <TimelineVisualization events={topicData.events} />
          </div>
        )}

        {/* 总结 */}
        {topicData && (
          <div className="mb-12">
            <h2 className="text-3xl font-bold text-gray-900 mb-6">
              总结分析
            </h2>
            <SummaryPanel summary={topicData.summary} />
          </div>
        )}
      </main>

      {/* 页脚 */}
      <footer className="bg-white border-t mt-12">
        <div className="max-w-7xl mx-auto px-4 py-6 text-center text-gray-600">
          <p>Powered by AI | 时事新闻时间线生成器</p>
        </div>
      </footer>
    </div>
  );
};

export default App;
