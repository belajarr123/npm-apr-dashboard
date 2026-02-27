import React from 'react';
import type { LongSession } from '../types';

interface LongSessionsTableProps {
  longSessions: LongSession[];
}

export const LongSessionsTable: React.FC<LongSessionsTableProps> = ({ longSessions }) => {
  const formatDuration = (seconds: number): string => {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    return `${h}h ${m}m`;
  };

  const formatBytes = (bytes: number): string => {
    const k = 1024;
    if (bytes < k * k * k) return (bytes / k / k).toFixed(1) + ' MB';
    return (bytes / k / k / k).toFixed(1) + ' GB';
  };

  return (
    <div className="table-card">
      <h3>⏱️ Long-Running Sessions</h3>
      <div style={{ overflowX: 'auto' }}>
        <table>
          <thead>
            <tr>
              <th>Session ID</th>
              <th>Source Host</th>
              <th>Destination</th>
              <th>Duration</th>
              <th>Data Transferred</th>
            </tr>
          </thead>
          <tbody>
            {longSessions.length === 0 ? (
              <tr>
                <td colSpan={5} style={{ textAlign: 'center', padding: '20px', color: 'var(--text-secondary)' }}>
                  No long-running sessions detected
                </td>
              </tr>
            ) : (
              longSessions.map((session) => (
                <tr key={session.sessionId}>
                  <td><code>{session.sessionId}</code></td>
                  <td><strong>{session.sourceHost}</strong></td>
                  <td><code>{session.destIp}:{session.destPort}</code></td>
                  <td><strong>{formatDuration(session.duration)}</strong></td>
                  <td>{formatBytes(session.dataTransferred)}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};
