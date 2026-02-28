import React from 'react';
import { motion } from 'framer-motion';
import { NewsEvent } from '../types';
import { format } from 'date-fns';
import { zhCN } from 'date-fns/locale';

interface TimelineVisualizationProps {
  events: NewsEvent[];
  onEventClick?: (event: NewsEvent) => void;
}

export const TimelineVisualization: React.FC<TimelineVisualizationProps> = ({
  events,
  onEventClick,
}) => {
  // 按日期排序
  const sortedEvents = [...events].sort(
    (a, b) => new Date(a.date).getTime() - new Date(b.date).getTime()
  );

  return (
    <div className="timeline-container">
      <div className="timeline-line" />

      {sortedEvents.map((event, index) => (
        <motion.div
          key={event.id}
          className="timeline-item"
          initial={{ opacity: 0, x: -50 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ delay: index * 0.1 }}
          onClick={() => onEventClick?.(event)}
        >
          <div className="timeline-dot" />

          <div className="event-card">
            <div className="event-date">
              {format(new Date(event.date), 'yyyy年MM月dd日', { locale: zhCN })}
            </div>

            <h3 className="event-title">{event.title}</h3>

            <p className="event-summary">{event.summary}</p>

            <div className="event-meta">
              <span className="event-source">{event.source}</span>
              <span className={`event-sentiment sentiment-${event.sentiment}`}>
                {event.sentiment === 'positive' ? '正面' :
                 event.sentiment === 'negative' ? '负面' : '中立'}
              </span>
            </div>

            {event.relatedEvents && event.relatedEvents.length > 0 && (
              <div className="related-events">
                <span>关联事件: {event.relatedEvents.length}</span>
              </div>
            )}
          </div>
        </motion.div>
      ))}
    </div>
  );
};
