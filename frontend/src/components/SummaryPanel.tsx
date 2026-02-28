import React from 'react';
import { motion } from 'framer-motion';
import { FileText, TrendingUp, Lightbulb, BookOpen } from 'lucide-react';

interface SummaryPanelProps {
  summary: {
    overview: string;
    keyPoints: string[];
    trends: string[];
    sources: string[];
  };
}

export const SummaryPanel: React.FC<SummaryPanelProps> = ({ summary }) => {
  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      className="bg-white rounded-2xl shadow-xl p-8 max-w-4xl mx-auto"
    >
      {/* 概述 */}
      <div className="mb-8">
        <div className="flex items-center gap-3 mb-4">
          <FileText className="w-6 h-6 text-blue-500" />
          <h3 className="text-2xl font-bold text-gray-800">概述</h3>
        </div>
        <p className="text-gray-600 leading-relaxed text-lg">
          {summary.overview}
        </p>
      </div>

      {/* 关键要点 */}
      <div className="mb-8">
        <div className="flex items-center gap-3 mb-4">
          <Lightbulb className="w-6 h-6 text-yellow-500" />
          <h3 className="text-2xl font-bold text-gray-800">关键要点</h3>
        </div>
        <ul className="space-y-3">
          {summary.keyPoints.map((point, index) => (
            <motion.li
              key={index}
              initial={{ opacity: 0, x: -20 }}
              animate={{ opacity: 1, x: 0 }}
              transition={{ delay: index * 0.1 }}
              className="flex items-start gap-3"
            >
              <span className="flex-shrink-0 w-6 h-6 rounded-full bg-blue-100 text-blue-600 flex items-center justify-center text-sm font-semibold">
                {index + 1}
              </span>
              <span className="text-gray-700">{point}</span>
            </motion.li>
          ))}
        </ul>
      </div>

      {/* 趋势 */}
      <div className="mb-8">
        <div className="flex items-center gap-3 mb-4">
          <TrendingUp className="w-6 h-6 text-green-500" />
          <h3 className="text-2xl font-bold text-gray-800">趋势分析</h3>
        </div>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {summary.trends.map((trend, index) => (
            <motion.div
              key={index}
              initial={{ opacity: 0, scale: 0.9 }}
              animate={{ opacity: 1, scale: 1 }}
              transition={{ delay: index * 0.1 }}
              className="bg-green-50 border border-green-200 rounded-lg p-4"
            >
              <p className="text-green-800">{trend}</p>
            </motion.div>
          ))}
        </div>
      </div>

      {/* 来源 */}
      <div>
        <div className="flex items-center gap-3 mb-4">
          <BookOpen className="w-6 h-6 text-purple-500" />
          <h3 className="text-2xl font-bold text-gray-800">信息来源</h3>
        </div>
        <div className="flex flex-wrap gap-2">
          {summary.sources.map((source, index) => (
            <span
              key={index}
              className="px-3 py-1 bg-purple-100 text-purple-700 rounded-full text-sm"
            >
              {source}
            </span>
          ))}
        </div>
      </div>
    </motion.div>
  );
};
