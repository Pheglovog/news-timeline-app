import React from 'react';
import { AbsoluteFill, useCurrentFrame, useVideoConfig, interpolate, spring } from 'remotion';
import { NewsEvent } from '../types';

interface TimelineCompositionProps {
  events: NewsEvent[];
  title: string;
}

export const TimelineComposition: React.FC<TimelineCompositionProps> = ({
  events,
  title,
}) => {
  const frame = useCurrentFrame();
  const { fps, durationInFrames } = useVideoConfig();

  // 标题动画
  const titleOpacity = interpolate(frame, [0, 30], [0, 1]);
  const titleY = interpolate(frame, [0, 30], [-50, 0]);

  return (
    <AbsoluteFill
      style={{
        backgroundColor: '#0f172a',
        fontFamily: 'system-ui',
        color: 'white',
        padding: 60,
      }}
    >
      {/* 标题 */}
      <div
        style={{
          opacity: titleOpacity,
          transform: `translateY(${titleY}px)`,
          fontSize: 64,
          fontWeight: 'bold',
          textAlign: 'center',
          marginBottom: 80,
        }}
      >
        {title}
      </div>

      {/* 时间线 */}
      <div
        style={{
          display: 'flex',
          flexDirection: 'column',
          gap: 40,
        }}
      >
        {events.slice(0, 5).map((event, index) => {
          // 每个事件出现的帧
          const eventStartFrame = 30 + index * 20;
          const eventOpacity = interpolate(
            frame,
            [eventStartFrame, eventStartFrame + 10],
            [0, 1]
          );

          const eventX = spring({
            frame: frame - eventStartFrame,
            fps,
            from: -100,
            to: 0,
            config: {
              damping: 20,
            },
          });

          return (
            <div
              key={event.id}
              style={{
                opacity: eventOpacity,
                transform: `translateX(${eventX}px)`,
                display: 'flex',
                gap: 20,
              }}
            >
              {/* 时间点 */}
              <div
                style={{
                  width: 4,
                  height: 80,
                  backgroundColor: '#3b82f6',
                  borderRadius: 2,
                }}
              />

              {/* 事件内容 */}
              <div>
                <div
                  style={{
                    fontSize: 24,
                    fontWeight: 'bold',
                    marginBottom: 8,
                  }}
                >
                  {event.date}
                </div>
                <div
                  style={{
                    fontSize: 32,
                    marginBottom: 8,
                  }}
                >
                  {event.title}
                </div>
                <div
                  style={{
                    fontSize: 20,
                    color: '#94a3b8',
                  }}
                >
                  {event.summary}
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </AbsoluteFill>
  );
};
