import React from 'react';
import { Trace } from '../transaction-tracing-types';

interface RecentTracesTableProps {
  traces: Trace[];
  onTraceClick: (traceId: string) => void;
}

export const RecentTracesTable: React.FC<RecentTracesTableProps> = ({ traces, onTraceClick }) => {
  const formatDuration = (ms: number): string => {
    if (ms >= 1000) {
      return `${(ms / 1000).toFixed(3).replace(/\.?0+$/, '')}s`;
    }
    return `${Math.round(ms)}ms`;
  };

  const getDurationClass = (ms: number): string => {
    if (ms < 200) return 'duration-fast';
    if (ms < 1000) return 'duration-medium';
    return 'duration-slow';
  };

  const getServiceBadgeClass = (service: string): string => {
    const s = service.toLowerCase();
    if (s.includes('gateway')) return 'service-badge gateway';
    if (s.includes('user')) return 'service-badge user';
    if (s.includes('order')) return 'service-badge order';
    if (s.includes('payment')) return 'service-badge payment';
    if (s.includes('notification')) return 'service-badge notification';
    return 'service-badge';
  };

  const formatTimestamp = (timestamp: string): string => {
    // Menangani format jam menit detik jika inputnya berupa ISO string atau time string
    try {
      if (timestamp.includes(':') && !timestamp.includes('-')) return timestamp;
      const date = new Date(timestamp);
      return date.toLocaleTimeString('id-ID', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      });
    } catch (e) {
      return timestamp;
    }
  };

  return (
    <div className="table-card">
      <div className="table-header">
        <h3>Recent Traces</h3>
      </div>
      <table>
        <thead>
          <tr>
            <th>Trace ID</th>
            <th>Service</th>
            <th>Operation</th>
            <th>Duration</th>
            <th>Spans</th>
            <th>Status</th>
            <th>Timestamp</th>
            <th>Action</th>
          </tr>
        </thead>
        <tbody>
          {traces.length > 0 ? (
            traces.map((trace) => (
              <tr 
                key={trace.traceId} 
                className="trace-row" 
                onClick={() => onTraceClick(trace.traceId)}
              >
                <td>
                  <code className="trace-id">
                    {trace.traceId.substring(0, 12)}
                  </code>
                </td>
                <td>
                  <span className={getServiceBadgeClass(trace.service)}>
                    {trace.service}
                  </span>
                </td>
                <td>
                  <code className="operation-text">{trace.operation}</code>
                </td>
                <td>
                  <span className={getDurationClass(trace.durationMs)}>
                    {formatDuration(trace.durationMs)}
                  </span>
                </td>
                <td>{trace.spanCount} spans</td>
                <td>
                  <span className={`trace-status ${trace.status}`}>
                    {trace.status.charAt(0).toUpperCase() + trace.status.slice(1)}
                  </span>
                </td>
                <td>{formatTimestamp(trace.timestamp)}</td>
                <td>
                  <button 
                    className="action-btn" 
                    onClick={(e) => {
                      e.stopPropagation(); // Mencegah bubbling ke tr
                      onTraceClick(trace.traceId);
                    }}
                  >
                    View
                  </button>
                </td>
              </tr>
            ))
          ) : (
            <tr>
              <td colSpan={8} style={{ textAlign: 'center', padding: '20px' }}>
                No traces found
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
};