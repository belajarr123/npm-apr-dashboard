import React from 'react';
import type { KeyEvent, KeyEventSeverity } from '../types';

interface Props {
  keyEvents: KeyEvent[];
}

const MARKER_COLORS: Record<KeyEventSeverity, string> = {
  critical: '#ff0066',
  high:     '#ffaa00',
  medium:   '#00ffff',
};

function formatEventTime(ts: string): string {
  const d = new Date(ts);
  const days = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return `${days[d.getDay()]}, ${months[d.getMonth()]} ${d.getDate()} - ${
    String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
}

const KeyEventsTimeline: React.FC<Props> = ({ keyEvents }) => {
  const cardStyle: React.CSSProperties = {
    background: 'rgba(20, 30, 60, 0.6)',
    border: '1px solid rgba(0, 255, 255, 0.2)',
    borderRadius: '12px',
    padding: '20px',
    marginBottom: '20px',
  };

  return (
    <div style={cardStyle}>
      <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '20px', color: '#e8edf4' }}>
        🔒 Key Security Events
      </h3>

      <div style={{ position: 'relative', padding: '10px 0' }}>
        {keyEvents.map((event, idx) => {
          const markerColor = MARKER_COLORS[event.severity] || '#8891a3';
          const isLast = idx === keyEvents.length - 1;

          return (
            <div key={idx} style={{
              position: 'relative',
              paddingLeft: '40px',
              marginBottom: isLast ? 0 : '25px',
              paddingBottom: isLast ? 0 : '25px',
              borderLeft: isLast ? 'none' : '2px solid rgba(0, 240, 255, 0.2)',
            }}>
              {/* Dot marker */}
              <div style={{
                position: 'absolute',
                left: '-8px',
                top: '2px',
                width: '14px',
                height: '14px',
                borderRadius: '50%',
                border: `2px solid ${markerColor}`,
                background: '#0a0e1a',
                boxShadow: `0 0 6px ${markerColor}44`,
              }} />

              {/* Time */}
              <div style={{ color: '#8891a3', fontSize: '0.85rem', marginBottom: '5px' }}>
                {formatEventTime(event.timestamp)}
              </div>

              {/* Title */}
              <div style={{
                fontSize: '1.05rem',
                fontWeight: 600,
                color: '#00ffff',
                marginBottom: '8px',
              }}>
                {event.title}
              </div>

              {/* Description */}
              <div style={{
                color: '#e8edf4',
                fontSize: '0.95rem',
                lineHeight: 1.6,
              }}>
                {event.description}
              </div>
            </div>
          );
        })}

        {keyEvents.length === 0 && (
          <p style={{ color: '#8891a3', textAlign: 'center', padding: '30px 0' }}>
            No key events in the selected time range.
          </p>
        )}
      </div>
    </div>
  );
};

export default KeyEventsTimeline;
