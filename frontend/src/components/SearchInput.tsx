import React, { useState } from 'react';
import { Search, Loader2 } from 'lucide-react';
import { motion } from 'framer-motion';

interface SearchInputProps {
  onSearch: (query: string) => void;
  isLoading?: boolean;
}

export const SearchInput: React.FC<SearchInputProps> = ({ onSearch, isLoading }) => {
  const [query, setQuery] = useState('');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (query.trim() && !isLoading) {
      onSearch(query.trim());
    }
  };

  return (
    <motion.div
      initial={{ opacity: 0, y: -20 }}
      animate={{ opacity: 1, y: 0 }}
      className="w-full max-w-3xl mx-auto"
    >
      <form onSubmit={handleSubmit} className="relative">
        <div className="relative">
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="输入热点话题，例如：AI行业发展、气候变化..."
            className="w-full px-6 py-4 text-lg border-2 border-gray-200 rounded-full 
                     focus:border-blue-500 focus:outline-none transition-all duration-200
                     shadow-lg hover:shadow-xl"
            disabled={isLoading}
          />
          
          <button
            type="submit"
            disabled={!query.trim() || isLoading}
            className="absolute right-2 top-1/2 transform -translate-y-1/2 
                     bg-blue-500 hover:bg-blue-600 text-white px-6 py-2 
                     rounded-full transition-all duration-200 
                     disabled:opacity-50 disabled:cursor-not-allowed
                     flex items-center gap-2"
          >
            {isLoading ? (
              <>
                <Loader2 className="w-5 h-5 animate-spin" />
                搜索中...
              </>
            ) : (
              <>
                <Search className="w-5 h-5" />
                搜索
              </>
            )}
          </button>
        </div>

        {query && !isLoading && (
          <motion.div
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            className="mt-3 text-sm text-gray-500 text-center"
          >
            点击搜索将开始查找相关新闻并生成时间线
          </motion.div>
        )}
      </form>
    </motion.div>
  );
};
