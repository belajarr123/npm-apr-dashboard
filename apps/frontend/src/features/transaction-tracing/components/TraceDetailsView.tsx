import React from 'react';
import { TraceDetails } from '../transaction-tracing-types';

interface TraceDetailsViewProps {
  details: TraceDetails | null;
}

export const TraceDetailsView: React.FC<TraceDetailsViewProps> = ({ details }) => {
  if (!details) return null;

  const formatDuration = (ms: number): string => {
    if (ms >= 1000) {
      return `${(ms / 1000).toFixed(3).replace(/\.?0+$/, '')}s`;
    }
    return `${Math.round(ms)}ms`;
  };

  const getServiceClass = (service: string): string => {
    const s = service.toLowerCase();
    if (s.includes('gateway')) return 'gateway';
    if (s.includes('user')) return 'user';
    if (s.includes('order')) return 'order';
    if (s.includes('payment')) return 'payment';
    if (s.includes('database') || s.includes('db')) return 'database';
    return 'default';
  };

  // Kalkulasi lebar bar (durasi span / total durasi trace)
  const getSpanWidth = (spanDuration: number) => {
    return (spanDuration / details.totalDurationMs) * 100;
  };

  // Kalkulasi posisi awal bar (offset dari mulai trace)
  const getSpanMargin = (spanStartMs: number) => {
    const traceStart = new Date(details.startedAt).getTime();
    const offset = spanStartMs - traceStart;
    return Math.max(0, (offset / details.totalDurationMs) * 100);
  };

  return (
    <div className="trace-details-view">
      <div className="details-header" style={{ marginBottom: '24px', paddingBottom: '16px', borderBottom: '1px solid rgba(0,255,255,0.1)' }}>
        <h2 style={{ color: '#00ffff', fontSize: '1.25rem', marginBottom: '8px' }}>
          Trace Details <span style={{ opacity: 0.5, fontSize: '0.9rem', color: '#fff' }}>#{details.traceId}</span>
        </h2>
        <div className="details-meta" style={{ display: 'flex', gap: '24px', fontSize: '0.85rem', color: '#8891a3' }}>
          <div>Duration: <strong style={{ color: '#e0e6ed' }}>{formatDuration(details.totalDurationMs)}</strong></div>
          <div>Total Spans: <strong style={{ color: '#e0e6ed' }}>{details.totalSpans}</strong></div>
          <div>Services: <strong style={{ color: '#e0e6ed' }}>{details.servicesInvolved}</strong></div>
          <div>Status: <span className={`trace-status ${details.status}`}>{details.status.toUpperCase()}</span></div>
        </div>
      </div>

      <div className="spans-container">
        <h3 style={{ fontSize: '1rem', marginBottom: '16px', color: '#e0e6ed' }}>Timeline</h3>
        <div className="timeline-labels" style={{ display: 'flex', justifyContent: 'space-between', color: '#4a5568', fontSize: '10px', marginBottom: '8px' }}>
          <span>0ms</span>
          <span>{formatDuration(details.totalDurationMs)}</span>
        </div>

        <div className="spans-list" style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
          {details.spans.map((span) => {
            // Safety check for tags to avoid Object.entries(undefined) error
            const tags = span.tags || {};

            return (
              <div key={span.spanId} className="span-entry" style={{ position: 'relative' }}>
                <div className="span-info" style={{ 
                  display: 'flex', 
                  justifyContent: 'space-between', 
                  marginLeft: `${span.level * 20}px`,
                  marginBottom: '6px',
                  fontSize: '0.85rem'
                }}>
                  <span>
                    <strong className={`service-name ${getServiceClass(span.service)}`} style={{ marginRight: '8px' }}>
                      {span.service}
                    </strong>
                    <code style={{ color: '#8891a3' }}>{span.operation}</code>
                  </span>
                  <span style={{ color: '#00ffff', fontWeight: 600 }}>{formatDuration(span.durationMs)}</span>
                </div>

                <div className="timeline-track" style={{ 
                  height: '6px', 
                  background: 'rgba(255,255,255,0.05)', 
                  borderRadius: '3px',
                  position: 'relative',
                  overflow: 'hidden'
                }}>
                  <div 
                    className={`span-bar ${span.status === 'error' ? 'error' : ''}`}
                    style={{ 
                      position: 'absolute',
                      left: `${getSpanMargin(span.startTimeMs)}%`,
                      width: `${Math.max(0.5, getSpanWidth(span.durationMs))}%`,
                      height: '100%',
                      background: span.status === 'error' ? '#ff0066' : 'linear-gradient(90deg, #00ffff, #aa00ff)',
                      borderRadius: '3px',
                      boxShadow: span.status === 'error' ? '0 0 8px #ff0066' : 'none'
                    }}
                  />
                </div>

                {Object.keys(tags).length > 0 && (
                  <div className="span-tags" style={{ 
                    display: 'flex', 
                    gap: '8px', 
                    flexWrap: 'wrap', 
                    marginTop: '6px',
                    marginLeft: `${span.level * 20}px`
                  }}>
                    {Object.entries(tags).map(([key, value]) => (
                      <span key={key} style={{ 
                        fontSize: '11px', 
                        padding: '2px 6px', 
                        background: 'rgba(136, 145, 163, 0.1)', 
                        borderRadius: '4px',
                        color: '#8891a3'
                      }}>
                        {key}: <span style={{ color: '#e0e6ed' }}>{value}</span>
                      </span>
                    ))}
                  </div>
                )}
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
};